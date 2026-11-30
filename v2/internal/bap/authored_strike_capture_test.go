package bap

import (
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func earnSaberCheckpointCapture(trial *earnedCheckpointTrial) {
	for _, step := range []struct{ owner, at int }{{-1, 2000}, {0, 181000}} {
		trial.send("strike.object", map[string]any{"name": "warsat_ghost", "generation": 4, "authorityGeneration": 4,
			"hasLiveEntity": true, "atUnixMilli": step.at, "resourceJoin": "0000000000000003",
			"capture": map[string]any{"revision": 1, "resetRevision": 3, "holdReset": false, "ownerResetRevision": 0,
				"ownerTeam": step.owner, "playerTeam": 0, "fractionLowerBound": 1}})
	}
}

func saberEncodedCapture(key StorySensorKey, sequence uint32, generation, owner, reset int32) []byte {
	var writer SchemaBitWriter
	writer.WriteUint(0, 10)
	writer.WriteBit(true)
	writer.WriteUint(uint64(key.Key), 32)
	writer.WriteUint(uint64(key.Variant+1), 7)
	writer.WriteUint(uint64(key.Index+32768), 16)
	writer.WriteBit(true)
	writer.WriteUint(uint64(uint32(generation)^0x80000000), 32)
	writer.WriteBit(true)
	writer.WriteUint(0x80000000, 32)
	writer.WriteUint(0, 32)
	writer.WriteUint(0, 32)
	writer.WriteUint(1, 2)
	writer.WriteBit(true)
	writer.WriteUint(0x8080244d, 32)
	writer.WriteUint(uint64(owner+3), 6)
	writer.WriteBit(false)
	writer.WriteUint(uint64(uint32(reset)^0x80000000), 32)
	writer.WriteUint(0x80000000, 32)
	writer.WriteBit(false) // Sparse fraction is independent of owner transfer.
	writer.WriteUint(uint64(sequence), 32)
	writer.WriteBit(false)
	return writer.Bytes()
}

func TestAuthoredStrikeCaptureInputRequiresSettledOwnedPlayableScene(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"current", "stable frozen objective", "uncommitted load", "ready only", "withdrawn", "unowned", "not started", "uncommitted release", "written release waiter pending", "not fresh"} {
		t.Run(name, func(t *testing.T) {
			definition := game.Definition{Activity: "capture-input", Source: `(function(ctx) {
                ctx.on("activity.created", function() {
                    ctx.state.scene="warsat"; ctx.state.sceneEpoch=1; ctx.state.observationEpoch=0;
                    ctx.state.receipts=[];
                });
                ctx.on("strike.object", function(event) {
                    if (event.capture) ctx.state.receipts.push({at:event.atUnixMilli, join:event.resourceJoin,
                        owner:event.capture.ownerTeam, team:event.capture.playerTeam});
                });
            })`}
			runtime, err := game.OpenDefinition(t.Context(), t.Name(), "owner", definition, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := runtime.Dispatch(t.Context(), game.Event{ID: "created", Type: "activity.created"}); err != nil {
				t.Fatal(err)
			}
			key, filter := StorySensorKey{saberWarsat, 4, 121}, StorySensorKey{saberWarsat, 33, 152}
			layout := &ActivityAdmissionLayout{Registry: strikeCommonRegistry, FirstPlayer: 0, PlayerSlots: 1}
			core := &selectedAccountCore{Catalog: "fallen-saber", Role: SelectedAccountPrimaryStream,
				Published: true, ClientSceneInitialized: true, Admission: layout, Story: &storyMissionState{Started: true},
				MissionAuthority: map[StorySensorKey]missionSensorState{}, Senses: map[StorySensorKey]StorySenseRecord{}}
			core.Join.Identity.CharacterKey = 22
			player := PlayerSensorState{CharacterKey: 22, Team: 7, Core: PlayerCore{ContentOrdinal: 15, Unknown08: true, Unknown09: true}}
			core.MissionAuthority[core.primaryPlayerSensorKey()] = missionPlayerState{player}
			core.Senses[core.primaryPlayerSensorKey()] = StorySenseRecord{Sequence: 1, PlayerState: &player}
			argument := &ObjectCaptureArgument{Revision: 1, ResetRevision: 3, Filter: &filter}
			core.MissionAuthority[key] = ObjectInitialState{Enabled: true, Generation: 9, Arguments: []ObjectInitialArgument{{Capture: argument}}}
			session := &Session{restorationSocket: 1, selectedCore: core, selectedCoreOwned: true, resourceJoinGeneration: 3}
			session.towerBubble.current = &bubbleReference{Index: 120, Ordinal: 15}
			session.towerBubble.active = true
			scene := resolvedStrikeScene{authoredStrikeScene: authoredStrikeScene{ID: "warsat", Index: 120}, bindings: map[StorySensorKey]resolvedStrikeBinding{
				key: {authoredStrikeBinding: authoredStrikeBinding{ID: "warsat_ghost", Family: 4, CaptureFilter: &filter}, key: key},
			}}
			activity := &activityInstance{id: t.Name(), owner: "owner", kind: "capture-input", game: runtime, sockets: [4]*Session{session}}
			session.activity = activity
			switch name {
			case "stable frozen objective":
				core.MissionPublishing = true
			case "uncommitted load":
				core.Publication.pending.load = &selectedAccountLoadTransition{}
			case "ready only":
				player.Core.Unknown09 = false
			case "withdrawn":
				core.PeerWithdrawn = true
			case "unowned":
				session.selectedCoreOwned = false
			case "not started":
				core.Story.Started = false
			case "uncommitted release", "written release waiter pending":
				core.MissionPublishing = true
				baselineArgument := *argument
				baselineArgument.ResetRevision, baselineArgument.HoldReset = 2, true
				baseline := ObjectInitialState{Enabled: true, Generation: 9, Arguments: []ObjectInitialArgument{{Capture: &baselineArgument}}}
				activity.storyPending = map[string]*storyDeliveryPlan{"release": {
					owners:  map[int]*storyDeliveryOwner{1: {target: session, core: core, generation: 3, baseline: map[StorySensorKey]missionSensorState{key: baseline}}},
					batches: []*storyDeliveryBatch{{role: 1, after: map[StorySensorKey]missionSensorState{key: core.MissionAuthority[key]}, receipt: &missionPublicationReceipt{}}},
				}}
				if name == "written release waiter pending" {
					activity.storyPending["release"].batches[0].receipt.written.Store(true)
				}
			}
			body := saberEncodedCapture(key, 11, 9, -2, 3)
			update, err := DecodeStorySense(body)
			if err != nil || len(update.Records) != 1 {
				t.Fatal("independent capture descriptor fixture", update, err)
			}
			core.Senses[key] = update.Records[0]
			if name != "not fresh" {
				core.freshObjectSenses = map[committedObjectSenseKey]time.Time{{key, 11, 0}: time.UnixMilli(1234)}
			}
			if err := activity.authoredStrikeInput(t.Context(), session, SelectedAccountRequest{Kind: SAKind06, Body: body}, map[int32]resolvedStrikeScene{120: scene}); err != nil {
				t.Fatal(err)
			}
			receipts := runtime.Snapshot().State["receipts"].([]any)
			want := 0
			if name == "current" || name == "stable frozen objective" || name == "written release waiter pending" {
				want = 1
			}
			if len(receipts) != want {
				t.Fatal("capture receipt escaped admission gates", name, receipts)
			}
			if want == 1 {
				receipt := receipts[0].(map[string]any)
				if receipt["at"] != float64(1234) || receipt["join"] != "0000000000000003" || receipt["team"] != float64(7) || receipt["owner"] != float64(-2) {
					t.Fatal("serving adapter replaced original native receipt/team", receipt)
				}
			}
		})
	}
}

func TestAuthoredStrikeCaptureRequiresSelectedRosterAndAuthoredFilter(t *testing.T) {
	t.Parallel()
	key := StorySensorKey{saberWarsat, 4, 121}
	filter := StorySensorKey{saberWarsat, 33, 152}
	binding := resolvedStrikeBinding{authoredStrikeBinding: authoredStrikeBinding{CaptureFilter: &filter}, key: key}
	core := &selectedAccountCore{Admission: &ActivityAdmissionLayout{Registry: strikeCommonRegistry, FirstPlayer: 0, PlayerSlots: 3},
		MissionAuthority: map[StorySensorKey]missionSensorState{}}
	core.Join.Identity.CharacterKey = 22
	player := missionPlayerState{PlayerSensorState: PlayerSensorState{CharacterKey: 22, Team: 7}}
	core.MissionAuthority[StorySensorKey{strikeCommonRegistry, 12, 2}] = player
	core.MissionAuthority[StorySensorKey{0xeaaf16e2, 12, 0}] = missionPlayerState{PlayerSensorState: PlayerSensorState{CharacterKey: 22, Team: 3}}
	team, found := authoredStrikeCaptureTeam(core)
	if !found || team != 7 {
		t.Fatal("capture assumed ambient slot/team instead of selected published roster", team, found)
	}
	generation := int32(9)
	record := StorySenseRecord{Sensor: key, Sequence: 10, State: generation, Enabled: true,
		Values: []StoryValue{{Schema: 0x8080244d, Integers: []int32{-1, 3, 0}, Unknown0CQuantized: resourcePointer(uint8(15))}}}
	authority := ObjectInitialState{Generation: generation, Enabled: true,
		Arguments: []ObjectInitialArgument{{Capture: &ObjectCaptureArgument{Revision: 1, ResetRevision: 3, Filter: &filter}}}}
	data, accepted := authoredStrikeCaptureData(record, authority, binding, team)
	if !accepted || data["ownerTeam"] != int8(-1) || data["playerTeam"] != int8(7) || data["fractionCode"] != uint8(15) {
		t.Fatal("current native capture was not attached", data, accepted)
	}
	wrong := StorySensorKey{saberWarsat, 33, 153}
	authority.Arguments[0].Capture.Filter = &wrong
	if _, accepted := authoredStrikeCaptureData(record, authority, binding, team); accepted {
		t.Fatal("wrong authored filter attached feedback")
	}
	core.MissionAuthority[StorySensorKey{strikeCommonRegistry, 12, 1}] = player
	if _, found := authoredStrikeCaptureTeam(core); found {
		t.Fatal("ambiguous character acquired a capture team")
	}
}

func TestCommittedObjectCaptureRetainsOrderedRecordsAndReceiptTime(t *testing.T) {
	t.Parallel()
	key := StorySensorKey{saberWarsat, 4, 121}
	received := time.UnixMilli(1234)
	update := StorySenseUpdate{Records: []StorySenseRecord{{Sensor: key, Sequence: 11}, {Sensor: key, Sequence: 12}, {Sensor: key, Sequence: 11}}}
	core := &selectedAccountCore{Published: true, MissionPublishing: true,
		freshObjectSenses: map[committedObjectSenseKey]time.Time{
			{key, 11, 0}: received, {key, 12, 1}: received,
		}}
	committed := core.committedStrikeObjectSenses(update)
	if len(committed) != 2 || !committed[committedObjectSenseKey{key, 11, 0}].Equal(received) ||
		!committed[committedObjectSenseKey{key, 12, 1}].Equal(received) {
		t.Fatal("frozen output lost ordered receiver facts or substituted drain time", committed)
	}
	if len(core.committedStrikeObjectSenses(update)) != 0 {
		t.Fatal("replayed input reacquired a fresh capture lifetime")
	}
}

func TestFallenSaberCaptureResetIsStableThroughHUDProgress(t *testing.T) {
	t.Parallel()
	var previous *ObjectCaptureArgument
	for _, elapsed := range []float64{0, 1000, 60000} {
		commands, err := fallenSaberObjective("warsat", map[string]any{"warsatRevision": float64(6), "downloadMilliseconds": elapsed})
		if err != nil {
			t.Fatal(err)
		}
		for _, command := range commands {
			state, object := command.State.(ObjectInitialState)
			if !object {
				continue
			}
			if command.Restart {
				t.Fatal("stable HUD progress restarted the receiver entity")
			}
			capture := state.Arguments[1].Capture
			if capture == nil || capture.Revision != 6 || capture.ResetRevision != 13 || capture.HoldReset {
				t.Fatal("HUD publication restarted native capture", capture)
			}
			if previous != nil && (capture.Revision != previous.Revision || capture.ResetRevision != previous.ResetRevision) {
				t.Fatal("stable attempt changed receiver revision")
			}
			previous = capture
		}
	}
	if previous == nil {
		t.Fatal("capture producer missing")
	}
}

func TestObjectCaptureSequenceStartsOnlyFromCurrentNativeGeneration(t *testing.T) {
	t.Parallel()
	key := StorySensorKey{saberWarsat, 4, 121}
	core := selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{key: ObjectInitialState{
		Enabled: true, Generation: 8, Arguments: []ObjectInitialArgument{{Capture: &ObjectCaptureArgument{Revision: 2}}},
	}}, Senses: map[StorySensorKey]StorySenseRecord{key: {Sensor: key, State: 7, Sequence: 999}}}
	stale := StorySenseRecord{Sensor: key, State: 7, Sequence: 1000}
	if core.admitSenseSequence(stale) {
		t.Fatal("old receiver generation poisoned the fresh sequence domain")
	}
	current := StorySenseRecord{Sensor: key, State: 8, Sequence: 1}
	if !core.admitSenseSequence(current) {
		t.Fatal("current native receiver could not acknowledge sequence one")
	}
	core.Senses[key] = current
	if core.admitSenseSequence(current) {
		t.Fatal("duplicate receiver seed was accepted")
	}
}

func TestPublishedCaptureAuthorityRejectsAbsentBaselineAndAmbiguousPlans(t *testing.T) {
	t.Parallel()
	key := StorySensorKey{saberWarsat, 4, 121}
	authority := ObjectInitialState{Enabled: true, Generation: 2}
	core := &selectedAccountCore{MissionAuthority: map[StorySensorKey]missionSensorState{key: authority}}
	session := &Session{selectedCore: core, resourceJoinGeneration: 3}
	plan := &storyDeliveryPlan{owners: map[int]*storyDeliveryOwner{1: {target: session, core: core, generation: 3}},
		batches: []*storyDeliveryBatch{{role: 1, after: map[StorySensorKey]missionSensorState{key: authority}, receipt: &missionPublicationReceipt{}}}}
	activity := &activityInstance{storyPending: map[string]*storyDeliveryPlan{"introduce": plan}}
	if activity.publishedStrikeCaptureAuthority(session, core, key) != nil {
		t.Fatal("unwritten introduced receiver borrowed prepared authority")
	}
	plan.batches[0].receipt.written.Store(true)
	if _, published := activity.publishedStrikeCaptureAuthority(session, core, key).(ObjectInitialState); !published {
		t.Fatal("written receiver was not published")
	}
	activity.storyPending["ambiguous"] = plan
	if activity.publishedStrikeCaptureAuthority(session, core, key) != nil {
		t.Fatal("map iteration chose an ambiguous publication")
	}
}

func TestPublishedCaptureTeamUsesReceivedRoster(t *testing.T) {
	t.Parallel()
	key := StorySensorKey{strikeCommonRegistry, 12, 0}
	old := missionPlayerState{PlayerSensorState{CharacterKey: 22, Team: 7}}
	next := missionPlayerState{PlayerSensorState{CharacterKey: 22, Team: 9}}
	core := &selectedAccountCore{Admission: &ActivityAdmissionLayout{Registry: strikeCommonRegistry, PlayerSlots: 1},
		MissionAuthority: map[StorySensorKey]missionSensorState{key: next}}
	core.Join.Identity.CharacterKey = 22
	session := &Session{selectedCore: core, resourceJoinGeneration: 3}
	plan := &storyDeliveryPlan{owners: map[int]*storyDeliveryOwner{1: {target: session, core: core, generation: 3, baseline: map[StorySensorKey]missionSensorState{key: old}}},
		batches: []*storyDeliveryBatch{{role: 1, after: map[StorySensorKey]missionSensorState{key: next}, receipt: &missionPublicationReceipt{}}}}
	activity := &activityInstance{storyPending: map[string]*storyDeliveryPlan{"roster": plan}}
	if team, found := activity.publishedStrikeCaptureTeam(session, core); !found || team != 7 {
		t.Fatal("prepared roster changed capture team", team, found)
	}
	plan.batches[0].receipt.written.Store(true)
	if team, found := activity.publishedStrikeCaptureTeam(session, core); !found || team != 9 {
		t.Fatal("received roster failed to change capture team", team, found)
	}
}
