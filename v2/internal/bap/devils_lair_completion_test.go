package bap

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func TestDevilsLairCompletionIdentityAndPolicy(t *testing.T) {
	t.Parallel()
	policy, ok := completionPolicy("devils-lair")
	if !ok {
		t.Fatal("missing completion")
	}
	// July27 main1064: selected-character root6, excluding presence bit.
	// Native launch is not a captured strike completion; only the last bool
	// changes in the reconstructed completed-status publication.
	native, _ := hex.DecodeString("812b7fff7fffffff800000080000f1370709074100")
	r := newBubbleReader(native)
	activity := uint16(r.u(16) - 0x8000)
	if int(r.u(16))-32768 != -1 || int64(r.u(32))-0x80000000 != -1 {
		t.Fatal("native sentinels")
	}
	value := uint32(r.u(32) - 0x80000000)
	var token [8]byte
	copy(token[:], []byte{0, 0, 0xf1, 0x37, 7, 9, 7, 0x41})
	r.u(64)
	if r.bit() {
		t.Fatal("source is not launch")
	}
	if activity != 299 || value != 8 || policy.activity != activity || policy.statusValue != value || len(policy.items) != 0 {
		t.Fatal("native identity/preservation policy", policy)
	}
	body := buildMissionCompletedStatusFor(token, policy.activity, policy.statusValue)
	spans, err := selectedFieldSpans(body)
	if err != nil {
		t.Fatal(err)
	}
	got := newBubbleReader(body)
	got.Position = spans[6].Start + 1
	for bit := 0; bit < 160; bit++ {
		if got.bit() != (bitAt(native, bit) != 0) {
			t.Fatalf("native field6 bit%d changed", bit)
		}
	}
	if !got.bit() {
		t.Fatal("completed flag missing")
	}
	flag, ok := investment.ActivityCompletionFlag(devilsLairHash)
	if !ok || flag.PublicHash != 2337840961 || flag.SourceSlot != 71 || flag.RuntimeID != 0xba || policy.history != flag.SourceSlot {
		t.Fatal("package history mapping", flag)
	}
	reward, ok := investment.MissionRewardByKind("devils-lair")
	if !ok || reward.ActivityHash != devilsLairHash || reward.XP != 2200 || reward.Basis != "historical-guide-fallback" {
		t.Fatal("explicit fallback reward", reward)
	}
}

func TestDevilsLairLegacyXPOnlyRetryPreservesMembership(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "strike.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, character, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	history := investment.NewCharacterHistory()
	character, err = store.UpdateCharacterProgression(ctx, character.ID, map[string]any{"native_history": history})
	if err != nil {
		t.Fatal(err)
	}
	for _, slot := range []int{3, 5} {
		if err = store.InitializeRewardProgression(ctx, character.ID, db.RewardProgression{EntryCount: 37, Slot: slot, Values: [3]int32{0, 6150, 6150}}); err != nil {
			t.Fatal(err)
		}
	}
	beforeItems, err := store.ItemsForCharacter(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	beforeRefs, err := store.ListSelectedItemReferences(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	g, err := game.OpenDefinition(ctx, "strike-completion", account.ID+"/"+character.ID, game.Definition{Activity: "devils-lair", Source: `(function(ctx){ctx.on("activity.created",function(){ctx.state.postgameControllerPhase="complete";});ctx.on("mission.countdown.elapsed",function(){ctx.state.phase="postgame";});})`}, store)
	if err != nil {
		t.Fatal(err)
	}
	if err = g.Dispatch(ctx, game.Event{ID: "created", Type: "activity.created"}); err != nil {
		t.Fatal(err)
	}
	server := &Server{Store: store, Registry: NewRegistry()}
	a := &activityInstance{id: "strike-completion", owner: account.ID + "/" + character.ID, kind: "devils-lair", game: g, startedAt: time.Now().Add(-time.Minute)}
	main := &Session{id: "main", role: "main", server: server, activity: a, outbound: make(chan outboundBatch, 4)}
	publishInitialMissionLevelForTest(t, main, account, character)
	primary := &Session{serviceToken: [8]byte{1, 2, 3, 4, 5, 6, 7, 8}, id: "strike", role: "activity", server: server, activity: a, restorationSocket: 1, outbound: make(chan outboundBatch, 4)}
	a.sockets[0] = primary
	primary.selectedCore = &selectedAccountCore{Catalog: "devils-lair", Join: SelectedAccountJoin{ServiceToken: 1}, MissionAuthority: map[StorySensorKey]missionSensorState{}}
	prepareMissionResourcesForTest(t, main, primary, "devils-lair")
	server.Registry.register(main)
	server.Registry.register(primary)
	failure := errors.New("injected committed publication failure")
	var mu sync.Mutex
	var messages, primaryMessages []outboundMessage
	for _, s := range []*Session{main, primary} {
		go func(s *Session) {
			failed := false
			for {
				select {
				case batch := <-s.outbound:
					var e error
					if s == main {
						if !failed {
							failed = true
							e = failure
						} else {
							mu.Lock()
							messages = append(messages, batch.messages...)
							mu.Unlock()
						}
					}
					if s == primary {
						mu.Lock()
						primaryMessages = append(primaryMessages, batch.messages...)
						mu.Unlock()
					}
					if batch.done != nil {
						batch.done <- e
					}
				case <-ctx.Done():
					return
				}
			}
		}(s)
	}
	// A pre-reward-policy receipt must remain XP-only on retry, not acquire
	// retroactive gear after a server upgrade.
	if _, _, err = store.ApplyActivityAward(ctx, db.ActivityAward{InstanceID: a.id, EventID: "mission-complete", AccountID: account.ID, CharacterID: character.ID, ActivityHash: devilsLairHash, CompletedHistory: []int{71}, CompletedAtUnixMilli: time.Now().UnixMilli()}); err != nil {
		t.Fatal(err)
	}
	if err = a.completeMission(ctx); !errors.Is(err, failure) {
		t.Fatal("publication failure missing", err)
	}
	if a.resultsScheduled {
		t.Fatal("failed publication scheduled results")
	}
	for range 2 {
		if err = a.completeMission(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if !a.resultsScheduled {
		t.Fatal("retry did not schedule results")
	}
	receipt, found, err := store.ActivityAwardReceipt(ctx, a.id, "mission-complete", character.ID)
	if err != nil || !found || receipt.ActivityHash != devilsLairHash || receipt.DeferItemsUntilReturn || len(receipt.Items) != 0 || !reflect.DeepEqual(receipt.CompletedHistory, []int{71}) {
		t.Fatal("XP-only receipt", receipt, err)
	}
	progress, err := store.ListRewardProgressions(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range progress {
		if (p.Slot == 3 || p.Slot == 5) && p.Values != [3]int32{2200, 8350, 8350} {
			t.Fatal("retry duplicated XP", p)
		}
	}
	current, err := store.Character(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	var profile struct {
		History []uint8 `json:"native_history"`
	}
	if err = json.Unmarshal([]byte(current.ProgressionJSON), &profile); err != nil {
		t.Fatal(err)
	}
	history[71] = investment.HistoryTrue
	if !reflect.DeepEqual(profile.History, history) {
		t.Fatal("completion changed unrelated history")
	}
	pending, err := store.PendingActivityAwards(ctx, character.ID)
	if err != nil || len(pending) != 0 {
		t.Fatal("empty item award staged", pending, err)
	}
	// Continue/reconnect delivery must remain a no-op for this XP-only receipt.
	a.retired = true
	if err = main.deliverMissionRewardsOnReturn(ctx); err != nil {
		t.Fatal(err)
	}
	afterItems, err := store.ItemsForCharacter(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	afterRefs, err := store.ListSelectedItemReferences(ctx, character.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(beforeItems, afterItems) || !reflect.DeepEqual(beforeRefs, afterRefs) {
		t.Fatal("XP-only completion mutated inventory")
	}
	mu.Lock()
	published := append([]outboundMessage(nil), messages...)
	primaryPublished := append([]outboundMessage(nil), primaryMessages...)
	mu.Unlock()
	controllers := 0
	for _, m := range primaryPublished {
		if m.msgID != MsgSelectedAccountResp {
			continue
		}
		row, err := ParseSelectedAccountResponse(m.payload)
		if err != nil {
			t.Fatal(err)
		}
		if row.RowKind != SASensorAuthUpdate {
			continue
		}
		records, err := readInitialSensorRecords(row.Body)
		if err != nil {
			t.Fatal("generated response framing damaged", err)
		}
		if r, ok := records[StorySensorKey{0x4786c0e0, 16, 3}]; ok {
			controllers++
			if r.Bits != 341 || readMSBUintBits(r.Data, 106, 6) != 0 {
				t.Fatal("generated zero-valued controller fields corrupted by token rewriting")
			}
		}
	}
	if controllers != 1 {
		t.Fatal("results preparation publication count", controllers)
	}
	if len(published) != 4 {
		t.Fatal("successful retry publication count", len(published))
	}
	statuses := 0
	for _, m := range published {
		list, err := ParseResourceListPayload(m.payload)
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range list.Parents {
			for _, child := range p.Children {
				if child.Token == runtimeItemChildToken {
					t.Fatal("invented item publication")
				}
				if child.Token != selectedCharacterSummaryChildToken {
					continue
				}
				spans, err := selectedFieldSpans(child.Body)
				if err != nil {
					t.Fatal(err)
				}
				if spans[3].Present {
					t.Fatal("empty completion overwrote inventory membership")
				}
				if spans[6].Present {
					statuses++
				}
			}
		}
	}
	if statuses != 2 {
		t.Fatal("completion status not retried", statuses)
	}
}
