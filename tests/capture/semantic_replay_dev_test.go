package capture

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
)

// TestSemanticReplayCollector checks the meaning of the Effects Overlay and the skill table on real captures: not only that
// counts add up, but that a status is listed in the right row, with the right target, stack and order, and that a skill row
// carries the right name, evidence grade and ID rule. Expectations are event-level facts of the named captures; a capture
// that is absent is skipped, and the skip is reported.
//
// It is skipped unless WWLOGS_SEMANTIC_REPLAY_PCAPS is set and reads only paths supplied through the environment.
//
// Environment:
//
//	WWLOGS_SEMANTIC_REPLAY_PCAPS      text file with one "name|absolute path" per line
//	WWLOGS_SEMANTIC_REPLAY_MASTER_DB  Master SQLite database

// semanticEffectFact is one status that must be listed at some point of a capture: in the row of the Overlay, with the
// polarity of its cell (the row's own when empty), the target and the highest stack it showed.
type semanticEffectFact struct {
	capture  string
	effectID uint64
	row      EffectPolarity
	target   EffectDisplayTarget
	maxStack uint64
	polarity EffectPolarity
}

// semanticSkillFact is one skill row a capture must show.
type semanticSkillFact struct {
	capture string
	roleID  uint64
	skillID uint64
	status  string
	source  string
	name    string
	showID  bool
}

// Global 4.0.8, the owner-selected 2026-12-22 combat capture. Previous protocol
// corpora and their provenance are preserved with the corresponding releases.
const global408Capture = "LIVE_20261222_124419"

// The generic CombatPushData decode identifies each holder from the server's
// role entities, then joins ApplyGameplayEffectPush and BuffStackCountPush
// by holder and handle. Type 2 cues with an icon but no arrow parameter are
// visible neutral effects. The three-stack cue has direction 1.
var semanticEffectFacts = []semanticEffectFact{
	{global408Capture, 1512310003, EffectPolarityBuff, EffectTargetTeam, 1, EffectPolarityNeutral},
	{global408Capture, 1512999015, EffectPolarityBuff, EffectTargetTeam, 1, EffectPolarityNeutral},
	{global408Capture, 2002205502, EffectPolarityBuff, EffectTargetTeam, 1, EffectPolarityNeutral},
	{global408Capture, 1312010013, EffectPolarityBuff, EffectTargetTeam, 1, EffectPolarityBuff},
	{global408Capture, 800100008342, EffectPolarityBuff, EffectTargetTeam, 3, EffectPolarityBuff},
	{global408Capture, 800100008344, EffectPolarityBuff, EffectTargetTeam, 1, EffectPolarityBuff},
}

// Effects that must never be listed: logic flags and refresh-period modifiers the game draws no buff-bar item for. Role
// statuses whose HUD cue carries no direction were listed here until 2026-11-14; the game draws them without an arrow,
// so they are now facts of the first row above.
var semanticNeverListed = map[uint64]string{
	1101003023: "dodge invulnerability flag",
	1409401095: "six-element fan-out modifier",
	1508952003: "six-element fan-out modifier",
	3098:       "fall damage immunity",
}

// DamageContext identifies the skill at each hit. The first two skills have
// their own zh-TW descriptions. Damage IDs 151250022 and 151240011/21/22
// resolve to UI skills 1006307 and 1006301 respectively, not to direct names.
var semanticSkillFacts = []semanticSkillFact{
	{global408Capture, 1312, 1312031, "VERIFIED", "official", "攏傘形·閃裂", false},
	{global408Capture, 1312, 1312011, "VERIFIED", "official", "攏傘形", false},
	{global408Capture, 1512, 15124103, "DERIVED", "damage_list", "花滿夢土", true},
	{global408Capture, 1512, 15124002, "DERIVED", "damage_list", "夢愈淨瑕", true},
	{global408Capture, 1512, 15124001, "DERIVED", "damage_list", "夢愈淨瑕", true},
}

// semanticNoSkillFact is what a capture's confirmed damage without a SkillId must show for one role. The damage and event
// counts stay exactly the no-SkillId damage of the capture: a name never moves a hit out of the bucket.
type semanticNoSkillFact struct {
	capture string
	roleID  uint64
	name    string
	source  string
	damage  int64
	events  uint64
}

var semanticNoSkillFacts = []semanticNoSkillFact{}

// semanticCompletenessFact is what one encounter must report about its own damage.
type semanticCompletenessFact struct {
	capture               string
	sequence              uint64
	total                 int64
	vehicle               int64
	unknownDamage         int64
	unknownEvents         uint64
	status, statusTrigger int64
	statusRole            uint64
	outgoing, incoming    uint64
	taken                 int64
	roleDamage            map[uint64]int64
}

// The server JoinSceneNotify boundaries separate a single 2,491 hit from
// 204 outgoing responses (860,421, including 55,065 in standalone notifies).
// Four distinct 5,212 DamageExecuteNotify results on monsters have their own
// Life changes and no matching request. The three incoming hits are separate.
// Source and target types come from EntityPb and the server role list.
var semanticCompletenessFacts = []semanticCompletenessFact{
	{capture: global408Capture, sequence: 1, total: 2491, outgoing: 1, roleDamage: map[uint64]int64{1312: 2491}},
	{capture: global408Capture, sequence: 2, total: 881269, outgoing: 208, incoming: 3, taken: 1113, roleDamage: map[uint64]int64{1312: 715432, 1512: 165837}},
}

type semanticEffectSeen struct {
	row      EffectPolarity
	polarity EffectPolarity
	target   EffectDisplayTarget
	maxStack uint64
}

func semanticCheckRows(view ViewEffects) error {
	check := func(row ViewEffectRow, polarity EffectPolarity) error {
		var previous time.Time
		timedDone := false
		for _, effect := range row.Effects {
			// The first row also holds the statuses the HUD draws without an arrow; each keeps its own polarity.
			rowPolarity := effect.Polarity == polarity || polarity == EffectPolarityBuff && effect.Polarity == EffectPolarityNeutral
			if !rowPolarity || !effect.HUDIcon || effect.Display.Eligibility != EffectDisplayEligible {
				return fmt.Errorf("listed cell in the %s row: polarity %s, icon %v, eligibility %s", polarity, effect.Polarity, effect.HUDIcon, effect.Display.Eligibility)
			}
			if effect.ShowCountdown && effect.ExpectedExpiry != nil && effect.RemainingStatus == EffectRemainingEstimated && !effect.Stale {
				if timedDone {
					return fmt.Errorf("a timed cell follows an untimed one in the %s row", polarity)
				}
				if effect.ExpectedExpiry.Before(previous) {
					return fmt.Errorf("the %s row is not soonest-first", polarity)
				}
				previous = *effect.ExpectedExpiry
			} else if effect.RemainingStatus != EffectRemainingEstimated || effect.Stale || effect.ExpectedExpiry == nil {
				timedDone = true
			}
		}
		return nil
	}
	if err := check(view.Buffs, EffectPolarityBuff); err != nil {
		return err
	}
	return check(view.Debuffs, EffectPolarityDebuff)
}

// semanticCheckRankingScope checks one scope of a real view: the order, each row's numerator and the shared denominator, and
// that the per-contributor DPS uses the scope's own duration. Percentages adding up would not catch two rows using different
// denominators, so every row is checked against the scope's total.
func semanticCheckRankingScope(roles []ViewRole, vehicle *ViewVehicle, unassigned UnassignedRoleTotals, unassignedShare *float64, total int64, dps *ViewDPS) error {
	type row struct {
		key    string
		damage int64
		share  *float64
		rate   *float64
		rank   int
	}
	rows := make([]row, 0, len(roles)+1)
	for _, role := range roles {
		rows = append(rows, row{fmt.Sprintf("role-%d-%d", role.PlayerID, role.RoleID), role.DamageDealt, role.DamageShare, role.DPS, role.Rank})
	}
	if vehicle != nil {
		rows = append(rows, row{"vehicle-" + vehicle.Kind, vehicle.DamageDealt, vehicle.DamageShare, vehicle.DPS, vehicle.Rank})
	}
	ordered := make([]*row, len(rows))
	sum, shares, rates := unassigned.DamageDealt, 0.0, 0.0
	usable := dps != nil && (dps.Status == DPSStatusAvailable || dps.Status == DPSStatusLowerBound) && dps.DurationSeconds > 0
	for i := range rows {
		item := &rows[i]
		if item.rank < 0 || item.rank >= len(rows) || ordered[item.rank] != nil {
			return fmt.Errorf("%s has rank %d of %d rows", item.key, item.rank, len(rows))
		}
		ordered[item.rank] = item
		sum += item.damage
		if total > 0 {
			if item.share == nil || *item.share != float64(item.damage)/float64(total) {
				return fmt.Errorf("%s share %v is not %d over %d", item.key, item.share, item.damage, total)
			}
			shares += *item.share
		} else if item.share != nil {
			return fmt.Errorf("%s has a share of a zero total", item.key)
		}
		if usable {
			if item.rate == nil || *item.rate != float64(item.damage)/dps.DurationSeconds {
				return fmt.Errorf("%s dps %v is not %d over %v s", item.key, item.rate, item.damage, dps.DurationSeconds)
			}
			rates += *item.rate
		} else if item.rate != nil {
			return fmt.Errorf("%s has a dps without a usable scope dps", item.key)
		}
	}
	for i := 1; i < len(ordered); i++ {
		a, b := ordered[i-1], ordered[i]
		if a.damage < b.damage || (a.damage == b.damage && a.key >= b.key) {
			return fmt.Errorf("%s (%d) is ranked above %s (%d)", a.key, a.damage, b.key, b.damage)
		}
	}
	if sum != total {
		return fmt.Errorf("rows and unassigned add up to %d of %d", sum, total)
	}
	if total > 0 {
		if unassignedShare == nil || *unassignedShare != float64(unassigned.DamageDealt)/float64(total) {
			return fmt.Errorf("unassigned share %v is not %d over %d", unassignedShare, unassigned.DamageDealt, total)
		}
		if math.Abs(shares+*unassignedShare-1) > 1e-9 {
			return fmt.Errorf("shares add up to %v", shares+*unassignedShare)
		}
	}
	if usable && dps.Damage == total && math.Abs(rates+float64(unassigned.DamageDealt)/dps.DurationSeconds-dps.Value) > 1e-6*math.Max(1, dps.Value) {
		return fmt.Errorf("row dps %v does not add up to the scope's %v", rates, dps.Value)
	}
	return nil
}

// semanticCheckSkillPartition splits one scope's confirmed contributor damage by what is known about its skill. Every hit
// falls in exactly one class: a row with its own official name, a row with a derived name, a row with a SkillId and no name, or
// no row at all (the hit carried no SkillId). An UNKNOWN row and a hit without a SkillId are different gaps, so a scope can
// have no UNKNOWN row and still lack a skill for some of its damage; the classes must add up either way.
func semanticCheckSkillPartition(roles []ViewRole, vehicle *ViewVehicle, completeness ViewDamageCompleteness) error {
	var noSkillDamage int64
	var noSkillEvents uint64
	check := func(label string, dealt int64, events uint64, skills []ViewSkill, statuses []ViewStatus, unassigned ViewUnassignedSkill) error {
		rowDamage, rowEvents := int64(0), uint64(0)
		for _, status := range statuses {
			if status.DamageID == 0 || status.OutgoingEvents == 0 || status.TriggerEvents > status.OutgoingEvents || status.TriggerDamage > status.DamageDealt {
				return fmt.Errorf("%s has an invalid status row %+v", label, status)
			}
			if (status.Name == "") != (status.NameStatus == "UNKNOWN") || (status.Name != "" && status.NameStatus != "CORRELATED") {
				return fmt.Errorf("%s status %d: name %q with status %s", label, status.DamageID, status.Name, status.NameStatus)
			}
			rowDamage += status.DamageDealt
			rowEvents += status.OutgoingEvents
		}
		for _, skill := range skills {
			if skill.SkillID == 0 {
				return fmt.Errorf("%s has a row without a SkillId", label)
			}
			switch skill.NameStatus {
			case "VERIFIED", "DERIVED", "UNKNOWN":
			default:
				return fmt.Errorf("%s skill %d has status %q", label, skill.SkillID, skill.NameStatus)
			}
			if (skill.Name == "") != (skill.NameStatus == "UNKNOWN") {
				return fmt.Errorf("%s skill %d: name %q with status %s", label, skill.SkillID, skill.Name, skill.NameStatus)
			}
			rowDamage += skill.DamageDealt
			rowEvents += skill.OutgoingEvents
		}
		if rowDamage+unassigned.DamageDealt != dealt || rowEvents+unassigned.OutgoingEvents != events {
			return fmt.Errorf("%s: rows %d/%d and no-skill %d/%d do not add up to %d/%d", label, rowDamage, rowEvents, unassigned.DamageDealt, unassigned.OutgoingEvents, dealt, events)
		}
		if unassigned.OutgoingEvents != unassigned.MissingSkillEvents+unassigned.OverflowEvents {
			return fmt.Errorf("%s: %d no-skill events are not %d missing and %d overflow", label, unassigned.OutgoingEvents, unassigned.MissingSkillEvents, unassigned.OverflowEvents)
		}
		if unassigned.Name != "" && unassigned.NameStatus != "DERIVED" {
			return fmt.Errorf("%s: a row without a SkillId has a %q name", label, unassigned.NameStatus)
		}
		if unassigned.OutgoingEvents > 0 && (unassigned.Name == "") == (unassigned.UnnamedReason == "") {
			return fmt.Errorf("%s: name %q with unnamed reason %q", label, unassigned.Name, unassigned.UnnamedReason)
		}
		if unassigned.Name != "" && unassigned.NameSource == "" {
			return fmt.Errorf("%s: name %q has no source", label, unassigned.Name)
		}
		noSkillDamage += unassigned.DamageDealt
		noSkillEvents += unassigned.OutgoingEvents
		return nil
	}
	for _, role := range roles {
		if err := check(fmt.Sprintf("role %d", role.RoleID), role.DamageDealt, role.OutgoingEvents, role.Skills, role.Statuses, role.UnassignedSkill); err != nil {
			return err
		}
	}
	if vehicle != nil {
		if err := check("vehicle "+vehicle.Kind, vehicle.DamageDealt, vehicle.OutgoingEvents, vehicle.Skills, nil, vehicle.UnassignedSkill); err != nil {
			return err
		}
	}
	if noSkillDamage != completeness.NoSkillDamage || noSkillEvents != completeness.NoSkillEvents {
		return fmt.Errorf("no-skill rows %d/%d differ from the scope's completeness %d/%d", noSkillDamage, noSkillEvents, completeness.NoSkillDamage, completeness.NoSkillEvents)
	}
	if completeness.SkillBreakdownComplete != (noSkillEvents == 0) {
		return fmt.Errorf("skill breakdown complete = %v with %d no-skill events", completeness.SkillBreakdownComplete, noSkillEvents)
	}
	return nil
}

// semanticCheckRanking checks every scope of a view, and that the timeline belongs to the encounter the rows of the screen
// come from.
func semanticCheckRanking(view ViewSnapshot) error {
	if err := semanticCheckRankingScope(view.Roles, view.Vehicle, view.UnassignedRole, view.UnassignedRoleShare, view.Statistics.DamageDealt, nil); err != nil {
		return fmt.Errorf("interval: %w", err)
	}
	if err := semanticCheckSkillPartition(view.Roles, view.Vehicle, view.Completeness); err != nil {
		return fmt.Errorf("interval skills: %w", err)
	}
	encounters := append([]ViewEncounter(nil), view.Encounters.Recent...)
	if view.Encounters.Current != nil {
		encounters = append(encounters, *view.Encounters.Current)
	}
	for i := range encounters {
		encounter := &encounters[i]
		if err := semanticCheckRankingScope(encounter.Roles, encounter.Vehicle, encounter.UnassignedRole, encounter.UnassignedRoleShare, encounter.Totals.DamageDealt, &encounter.DPS); err != nil {
			return fmt.Errorf("encounter %d: %w", encounter.Sequence, err)
		}
		if err := semanticCheckSkillPartition(encounter.Roles, encounter.Vehicle, encounter.Completeness); err != nil {
			return fmt.Errorf("encounter %d skills: %w", encounter.Sequence, err)
		}
		if encounter.DPS.Damage != 0 && encounter.DPS.Damage != encounter.Totals.DamageDealt {
			return fmt.Errorf("encounter %d: dps damage %d differs from the total %d", encounter.Sequence, encounter.DPS.Damage, encounter.Totals.DamageDealt)
		}
	}
	if view.Timeline != nil && len(encounters) > 0 && view.Timeline.EncounterID != encounters[len(encounters)-1].EncounterID {
		return fmt.Errorf("timeline of %s beside rows of %s", view.Timeline.EncounterID, encounters[len(encounters)-1].EncounterID)
	}
	return nil
}

func semanticCaptureMatches(name, capture string) bool { return strings.Contains(name, capture) }

func TestSemanticReplayCollector(t *testing.T) {
	list := os.Getenv("WWLOGS_SEMANTIC_REPLAY_PCAPS")
	if list == "" {
		t.Skip("WWLOGS_SEMANTIC_REPLAY_PCAPS is not set")
	}
	pcaps := readReplayPCAPList(t, list)
	key, err := LoadEmbeddedPrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	masters, err := LoadGameMasterDatabase(os.Getenv("WWLOGS_SEMANTIC_REPLAY_MASTER_DB"), "zh-TW")
	if err != nil {
		t.Fatal(err)
	}
	present := map[string]bool{}
	for _, capture := range pcaps {
		present[capture.name] = true
	}
	covered := func(name string) bool {
		for capture := range present {
			if semanticCaptureMatches(capture, name) {
				return true
			}
		}
		return false
	}
	inputs := equivalenceInputs{localIP: "192.168.1.2"}
	coverage := semanticCoverage{GameVersion: CurrentGameVersion(), Captures: []semanticCoverageCapture{}, Absent: []string{}}
	for _, capture := range pcaps {
		capture := capture
		ran := semanticCoverageCapture{Name: capture.name, SHA256: semanticFileSHA256(t, capture.path), Facts: semanticFactCounts(capture.name)}
		ran.Passed = t.Run(capture.name, func(t *testing.T) {
			seen := map[uint64]*semanticEffectSeen{}
			last := time.Time{}
			var rowsErr error
			p, _ := equivalenceReplay(t, inputs, masters, key, capture.path, nil, func(index int, p *Processor) {
				if p.CurrentFrameTime.IsZero() || (!last.IsZero() && p.CurrentFrameTime.Sub(last) < 250*time.Millisecond) {
					return
				}
				last = p.CurrentFrameTime
				if err := semanticCheckRanking(p.ViewSnapshot()); err != nil && rowsErr == nil {
					rowsErr = fmt.Errorf("ranking at %s: %w", p.CurrentFrameTime.UTC().Format(time.RFC3339Nano), err)
				}
				view := p.viewEffects()
				if err := view.Counts.AccountingError(len(view.Active)); err != nil && rowsErr == nil {
					rowsErr = err
				}
				if err := semanticCheckRows(view); err != nil && rowsErr == nil {
					rowsErr = fmt.Errorf("at %s: %w", p.CurrentFrameTime.UTC().Format(time.RFC3339Nano), err)
				}
				record := func(row ViewEffectRow, polarity EffectPolarity) {
					for _, effect := range row.Effects {
						id := *effect.EffectID
						if reason, never := semanticNeverListed[id]; never && rowsErr == nil {
							rowsErr = fmt.Errorf("effect %d (%s) was listed", id, reason)
						}
						entry := seen[id]
						if entry == nil {
							entry = &semanticEffectSeen{row: polarity, polarity: effect.Polarity, target: effect.Display.Target}
							seen[id] = entry
						}
						if effect.StackCount != nil && *effect.StackCount > entry.maxStack {
							entry.maxStack = *effect.StackCount
						}
					}
				}
				record(view.Buffs, EffectPolarityBuff)
				record(view.Debuffs, EffectPolarityDebuff)
			})
			p.FinishCapture()
			if rowsErr != nil {
				t.Fatal(rowsErr)
			}
			// The listed statuses are logged for review of new facts and of failures.
			listed := make([]uint64, 0, len(seen))
			for id := range seen {
				listed = append(listed, id)
			}
			sort.Slice(listed, func(i, j int) bool { return listed[i] < listed[j] })
			for _, id := range listed {
				t.Logf("listed effect %d: row %s, polarity %s, target %s, max stack %d", id, seen[id].row, seen[id].polarity, seen[id].target, seen[id].maxStack)
			}
			for _, fact := range semanticEffectFacts {
				if !semanticCaptureMatches(capture.name, fact.capture) {
					continue
				}
				got := seen[fact.effectID]
				if got == nil {
					t.Errorf("effect %d was never listed", fact.effectID)
					continue
				}
				polarity := fact.polarity
				if polarity == "" {
					polarity = fact.row
				}
				if got.row != fact.row || got.polarity != polarity || got.target != fact.target || got.maxStack != fact.maxStack {
					t.Errorf("effect %d = %+v, want row %s polarity %s target %s max stack %d", fact.effectID, *got, fact.row, polarity, fact.target, fact.maxStack)
				}
			}
			statistics := p.DamageStatisticsSnapshot()
			if got := intervalDamageCompleteness(statistics); !got.Conserved {
				t.Errorf("interval damage is not conserved: %+v", got)
			}
			encounters := append([]EncounterSnapshot(nil), statistics.Encounters.Completed...)
			if statistics.Encounters.Current != nil {
				encounters = append(encounters, *statistics.Encounters.Current)
			}
			if semanticCaptureMatches(capture.name, global408Capture) && len(encounters) != len(semanticCompletenessFacts) {
				t.Errorf("encounters %d, want %d", len(encounters), len(semanticCompletenessFacts))
			}
			bySequence := make(map[uint64]EncounterSnapshot, len(encounters))
			for _, encounter := range encounters {
				bySequence[encounter.Sequence] = encounter
				got := encounterDamageCompleteness(encounter)
				if !got.Conserved {
					t.Errorf("encounter %d is not conserved: %+v", encounter.Sequence, got)
				}
				if got.RoleAttributionComplete != (encounter.UnassignedRole.OutgoingEvents == 0) {
					t.Errorf("encounter %d attribution does not follow its unassigned bucket: %+v", encounter.Sequence, got)
				}
			}
			for _, fact := range semanticCompletenessFacts {
				if !semanticCaptureMatches(capture.name, fact.capture) {
					continue
				}
				encounter, ok := bySequence[fact.sequence]
				if !ok {
					t.Errorf("encounter %d is missing", fact.sequence)
					continue
				}
				var vehicle int64
				if encounter.Vehicle != nil {
					vehicle = encounter.Vehicle.DamageDealt
				}
				got := encounterDamageCompleteness(encounter)
				if encounter.Totals.DamageDealt != fact.total || vehicle != fact.vehicle || got.UnknownOwnershipDamage != fact.unknownDamage || got.UnknownOwnershipEvents != fact.unknownEvents || !got.RoleAttributionComplete ||
					encounter.UnassignedRole.NegativeStatusDamage != 0 || encounter.UnassignedRole.DamageDealt != 0 {
					t.Errorf("encounter %d = total %d, vehicle %d, %+v, unassigned %+v, want %+v", fact.sequence, encounter.Totals.DamageDealt, vehicle, got, encounter.UnassignedRole, fact)
				}
				if encounter.Totals.OutgoingEvents != fact.outgoing || encounter.Totals.IncomingEvents != fact.incoming || encounter.Totals.DamageTaken != fact.taken {
					t.Errorf("encounter %d: outgoing %d, incoming %d, taken %d, want %d, %d, %d", fact.sequence, encounter.Totals.OutgoingEvents, encounter.Totals.IncomingEvents, encounter.Totals.DamageTaken, fact.outgoing, fact.incoming, fact.taken)
				}
				var status, statusTrigger, credited int64
				var accounted int64
				for _, role := range encounter.Roles {
					if want := fact.roleDamage[role.RoleID]; role.DamageDealt != want {
						t.Errorf("encounter %d: role %d damage %d, want %d", fact.sequence, role.RoleID, role.DamageDealt, want)
					}
					accounted += role.DamageDealt
					for _, row := range role.Statuses {
						if role.RoleID == fact.statusRole {
							credited += row.DamageDealt
						}
						status += row.DamageDealt
						statusTrigger += row.TriggerDamage
					}
					if role.DirectDamage+role.SummonDamage+role.StatusDamage != role.DamageDealt {
						t.Errorf("encounter %d role %d: direct %d + summon %d + status %d != %d", fact.sequence, role.RoleID, role.DirectDamage, role.SummonDamage, role.StatusDamage, role.DamageDealt)
					}
				}
				if accounted+vehicle != fact.total {
					t.Errorf("encounter %d: role and vehicle damage %d, want %d", fact.sequence, accounted+vehicle, fact.total)
				}
				if status != fact.status || credited != fact.status || statusTrigger != fact.statusTrigger {
					t.Errorf("encounter %d negative-status credit = %d (role %d: %d), forced %d, want %d forced %d", fact.sequence, status, fact.statusRole, credited, statusTrigger, fact.status, fact.statusTrigger)
				}
			}
			view := p.ViewSnapshot()
			if err := semanticCheckRanking(view); err != nil {
				t.Errorf("final ranking: %v", err)
			}
			rows := map[string]ViewSkill{}
			collect := func(roles []ViewRole) {
				for _, role := range roles {
					for _, skill := range role.Skills {
						rows[fmt.Sprintf("%d/%d", role.RoleID, skill.SkillID)] = skill
					}
				}
			}
			collect(view.Roles)
			// The capture's skill rows are logged for review of new facts, as the listed statuses are.
			for _, role := range view.Roles {
				for _, skill := range role.Skills {
					t.Logf("skill row %d/%d: %q %s/%s show %v icon %s/%d, %d in %d hits", role.RoleID, skill.SkillID, skill.Name, skill.NameStatus, skill.NameSource, skill.ShowSkillID, skill.IconKind, skill.IconID, skill.DamageDealt, skill.OutgoingEvents)
				}
				if unassigned := role.UnassignedSkill; unassigned.OutgoingEvents > 0 {
					t.Logf("skill row %d/none: %q %s/%s, %d in %d hits", role.RoleID, unassigned.Name, unassigned.NameStatus, unassigned.NameSource, unassigned.DamageDealt, unassigned.OutgoingEvents)
				}
			}
			if view.Encounters.Current != nil {
				collect(view.Encounters.Current.Roles)
			}
			for _, encounter := range view.Encounters.Recent {
				collect(encounter.Roles)
			}
			for _, fact := range semanticSkillFacts {
				if !semanticCaptureMatches(capture.name, fact.capture) {
					continue
				}
				got, ok := rows[fmt.Sprintf("%d/%d", fact.roleID, fact.skillID)]
				if !ok {
					t.Errorf("role %d has no row for skill %d", fact.roleID, fact.skillID)
					continue
				}
				if got.NameStatus != fact.status || got.NameSource != fact.source || got.ShowSkillID != fact.showID || (fact.name != "" && got.Name != fact.name) {
					t.Errorf("role %d skill %d = %q %s/%s show %v, want %q %s/%s show %v", fact.roleID, fact.skillID, got.Name, got.NameStatus, got.NameSource, got.ShowSkillID, fact.name, fact.status, fact.source, fact.showID)
				}
			}
			noSkill := map[uint64]ViewUnassignedSkill{}
			for _, role := range view.Roles {
				noSkill[role.RoleID] = role.UnassignedSkill
			}
			for _, fact := range semanticNoSkillFacts {
				if !semanticCaptureMatches(capture.name, fact.capture) {
					continue
				}
				got, ok := noSkill[fact.roleID]
				if !ok {
					t.Errorf("role %d is missing from the view", fact.roleID)
					continue
				}
				if got.Name != fact.name || got.NameStatus != "DERIVED" || got.NameSource != fact.source || got.DamageDealt != fact.damage || got.OutgoingEvents != fact.events || got.MissingSkillEvents != fact.events || got.UnnamedReason != "" {
					t.Errorf("role %d no-skill row = %q %s/%s %d/%d (%d missing) reason %q, want %+v", fact.roleID, got.Name, got.NameStatus, got.NameSource, got.DamageDealt, got.OutgoingEvents, got.MissingSkillEvents, got.UnnamedReason, fact)
				}
			}
			for key, skill := range rows {
				switch skill.NameStatus {
				case "VERIFIED":
					if skill.ShowSkillID || skill.Name == "" {
						t.Errorf("verified row %s = %+v", key, skill)
					}
				case "DERIVED":
					if !skill.ShowSkillID || skill.Name == "" || skill.NameSource == "" {
						t.Errorf("derived row %s = %+v", key, skill)
					}
				default:
					if !skill.ShowSkillID || skill.Name != "" {
						t.Errorf("unknown row %s = %+v", key, skill)
					}
				}
			}
		})
		coverage.Captures = append(coverage.Captures, ran)
	}
	var absent []string
	note := func(capture string) {
		if !covered(capture) && !slices.Contains(absent, capture) {
			absent = append(absent, capture)
		}
	}
	for _, fact := range semanticEffectFacts {
		note(fact.capture)
	}
	for _, fact := range semanticSkillFacts {
		note(fact.capture)
	}
	for _, fact := range semanticNoSkillFacts {
		note(fact.capture)
	}
	for _, fact := range semanticCompletenessFacts {
		note(fact.capture)
	}
	if len(absent) != 0 {
		t.Logf("expectations skipped, captures absent: %v", absent)
		coverage.Absent = absent
	}
	// The coverage tells the version readiness gate which Golden captures actually ran (scripts/readiness).
	if out := os.Getenv("WWLOGS_SEMANTIC_REPLAY_COVERAGE"); out != "" {
		data, err := json.MarshalIndent(coverage, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(out, append(data, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// semanticCoverage records which captures the collector ran, how many Golden facts each was checked against, and whether
// they held. Captures the facts name but the run did not have are absent.
type semanticCoverage struct {
	GameVersion string                    `json:"gameVersion"`
	Captures    []semanticCoverageCapture `json:"captures"`
	Absent      []string                  `json:"absent"`
}

type semanticCoverageCapture struct {
	Name   string         `json:"name"`
	SHA256 string         `json:"sha256"`
	Facts  map[string]int `json:"facts"`
	Passed bool           `json:"passed"`
}

// semanticFactCounts counts the Golden facts of each kind that apply to a capture.
func semanticFactCounts(name string) map[string]int {
	counts := map[string]int{}
	for _, fact := range semanticEffectFacts {
		if semanticCaptureMatches(name, fact.capture) {
			counts["effects"]++
		}
	}
	for _, fact := range semanticSkillFacts {
		if semanticCaptureMatches(name, fact.capture) {
			counts["skills"]++
		}
	}
	for _, fact := range semanticNoSkillFacts {
		if semanticCaptureMatches(name, fact.capture) {
			counts["noSkill"]++
		}
	}
	for _, fact := range semanticCompletenessFacts {
		if semanticCaptureMatches(name, fact.capture) {
			counts["completeness"]++
		}
	}
	return counts
}

func semanticFileSHA256(t *testing.T, path string) string {
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(hash.Sum(nil))
}
