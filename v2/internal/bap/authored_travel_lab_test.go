//go:build d1labtravel

package bap

import (
	"encoding/hex"
	"reflect"
	"slices"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestLabAuthoredTravelSiteScope(t *testing.T) {
	plague := roiPlaguelandsChapter()
	tomb := roiTombChapter()
	for _, trial := range []struct {
		name, catalog, phase, scene, earned string
		selection                           DirectorSelection
		slice                               int32
		hash                                uint32
		cleared, allowed                    bool
	}{
		{name: "strike bridge", selection: roiWretchedEyeSelection, catalog: roiStrikeCatalog, slice: 24, phase: "approach", hash: 0xa5c3b8a2, allowed: true},
		{name: "wrong selection", selection: devilsLairActivity, catalog: roiStrikeCatalog, slice: 24, phase: "approach", hash: 0xa5c3b8a2},
		{name: "wrong catalog", selection: roiRaidNormalSelection, catalog: roiStrikeCatalog, slice: 168, phase: "foundry", hash: 0x04eb550b},
		{name: "ambiguous Foundry group", selection: roiRaidNormalSelection, catalog: roiRaidCatalog, slice: 168, phase: "foundry", hash: 0x58d91a3a},
		{name: "wrong raid slice", selection: roiRaidNormalSelection, catalog: roiRaidCatalog, slice: 24, phase: "nest", hash: 0x7892b07e},
		{name: "Nest entry", selection: roiRaidNormalSelection, catalog: roiRaidCatalog, slice: 192, phase: "nest", hash: 0x7892b07e, allowed: true},
		{name: "unearned upper monitor", selection: roiRaidNormalSelection, catalog: roiRaidCatalog, slice: 192, phase: "nest", hash: 0x94da5263},
		{name: "unearned boss clear", selection: roiRaidNormalSelection, catalog: roiRaidCatalog, slice: 192, phase: "nest-boss", hash: 0xdaff91c5},
		{name: "earned boss clear", selection: roiRaidNormalSelection, catalog: roiRaidCatalog, slice: 192, phase: "nest-boss", hash: 0xdaff91c5, cleared: true, allowed: true},
		{name: "Nest exit trigger overlap", selection: roiRaidNormalSelection, catalog: roiRaidCatalog, slice: 192, phase: "nest-exit", hash: 0x6327c016},
		{name: "Siege combat entry", selection: roiRaidNormalSelection, catalog: roiRaidCatalog, slice: 184, phase: "horizon", hash: 0x6327c016, allowed: true},
		{name: "Siege wall trigger overlap", selection: roiRaidNormalSelection, catalog: roiRaidCatalog, slice: 184, phase: "horizon", hash: 0xae5e79e3},
		{name: "Aksis after airlock", selection: roiRaidNormalSelection, catalog: roiRaidCatalog, slice: 72, phase: "guard", hash: 0x471ad214, allowed: true},
		{name: "Battery before ingress", selection: plague.Selection, catalog: plague.Catalog, slice: 160, scene: "slice-160", phase: "disable-guns", hash: 0x95214d41},
		{name: "Battery mismatched scene", selection: plague.Selection, catalog: plague.Catalog, slice: 160, scene: "slice-32", phase: "disable-guns", earned: "assault-fortifications", hash: 0x95214d41},
		{name: "Battery gun lane", selection: plague.Selection, catalog: plague.Catalog, slice: 160, scene: "slice-160", phase: "disable-guns", earned: "assault-fortifications", hash: 0x95214d41, allowed: true},
		{name: "Tomb after chamber entry", selection: tomb.Selection, catalog: tomb.Catalog, slice: 152, scene: "slice-152", phase: "access-replicator", earned: "enter-siva-chamber", hash: roiTombChamberRespawn, allowed: true},
		{name: "Tomb earned scanner return", selection: tomb.Selection, catalog: tomb.Catalog, slice: 152, scene: "slice-152", phase: "resume-self-destruct", earned: "defeat-remaining-iron-lords", hash: roiTombChamberRespawn, allowed: true},
		{name: "Tomb escape trigger", selection: tomb.Selection, catalog: tomb.Catalog, slice: 152, scene: "slice-152", phase: "escape-explosion", earned: "resume-self-destruct", hash: 0xcf6e9041},
	} {
		t.Run(trial.name, func(t *testing.T) {
			state := map[string]any{"phase": trial.phase, "scene": trial.scene, "phaseCleared": trial.cleared}
			if trial.earned != "" {
				state["earnedStages"] = map[string]any{trial.earned: true}
			}
			groups := labTravelGroups(trial.selection, trial.catalog, trial.slice, state)
			got := slices.ContainsFunc(groups, func(group labTravelGroup) bool { return group.hash == trial.hash })
			if got != trial.allowed {
				t.Fatalf("group %08x allowed = %v, want %v", trial.hash, got, trial.allowed)
			}
		})
	}
}

func TestLabAuthoredTravelPreservesWretchedActivityAndPublishesSameSlice(t *testing.T) {
	activity, session, _, written := resumeAllocationFixture(t)
	definition := roiWretchedEyeDefinition()
	activity.id, activity.selection, activity.policy = t.Name(), roiWretchedEyeSelection, &definition
	runtime, err := game.OpenDefinition(t.Context(), activity.id, "travel-owner", game.WretchedEyeDefinition(), nil)
	if err != nil {
		t.Fatal(err)
	}
	activity.game = runtime
	if err := runtime.Dispatch(t.Context(), game.Event{ID: "lab-ready", Type: "activity.ready"}); err != nil {
		t.Fatal(err)
	}
	if err := runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
	session.id, session.role, session.authenticatedAccountID = "lab-activity", "activity", "travel-owner"
	session.server = &Server{clientBuild: bapwire.ClientBuildOrbis56578}
	session.lifetime = t.Context()
	core := session.selectedCore
	core.Selection, core.Catalog = roiWretchedEyeSelection, roiStrikeCatalog
	core.Story, core.Published, core.ClientSceneInitialized = &storyMissionState{Started: true}, true, true
	core.Admission = &ActivityAdmissionLayout{Registry: roiStrikeCommon, FirstPlayer: 4, PlayerSlots: 16}
	core.Load.Epoch = 3
	key := core.primaryPlayerSensorKey()
	player := PlayerSensorState{Core: PlayerCore{ContentOrdinal: 3, Unknown08: true, Unknown09: true}}
	core.Senses = map[StorySensorKey]StorySenseRecord{
		key: {Sensor: key, Sequence: 2, LoadEpoch: 3, PlayerState: &player},
	}
	current := bubbleReference{Index: 24, Ordinal: 24, Hash: EmptyDefinitionHash}
	session.towerBubble = towerBubbleState{active: true, sensorEpoch: 3, current: &current}
	registry := NewRegistry()
	registry.register(session)

	req := AuthoredTravelRequest{Session: session.id, Activity: activity.id, Group: "a5c3b8a2"}
	old := runtime.Snapshot()
	stale := req
	stale.Activity = "different-instance"
	if err := registry.RequestAuthoredTravel(stale); err == nil {
		t.Fatal("stale instance request was accepted")
	}
	player.Core.Unknown0A = true
	if err := registry.RequestAuthoredTravel(req); err == nil {
		t.Fatal("dead player request was accepted")
	}
	player.Core.Unknown0A = false
	session.towerBubble.pendingDestinationScene = &pendingDestinationScene{}
	if err := registry.RequestAuthoredTravel(req); err == nil {
		t.Fatal("pending destination scene was accepted")
	}
	session.towerBubble.pendingDestinationScene = nil
	// The actual Wretched bridge capture has a Requested neighbor throughout
	// the active Current before the first settled named-group load.
	session.towerBubble.requested = &bubbleReference{Index: 48}
	if status := registry.AuthoredTravelStatus(); len(status) != 1 || len(status[0].Groups) != 3 {
		t.Fatalf("expected the three settled Wretched bridge groups, got %+v", status)
	}
	if err := registry.RequestAuthoredTravel(req); err != nil {
		t.Fatal(err)
	}
	want := WorldLoadReference{Unknown00: 2, Index: 24, Hash: 0xa5c3b8a2}
	if core.Load.GoalPhase != 2 || core.Load.Goal != want ||
		core.Globals.ReferenceIndex != want.Index || core.Globals.ReferenceHash != want.Hash {
		t.Fatalf("same-slice load reference was not written: %+v", core.Load)
	}
	select {
	case messages := <-written:
		var rows []SelectedAccountKind
		for _, message := range messages {
			if message.msgID != MsgSelectedAccountResp {
				continue
			}
			row, err := ParseSelectedAccountResponse(message.payload)
			if err != nil {
				t.Fatal(err)
			}
			rows = append(rows, row.RowKind)
		}
		if !slices.Equal(rows, []SelectedAccountKind{SAGlobalActivityState, SAReplicateMembership}) {
			t.Fatalf("unexpected transport rows: %v", rows)
		}
	default:
		t.Fatal("no transport rows reached the writer")
	}
	if !reflect.DeepEqual(old, runtime.Snapshot()) || *session.towerBubble.current != current || core.Senses[key].Sequence != 2 {
		t.Fatal("request changed earned state, authoritative Current, or player sequence")
	}
	if status := registry.AuthoredTravelStatus(); len(status) != 1 || len(status[0].Groups) != 0 {
		t.Fatalf("pending goal still admits new travel: %+v", status)
	}
	if err := registry.RequestAuthoredTravel(req); err == nil {
		t.Fatal("pending goal accepted a second load")
	}
}

func TestLabAuthoredTravelReadmissionUsesCapturedWretchedReferences(t *testing.T) {
	// C15 request bodies from a7950x's two Wretched bridge reloads, with the
	// selected-account envelope omitted. Both used the same C06 load epoch.
	for _, observation := range []struct {
		sourceHash, targetHash uint32
		withdraw, arrive       string
	}{
		{EmptyDefinitionHash, 0xa5c3b8a2, "b00204727715fffffffd48334b87714500000030a40d6c02066970ee28a000013840", "b066970ee28a00000061480102393b8afffffffea1c0"},
		{0xa5c3b8a2, 0x745596fb, "b00204727715fffffffd4832e8ab2df700000030a414601032e8ab2df700002bee", "b065d1565bee00000061480102393b8afffffffea1c0"},
	} {
		withdraw := labTravelCapturedAuthority(t, observation.withdraw)
		arrive := labTravelCapturedAuthority(t, observation.arrive)
		source := bubbleReference{Index: 24, Ordinal: 24, Hash: observation.sourceHash}
		target := WorldLoadReference{Unknown00: 2, Index: 24, Hash: observation.targetHash}
		session, core, receipt := labTravelReadmissionFixture(roiStrikeCatalog, source, target)
		key := core.primaryPlayerSensorKey()
		core.Senses[key] = StorySenseRecord{Sensor: key, Sequence: 3, PlayerState: &PlayerSensorState{
			Core: PlayerCore{ContentOrdinal: 3, Unknown08: true, Unknown09: true},
		}}
		core.prepareAuthoredTravelReadmission(session, receipt, source, target)
		core.observeAuthoredTravelCurrent(session, withdraw.Current.bubbleReference, withdraw.Requested)
		if core.Senses[key].Sequence != 3 {
			t.Fatal("withdrawal alone retired the old sense")
		}
		session.towerBubble.setCurrent(&withdraw.Current.bubbleReference)
		session.towerBubble.purgeReceived = true
		session.noteAuthoredTravelPurge()
		core.observeAuthoredTravelCurrent(session, arrive.Current.bubbleReference, arrive.Requested)
		if _, exists := core.Senses[key]; exists || core.currentAuthoredTravelOccurrence() == 0 || core.Load.Epoch != 0 {
			t.Fatal("exact whole-write, withdrawal, purge and arrival did not establish a fresh local observation")
		}
	}
}

func TestLabAuthoredTravelReadmissionFencesBoundMonitorsAndScans(t *testing.T) {
	scene, err := destinationPackageScene(roiTombCatalog, 152)
	if err != nil {
		t.Fatal(err)
	}
	keys := make(map[int]StorySensorKey)
	for _, definition := range scene.Sensors {
		switch definition.Variant {
		case 4, 28, 63:
			key, err := definition.sensorKey()
			if err != nil {
				t.Fatal(err)
			}
			keys[key.Variant] = key
		}
	}
	if len(keys) != 3 {
		t.Fatalf("Site 6 must have native definitions for F4/F28/F63: %v", keys)
	}
	for _, trial := range []struct {
		name                                        string
		written, exactRequest, purged, exactArrival bool
	}{
		{name: "confirmed", written: true, exactRequest: true, purged: true, exactArrival: true},
		{name: "unwritten", exactRequest: true, purged: true, exactArrival: true},
		{name: "wrong request", written: true, purged: true, exactArrival: true},
		{name: "no purge", written: true, exactRequest: true, exactArrival: true},
		{name: "wrong arrival", written: true, exactRequest: true, purged: true},
	} {
		t.Run(trial.name, func(t *testing.T) {
			source := bubbleReference{Index: 152, Ordinal: 152, Hash: 0x23b316d7}
			target := WorldLoadReference{Unknown00: 2, Index: 152, Hash: roiTombChamberRespawn}
			session, core, receipt := labTravelReadmissionFixture(roiTombCatalog, source, target)
			receipt.written.Store(trial.written)
			arrive := bubbleReference{Index: 152, Ordinal: 152, Hash: target.Hash}
			requested := worldReference{bubbleReference: arrive}
			if !trial.exactRequest {
				requested.Hash = source.Hash
			}
			if !trial.exactArrival {
				arrive.Hash = source.Hash
			}
			for _, key := range keys {
				core.Senses[key] = StorySenseRecord{Sensor: key, Sequence: 7}
			}
			core.prepareAuthoredTravelReadmission(session, receipt, source, target)
			withdrawn := bubbleReference{Index: -1, Ordinal: -1}
			core.observeAuthoredTravelCurrent(session, withdrawn, &requested)
			session.towerBubble.setCurrent(&withdrawn)
			if trial.purged {
				session.towerBubble.purgeReceived = true
				session.noteAuthoredTravelPurge()
			}
			core.observeAuthoredTravelCurrent(session, arrive, nil)
			confirmed := trial.written && trial.exactRequest && trial.purged && trial.exactArrival
			for _, key := range keys {
				fresh := StorySenseRecord{Sensor: key, Sequence: 1}
				if core.admitSenseSequence(fresh) != confirmed {
					t.Fatalf("F%d native sequence restarts only under a confirmed load", key.Variant)
				}
				if !confirmed {
					continue
				}
				core.Senses[key] = fresh
				if _, accepted := core.authoredTravelSenseSequence(fresh); accepted {
					t.Fatalf("F%d reached the reducer before the load settled", key.Variant)
				}
				core.Load.GoalPhase = 0
				if sequence, accepted := core.authoredTravelSenseSequence(fresh); !accepted || sequence != 8 {
					t.Fatalf("F%d received sequence 1 must advance the reducer highwater 7, got %d (%v)", key.Variant, sequence, accepted)
				}
				if _, accepted := core.authoredTravelSenseSequence(StorySenseRecord{Sensor: key, Sequence: 7}); accepted {
					t.Fatalf("F%d received an obsolete reducer receipt", key.Variant)
				}
				core.Load.GoalPhase = 2
			}
		})
	}
}

func labTravelCapturedAuthority(t *testing.T, data string) worldAuthority {
	t.Helper()
	body, err := hex.DecodeString(data)
	if err != nil {
		t.Fatal(err)
	}
	authority, ok := decodeWorldAuthority(body)
	if !ok || authority.Current == nil || authority.Requested == nil {
		t.Fatal("captured C15 did not decode its native references")
	}
	return authority
}

func labTravelReadmissionFixture(catalog string, source bubbleReference, target WorldLoadReference) (*Session, *selectedAccountCore, *missionPublicationReceipt) {
	core := &selectedAccountCore{Catalog: catalog, Role: SelectedAccountPrimaryStream,
		Load: MembershipLoadState{GoalPhase: 2, Goal: target}, Senses: make(map[StorySensorKey]StorySenseRecord)}
	core.PhaseScenes.observeCurrent(source)
	session := &Session{selectedCore: core, resourceJoinGeneration: 3,
		towerBubble: towerBubbleState{current: &source}}
	receipt := &missionPublicationReceipt{core: core, generation: 3}
	receipt.written.Store(true)
	return session, core, receipt
}
