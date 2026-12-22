// Code generated from the Global 4.0.8 client's Aki.Protocol.dll (SHA-256 8c62d73e6d2cb5bb08561e21e38a408c2fa2e0b4fcf2b86f309053642876def4).
// DO NOT EDIT; regenerate it from the next client version instead.

package capture

// currentGameVersion is the major.minor game version these numbers belong to. A protocol session is decoded only
// after it reports this version (protocol_session.go); the numbers and this version change together.
const currentGameVersion = "4.0"

// currentProtocolClient names the client whose protocol metadata defines these numbers.
const currentProtocolClient = "Global 4.0.8"

// Commands of Global 4.0.8; each comment is the client's declared message name.
const (
	CmdLoginRequest                            = 103   // LoginRequest
	CmdProtoKeyResponse                        = 112   // ProtoKeyResponse
	CmdCheckClientPush                         = 116   // CheckClientPush
	CmdOrderRemoveBuffByTagsNotify             = 15046 // OrderRemoveBuffByTagsNotify
	CmdApplyBuffS2cRequestNotify               = 15053 // ApplyBuffS2cRequestNotify
	CmdAtomicProcessAddBuffRequest             = 15441 // AtomicProcessAddBuffRequest
	CmdAddSysBuffNotify                        = 15673 // AddSysBuffNotify
	CmdBuffEffectResponse                      = 16304 // BuffEffectResponse
	CmdTransformBuffStackNotify                = 16493 // TransformBuffStackNotify
	CmdBuffEffectExecuteResponse               = 16545 // BuffEffectExecuteResponse
	CmdSimpleCombatEntitySyncAttributePush     = 16555 // SimpleCombatEntitySyncAttributePush
	CmdRemoveGameplayEffectRequest             = 16588 // RemoveGameplayEffectRequest
	CmdRemoveBuffS2cResponsePush               = 16912 // RemoveBuffS2cResponsePush
	CmdEntityCommonTagNotify                   = 17049 // EntityCommonTagNotify
	CmdRemoveGameplayEffectResponse            = 17272 // RemoveGameplayEffectResponse
	CmdBuffEffectPush                          = 17489 // BuffEffectPush
	CmdSimpleCombatEntityAttributeUpdateNotify = 17508 // SimpleCombatEntityAttributeUpdateNotify
	CmdApplyBuffS2cResponsePush                = 17566 // ApplyBuffS2cResponsePush
	CmdEntityActiveResponse                    = 18089 // EntityActiveResponse
	CmdOrderApplyBuffResponse                  = 18718 // OrderApplyBuffResponse
	CmdRemoveGameplayEffectNotify              = 19056 // RemoveGameplayEffectNotify
	CmdActivateBuffNotify                      = 19074 // ActivateBuffNotify
	CmdUpdatePlayerSingleFightRoleNotify       = 19855 // UpdatePlayerSingleFightRoleNotify
	CmdApplyGameplayEffectNotify               = 20471 // ApplyGameplayEffectNotify
	CmdSimpleCombatEntityBuffLayerCountNotify  = 20573 // SimpleCombatEntityBuffLayerCountNotify
	CmdEntityActiveRequest                     = 20627 // EntityActiveRequest
	CmdEntityBuffProducerOperateRequest        = 20682 // EntityBuffProducerOperateRequest
	CmdRemoveGameplayEffectPush                = 20960 // RemoveGameplayEffectPush
	CmdOrderRemoveBuffByTagsResponse           = 20978 // OrderRemoveBuffByTagsResponse
	CmdCombatReceivePackNotify                 = 21416 // CombatReceivePackNotify
	CmdRemoveBuffByIDS2cRequestNotify          = 21537 // RemoveBuffByIdS2cRequestNotify
	CmdBuffStackCountResponse                  = 22371 // BuffStackCountResponse
	CmdBuffDurationNotify                      = 22479 // BuffDurationNotify
	cmdTimeCheckRequest                        = 22521 // TimeCheckRequest
	CmdBuffEffectRequest                       = 22540 // BuffEffectRequest
	CmdActivateBuffRequest                     = 22705 // ActivateBuffRequest
	CmdPlayerLivingStatesNotify                = 22751 // PlayerLivingStatesNotify
	CmdBuffEffectExecutePush                   = 22857 // BuffEffectExecutePush
	CmdOrderRemoveBuffByTagsRequest            = 22965 // OrderRemoveBuffByTagsRequest
	CmdApplyGameplayEffectResponse             = 22969 // ApplyGameplayEffectResponse
	CmdRemoveSysBuffNotify                     = 23107 // RemoveSysBuffNotify
	CmdEntityAddNotify                         = 23299 // EntityAddNotify
	cmdTimeStopPush                            = 23501 // TimeStopPush
	CmdChangePlayerFightRoleNotify             = 23545 // ChangePlayerFightRoleNotify
	CmdUpdateSysBuffNotify                     = 23599 // UpdateSysBuffNotify
	CmdEntityBuffProducerOperateResponse       = 23926 // EntityBuffProducerOperateResponse
	CmdUpdateSceneGroupDataNotify              = 23979 // UpdateSceneGroupDataNotify
	CmdRefreshBuffDurationPush                 = 23990 // RefreshBuffDurationPush
	CmdApplyGameplayEffectPush                 = 24034 // ApplyGameplayEffectPush
	CmdPlayerFollowerNotify                    = 24063 // PlayerFollowerNotify
	CmdOrderApplyBuffRequest                   = 24344 // OrderApplyBuffRequest
	CmdRemoveBuffByIDS2cResponsePush           = 24352 // RemoveBuffByIdS2cResponsePush
	cmdUpdateTimerInfoNotify                   = 24576 // UpdateTimerInfoNotify
	CmdBuffStackCountPush                      = 25122 // BuffStackCountPush
	CmdBuffStackCountRequest                   = 25345 // BuffStackCountRequest
	CmdEntityRemoveDynamicInteractNotify       = 25446 // EntityRemoveDynamicInteractNotify
	CmdRemoveBuffS2cRequestNotify              = 25549 // RemoveBuffS2cRequestNotify
	CmdOrderApplyBuffNotify                    = 25587 // OrderApplyBuffNotify
	CmdEntityBuffProducerRequest               = 25804 // EntityBuffProducerRequest
	cmdTimeCheckResponse                       = 25841 // TimeCheckResponse
	CmdMovePackagePush                         = 26098 // MovePackagePush
	CmdActivateBuffResponse                    = 26134 // ActivateBuffResponse
	CmdAtomicProcessRemoveBuffRequest          = 26189 // AtomicProcessRemoveBuffRequest
	CmdEntityRemoveNotify                      = 26467 // EntityRemoveNotify
	CmdAtomicProcessAddBuffResponse            = 26690 // AtomicProcessAddBuffResponse
	CmdActivateBuffPush                        = 26852 // ActivateBuffPush
	CmdOrderRemoveBuffResponse                 = 26939 // OrderRemoveBuffResponse
	CmdCombatSendPackRequest                   = 27155 // CombatSendPackRequest
	CmdBuffEffectExecuteRequest                = 27205 // BuffEffectExecuteRequest
	CmdDamageExecuteRequest                    = 27391 // DamageExecuteRequest
	CmdOrderRemoveBuffRequest                  = 27441 // OrderRemoveBuffRequest
	CmdAtomicProcessRemoveBuffResponse         = 27504 // AtomicProcessRemoveBuffResponse
	CmdEntityStateReadyNotify                  = 27538 // EntityStateReadyNotify
	CmdOrderRemoveBuffNotify                   = 28617 // OrderRemoveBuffNotify
	CmdJoinSceneNotify                         = 28655 // JoinSceneNotify
	CmdUpdatePlayerAllFightRoleNotify          = 28851 // UpdatePlayerAllFightRoleNotify
	CmdUpdatePlayersFightRolesInfoNotify       = 28862 // UpdatePlayersFightRolesInfoNotify
	CmdCombatSendPackResponse                  = 28910 // CombatSendPackResponse
	CmdApplyGameplayEffectRequest              = 28938 // ApplyGameplayEffectRequest
	CmdBuffStackCountNotify                    = 29022 // BuffStackCountNotify
	CmdBasicInfoNotify                         = 29229 // BasicInfoNotify
	CmdPhantomAttrRecommendResponse            = 29292 // PhantomAttrRecommendResponse
	CmdEntityBuffProducerResponse              = 29668 // EntityBuffProducerResponse
	CmdRemoveBuffByServerIDS2cRequestNotify    = 29745 // RemoveBuffByServerIdS2cRequestNotify
	CmdSimpleCombatEntityBuffUpdateNotify      = 29769 // SimpleCombatEntityBuffUpdateNotify
)

// Fields of Global 4.0.8, by message; each comment is the client's declared message and property name.
const (
	// ActivateBuffNotify (Aki.Protocol)
	FieldActivateBuffNotifyOn     = 3 // ActivateBuffNotify.On
	FieldActivateBuffNotifyHandle = 8 // ActivateBuffNotify.Handle

	// ApplyBuffS2cRequestNotify (Aki.Protocol)
	fieldApplyBuffS2cRequestNotifyStackCount   = 1  // ApplyBuffS2cRequestNotify.StackCount
	fieldApplyBuffS2cRequestNotifyDuration     = 2  // ApplyBuffS2cRequestNotify.Duration
	fieldApplyBuffS2cRequestNotifyIsIterable   = 5  // ApplyBuffS2cRequestNotify.IsIterable
	fieldApplyBuffS2cRequestNotifyLevel        = 6  // ApplyBuffS2cRequestNotify.Level
	fieldApplyBuffS2cRequestNotifyApplyType    = 7  // ApplyBuffS2cRequestNotify.ApplyType
	fieldApplyBuffS2cRequestNotifyServerID     = 8  // ApplyBuffS2cRequestNotify.ServerId
	FieldApplyBuffS2cRequestNotifyInstigatorID = 9  // ApplyBuffS2cRequestNotify.InstigatorId
	FieldApplyBuffS2cRequestNotifyID           = 10 // ApplyBuffS2cRequestNotify.Id
	fieldApplyBuffS2cRequestNotifyReason       = 13 // ApplyBuffS2cRequestNotify.Reason

	// ApplyBuffS2cResponsePush (Aki.Protocol)
	fieldApplyBuffS2cResponsePushIsActive  = 2  // ApplyBuffS2cResponsePush.IsActive
	fieldApplyBuffS2cResponsePushHandle    = 12 // ApplyBuffS2cResponsePush.Handle
	fieldApplyBuffS2cResponsePushErrorCode = 15 // ApplyBuffS2cResponsePush.ErrorCode

	// ApplyGameplayEffectNotify (Aki.Protocol)
	FieldApplyGameplayEffectNotifyInstigatorID = 1  // ApplyGameplayEffectNotify.InstigatorId
	fieldApplyGameplayEffectNotifyLevel        = 2  // ApplyGameplayEffectNotify.Level
	FieldApplyGameplayEffectNotifyDuration     = 3  // ApplyGameplayEffectNotify.Duration
	FieldApplyGameplayEffectNotifyStackCount   = 6  // ApplyGameplayEffectNotify.StackCount
	fieldApplyGameplayEffectNotifyServerID     = 7  // ApplyGameplayEffectNotify.ServerId
	FieldApplyGameplayEffectNotifyHandle       = 8  // ApplyGameplayEffectNotify.Handle
	FieldApplyGameplayEffectNotifyID           = 9  // ApplyGameplayEffectNotify.Id
	fieldApplyGameplayEffectNotifyIsActive     = 10 // ApplyGameplayEffectNotify.IsActive
	FieldApplyGameplayEffectNotifyEntityID     = 12 // ApplyGameplayEffectNotify.EntityId
	fieldApplyGameplayEffectNotifyApplyType    = 13 // ApplyGameplayEffectNotify.ApplyType
	FieldApplyGameplayEffectNotifyConfBuffID   = 14 // ApplyGameplayEffectNotify.ConfBuffId
	FieldApplyGameplayEffectNotifyLeftDuration = 15 // ApplyGameplayEffectNotify.LeftDuration

	// ApplyGameplayEffectPush (Aki.Protocol)
	fieldApplyGameplayEffectPushLevel        = 1  // ApplyGameplayEffectPush.Level
	FieldApplyGameplayEffectPushStackCount   = 2  // ApplyGameplayEffectPush.StackCount
	FieldApplyGameplayEffectPushInstigatorID = 3  // ApplyGameplayEffectPush.InstigatorId
	fieldApplyGameplayEffectPushIsActive     = 4  // ApplyGameplayEffectPush.IsActive
	FieldApplyGameplayEffectPushReason       = 6  // ApplyGameplayEffectPush.Reason
	fieldApplyGameplayEffectPushServerID     = 7  // ApplyGameplayEffectPush.ServerId
	FieldApplyGameplayEffectPushID           = 8  // ApplyGameplayEffectPush.Id
	FieldApplyGameplayEffectPushHandle       = 10 // ApplyGameplayEffectPush.Handle
	fieldApplyGameplayEffectPushConfBuffID   = 11 // ApplyGameplayEffectPush.ConfBuffId
	fieldApplyGameplayEffectPushApplyType    = 13 // ApplyGameplayEffectPush.ApplyType
	FieldApplyGameplayEffectPushDuration     = 14 // ApplyGameplayEffectPush.Duration

	// AttributeChangedNotify (Aki.Protocol)
	FieldAttributeChangedNotifyAttributes = 14 // AttributeChangedNotify.Attributes

	// BasicInfoNotify (Aki.Protocol)
	FieldBasicInfoNotifyID = 7 // BasicInfoNotify.Id

	// BuffDurationNotify (Aki.Protocol)
	FieldBuffDurationNotifyLeftDuration = 1  // BuffDurationNotify.LeftDuration
	FieldBuffDurationNotifyHandleID     = 6  // BuffDurationNotify.HandleId
	FieldBuffDurationNotifyDuration     = 13 // BuffDurationNotify.Duration

	// BuffStackCountNotify (Aki.Protocol)
	FieldBuffStackCountNotifyLeftDuration       = 1  // BuffStackCountNotify.LeftDuration
	FieldBuffStackCountNotifyNewStackCount      = 2  // BuffStackCountNotify.NewStackCount
	FieldBuffStackCountNotifyInstigatorID       = 5  // BuffStackCountNotify.InstigatorId
	FieldBuffStackCountNotifyDuration           = 6  // BuffStackCountNotify.Duration
	FieldBuffStackCountNotifyHandleID           = 7  // BuffStackCountNotify.HandleId
	fieldBuffStackCountNotifyNotRefreshPeriod   = 13 // BuffStackCountNotify.NotRefreshPeriod
	fieldBuffStackCountNotifyNotRefreshDuration = 15 // BuffStackCountNotify.NotRefreshDuration

	// BuffStackCountPush (Aki.Protocol)
	FieldBuffStackCountPushNewStackCount      = 2  // BuffStackCountPush.NewStackCount
	fieldBuffStackCountPushReason             = 3  // BuffStackCountPush.Reason
	fieldBuffStackCountPushNotRefreshPeriod   = 6  // BuffStackCountPush.NotRefreshPeriod
	FieldBuffStackCountPushDuration           = 7  // BuffStackCountPush.Duration
	FieldBuffStackCountPushNotRefreshDuration = 10 // BuffStackCountPush.NotRefreshDuration
	FieldBuffStackCountPushInstigatorID       = 11 // BuffStackCountPush.InstigatorId
	FieldBuffStackCountPushHandleID           = 12 // BuffStackCountPush.HandleId
	fieldBuffStackCountPushIsPrematureRemoval = 13 // BuffStackCountPush.IsPrematureRemoval

	// ChangeStateNotify (Aki.Protocol)
	FieldChangeStateNotifyFromState = 6  // ChangeStateNotify.FromState
	FieldChangeStateNotifyFsmID     = 9  // ChangeStateNotify.FsmId
	FieldChangeStateNotifyToState   = 11 // ChangeStateNotify.ToState

	// ClientBasicInfo (Aki.Protocol)
	FieldClientBasicInfoClientVersion = 19 // ClientBasicInfo.ClientVersion

	// ClientCurrentRoleReportPush (Aki.Protocol)
	FieldClientCurrentRoleReportPushCurrentRoleID   = 5 // ClientCurrentRoleReportPush.CurrentRoleId
	FieldClientCurrentRoleReportPushCurrentEntityID = 8 // ClientCurrentRoleReportPush.CurrentEntityId

	// CombatCommon (Aki.Protocol)
	FieldCombatCommonPreMessageID = 1 // CombatCommon.PreMessageId
	FieldCombatCommonMessageID    = 2 // CombatCommon.MessageId
	fieldCombatCommonOriginator   = 3 // CombatCommon.Originator
	fieldCombatCommonTimeStamp    = 4 // CombatCommon.TimeStamp
	FieldCombatCommonEntityID     = 5 // CombatCommon.EntityId

	// CombatNotifyData (Aki.Protocol.CombatMessage)
	FieldCombatNotifyDataCombatCommon                   = 1  // CombatNotifyData.CombatCommon
	FieldCombatNotifyDataDamageExecuteNotify            = 4  // CombatNotifyData.DamageExecuteNotify
	FieldCombatNotifyDataApplyGameplayEffectNotify      = 5  // CombatNotifyData.ApplyGameplayEffectNotify
	FieldCombatNotifyDataRemoveGameplayEffectNotify     = 6  // CombatNotifyData.RemoveGameplayEffectNotify
	FieldCombatNotifyDataAttributeChangedNotify         = 22 // CombatNotifyData.AttributeChangedNotify
	FieldCombatNotifyDataActivateBuffNotify             = 29 // CombatNotifyData.ActivateBuffNotify
	FieldCombatNotifyDataChangeStateNotify              = 38 // CombatNotifyData.ChangeStateNotify
	FieldCombatNotifyDataBuffStackCountNotify           = 41 // CombatNotifyData.BuffStackCountNotify
	FieldCombatNotifyDataApplyBuffS2CRequestNotify      = 53 // CombatNotifyData.ApplyBuffS2CRequestNotify
	fieldCombatNotifyDataRemoveBuffS2CRequestNotify     = 54 // CombatNotifyData.RemoveBuffS2CRequestNotify
	FieldCombatNotifyDataRecoverPropChangedNotify       = 58 // CombatNotifyData.RecoverPropChangedNotify
	FieldCombatNotifyDataRemoveBuffByIDS2CRequestNotify = 59 // CombatNotifyData.RemoveBuffByIdS2CRequestNotify
	FieldCombatNotifyDataPlayerBattleStateChangeNotify  = 62 // CombatNotifyData.PlayerBattleStateChangeNotify
	FieldCombatNotifyDataBuffDurationNotify             = 73 // CombatNotifyData.BuffDurationNotify

	// CombatPushData (Aki.Protocol.CombatMessage)
	FieldCombatPushDataCombatCommon                  = 1  // CombatPushData.CombatCommon
	fieldCombatPushDataApplyBuffS2CResponsePush      = 4  // CombatPushData.ApplyBuffS2CResponsePush
	fieldCombatPushDataRemoveBuffByIDS2CResponsePush = 6  // CombatPushData.RemoveBuffByIdS2CResponsePush
	FieldCombatPushDataApplyGameplayEffectPush       = 9  // CombatPushData.ApplyGameplayEffectPush
	FieldCombatPushDataRemoveGameplayEffectPush      = 10 // CombatPushData.RemoveGameplayEffectPush
	FieldCombatPushDataEndSkillPush                  = 12 // CombatPushData.EndSkillPush
	FieldCombatPushDataBuffStackCountPush            = 37 // CombatPushData.BuffStackCountPush
	fieldCombatPushDataRTimeStopPush                 = 47 // CombatPushData.RTimeStopPush
	FieldCombatPushDataClientCurrentRoleReportPush   = 56 // CombatPushData.ClientCurrentRoleReportPush

	// CombatReceiveData (Aki.Protocol.CombatMessage)
	FieldCombatReceiveDataCombatNotifyData   = 2 // CombatReceiveData.CombatNotifyData
	FieldCombatReceiveDataCombatResponseData = 3 // CombatReceiveData.CombatResponseData

	// CombatReceivePackNotify (Aki.Protocol.CombatMessage)
	FieldCombatReceivePackNotifyData = 11 // CombatReceivePackNotify.Data

	// CombatRequestData (Aki.Protocol.CombatMessage)
	FieldCombatRequestDataRequestID            = 2 // CombatRequestData.RequestId
	FieldCombatRequestDataDamageExecuteRequest = 5 // CombatRequestData.DamageExecuteRequest

	// CombatResponseData (Aki.Protocol.CombatMessage)
	FieldCombatResponseDataRequestID             = 2 // CombatResponseData.RequestId
	FieldCombatResponseDataDamageExecuteResponse = 5 // CombatResponseData.DamageExecuteResponse

	// CombatSendData (Aki.Protocol.CombatMessage)
	FieldCombatSendDataPush    = 2 // CombatSendData.Push
	FieldCombatSendDataRequest = 3 // CombatSendData.Request

	// CombatSendPackRequest (Aki.Protocol.CombatMessage)
	FieldCombatSendPackRequestData = 13 // CombatSendPackRequest.Data

	// CombatSendPackResponse (Aki.Protocol.CombatMessage)
	FieldCombatSendPackResponseReceivePackNotify = 13 // CombatSendPackResponse.ReceivePackNotify

	// ConcomitantsComponentPb (Aki.Protocol)
	fieldConcomitantsComponentPbVisionEntityIDs = 1 // ConcomitantsComponentPb.VisionEntityIds
	fieldConcomitantsComponentPbCustomEntityIDs = 2 // ConcomitantsComponentPb.CustomEntityIds
	fieldConcomitantsComponentPbPhantomRoleEid  = 3 // ConcomitantsComponentPb.PhantomRoleEid
	fieldConcomitantsComponentPbWeakVisionEid   = 4 // ConcomitantsComponentPb.WeakVisionEid

	// DamageContext (Aki.Protocol)
	FieldDamageContextSourceType     = 1 // DamageContext.SourceType
	FieldDamageContextBulletID       = 2 // DamageContext.BulletId
	FieldDamageContextBulletTags     = 3 // DamageContext.BulletTags
	FieldDamageContextSkillID        = 4 // DamageContext.SkillId
	FieldDamageContextSkillMessageID = 5 // DamageContext.SkillMessageId

	// DamageExecuteNotify (Aki.Protocol)
	FieldDamageExecuteNotifySkillLevel        = 2   // DamageExecuteNotify.SkillLevel
	FieldDamageExecuteNotifyKillerEntityID    = 14  // DamageExecuteNotify.KillerEntityId
	FieldDamageExecuteNotifyAttackerEntityID  = 17  // DamageExecuteNotify.AttackerEntityId
	FieldDamageExecuteNotifyTargetEntityID    = 39  // DamageExecuteNotify.TargetEntityId
	FieldDamageExecuteNotifyPartID            = 46  // DamageExecuteNotify.PartId
	FieldDamageExecuteNotifyElementType       = 86  // DamageExecuteNotify.ElementType
	FieldDamageExecuteNotifyShieldCoverDamage = 93  // DamageExecuteNotify.ShieldCoverDamage
	FieldDamageExecuteNotifyImmuneType        = 110 // DamageExecuteNotify.ImmuneType
	FieldDamageExecuteNotifyChangeWeakness    = 158 // DamageExecuteNotify.ChangeWeakness
	FieldDamageExecuteNotifyDamage            = 176 // DamageExecuteNotify.Damage
	FieldDamageExecuteNotifyChangeLife        = 195 // DamageExecuteNotify.ChangeLife
	FieldDamageExecuteNotifyDamageContext     = 202 // DamageExecuteNotify.DamageContext
	FieldDamageExecuteNotifyDamageID          = 235 // DamageExecuteNotify.DamageId
	FieldDamageExecuteNotifyIsCrit            = 246 // DamageExecuteNotify.IsCrit
	FieldDamageExecuteNotifyKilledTarget      = 250 // DamageExecuteNotify.KilledTarget

	// DamageExecuteRequest (Aki.Protocol)
	FieldDamageExecuteRequestAttackerEntityID = 3  // DamageExecuteRequest.AttackerEntityId
	FieldDamageExecuteRequestPartID           = 4  // DamageExecuteRequest.PartId
	FieldDamageExecuteRequestTargetEntityID   = 5  // DamageExecuteRequest.TargetEntityId
	fieldDamageExecuteRequestDamageContext    = 8  // DamageExecuteRequest.DamageContext
	fieldDamageExecuteRequestSkillLevel       = 10 // DamageExecuteRequest.SkillLevel
	FieldDamageExecuteRequestDamageID         = 11 // DamageExecuteRequest.DamageId

	// DamageExecuteResponse (Aki.Protocol)
	FieldDamageExecuteResponseChangeLife = 1  // DamageExecuteResponse.ChangeLife
	FieldDamageExecuteResponseErrorCode  = 4  // DamageExecuteResponse.ErrorCode
	FieldDamageExecuteResponseImmuneType = 6  // DamageExecuteResponse.ImmuneType
	FieldDamageExecuteResponseDamage     = 12 // DamageExecuteResponse.Damage
	FieldDamageExecuteResponseIsCrit     = 14 // DamageExecuteResponse.IsCrit

	// DependenceComponentPb (Aki.Protocol)
	FieldDependenceComponentPbDependenceEntityIDs = 1 // DependenceComponentPb.DependenceEntityIds

	// DynamicEntityInformation (Aki.Protocol)
	fieldDynamicEntityInformationID           = 1  // DynamicEntityInformation.Id
	fieldDynamicEntityInformationEntityType   = 2  // DynamicEntityInformation.EntityType
	fieldDynamicEntityInformationConfigID     = 3  // DynamicEntityInformation.ConfigId
	fieldDynamicEntityInformationPlayerID     = 4  // DynamicEntityInformation.PlayerId
	fieldDynamicEntityInformationOwnerID      = 5  // DynamicEntityInformation.OwnerId
	fieldDynamicEntityInformationSummonInfo   = 31 // DynamicEntityInformation.SummonInfo
	fieldDynamicEntityInformationComponentPbs = 32 // DynamicEntityInformation.ComponentPbs

	// EndSkillPush (Aki.Protocol)
	FieldEndSkillPushUseSkillInfo = 11 // EndSkillPush.UseSkillInfo

	// EntityActiveRequest (Aki.Protocol)
	FieldEntityActiveRequestEntityID = 2 // EntityActiveRequest.EntityId

	// EntityActiveResponse (Aki.Protocol)
	FieldEntityActiveResponseComponentPbs = 10 // EntityActiveResponse.ComponentPbs

	// EntityAddNotify (Aki.Protocol)
	FieldEntityAddNotifyEntityPbs = 5  // EntityAddNotify.EntityPbs
	FieldEntityAddNotifyIsAdd     = 13 // EntityAddNotify.IsAdd

	// EntityCommonTagNotify (Aki.Protocol)
	FieldEntityCommonTagNotifyID = 8 // EntityCommonTagNotify.Id

	// EntityComponentPb (Aki.Protocol)
	FieldEntityComponentPbSummonerComponent             = 4  // EntityComponentPb.SummonerComponent
	FieldEntityComponentPbPartComponent                 = 5  // EntityComponentPb.PartComponent
	FieldEntityComponentPbFightBuffComponent            = 15 // EntityComponentPb.FightBuffComponent
	FieldEntityComponentPbMonsterCaptureComponent       = 18 // EntityComponentPb.MonsterCaptureComponent
	fieldEntityComponentPbConcomitantsComponentPb       = 25 // EntityComponentPb.ConcomitantsComponentPb
	fieldEntityComponentPbEntityFsmComponentPb          = 28 // EntityComponentPb.EntityFsmComponentPb
	fieldEntityComponentPbPlayerFollowerSelfComponentPb = 42 // EntityComponentPb.PlayerFollowerSelfComponentPb
	FieldEntityComponentPbDependenceComponentPb         = 50 // EntityComponentPb.DependenceComponentPb
	fieldEntityComponentPbPlayerFollowersComponentPb    = 53 // EntityComponentPb.PlayerFollowersComponentPb
	fieldEntityComponentPbFollowEntityComponentPb       = 85 // EntityComponentPb.FollowEntityComponentPb

	// EntityFsmComponentPb (Aki.Protocol)
	fieldEntityFsmComponentPbHashCode       = 2 // EntityFsmComponentPb.HashCode
	fieldEntityFsmComponentPbCommonHashCode = 3 // EntityFsmComponentPb.CommonHashCode

	// EntityPb (Aki.Protocol)
	FieldEntityPbID           = 1  // EntityPb.Id
	FieldEntityPbConfigID     = 2  // EntityPb.ConfigId
	FieldEntityPbConfigType   = 3  // EntityPb.ConfigType
	fieldEntityPbEntityType   = 4  // EntityPb.EntityType
	fieldEntityPbPlayerID     = 10 // EntityPb.PlayerId
	FieldEntityPbComponentPbs = 11 // EntityPb.ComponentPbs
	fieldEntityPbPrefabID     = 17 // EntityPb.PrefabId
	fieldEntityPbOwnerIncID   = 21 // EntityPb.OwnerIncId
	fieldEntityPbRoleSkinID   = 23 // EntityPb.RoleSkinId

	// EntityRemoveDynamicInteractNotify (Aki.Protocol)
	FieldEntityRemoveDynamicInteractNotifyEntityID = 1 // EntityRemoveDynamicInteractNotify.EntityId

	// EntityRemoveInfo (Aki.Protocol)
	FieldEntityRemoveInfoEntityID = 1 // EntityRemoveInfo.EntityId

	// EntityRemoveNotify (Aki.Protocol)
	FieldEntityRemoveNotifyRemoveInfos = 2 // EntityRemoveNotify.RemoveInfos
	FieldEntityRemoveNotifyIsRemove    = 4 // EntityRemoveNotify.IsRemove

	// EntityStateReadyNotify (Aki.Protocol)
	FieldEntityStateReadyNotifyEntityID = 3 // EntityStateReadyNotify.EntityId

	// FightBuffComponentPb (Aki.Protocol)
	FieldFightBuffComponentPbFightBuffInfos = 1 // FightBuffComponentPb.FightBuffInfos

	// FightBuffEffectContext (Aki.Protocol)
	FieldFightBuffEffectContextLeftCooldown = 1 // FightBuffEffectContext.LeftCooldown

	// FightBuffInformation (Aki.Protocol)
	FieldFightBuffInformationHandleID     = 1  // FightBuffInformation.HandleId
	FieldFightBuffInformationBuffID       = 2  // FightBuffInformation.BuffId
	FieldFightBuffInformationLevel        = 3  // FightBuffInformation.Level
	FieldFightBuffInformationStackCount   = 4  // FightBuffInformation.StackCount
	FieldFightBuffInformationInstigatorID = 5  // FightBuffInformation.InstigatorId
	FieldFightBuffInformationEntityID     = 6  // FightBuffInformation.EntityId
	FieldFightBuffInformationApplyType    = 7  // FightBuffInformation.ApplyType
	FieldFightBuffInformationDuration     = 8  // FightBuffInformation.Duration
	FieldFightBuffInformationLeftDuration = 9  // FightBuffInformation.LeftDuration
	FieldFightBuffInformationContext      = 10 // FightBuffInformation.Context
	FieldFightBuffInformationIsActive     = 11 // FightBuffInformation.IsActive
	fieldFightBuffInformationServerID     = 12 // FightBuffInformation.ServerId
	fieldFightBuffInformationMessageID    = 13 // FightBuffInformation.MessageId
	FieldFightBuffInformationConfBuffID   = 14 // FightBuffInformation.ConfBuffId

	// FollowEntityComponentPb (Aki.Protocol)
	fieldFollowEntityComponentPbEntityID = 1 // FollowEntityComponentPb.EntityId

	// GameplayAttributeData (Aki.Protocol)
	FieldGameplayAttributeDataBaseValue     = 1 // GameplayAttributeData.BaseValue
	FieldGameplayAttributeDataCurrentValue  = 2 // GameplayAttributeData.CurrentValue
	FieldGameplayAttributeDataAttributeType = 3 // GameplayAttributeData.AttributeType

	// JoinSceneNotify (Aki.Protocol)
	FieldJoinSceneNotifySceneInfo = 11 // JoinSceneNotify.SceneInfo

	// LoginRequest (Aki.Protocol)
	FieldLoginRequestClientBasicInfo = 8 // LoginRequest.ClientBasicInfo

	// MonsterCaptureComponentPb (Aki.Protocol)
	FieldMonsterCaptureComponentPbTemplateID = 1 // MonsterCaptureComponentPb.TemplateId
	fieldMonsterCaptureComponentPbEntityID   = 2 // MonsterCaptureComponentPb.EntityId
	FieldMonsterCaptureComponentPbMonsterID  = 3 // MonsterCaptureComponentPb.MonsterId

	// MovePackagePush (Aki.Protocol)
	FieldMovePackagePushSceneOwnerID   = 10 // MovePackagePush.SceneOwnerId
	FieldMovePackagePushMovingEntities = 14 // MovePackagePush.MovingEntities

	// MovingEntityData (Aki.Protocol)
	FieldMovingEntityDataEntityID   = 1 // MovingEntityData.EntityId
	FieldMovingEntityDataOriginator = 2 // MovingEntityData.Originator

	// PartComponentPb (Aki.Protocol)
	FieldPartComponentPbPartLifeInfos = 1 // PartComponentPb.PartLifeInfos

	// PartInformation (Aki.Protocol)
	FieldPartInformationPartID    = 1 // PartInformation.PartId
	FieldPartInformationLifeMax   = 3 // PartInformation.LifeMax
	FieldPartInformationActivated = 4 // PartInformation.Activated
	FieldPartInformationPartTag   = 5 // PartInformation.PartTag

	// PlayerBattleStateChangeNotify (Aki.Protocol)
	FieldPlayerBattleStateChangeNotifyPlayerID = 1 // PlayerBattleStateChangeNotify.PlayerId
	FieldPlayerBattleStateChangeNotifyInBattle = 9 // PlayerBattleStateChangeNotify.InBattle

	// PlayerFollowerNotify (Aki.Protocol.Summon)
	FieldPlayerFollowerNotifyListPlayerFollowerPb = 13 // PlayerFollowerNotify.ListPlayerFollowerPb
	FieldPlayerFollowerNotifyPlayerID             = 14 // PlayerFollowerNotify.PlayerId

	// PlayerFollowerPb (Aki.Protocol.Summon)
	FieldPlayerFollowerPbType     = 1 // PlayerFollowerPb.Type
	FieldPlayerFollowerPbEntityID = 2 // PlayerFollowerPb.EntityId

	// PlayerFollowerSelfComponentPb (Aki.Protocol.Summon)
	fieldPlayerFollowerSelfComponentPbPlayerEntityID = 1 // PlayerFollowerSelfComponentPb.PlayerEntityId
	fieldPlayerFollowerSelfComponentPbSummonConfigID = 2 // PlayerFollowerSelfComponentPb.SummonConfigId

	// PlayerFollowersComponentPb (Aki.Protocol.Summon)
	fieldPlayerFollowersComponentPbListPlayerFollowerPb = 1 // PlayerFollowersComponentPb.ListPlayerFollowerPb

	// PlayerSceneAoiData (Aki.Protocol)
	fieldPlayerSceneAoiDataDynamicEntityList = 1 // PlayerSceneAoiData.DynamicEntityList
	FieldPlayerSceneAoiDataEntities          = 3 // PlayerSceneAoiData.Entities

	// PlayerSceneGroupData (Aki.Protocol)
	FieldPlayerSceneGroupDataFightRoleInfos = 2 // PlayerSceneGroupData.FightRoleInfos

	// PlayerSceneGroupDataList (Aki.Protocol)
	fieldPlayerSceneGroupDataListPlayerID             = 1 // PlayerSceneGroupDataList.PlayerId
	fieldPlayerSceneGroupDataListPlayerSceneGroupData = 2 // PlayerSceneGroupDataList.PlayerSceneGroupData

	// ProtoKeyResponse (Aki.Protocol)
	FieldProtoKeyResponseType = 2 // ProtoKeyResponse.Type
	FieldProtoKeyResponseKey  = 3 // ProtoKeyResponse.Key

	// RTimeStopPush (Aki.Protocol)
	fieldRTimeStopPushDilation = 5  // RTimeStopPush.Dilation
	fieldRTimeStopPushDuration = 11 // RTimeStopPush.Duration

	// RecoverAttr (Aki.Protocol)
	FieldRecoverAttrAttrID       = 1 // RecoverAttr.AttrId
	FieldRecoverAttrRatio        = 2 // RecoverAttr.Ratio
	FieldRecoverAttrMaxValue     = 4 // RecoverAttr.MaxValue
	FieldRecoverAttrCurrentValue = 5 // RecoverAttr.CurrentValue

	// RecoverPropChangedNotify (Aki.Protocol)
	FieldRecoverPropChangedNotifyAttributes = 4 // RecoverPropChangedNotify.Attributes

	// RemoveBuffByIdS2cRequestNotify (Aki.Protocol)
	fieldRemoveBuffByIDS2cRequestNotifyStackCount   = 2  // RemoveBuffByIdS2cRequestNotify.StackCount
	fieldRemoveBuffByIDS2cRequestNotifyReason       = 4  // RemoveBuffByIdS2cRequestNotify.Reason
	FieldRemoveBuffByIDS2cRequestNotifyBuffID       = 10 // RemoveBuffByIdS2cRequestNotify.BuffId
	FieldRemoveBuffByIDS2cRequestNotifyInstigatorID = 15 // RemoveBuffByIdS2cRequestNotify.InstigatorId

	// RemoveBuffByIdS2cResponsePush (Aki.Protocol)
	fieldRemoveBuffByIDS2cResponsePushErrorCode = 10 // RemoveBuffByIdS2cResponsePush.ErrorCode

	// RemoveBuffS2cRequestNotify (Aki.Protocol)
	fieldRemoveBuffS2cRequestNotifyReason       = 2  // RemoveBuffS2cRequestNotify.Reason
	fieldRemoveBuffS2cRequestNotifyHandle       = 5  // RemoveBuffS2cRequestNotify.Handle
	fieldRemoveBuffS2cRequestNotifyInstigatorID = 10 // RemoveBuffS2cRequestNotify.InstigatorId
	fieldRemoveBuffS2cRequestNotifyStackCount   = 11 // RemoveBuffS2cRequestNotify.StackCount

	// RemoveGameplayEffectNotify (Aki.Protocol)
	FieldRemoveGameplayEffectNotifyHandle       = 10 // RemoveGameplayEffectNotify.Handle
	FieldRemoveGameplayEffectNotifyEntityID     = 11 // RemoveGameplayEffectNotify.EntityId
	FieldRemoveGameplayEffectNotifyInstigatorID = 15 // RemoveGameplayEffectNotify.InstigatorId

	// RemoveGameplayEffectPush (Aki.Protocol)
	FieldRemoveGameplayEffectPushEntityID           = 3  // RemoveGameplayEffectPush.EntityId
	FieldRemoveGameplayEffectPushIsPrematureRemoval = 4  // RemoveGameplayEffectPush.IsPrematureRemoval
	fieldRemoveGameplayEffectPushInstigatorID       = 5  // RemoveGameplayEffectPush.InstigatorId
	fieldRemoveGameplayEffectPushReason             = 10 // RemoveGameplayEffectPush.Reason
	FieldRemoveGameplayEffectPushHandle             = 11 // RemoveGameplayEffectPush.Handle

	// SceneInformation (Aki.Protocol)
	fieldSceneInformationInstanceID        = 2  // SceneInformation.InstanceId
	FieldSceneInformationPlayerInfos       = 4  // SceneInformation.PlayerInfos
	fieldSceneInformationDynamicEntityList = 5  // SceneInformation.DynamicEntityList
	fieldSceneInformationAoiData           = 11 // SceneInformation.AoiData
	fieldSceneInformationSceneEntityID     = 24 // SceneInformation.SceneEntityId

	// ScenePlayerInformation (Aki.Protocol)
	FieldScenePlayerInformationPlayerID             = 1  // ScenePlayerInformation.PlayerId
	FieldScenePlayerInformationPlayerSceneGroupData = 11 // ScenePlayerInformation.PlayerSceneGroupData

	// SceneRoleInformation (Aki.Protocol)
	FieldSceneRoleInformationRoleID   = 1 // SceneRoleInformation.RoleId
	FieldSceneRoleInformationEntityID = 2 // SceneRoleInformation.EntityId

	// SimpleCombatEntityBuffLayerCountNotify (Aki.Protocol)
	fieldSimpleCombatEntityBuffLayerCountNotifyLayerCount = 1  // SimpleCombatEntityBuffLayerCountNotify.LayerCount
	fieldSimpleCombatEntityBuffLayerCountNotifyBuffID     = 9  // SimpleCombatEntityBuffLayerCountNotify.BuffId
	fieldSimpleCombatEntityBuffLayerCountNotifyEntityID   = 15 // SimpleCombatEntityBuffLayerCountNotify.EntityId

	// SimpleCombatEntityBuffUpdateNotify (Aki.Protocol)
	fieldSimpleCombatEntityBuffUpdateNotifyBuffID    = 4  // SimpleCombatEntityBuffUpdateNotify.BuffId
	fieldSimpleCombatEntityBuffUpdateNotifyIsBuffAdd = 11 // SimpleCombatEntityBuffUpdateNotify.IsBuffAdd
	FieldSimpleCombatEntityBuffUpdateNotifyEntityID  = 13 // SimpleCombatEntityBuffUpdateNotify.EntityId

	// SummonInfo (Aki.Protocol)
	fieldSummonInfoSummonCfgID   = 1 // SummonInfo.SummonCfgId
	fieldSummonInfoSummonerID    = 2 // SummonInfo.SummonerId
	fieldSummonInfoSummonSkillID = 3 // SummonInfo.SummonSkillId

	// SummonerComponentPb (Aki.Protocol.Summon)
	FieldSummonerComponentPbSummonerID    = 1 // SummonerComponentPb.SummonerId
	FieldSummonerComponentPbSummonCfgID   = 2 // SummonerComponentPb.SummonCfgId
	fieldSummonerComponentPbSummonSkillID = 3 // SummonerComponentPb.SummonSkillId
	fieldSummonerComponentPbPlayerID      = 4 // SummonerComponentPb.PlayerId
	FieldSummonerComponentPbType          = 5 // SummonerComponentPb.Type

	// TimeCheckRequest (Aki.Protocol)
	fieldTimeCheckRequestFlowTimeDilation = 5 // TimeCheckRequest.RDilation
	fieldTimeCheckRequestTimeDilation     = 6 // TimeCheckRequest.Dilation

	// TimeStopPush (Aki.Protocol)
	fieldTimeStopPushTimeDilation = 15 // TimeStopPush.TimeDilation

	// UpdateSceneGroupDataNotify (Aki.Protocol)
	fieldUpdateSceneGroupDataNotifyPlayerSceneGroupDataList = 2 // UpdateSceneGroupDataNotify.PlayerSceneGroupDataList

	// UseSkillInformation (Aki.Protocol)
	FieldUseSkillInformationSkillID   = 3 // UseSkillInformation.SkillId
	FieldUseSkillInformationTimeStamp = 7 // UseSkillInformation.TimeStamp
)
