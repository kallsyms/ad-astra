package bap

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

func TestAmbientPlayerInitializationRetainsObservedStateWithoutRefreshReset(t *testing.T) {
	t.Parallel()
	join := SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: 77}}
	core := &selectedAccountCore{Join: join, Membership: initialSelectedAccountMembership(join)}
	core.Membership.Slots[1] = core.Membership.Slots[0]
	foreign := join
	foreign.Identity.CharacterKey = 88
	core.Membership.Slots[0] = newSelectedAccountGroup(foreign)
	active := uint32(3)
	core.Membership.Counters[0], core.Membership.Counters[1] = &active, &active
	characters, err := core.ambientPlayerCharacters(16)
	if err != nil || characters[0] != 88 || characters[1] != 77 {
		t.Fatalf("initial occupied roster: %v %v", characters, err)
	}
	key := StorySensorKey{0xeaaf16e2, 12, 1}
	initial := core.ambientPlayerRecord(key, characters[1], true, true)
	if initial.Authority.Unknown70 != -1 || initial.Sense == nil || !initial.Sense.Reset || initial.Sense.State.CharacterKey != 0 || initial.Sense.State.Unknown6E != 0 {
		t.Fatal("ambient initialization lost independent sensed defaults")
	}
	live := *initial.Authority
	live.LevelMetric = 12.5
	live.Core.Unknown08 = true
	core.Senses = map[StorySensorKey]StorySenseRecord{key: {Sensor: key, PlayerState: &live, Sequence: 6}}
	core.PlayerSenseOwners = map[StorySensorKey]uint64{key: 77}
	committed := core.ambientPlayerRecord(key, characters[1], true, true)
	if committed.Sense != nil || core.Senses[key].Sequence != 6 || committed.Authority.LevelMetric != live.LevelMetric || committed.Authority.CharacterKey != 77 {
		t.Fatal("committed snapshot lost retained server observation")
	}
	// Ownership comes from admitted ingestion, even when a sensed buffer's
	// character field is empty. Authority keeps the admitted character.
	live.CharacterKey = 0
	refresh := core.ambientPlayerRecord(key, characters[1], false, false)
	if refresh.Reset || refresh.Sense != nil || refresh.Authority.LevelMetric != live.LevelMetric || refresh.Authority.CharacterKey != 77 {
		t.Fatal("refresh reset sensed state or lost live authority")
	}
	empty := initialPlayerSensorState(0)
	core.MissionAuthority = map[StorySensorKey]missionSensorState{key: missionPlayerState{empty}}
	stale := live
	stale.CharacterKey = 99
	core.Senses[key] = StorySenseRecord{Sensor: key, PlayerState: &stale, Sequence: 9}
	core.PlayerSenseOwners[key] = 99
	replaced := core.ambientPlayerRecord(key, 77, true, true)
	if replaced.Authority.CharacterKey != 77 || replaced.Authority.LevelMetric != 0 || replaced.Sense == nil || replaced.Sense.Sequence != 0 {
		t.Fatal("empty or stale retained slot overwrote the joining player")
	}
	// A retained sensor assignment takes precedence over the initial group
	// convention. Group one can occupy sensor four; feedback must follow it.
	live.CharacterKey = 77
	moved := StorySensorKey{0xeaaf16e2, 12, 4}
	core.MissionAuthority = map[StorySensorKey]missionSensorState{moved: missionPlayerState{live}}
	if slot, err := core.localAmbientPlayerIndex(); err != nil || slot != 4 {
		t.Fatalf("retained player placement: %d %v", slot, err)
	}
}

func TestAmbientPlayerDepartureDoesNotLeakIntoRejoin(t *testing.T) {
	t.Parallel()
	join := SelectedAccountJoin{Identity: SelectedAccountJoinIdentity{CharacterKey: 77}}
	core := &selectedAccountCore{
		Join: join, Catalog: "patrol_world", Role: SelectedAccountCurrentWorldStream,
		Membership: initialSelectedAccountMembership(join),
	}
	key := StorySensorKey{0xeaaf16e2, 12, 0}
	state := initialPlayerSensorState(77)
	state.ObjectTokens = []uint32{123}
	core.MissionAuthority = map[StorySensorKey]missionSensorState{key: missionPlayerState{state}}
	core.Senses = map[StorySensorKey]StorySenseRecord{key: {PlayerState: &state, Sequence: 11}}
	core.PlayerSenseOwners = map[StorySensorKey]uint64{key: 77}
	loading := int8(2)
	delta := towerMembership{}
	delta.Slots[0].Authority = &worldAuthority{State: &loading}
	core.mergeMembership(delta)
	if _, ok := core.MissionAuthority[key]; !ok || core.Senses[key].Sequence != 11 {
		t.Fatal("loading-state change retired a connected player")
	}
	// Connected removal precedes disconnect reason and reservation cleanup.
	removed := uint32(0)
	delta.Counters[0] = &removed
	core.mergeMembership(delta)
	characters, err := core.ambientPlayerCharacters(16)
	if err != nil || characters[0] != 0 || len(core.MissionAuthority) != 0 || len(core.Senses) != 0 {
		t.Fatalf("departed player retained state: %v %v", characters, err)
	}
	empty := core.ambientPlayerRecord(key, characters[0], true, false)
	if empty.Authority.CharacterKey != 0 || len(empty.Authority.ObjectTokens) != 0 || empty.Sense != nil {
		t.Fatal("empty authority inherited departed instance")
	}
	rejoined := towerMembership{}
	connected := uint32(1)
	rejoined.Counters[0] = &connected
	core.mergeMembership(rejoined)
	characters, err = core.ambientPlayerCharacters(16)
	if err != nil || characters[0] != 77 {
		t.Fatalf("same character rejoin: %v %v", characters, err)
	}
	fresh := core.ambientPlayerRecord(key, characters[0], true, true)
	if len(fresh.Authority.ObjectTokens) != 0 || fresh.Sense == nil || fresh.Sense.Sequence != 0 || fresh.Sense.State.CharacterKey != 0 {
		t.Fatal("rejoined player inherited previous instance")
	}
}

// The native C06 fixture supplies live values, but only the admitted slot
// identifies their owner. Its historical character is not this fresh account.
func TestAmbientPlayerObservationUsesAdmittedOwner(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("testdata/venus-prelude-senses.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixtures []struct {
		SchemaHex string `json:"schema_hex"`
	}
	if err := json.Unmarshal(data, &fixtures); err != nil || len(fixtures) == 0 {
		t.Fatal("missing native observation", err)
	}
	body, err := hex.DecodeString(fixtures[0].SchemaHex)
	if err != nil {
		t.Fatal(err)
	}
	_, session := admittedPublicWorldForTest(t, venusIshtarActivity)
	core := session.selectedCore
	core.Published = true
	core.Membership.Slots[0].Authority.Current = &worldReference{bubbleReference: bubbleReference{Index: 80}}
	if err := session.claimPublicScene(core, 80); err != nil {
		t.Fatal(err)
	}
	request := NewSelectedAccountRequest(session.currentServiceToken(), SAKind06, body, 0)
	rows, err := session.destinationCoreSensorFeedback(request)
	if err != nil {
		t.Fatal(err)
	}
	key := StorySensorKey{0xeaaf16e2, 12, 0}
	live := core.Senses[key]
	character := core.Join.Identity.CharacterKey
	if live.PlayerState == nil || core.PlayerSenseOwners[key] != character {
		t.Fatal("native observation lost admitted ownership")
	}
	records := feedbackRecordKeys(t, rows)
	ack, err := parsePlayerSensorRecord(records[key])
	if err != nil || !ack.Reset || ack.Sense != nil || ack.Authority.CharacterKey != character || ack.Authority.Core != live.PlayerState.Core {
		t.Fatal("ambient readiness did not acknowledge the admitted player without resetting observations", err)
	}
	if repeated, err := session.destinationCoreSensorFeedback(request); err != nil || len(repeated) != 0 {
		t.Fatal("duplicate observation republished ambient player", err)
	}
	player := core.ambientPlayerRecord(key, character, false, false)
	if player.Authority.CharacterKey != character || player.Authority.LevelMetric != live.PlayerState.LevelMetric || player.Authority.Core != live.PlayerState.Core {
		t.Fatal("live values lost or captured identity used as authority")
	}
}
