package capture

import (
	"strings"
	"testing"
)

// The Global 4.0.8 login and wire anchors are from LIVE_20261222_124419.
// Both response containers were observed and 222 damage responses were
// checked against the corresponding requests independently of the decoder.
const currentTestBuild = "OS_Windows_Product_4.0.0_9908314_4.0.8_9981458"

func TestCurrentProtocolNumbersMatchTheCapturedWire(t *testing.T) {
	if CurrentGameVersion() != "4.0" || gameVersionOf(currentTestBuild) != CurrentGameVersion() {
		t.Fatalf("unexpected current game version %q", CurrentGameVersion())
	}
	for name, pair := range map[string][2]uint64{
		"ProtoKeyResponse":                         {CmdProtoKeyResponse, 112},
		"LoginRequest":                             {CmdLoginRequest, 103},
		"CheckClientPush":                          {CmdCheckClientPush, 116},
		"LoginRequest.ClientBasicInfo":             {FieldLoginRequestClientBasicInfo, 8},
		"ClientBasicInfo.ClientVersion":            {FieldClientBasicInfoClientVersion, 19},
		"CombatSendPackRequest":                    {CmdCombatSendPackRequest, 27155},
		"CombatSendPackResponse":                   {CmdCombatSendPackResponse, 28910},
		"CombatReceivePackNotify":                  {CmdCombatReceivePackNotify, 21416},
		"EntityAddNotify":                          {CmdEntityAddNotify, 23299},
		"EntityRemoveNotify":                       {CmdEntityRemoveNotify, 26467},
		"JoinSceneNotify":                          {CmdJoinSceneNotify, 28655},
		"BasicInfoNotify":                          {CmdBasicInfoNotify, 29229},
		"EntityActiveRequest":                      {CmdEntityActiveRequest, 20627},
		"EntityActiveResponse":                     {CmdEntityActiveResponse, 18089},
		"CombatSendPackRequest.Data":               {FieldCombatSendPackRequestData, 13},
		"CombatSendPackResponse.ReceivePackNotify": {FieldCombatSendPackResponseReceivePackNotify, 13},
		"DamageExecuteRequest.AttackerEntityId":    {FieldDamageExecuteRequestAttackerEntityID, 3},
		"DamageExecuteRequest.TargetEntityId":      {FieldDamageExecuteRequestTargetEntityID, 5},
		"DamageExecuteResponse.Damage":             {FieldDamageExecuteResponseDamage, 12},
	} {
		if pair[0] != pair[1] {
			t.Errorf("%s = %d, the capture carried %d", name, pair[0], pair[1])
		}
	}
}

func TestGameVersionComesFromTheFirstVersionToken(t *testing.T) {
	for text, want := range map[string]string{
		"OS_Windows_Product_3.8.0_9244589_3.8.9_9436312":  "3.8",
		"OS_Windows_Product_3.7.0_9052414_3.7.16_9131583": "3.7",
		"3.10.2":   "3.10",
		"Product":  "",
		"3.8":      "",
		"3.8.0-rc": "",
	} {
		if got := gameVersionOf(text); got != want {
			t.Fatalf("gameVersionOf(%q) = %q, want %q", text, got, want)
		}
	}
}

// Only a session that reported the current game version is decoded; nothing falls back to another numbering.
func TestProtocolSessionDecodesOnlyTheCurrentVersion(t *testing.T) {
	var session ProtocolSession
	if session.decodes(CmdCombatSendPackRequest) {
		t.Fatal("a frame before any handshake was decoded")
	}
	session.BeginSession()
	if session.decodes(CmdCombatSendPackRequest) {
		t.Fatal("a session decoded combat before reporting its version")
	}
	if !session.decodes(CmdLoginRequest) || !session.decodes(CmdCheckClientPush) {
		t.Fatal("the version reports themselves must stay readable")
	}
	session.ObserveVersion(CurrentGameVersion())
	session.ObserveVersion("3.7")
	if status, version := session.Status(); status != ProtocolStatusSupported || version != CurrentGameVersion() {
		t.Fatalf("status %s %s, want the first report to decide", status, version)
	}
	if !session.decodes(CmdCombatSendPackRequest) {
		t.Fatal("the current protocol's combat command was not decoded")
	}
	unsupportedVersions := []string{"3.7", "3.8", "3.9", "4.1"}
	for _, other := range unsupportedVersions {
		session.BeginSession()
		session.ObserveVersion(other)
		if status, version := session.Status(); status != ProtocolStatusUnsupported || version != other {
			t.Fatalf("%s: status %s %s, want unsupported", other, status, version)
		}
		if session.decodes(CmdCombatSendPackRequest) || session.Readable(CmdCombatSendPackResponse) {
			t.Fatalf("%s: a frame of another game version was decoded", other)
		}
	}
	session.BeginSession()
	for range maxPendingProtocolFrames {
		session.decodes(CmdCombatSendPackRequest)
	}
	if status, _ := session.Status(); status != ProtocolStatusUnsupported {
		t.Fatalf("a session that never reports a version stays %s", status)
	}
	if pending, unsupported := session.Counters.PendingFrames, session.Counters.UnsupportedFrames; pending != maxPendingProtocolFrames+1 || unsupported != uint64(len(unsupportedVersions)) {
		t.Fatalf("protocol counters: pending %d unsupported %d", pending, unsupported)
	}
}

// A fight sent in the current protocol is decoded end to end: pairing, attribution and the encounter.
func TestCurrentProtocolSessionDecodesTheFight(t *testing.T) {
	p, _ := initialProcessor(t)
	sendCurrentProtocolFight(t, p)
	s := p.DamageStatisticsSnapshot()
	if s.DamageDealt != 750 || s.OutgoingEvents != 2 || len(s.Roles) != 1 || s.Encounters.Current == nil || s.Encounters.Current.Totals.DamageDealt != 750 {
		t.Fatalf("current-protocol session: dealt %d events %d roles %d", s.DamageDealt, s.OutgoingEvents, len(s.Roles))
	}
	if status, version := p.Protocol.Status(); status != ProtocolStatusSupported || version != CurrentGameVersion() || p.Protocol.Counters.PendingFrames != 0 || p.Protocol.Counters.UnsupportedFrames != 0 {
		t.Fatalf("protocol session: %s %s, pending %d unsupported %d", status, version, p.Protocol.Counters.PendingFrames, p.Protocol.Counters.UnsupportedFrames)
	}
}

// sendCurrentProtocolFight sends a two-hit fight of the current protocol after the handshake of p.
func sendCurrentProtocolFight(t *testing.T, p *Processor) {
	t.Helper()
	initialEncryptedFrame(t, p, CmdBasicInfoNotify, "in", appendVarintField(nil, FieldBasicInfoNotifyID, 77), 0.1)
	initialEncryptedFrame(t, p, CmdJoinSceneNotify, "in", initialJoinBody(), 0.2)
	addTestRuntimeEntity(p, 200, func(e *RuntimeEntity) { e.EntityTypeCode, e.HasEntityType = EntityTypeMonster, true })
	initialEncryptedFrame(t, p, CmdCombatReceivePackNotify, "in", battleStateReceivePack(true, 77), 1)
	initialEncryptedFrame(t, p, CmdCombatSendPackRequest, "out", damageRequestBody(1, 100, 200), 1.1)
	initialEncryptedFrame(t, p, CmdCombatSendPackResponse, "in", damageResponseBody(1, 500), 2)
	initialEncryptedFrame(t, p, CmdCombatSendPackRequest, "out", damageRequestBody(2, 100, 200), 2.1)
	initialEncryptedFrame(t, p, CmdCombatSendPackResponse, "in", damageResponseBody(2, 250), 3)
}

// Evidence names the protocol a message was read with, the current client's, and the version gate that admitted it.
func TestEvidenceNamesTheCurrentProtocol(t *testing.T) {
	if text := ProtocolSchemaBasis(); !strings.Contains(text, CurrentProtocol()) {
		t.Fatalf("message schema basis %q does not name the current client protocol", text)
	}
	if !strings.HasSuffix(ProtocolSchemaBasis(), "game version "+CurrentGameVersion()) {
		t.Fatalf("message schema basis %q does not name the version gate", ProtocolSchemaBasis())
	}
}

// A session of any other game version is never decoded, even when its frames happen to parse under the current numbers.
func TestOtherGameVersionsAreNeverDecoded(t *testing.T) {
	for _, build := range otherVersionBuilds {
		p, _ := initialProcessorWithBuild(t, build)
		sendOtherVersionFight(t, p)
		s := p.DamageStatisticsSnapshot()
		if s.DamageDealt != 0 || s.UnattributedOutgoingDamage != 0 || p.Stats.DamageRequests != 0 || p.Stats.CandidateResponses != 0 {
			t.Fatalf("%s: a session of another game version produced combat data", build)
		}
		want := gameVersionOf(build)
		if health := p.sessionHealthSnapshot(); health.Protocol.Status != ProtocolStatusUnsupported || health.Protocol.GameVersion != want {
			t.Fatalf("%s: session health protocol %+v", build, health.Protocol)
		}
	}
}

// otherVersionBuilds are client builds of other game versions, whose frames parse under the current numbers.
var otherVersionBuilds = []string{
	"OS_Windows_Product_3.7.0_9052414_3.7.18_9350105",
	"OS_Windows_Product_3.8.0_9244589_3.8.9_9436312",
	"OS_Windows_Product_3.9.0_9999999_3.9.1_9999999",
	"OS_Windows_Product_4.1.0_0000000_4.1.1_0000000",
}

// sendOtherVersionFight sends a one-hit fight after the handshake of p.
func sendOtherVersionFight(t *testing.T, p *Processor) {
	t.Helper()
	for _, frame := range []struct {
		command   uint16
		direction string
		body      []byte
		seconds   float64
	}{
		{CmdJoinSceneNotify, "in", initialJoinBody(), 0.2},
		{CmdCombatSendPackRequest, "out", damageRequestBody(1, 100, 200), 1.1},
		{CmdCombatSendPackResponse, "in", damageResponseBody(1, 500), 2},
	} {
		initialEncryptedFrame(t, p, frame.command, frame.direction, frame.body, frame.seconds)
	}
}
