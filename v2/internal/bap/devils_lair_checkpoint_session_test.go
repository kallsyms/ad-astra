package bap

import (
	"context"
	"encoding/hex"
	"fmt"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestCheckpointSessionNativeFlowAndDeliveryRetry(t *testing.T) {
	// A registered activity with a new identity and retry event must use the
	// same lifecycle, without adding its name to transport or combat handlers.
	selection := DirectorSelection{ActivityHash: 0xfedcba98}
	if _, exists := activityDefinitions[selection]; exists {
		t.Fatal("test selection already registered")
	}
	custom := activityDefinitions[crotasEndActivity]
	custom.Kind = "checkpoint-test-mission"
	policy := *custom.Checkpoints
	policy.RetryType = "mission.checkpoint.retry"
	policy.Countdown = 7 * time.Second
	custom.Checkpoints = &policy
	activityDefinitions[selection] = custom
	t.Cleanup(func() { delete(activityDefinitions, selection) })
	for _, test := range []struct{ kind, scene, phase string }{
		{"devils-lair", "blast", "walker"},
		{"devils-lair", "refinery", "refinery_wave_2"},
		{"devils-lair", "lair", "sepiks"},
		{"crotas-end", "abyss", "abyss"},
		{"crotas-end-hard", "abyss", "abyss"},
		{custom.Kind, "abyss", "abyss"},
	} {
		t.Run(test.kind+"/"+test.scene, func(t *testing.T) {
			testCheckpointSessionFlow(t, test.kind, test.scene, test.phase, false)
		})
	}
}

func TestCheckpointOwnedC20WithoutSameSourceAbandonment(t *testing.T) {
	// Will's captured owned C20 is combined with the independent accepted
	// reload phase fixture. This checks the handshake policy, not a new native
	// Will wipe pass; the next ordinary trial must establish that boundary.
	testCheckpointSessionFlow(t, "devils-lair", "blast", "walker", true)
}

func TestCheckpointPendingAxesFrozenDeliveryRetry(t *testing.T) {
	for _, phase := range []int8{3, 4} {
		t.Run(fmt.Sprint(phase), func(t *testing.T) {
			testCheckpointSessionFlow(t, "devils-lair", "blast", "walker", true, phase)
		})
	}
}

func testCheckpointSessionFlow(t *testing.T, kind, scene, phase string, ownedC20Only bool, pendingExtra ...int8) {
	definition, err := missionCheckpointDefinition(kind, scene, phase)
	if err != nil {
		t.Fatal(err)
	}
	policy, layout := definition.Scene, definition.Admission
	slot := int(policy.Index >> 3)
	generate := checkpointTestScene
	if scene == "refinery" {
		generate = func(string, byte) ([]byte, error) { return devilsRefineryCheckpointScene() }
	}

	if scene == "lair" {
		generate = func(string, byte) ([]byte, error) { return devilsLairCheckpointScene() }
	}

	if scene == "abyss" {
		generate = func(string, byte) ([]byte, error) { return crotasEndCheckpointScene("abyss") }
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	terminalWipe := kind == "checkpoint-test-mission"
	g, err := game.OpenDefinition(ctx, "checkpoint", "owner", game.Definition{Activity: kind, Source: fmt.Sprintf(`(function(ctx){ctx.on("seed",function(){ctx.state.scene=%q;ctx.state.sceneEpoch=3;ctx.state.phase=%q;ctx.state.interrupted=true;ctx.state.checkpointRequired=%t;ctx.state.retries=0;ctx.state.stats={kills:7,primary:4,precision:2,deaths:1};});ctx.on(%q,function(e){ctx.state.sceneEpoch=e.epoch;ctx.state.interrupted=false;ctx.state.checkpointRequired=false;ctx.state.retries++;});})`, scene, phase, terminalWipe, definition.RetryType)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = g.Dispatch(ctx, game.Event{ID: "seed", Type: "seed"}); err != nil {
		t.Fatal(err)
	}
	store, account, character := checkpointPlayerTestStore(t, ctx)
	a := &activityInstance{kind: kind, game: g, owner: account.ID + "/" + character.ID}
	s := &Session{server: &Server{Store: store}, activity: a, restorationSocket: 1, outbound: make(chan outboundBatch, 4)}
	a.sockets[0] = s
	characterKey, _ := parseHexUint64(character.RuntimeKeyHex)
	s.selectedCoreOwned = true
	activityCatalog, _ := activityDefinitionByKind(kind)
	s.selectedCore = &selectedAccountCore{Catalog: activityCatalog.Catalog, Admission: &layout, Role: SelectedAccountPrimaryStream, PlayerCharacterKey: characterKey, Published: true, Story: &storyMissionState{Kind: kind}, MissionAuthority: map[StorySensorKey]missionSensorState{}, VisitedSensors: map[StorySensorKey]bool{}, VisitedScenes: map[int32]bool{}}
	clock, err := newGameplayClock(700, 14000)
	if err != nil {
		t.Fatal(err)
	}
	s.selectedCore.MissionAuthority[s.selectedCore.scoreboardSensorKey()] = ActivityScoreboard{ClockReference: &ActivityClockReference{WorldID: resourcePointer(uint64(700))}}
	s.selectedCore.commitGameplayClock(clock)
	_, live := checkpointTestContext(t)
	wire := s.restorationWire()
	wire.members = live.Membership.Members
	// Swap the target with Blast rather than duplicate a preexisting Lair member.
	for i := range wire.members {
		if i != 2 && wire.members[i].Index == policy.Index {
			wire.members[i].Index = wire.members[2].Index
		}
	}
	wire.members[2].Index = policy.Index
	wire.revision = 50
	wire.current = &bubbleReference{Ordinal: policy.Index, Index: policy.Index, Hash: checkpointSceneReference(t, policy).Hash}
	wire.sensorOwner = 12345
	wire.sensorOwners[slot] = bubbleSensorOwner{owner: 12345, enabled: true, generation: 1}
	wire.sensorOwners[30] = bubbleSensorOwner{owner: 999, enabled: true, generation: 7}
	wire.sensorSequence = 14842
	wire.epoch = 2
	wire.entityReleases = map[byte]*entityAuthorityRelease{byte(slot): {entered: true, withdrawn: true, membershipWithdrawn: true}}
	wire.entityReleases[byte(slot)].claimed[0] = 1
	var fail atomic.Bool
	var failInitial atomic.Bool
	failedInitialBatch := -1
	var mu sync.Mutex
	var batches [][]outboundMessage
	go func() {
		for {
			select {
			case b := <-s.outbound:
				mu.Lock()
				batches = append(batches, append([]outboundMessage(nil), b.messages...))
				initial := false
				for _, row := range feedbackBatchRows(t, b) {
					if row.RowKind != SASensorAuthUpdate {
						continue
					}
					parsed, err := parseSensorInitializationRecords(row.Body)
					initial = initial || err == nil && len(parsed.Records) > 2
				}
				failThisInitial := initial && failInitial.Swap(false)
				if failThisInitial {
					failedInitialBatch = len(batches) - 1
				}
				mu.Unlock()
				var e error
				if fail.Swap(false) || failThisInitial {
					e = fmt.Errorf("injected write failure")
				}
				if b.done != nil {
					b.done <- e
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	solo := true
	c := &a.checkpoint
	a.mu.Lock()
	defer a.mu.Unlock()
	defer c.cancel()
	if err = c.arm(ctx, a, s, "death/one", func() bool { return false }, generate); err == nil {
		t.Fatal("party death admitted")
	}

	owned := wire.sensorOwners[slot]
	for _, invalid := range []bubbleSensorOwner{{owner: 12345, enabled: false}, {enabled: true}} {
		wire.sensorOwners[slot] = invalid
		if err = c.arm(ctx, a, s, "death/one", func() bool { return solo }, generate); err == nil {
			t.Fatal("unowned current slot admitted from generic owner")
		}
	}
	wire.sensorOwners[slot] = owned
	if err = c.arm(ctx, a, s, "death/one", func() bool { return solo }, generate); err != nil {
		t.Fatal(err)
	}
	firstTimer := c.timer
	if err = c.arm(ctx, a, s, "death/one", func() bool { return solo }, generate); err != nil || c.timer != firstTimer {
		t.Fatal("duplicate death rescheduled")
	}
	if terminalWipe {
		event := game.Event{ID: "individual-resurrection", Type: "player.respawned", Data: map[string]any{"scene": scene, "epoch": 3}}
		consumed, err := c.respawn(ctx, a, s, event)
		if err != nil || !consumed || c.timer != firstTimer || c.respawnEvent != nil {
			t.Fatal("individual resurrection cancelled the required checkpoint lifecycle", err)
		}
	}
	c.timer.Stop()
	c.timer = nil // Run the countdown callback explicitly without a real four-second wait.
	solo = false
	if err = c.beginNow(ctx, a, s); err == nil || c.pending != nil || c.state.step != 0 {
		t.Fatal("lost solo proof began reload")
	}
	solo = true
	// A managed activity first publishes explicit B0-off. Fail the actual
	// scene Initial below, preserving this test's frozen reconstruction check.
	failInitial.Store(true)
	if err = c.beginNow(ctx, a, s); err == nil || c.pending == nil || c.state.step != 0 {
		t.Fatalf("failed delivery state: error=%v pending=%t step=%d", err, c.pending != nil, c.state.step)
	}
	if retained, _ := s.selectedCore.publicationGameplayClock(); retained != clock {
		t.Fatal("failed Initial write changed the committed clock", retained)
	}
	if err = c.beginNow(ctx, a, s); err != nil || c.pending != nil || c.state.step != 1 {
		t.Fatal("delivery retry failed", err)
	}
	paused, world := s.selectedCore.publicationGameplayClock()
	if !paused.paused || paused.stopped || paused.ticks <= 0 || paused.origin != clock.origin || world != clock.worldID {
		t.Fatal("actual checkpoint Initial lost same-world paused time", paused, world)
	}
	if wire.entityReleases != nil {
		t.Fatal("checkpoint scene reconstruction retained old source entity identities")
	}
	mu.Lock()
	same := failedInitialBatch >= 0 && reflect.DeepEqual(batches[failedInitialBatch], batches[failedInitialBatch+1])
	mu.Unlock()
	if !same {
		t.Fatal("failed prefix rebuilt with new contexts/clocks")
	}
	request := func(kind SelectedAccountKind, raw []byte) {
		t.Helper()
		if kind == SAActivityClientRequestRefresh {
			refresh, err := ParseActivityClientRefresh(raw)
			if err != nil {
				t.Fatal(err)
			}
			if refresh.MapBubbleIndex >= 0 {
				// The native fixture was captured in Blast map2. Other policy
				// scenes use their own real slice>>3, preserving revision/unload.
				writeMSBUintBits(raw, 32, 32, uint64(uint32(slot)^0x80000000))
			}
		}
		if kind == SAKind06 {
			// Rebind only this policy's own player sensor and resource-map.
			// All native fields, sequence, epoch and admission ordering remain.
			sensed, err := DecodeStorySense(raw)
			if err != nil || len(sensed.Records) != 1 || sensed.Records[0].Sensor != (StorySensorKey{0x4786c0e0, 12, 5}) {
				t.Fatal("unexpected player fixture", err)
			}
			writeMSBUintBits(raw, 11, 32, uint64(layout.Registry))
			writeMSBUintBits(raw, 50, 16, uint64(layout.FirstPlayer+32768))
			writeMSBUintBits(raw, 67, 32, uint64(uint32(slot)^0x80000000))
		}
		envelope := append(make([]byte, 4), raw...)
		var trailer [4]byte
		copy(trailer[:], envelope[len(envelope)-4:])
		req := requestFromHistoricalCaptureParts(s.serviceToken, kind, envelope[:len(envelope)-4], trailer)
		// Exercise capability routing and transport serialization as well as
		// the lifecycle, including for the newly registered mission identity.
		a.mu.Unlock()
		handled, e := s.handleGeneratedCheckpointControl(ctx, req)
		a.mu.Lock()
		if e != nil || !handled && kind != SAKind06 {
			t.Fatalf("kind%x handled%v: %v", kind, handled, e)
		}
	}
	testCheckpointIndependentSourceRelease(t, c, s, request)
	// The independent claim shares the entity epoch, but does not contribute
	// to this scene's purge mask. Its next purge uses the live epoch.
	expectedPurgeEpoch := wire.epoch + 1
	// A pre-unload death core is not the new player admission, even when its
	// ordinal matches the next load. Actual O C11 unload must invalidate it.
	deathCore, _ := hex.DecodeString("80a8f0d81c03600170000000502393b8b921048c114c000000000000000000060000080000000000000010")
	setBit(deathCore, 133, 1) // c9 -> e9 in the sensed player metadata
	request(SAKind06, deathCore)
	unload, _ := hex.DecodeString("000000347fffffff")
	request(SAActivityClientRequestRefresh, unload)
	if c.player.core != nil || c.player.ordinal != nil {
		t.Fatal("unload retained death metadata")
	}
	x := checkpointFixture(t)
	failedPurgeBatch := -1
	failedConvergenceBatch := -1
	testedReacquiredRelease := false
	for _, r := range x.Authority {
		raw, _ := hex.DecodeString(r.Hex)
		if scene != "blast" {
			raw = checkpointAuthorityForScene(t, raw, policy)
		}
		if len(pendingExtra) > 0 && r.Frame == 9837 {
			// Scene/current convergence must freeze its exact output even when
			// reset progress arrived first. A failed write cannot dispatch retry,
			// commit the pending axis, or create a differently numbered batch.
			before := *c.state
			mu.Lock()
			failed := len(batches)
			failedConvergenceBatch = failed
			mu.Unlock()
			fail.Store(true)
			a.mu.Unlock()
			_, err := s.handleGeneratedCheckpointControl(ctx, NewSelectedAccountRequest(s.serviceToken, SAClientAuthoritativeDataUpdate, raw, 0))
			a.mu.Lock()
			if err == nil || c.pending == nil || !reflect.DeepEqual(*c.state, before) || g.Snapshot().State["retries"] != float64(0) {
				t.Fatal("failed convergence committed pending reset", err)
			}
			request(SAClientAuthoritativeDataUpdate, raw)
			mu.Lock()
			same := reflect.DeepEqual(batches[failed], batches[failed+1])
			mu.Unlock()
			if !same || c.pending != nil {
				t.Fatal("convergence retry changed frozen output")
			}
		} else {
			request(SAClientAuthoritativeDataUpdate, raw)
		}
		if len(pendingExtra) > 0 && r.Frame == 9826 {
			var pending SchemaBitWriter
			pending.WriteBit(true)
			writeWorldDelta(&pending, worldAuthority{ResetState: checkpointExtraFields(pendingExtra[0], c.state.resetUnknown01, c.state.resetStartTickWire)})
			request(SAClientAuthoritativeDataUpdate, pending.Bytes())
			if c.state.step != 3 || c.state.playerReadyAck {
				t.Fatal("early reset bypassed Current convergence")
			}
		}
		if c.state.step == 3 && !testedReacquiredRelease {
			testCheckpointReleaseAfterAcquisition(t, c, s, request)
			testedReacquiredRelease = true
		}
		if r.Frame == 9826 {
			// A previous-load core cannot satisfy the new lifetime. A genuine
			// same-epoch one-shot before Goal0 is covered by the paired fixture.
			preReset, _ := hex.DecodeString("80a8f0d81c03600170000000502393b8b921048c114c000000000000000000060000080000000000000010")
			// Preserve every sensed field; change only the native load epoch1
			// prefix to old epoch0, retaining its independent leading Boolean.
			preReset[0] &= 0x80
			preReset[1] &= 0x7f
			content, _ := hex.DecodeString("0000003780000002")
			request(SAActivityClientRequestRefresh, content)
			request(SAKind06, preReset)
			live, err := c.live(a, s)
			if err != nil || c.player.ready() || !live.WaitForPlayer {
				t.Fatal("old load-epoch core bypassed new scene lifetime", err)
			}
		}
		if r.Frame == 9837 && c.state.step == 4 {
			if c.player.core != nil || c.playerReady() || g.Snapshot().State["retries"] != float64(0) {
				t.Fatal("reacquired scene accepted old load-epoch readiness")
			}
			request(SAActivityClientRequestRefresh, unload)
		}
		if r.Frame == 9855 {
			if c.state.step != 4 || !c.state.playerReadyAck || g.Snapshot().State["retries"] != float64(0) {
				t.Fatal("Extra3 resumed without player admission")
			}
			// A duplicate Extra3 remains pending and cannot dispatch twice.
			request(SAClientAuthoritativeDataUpdate, raw)
			wantStep := 5
			if len(pendingExtra) > 0 && pendingExtra[0] == 4 {
				wantStep = 6
			}
			if scene == "refinery" {
				var w SchemaBitWriter
				w.WriteBit(true)
				writeWorldDelta(&w, worldAuthority{ResetState: checkpointExtra(4, c.state.resetStartTickWire)})
				request(SAClientAuthoritativeDataUpdate, w.Bytes())
				if c.state.step != 4 || g.Snapshot().State["retries"] != float64(0) {
					t.Fatal("early Extra4 resumed without player")
				}
				wantStep = 6
			}
			core, _ := hex.DecodeString("80a8f0d81c03600170000000502393b8b921048c114c000000000000000000060000080000000000000010")
			content, _ := hex.DecodeString("0000003780000002")
			firstKind, first, secondKind, second := SAActivityClientRequestRefresh, content, SAKind06, core
			if scene == "refinery" {
				firstKind, first, secondKind, second = secondKind, second, firstKind, first
			}
			request(firstKind, first)
			if c.state.step != 4 || !c.state.playerReadyAck {
				t.Fatal("one admission input resumed")
			}
			request(secondKind, second)
			if c.state.step != wantStep || !c.state.playerReadyAck {
				t.Fatal("fresh matching admission did not resume")
			}
		}
		d, _ := decodeWorldAuthority(raw)
		if r.Frame == 9818 && len(d.SliceTransitionState) > 0 {
			if ownedC20Only {
				body := checkpointWillOwnedRelease(t)
				// Translate only the source slot to this phase fixture's scene.
				body[0] = byte(slot)
				request(0x20, body)
				continue
			}
			for _, v := range x.Release {
				if v.Kind == 0x18 {
					continue
				}
				body := make([]byte, entityMaskBytes+1)
				body[0] = byte(slot)
				for i, b := range v.Nonzero {
					body[i+1] = b
				}
				if v.Tail != nil {
					body = append(body, *v.Tail)
				}
				if v.Kind == 0x19 && c.state.step == 2 {
					// A late fragment reserves exactly one next-epoch delta.
					// Failed delivery retains the same frozen operation; retrying
					// its duplicate must not prepare a second purge or epoch.
					beforeEpoch := wire.epoch
					beforeRelease := c.release
					s.mu.Lock()
					s.selectedCore.MissionPublishing = true
					s.mu.Unlock()
					a.mu.Unlock()
					_, err := s.handleGeneratedCheckpointControl(ctx, SelectedAccountRequest{
						ServiceToken: s.serviceToken, Kind: v.Kind, Body: body,
					})
					a.mu.Lock()
					s.mu.Lock()
					s.selectedCore.MissionPublishing = false
					s.mu.Unlock()
					if err != errStoryStreamPending || c.pending != nil || wire.epoch != beforeEpoch || c.release != beforeRelease {
						t.Fatal("preparation failure consumed late release bits", err)
					}
					fail.Store(true)
					a.mu.Unlock()
					_, err = s.handleGeneratedCheckpointControl(ctx, SelectedAccountRequest{
						ServiceToken: s.serviceToken, Kind: v.Kind, Body: body,
					})
					a.mu.Lock()
					if err == nil || c.pending == nil || wire.epoch != beforeEpoch+1 {
						t.Fatal("failed late purge did not retain its single frozen epoch", err)
					}
					mu.Lock()
					failedPurgeBatch = len(batches) - 1
					mu.Unlock()
					request(v.Kind, body)
					mu.Lock()
					same := reflect.DeepEqual(batches[failedPurgeBatch], batches[failedPurgeBatch+1])
					mu.Unlock()
					if !same || c.pending != nil || wire.epoch != beforeEpoch+1 {
						t.Fatal("late purge retry rebuilt its mask, context or epoch")
					}
				} else {
					request(v.Kind, body)
				}
				epoch, release := wire.epoch, c.release
				request(v.Kind, body)
				if wire.epoch != epoch || c.release != release {
					t.Fatal("duplicate owned release changed its delivered mask or epoch")
				}
			}
		}
	}
	if c.state.step != 7 {
		t.Fatal(c.state.step)
	}
	testCheckpointReleaseAfterAcquisition(t, c, s, request)
	resumed, world := s.selectedCore.publicationGameplayClock()
	if resumed.paused || resumed.stopped || resumed.ticks != paused.ticks || resumed.origin != clock.origin || resumed.revision != paused.revision+1 || world != clock.worldID {
		t.Fatal("actual checkpoint resume lost cumulative time or transitioned twice", resumed, world)
	}
	state := g.Snapshot().State
	if state["retries"] != float64(1) || state["sceneEpoch"] != float64(4) {
		t.Fatal(state)
	}
	s.mu.Lock()
	generation, owner, epoch := wire.sensorOwners[slot].generation, wire.sensorOwners[slot].owner, wire.sensorEpoch
	s.mu.Unlock()
	if generation != 2 || owner != 12345 || epoch != 1 {
		t.Fatalf("generation%d owner%d epoch%d", generation, owner, epoch)
	}
	if got := wire.sensorOwners[30]; got.owner != 999 || !got.enabled || got.generation != 7 {
		t.Fatal("unrelated ownership slot changed")
	}
	if !reflect.DeepEqual(wire.members[5], live.Membership.Members[5]) {
		t.Fatal("unrelated member changed")
	}
	mu.Lock()
	purges := 0
	initials := 0
	var publishedPurgeMask [entityMaskBytes]byte
	for index, batch := range batches {
		if index == failedPurgeBatch || index == failedConvergenceBatch {
			continue // The failed delta is inspected against its exact retry above.
		}
		var resumeOrder []string
		hasResume := false
		for _, msg := range batch {
			row, e := ParseSelectedAccountResponse(msg.payload)
			if e != nil {
				mu.Unlock()
				t.Fatal(e)
			}
			if row.RowKind == SAReplicateMembership {
				m, ok := decodeTowerMembership(row.Body)
				if !ok {
					t.Fatal("bad membership")
				}
				if len(m.Load) == 12 {
					r := newBubbleReader(m.Load)
					r.u(8)
					state := int(r.u(3)) - 1
					if state == 3 || state == 4 {
						resumeOrder = append(resumeOrder, fmt.Sprintf("load%d", state))
					}
				}
			}
			if row.RowKind == SASensorAuthUpdate {
				framed, err := parseSensorInitializationRecords(row.Body)
				if err != nil {
					t.Fatal(err)
				}
				parsed := map[StorySensorKey]initialSensorRecord{}
				local := false
				for _, record := range framed.Records {
					parsed[record.Key] = record.initialSensorRecord
					local = local || record.Key.Key == policy.Registry
				}
				if local {
					initials++
					key, _ := parseHexUint64(character.RuntimeKeyHex)
					want, err := checkpointPlayerRecords(layout, key, missionStats{Kills: 7, Primary: 4, Precision: 2, Deaths: 1}, nil)
					if err != nil {
						t.Fatal(err)
					}
					for _, record := range want {
						if record.Key == s.selectedCore.scoreboardSensorKey() {
							got, _, err := parseActivityScoreboard(parsed[record.Key])
							if err != nil || got.ClockReference == nil || got.ClockReference.WorldID == nil || *got.ClockReference.WorldID != clock.worldID || got.ClockReference.Ticks != paused.ticks {
								t.Fatal("checkpoint supplement replaced world/cumulative clock", got.ClockReference, err)
							}
							// The existing independently declared owned statistics
							// remain identical apart from the retained clock.
							wantBoard, reset, err := parseActivityScoreboard(record.initialSensorRecord)
							if err != nil {
								t.Fatal(err)
							}
							wantBoard.ClockReference = got.ClockReference
							record.initialSensorRecord, err = wantBoard.marshal(reset)
							if err != nil {
								t.Fatal(err)
							}
						}
						if !reflect.DeepEqual(parsed[record.Key], record.initialSensorRecord) {
							t.Fatalf("checkpoint initialization missing/wrong %+v", record.Key)
						}
					}
				} else if active, ok := parsed[StorySensorKey{layout.Registry, 12, layout.FirstPlayer}]; ok {
					resumeOrder = append(resumeOrder, "player")
					hasResume = true
					if active.Bits != 244 || readMSBUintBits(active.Data, 2, 32) != uint64(uint32(slot)^0x80000000) || readMSBUintBits(active.Data, 176, 8) != 1 {
						t.Fatal("bad generated resume")
					}
					for index := layout.FirstPlayer + 1; index < layout.FirstPlayer+layout.PlayerSlots; index++ {
						r, ok := parsed[StorySensorKey{layout.Registry, 12, index}]
						if !ok || r.Bits != 244 || readMSBUintBits(r.Data, 176, 8) != 1 {
							t.Fatal("resume missing empty player")
						}
					}
				}
			}
			if row.RowKind != 0x18 {
				continue
			}
			purges++
			r := newBubbleReader(row.Body)
			if r.u(3) != 2 || r.u(8) != uint64(expectedPurgeEpoch)+uint64(purges-1) {
				mu.Unlock()
				t.Fatal("purge kind or live authority epoch changed")
			}
			for i := 0; i < entityMaskBytes; i++ {
				value := byte(r.u(8))
				if value&publishedPurgeMask[i] != 0 {
					mu.Unlock()
					t.Fatal("late release purged an already delivered entity again")
				}
				publishedPurgeMask[i] |= value
			}
			if !r.padding() {
				mu.Unlock()
				t.Fatal("purge padding")
			}
		}
		if hasResume {
			want := []string{"load3", "player"}
			if scene == "refinery" || len(pendingExtra) > 0 && pendingExtra[0] == 4 {
				want = append(want, "load4")
			}
			if !reflect.DeepEqual(resumeOrder, want) {
				t.Fatalf("serialized resume order%v want%v", resumeOrder, want)
			}
		}
	}
	mu.Unlock()
	if initials != 3 {
		t.Fatalf("initial batches = %d, want initial failed+retry and reacquired", initials)
	}
	wantPurges := 2
	if ownedC20Only {
		wantPurges = 1
	}
	if purges != wantPurges || publishedPurgeMask != c.release.Mask {
		t.Fatalf("purges=%d", purges)
	}

	if ownedC20Only && len(pendingExtra) == 0 {
		body := checkpointWillOwnedRelease(t)
		body[0] = byte(slot)
		release := SelectedAccountRequest{ServiceToken: s.serviceToken, Kind: 0x20, Body: body}
		expectFenced := func(want bool) {
			t.Helper()
			handled, err := c.handle(ctx, a, s, release)
			if err != nil || handled != want {
				t.Fatalf("completed checkpoint handled source release=%t, want %t: %v", handled, want, err)
			}
		}
		expectFenced(true)
		reference := *wire.current
		load := &missionLoadContinuation{target: WorldLoadReference{Unknown00: 2, Index: reference.Index, Hash: reference.Hash}}
		owner := &storyDeliveryOwner{target: s, core: s.selectedCore, generation: s.resourceJoinGeneration}
		fail.Store(true)
		if err := load.finish(ctx, owner); err == nil {
			t.Fatal("expected the injected travel write failure")
		}
		expectFenced(true)
		if err := load.finish(ctx, owner); err != nil {
			t.Fatal(err)
		}
		expectFenced(true)
		s.mu.Lock()
		s.selectedCore.MembershipAcknowledged = s.selectedCore.Membership.Revision
		s.mu.Unlock()
		expectFenced(false)
	}

	solo = false
	if handled, err := c.handle(ctx, a, s, SelectedAccountRequest{Kind: SAIncident}); err != nil || handled || c.state != nil {
		t.Fatal("lost solo proof continued checkpoint", err)
	}
}

func TestDevilsCheckpointSessionCancellationAndScope(t *testing.T) {
	c, live := checkpointTestContext(t)
	for _, scene := range []string{"refinery", "lair", ""} {
		if _, err := armDevilsLairCheckpoint(scene, 3, 0, c.current, "death"); err == nil {
			t.Fatal("mismatched scene/reference admitted")
		}
	}
	for _, v := range []struct {
		epoch  uint64
		sensor byte
	}{{0, 0}, {1 << 53, 0}, {3, 255}} {
		if _, err := armDevilsLairCheckpoint("blast", v.epoch, v.sensor, c.current, "death"); err == nil {
			t.Fatal("invalid/wrapped lifetime admitted")
		}
	}
	future := worldAuthority{ResetState: checkpointExtra(3, 99)}
	p, err := c.begin(live, checkpointTestScene)
	if err != nil {
		t.Fatal(err)
	}
	applyCheckpointPlan(&live, p)
	if _, err = p.Next.advance(live, checkpointReport{Authority: &future}, checkpointTestScene); err == nil {
		t.Fatal("future ready admitted")
	}
	for _, family := range []int{12, 15, 17} {
		body, _ := buildMissionRecordBody(StorySensorKey{0x4786c0e0, family, 5}, []byte{0xc0}, 2)
		if _, err = checkpointOwnedScene(body, 0x4786c0e0); err == nil {
			t.Fatal("foreign player state admitted")
		}
	}
	loading := checkpointSession{state: &p.Next}
	if consumed, err := loading.respawn(context.Background(), nil, nil, game.Event{}); err != nil || !consumed {
		t.Fatal("same-epoch respawn bypassed reload readiness", err)
	}
	loading.cancel()
	if consumed, err := loading.respawn(context.Background(), nil, nil, game.Event{}); err != nil || consumed {
		t.Fatal("ordinary respawn consumed without checkpoint", err)
	}
	controller := checkpointSession{state: &c, timer: time.NewTimer(time.Hour)}
	serial := controller.serial
	controller.cancel()
	if controller.state != nil || controller.timer != nil || controller.serial == serial {
		t.Fatal("cancel retained timer/state")
	}
}
