package bap

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func TestCapturedBountyClaimBitPacking(t *testing.T) {
	for _, tc := range []struct {
		hex  string
		key  uint64
		kind uint16
	}{{"0192b000000cebebdd84cb7f4000000080", 0x60000019d7d7bb09, 0x96fe}, {"0192b000000cebde51b94b79c000000080", 0x60000019d7bca372, 0x96f3}} {
		body, _ := hex.DecodeString(tc.hex)
		r, ok := ParseUseRewardPackageRequest(body)
		if !ok || !r.HasKey || r.PackageKey != tc.key || r.RawKind != tc.kind || r.Count != 1 {
			t.Fatalf("decode %+v %v", r, ok)
		}
		body[16] |= 1
		if _, ok = ParseUseRewardPackageRequest(body); ok {
			t.Fatal("accepted trailing bits")
		}
	}
}
func TestBountyProjectionSurvivesReplayAndSlotReuse(t *testing.T) {
	ctx := context.Background()
	s, err := db.Open(ctx, filepath.Join(t.TempDir(), "bounty.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	a, c, _ := s.SelectedAccount(ctx)
	key := "60000019f0001234"
	n := uint64(0x60000019f0001234)
	_, err = s.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: a.ID, CharacterID: c.ID, RuntimeKeyHex: key, RawBAPKind: 0x96fe, Bucket: "bounty", Container: "inventory", SelectedRef: &db.SelectedItemReferenceInput{Slot: 256, SelectedCount: 294}})
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = s.ApplyQuestProgress(ctx, db.QuestProgressMutation{CharacterID: c.ID, RuntimeKeyHex: key, EventID: "init", Mode: "set", Objectives: []db.QuestObjectiveChange{{Hash: 1730759188, Value: 30}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, slot := range []int{3, 17} {
		if err = s.InitializeRewardProgression(ctx, c.ID, db.RewardProgression{EntryCount: 37, Slot: slot}); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err = s.ClaimBounty(ctx, a.ID, c.ID, key, 0x96fe); err != nil {
		t.Fatal(err)
	}
	old := ResourceList{Parents: []ResourceParent{{Type: 4, Key: defaultAccountParentKey, Children: []ResourceChild{{Token: runtimeItemChildToken, Key: n, Body: projectQuestRuntimeRow(n, 0x96fe, 0)}, {Token: selectedCharacterSummaryChildToken, Key: selectedCharacterResourceKey, Body: []byte{0, 0, 0}}}}}}
	in, _ := old.MarshalPayload()
	out, err := ProjectPersistedQuestProgress(ctx, s, c.ID, in)
	if err != nil {
		t.Fatal(err)
	}
	again, err := ProjectPersistedQuestProgress(ctx, s, c.ID, out)
	if err != nil || !bytes.Equal(out, again) {
		t.Fatal("projection not idempotent", err)
	}
	list, _ := ParseResourceListPayload(out)
	tombstones := 0
	clears := 0
	for _, ch := range list.Parents[0].Children {
		if ch.Key == n {
			if len(ch.Body) != 0 {
				t.Fatal("resurrected bounty")
			}
			tombstones++
		}
		if ch.Token == selectedCharacterSummaryChildToken {
			_, entries, present, e := apiMembershipPrefix(ch.Body)
			if e != nil {
				t.Fatal(e)
			}
			if present {
				for _, entry := range entries {
					if entry.Slot == 256 && entry.Key != nil && *entry.Key == 0 {
						clears++
					}
				}
			}
		}
	}
	if tombstones != 0 || clears != 1 {
		t.Fatalf("tombstones=%d clears=%d", tombstones, clears)
	}
	// A later replayed deletion is also stale on a fresh login.
	old.Parents[0].Children[0].Body = nil
	staleDeletion, _ := old.MarshalPayload()
	filtered, err := ProjectPersistedQuestProgress(ctx, s, c.ID, staleDeletion)
	if err != nil {
		t.Fatal(err)
	}
	parsed, _ := ParseResourceListPayload(filtered)
	for _, child := range parsed.Parents[0].Children {
		if child.Key == n {
			t.Fatal("replayed deletion of absent item")
		}
	}

	_, err = s.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: a.ID, CharacterID: c.ID, RuntimeKeyHex: "60000019f0001235", RawBAPKind: 0x96f3, Bucket: "bounty", Container: "inventory", SelectedRef: &db.SelectedItemReferenceInput{Slot: 256, SelectedCount: 294}})
	if err != nil {
		t.Fatal(err)
	}
	out, err = ProjectPersistedQuestProgress(ctx, s, c.ID, in)
	if err != nil {
		t.Fatal(err)
	}
	list, _ = ParseResourceListPayload(out)
	for _, ch := range list.Parents[0].Children {
		if ch.Token == selectedCharacterSummaryChildToken && len(ch.Body) > 200 && ch.Body[0] == 0x14 {
			t.Fatal("old claim cleared reused slot")
		}
	}
}
func TestPatrolBountyClassifierDoesNotCountCompanionDamage(t *testing.T) {
	payload := make([]byte, 200)
	copy(payload[4:8], []byte{0x44, 0, 0, 0})
	in := StoryIncident{Events: []uint16{606, 1484, 1893, 1990, 658, 3044, 667}, Payload: payload}
	if event, _ := classifyPatrolBountyIncident(in); event != "kill" {
		t.Fatal(event)
	}
	in.Events = []uint16{2994, 1262, 2979}
	if event, _ := classifyPatrolBountyIncident(in); event != "" {
		t.Fatal("damage counted")
	}
	in.Events = []uint16{606, 1484, 1662, 2184}
	if event, _ := classifyPatrolBountyIncident(in); event != "death" {
		t.Fatal(event)
	}
	in.Arguments = []uint32{1}
	if event, _ := classifyPatrolBountyIncident(in); event != "" {
		t.Fatal("unknown argument schema accepted")
	}
}

func TestInvincibleThirtyNativeReportsAndProgressionCount(t *testing.T) {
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

func TestBountyRowMatchesNativeWithoutArmorTalents(t *testing.T) {
	expected, _ := hex.DecodeString("b000000cebebdd84c0000000000000001e00000003000000018000cb7f780000000c0000000600000002ffff7f7f7f7f7f7f7f7f7f7f7f7f7f7f7fbfffc000000000000000000000000000000000000000000000000000000000000000000000002000000000000000100c0c23fffbfffbfffbfffbfffbfffbfffe0000000200000002000000020000000200000002000000020000000200000000")
	got, ok := buildBountyRuntimeRow(0x60000019d7d7bb09, 0x96fe)
	if !ok || !bytes.Equal(expected, got) {
		t.Fatalf("row %x", got)
	}
}

func TestBountyNativeClaimResponseAndRetry(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "bounties.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	a, c, _ := store.SelectedAccount(ctx)
	key := "60000019f0001234"
	_, err = store.UpsertActivitySession(ctx, db.ActivitySessionInput{ID: "claim-test", AccountID: a.ID, CharacterID: c.ID, Kind: "main"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.GrantItem(ctx, db.GrantItemInput{OwnerAccountID: a.ID, CharacterID: c.ID, RuntimeKeyHex: key, RawBAPKind: 0x96fe, Bucket: "bounty", Container: "inventory", SelectedRef: &db.SelectedItemReferenceInput{Slot: 256, SelectedCount: 21}})
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = store.ApplyQuestProgress(ctx, db.QuestProgressMutation{CharacterID: c.ID, RuntimeKeyHex: key, EventID: "initial", Mode: "set", Objectives: []db.QuestObjectiveChange{{Hash: 1730759188, Value: 30}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, slot := range []int{3, 17} {
		if err = store.InitializeRewardProgression(ctx, c.ID, db.RewardProgression{EntryCount: 37, Slot: slot}); err != nil {
			t.Fatal(err)
		}
	}
	s := &Session{id: "claim-test", role: "main", server: &Server{Store: store}, outbound: make(chan outboundBatch, 1), generatedTokenCounts: map[uint16]int{}}
	raw, _ := hex.DecodeString("0192b000000cebebdd84cb7f4000000080")
	writeMSBUintBits(raw, 17, 64, 0x60000019f0001234)
	for retry := 0; retry < 2; retry++ {
		if err = s.handleGenerated(ctx, Plaintext{ID: MsgGeneratedRequest, Context: 198, Payload: raw}); err != nil {
			t.Fatal(err)
		}
		batch := <-s.outbound
		if len(batch.messages) != 2 {
			t.Fatalf("messages %d", len(batch.messages))
		}
		if !bytes.Equal(batch.messages[1].payload, NewGeneratedStatus(GeneratedTokenUseRewardPackage, 0).Marshal()) {
			t.Fatal("claim completion mismatch")
		}
		list, err := ParseResourceListPayload(batch.messages[0].payload)
		if err != nil {
			t.Fatal(err)
		}
		removed := false
		for _, p := range list.Parents {
			for _, ch := range p.Children {
				if ch.Token == runtimeItemChildToken && ch.Key == 0x60000019f0001234 && len(ch.Body) == 0 {
					removed = true
				}
			}
		}
		if removed != (retry == 0) {
			t.Fatal("claim must delete once; a retry must not delete an absent row")
		}
	}
	ps, _ := store.ListRewardProgressions(ctx, c.ID)
	if ps[0].Values[0] != 2500 || ps[1].Values[0] != 50 {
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
	if len(batch.messages) != 1 || !bytes.Equal(batch.messages[0].payload, NewGeneratedStatus(GeneratedTokenUseRewardPackage, 1).Marshal()) {
		t.Fatal("mismatched claim accepted")
	}
}

func TestBountyLiveKillAndSparseProgressionPrefixes(t *testing.T) {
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
	in := StoryIncident{Events: []uint16{606, 1165, 1662, 2658, 2184}, Payload: make([]byte, 176)}
	in.Payload[4] = 0x44
	if e, _ := classifyPatrolBountyIncident(in); e != "death" {
		t.Fatal("missed short death report")
	}
}

func TestProgressionAfterActivityCompletionStatus(t *testing.T) {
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
