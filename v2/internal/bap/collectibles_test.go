package bap

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func TestPatrolLaunchCanPersistCollectibleRewards(t *testing.T) {
	t.Parallel()
	main := newPeerPublicationSession(t, NewRegistry(), nil, "collectible-patrol")
	ctx := t.Context()
	if err := main.selectStoryInstance(ctx, true, 1, "cosmodrome-patrol"); err != nil {
		t.Fatal(err)
	}
	account, character, err := main.accountProjectionState(ctx)
	if err != nil {
		t.Fatal(err)
	}
	award := db.ActivityAward{InstanceID: main.activity.id, EventID: "harvest",
		AccountID: account.ID, CharacterID: character.ID,
		Stacks: []db.StackAward{{ItemHash: 2882093969, Quantity: 1}}}
	if _, applied, err := main.server.Store.ApplyActivityAward(ctx, award); err != nil || !applied {
		t.Fatalf("patrol reward rejected: applied=%v err=%v", applied, err)
	}
	if _, applied, err := main.server.Store.ApplyActivityAward(ctx, award); err != nil || applied {
		t.Fatalf("patrol retry was not idempotent: applied=%v err=%v", applied, err)
	}
}

func hardwareMaterialIncident(t *testing.T) CollectibleIncident {
	t.Helper()
	data, err := os.ReadFile("../../../captures/ps3/analysis/20260911-spinmetal/pickup-position.json")
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Observations []struct {
			Events  []uint16 `json:"events"`
			Payload string   `json:"payload_hex"`
		} `json:"observations"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	observation := fixture.Observations[0]
	payload, err := hex.DecodeString(observation.Payload)
	if err != nil {
		t.Fatal(err)
	}
	incident, err := DecodeCollectibleIncident(StoryIncident{Events: observation.Events, Payload: payload})
	if err != nil {
		t.Fatal(err)
	}
	return incident
}

func TestHardwareHarvestMatchesAuthoredPlacementAndOwnedActor(t *testing.T) {
	t.Parallel()
	report := hardwareMaterialIncident(t)
	if !report.ownedBy(0x200000000ef35ec8) || report.ownedBy(0x200000000ef35ec9) || report.Target != 0xde9cb611 || report.MapBubble != 6 {
		t.Fatalf("incorrect hardware interaction: %+v", report)
	}
	catalogs, err := collectibleCatalogs()
	if err != nil {
		t.Fatal(err)
	}
	catalog := catalogs["patrol_world"]
	var controller collectibleController
	for _, candidate := range catalog.Controllers {
		if candidate.Sensor == (StorySensorKey{0xbdf9e3c6, 4, 6}) {
			controller = candidate
		}
	}
	if len(controller.Candidates) <= 17 || controller.Candidates[17].Position != report.Position {
		t.Fatal("independent hardware node is absent from its authored controller")
	}
	const index int32 = 48
	world := &publicWorldState{Owners: map[int32]publicSceneOwner{}, Scenes: map[int32]*publicSceneState{}, Collectibles: map[StorySensorKey]*publicCollectibleState{}}
	core := &selectedAccountCore{PublicWorld: world, MissionAuthority: map[StorySensorKey]missionSensorState{}}
	s := &Session{selectedCore: core}
	world.Owners[index] = publicSceneOwner{s, core}
	state := &publicCollectibleState{Definition: controller, Authority: ObjectInitialState{Generation: 1, Enabled: true}, Observed: true, Candidate: 17}
	world.Collectibles[controller.Sensor] = state
	if world.matchCollectibleClaim(&Session{}, core, index, report, catalog) != nil || world.matchCollectibleClaim(s, core, 56, report, catalog) != nil {
		t.Fatal("foreign admission or zone authorized a harvest")
	}
	claim := world.matchCollectibleClaim(s, core, index, report, catalog)
	if claim == nil || claim.Generation != 1 {
		t.Fatal("active authored node not claimable")
	}
	now := time.Now()
	state.Claimed, state.RespawnAt = true, now.Add(collectibleRespawnDelay)
	state.Authority = ObjectInitialState{Generation: 2}
	core.advancePublicCollectiblesLocked(index, now)
	if state.Authority.Enabled {
		t.Fatal("collected node respawned before deadline")
	}
	core.advancePublicCollectiblesLocked(index, state.RespawnAt)
	if !state.Authority.Enabled || state.Authority.Generation != 3 || state.Observed {
		t.Fatal("respawn failed to create a new native generation requiring new observation")
	}
	if replay := world.matchCollectibleClaim(s, core, index, report, catalog); replay == nil || replay.Generation != 1 {
		t.Fatal("old incident claimed the respawn generation")
	}
	newReport := report
	newReport.Header.Serial++
	if world.matchCollectibleClaim(s, core, index, newReport, catalog) != nil {
		t.Fatal("unobserved respawn authorized a grant")
	}
}

// Incident serials come from each client's own producer. Another player's
// report that reuses a serial must claim its own node, not collide with the
// first player's retained claim.
func TestCollectibleClaimsAreScopedToTheReportingCharacter(t *testing.T) {
	t.Parallel()
	first := hardwareMaterialIncident(t)
	catalogs, err := collectibleCatalogs()
	if err != nil {
		t.Fatal(err)
	}
	catalog := catalogs["patrol_world"]
	var controller collectibleController
	for _, candidate := range catalog.Controllers {
		if candidate.Sensor == (StorySensorKey{0xbdf9e3c6, 4, 6}) {
			controller = candidate
		}
	}
	const index int32 = 48
	world := &publicWorldState{Owners: map[int32]publicSceneOwner{}, Scenes: map[int32]*publicSceneState{}, Collectibles: map[StorySensorKey]*publicCollectibleState{}}
	core := &selectedAccountCore{PublicWorld: world, MissionAuthority: map[StorySensorKey]missionSensorState{}}
	s := &Session{selectedCore: core}
	world.Owners[index] = publicSceneOwner{s, core}
	firstNode := &publicCollectibleState{Definition: controller, Authority: ObjectInitialState{Generation: 1, Enabled: true}, Observed: true, Candidate: 17}
	world.Collectibles[controller.Sensor] = firstNode
	if world.matchCollectibleClaim(s, core, index, first, catalog) == nil {
		t.Fatal("first character could not claim its node")
	}
	firstNode.Claimed = true

	second := first
	second.Header.Subject.Key++
	second.Actor.CharacterKey = second.Header.Subject.Key
	other := -1
	for i, candidate := range controller.Candidates {
		if i != 17 && collectibleInScene(controller.Scopes, index) && catalog.Templates[candidate.Template].TargetHash == first.Target {
			other = i
			second.Position = candidate.Position
			break
		}
	}
	if other < 0 {
		t.Fatal("fixture needs a second node of the same template")
	}
	secondSensor := controller.Sensor
	secondSensor.Index++
	world.Collectibles[secondSensor] = &publicCollectibleState{Definition: controller, Authority: ObjectInitialState{Generation: 1, Enabled: true}, Observed: true, Candidate: int32(other)}
	if world.matchCollectibleClaim(s, core, index, second, catalog) == nil {
		t.Fatal("second character's report collided with another producer's serial")
	}
}
