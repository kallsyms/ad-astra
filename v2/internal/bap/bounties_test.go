package bap

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func TestCapturedBountyClaimBitPacking(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		hex  string
		key  uint64
		kind uint16
	}{{"0192b000000cebebdd84cb7f4000000080", 0x60000019d7d7bb09, 0x96fe}, {"0192b000000cebde51b94b79c000000080", 0x60000019d7bca372, 0x96f3}} {
		body, _ := hex.DecodeString(tc.hex)
		r, ok := ParseUseItemRequest(body)
		if !ok || !r.HasKey || r.ItemKey != tc.key || r.RawKind != tc.kind || r.Count != 1 {
			t.Fatalf("decode %+v %v", r, ok)
		}
		body[16] |= 1
		if _, ok = ParseUseItemRequest(body); ok {
			t.Fatal("accepted trailing bits")
		}
	}
}
func TestInvincibleThirtyNativeReportsAndProgressionCount(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../../captures/ps3/analysis/20260912-bounties/invincible.json")
	if err != nil {
		t.Fatal(err)
	}
	var trial struct {
		Updates []struct {
			Value    int
			Incident struct {
				Envelope string `json:"envelope_hex"`
			}
		} `json:"updates"`
	}
	if err = json.Unmarshal(data, &trial); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for i, u := range trial.Updates {
		body, e := hex.DecodeString(u.Incident.Envelope)
		if e != nil {
			t.Fatal(e)
		}
		in, e := DecodeStoryIncident(body)
		if e != nil {
			t.Fatal(e)
		}
		event, serial := classifyPatrolBountyIncident(in)
		if readMSBUintBits(in.Payload, 35, 64) != 0x200000000ef35ec8 {
			t.Fatal("wrong report owner")
		}
		if event != "kill" || seen[serial] || u.Value != i+1 {
			t.Fatalf("update %d: %s %s", i, event, serial)
		}
		seen[serial] = true
	}
	if len(seen) != 30 {
		t.Fatal(len(seen))
	}
	body := buildBountyProgressionDelta([]db.RewardProgression{{EntryCount: 37, Slot: 5, Values: [3]int32{71816, 3500, 12119}}, {EntryCount: 37, Slot: 17, Values: [3]int32{65, 65, 65}}}, nil)
	spans, err := selectedFieldSpans(body)
	if err != nil || !spans[8].Present {
		t.Fatal("invalid progression delta", err)
	}
	r := newBubbleReader(body)
	r.Position = spans[8].Start + 1
	if r.u(7) != 37 {
		t.Fatal("progression count")
	}
	for slot := range 37 {
		for range 3 {
			present := r.bit()
			if present != (slot == 5 || slot == 17) {
				t.Fatal("unexpected progression slot", slot)
			}
			if present {
				r.u(32)
			}
		}
		if r.bit() {
			t.Fatal("unexpected definition change")
		}
	}
	if r.Position != spans[8].End {
		t.Fatal("wrote beyond declared count")
	}

}

func TestBountyNativeClaimResponseAndRetry(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "bounties.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	a, c, _ := store.SelectedAccount(ctx)
	equippedItems, err := store.ItemsForCharacter(ctx, c.ID)
	if err != nil {
		t.Fatal(err)
	}
	var subclassKey uint64
	var expectedXP [3]int32
	var superBefore byte
	for _, item := range equippedItems {
		if item.Bucket == "subclass" && item.Container == "equipped" {
			subclassKey, err = parseHexUint64(item.RuntimeKeyHex)
			if err != nil {
				t.Fatal(err)
			}
			talents, err := store.ItemTalents(ctx, item.ID)
			if err != nil {
				t.Fatal(err)
			}
			expectedXP, superBefore = talents.XP, talents.Nodes[20]
			for index := range expectedXP {
				expectedXP[index] += 2500
			}
		}
	}
	if subclassKey == 0 {
		t.Fatal("claim fixture lacks the actual equipped subclass")
	}
	// The old capture-derived seed has display equipment but no authoritative
	// equipment row. Model a real equip before awarding current-item XP.
	owned, err := store.WithAccount(ctx, a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := owned.APIMutate(ctx, db.APIMutation{Action: "EquipItem", CharacterID: c.ID, ItemKey: fmt.Sprintf("%016x", subclassKey)}); err != nil {
		t.Fatal(err)
	}
	key := "60000019f0001234"
	_, err = store.UpsertActivitySession(ctx, db.ActivitySessionInput{ID: "claim-test", AccountID: a.ID, CharacterID: c.ID, Kind: "main"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: a.ID, CharacterID: c.ID, RuntimeKeyHex: key, RawBAPKind: 0x96fe, Bucket: "bounty", Container: "inventory", SelectedRef: &db.SelectedItemReferenceInput{Slot: 256, NextItemOrder: 21}})
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = store.ApplyQuestProgress(ctx, db.QuestProgressMutation{CharacterID: c.ID, RuntimeKeyHex: key, EventID: "initial", Mode: "set", Objectives: []db.QuestObjectiveChange{{Hash: 1730759188, Value: 30}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, slot := range []int{3, 5, 17} {
		if err = store.InitializeRewardProgression(ctx, c.ID, db.RewardProgression{EntryCount: 37, Slot: slot}); err != nil {
			t.Fatal(err)
		}
	}
	s := &Session{id: "claim-test", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 1), generatedTokenCounts: map[uint16]int{}}
	publishInitialMissionLevelForTest(t, s, a, c)
	raw, _ := hex.DecodeString("0192b000000cebebdd84cb7f4000000080")
	writeMSBUintBits(raw, 17, 64, 0x60000019f0001234)
	for retry := 0; retry < 2; retry++ {
		batch := runGeneratedMutationRequest(t, ctx, s, 198, raw, nil)
		if len(batch.messages) != 2 {
			t.Fatalf("messages %d", len(batch.messages))
		}
		if !bytes.Equal(batch.messages[1].payload, NewGeneratedStatus(GeneratedTokenUseItem, 0).Marshal()) {
			t.Fatal("claim completion mismatch")
		}
		list, err := ParseResourceListPayload(batch.messages[0].payload)
		if err != nil {
			t.Fatal(err)
		}
		removed, subclassPublished := false, false
		for _, p := range list.Parents {
			for _, ch := range p.Children {
				if ch.Token == runtimeItemChildToken && ch.Key == 0x60000019f0001234 && len(ch.Body) == 0 {
					removed = true
				}
				if ch.Token == runtimeItemChildToken && ch.Key == subclassKey {
					current, err := DecodeRuntimeItemState(ch.Body)
					if err != nil || current.Talents.XP != expectedXP || current.Talents.Nodes[20] != superBefore {
						t.Fatal("bounty reply/retry omitted current earned subclass XP or changed its Super", current, err)
					}
					subclassPublished = true
				}
			}
		}
		if !removed || !subclassPublished {
			t.Fatal("current bounty removal/subclass XP missing on claim/retry", removed, subclassPublished)
		}
	}
	ps, _ := store.ListRewardProgressions(ctx, c.ID)
	if len(ps) != 3 || ps[0].Slot != 3 || ps[0].Values[0] != 2500 || ps[1].Slot != 5 || ps[1].Values[0] != 2500 || ps[2].Slot != 17 || ps[2].Values[0] != 50 {
		t.Fatalf("reward duplication %+v", ps)
	}
	items, _ := store.ItemsForCharacter(ctx, c.ID)
	if len(items) != 20 {
		t.Fatal("claim changed unrelated starter inventory", len(items))
	}
	writeMSBUintBits(raw, 81, 16, 0x96f3)
	if err = s.handleGenerated(ctx, Plaintext{ID: MsgGeneratedRequest, Context: 199, Payload: raw}); err != nil {
		t.Fatal(err)
	}
	batch := <-s.outbound
	if len(batch.messages) != 1 {
		t.Fatal("mismatched claim accepted")
	}
	assertGeneratedFailure(t, batch.messages[0].payload, GeneratedTokenUseItem)
}

func TestBountyLiveKillAndSparseProgressionPrefixes(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../../../captures/rpcs3/analysis/20260912-bounties/live-kill-and-claim.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	kills, progressions := 0, 0
	for _, line := range bytes.Split(bytes.TrimSpace(data), []byte{'\n'}) {
		var r struct {
			ID      int    `json:"id"`
			Payload string `json:"payload_hex"`
		}
		if err := json.Unmarshal(line, &r); err != nil {
			t.Fatal(err)
		}
		body, err := hex.DecodeString(r.Payload)
		if err != nil {
			t.Fatal(err)
		}
		if r.ID == 8 {
			in, err := DecodeStoryIncident(body[21:])
			if err != nil {
				t.Fatal(err)
			}
			event, serial := classifyPatrolBountyIncident(in)
			if event != "kill" || serial != "06282f76" {
				t.Fatalf("%s %s", event, serial)
			}
			kills++
		}
		if r.ID == 123 {
			list, err := ParseResourceListPayload(body)
			if err != nil {
				t.Fatal(err)
			}
			for _, p := range list.Parents {
				for _, ch := range p.Children {
					if ch.Token == selectedCharacterSummaryChildToken && selectedProgressionPresent(ch.Body) {
						progressions++
					}
				}
			}
		}
	}
	if kills != 1 || progressions == 0 {
		t.Fatalf("kills=%d progressions=%d", kills, progressions)
	}
	// The native prefix may include field 4 before root 8. Skipping its exact
	// sparse schema is necessary to clamp the later captured XP updates.
	var w SchemaBitWriter
	for i := 0; i < 4; i++ {
		w.WriteBit(false)
	}
	w.WriteBit(true)
	w.WriteBit(true)
	w.WriteUint(0x8000, 16)
	w.WriteBit(false)
	w.WriteBit(true)
	for i := 0; i < 16; i++ {
		for _, width := range []int{16, 32, 4, 2} {
			w.WriteBit(i == 3)
			if i == 3 {
				w.WriteUint(1, width)
			}
		}
	}
	for i := 5; i < 8; i++ {
		w.WriteBit(false)
	}
	w.WriteBit(true)
	if !selectedProgressionPresent(w.Bytes()) {
		t.Fatal("missed root 8 after field 4")
	}
	refs, _ := BuildSelectedReferenceEntriesBody(nil)
	if selectedProgressionPresent(refs) || selectedProgressionPresent(nil) {
		t.Fatal("introduced progression during membership initialization")
	}

}

func TestProgressionAfterActivityCompletionStatus(t *testing.T) {
	t.Parallel()
	var w SchemaBitWriter
	for i := 0; i < 6; i++ {
		w.WriteBit(false)
	}
	w.WriteBit(true)
	for _, width := range []int{16, 16, 32, 32, 64, 1} {
		w.WriteUint(1, width)
	}
	w.WriteBit(false)
	w.WriteBit(true)
	if !selectedProgressionPresent(w.Bytes()) {
		t.Fatal("missed XP following activity status")
	}
	if selectedProgressionPresent(w.Bytes()[:10]) {
		t.Fatal("accepted truncated activity status")
	}
}
