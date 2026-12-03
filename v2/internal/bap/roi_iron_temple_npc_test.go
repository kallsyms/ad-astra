package bap

import (
	"encoding/json"
	"os"
	"testing"
)

func TestROITempleNPCNativeScenePublishesFixedActorAllocations(t *testing.T) {
	data, err := os.ReadFile("../../../progress_logs/ps4-port/roi-iron-temple-npc-source.json")
	if err != nil {
		t.Fatal(err)
	}
	var source struct {
		Actors []struct {
			Name  string `json:"name"`
			Index int    `json:"index"`
			Auth  string `json:"auth_schema"`
		} `json:"actors"`
	}
	if err := json.Unmarshal(data, &source); err != nil || len(source.Actors) != 4 {
		t.Fatal("native NPC source", err)
	}
	_, primary, _ := roiFilmTrial(t, roiIronTempleSelection)
	core := primary.selectedCore
	body, err := core.buildDestinationSensorSnapshot(8, true, true)
	if err != nil {
		t.Fatal(err)
	}
	records, err := readInitialSensorRecords(body)
	if err != nil {
		t.Fatal(err)
	}
	for _, actor := range source.Actors {
		if actor.Auth != "80800868" {
			t.Fatal("NPC source changed actor schema", actor.Name)
		}
		key := StorySensorKey{roiTempleTorchRegistry, 2, actor.Index}
		record, present := records[key]
		if !present {
			t.Fatal("native social snapshot omitted fixed NPC", actor.Name)
		}
		r := newBubbleReader(record.Data)
		reset, authorityPresent := r.bit(), r.bit()
		if !reset || !authorityPresent {
			t.Fatal("NPC constructor/authority omitted", actor.Name)
		}
		// The independent hardware authority reader checks the complete F2
		// extent and rejects a synthesized sensed payload. The native F2
		// descriptor uses this same generation/enabled prefix.
		authority, err := readDevilsLairActorAuthority(record)
		generationPresent, generation := r.bit(), r.u(31)
		unknown04, unknown05, enabled := r.u(2), r.u(3), r.bit()
		if err != nil || authority.Field0 == nil || *authority.Field0 != 1 || !generationPresent || generation != 1 || unknown04 != 1 || unknown05 != 1 || !enabled {
			t.Fatal("NPC allocation omitted generation/enabled or invented sensed state", actor.Name, err)
		}
	}
	// An allocated current-life actor is retained across refresh/re-entry;
	// initial content defaults cannot replace it with generation1.
	key := StorySensorKey{roiTempleTorchRegistry, 2, source.Actors[0].Index}
	current := ActorSensorState{Generation: resourcePointer(uint32(5)), Enabled: true}
	core.MissionAuthority[key] = current // Explicit retained-current allocation fixture.
	if _, err := core.buildDestinationSensorSnapshot(8, false, false); err != nil {
		t.Fatal(err)
	}
	retained, ok := core.MissionAuthority[key].(ActorSensorState)
	if !ok || retained.Generation == nil || *retained.Generation != 5 || !retained.Enabled {
		t.Fatal("scene refresh replaced current NPC allocation")
	}
}

func TestROITempleNPCInitializationStaysOnOwnedSocialMap(t *testing.T) {
	scene, err := destinationPackageScene(roiIronTempleCatalog, 8)
	if err != nil {
		t.Fatal(err)
	}
	for _, role := range []SelectedAccountStreamRole{SelectedAccountCurrentWorldStream, SelectedAccountTargetWorldStream} {
		core := &selectedAccountCore{Catalog: roiIronTempleCatalog, Role: role}
		if err := initializeROIIronTempleScene(core, scene); err != nil || len(core.SensorAuthority) != 0 || len(core.MissionAuthority) != 0 {
			t.Fatal("ambient service allocated private NPC", err)
		}
	}
	mapZero, err := destinationPackageScene(roiIronTempleCatalog, 0)
	if err != nil {
		t.Fatal(err)
	}
	core := &selectedAccountCore{Catalog: roiIronTempleCatalog, Role: SelectedAccountPrimaryStream}
	if err := initializeROIIronTempleScene(core, mapZero); err != nil || len(core.SensorAuthority) != 0 || len(core.MissionAuthority) != 0 {
		t.Fatal("unrelated scene allocated Temple NPC", err)
	}
}
