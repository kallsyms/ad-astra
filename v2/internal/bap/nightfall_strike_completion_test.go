package bap

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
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

func TestNightfallPolicyBindsEveryInstalledMissionKind(t *testing.T) {
	t.Parallel()
	eligible := 0
	for node, installed := range installedStrikeActivities {
		kind, admitted := investment.NightfallStrikeActivity(installed.Selection.ActivityHash)
		if admitted != (node >= 72 && node <= 89) {
			t.Fatalf("node %d eligibility=%v", node, admitted)
		}
		if !admitted {
			continue
		}
		eligible++
		definition, registered := activityDefinitions[installed.Selection]
		if registered && definition.Kind != kind {
			t.Fatalf("node %d kind=%s policy=%s", node, definition.Kind, kind)
		}
	}
	if eligible != 18 {
		t.Fatal("installed Nightfall child coverage", eligible)
	}
}

// Decode the actual sparse selected-character progression projection. This
// does not compare the output with another call to its production encoder.
func nightfallProjectedVanguard(messages []outboundMessage) ([3]int32, bool, error) {
	var values [3]int32
	found := false
	for _, message := range messages {
		if message.msgID != MsgResourceList {
			continue
		}
		list, err := ParseResourceListPayload(message.payload)
		if err != nil {
			return values, found, err
		}
		for _, parent := range list.Parents {
			for _, child := range parent.Children {
				if child.Token != selectedCharacterSummaryChildToken {
					continue
				}
				spans, err := selectedFieldSpans(child.Body)
				if err != nil {
					return values, found, err
				}
				if !spans[8].Present {
					continue
				}
				reader := newBubbleReader(child.Body)
				reader.Position = spans[8].Start + 1
				count := reader.u(7)
				for slot := uint64(0); slot < count; slot++ {
					presentCount := 0
					for window := range 3 {
						if reader.bit() {
							value := int32(uint32(reader.u(32)) ^ 0x80000000)
							if slot == 17 {
								values[window] = value
								presentCount++
							}
						}
					}
					if reader.bit() {
						return values, found, fmt.Errorf("unexpected progression definition delta")
					}
					if slot == 17 && presentCount == 3 {
						found = true
					}
				}
				if reader.err != nil || reader.Position != spans[8].End {
					return values, found, fmt.Errorf("invalid progression extent: %v", reader.err)
				}
			}
		}
	}
	return values, found, nil
}

// Exercise committed command admission and both initial/post-delivery
// publication failure. This is an encoded server fixture, not a native trial.
func TestNightfallCompletionRetriesProjectCurrentReputationAfterLootDelivery(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "nightfall.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, character, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err = store.InitializeRewardProgression(ctx, character.ID, db.RewardProgression{EntryCount: 37, Slot: 17, Values: [3]int32{100, 200, 300}}); err != nil {
		t.Fatal(err)
	}
	selection := installedStrikeActivities[79].Selection
	policy, registered := activityDefinitions[selection]
	if !registered {
		t.Fatal("Nightfall Crota is unregistered")
	}
	definition := game.Definition{Activity: policy.Kind, ActivityHash: selection.ActivityHash,
		Source:   `(function(ctx){ctx.on("test.complete",function(){ctx.state.completed=true;ctx.state.phase="mission_complete";ctx.state.postgameControllerPhase="complete";ctx.emit("activity.complete",{id:"will-of-crota"});});})`,
		Commands: []game.CommandCapability{{Type: "activity.complete", Names: []string{"will-of-crota"}}}}
	runtime, err := game.OpenDefinition(ctx, "nightfall-completion", account.ID+"/"+character.ID, definition, store)
	if err != nil {
		t.Fatal(err)
	}
	if err = runtime.Dispatch(ctx, game.Event{ID: "complete", Type: "test.complete"}); err != nil {
		t.Fatal(err)
	}
	command := runtime.Snapshot().Pending[0]
	server := &Server{Store: store, Registry: NewRegistry()}
	activity := &activityInstance{id: "nightfall-completion", owner: account.ID + "/" + character.ID, kind: policy.Kind, policy: &policy, selection: selection, game: runtime, startedAt: time.Now().Add(-time.Minute)}
	main := &Session{id: "main", role: "main", server: server, activity: activity, outbound: make(chan outboundBatch, 8), conn: &storyPartialWriteConn{}, cryptoReady: true, crypto: newSessionCryptoFromPlaintext(sessionPlaintext())}
	primary := &Session{id: "primary", role: "activity", server: server, activity: activity, outbound: make(chan outboundBatch, 8), restorationSocket: 1, serviceToken: [8]byte{1}}
	primary.selectedCore = &selectedAccountCore{Catalog: policy.Kind, Role: SelectedAccountPrimaryStream, MissionAuthority: map[StorySensorKey]missionSensorState{}}
	primary.selectedCore.Join.ServiceToken = binary.BigEndian.Uint64(primary.serviceToken[:])
	activity.sockets[0] = primary
	publishInitialMissionLevelForTest(t, main, account, character)
	if _, err = main.resourceActivity.selectActivity(selection); err != nil {
		t.Fatal(err)
	}
	primary.resourceJoinGeneration = main.resourceActivity.Generation
	main.resourceActivity.admit(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken, 0)
	main.resourceActivity.prepare(primary.resourceJoinGeneration, primary.selectedCore.Join.ServiceToken)
	server.Registry.register(main)
	server.Registry.register(primary)
	var mutex sync.Mutex
	failProgression := true
	var messages []outboundMessage
	for _, session := range []*Session{main, primary} {
		go func() {
			for {
				select {
				case batch := <-session.outbound:
					var writeError error
					if session == main {
						_, hasProgression, decodeError := nightfallProjectedVanguard(batch.messages)
						mutex.Lock()
						if decodeError != nil {
							writeError = decodeError
						} else if failProgression && hasProgression {
							writeError = io.ErrClosedPipe
						} else {
							messages = append(messages, batch.messages...)
						}
						mutex.Unlock()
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
	if err = activity.drain(ctx); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("initial progression publication failure not retained", err)
	}
	receipt, found, err := store.ActivityAwardReceipt(ctx, activity.id, "mission-complete", character.ID)
	if err != nil || !found || receipt.CompletedAtUnixMilli != command.IssuedAtUnixMilli || receipt.CompletionCommandID != command.ID || len(receipt.Weekly) != 1 || !receipt.Weekly[0].Claimed || len(runtime.Snapshot().Pending) != 1 {
		t.Fatalf("committed entitlement/outbox lost: %+v %v", receipt, err)
	}
	mutex.Lock()
	failProgression = false
	mutex.Unlock()
	if err = activity.drain(ctx); err != nil || len(runtime.Snapshot().Pending) != 0 {
		t.Fatal("initial completion retry", err)
	}
	mutex.Lock()
	initialMessages := append([]outboundMessage(nil), messages...)
	mutex.Unlock()
	values, found, err := nightfallProjectedVanguard(initialMessages)
	if err != nil || !found || values != [3]int32{600, 700, 800} {
		t.Fatal("initial committed reputation not encoded", values, found, err)
	}
	refs, err := store.ListSelectedItemReferences(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	slots, err := missionRewardReferenceSlotsInRange(refs, len(receipt.Items), 0, 163)
	if err != nil {
		t.Fatal(err)
	}
	var destinations []db.SelectedItemReferenceInput
	for index, item := range receipt.Items {
		ref := *item.SelectedRef
		ref.Slot = slots[index]
		destinations = append(destinations, ref)
	}
	if _, err = store.DeliverActivityAward(ctx, activity.id, receipt.EventID, character.ID, destinations); err != nil {
		t.Fatal(err)
	}
	// Later earned reputation must survive retrying this older completion.
	if _, _, err = store.ApplyActivityAward(ctx, db.ActivityAward{InstanceID: activity.id, EventID: "later-reputation", AccountID: account.ID, CharacterID: character.ID, Progressions: []db.ActivityProgressionAward{{Slot: 17, Amount: 25}}}); err != nil {
		t.Fatal(err)
	}
	mutex.Lock()
	messages = nil
	failProgression = true
	mutex.Unlock()
	if err = activity.completeMissionForCommand(ctx, activity.project, command); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("post-delivery progression failure not surfaced", err)
	}
	mutex.Lock()
	failProgression = false
	mutex.Unlock()
	if err = activity.completeMissionForCommand(ctx, activity.project, command); err != nil {
		t.Fatal("post-delivery completion retry", err)
	}
	mutex.Lock()
	latestMessages := append([]outboundMessage(nil), messages...)
	mutex.Unlock()
	values, found, err = nightfallProjectedVanguard(latestMessages)
	if err != nil || !found || values != [3]int32{625, 725, 825} {
		t.Fatal("late retry skipped or rewound current reputation", values, found, err)
	}
	latest, _, err := store.ActivityAwardReceipt(ctx, activity.id, "mission-complete", character.ID)
	if err != nil || len(latest.Progressions) != 1 || latest.Progressions[0].Amount != 500 {
		t.Fatal("retry changed the immutable entitlement", latest, err)
	}
}
