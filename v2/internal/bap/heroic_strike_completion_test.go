package bap

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func TestHeroicPolicyBindsInstalledMissionKinds(t *testing.T) {
	t.Parallel()
	for node, installed := range installedStrikeActivities {
		kind, eligible := investment.HeroicStrikeActivity(installed.Selection.ActivityHash)
		if eligible != (node >= 318 && node <= 328) {
			t.Fatalf("node%d eligibility=%v", node, eligible)
		}
		if !eligible {
			continue
		}
		definition, registered := activityDefinitions[installed.Selection]
		if registered && definition.Kind != kind {
			t.Fatalf("node%d kind=%s policy=%s", node, definition.Kind, kind)
		}
	}
}

// Exercise the completion drain and its transport retry. This is an authored
// completion fixture, not native gameplay or a claim of variant acceptance.
func TestHeroicCompletionDrainRetainsTimestampAndReprojectsDeliveredBonus(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "heroic.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, character, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	selection := installedStrikeActivities[318].Selection
	policy, registered := activityDefinitions[selection]
	if !registered {
		t.Fatal("Heroic Crota is unregistered")
	}
	definition := game.Definition{Activity: policy.Kind, ActivityHash: selection.ActivityHash,
		Source:   `(function(ctx){ctx.on("test.complete",function(){ctx.state.completed=true;ctx.state.phase="mission_complete";ctx.state.postgameControllerPhase="complete";ctx.emit("activity.complete",{id:"will-of-crota"});});})`,
		Commands: []game.CommandCapability{{Type: "activity.complete", Names: []string{"will-of-crota"}}}}
	g, err := game.OpenDefinition(ctx, "heroic-completion", account.ID+"/"+character.ID, definition, store)
	if err != nil {
		t.Fatal(err)
	}
	if err = g.Dispatch(ctx, game.Event{ID: "complete", Type: "test.complete"}); err != nil {
		t.Fatal(err)
	}
	command := g.Snapshot().Pending[0]
	server := &Server{Store: store, Registry: NewRegistry()}
	a := &activityInstance{id: "heroic-completion", owner: account.ID + "/" + character.ID, kind: policy.Kind, policy: &policy, selection: selection, game: g, startedAt: time.Now().Add(-time.Minute)}
	main := &Session{id: "main", role: "main", server: server, activity: a, outbound: make(chan outboundBatch, 8), conn: &storyPartialWriteConn{}, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	primary := &Session{id: "primary", role: "activity", server: server, activity: a, outbound: make(chan outboundBatch, 8), restorationSocket: 1, serviceToken: [8]byte{1}}
	primary.selectedCore = &selectedAccountCore{Catalog: policy.Kind, Role: SelectedAccountPrimaryStream, MissionAuthority: map[StorySensorKey]missionSensorState{}}
	primary.selectedCore.Join.ServiceToken = binary.BigEndian.Uint64(primary.serviceToken[:])
	a.sockets[0] = primary
	publishInitialMissionLevelForTest(t, main, account, character)
	if _, err = main.resourceActivity.selectActivity(selection); err != nil {
		t.Fatal(err)
	}
	primary.resourceJoinGeneration = main.resourceActivity.Generation
	main.resourceActivity.admit(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken, 0)
	main.resourceActivity.prepare(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken)
	server.Registry.register(main)
	server.Registry.register(primary)
	var mu sync.Mutex
	fail := true
	var messages []outboundMessage
	for _, session := range []*Session{main, primary} {
		go func() {
			for {
				select {
				case batch := <-session.outbound:
					var writeError error
					if session == main {
						mu.Lock()
						if fail {
							writeError = io.ErrClosedPipe
						} else {
							messages = append(messages, batch.messages...)
						}
						mu.Unlock()
					}
					if batch.done != nil {
						batch.done <- writeError
					}
				case <-ctx.Done():
					return
				}
			}
		}()
	}
	if err = a.drain(ctx); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("publication failure not retained", err)
	}
	receipt, found, err := store.ActivityAwardReceipt(ctx, a.id, "mission-complete", character.ID)
	if err != nil || !found || receipt.CompletedAtUnixMilli != command.IssuedAtUnixMilli || receipt.CompletionCommandID != command.ID || len(receipt.AccountWeekly) != 1 || !receipt.Weekly[0].Claimed || len(g.Snapshot().Pending) != 1 {
		t.Fatalf("committed outbox eligibility lost: %+v %v", receipt, err)
	}
	mu.Lock()
	fail = false
	mu.Unlock()
	if err = a.drain(ctx); err != nil {
		t.Fatal("completion retry", err)
	}
	if len(g.Snapshot().Pending) != 0 {
		t.Fatal("retry retained completion")
	}
	// Continue has already delivered ordinary results. A late completion retry
	// must still project the committed bonus before its deferred-loot early return.
	refs, err := store.ListSelectedItemReferences(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	slots, err := missionRewardReferenceSlotsInRange(refs, len(receipt.Items), 0, 163)
	if err != nil {
		t.Fatal(err)
	}
	var destinations []db.SelectedItemReferenceInput
	for i, item := range receipt.Items {
		ref := *item.SelectedRef
		ref.Slot = slots[i]
		destinations = append(destinations, ref)
	}
	if _, err = store.DeliverActivityAward(ctx, a.id, receipt.EventID, character.ID, destinations); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	messages = nil
	mu.Unlock()
	if err = a.completeMissionForCommand(ctx, a.project, command); err != nil {
		t.Fatal("delivered completion retry", err)
	}
	mu.Lock()
	published := append([]outboundMessage(nil), messages...)
	mu.Unlock()
	sawEngram, sawMarks := false, false
	for _, message := range published {
		if message.msgID != MsgResourceList {
			continue
		}
		list, err := ParseResourceListPayload(message.payload)
		if err != nil {
			t.Fatal(err)
		}
		for _, parent := range list.Parents {
			for _, child := range parent.Children {
				if child.Token == runtimeItemChildToken {
					state, err := DecodeRuntimeItemState(child.Body)
					if err != nil {
						t.Fatal(err)
					}
					sawEngram = sawEngram || state.RawKind == 37715
				}
				if child.Token == accountSummaryChildToken {
					r := newBubbleReader(child.Body)
					r.u(6)
					for headerBit := 0; headerBit < 2; headerBit++ {
						if !r.bit() {
							t.Fatalf("account reference header bit %d absent", headerBit)
						}
					}
					count := r.u(32) & 0x7fffffff
					if !r.bit() {
						t.Fatal("account references absent")
					}
					for slot := uint64(0); slot < count; slot++ {
						var values [5]uint64
						for i, width := range []int{16, 64, 32, 32, 32} {
							if !r.bit() {
								t.Fatal("account reference absent")
							}
							values[i] = r.u(width)
						}
						if slot == 310 {
							sawMarks = values[0] == 37340 && values[2] == 0x8000000a
						}
					}
				}
			}
		}
	}
	if !sawEngram || !sawMarks {
		t.Fatalf("retry projection engram=%v Marks=%v", sawEngram, sawMarks)
	}
	latest, _, err := store.ActivityAwardReceipt(ctx, a.id, "mission-complete", character.ID)
	if err != nil || latest.AccountWeekly[0].ClaimIndex != 1 {
		t.Fatal("retry consumed another allowance", err)
	}
}
