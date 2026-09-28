package bap

import "fmt"

const (
	towerSoloGoldFixtureSource    = "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl"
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
)

var coreEvidenceFixtureDefs = map[string]selectedAccountBurstDef{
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

func init() {
	for name, definition := range coreEvidenceFixtureDefs {
		selectedAccountFixtureDefs[name] = definition
	}
}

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
