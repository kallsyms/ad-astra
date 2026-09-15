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
	towerSoloGoldFixtureSource    = "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl"
	moonDarkBeyondFixtureSource   = "captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl"
	marsExclusionFixtureSource    = "captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl"
	activityStateFixtureSource    = "captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl"
	venusMissionFixtureSource     = "captures/ps3/traffic/20260728-122404/decrypted/decrypted_bap.jsonl"
	venusEyeMissionFixtureSource  = "captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl"
	towerMissionHostFixtureSource = "captures/ps3/traffic/20260529-001245/decrypted/decrypted_bap.jsonl"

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

	SAFixtureVenusMissionSetup           = "venus-20260728-selected-account-setup"
	SAFixtureVenusMissionHeartbeatOne    = "venus-20260728-selected-account-heartbeat-1"
	SAFixtureVenusMissionHeartbeatTwo    = "venus-20260728-selected-account-heartbeat-2"
	SAFixtureVenusMissionKeepaliveOne    = "venus-20260728-selected-account-keepalive-1"
	SAFixtureVenusMissionAuthUpdate3     = "venus-20260728-selected-account-authoritative-update-3"
	SAFixtureVenusMissionAuthUpdate4     = "venus-20260728-selected-account-authoritative-update-4"
	SAFixtureVenusMissionKeepaliveThree  = "venus-20260728-selected-account-keepalive-3"
	SAFixtureVenusMissionKeepaliveFour   = "venus-20260728-selected-account-keepalive-4"
	SAFixtureVenusMissionKeepaliveSix    = "venus-20260728-selected-account-keepalive-6"
	SAFixtureVenusMissionAuthUpdate5     = "venus-20260728-selected-account-authoritative-update-5"
	SAFixtureVenusMissionAuthUpdate6     = "venus-20260728-selected-account-authoritative-update-6"
	SAFixtureVenusMissionMembership5     = "venus-20260728-selected-account-membership-5"
	SAFixtureVenusMissionMembership6     = "venus-20260728-selected-account-membership-6"
	SAFixtureVenusMissionWorldHandoff    = "venus-20260728-selected-account-world-handoff"
	SAFixtureVenusMissionHandoffMember7  = "venus-20260728-selected-account-world-handoff-membership-7"
	SAFixtureVenusMissionHandoffKind06   = "venus-20260728-selected-account-world-handoff-kind-06"
	SAFixtureVenusMissionLateSensors     = "venus-20260728-selected-account-late-sensors"
	SAFixtureVenusMissionPeerPrep        = "venus-20260728-selected-account-peer-prep"
	SAFixtureVenusMissionPostPeerAuth    = "venus-20260728-selected-account-post-peer-auth"
	SAFixtureVenusEyePrimaryAuthority23  = "venus-eye-20260730-primary-authority-23"
	SAFixtureVenusEyeWorldAuthority23    = "venus-eye-20260730-world-authority-23"
	SAFixtureCosmodromePatrolSetup       = "cosmodrome-patrol-20260730-selected-account-setup"
	SAFixtureMarsPatrolActivityState     = "mars-patrol-20260730-global-activity-state"
	SAFixtureVenusWorldSetup             = "venus-20260728-world-selected-account-setup"
	SAFixtureVenusWorldAuthUpdate1       = "venus-20260728-world-authoritative-update-1"
	SAFixtureVenusWorldInit              = "venus-20260728-world-selected-account-init"
	SAFixtureVenusWorldMembership2       = "venus-20260728-world-membership-2"
	SAFixtureVenusWorldKind06_5          = "venus-20260728-world-kind-06-5"
	SAFixtureVenusWorldAuthUpdate5       = "venus-20260728-world-authoritative-update-5"
	SAFixtureVenusWorldKind06_19         = "venus-20260728-world-kind-06-19"
	SAFixtureVenusWorldKind06_26         = "venus-20260728-world-kind-06-26"
	SAFixtureVenusWorldKind06_31         = "venus-20260728-world-kind-06-31"
	SAFixtureVenusWorldKind06_33         = "venus-20260728-world-kind-06-33"
	SAFixtureVenusWorldKind06_34         = "venus-20260728-world-kind-06-34"
	SAFixtureVenusWorldMembership3       = "venus-20260728-world-membership-3"
	SAFixtureVenusWorldPostPeerAuth      = "venus-20260728-world-post-peer-auth"
	SAFixtureVenusWorldKind06_36         = "venus-20260728-world-kind-06-36"
	SAFixtureVenusWorldKind06_43         = "venus-20260728-world-kind-06-43"
	SAFixtureVenusWorldMembership4       = "venus-20260728-world-membership-4"
	SAFixtureVenusWorldMembership5       = "venus-20260728-world-membership-5"
	SAFixtureVenusWorldKind06_48         = "venus-20260728-world-kind-06-48"
	SAFixtureVenusWorldKind06_49         = "venus-20260728-world-kind-06-49"
	SAFixtureVenusWorldKind19_1          = "venus-20260728-world-kind-19-1"
	SAFixtureVenusWorldAuthUpdate13      = "venus-20260728-world-authoritative-update-13"
	SAFixtureVenusWorldKind1A_1          = "venus-20260728-world-kind-1a-1"
	SAFixtureVenusMissionHostSetup       = "venus-20260728-mission-host-selected-account-setup"
	SAFixtureVenusMissionHostState       = "venus-20260728-mission-host-state"
	SAFixtureVenusMissionHostAuthorize   = "venus-20260728-mission-host-authorize"
	SAFixtureVenusMissionHostMember3     = "venus-20260728-mission-host-membership-3"
	SAFixtureVenusMissionHostMember4     = "venus-20260728-mission-host-membership-4"
	SAFixtureVenusMissionHostStateSync   = "venus-20260728-mission-host-state-sync"
	SAFixtureVenusMissionHostLocalFinish = "venus-20260728-mission-host-local-heartbeat-finish"
	SAFixtureTowerMissionHostLocalState  = "tower-20260529-mission-host-local-state"
	SAFixtureTowerMissionHostLocalAuth   = "tower-20260529-mission-host-local-authority"
	SAFixtureTowerMissionHostLocalHB     = "tower-20260529-mission-host-local-heartbeat"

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

	DirectorFixtureTowerSoloSubtype4          = "tower-solo-gold-director-subtype-4-selection"
	DirectorFixtureMoonDarkBeyondSubtype4     = "moon-dark-beyond-20260616-director-subtype-4-selection"
	DirectorFixtureMarsExclusionZoneSubtype4  = "mars-exclusion-zone-20260730-director-subtype-4-selection"
	DirectorFixtureCosmodromePatrolSubtype4   = "cosmodrome-patrol-20260730-director-subtype-4-selection"
	DirectorFixtureWorldMissionSubtype4       = "venus-20260728-world-mission-director-subtype-4-selection"
	DirectorFixtureVenusPeerReservationStatus = "venus-20260728-director-peer-reservation-status"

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
	name               string
	source             string
	conn               int
	context            uint32
	frameOrder         int
	responseFrameOrder int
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
	SAFixtureVenusMissionMembership6:    {name: SAFixtureVenusMissionMembership6, source: venusMissionFixtureSource, context: 27, frameOrder: 13935},
	SAFixtureVenusMissionWorldHandoff:   {name: SAFixtureVenusMissionWorldHandoff, source: venusMissionFixtureSource, context: 31, frameOrder: 13963},
	SAFixtureVenusMissionHandoffMember7: {name: SAFixtureVenusMissionHandoffMember7, source: venusMissionFixtureSource, context: 32, frameOrder: 14013},
	SAFixtureVenusMissionHandoffKind06:  {name: SAFixtureVenusMissionHandoffKind06, source: venusMissionFixtureSource, context: 34, frameOrder: 14019},
	SAFixtureVenusMissionLateSensors:    {name: SAFixtureVenusMissionLateSensors, source: venusMissionFixtureSource, context: 39, frameOrder: 14076},
	SAFixtureVenusMissionPeerPrep:       {name: SAFixtureVenusMissionPeerPrep, source: venusMissionFixtureSource, context: 40, frameOrder: 14094},
	SAFixtureVenusMissionPostPeerAuth:   {name: SAFixtureVenusMissionPostPeerAuth, source: venusMissionFixtureSource, context: 42, frameOrder: 14107},
	SAFixtureVenusEyePrimaryAuthority23: {name: SAFixtureVenusEyePrimaryAuthority23, source: venusEyeMissionFixtureSource, context: 120, frameOrder: 31132},
	SAFixtureVenusEyeWorldAuthority23:   {name: SAFixtureVenusEyeWorldAuthority23, source: venusEyeMissionFixtureSource, context: 89, frameOrder: 31117, responseFrameOrder: 31136},
	// This is the locally authoritative patrol_deltas_com01 activity socket.
	// Main-BAP activity-prep rows repeat its setup identity and clocks.
	SAFixtureCosmodromePatrolSetup: {name: SAFixtureCosmodromePatrolSetup, source: marsExclusionFixtureSource, context: 3, frameOrder: 13479},
	// This request opens the locally authoritative patrol_deltas_com01 socket.
	// Its response burst contains a compact, variable-free patrol global-state
	// row that is a better arbitrary-patrol carrier than Venus mission state.
	SAFixtureMarsPatrolActivityState:   {name: SAFixtureMarsPatrolActivityState, source: marsExclusionFixtureSource, context: 4, frameOrder: 14340, responseFrameOrder: 14341},
	SAFixtureVenusWorldSetup:           {name: SAFixtureVenusWorldSetup, source: venusMissionFixtureSource, context: 3, frameOrder: 13939},
	SAFixtureVenusWorldAuthUpdate1:     {name: SAFixtureVenusWorldAuthUpdate1, source: venusMissionFixtureSource, context: 5, frameOrder: 13956},
	SAFixtureVenusWorldInit:            {name: SAFixtureVenusWorldInit, source: venusMissionFixtureSource, context: 10, frameOrder: 13960},
	SAFixtureVenusWorldMembership2:     {name: SAFixtureVenusWorldMembership2, source: venusMissionFixtureSource, context: 11, frameOrder: 13998},
	SAFixtureVenusWorldKind06_5:        {name: SAFixtureVenusWorldKind06_5, source: venusMissionFixtureSource, context: 18, frameOrder: 14021},
	SAFixtureVenusWorldAuthUpdate5:     {name: SAFixtureVenusWorldAuthUpdate5, source: venusMissionFixtureSource, context: 30, frameOrder: 14034},
	SAFixtureVenusWorldKind06_19:       {name: SAFixtureVenusWorldKind06_19, source: venusMissionFixtureSource, context: 36, frameOrder: 14040},
	SAFixtureVenusWorldKind06_26:       {name: SAFixtureVenusWorldKind06_26, source: venusMissionFixtureSource, context: 43, frameOrder: 14061},
	SAFixtureVenusWorldKind06_31:       {name: SAFixtureVenusWorldKind06_31, source: venusMissionFixtureSource, context: 48, frameOrder: 14073},
	SAFixtureVenusWorldKind06_33:       {name: SAFixtureVenusWorldKind06_33, source: venusMissionFixtureSource, context: 50, frameOrder: 14079},
	SAFixtureVenusWorldKind06_34:       {name: SAFixtureVenusWorldKind06_34, source: venusMissionFixtureSource, context: 53, frameOrder: 14095},
	SAFixtureVenusWorldMembership3:     {name: SAFixtureVenusWorldMembership3, source: venusMissionFixtureSource, context: 55, frameOrder: 14111},
	SAFixtureVenusWorldPostPeerAuth:    {name: SAFixtureVenusWorldPostPeerAuth, source: venusMissionFixtureSource, context: 55, frameOrder: 14111},
	SAFixtureVenusWorldKind06_36:       {name: SAFixtureVenusWorldKind06_36, source: venusMissionFixtureSource, context: 58, frameOrder: 14132},
	SAFixtureVenusWorldKind06_43:       {name: SAFixtureVenusWorldKind06_43, source: venusMissionFixtureSource, context: 67, frameOrder: 14156},
	SAFixtureVenusWorldMembership4:     {name: SAFixtureVenusWorldMembership4, source: venusMissionFixtureSource, context: 68, frameOrder: 14167},
	SAFixtureVenusWorldMembership5:     {name: SAFixtureVenusWorldMembership5, source: venusMissionFixtureSource, context: 69, frameOrder: 14179},
	SAFixtureVenusWorldKind06_48:       {name: SAFixtureVenusWorldKind06_48, source: venusMissionFixtureSource, context: 76, frameOrder: 14220},
	SAFixtureVenusWorldKind06_49:       {name: SAFixtureVenusWorldKind06_49, source: venusMissionFixtureSource, context: 78, frameOrder: 14236},
	SAFixtureVenusWorldKind19_1:        {name: SAFixtureVenusWorldKind19_1, source: venusMissionFixtureSource, context: 85, frameOrder: 14260},
	SAFixtureVenusWorldAuthUpdate13:    {name: SAFixtureVenusWorldAuthUpdate13, source: venusMissionFixtureSource, context: 89, frameOrder: 14276},
	SAFixtureVenusWorldKind1A_1:        {name: SAFixtureVenusWorldKind1A_1, source: venusMissionFixtureSource, context: 91, frameOrder: 14295},
	SAFixtureVenusMissionHostSetup:     {name: SAFixtureVenusMissionHostSetup, source: venusMissionFixtureSource, context: 3, frameOrder: 14192},
	SAFixtureVenusMissionHostState:     {name: SAFixtureVenusMissionHostState, source: venusMissionFixtureSource, context: 6, frameOrder: 14209},
	SAFixtureVenusMissionHostAuthorize: {name: SAFixtureVenusMissionHostAuthorize, source: venusMissionFixtureSource, context: 8, frameOrder: 14215},
	SAFixtureVenusMissionHostMember3:   {name: SAFixtureVenusMissionHostMember3, source: venusMissionFixtureSource, context: 9, frameOrder: 14224},
	SAFixtureVenusMissionHostMember4:   {name: SAFixtureVenusMissionHostMember4, source: venusMissionFixtureSource, context: 10, frameOrder: 14232},
	SAFixtureVenusMissionHostStateSync: {name: SAFixtureVenusMissionHostStateSync, source: venusMissionFixtureSource, context: 12, frameOrder: 14262},
	// A later live Venus world socket uses the same 1311-byte heartbeat plus
	// kind-0x0e/three-byte authority tail emitted by RPCS3's local mission
	// host. Anchor on the last request in that batch so the fixture includes
	// the five-row completion wave which follows it.
	SAFixtureVenusMissionHostLocalFinish: {name: SAFixtureVenusMissionHostLocalFinish, source: venusMissionFixtureSource, context: 312, frameOrder: 25735},
	// These three Tower fixtures are anchored to the last request in each
	// hardware request batch. Their rows are used only for the local no-peer
	// mission-host body family and receive additional request-mirror rewrites.
	SAFixtureTowerMissionHostLocalState: {name: SAFixtureTowerMissionHostLocalState, source: towerMissionHostFixtureSource, context: 8, frameOrder: 15598},
	SAFixtureTowerMissionHostLocalAuth:  {name: SAFixtureTowerMissionHostLocalAuth, source: towerMissionHostFixtureSource, context: 12, frameOrder: 15614},
	SAFixtureTowerMissionHostLocalHB:    {name: SAFixtureTowerMissionHostLocalHB, source: towerMissionHostFixtureSource, context: 13, frameOrder: 15628},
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
	case req.Kind == SAMembershipAcknowledgement && ordinal == 6:
		return SAFixtureVenusMissionMembership6
	case req.Kind == SAClientAuthoritativeDataUpdate &&
		((len(req.Body) == 130 && req.Body[4] == 0xc2) ||
			(len(req.Body) == 121 && req.Body[4] == 0xb1)):
		// Hardware finishes the original activity socket with a 130-byte c2
		// update while the world socket is coming online. RPCS3 has also emitted
		// the equivalent transition as a 121-byte b1 update on this first socket.
		// The ordinal is not stable: the c2 update was #9 in one local run, while
		// a compact terminal update occupied #10. Match the typed body shape so
		// that compact terminal update remains capture-silent.
		return SAFixtureVenusMissionWorldHandoff
	case req.Kind == SAMembershipAcknowledgement && ordinal == 7:
		return SAFixtureVenusMissionHandoffMember7
	case req.Kind == SAKind06 && ordinal == 1:
		return SAFixtureVenusMissionHandoffKind06
	default:
		return ""
	}
}

func selectedAccountVenusFixtureNamesOverride(req SelectedAccountRequest, ordinal int) ([]string, bool) {
	// Once the Venus activity phase is selected, every unmapped request is
	// capture-silent. Falling through to Tower is unsafe: notably, the first
	// Venus 0x30 would receive a Tower 0x12 row, membership trailer 5 would
	// receive the Tower membership status, and the fourth 0x25 heartbeat would
	// receive a synthetic minimal status immediately before the world socket
	// terminates. None of those responses exist in the hardware Venus stream.
	if name := selectedAccountVenusFixtureNameForRequest(req, ordinal); name != "" {
		return []string{name}, true
	}
	return nil, true
}

var selectedAccountVenusWorldKind06FixtureNames = []string{
	SAFixtureVenusWorldKind06_19,
	SAFixtureVenusWorldKind06_26,
	SAFixtureVenusWorldKind06_31,
	SAFixtureVenusWorldKind06_33,
	SAFixtureVenusWorldKind06_34,
	SAFixtureVenusWorldKind06_36,
	SAFixtureVenusWorldKind06_43,
	SAFixtureVenusWorldKind06_48,
	SAFixtureVenusWorldKind06_49,
}

func selectedAccountVenusWorldKind06FixtureNameForPayload(payload []byte) string {
	liveReq, err := ParseSelectedAccountRequest(payload)
	if err != nil || liveReq.Kind != SAKind06 {
		return ""
	}

	// Prefer a complete body/trailer match. Some later world requests have the
	// same body but different trailers and produce different response bursts.
	for _, name := range selectedAccountVenusWorldKind06FixtureNames {
		fixture, ok, err := LoadSelectedAccountBurstFixture(name)
		if err != nil || !ok {
			continue
		}
		capturedReq, err := ParseSelectedAccountRequest(fixture.CapturedRequestPayload)
		if err == nil && bytes.Equal(capturedReq.Body, liveReq.Body) && capturedReq.Trailer == liveReq.Trailer {
			return name
		}
	}

	// The live request stream can encode an equivalent short-request trailer
	// differently from the hardware capture. Accept the established kind-06
	// compatibility rules only when they identify one unambiguous fixture.
	matched := ""
	for _, name := range selectedAccountVenusWorldKind06FixtureNames {
		fixture, ok, err := LoadSelectedAccountBurstFixture(name)
		if err != nil || !ok || !selectedAccountKind06PayloadsMatch(fixture.CapturedRequestPayload, payload) {
			continue
		}
		if matched != "" {
			return ""
		}
		matched = name
	}
	return matched
}

func selectedAccountVenusWorldFixtureNamesOverride(req SelectedAccountRequest, ordinal int, payload []byte) ([]string, bool) {
	// The second activity connection in the hardware Venus launch is the world
	// phase, not a retry of the first activity setup. Keep this phase isolated
	// from both the first Venus fixture family and the Tower ordinal fallbacks.
	switch {
	case req.Kind == SAJoinRequest && ordinal == 1:
		return []string{SAFixtureVenusWorldSetup}, true
	case req.Kind == SAClientAuthoritativeDataUpdate && len(req.Body) == 121 && req.Body[4] == 0xb1:
		return []string{SAFixtureVenusWorldInit}, true
	case req.Kind == SAMembershipAcknowledgement && binary.BigEndian.Uint32(req.Trailer[:]) == 3:
		return []string{SAFixtureVenusWorldMembership2}, true
	case req.Kind == SAKind06 && ordinal == 5:
		// RPCS3's early Venus world stream uses a sibling of the captured
		// request rather than an exact payload match. This response has been
		// verified to advance the live stream.
		return []string{SAFixtureVenusWorldKind06_5}, true
	case req.Kind == SAClientAuthoritativeDataUpdate && len(req.Body) == 18 && req.Body[4] == 0xc2:
		return []string{SAFixtureVenusWorldAuthUpdate5}, true
	case req.Kind == SAMembershipAcknowledgement && binary.BigEndian.Uint32(req.Trailer[:]) == 7:
		return []string{SAFixtureVenusWorldMembership3}, true
	case req.Kind == SAMembershipAcknowledgement && binary.BigEndian.Uint32(req.Trailer[:]) == 9:
		return []string{SAFixtureVenusWorldMembership4}, true
	case req.Kind == SAMembershipAcknowledgement && binary.BigEndian.Uint32(req.Trailer[:]) == 10:
		return []string{SAFixtureVenusWorldMembership5}, true
	case req.Kind == SAKind06:
		if name := selectedAccountVenusWorldKind06FixtureNameForPayload(payload); name != "" {
			return []string{name}, true
		}
		return nil, true
	case req.Kind == SelectedAccountKind(0x19) && ordinal == 1:
		return []string{SAFixtureVenusWorldKind19_1}, true
	case req.Kind == SAClientAuthoritativeDataUpdate && ordinal == 13:
		return []string{SAFixtureVenusWorldAuthUpdate13}, true
	case req.Kind == SelectedAccountKind(0x1a) && ordinal == 1:
		return []string{SAFixtureVenusWorldKind1A_1}, true
	default:
		return nil, true
	}
}

func selectedAccountVenusMissionHostFixtureNamesOverride(req SelectedAccountRequest, ordinal int) ([]string, bool) {
	// The third activity connection is the mission host phase. Its setup is a
	// distinct capture family. Hardware Venus emits 377/100-byte authoritative
	// bodies, while the local no-peer RPCS3 host emits a shorter 163/10/13-byte
	// family. The local shapes currently use the matching Tower host rows plus
	// request-mirror projection; direct substitution of the captured Venus
	// 1245/216-byte rows was live-negative. Retry sockets also emit a merged
	// 171-byte sibling; tested response mappings for that shape remain
	// live-negative, so it stays explicitly silent here.
	switch {
	case req.Kind == SAJoinRequest && ordinal == 1:
		return []string{SAFixtureVenusMissionHostSetup}, true
	case req.Kind == SAClientAuthoritativeDataUpdate && len(req.Body) == 13:
		return []string{SAFixtureTowerMissionHostLocalAuth}, true
	case req.Kind == SASendClientHeartbeat && len(req.Body) == 1311 && ordinal == 1:
		return []string{SAFixtureTowerMissionHostLocalState}, true
	case req.Kind == SASendClientHeartbeat && len(req.Body) == 1311 && ordinal == 2:
		return []string{SAFixtureTowerMissionHostLocalHB}, true
	case req.Kind == SAClientAuthoritativeDataUpdate && len(req.Body) == 377:
		return []string{SAFixtureVenusMissionHostState}, true
	case req.Kind == SAClientAuthoritativeDataUpdate && len(req.Body) == 100:
		return []string{SAFixtureVenusMissionHostAuthorize}, true
	case req.Kind == SAMembershipAcknowledgement && binary.BigEndian.Uint32(req.Trailer[:]) == 3:
		return []string{SAFixtureVenusMissionHostMember3}, true
	case req.Kind == SAMembershipAcknowledgement && binary.BigEndian.Uint32(req.Trailer[:]) == 4:
		return []string{SAFixtureVenusMissionHostMember4}, true
	case req.Kind == SelectedAccountKind(0x20) && ordinal == 1:
		return []string{SAFixtureVenusMissionHostStateSync}, true
	}
	return nil, true
}

// projectVenusWorldRoutedJoin validates that the captured and live joins have
// the same typed shape, but preserves the complete live request. In particular,
// setup E0[2:8] is the console MAC address, not a peer or route handle. An
// earlier experiment copied the hardware MAC into RPCS3's join and thereby
// made the world response internally refer to a foreign console.
func projectVenusWorldRoutedJoin(capturedPayload, livePayload []byte) ([]byte, bool) {
	if _, _, err := ParseSelectedAccountSetup03Request(capturedPayload); err != nil {
		return livePayload, false
	}
	if _, _, err := ParseSelectedAccountSetup03Request(livePayload); err != nil {
		return livePayload, false
	}
	if len(capturedPayload) != len(livePayload) {
		return livePayload, false
	}
	return append([]byte(nil), livePayload...), true
}

// rewriteVenusActivityPrepResourcePayload projects the first activity
// connection identity embedded in the cross-session main-BAP resource burst.
// The retail context-74 resource repeats both the selected-account service
// token and the setup D1 connection handle. Leaving either captured value in a
// live RPCS3 session makes the client report 0x00ab NO CONNECTION.
func rewriteVenusActivityPrepResourcePayload(payload, capturedSetup, liveSetup []byte, clocks venusActivityPrepClocks) ([]byte, bool) {
	return rewriteVenusActivityPrepResourcePayloadWithClocks(payload, capturedSetup, liveSetup, clocks)
}

func rewriteVenusActivityPrepResourcePayloadAt(payload, capturedSetup, liveSetup []byte, nowUnix uint32) ([]byte, bool) {
	return rewriteVenusActivityPrepResourcePayloadWithClocks(payload, capturedSetup, liveSetup, venusActivityPrepClocks{Unix: nowUnix})
}

type venusActivityPrepClocks struct {
	Unix          uint32
	GlobalTicks   uint32
	SelectedTicks uint32
	RewriteTicks  bool
}

func rewriteVenusActivityPrepResourcePayloadWithClocks(payload, capturedSetup, liveSetup []byte, clocks venusActivityPrepClocks) ([]byte, bool) {
	capturedRequest, capturedBody, err := ParseSelectedAccountSetup03Request(capturedSetup)
	if err != nil {
		return payload, false
	}
	liveRequest, liveBody, err := ParseSelectedAccountSetup03Request(liveSetup)
	if err != nil {
		return payload, false
	}

	out := append([]byte(nil), payload...)
	rewritten := false
	// The selected-character activity row stores this token at bit offset
	// 0x67, while the account mapping row stores it behind a four-bit selector.
	// Search at bit granularity so both schema encodings remain coherent.
	if selectedAccountTokensCanRewrite(capturedRequest.ServiceToken[:], liveRequest.ServiceToken[:]) {
		rewritten = replaceAllEqualLengthBits(out, capturedRequest.ServiceToken[:], liveRequest.ServiceToken[:]) || rewritten
	}
	for _, pair := range [][2][]byte{
		{venusActivityPrepPackedServiceToken(capturedRequest.ServiceToken), venusActivityPrepPackedServiceToken(liveRequest.ServiceToken)},
		{capturedBody.UnkBodyD1[:], liveBody.UnkBodyD1[:]},
	} {
		if len(pair[0]) == 0 || len(pair[0]) != len(pair[1]) || bytes.Equal(pair[0], pair[1]) || allZeroBytes(pair[0]) {
			continue
		}
		rewritten = replaceAllEqualLength(out, pair[0], pair[1]) || rewritten
	}
	if timestampPayload, timestampRewritten := rewriteVenusActivityPrepTimes(out, clocks); timestampRewritten {
		out = timestampPayload
		rewritten = true
	}
	if !rewritten {
		return payload, false
	}
	return out, true
}

const (
	cosmodromePatrolPrepCompactBodyLen      = 3
	cosmodromePatrolPrepCompactIndexBit     = 2
	cosmodromePatrolPrepBroadBodyLen        = 71
	cosmodromePatrolPrepBroadIndexBit       = 7
	cosmodromePatrolPrepBroadRootOrdinalBit = 71
	cosmodromePatrolActivityRootOrdinal     = uint32(4)
	marsExclusionActivityIndex              = int16(193)
	marsExclusionActivityRootOrdinal        = uint32(15)
	marsExclusionActivationActivityIndex    = int16(192)
	marsExclusionActivationRootOrdinal      = uint32(13)
	patrolPlainsActivityRootOrdinal         = uint32(8)
	biasedActivityRootOrdinalZero           = uint64(0x80000000)
)

// rewriteCosmodromePatrolActivityPrepForPlains keeps the captured patrol
// activity-preparation schema and cadence while replacing its portable
// Activity-node short ID and package-local activity-root ordinal. The compact
// e274e8af and broad eb4b8439 rows encode the same biased-i16 node at different
// bit offsets. Only the broad row carries the biased-u32 root ordinal. Deltas
// is node 90/root 4; the residual patrol_plains_com01 target is node 92/root 8.
// Other fields in these rows include live selected-account identity and clocks
// and are projected separately.
func rewriteCosmodromePatrolActivityPrepForPlains(payload []byte) ([]byte, int, error) {
	return rewriteActivityPrepForPlains(payload, patrolDeltasActivityIndex, cosmodromePatrolActivityRootOrdinal)
}

// rewriteMarsExclusionActivityPrepForPlains tests the same portable
// activity-preparation fields on the proven Exclusion Zone carrier. Mars uses
// Activity-node 193 and package-local root ordinal 15 in the same compact and
// broad resource schemas used by the Deltas patrol preparation rows.
func rewriteMarsExclusionActivityPrepForPlains(payload []byte) ([]byte, int, error) {
	return rewriteActivityPrepForPlains(payload, marsExclusionActivityIndex, marsExclusionActivityRootOrdinal)
}

// rewriteMarsExclusionActivationForPlains changes only the exact broad
// selected-character row that produces the later pre-Launch Mars activation
// edge. Unlike the final preparation projector, this intentionally does not
// rewrite compact rows: Run422 established the consumed edge at the broad
// 192/13 tuple in the progression catch-up stream.
func rewriteMarsExclusionActivationForPlains(payload []byte) ([]byte, int, error) {
	list, err := ParseResourceListPayload(append([]byte(nil), payload...))
	if err != nil {
		return payload, 0, err
	}
	from := encodeBiasedI16(marsExclusionActivationActivityIndex)
	to := encodeBiasedI16(patrolPlainsActivityIndex)
	fromRootOrdinal := biasedActivityRootOrdinalZero + uint64(marsExclusionActivationRootOrdinal)
	rewritten := 0
	for parentIndex := range list.Parents {
		parent := &list.Parents[parentIndex]
		for childIndex := range parent.Children {
			child := &parent.Children[childIndex]
			if child.Token != BAP7BTokenSelectedActivity ||
				child.Key != selectedCharacterResourceKey ||
				len(child.Body)*8 < cosmodromePatrolPrepBroadRootOrdinalBit+32 ||
				!bitRangeEqual(child.Body, cosmodromePatrolPrepBroadIndexBit, from, 16) ||
				readMSBUintBits(child.Body, cosmodromePatrolPrepBroadRootOrdinalBit, 32) != fromRootOrdinal {
				continue
			}
			writeBits(child.Body, cosmodromePatrolPrepBroadIndexBit, to, 16)
			writeMSBUintBits(
				child.Body,
				cosmodromePatrolPrepBroadRootOrdinalBit,
				32,
				biasedActivityRootOrdinalZero+uint64(patrolPlainsActivityRootOrdinal),
			)
			rewritten++
		}
	}
	if rewritten == 0 {
		return payload, 0, nil
	}
	out, err := list.MarshalPayload()
	if err != nil {
		return payload, 0, err
	}
	return out, rewritten, nil
}

func rewriteActivityPrepForPlains(payload []byte, sourceIndex int16, sourceRootOrdinal uint32) ([]byte, int, error) {
	// Parsed child bodies alias the input payload. Clone first so a projection
	// cannot mutate the process-wide cached fixture used by later sessions.
	list, err := ParseResourceListPayload(append([]byte(nil), payload...))
	if err != nil {
		return payload, 0, err
	}
	from := encodeBiasedI16(sourceIndex)
	to := encodeBiasedI16(patrolPlainsActivityIndex)
	rewritten := 0
	for parentIndex := range list.Parents {
		parent := &list.Parents[parentIndex]
		for childIndex := range parent.Children {
			child := &parent.Children[childIndex]
			switch {
			case child.Token == BAP7BTokenCompactActivity &&
				child.Key == selectedCharacterResourceKey &&
				len(child.Body)*8 >= cosmodromePatrolPrepCompactIndexBit+16:
				if !bitRangeEqual(child.Body, cosmodromePatrolPrepCompactIndexBit, from, 16) {
					continue
				}
				writeBits(child.Body, cosmodromePatrolPrepCompactIndexBit, to, 16)
				rewritten++
			case child.Token == BAP7BTokenSelectedActivity &&
				child.Key == selectedCharacterResourceKey &&
				len(child.Body)*8 >= cosmodromePatrolPrepBroadRootOrdinalBit+32:
				fromRootOrdinal := biasedActivityRootOrdinalZero + uint64(sourceRootOrdinal)
				if !bitRangeEqual(child.Body, cosmodromePatrolPrepBroadIndexBit, from, 16) ||
					readMSBUintBits(child.Body, cosmodromePatrolPrepBroadRootOrdinalBit, 32) != fromRootOrdinal {
					continue
				}
				writeBits(child.Body, cosmodromePatrolPrepBroadIndexBit, to, 16)
				writeMSBUintBits(
					child.Body,
					cosmodromePatrolPrepBroadRootOrdinalBit,
					32,
					biasedActivityRootOrdinalZero+uint64(patrolPlainsActivityRootOrdinal),
				)
				rewritten++
			}
		}
	}
	if rewritten == 0 {
		return payload, 0, nil
	}
	out, err := list.MarshalPayload()
	if err != nil {
		return payload, 0, err
	}
	return out, rewritten, nil
}

const (
	venusActivityPrepGlobalTicksBit   = 376
	venusActivityPrepSelectedTicksBit = 396
	venusActivityPrepDoubleUnixBit    = 460
	venusActivityPrepUnixBit          = 532
)

func rewriteVenusActivityPrepTimes(payload []byte, clocks venusActivityPrepClocks) ([]byte, bool) {
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return payload, false
	}
	rewritten := false
	for parentIndex := range list.Parents {
		parent := &list.Parents[parentIndex]
		for childIndex := range parent.Children {
			child := &parent.Children[childIndex]
			if child.Token != BAP7BTokenSelectedActivity || len(child.Body)*8 < venusActivityPrepUnixBit+32 {
				continue
			}
			capturedUnix := uint32(readMSBUintBits(child.Body, venusActivityPrepUnixBit, 32))
			capturedDoubleUnix := uint32(readMSBUintBits(child.Body, venusActivityPrepDoubleUnixBit, 32))
			// This narrow signature distinguishes the Venus activity-prep codec
			// tail from other selected-character deltas. Across hardware captures
			// the two fields equal the packet Unix time and twice that time.
			if capturedUnix == 0 || capturedDoubleUnix != capturedUnix*2 {
				continue
			}
			writeMSBUintBits(child.Body, venusActivityPrepDoubleUnixBit, 32, uint64(clocks.Unix*2))
			writeMSBUintBits(child.Body, venusActivityPrepUnixBit, 32, uint64(clocks.Unix))
			rewritten = capturedUnix != clocks.Unix
			if clocks.RewriteTicks {
				capturedGlobalTicks := uint32(readMSBUintBits(child.Body, venusActivityPrepGlobalTicksBit, 20))
				capturedSelectedTicks := uint32(readMSBUintBits(child.Body, venusActivityPrepSelectedTicksBit, 32))
				globalTicks := clocks.GlobalTicks & ((1 << 20) - 1)
				writeMSBUintBits(child.Body, venusActivityPrepGlobalTicksBit, 20, uint64(globalTicks))
				writeMSBUintBits(child.Body, venusActivityPrepSelectedTicksBit, 32, uint64(clocks.SelectedTicks))
				rewritten = rewritten || capturedGlobalTicks != globalTicks || capturedSelectedTicks != clocks.SelectedTicks
			}
		}
	}
	if !rewritten {
		return payload, false
	}
	out, err := list.MarshalPayload()
	if err != nil {
		return payload, false
	}
	return out, true
}

// rewriteVenusLateClockResourcePayload projects the compact selected-activity
// clock row published immediately before the late generated 0x02be boundary.
// Its 20-byte body carries the same three clocks as the larger activity-prep
// row: global 8 Hz ticks, selected-character 4 Hz ticks, and doubled Unix time.
// Replaying the captured values leaves this state older than the already-live
// activity row, so RPCS3 skips the generated request that c78 causes on retail.
func rewriteVenusLateClockResourcePayload(payload []byte, clocks venusActivityPrepClocks) ([]byte, bool) {
	list, err := ParseResourceListPayload(payload)
	if err != nil {
		return payload, false
	}
	rewritten := false
	for parentIndex := range list.Parents {
		parent := &list.Parents[parentIndex]
		for childIndex := range parent.Children {
			child := &parent.Children[childIndex]
			if child.Token != BAP7BTokenSelectedActivity || len(child.Body) != 20 ||
				child.Body[0] != 0x00 || child.Body[1] != 0x4c ||
				child.Body[18] != 0x00 || child.Body[19] != 0x00 {
				continue
			}
			capturedDoubleUnix := binary.BigEndian.Uint64(child.Body[10:18])
			if capturedDoubleUnix == 0 || capturedDoubleUnix&1 != 0 {
				continue
			}
			if clocks.RewriteTicks {
				binary.BigEndian.PutUint32(child.Body[2:6], clocks.GlobalTicks)
				binary.BigEndian.PutUint32(child.Body[6:10], clocks.SelectedTicks)
			}
			binary.BigEndian.PutUint64(child.Body[10:18], uint64(clocks.Unix)*2)
			rewritten = true
		}
	}
	if !rewritten {
		return payload, false
	}
	out, err := list.MarshalPayload()
	if err != nil {
		return payload, false
	}
	return out, true
}

func venusActivityPrepPackedServiceToken(token [8]byte) []byte {
	// Context 74 stores a 4-bit selector (3), the 64-bit token, then four
	// padding bits. Preserve that wrapper while projecting the token.
	packed := selectedAccountShiftLeftBE(token[:], 4, 9, 0)
	packed[0] |= 0x30
	return packed
}

func rewriteVenusWorldLinkedActivityToken(responses []SelectedAccountResponse, linkedToken [8]byte) []SelectedAccountResponse {
	linkedActivity, ok, err := LoadSelectedAccountBurstFixture(SAFixtureVenusMissionSetup)
	if err != nil || !ok {
		return responses
	}
	if allZeroBytes(linkedToken[:]) {
		return responses
	}
	// The hardware world connection embeds the first activity connection's
	// service token in three state-row fields. Its own fixture token rewrite
	// cannot see that cross-connection reference. Keep it distinct from the
	// world socket's own live token, matching retail's two-session model.
	for i := range responses {
		responses[i].Body = rewriteSelectedAccountTokenBytes(responses[i].Body, linkedActivity.CapturedToken[:], linkedToken[:])
	}
	return responses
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
	SAIncident:                true,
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
	{token: GeneratedTokenProfileGate, ordinal: 1}:           {name: GeneratedFixtureTowerSoloProfileGate, source: towerSoloGoldFixtureSource, frameOrder: 108, token: GeneratedTokenProfileGate, ordinal: 1},
	{token: GeneratedTokenCharacterRoster, ordinal: 1}:       {name: GeneratedFixtureTowerSoloRoster, source: towerSoloGoldFixtureSource, frameOrder: 110, token: GeneratedTokenCharacterRoster, ordinal: 1},
	{token: GeneratedTokenSummary, ordinal: 1}:               {name: GeneratedFixtureTowerSoloSummary, source: towerSoloGoldFixtureSource, frameOrder: 181, token: GeneratedTokenSummary, ordinal: 1},
	{token: GeneratedTokenSummary, ordinal: 2}:               {name: GeneratedFixtureTowerSoloSummary2, source: towerSoloGoldFixtureSource, frameOrder: 504, token: GeneratedTokenSummary, ordinal: 2},
	{token: GeneratedTokenActivityParticipation, ordinal: 1}: {name: GeneratedFixtureTowerSolo02BEFirst, source: towerSoloGoldFixtureSource, frameOrder: 191, token: GeneratedTokenActivityParticipation, ordinal: 1},
	{token: GeneratedTokenActivityParticipation, ordinal: 2}: {name: GeneratedFixtureTowerSolo02BESecond, source: towerSoloGoldFixtureSource, frameOrder: 208, token: GeneratedTokenActivityParticipation, ordinal: 2},
	{token: GeneratedTokenActivityParticipation, ordinal: 3}: {name: GeneratedFixtureTowerSolo02BEThird, source: towerSoloGoldFixtureSource, frameOrder: 239, token: GeneratedTokenActivityParticipation, ordinal: 3},
	{token: 0x0068, ordinal: 1}:                              {name: GeneratedFixtureTowerSolo0068, source: towerSoloGoldFixtureSource, frameOrder: 214, token: 0x0068, ordinal: 1},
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
	DirectorFixtureMoonDarkBeyondSubtype4: {
		name:       DirectorFixtureMoonDarkBeyondSubtype4,
		source:     moonDarkBeyondFixtureSource,
		frameOrder: 246,
		subtype:    DirectorActivitySubtypeDirectorSelection,
	},
	DirectorFixtureMarsExclusionZoneSubtype4: {
		name:       DirectorFixtureMarsExclusionZoneSubtype4,
		source:     marsExclusionFixtureSource,
		frameOrder: 37912,
		subtype:    DirectorActivitySubtypeDirectorSelection,
	},
	DirectorFixtureCosmodromePatrolSubtype4: {
		name:       DirectorFixtureCosmodromePatrolSubtype4,
		source:     marsExclusionFixtureSource,
		frameOrder: 13451,
		subtype:    DirectorActivitySubtypeDirectorSelection,
	},
	DirectorFixtureWorldMissionSubtype4: {
		name:       DirectorFixtureWorldMissionSubtype4,
		source:     venusMissionFixtureSource,
		frameOrder: 13785,
		subtype:    DirectorActivitySubtypeDirectorSelection,
	},
	DirectorFixtureVenusPeerReservationStatus: {
		name:       DirectorFixtureVenusPeerReservationStatus,
		source:     venusMissionFixtureSource,
		frameOrder: 14102,
		subtype:    DirectorActivitySubtypePeerReservation,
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

// WarmVenusMissionPeerReservationFixtures loads every capture-derived burst
// used by the time-sensitive Venus peer-reservation handoff. Loading a burst
// scans its capture the first time; doing that after the client's early world
// sensor can consume the entire interval before the primary heartbeat arrives.
func WarmVenusMissionPeerReservationFixtures() error {
	fixtures := map[string]int{
		SAFixtureVenusMissionPeerPrep:       3,
		SAFixtureVenusWorldKind06_34:        4,
		SAFixtureVenusMissionPostPeerAuth:   3,
		SAFixtureVenusWorldPostPeerAuth:     3,
		SAFixtureVenusEyePrimaryAuthority23: 4,
		SAFixtureVenusEyeWorldAuthority23:   4,
	}
	for name, wantResponses := range fixtures {
		fixture, ok, err := LoadSelectedAccountBurstFixture(name)
		if err != nil {
			return err
		}
		if !ok || len(fixture.Responses) != wantResponses {
			return fmt.Errorf("venus peer-reservation fixture %q has %d responses", name, len(fixture.Responses))
		}
	}
	for _, name := range []string{
		ResourceFixtureVenusMissionSelectionPrelude,
		ResourceFixtureVenusMissionSelectionOne,
		ResourceFixtureVenusMissionSelectionTwo,
		ResourceFixtureVenusMissionSelectionThree,
		ResourceFixtureVenusMissionSelectionFour,
		ResourceFixtureVenusMissionSelectionFive,
		ResourceFixtureVenusMissionSelectionSix,
		ResourceFixtureVenusMissionPostDirectorOne,
		ResourceFixtureVenusMissionPostDirectorTwo,
		ResourceFixtureVenusMissionPreLatePeerState,
		ResourceFixtureVenusMissionLatePeerStateOne,
		ResourceFixtureVenusMissionLatePeerStateTwo,
		ResourceFixtureVenusMissionLatePeerStateThree,
	} {
		fixture, ok, err := LoadNamedResourceFixture(name)
		if err != nil {
			return err
		}
		if !ok || fixture.List.ParentCount() == 0 {
			return fmt.Errorf("venus peer-reservation resource fixture %q is unavailable", name)
		}
	}
	return nil
}

// LoadMarsPatrolGlobalActivityStateBody returns the compact global-state body
// from the locally authoritative patrol_deltas_com01 activity socket. The
// source burst also contains an ordinary status row, which is intentionally
// excluded here.
func LoadMarsPatrolGlobalActivityStateBody() ([]byte, bool, error) {
	fixture, ok, err := LoadSelectedAccountBurstFixture(SAFixtureMarsPatrolActivityState)
	if err != nil || !ok {
		return nil, ok, err
	}
	var body []byte
	for _, response := range fixture.Responses {
		if response.RowKind != SAGlobalActivityState {
			continue
		}
		if body != nil {
			return nil, false, fmt.Errorf("mars patrol activity-state fixture has multiple global-state rows")
		}
		body = append([]byte(nil), response.Body...)
	}
	if body == nil {
		return nil, false, fmt.Errorf("mars patrol activity-state fixture has no global-state row")
	}
	return body, true, nil
}

// WarmPatrolPlainsOasisActivityAuthorityFixture avoids scanning the large
// multi-activity hardware capture inside the launch's timing-sensitive
// selected-account response and main-BAP resource paths.
func WarmPatrolPlainsOasisActivityAuthorityFixture() error {
	body, ok, err := LoadMarsPatrolGlobalActivityStateBody()
	if err != nil {
		return err
	}
	if !ok || len(body) != patrolGlobalActivityStateBodyLen {
		return fmt.Errorf("mars patrol global activity-state fixture has length %d", len(body))
	}
	for _, name := range []string{
		ResourceFixtureCosmodromePatrolPostDirectorOne,
		ResourceFixtureCosmodromePatrolPostDirectorTwo,
		ResourceFixtureCosmodromePatrolActivityPrepOne,
		ResourceFixtureCosmodromePatrolActivityPrepTwo,
		ResourceFixtureCosmodromePatrolActivityPrepThree,
		ResourceFixtureCosmodromePatrolActivityPrepFour,
		// The Plains/Oasis experiment currently uses the installed Exclusion
		// Zone activity as its Director/admission carrier. Its destination
		// projection therefore resolves these Mars companions even though the
		// selected-account authority row is built from the patrol carrier above.
		// Loading the five prep rows lazily at the semantic activity gate takes
		// several seconds and turns the client-visible C30 ordering into a disk
		// timing race. Warm both groups before accepting a connection so the gate
		// controls publication rather than capture parsing latency.
		ResourceFixtureMarsExclusionPostDirectorOne,
		ResourceFixtureMarsExclusionPostDirectorTwo,
		ResourceFixtureMarsExclusionActivityPrepZero,
		ResourceFixtureMarsExclusionActivityPrepOne,
		ResourceFixtureMarsExclusionActivityPrepTwo,
		ResourceFixtureMarsExclusionActivityPrepThree,
		ResourceFixtureMarsExclusionActivityPrepFour,
	} {
		fixture, ok, err := LoadNamedResourceFixture(name)
		if err != nil {
			return err
		}
		if !ok || fixture.List.ParentCount() == 0 {
			return fmt.Errorf("cosmodrome patrol companion resource fixture %q is unavailable", name)
		}
	}
	return nil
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
				request, err := ParseSelectedAccountRequest(row.Payload)
				if err != nil {
					return SelectedAccountBurstFixture{}, fmt.Errorf("%s:%d selected-account request: %w", def.source, lineNo, err)
				}
				// Activity sockets share one capture stream and their requests can
				// interleave. Only the next request for this fixture's service
				// token terminates its response burst; a request from the other
				// activity socket must not hide later same-token responses.
				if request.ServiceToken == fixture.CapturedToken &&
					(def.responseFrameOrder == 0 || row.FrameOrder >= def.responseFrameOrder) {
					break
				}
				continue
			}
			if row.ID != int(MsgSelectedAccountResp) {
				continue
			}
			response, err := ParseSelectedAccountResponse(row.Payload)
			if err != nil {
				return SelectedAccountBurstFixture{}, fmt.Errorf("%s:%d selected-account response: %w", def.source, lineNo, err)
			}
			// Hardware can interleave responses for the first activity socket
			// while a later world-socket request is pending. A fixture burst is
			// scoped to the service token captured on its request; otherwise the
			// world continuation accidentally absorbs rows from the other socket.
			if response.ServiceToken != fixture.CapturedToken {
				continue
			}
			if def.responseFrameOrder > 0 && row.FrameOrder < def.responseFrameOrder {
				continue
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
		token:      GeneratedTokenCharacterRoster,
		ordinal:    2,
	})
}

func LoadVenusMissionRosterGeneratedResponseFixture() (GeneratedResponseFixture, bool, error) {
	return loadGeneratedResponseFixtureDef(generatedResponseDef{
		name:       GeneratedFixtureVenusMissionRoster,
		source:     venusMissionInventoryFixtureSource,
		frameOrder: 566,
		token:      GeneratedTokenCharacterRoster,
		ordinal:    1,
	})
}

func LoadCreateEmptyRosterGeneratedResponseFixture() (GeneratedResponseFixture, bool, error) {
	return loadGeneratedResponseFixtureDef(generatedResponseDef{
		name:       GeneratedFixtureCreateEmptyRoster,
		source:     createCharacterFixtureSource,
		frameOrder: 256,
		token:      GeneratedTokenCharacterRoster,
		ordinal:    1,
	})
}

func LoadCreateSummaryGeneratedResponseFixture() (GeneratedResponseFixture, bool, error) {
	return loadGeneratedResponseFixtureDef(generatedResponseDef{
		name:       GeneratedFixtureCreateSummary,
		source:     createCharacterFixtureSource,
		frameOrder: 413,
		token:      GeneratedTokenSummary,
		ordinal:    1,
	})
}

func LoadWarlockRosterGeneratedResponseFixture() (GeneratedResponseFixture, bool, error) {
	return loadGeneratedResponseFixtureDef(generatedResponseDef{
		name:       GeneratedFixtureWarlockRoster,
		source:     warlockPostCreateFixtureSource,
		frameOrder: 449,
		token:      GeneratedTokenCharacterRoster,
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
