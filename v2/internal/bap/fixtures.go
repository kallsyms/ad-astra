package bap

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sync"
)

const (
	towerSoloGoldFixtureSource = "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl"
	activityStateFixtureSource = "captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl"
	venusMissionFixtureSource  = "captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl"

	SAFixtureTowerSoloSetup          = "tower-solo-gold-selected-account-setup"
	SAFixtureTowerSoloHeartbeatOne   = "tower-solo-gold-selected-account-heartbeat-1"
	SAFixtureTowerSoloHeartbeatTwo   = "tower-solo-gold-selected-account-heartbeat-2"
	SAFixtureTowerSoloHeartbeatFour  = "tower-solo-gold-selected-account-heartbeat-4"
	SAFixtureTowerSoloRefresh30      = "tower-solo-gold-selected-account-refresh-30"
	SAFixtureTowerSoloKeepaliveOne   = "tower-solo-gold-selected-account-keepalive-1"
	SAFixtureTowerSoloKeepaliveThree = "tower-solo-gold-selected-account-keepalive-3"
	SAFixtureTowerSoloKeepaliveFour  = "tower-solo-gold-selected-account-keepalive-4"
	SAFixtureTowerSoloAuthUpdateTwo  = "tower-solo-gold-selected-account-authoritative-update-2"
	SAFixtureTowerSoloAuthUpdate3    = "tower-solo-gold-selected-account-authoritative-update-3"
	SAFixtureTowerSoloAuthUpdate4    = "tower-solo-gold-selected-account-authoritative-update-4"
	SAFixtureTowerSoloAuthUpdate9    = "tower-solo-gold-selected-account-authoritative-update-9"
	SAFixtureTowerSoloMembershipAck3 = "tower-solo-gold-selected-account-membership-ack-3"
	SAFixtureTowerSoloPeerLeave1     = "tower-solo-gold-selected-account-peer-leave-1"
	SAFixtureTowerSoloKind06_2       = "tower-solo-gold-selected-account-kind-06-2"
	SAFixtureTowerSoloKind06_5       = "tower-solo-gold-selected-account-kind-06-5"
	SAFixtureTowerSoloKind06_12      = "tower-solo-gold-selected-account-kind-06-12"
	SAFixtureTowerSoloKind06_13      = "tower-solo-gold-selected-account-kind-06-13"
	SAFixtureTowerSoloKind06_15      = "tower-solo-gold-selected-account-kind-06-15"
	SAFixtureTowerSoloKind06_18      = "tower-solo-gold-selected-account-kind-06-18"
	SAFixtureTowerSoloKind06_20      = "tower-solo-gold-selected-account-kind-06-20"
	SAFixtureTowerSoloKind06_21      = "tower-solo-gold-selected-account-kind-06-21"
	SAFixtureTowerSoloKind06_24      = "tower-solo-gold-selected-account-kind-06-24"
	SAFixtureTowerSoloKind06_27      = "tower-solo-gold-selected-account-kind-06-27"
	SAFixtureTowerSoloKind06_28      = "tower-solo-gold-selected-account-kind-06-28"
	SAFixtureTowerSoloKind06_35      = "tower-solo-gold-selected-account-kind-06-35"
	SAFixtureTowerSoloKind06_36      = "tower-solo-gold-selected-account-kind-06-36"
	SAFixtureTowerSoloKind06_37      = "tower-solo-gold-selected-account-kind-06-37"
	SAFixtureTowerSoloKind06_42      = "tower-solo-gold-selected-account-kind-06-42"
	SAFixtureTowerSoloKind06_45      = "tower-solo-gold-selected-account-kind-06-45"

	SAFixtureVenusMissionSetup          = "venus-20260728-selected-account-setup"
	SAFixtureVenusMissionHeartbeatOne   = "venus-20260728-selected-account-heartbeat-1"
	SAFixtureVenusMissionHeartbeatTwo   = "venus-20260728-selected-account-heartbeat-2"
	SAFixtureVenusMissionKeepaliveOne   = "venus-20260728-selected-account-keepalive-1"
	SAFixtureVenusMissionAuthUpdate3    = "venus-20260728-selected-account-authoritative-update-3"
	SAFixtureVenusMissionAuthUpdate4    = "venus-20260728-selected-account-authoritative-update-4"
	SAFixtureVenusMissionKeepaliveThree = "venus-20260728-selected-account-keepalive-3"
	SAFixtureVenusMissionKeepaliveFour  = "venus-20260728-selected-account-keepalive-4"
	SAFixtureVenusMissionKeepaliveSix   = "venus-20260728-selected-account-keepalive-6"
	SAFixtureVenusMissionAuthUpdate5    = "venus-20260728-selected-account-authoritative-update-5"
	SAFixtureVenusMissionAuthUpdate6    = "venus-20260728-selected-account-authoritative-update-6"
	SAFixtureVenusMissionMembership5    = "venus-20260728-selected-account-membership-5"

	GeneratedFixtureTowerSoloProfileGate = "tower-solo-gold-generated-0x01f7-profile-gate"
	GeneratedFixtureTowerSoloRoster      = "tower-solo-gold-generated-0x00ce-roster"
	GeneratedFixtureVenusMissionRoster   = "venus-20260728-generated-0x00ce-roster"
	GeneratedFixtureTowerSoloSummary     = "tower-solo-gold-generated-0x00cd-summary"
	GeneratedFixtureTowerSoloSummary2    = "tower-solo-gold-generated-0x00cd-summary-2"
	GeneratedFixtureTowerSolo02BEFirst   = "tower-solo-gold-generated-0x02be-first"
	GeneratedFixtureTowerSolo02BESecond  = "tower-solo-gold-generated-0x02be-second"
	GeneratedFixtureTowerSolo02BEThird   = "tower-solo-gold-generated-0x02be-third"
	GeneratedFixtureTowerSolo0068        = "tower-solo-gold-generated-0x0068-director"
	GeneratedFixtureCreateEmptyRoster    = "create-warlock-generated-0x00ce-empty-roster"
	GeneratedFixtureCreateRoster         = "create-warlock-generated-0x00ce-roster"
	GeneratedFixtureCreateSummary        = "create-warlock-generated-0x00cd-summary"
	GeneratedFixtureWarlockRoster        = "warlock-generated-0x00ce-roster"

	DirectorFixtureTowerSoloSubtype4    = "tower-solo-gold-director-subtype-4-selection"
	DirectorFixtureWorldMissionSubtype4 = "venus-20260728-world-mission-director-subtype-4-selection"

	RetailPrefaceFixtureTowerSoloGold = "tower-solo-gold-retail-preface-0x1f"

	ActivityStateFixtureHardware20260609PeerOne = "hardware-20260609-activity-state-peer-1"
)

const warlockPostCreateFixtureSource = "captures/ps3/traffic/20260528-235641/decrypted/decrypted_bap.jsonl"

type SelectedAccountBurstFixture struct {
	Name                   string
	SourcePath             string
	ConnIndex              int
	RequestContext         uint32
	RequestKind            SelectedAccountKind
	RequestBodyLen         int
	CapturedToken          [8]byte
	CapturedRequestPayload []byte
	Responses              []SelectedAccountResponse
	CapturedFrameOrder     int
}

type selectedAccountBurstDef struct {
	name       string
	source     string
	conn       int
	context    uint32
	frameOrder int
}

type GeneratedResponseFixture struct {
	Name       string
	SourcePath string
	FrameOrder int
	Token      uint16
	Ordinal    int
	Payload    []byte
}

type ActivityStateFixture struct {
	Name       string
	SourcePath string
	FrameOrder int
	Context    uint32
	State      CapturedActivityState116
}

type RetailPrefaceFixture struct {
	Name       string
	SourcePath string
	FrameOrder int
	Context    uint32
	Payload    []byte
}

type DirectorActivityStatusFixture struct {
	Name       string
	SourcePath string
	FrameOrder int
	Subtype    DirectorActivitySubtype
	Payload    []byte
}

type generatedResponseDef struct {
	name       string
	source     string
	frameOrder int
	token      uint16
	ordinal    int
}

type retailPrefaceDef struct {
	name       string
	source     string
	frameOrder int
}

type directorActivityStatusFixtureDef struct {
	name       string
	source     string
	frameOrder int
	subtype    DirectorActivitySubtype
}

type activityStateFixtureDef struct {
	name       string
	source     string
	frameOrder int
}

var selectedAccountFixtureDefs = map[string]selectedAccountBurstDef{
	SAFixtureTowerSoloSetup:          {name: SAFixtureTowerSoloSetup, source: towerSoloGoldFixtureSource, conn: 0, context: 3},
	SAFixtureTowerSoloHeartbeatOne:   {name: SAFixtureTowerSoloHeartbeatOne, source: towerSoloGoldFixtureSource, conn: 0, context: 5},
	SAFixtureTowerSoloHeartbeatTwo:   {name: SAFixtureTowerSoloHeartbeatTwo, source: towerSoloGoldFixtureSource, conn: 0, context: 7},
	SAFixtureTowerSoloHeartbeatFour:  {name: SAFixtureTowerSoloHeartbeatFour, source: towerSoloGoldFixtureSource, conn: 0, context: 96},
	SAFixtureTowerSoloRefresh30:      {name: SAFixtureTowerSoloRefresh30, source: towerSoloGoldFixtureSource, conn: 0, context: 8},
	SAFixtureTowerSoloKeepaliveOne:   {name: SAFixtureTowerSoloKeepaliveOne, source: towerSoloGoldFixtureSource, conn: 0, context: 9},
	SAFixtureTowerSoloKeepaliveThree: {name: SAFixtureTowerSoloKeepaliveThree, source: towerSoloGoldFixtureSource, conn: 0, context: 11},
	SAFixtureTowerSoloKeepaliveFour:  {name: SAFixtureTowerSoloKeepaliveFour, source: towerSoloGoldFixtureSource, conn: 0, context: 19},
	SAFixtureTowerSoloAuthUpdateTwo:  {name: SAFixtureTowerSoloAuthUpdateTwo, source: towerSoloGoldFixtureSource, conn: 0, context: 15},
	SAFixtureTowerSoloAuthUpdate3:    {name: SAFixtureTowerSoloAuthUpdate3, source: towerSoloGoldFixtureSource, conn: 0, context: 17},
	SAFixtureTowerSoloAuthUpdate4:    {name: SAFixtureTowerSoloAuthUpdate4, source: towerSoloGoldFixtureSource, conn: 0, context: 22},
	SAFixtureTowerSoloAuthUpdate9:    {name: SAFixtureTowerSoloAuthUpdate9, source: towerSoloGoldFixtureSource, conn: 0, context: 90},
	SAFixtureTowerSoloMembershipAck3: {name: SAFixtureTowerSoloMembershipAck3, source: towerSoloGoldFixtureSource, conn: 0, context: 18},
	SAFixtureTowerSoloPeerLeave1:     {name: SAFixtureTowerSoloPeerLeave1, source: towerSoloGoldFixtureSource, conn: 0, context: 104},
	SAFixtureTowerSoloKind06_2:       {name: SAFixtureTowerSoloKind06_2, source: towerSoloGoldFixtureSource, conn: 0, context: 24},
	SAFixtureTowerSoloKind06_5:       {name: SAFixtureTowerSoloKind06_5, source: towerSoloGoldFixtureSource, conn: 0, context: 28},
	SAFixtureTowerSoloKind06_12:      {name: SAFixtureTowerSoloKind06_12, source: towerSoloGoldFixtureSource, conn: 0, context: 36},
	SAFixtureTowerSoloKind06_13:      {name: SAFixtureTowerSoloKind06_13, source: towerSoloGoldFixtureSource, conn: 0, context: 37},
	SAFixtureTowerSoloKind06_15:      {name: SAFixtureTowerSoloKind06_15, source: towerSoloGoldFixtureSource, conn: 0, context: 39},
	SAFixtureTowerSoloKind06_18:      {name: SAFixtureTowerSoloKind06_18, source: towerSoloGoldFixtureSource, conn: 0, context: 42},
	SAFixtureTowerSoloKind06_20:      {name: SAFixtureTowerSoloKind06_20, source: towerSoloGoldFixtureSource, conn: 0, context: 46},
	SAFixtureTowerSoloKind06_21:      {name: SAFixtureTowerSoloKind06_21, source: towerSoloGoldFixtureSource, conn: 0, context: 47},
	SAFixtureTowerSoloKind06_24:      {name: SAFixtureTowerSoloKind06_24, source: towerSoloGoldFixtureSource, conn: 0, context: 51},
	SAFixtureTowerSoloKind06_27:      {name: SAFixtureTowerSoloKind06_27, source: towerSoloGoldFixtureSource, conn: 0, context: 54},
	SAFixtureTowerSoloKind06_28:      {name: SAFixtureTowerSoloKind06_28, source: towerSoloGoldFixtureSource, conn: 0, context: 55},
	SAFixtureTowerSoloKind06_35:      {name: SAFixtureTowerSoloKind06_35, source: towerSoloGoldFixtureSource, conn: 0, context: 64},
	SAFixtureTowerSoloKind06_36:      {name: SAFixtureTowerSoloKind06_36, source: towerSoloGoldFixtureSource, conn: 0, context: 66},
	SAFixtureTowerSoloKind06_37:      {name: SAFixtureTowerSoloKind06_37, source: towerSoloGoldFixtureSource, conn: 0, context: 68},
	SAFixtureTowerSoloKind06_42:      {name: SAFixtureTowerSoloKind06_42, source: towerSoloGoldFixtureSource, conn: 0, context: 75},
	SAFixtureTowerSoloKind06_45:      {name: SAFixtureTowerSoloKind06_45, source: towerSoloGoldFixtureSource, conn: 0, context: 79},

	SAFixtureVenusMissionSetup:          {name: SAFixtureVenusMissionSetup, source: venusMissionFixtureSource, context: 3, frameOrder: 13812},
	SAFixtureVenusMissionHeartbeatOne:   {name: SAFixtureVenusMissionHeartbeatOne, source: venusMissionFixtureSource, context: 5, frameOrder: 13826},
	SAFixtureVenusMissionHeartbeatTwo:   {name: SAFixtureVenusMissionHeartbeatTwo, source: venusMissionFixtureSource, context: 8, frameOrder: 13829},
	SAFixtureVenusMissionKeepaliveOne:   {name: SAFixtureVenusMissionKeepaliveOne, source: venusMissionFixtureSource, context: 10, frameOrder: 13852},
	SAFixtureVenusMissionAuthUpdate3:    {name: SAFixtureVenusMissionAuthUpdate3, source: venusMissionFixtureSource, context: 14, frameOrder: 13868},
	SAFixtureVenusMissionAuthUpdate4:    {name: SAFixtureVenusMissionAuthUpdate4, source: venusMissionFixtureSource, context: 16, frameOrder: 13878},
	SAFixtureVenusMissionKeepaliveThree: {name: SAFixtureVenusMissionKeepaliveThree, source: venusMissionFixtureSource, context: 18, frameOrder: 13884},
	SAFixtureVenusMissionKeepaliveFour:  {name: SAFixtureVenusMissionKeepaliveFour, source: venusMissionFixtureSource, context: 19, frameOrder: 13887},
	SAFixtureVenusMissionKeepaliveSix:   {name: SAFixtureVenusMissionKeepaliveSix, source: venusMissionFixtureSource, context: 21, frameOrder: 13898},
	SAFixtureVenusMissionAuthUpdate5:    {name: SAFixtureVenusMissionAuthUpdate5, source: venusMissionFixtureSource, context: 22, frameOrder: 13901},
	SAFixtureVenusMissionAuthUpdate6:    {name: SAFixtureVenusMissionAuthUpdate6, source: venusMissionFixtureSource, context: 24, frameOrder: 13918},
	SAFixtureVenusMissionMembership5:    {name: SAFixtureVenusMissionMembership5, source: venusMissionFixtureSource, context: 26, frameOrder: 13931},
}

func selectedAccountVenusFixtureNameForRequest(req SelectedAccountRequest, ordinal int) string {
	switch {
	case req.Kind == SAJoinRequest && ordinal == 1:
		// RPCS3's local join has zero peer-identity and a different allocation
		// mask from the hardware Venus join. The Tower setup is the proven
		// local-client-compatible envelope; its large membership row projects
		// byte-exactly onto the Venus hardware row once request mirrors are
		// rewritten. Destination-specific Venus state begins with the first
		// heartbeat instead of the transport join envelope.
		return SAFixtureTowerSoloSetup
	case req.Kind == SASendClientHeartbeat && ordinal == 1:
		return SAFixtureVenusMissionHeartbeatOne
	case req.Kind == SASendClientHeartbeat && ordinal == 2:
		return SAFixtureVenusMissionHeartbeatTwo
	case req.Kind == SAActivityClientKeepaliveRequest && ordinal == 1:
		return SAFixtureVenusMissionKeepaliveOne
	case req.Kind == SAClientAuthoritativeDataUpdate && ordinal == 3:
		return SAFixtureVenusMissionAuthUpdate3
	case req.Kind == SAClientAuthoritativeDataUpdate && ordinal == 4:
		return SAFixtureVenusMissionAuthUpdate4
	case req.Kind == SAActivityClientKeepaliveRequest && ordinal == 3:
		return SAFixtureVenusMissionKeepaliveThree
	case req.Kind == SAActivityClientKeepaliveRequest && ordinal == 4:
		return SAFixtureVenusMissionKeepaliveFour
	case req.Kind == SAActivityClientKeepaliveRequest && ordinal == 6:
		return SAFixtureVenusMissionKeepaliveSix
	case req.Kind == SAClientAuthoritativeDataUpdate && ordinal == 5:
		return SAFixtureVenusMissionAuthUpdate5
	case req.Kind == SAClientAuthoritativeDataUpdate && ordinal == 6:
		return SAFixtureVenusMissionAuthUpdate6
	case req.Kind == SAMembershipAcknowledgement && ordinal == 5:
		return SAFixtureVenusMissionMembership5
	default:
		return ""
	}
}

type selectedAccountFixtureKey struct {
	kind    SelectedAccountKind
	ordinal int
}

var selectedAccountFixtureByKindOrdinal = map[selectedAccountFixtureKey]string{
	{kind: SAJoinRequest, ordinal: 1}:                    SAFixtureTowerSoloSetup,
	{kind: SASendClientHeartbeat, ordinal: 1}:            SAFixtureTowerSoloHeartbeatOne,
	{kind: SASendClientHeartbeat, ordinal: 2}:            SAFixtureTowerSoloHeartbeatTwo,
	{kind: SASendClientHeartbeat, ordinal: 4}:            SAFixtureTowerSoloHeartbeatFour,
	{kind: SARefreshInspirations, ordinal: 1}:            SAFixtureTowerSoloRefresh30,
	{kind: SAActivityClientKeepaliveRequest, ordinal: 1}: SAFixtureTowerSoloKeepaliveOne,
	{kind: SAActivityClientKeepaliveRequest, ordinal: 3}: SAFixtureTowerSoloKeepaliveThree,
	{kind: SAActivityClientKeepaliveRequest, ordinal: 6}: SAFixtureTowerSoloKeepaliveFour,
	{kind: SAClientAuthoritativeDataUpdate, ordinal: 2}:  SAFixtureTowerSoloAuthUpdateTwo,
	{kind: SAClientAuthoritativeDataUpdate, ordinal: 3}:  SAFixtureTowerSoloAuthUpdate3,
	{kind: SAClientAuthoritativeDataUpdate, ordinal: 4}:  SAFixtureTowerSoloAuthUpdate4,
	{kind: SAClientAuthoritativeDataUpdate, ordinal: 9}:  SAFixtureTowerSoloAuthUpdate9,
	{kind: SAMembershipAcknowledgement, ordinal: 3}:      SAFixtureTowerSoloMembershipAck3,
	{kind: SAPeerLeaveRequest, ordinal: 1}:               SAFixtureTowerSoloPeerLeave1,
	{kind: SAKind06, ordinal: 2}:                         SAFixtureTowerSoloKind06_2,
	{kind: SAKind06, ordinal: 5}:                         SAFixtureTowerSoloKind06_5,
	{kind: SAKind06, ordinal: 12}:                        SAFixtureTowerSoloKind06_12,
	{kind: SAKind06, ordinal: 13}:                        SAFixtureTowerSoloKind06_13,
	{kind: SAKind06, ordinal: 15}:                        SAFixtureTowerSoloKind06_15,
	{kind: SAKind06, ordinal: 18}:                        SAFixtureTowerSoloKind06_18,
	{kind: SAKind06, ordinal: 20}:                        SAFixtureTowerSoloKind06_20,
	{kind: SAKind06, ordinal: 21}:                        SAFixtureTowerSoloKind06_21,
	{kind: SAKind06, ordinal: 24}:                        SAFixtureTowerSoloKind06_24,
	{kind: SAKind06, ordinal: 27}:                        SAFixtureTowerSoloKind06_27,
	{kind: SAKind06, ordinal: 28}:                        SAFixtureTowerSoloKind06_28,
	{kind: SAKind06, ordinal: 35}:                        SAFixtureTowerSoloKind06_35,
	{kind: SAKind06, ordinal: 36}:                        SAFixtureTowerSoloKind06_36,
	{kind: SAKind06, ordinal: 37}:                        SAFixtureTowerSoloKind06_37,
	{kind: SAKind06, ordinal: 42}:                        SAFixtureTowerSoloKind06_42,
	{kind: SAKind06, ordinal: 45}:                        SAFixtureTowerSoloKind06_45,
}

var selectedAccountKind06FixtureNames = []string{
	SAFixtureTowerSoloKind06_2,
	SAFixtureTowerSoloKind06_5,
	SAFixtureTowerSoloKind06_12,
	SAFixtureTowerSoloKind06_13,
	SAFixtureTowerSoloKind06_15,
	SAFixtureTowerSoloKind06_18,
	SAFixtureTowerSoloKind06_20,
	SAFixtureTowerSoloKind06_21,
	SAFixtureTowerSoloKind06_24,
	SAFixtureTowerSoloKind06_27,
	SAFixtureTowerSoloKind06_28,
	SAFixtureTowerSoloKind06_35,
	SAFixtureTowerSoloKind06_36,
	SAFixtureTowerSoloKind06_37,
	SAFixtureTowerSoloKind06_42,
	SAFixtureTowerSoloKind06_45,
}

type selectedAccountBurstCacheEntry struct {
	fixture SelectedAccountBurstFixture
	ok      bool
	err     error
}

var selectedAccountFixtureCache = struct {
	sync.RWMutex
	entries map[string]selectedAccountBurstCacheEntry
}{
	entries: make(map[string]selectedAccountBurstCacheEntry),
}

var selectedAccountNoResponseByKindOrdinal = buildSelectedAccountNoResponseMap(map[SelectedAccountKind][]int{
	SAKind06:                         {1, 3, 4, 6, 7, 8, 9, 10, 11, 14, 16, 17, 19, 22, 23, 25, 26, 29, 30, 31, 32, 33, 34, 38, 39, 40, 41, 43, 44, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61},
	SAActivityClientKeepaliveRequest: {2, 4, 5},
	SAActivityClientRequestRefresh:   {1, 2},
	SAIncident:                       {1, 2, 3},
	SAClientAuthoritativeDataUpdate:  {1, 5, 6, 7, 8, 10},
	SAMembershipAcknowledgement:      {1, 2, 4, 5, 6, 7, 8, 9},
	SASendClientHeartbeat:            {3, 5},
	SelectedAccountKind(0x13):        {1},
	SelectedAccountKind(0x19):        {1},
	SelectedAccountKind(0x20):        {1},
})

var selectedAccountLargeOpaqueRowKinds = map[SelectedAccountKind]bool{
	SelectedAccountKind(0x00): true,
	SelectedAccountKind(0x01): true,
	SelectedAccountKind(0x02): true,
	SelectedAccountKind(0x04): true,
	SelectedAccountKind(0x05): true,
	SelectedAccountKind(0x12): true,
	SelectedAccountKind(0x17): true,
	SelectedAccountKind(0x18): true,
	SelectedAccountKind(0x25): true,
	SelectedAccountKind(0x26): true,
	SelectedAccountKind(0x27): true,
}

type generatedResponseFixtureKey struct {
	token   uint16
	ordinal int
}

var generatedResponseFixtureDefs = map[generatedResponseFixtureKey]generatedResponseDef{
	{token: 0x01f7, ordinal: 1}: {name: GeneratedFixtureTowerSoloProfileGate, source: towerSoloGoldFixtureSource, frameOrder: 108, token: 0x01f7, ordinal: 1},
	{token: 0x00ce, ordinal: 1}: {name: GeneratedFixtureTowerSoloRoster, source: towerSoloGoldFixtureSource, frameOrder: 110, token: 0x00ce, ordinal: 1},
	{token: 0x00cd, ordinal: 1}: {name: GeneratedFixtureTowerSoloSummary, source: towerSoloGoldFixtureSource, frameOrder: 181, token: 0x00cd, ordinal: 1},
	{token: 0x00cd, ordinal: 2}: {name: GeneratedFixtureTowerSoloSummary2, source: towerSoloGoldFixtureSource, frameOrder: 504, token: 0x00cd, ordinal: 2},
	{token: 0x02be, ordinal: 1}: {name: GeneratedFixtureTowerSolo02BEFirst, source: towerSoloGoldFixtureSource, frameOrder: 191, token: 0x02be, ordinal: 1},
	{token: 0x02be, ordinal: 2}: {name: GeneratedFixtureTowerSolo02BESecond, source: towerSoloGoldFixtureSource, frameOrder: 208, token: 0x02be, ordinal: 2},
	{token: 0x02be, ordinal: 3}: {name: GeneratedFixtureTowerSolo02BEThird, source: towerSoloGoldFixtureSource, frameOrder: 239, token: 0x02be, ordinal: 3},
	{token: 0x0068, ordinal: 1}: {name: GeneratedFixtureTowerSolo0068, source: towerSoloGoldFixtureSource, frameOrder: 214, token: 0x0068, ordinal: 1},
}

var retailPrefaceFixtureDefs = map[string]retailPrefaceDef{
	RetailPrefaceFixtureTowerSoloGold: {
		name:       RetailPrefaceFixtureTowerSoloGold,
		source:     towerSoloGoldFixtureSource,
		frameOrder: 99,
	},
}

var directorActivityStatusFixtureDefs = map[string]directorActivityStatusFixtureDef{
	DirectorFixtureTowerSoloSubtype4: {
		name:       DirectorFixtureTowerSoloSubtype4,
		source:     towerSoloGoldFixtureSource,
		frameOrder: 227,
		subtype:    DirectorActivitySubtypeDirectorSelection,
	},
	DirectorFixtureWorldMissionSubtype4: {
		name:       DirectorFixtureWorldMissionSubtype4,
		source:     venusMissionFixtureSource,
		frameOrder: 13785,
		subtype:    DirectorActivitySubtypeDirectorSelection,
	},
}

var activityStateFixtureDefs = map[string]activityStateFixtureDef{
	ActivityStateFixtureHardware20260609PeerOne: {
		name:       ActivityStateFixtureHardware20260609PeerOne,
		source:     activityStateFixtureSource,
		frameOrder: 723,
	},
}

func selectedAccountFixtureNameFor(kind SelectedAccountKind, ordinal int) string {
	return selectedAccountFixtureByKindOrdinal[selectedAccountFixtureKey{kind: kind, ordinal: ordinal}]
}

func selectedAccountFixtureNameForRequest(req SelectedAccountRequest, ordinal int, payload []byte) string {
	names := selectedAccountFixtureNamesForRequest(req, ordinal, payload)
	if len(names) == 0 {
		return ""
	}
	return names[0]
}

func selectedAccountFixtureNamesForRequest(req SelectedAccountRequest, ordinal int, payload []byte) []string {
	if req.Kind == SAClientAuthoritativeDataUpdate {
		switch {
		case ordinal == 2 && len(req.Body) == 10:
			return nil
		case ordinal == 3 && len(req.Body) == 13:
			return []string{SAFixtureTowerSoloAuthUpdateTwo}
		case ordinal == 4 && len(req.Body) == 2:
			return []string{SAFixtureTowerSoloAuthUpdate3}
		case ordinal == 5 && len(req.Body) == 22:
			return []string{SAFixtureTowerSoloAuthUpdate4}
		}
		return nil
	}
	if req.Kind == SASendClientHeartbeat {
		name := selectedAccountFixtureNameFor(req.Kind, ordinal)
		if name == "" {
			return nil
		}
		fixture, ok, err := LoadSelectedAccountBurstFixture(name)
		if err != nil || !ok {
			return nil
		}
		if !selectedAccountHeartbeatPayloadsMatch(fixture.CapturedRequestPayload, payload) {
			return nil
		}
		return []string{name}
	}
	if req.Kind == SAKind06 {
		return selectedAccountKind06FixtureNamesForPayload(payload)
	}
	name := selectedAccountFixtureNameFor(req.Kind, ordinal)
	if name == "" {
		return nil
	}
	return []string{name}
}

func selectedAccountKind06FixtureNameForPayload(payload []byte) string {
	names := selectedAccountKind06FixtureNamesForPayload(payload)
	if len(names) == 0 {
		return ""
	}
	return names[0]
}

func selectedAccountKind06FixtureNamesForPayload(payload []byte) []string {
	if selectedAccountRequestKind(payload) != SAKind06 {
		return nil
	}
	if selectedAccountC0A006210E4ALateWorldStatePayload(payload) {
		return []string{SAFixtureTowerSoloKind06_37}
	}
	if selectedAccountCombinedC0A007E027C12000B4Payload(payload) {
		return []string{SAFixtureTowerSoloKind06_21, SAFixtureTowerSoloKind06_24}
	}
	if selectedAccountCombinedC0A007E027C0E009A240Payload(payload) {
		return []string{SAFixtureTowerSoloKind06_24}
	}
	for _, name := range selectedAccountKind06FixtureNames {
		fixture, ok, err := LoadSelectedAccountBurstFixture(name)
		if err != nil || !ok {
			continue
		}
		if selectedAccountKind06PayloadsMatch(fixture.CapturedRequestPayload, payload) {
			return []string{name}
		}
	}
	return nil
}

func selectedAccountShouldSuppressResponse(kind SelectedAccountKind, ordinal int) bool {
	if kind == SARequestPeerReservation || kind == SAReleasePeerReservation {
		return true
	}
	if kind == SAHighWater {
		return true
	}
	if kind == SAActivityClientKeepaliveRequest && ordinal > 6 {
		return true
	}
	return selectedAccountNoResponseByKindOrdinal[selectedAccountFixtureKey{kind: kind, ordinal: ordinal}]
}

func selectedAccountShouldSuppressResponseForRequest(req SelectedAccountRequest, ordinal int) bool {
	if req.Kind == SAClientAuthoritativeDataUpdate {
		switch {
		case ordinal == 2 && len(req.Body) == 10:
			return true
		case ordinal == 3 && len(req.Body) == 13:
			return false
		case ordinal == 4 && len(req.Body) == 2:
			return false
		case ordinal == 5 && len(req.Body) == 22:
			return false
		}
		return true
	}
	return selectedAccountShouldSuppressResponse(req.Kind, ordinal)
}

func selectedAccountShouldSuppressResponseForResolvedFixture(req SelectedAccountRequest, ordinal int, fixtureName string) bool {
	if req.Kind == SAKind06 && fixtureName == "" {
		return true
	}
	return selectedAccountShouldSuppressResponseForRequest(req, ordinal)
}

func selectedAccountKind06PayloadsMatch(capturedPayload, livePayload []byte) bool {
	if _, _, ok := selectedAccountKind06RequestBody(capturedPayload); !ok {
		return false
	}
	if _, _, ok := selectedAccountKind06RequestBody(livePayload); !ok {
		return false
	}
	if selectedAccountKind06BodyPayloadsMatch(capturedPayload, livePayload) {
		return true
	}
	if selectedAccountLargeKind06PayloadsMatch(capturedPayload, livePayload) {
		return true
	}
	if selectedAccountA002621094Kind06PayloadsMatch(capturedPayload, livePayload) {
		return true
	}
	if selectedAccountC0A006220094WithTailKind06PayloadsMatch(capturedPayload, livePayload) {
		return true
	}
	if selectedAccountC0A00161124AWorldStateSiblingPayloadsMatch(capturedPayload, livePayload) {
		return true
	}
	if selectedAccountC0A00660257FE0MembershipSiblingPayloadsMatch(capturedPayload, livePayload) {
		return true
	}
	if selectedAccountC0A00660257FC0WorldStateSiblingPayloadsMatch(capturedPayload, livePayload) {
		return true
	}
	if selectedAccountC0A00621104ALateShortWorldStateSiblingPayloadsMatch(capturedPayload, livePayload) {
		return true
	}
	if selectedAccountC0A006610E4AShortWorldStateSiblingPayloadsMatch(capturedPayload, livePayload) {
		return true
	}
	return selectedAccountC0A001E1124AWithC1200074TailKind06PayloadsMatch(capturedPayload, livePayload)
}

func selectedAccountKind06RequestBody(payload []byte) (SelectedAccountRequest, SelectedAccountSensorSenseUpdateBody, bool) {
	request, body, err := ParseSelectedAccountSensorSenseUpdateRequest(payload)
	if err != nil {
		return SelectedAccountRequest{}, SelectedAccountSensorSenseUpdateBody{}, false
	}
	return request, body, true
}

func selectedAccountHeartbeatPayloadsMatch(capturedPayload, livePayload []byte) bool {
	capturedReq, err := ParseSelectedAccountRequest(capturedPayload)
	if err != nil || capturedReq.Kind != SASendClientHeartbeat {
		return false
	}
	liveReq, err := ParseSelectedAccountRequest(livePayload)
	if err != nil || liveReq.Kind != SASendClientHeartbeat {
		return false
	}
	if capturedReq.Variant != liveReq.Variant || len(capturedReq.Body) != len(liveReq.Body) {
		return false
	}
	if len(capturedReq.Body) < 16 {
		return true
	}
	capturedBody, err := ParseSelectedAccountHeartbeatBody(capturedReq.Body)
	if err != nil {
		return false
	}
	liveBody, err := ParseSelectedAccountHeartbeatBody(liveReq.Body)
	if err != nil {
		return false
	}
	return capturedBody.StableEqual(liveBody) && capturedReq.Trailer == liveReq.Trailer
}

func selectedAccountKind06BodyPayloadsMatch(capturedPayload, livePayload []byte) bool {
	capturedReq, capturedBody, ok := selectedAccountKind06RequestBody(capturedPayload)
	if !ok {
		return false
	}
	liveReq, liveBody, ok := selectedAccountKind06RequestBody(livePayload)
	if !ok {
		return false
	}
	if capturedReq.Variant != liveReq.Variant || capturedBody.BodyLen() != liveBody.BodyLen() {
		return false
	}
	if !bytes.Equal(capturedBody.Marshal(), liveBody.Marshal()) {
		return false
	}
	return selectedAccountShortKind06TrailerCompatible(capturedBody.Marshal(), capturedReq.Trailer[:], liveReq.Trailer[:])
}

func selectedAccountLargeKind06PayloadsMatch(capturedPayload, livePayload []byte) bool {
	capturedReq, capturedBody, ok := selectedAccountKind06RequestBody(capturedPayload)
	if !ok || capturedBody.BodyLen() < 900 || capturedBody.BodyLen() > 960 {
		return false
	}
	liveReq, liveBody, ok := selectedAccountKind06RequestBody(livePayload)
	if !ok || liveBody.BodyLen() < 900 || liveBody.BodyLen() > 960 {
		return false
	}
	if capturedReq.Variant != liveReq.Variant ||
		!selectedAccountLargeKind06TrailerCompatible(capturedReq.Trailer[:], liveReq.Trailer[:]) {
		return false
	}
	const prefixLen = 128
	capturedPrefix, ok := capturedBody.Prefix(prefixLen)
	if !ok {
		return false
	}
	livePrefix, ok := liveBody.Prefix(prefixLen)
	if !ok {
		return false
	}
	return bytes.Equal(capturedPrefix, livePrefix)
}

func selectedAccountLargeKind06TrailerCompatible(capturedTrailer, liveTrailer []byte) bool {
	if len(capturedTrailer) != 4 || len(liveTrailer) != 4 {
		return false
	}
	capturedValue := binary.BigEndian.Uint32(capturedTrailer)
	liveValue := binary.BigEndian.Uint32(liveTrailer)
	switch capturedValue {
	case 0x08, 0x10, 0x20:
	default:
		return false
	}
	switch liveValue {
	case 0x08, 0x10, 0x20:
		return true
	default:
		return false
	}
}

func selectedAccountShortKind06TrailerCompatible(body, capturedTrailer, liveTrailer []byte) bool {
	if len(capturedTrailer) != 4 || len(liveTrailer) != 4 {
		return false
	}
	if selectedAccountKind06C0A00620256080Body(body) {
		liveValue := binary.BigEndian.Uint32(liveTrailer)
		return liveValue == 0x00000180 || liveValue == 0x00000200
	}
	return true
}

func selectedAccountKind06C0A00620256080Body(body []byte) bool {
	return bytes.Equal(body, []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xa0, 0x06, 0x20, 0x25, 0x60, 0x80,
		0x00, 0x00, 0x00,
	})
}

func selectedAccountA002621094Kind06PayloadsMatch(capturedPayload, livePayload []byte) bool {
	capturedReq, capturedBody, ok := selectedAccountKind06RequestBody(capturedPayload)
	if !ok || capturedBody.BodyLen() != 110 || !bytes.Equal(capturedReq.Trailer[:], []byte{0x00, 0x00, 0x00, 0x08}) {
		return false
	}
	liveReq, liveBody, ok := selectedAccountKind06RequestBody(livePayload)
	if !ok || !selectedAccountA002621094LiveShape(liveBody, liveReq.Trailer[:]) {
		return false
	}
	const prefixLen = 25
	capturedPrefix, ok := capturedBody.Prefix(prefixLen)
	if !ok {
		return false
	}
	livePrefix, ok := liveBody.Prefix(prefixLen)
	if !ok {
		return false
	}
	return bytes.Equal(capturedPrefix, livePrefix)
}

func selectedAccountA002621094LiveShape(body SelectedAccountSensorSenseUpdateBody, trailer []byte) bool {
	switch {
	case body.BodyLen() == 116 && bytes.Equal(trailer, []byte{0x00, 0x00, 0x00, 0x40}):
		return true
	case body.BodyLen() == 115 && bytes.Equal(trailer, []byte{0x00, 0x00, 0x00, 0x30}):
		return true
	default:
		return false
	}
}

func selectedAccountCombinedC0A007E027C12000B4Payload(payload []byte) bool {
	req, body, ok := selectedAccountKind06RequestBody(payload)
	if !ok || body.BodyLen() != 35 || !bytes.Equal(req.Trailer[:], []byte{0x00, 0x00, 0x00, 0x08}) {
		return false
	}
	prefix := []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xa0, 0x07, 0xe0, 0x27, 0x00,
	}
	if !body.HasPrefix(prefix) {
		return false
	}
	child, ok := body.TailAfter(len(prefix))
	if !ok {
		return false
	}
	if len(child) != 20 || !bytes.Equal(child[:3], []byte{0x00, 0x00, 0x01}) {
		return false
	}
	if !bytes.Equal(child[3:11], []byte{0x31, 0x98, 0x62, 0x86, 0xc1, 0x20, 0x00, 0xb4}) {
		return false
	}
	return allZeroBytes(child[11:])
}

func selectedAccountCombinedC0A007E027C0E009A240Payload(payload []byte) bool {
	req, body, ok := selectedAccountKind06RequestBody(payload)
	if !ok || body.BodyLen() != 32 || !bytes.Equal(req.Trailer[:], []byte{0x00, 0x00, 0x00, 0xa0}) {
		return false
	}
	prefix := []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xa0, 0x07, 0xe0, 0x27, 0x00,
	}
	if !body.HasPrefix(prefix) {
		return false
	}
	child, ok := body.TailAfter(len(prefix))
	if !ok {
		return false
	}
	if len(child) != 17 || !bytes.Equal(child[:3], []byte{0x00, 0x00, 0x01}) {
		return false
	}
	return bytes.Equal(child[3:], []byte{
		0x31, 0x98, 0x62, 0x86, 0xc0, 0xe0, 0x09, 0xa2,
		0x40, 0x00, 0x00, 0x02, 0x04, 0x20,
	})
}

func selectedAccountC0A006220094WithTailKind06PayloadsMatch(capturedPayload, livePayload []byte) bool {
	capturedReq, capturedBody, ok := selectedAccountKind06RequestBody(capturedPayload)
	if !ok || !selectedAccountKind06C0A006220094Body(capturedBody.Marshal()) ||
		!bytes.Equal(capturedReq.Trailer[:], []byte{0x00, 0x00, 0x08, 0x00}) {
		return false
	}
	liveReq, liveBody, ok := selectedAccountKind06RequestBody(livePayload)
	if !ok || liveBody.BodyLen() != 29 || !bytes.Equal(liveReq.Trailer[:], []byte{0x00, 0x00, 0x00, 0x1c}) {
		return false
	}
	capturedBytes := capturedBody.Marshal()
	if !liveBody.HasPrefix(capturedBytes) {
		return false
	}
	tail, ok := liveBody.TailAfter(len(capturedBytes))
	if !ok {
		return false
	}
	return bytes.Equal(tail, []byte{
		0x00, 0x00, 0x0a, 0xc6, 0x61, 0x8a, 0x1b,
		0x02, 0x80, 0x19, 0x88, 0x22, 0x50,
	})
}

func selectedAccountKind06C0A006220094Body(body []byte) bool {
	return bytes.Equal(body, []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xa0, 0x06, 0x22, 0x00, 0x94, 0x00,
	})
}

func selectedAccountC0A00161124AWorldStateSiblingPayloadsMatch(capturedPayload, livePayload []byte) bool {
	capturedReq, capturedBody, ok := selectedAccountKind06RequestBody(capturedPayload)
	if !ok || capturedBody.BodyLen() != 57 || !bytes.Equal(capturedReq.Trailer[:], []byte{0x00, 0x00, 0x00, 0x0c}) {
		return false
	}
	if !selectedAccountKind06C0A001E1124ABody(capturedBody.Marshal()) {
		return false
	}
	liveReq, liveBody, ok := selectedAccountKind06RequestBody(livePayload)
	if !ok {
		return false
	}
	switch {
	case liveBody.BodyLen() == 57 && bytes.Equal(liveReq.Trailer[:], []byte{0x00, 0x00, 0x00, 0x0c}):
		return selectedAccountKind06C0A00161124AWorldStateSiblingBody(liveBody.Marshal())
	case liveBody.BodyLen() == 182 && bytes.Equal(liveReq.Trailer[:], []byte{0x00, 0x00, 0x01, 0x80}):
		return selectedAccountKind06C0A00161124AExtendedWorldStateSiblingBody(liveBody.Marshal())
	default:
		return false
	}
}

func selectedAccountKind06C0A001E1124ABody(body []byte) bool {
	return bytes.Equal(body, []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xa0, 0x01, 0xe1, 0x12, 0x4a, 0x00,
		0x00, 0x00, 0x01, 0xe3, 0x30, 0xc5, 0x0d,
		0x81, 0x40, 0x08, 0xc2, 0x24, 0x94, 0x00, 0x00,
		0x00, 0x04, 0xc6, 0x61, 0x8a, 0x1b, 0x02, 0x80,
		0x1f, 0x84, 0x19, 0x28, 0x00, 0x00, 0x00, 0x07,
		0x8c, 0xc3, 0x14, 0x36, 0x05, 0x00, 0x4b, 0x08,
		0x22, 0x50,
	})
}

func selectedAccountKind06C0A00161124AWorldStateSiblingBody(body []byte) bool {
	allowed := [][]byte{
		{
			0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
			0x86, 0xc0, 0xa0, 0x01, 0x61, 0x12, 0x4a, 0x00,
			0x00, 0x00, 0x01, 0xe3, 0x30, 0xc5, 0x0d,
			0x81, 0x40, 0x06, 0x42, 0x20, 0x94, 0x00, 0x00,
			0x00, 0x05, 0xc6, 0x61, 0x8a, 0x1b, 0x02, 0x80,
			0x1d, 0x84, 0x31, 0x28, 0x00, 0x00, 0x00, 0x07,
			0x8c, 0xc3, 0x14, 0x36, 0x05, 0x00, 0x47, 0x08,
			0x52, 0x50,
		},
		{
			0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
			0x86, 0xc0, 0xa0, 0x01, 0x61, 0x12, 0x4a, 0x00,
			0x00, 0x00, 0x01, 0xe3, 0x30, 0xc5, 0x0d,
			0x81, 0x40, 0x06, 0x42, 0x24, 0x94, 0x00, 0x00,
			0x00, 0x05, 0xc6, 0x61, 0x8a, 0x1b, 0x02, 0x80,
			0x1d, 0x84, 0x31, 0x28, 0x00, 0x00, 0x00, 0x07,
			0x8c, 0xc3, 0x14, 0x36, 0x05, 0x00, 0x47, 0x08,
			0x52, 0x50,
		},
		{
			0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
			0x86, 0xc0, 0xa0, 0x01, 0x61, 0x12, 0x4a, 0x00,
			0x00, 0x00, 0x01, 0xe3, 0x30, 0xc5, 0x0d,
			0x81, 0x40, 0x06, 0x42, 0x28, 0x94, 0x00, 0x00,
			0x00, 0x05, 0xc6, 0x61, 0x8a, 0x1b, 0x02, 0x80,
			0x1d, 0x84, 0x31, 0x28, 0x00, 0x00, 0x00, 0x07,
			0x8c, 0xc3, 0x14, 0x36, 0x05, 0x00, 0x47, 0x08,
			0x52, 0x50,
		},
	}
	for _, candidate := range allowed {
		if bytes.Equal(body, candidate) {
			return true
		}
	}
	return false
}

var selectedAccountKind06C0A00161124AExtendedWorldStateSiblingBodyBytes = []byte{
	0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
	0x86, 0xc0, 0xa0, 0x01, 0x61, 0x12, 0x4a, 0x00,
	0x00, 0x00, 0x01, 0xe3, 0x30, 0xc5, 0x0d, 0x81,
	0x40, 0x03, 0xc2, 0x24, 0x94, 0x00, 0x00, 0x00,
	0x03, 0xc6, 0x61, 0x8a, 0x1b, 0x02, 0x80, 0x0c,
	0x84, 0x41, 0x28, 0x00, 0x00, 0x00, 0x0b, 0x8c,
	0xc3, 0x14, 0x36, 0x05, 0x00, 0x23, 0x08, 0x92,
	0x50, 0x00, 0x00, 0x00, 0x13, 0x19, 0x86, 0x28,
	0x6c, 0x0a, 0x00, 0x76, 0x10, 0xc4, 0xa0, 0x00,
	0x00, 0x00, 0x1e, 0x33, 0x0c, 0x50, 0xd8, 0x14,
	0x00, 0xfc, 0x20, 0xc9, 0x40, 0x00, 0x00, 0x00,
	0x3c, 0x66, 0x18, 0xa1, 0xb0, 0x28, 0x02, 0x38,
	0x42, 0x92, 0x80, 0x00, 0x00, 0x00, 0x78, 0xcc,
	0x31, 0x43, 0x60, 0x50, 0x04, 0xb0, 0x82, 0x25,
	0x00, 0x00, 0x00, 0x00, 0xf1, 0x98, 0x62, 0x86,
	0xc0, 0xa0, 0x0b, 0xe1, 0x0a, 0x4a, 0x00, 0x00,
	0x00, 0x01, 0xd0, 0x2b, 0xaf, 0xe4, 0x06, 0xc0,
	0x02, 0x60, 0x00, 0x00, 0x00, 0xe0, 0x47, 0x27,
	0x71, 0x72, 0x42, 0x01, 0x20, 0x77, 0xe0, 0x00,
	0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
	0x0c, 0x00, 0x00, 0x10, 0x00, 0x00, 0x00, 0x00,
	0x00, 0x00, 0x00, 0x98, 0xcc, 0x31, 0x43, 0x60,
	0x50, 0x03, 0x30, 0x86, 0x25, 0x00,
}

func selectedAccountKind06C0A00161124AExtendedWorldStateSiblingBody(body []byte) bool {
	return bytes.Equal(body, selectedAccountKind06C0A00161124AExtendedWorldStateSiblingBodyBytes)
}

func selectedAccountC0A00660257FE0MembershipSiblingPayloadsMatch(capturedPayload, livePayload []byte) bool {
	capturedReq, capturedBody, ok := selectedAccountKind06RequestBody(capturedPayload)
	if !ok || capturedBody.BodyLen() != 20 || !bytes.Equal(capturedReq.Trailer[:], []byte{0x00, 0x00, 0x00, 0x10}) {
		return false
	}
	if !selectedAccountKind06C0A00660257FE0A0400000Body(capturedBody.Marshal()) {
		return false
	}
	liveReq, liveBody, ok := selectedAccountKind06RequestBody(livePayload)
	if !ok || liveBody.BodyLen() != 20 || !bytes.Equal(liveReq.Trailer[:], []byte{0x00, 0x00, 0x07, 0x00}) {
		return false
	}
	return selectedAccountKind06C0A00660257FE080000000Body(liveBody.Marshal())
}

func selectedAccountKind06C0A00660257FE0A0400000Body(body []byte) bool {
	return bytes.Equal(body, []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xa0, 0x06, 0x60, 0x25, 0x7f, 0xe0,
		0xa0, 0x40, 0x00, 0x00,
	})
}

func selectedAccountKind06C0A00660257FE080000000Body(body []byte) bool {
	return bytes.Equal(body, []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xa0, 0x06, 0x60, 0x25, 0x7f, 0xe0,
		0x80, 0x00, 0x00, 0x00,
	})
}

func selectedAccountC0A00660257FC0WorldStateSiblingPayloadsMatch(capturedPayload, livePayload []byte) bool {
	capturedReq, capturedBody, ok := selectedAccountKind06RequestBody(capturedPayload)
	if !ok || capturedBody.BodyLen() != 16 || !bytes.Equal(capturedReq.Trailer[:], []byte{0x00, 0x00, 0x02, 0x80}) {
		return false
	}
	if !selectedAccountKind06C0A005210E4ABody(capturedBody.Marshal()) {
		return false
	}
	liveReq, liveBody, ok := selectedAccountKind06RequestBody(livePayload)
	if !ok || liveBody.BodyLen() != 19 || !selectedAccountLateWorldStateTrailerCompatible(liveReq.Trailer[:]) {
		return false
	}
	return selectedAccountKind06C0A00660257FC0Body(liveBody.Marshal())
}

func selectedAccountC0A006210E4ALateWorldStatePayload(payload []byte) bool {
	req, body, ok := selectedAccountKind06RequestBody(payload)
	if !ok || body.BodyLen() != 16 || !bytes.Equal(req.Trailer[:], []byte{0x00, 0x00, 0x03, 0x80}) {
		return false
	}
	return selectedAccountKind06C0A006210E4ABody(body.Marshal())
}

func selectedAccountLateWorldStateTrailerCompatible(trailer []byte) bool {
	if len(trailer) != 4 {
		return false
	}
	value := binary.BigEndian.Uint32(trailer)
	return value == 0x00000280 || value == 0x00000300 || value == 0x00000380 || value == 0x00000400
}

func selectedAccountKind06C0A005210E4ABody(body []byte) bool {
	return bytes.Equal(body, []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xa0, 0x05, 0x21, 0x0e, 0x4a, 0x00,
	})
}

func selectedAccountKind06C0A006210E4ABody(body []byte) bool {
	return bytes.Equal(body, []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xa0, 0x06, 0x21, 0x0e, 0x4a, 0x00,
	})
}

func selectedAccountKind06C0A00660257FC0Body(body []byte) bool {
	return bytes.Equal(body, []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xa0, 0x06, 0x60, 0x25, 0x7f, 0xc0,
		0x00, 0x00, 0x00,
	})
}

func selectedAccountC0A00621104ALateShortWorldStateSiblingPayloadsMatch(capturedPayload, livePayload []byte) bool {
	capturedReq, capturedBody, ok := selectedAccountKind06RequestBody(capturedPayload)
	if !ok || capturedBody.BodyLen() != 16 || !bytes.Equal(capturedReq.Trailer[:], []byte{0x00, 0x00, 0x02, 0x00}) {
		return false
	}
	if !selectedAccountKind06C0A00861024ABody(capturedBody.Marshal()) {
		return false
	}
	liveReq, liveBody, ok := selectedAccountKind06RequestBody(livePayload)
	if !ok || liveBody.BodyLen() != 16 || !bytes.Equal(liveReq.Trailer[:], []byte{0x00, 0x00, 0x06, 0x00}) {
		return false
	}
	return selectedAccountKind06C0A00621104ABody(liveBody.Marshal())
}

func selectedAccountC0A006610E4AShortWorldStateSiblingPayloadsMatch(capturedPayload, livePayload []byte) bool {
	capturedReq, capturedBody, ok := selectedAccountKind06RequestBody(capturedPayload)
	if !ok || capturedBody.BodyLen() != 16 || !bytes.Equal(capturedReq.Trailer[:], []byte{0x00, 0x00, 0x02, 0x00}) {
		return false
	}
	if !selectedAccountKind06C0A00861024ABody(capturedBody.Marshal()) {
		return false
	}
	liveReq, liveBody, ok := selectedAccountKind06RequestBody(livePayload)
	if !ok || liveBody.BodyLen() != 16 || !selectedAccountShortWorldStateTrailerCompatible(liveReq.Trailer[:]) {
		return false
	}
	return selectedAccountKind06C0A006610E4ABody(liveBody.Marshal())
}

func selectedAccountC0A006610E4AShortWorldStatePayload(payload []byte) bool {
	req, body, ok := selectedAccountKind06RequestBody(payload)
	if !ok || body.BodyLen() != 16 || !selectedAccountShortWorldStateTrailerCompatible(req.Trailer[:]) {
		return false
	}
	return selectedAccountKind06C0A006610E4ABody(body.Marshal())
}

func selectedAccountC0A006610E4ALateShortWorldStatePayload(payload []byte) bool {
	req, body, ok := selectedAccountKind06RequestBody(payload)
	if !ok || body.BodyLen() != 16 || !bytes.Equal(req.Trailer[:], []byte{0x00, 0x00, 0x04, 0x00}) {
		return false
	}
	return selectedAccountKind06C0A006610E4ABody(body.Marshal())
}

func selectedAccountC0A006610E4AAuth9TriggerPayload(payload []byte) bool {
	return selectedAccountC0A006610E4AShortWorldStatePayload(payload) ||
		selectedAccountC0A006610E4ALateShortWorldStatePayload(payload)
}

func selectedAccountC0E009A240DelayedAuth9ReleasePayload(payload []byte) bool {
	req, body, ok := selectedAccountKind06RequestBody(payload)
	if !ok || body.BodyLen() != 19 || !bytes.Equal(req.Trailer[:], []byte{0x00, 0x00, 0x01, 0x40}) {
		return false
	}
	return bytes.Equal(body.Marshal(), []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xe0, 0x09, 0xa2, 0x40, 0x00, 0x00,
		0x04, 0x84, 0x20,
	})
}

func selectedAccountC0E009A240LateAuth9ReleasePayload(payload []byte) bool {
	req, body, ok := selectedAccountKind06RequestBody(payload)
	if !ok || body.BodyLen() != 19 || !bytes.Equal(req.Trailer[:], []byte{0x00, 0x00, 0x01, 0x40}) {
		return false
	}
	bodyBytes := body.Marshal()
	if bytes.Equal(bodyBytes, []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xe0, 0x09, 0xa2, 0x40, 0x00, 0x00,
		0x04, 0x04, 0x20,
	}) {
		return true
	}
	return bytes.Equal(bodyBytes, []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xe0, 0x09, 0xa2, 0x40, 0x00, 0x00,
		0x04, 0x84, 0x20,
	})
}

func selectedAccountC0E009A240PostAuthHeartbeatPayload(payload []byte) bool {
	req, body, ok := selectedAccountKind06RequestBody(payload)
	if !ok || body.BodyLen() != 19 || !bytes.Equal(req.Trailer[:], []byte{0x00, 0x00, 0x01, 0x60}) {
		return false
	}
	return bytes.Equal(body.Marshal(), []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xe0, 0x09, 0xa2, 0x40, 0x00, 0x00,
		0x05, 0x04, 0x20,
	})
}

func selectedAccountC0E009A240PostShortWorldStateHeartbeatPayload(payload []byte) bool {
	req, body, ok := selectedAccountKind06RequestBody(payload)
	if !ok {
		return false
	}
	bodyBytes := body.Marshal()
	if body.BodyLen() == 19 && bytes.Equal(req.Trailer[:], []byte{0x00, 0x00, 0x01, 0x60}) && bytes.Equal(bodyBytes, []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xe0, 0x09, 0xa2, 0x40, 0x00, 0x00,
		0x04, 0x84, 0x20,
	}) {
		return true
	}
	if body.BodyLen() == 37 && bytes.Equal(req.Trailer[:], []byte{0x00, 0x00, 0x05, 0x00}) && bytes.Equal(bodyBytes, []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xe0, 0x09, 0xa2, 0x40, 0x00, 0x00,
		0x04, 0x84, 0x20, 0x00, 0x00, 0x01, 0x78, 0xcc,
		0x31, 0x43, 0x60, 0x50, 0x03, 0x30, 0x12, 0xb0,
		0x3f, 0xe0, 0x00, 0x00, 0x00,
	}) {
		return true
	}
	return false
}

func selectedAccountC0E009A240LateTerminalPayload(payload []byte) bool {
	req, body, ok := selectedAccountKind06RequestBody(payload)
	if !ok || body.BodyLen() != 19 || !bytes.Equal(req.Trailer[:], []byte{0x00, 0x00, 0x01, 0x80}) {
		return false
	}
	bodyBytes := body.Marshal()
	if bytes.Equal(bodyBytes, []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xe0, 0x09, 0xa2, 0x40, 0x00, 0x00,
		0x05, 0x04, 0x20,
	}) {
		return true
	}
	return bytes.Equal(bodyBytes, []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xe0, 0x09, 0xa2, 0x40, 0x00, 0x00,
		0x05, 0x84, 0x20,
	})
}

func selectedAccountShortWorldStateTrailerCompatible(trailer []byte) bool {
	if len(trailer) != 4 {
		return false
	}
	value := binary.BigEndian.Uint32(trailer)
	return value == 0x00000380 || value == 0x00000480
}

func selectedAccountKind06C0A00861024ABody(body []byte) bool {
	return bytes.Equal(body, []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xa0, 0x08, 0x61, 0x02, 0x4a, 0x00,
	})
}

func selectedAccountKind06C0A006610E4ABody(body []byte) bool {
	return bytes.Equal(body, []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xa0, 0x06, 0x61, 0x0e, 0x4a, 0x00,
	})
}

func selectedAccountKind06C0A00621104ABody(body []byte) bool {
	return bytes.Equal(body, []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x31, 0x98, 0x62,
		0x86, 0xc0, 0xa0, 0x06, 0x21, 0x10, 0x4a, 0x00,
	})
}

func selectedAccountC0A001E1124AWithC1200074TailKind06PayloadsMatch(capturedPayload, livePayload []byte) bool {
	capturedReq, capturedBody, ok := selectedAccountKind06RequestBody(capturedPayload)
	if !ok || capturedBody.BodyLen() != 57 || !bytes.Equal(capturedReq.Trailer[:], []byte{0x00, 0x00, 0x00, 0x0c}) {
		return false
	}
	liveReq, liveBody, ok := selectedAccountKind06RequestBody(livePayload)
	if !ok || liveBody.BodyLen() != 78 || !bytes.Equal(liveReq.Trailer[:], []byte{0x00, 0x00, 0x00, 0x80}) {
		return false
	}
	capturedBytes := capturedBody.Marshal()
	if !liveBody.HasPrefix(capturedBytes) {
		return false
	}
	tail, ok := liveBody.TailAfter(len(capturedBytes))
	if !ok {
		return false
	}
	if len(tail) != 21 || !bytes.Equal(tail[:13], []byte{
		0x00, 0x00, 0x00, 0x0f, 0x19, 0x86, 0x28, 0x6c,
		0x12, 0x00, 0x07, 0x40, 0x00,
	}) {
		return false
	}
	return allZeroBytes(tail[13:])
}

func selectedAccountKind06BodyAndTrailer(payload []byte) ([]byte, []byte, bool) {
	req, body, ok := selectedAccountKind06RequestBody(payload)
	if !ok {
		return nil, nil, false
	}
	return body.Marshal(), append([]byte(nil), req.Trailer[:]...), true
}

func buildSelectedAccountNoResponseMap(raw map[SelectedAccountKind][]int) map[selectedAccountFixtureKey]bool {
	out := make(map[selectedAccountFixtureKey]bool)
	for kind, ordinals := range raw {
		for _, ordinal := range ordinals {
			out[selectedAccountFixtureKey{kind: kind, ordinal: ordinal}] = true
		}
	}
	return out
}

func LoadSelectedAccountBurstFixture(name string) (SelectedAccountBurstFixture, bool, error) {
	selectedAccountFixtureCache.RLock()
	cached, cachedOK := selectedAccountFixtureCache.entries[name]
	selectedAccountFixtureCache.RUnlock()
	if cachedOK {
		return cloneSelectedAccountBurstFixture(cached.fixture), cached.ok, cached.err
	}

	def, ok := selectedAccountFixtureDefs[name]
	if !ok {
		return SelectedAccountBurstFixture{}, false, fmt.Errorf("unknown selected-account fixture %q", name)
	}
	fixture, err := loadSelectedAccountBurstFixture(def)
	entry := selectedAccountBurstCacheEntry{fixture: fixture, ok: true, err: err}
	if err != nil {
		if os.IsNotExist(err) {
			entry = selectedAccountBurstCacheEntry{ok: false}
		} else {
			entry.ok = false
		}
	}
	selectedAccountFixtureCache.Lock()
	if existing, ok := selectedAccountFixtureCache.entries[name]; ok {
		entry = existing
	} else {
		selectedAccountFixtureCache.entries[name] = entry
	}
	selectedAccountFixtureCache.Unlock()
	return cloneSelectedAccountBurstFixture(entry.fixture), entry.ok, entry.err
}

func cloneSelectedAccountBurstFixture(fixture SelectedAccountBurstFixture) SelectedAccountBurstFixture {
	fixture.CapturedRequestPayload = append([]byte(nil), fixture.CapturedRequestPayload...)
	if len(fixture.Responses) > 0 {
		responses := make([]SelectedAccountResponse, len(fixture.Responses))
		copy(responses, fixture.Responses)
		for i := range responses {
			responses[i].Body = append([]byte(nil), responses[i].Body...)
		}
		fixture.Responses = responses
	}
	return fixture
}

func loadSelectedAccountBurstFixture(def selectedAccountBurstDef) (SelectedAccountBurstFixture, error) {
	path, err := resolveRepoRelativePath(def.source)
	if err != nil {
		return SelectedAccountBurstFixture{}, err
	}
	file, err := os.Open(path)
	if err != nil {
		return SelectedAccountBurstFixture{}, err
	}
	defer file.Close()

	var fixture SelectedAccountBurstFixture
	var collecting bool
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		row, err := parseFixtureFrame(scanner.Bytes())
		if err != nil {
			return SelectedAccountBurstFixture{}, fmt.Errorf("%s:%d: %w", def.source, lineNo, err)
		}
		if row.Kind != "bap_frame" {
			continue
		}
		if collecting {
			if row.ID == int(MsgSelectedAccountReq) {
				break
			}
			if row.ID != int(MsgSelectedAccountResp) {
				continue
			}
			response, err := ParseSelectedAccountResponse(row.Payload)
			if err != nil {
				return SelectedAccountBurstFixture{}, fmt.Errorf("%s:%d selected-account response: %w", def.source, lineNo, err)
			}
			response.Context = row.Context
			fixture.Responses = append(fixture.Responses, response)
			continue
		}
		if def.frameOrder > 0 {
			if row.FrameOrder != def.frameOrder {
				continue
			}
		} else if row.ConnIndex != def.conn || row.Context != def.context {
			continue
		}
		if row.ID != int(MsgSelectedAccountReq) || row.Context != def.context {
			continue
		}
		request, err := ParseSelectedAccountRequest(row.Payload)
		if err != nil {
			return SelectedAccountBurstFixture{}, fmt.Errorf("%s:%d selected-account request: %w", def.source, lineNo, err)
		}
		fixture = SelectedAccountBurstFixture{
			Name:                   def.name,
			SourcePath:             def.source,
			ConnIndex:              def.conn,
			RequestContext:         def.context,
			RequestKind:            request.Kind,
			RequestBodyLen:         len(request.Body),
			CapturedToken:          request.ServiceToken,
			CapturedRequestPayload: append([]byte(nil), row.Payload...),
			CapturedFrameOrder:     row.FrameOrder,
		}
		collecting = true
	}
	if err := scanner.Err(); err != nil {
		return SelectedAccountBurstFixture{}, err
	}
	if fixture.Name == "" {
		return SelectedAccountBurstFixture{}, fmt.Errorf("selected-account fixture %q context %d not found in %s", def.name, def.context, def.source)
	}
	return fixture, nil
}

func LoadGeneratedResponseFixture(token uint16) (GeneratedResponseFixture, bool, error) {
	return LoadGeneratedResponseFixtureForOrdinal(token, 1)
}

func LoadGeneratedResponseFixtureForOrdinal(token uint16, ordinal int) (GeneratedResponseFixture, bool, error) {
	if ordinal < 1 {
		ordinal = 1
	}
	def, ok := generatedResponseFixtureDefs[generatedResponseFixtureKey{token: token, ordinal: ordinal}]
	if !ok {
		return GeneratedResponseFixture{}, false, nil
	}
	return loadGeneratedResponseFixtureDef(def)
}

func LoadCreateRosterGeneratedResponseFixture() (GeneratedResponseFixture, bool, error) {
	return loadGeneratedResponseFixtureDef(generatedResponseDef{
		name:       GeneratedFixtureCreateRoster,
		source:     createCharacterFixtureSource,
		frameOrder: 389,
		token:      0x00ce,
		ordinal:    2,
	})
}

func LoadVenusMissionRosterGeneratedResponseFixture() (GeneratedResponseFixture, bool, error) {
	return loadGeneratedResponseFixtureDef(generatedResponseDef{
		name:       GeneratedFixtureVenusMissionRoster,
		source:     venusMissionInventoryFixtureSource,
		frameOrder: 566,
		token:      0x00ce,
		ordinal:    1,
	})
}

func LoadCreateEmptyRosterGeneratedResponseFixture() (GeneratedResponseFixture, bool, error) {
	return loadGeneratedResponseFixtureDef(generatedResponseDef{
		name:       GeneratedFixtureCreateEmptyRoster,
		source:     createCharacterFixtureSource,
		frameOrder: 256,
		token:      0x00ce,
		ordinal:    1,
	})
}

func LoadCreateSummaryGeneratedResponseFixture() (GeneratedResponseFixture, bool, error) {
	return loadGeneratedResponseFixtureDef(generatedResponseDef{
		name:       GeneratedFixtureCreateSummary,
		source:     createCharacterFixtureSource,
		frameOrder: 413,
		token:      0x00cd,
		ordinal:    1,
	})
}

func LoadWarlockRosterGeneratedResponseFixture() (GeneratedResponseFixture, bool, error) {
	return loadGeneratedResponseFixtureDef(generatedResponseDef{
		name:       GeneratedFixtureWarlockRoster,
		source:     warlockPostCreateFixtureSource,
		frameOrder: 449,
		token:      0x00ce,
		ordinal:    1,
	})
}

func loadGeneratedResponseFixtureDef(def generatedResponseDef) (GeneratedResponseFixture, bool, error) {
	path, err := resolveRepoRelativePath(def.source)
	if err != nil {
		if os.IsNotExist(err) {
			return GeneratedResponseFixture{}, false, nil
		}
		return GeneratedResponseFixture{}, false, err
	}
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return GeneratedResponseFixture{}, false, nil
		}
		return GeneratedResponseFixture{}, false, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		row, err := parseFixtureFrame(scanner.Bytes())
		if err != nil {
			return GeneratedResponseFixture{}, false, fmt.Errorf("%s:%d: %w", def.source, lineNo, err)
		}
		if row.Kind != "bap_frame" || row.ID != int(MsgGeneratedResponse) || row.FrameOrder != def.frameOrder {
			continue
		}
		if len(row.Payload) < 4 || binary.BigEndian.Uint16(row.Payload[2:4]) != def.token {
			return GeneratedResponseFixture{}, false, fmt.Errorf("generated fixture %q token mismatch", def.name)
		}
		return GeneratedResponseFixture{
			Name:       def.name,
			SourcePath: def.source,
			FrameOrder: def.frameOrder,
			Token:      def.token,
			Ordinal:    def.ordinal,
			Payload:    append([]byte(nil), row.Payload...),
		}, true, nil
	}
	if err := scanner.Err(); err != nil {
		return GeneratedResponseFixture{}, false, err
	}
	return GeneratedResponseFixture{}, false, fmt.Errorf("generated fixture %q frame_order=%d not found in %s", def.name, def.frameOrder, def.source)
}

func LoadDirectorActivityStatusFixture(name string) (DirectorActivityStatusFixture, bool, error) {
	def, ok := directorActivityStatusFixtureDefs[name]
	if !ok {
		return DirectorActivityStatusFixture{}, false, fmt.Errorf("unknown director/activity fixture %q", name)
	}
	path, err := resolveRepoRelativePath(def.source)
	if err != nil {
		if os.IsNotExist(err) {
			return DirectorActivityStatusFixture{}, false, nil
		}
		return DirectorActivityStatusFixture{}, false, err
	}
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return DirectorActivityStatusFixture{}, false, nil
		}
		return DirectorActivityStatusFixture{}, false, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		row, err := parseFixtureFrame(scanner.Bytes())
		if err != nil {
			return DirectorActivityStatusFixture{}, false, fmt.Errorf("%s:%d: %w", def.source, lineNo, err)
		}
		if row.Kind != "bap_frame" || row.ID != int(MsgDirectorActivityResp) || row.FrameOrder != def.frameOrder {
			continue
		}
		subtype, ok := DirectorActivityStatusSubtype(row.Payload)
		if !ok || subtype != def.subtype {
			return DirectorActivityStatusFixture{}, false, fmt.Errorf("director/activity fixture %q subtype = %d, want %d", def.name, subtype, def.subtype)
		}
		return DirectorActivityStatusFixture{
			Name:       def.name,
			SourcePath: def.source,
			FrameOrder: def.frameOrder,
			Subtype:    def.subtype,
			Payload:    append([]byte(nil), row.Payload...),
		}, true, nil
	}
	if err := scanner.Err(); err != nil {
		return DirectorActivityStatusFixture{}, false, err
	}
	return DirectorActivityStatusFixture{}, false, fmt.Errorf("director/activity fixture %q frame_order=%d not found in %s", def.name, def.frameOrder, def.source)
}

func LoadRetailPrefaceFixture(name string) (RetailPrefaceFixture, bool, error) {
	if name == "" {
		name = RetailPrefaceFixtureTowerSoloGold
	}
	def, ok := retailPrefaceFixtureDefs[name]
	if !ok {
		return RetailPrefaceFixture{}, false, fmt.Errorf("unknown retail preface fixture %q", name)
	}
	path, err := resolveRepoRelativePath(def.source)
	if err != nil {
		if os.IsNotExist(err) {
			return RetailPrefaceFixture{}, false, nil
		}
		return RetailPrefaceFixture{}, false, err
	}
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return RetailPrefaceFixture{}, false, nil
		}
		return RetailPrefaceFixture{}, false, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		row, err := parseFixtureFrame(scanner.Bytes())
		if err != nil {
			return RetailPrefaceFixture{}, false, fmt.Errorf("%s:%d: %w", def.source, lineNo, err)
		}
		if row.Kind != "bap_frame" || row.ID != int(MsgRetailPrefaceResp) || row.FrameOrder != def.frameOrder {
			continue
		}
		if len(row.Payload) != 130 || !bytes.Equal(row.Payload[:10], []byte{0x00, 0xc8, 'D', 'E', 'S', 'T', 'I', 'N', 'Y', 0x01}) {
			return RetailPrefaceFixture{}, false, fmt.Errorf("retail preface fixture %q failed marker validation", def.name)
		}
		return RetailPrefaceFixture{
			Name:       def.name,
			SourcePath: def.source,
			FrameOrder: def.frameOrder,
			Context:    row.Context,
			Payload:    append([]byte(nil), row.Payload...),
		}, true, nil
	}
	if err := scanner.Err(); err != nil {
		return RetailPrefaceFixture{}, false, err
	}
	return RetailPrefaceFixture{}, false, fmt.Errorf("retail preface fixture %q frame_order=%d not found in %s", def.name, def.frameOrder, def.source)
}

func LoadActivityStateFixture(name string) (ActivityStateFixture, bool, error) {
	if name == "" {
		name = ActivityStateFixtureHardware20260609PeerOne
	}
	def, ok := activityStateFixtureDefs[name]
	if !ok {
		return ActivityStateFixture{}, false, fmt.Errorf("unknown activity-state fixture %q", name)
	}
	path, err := resolveRepoRelativePath(def.source)
	if err != nil {
		if os.IsNotExist(err) {
			return ActivityStateFixture{}, false, nil
		}
		return ActivityStateFixture{}, false, err
	}
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return ActivityStateFixture{}, false, nil
		}
		return ActivityStateFixture{}, false, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)
	for lineNo := 1; scanner.Scan(); lineNo++ {
		row, err := parseFixtureFrame(scanner.Bytes())
		if err != nil {
			return ActivityStateFixture{}, false, fmt.Errorf("%s:%d: %w", def.source, lineNo, err)
		}
		if row.Kind != "bap_frame" || row.ID != int(MsgActivityState) || row.FrameOrder != def.frameOrder {
			continue
		}
		state, err := ParseCapturedActivityState116(row.Payload)
		if err != nil {
			return ActivityStateFixture{}, false, fmt.Errorf("%s:%d activity-state: %w", def.source, lineNo, err)
		}
		if state.Report.Marker != 0x24 || state.TailMarker != 0x0c020004 {
			return ActivityStateFixture{}, false, fmt.Errorf("activity-state fixture %q failed marker validation", def.name)
		}
		return ActivityStateFixture{
			Name:       def.name,
			SourcePath: def.source,
			FrameOrder: def.frameOrder,
			Context:    row.Context,
			State:      state,
		}, true, nil
	}
	if err := scanner.Err(); err != nil {
		return ActivityStateFixture{}, false, err
	}
	return ActivityStateFixture{}, false, fmt.Errorf("activity-state fixture %q frame_order=%d not found in %s", def.name, def.frameOrder, def.source)
}

func (f SelectedAccountBurstFixture) ResponsesForLiveToken(token [8]byte) []SelectedAccountResponse {
	out := make([]SelectedAccountResponse, 0, len(f.Responses))
	for _, response := range f.Responses {
		payload := response.Marshal()
		if f.CapturedToken != token {
			payload, _ = rewriteSelectedAccountTokenPayload(payload, f.CapturedToken[:], token[:])
		}
		rewritten, err := ParseSelectedAccountResponse(payload)
		if err != nil {
			response.ServiceToken = token
			response.Body = rewriteSelectedAccountTokenBytes(response.Body, f.CapturedToken[:], token[:])
			out = append(out, response)
			continue
		}
		rewritten.Context = response.Context
		out = append(out, rewritten)
	}
	return out
}

type fixtureFrameRow struct {
	Kind       string
	ConnIndex  int
	ID         int
	Context    uint32
	FrameOrder int
	Payload    []byte
}

func parseFixtureFrame(line []byte) (fixtureFrameRow, error) {
	var raw struct {
		Kind       string `json:"kind"`
		ConnIndex  int    `json:"conn_index"`
		ID         int    `json:"id"`
		Context    uint32 `json:"context"`
		FrameOrder int    `json:"frame_order"`
		PayloadHex string `json:"payload_hex"`
	}
	if err := json.Unmarshal(line, &raw); err != nil {
		return fixtureFrameRow{}, err
	}
	var payload []byte
	if raw.PayloadHex != "" {
		decoded, err := hex.DecodeString(raw.PayloadHex)
		if err != nil {
			return fixtureFrameRow{}, err
		}
		payload = decoded
	}
	return fixtureFrameRow{
		Kind:       raw.Kind,
		ConnIndex:  raw.ConnIndex,
		ID:         raw.ID,
		Context:    raw.Context,
		FrameOrder: raw.FrameOrder,
		Payload:    payload,
	}, nil
}
