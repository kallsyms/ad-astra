package bap

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"math"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func missionWorldLevels(t *testing.T, body []byte) (int, float32, float32) {
	t.Helper()
	r := newBubbleReader(body)
	roots, err := scanSelectedSchema(r, SchemaWorldCharacter, -1, 0)
	if err != nil {
		t.Fatal(err)
	}
	for field, span := range roots {
		if span.Present != (field == 3 || field == 4) {
			t.Fatalf("unexpected root field %d presence", field)
		}
	}
	r.nbit = roots[3].Start + 1
	build, err := scanSelectedSchema(r, SchemaCharacterBuild, -1, 0)
	if err != nil {
		t.Fatal(err)
	}
	for field, span := range build {
		if span.Present != (field < 3) {
			t.Fatalf("changed unrelated build field %d", field)
		}
	}
	level := int(readMSBUintBits(body, build[0].Start+1, 32) ^ 0x80000000)
	fractional := math.Float32frombits(uint32(readMSBUintBits(body, build[1].Start+1, 32)))
	if readMSBUintBits(body, build[1].Start+1, 32) != readMSBUintBits(body, build[2].Start+1, 32) {
		t.Fatal("fractional levels disagree")
	}
	r.nbit = roots[4].Start + 1
	display, err := scanSelectedSchema(r, 0x80801923, -1, 0)
	if err != nil || !display[0].Present || display[1].Present || display[2].Present {
		t.Fatal("unexpected display fields", err)
	}
	fraction := math.Float32frombits(uint32(readMSBUintBits(body, display[0].Start+1, 32)))
	return level, fractional, fraction
}

func TestMissionProgressionWorldMatchesNativeSparseFields(t *testing.T) {
	// June16 main3165: p0/30d274d2, immediately after public-path combat XP.
	// Native integer level is absent because it did not change. Our update
	// explicitly refreshes it too, to recover from a missed earlier publication.
	native, _ := hex.DecodeString("15010bc6aa8085e354000cf4f1a9fc")
	values := make([][3]int32, 127)
	d, _ := investment.ProgressionByHash(investment.ProgressionCharacterLevel)
	values[d.Slot][0] = 5230 // rank3 +230/5000.
	body, err := buildMissionProgressionWorldBody(db.Character{Level: 3}, values)
	if err != nil {
		t.Fatal(err)
	}
	level, fractional, fraction := missionWorldLevels(t, body)
	if level != 3 || fractional != float32(3.046) || fraction != float32(.046) {
		t.Fatal(level, fractional, fraction)
	}
	var stripped SchemaBitWriter
	copySchemaBits(&stripped, body, 0, 4)
	stripped.WriteBit(false)
	copySchemaBits(&stripped, body, 37, 152)
	if !bytes.Equal(stripped.Bytes(), native) {
		t.Fatalf("native sparse body mismatch: %x != %x", stripped.Bytes(), native)
	}
}

func TestMissionProgressionWorldRefreshesCommittedLevelAndRetry(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "mission.sqlite"), "guardian-intro")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	a, c, err := store.SelectedAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	d, _ := investment.ProgressionByHash(investment.ProgressionCharacterLevel)
	if err = store.InitializeRewardProgression(ctx, c.ID, db.RewardProgression{EntryCount: 37, Slot: d.Slot, Values: [3]int32{890, 0, 0}}); err != nil {
		t.Fatal(err)
	}
	state, _ := json.Marshal(map[string]string{"owner": a.ID + "/" + c.ID, "activity": "guardian-intro"})
	if err = store.CommitGameState(ctx, "level-test", 0, state, []byte(`{}`)); err != nil {
		t.Fatal(err)
	}
	award := db.ActivityAward{InstanceID: "level-test", EventID: "kill", AccountID: a.ID, CharacterID: c.ID,
		Progressions: []db.ActivityProgressionAward{{Slot: d.Slot, Amount: 35}}}
	s := &Session{role: "main", server: &Server{Store: store}}
	for attempt := range 2 {
		if _, applied, err := store.ApplyActivityAward(ctx, award); err != nil || applied != (attempt == 0) {
			t.Fatal("award/retry", applied, err)
		}
		list := ResourceList{Parents: []ResourceParent{{Type: ResourceParentInvestment, Sequence: 77}}}
		if err := s.appendMissionProgressionWorld(ctx, c.ID, &list); err != nil {
			t.Fatal(err)
		}
		if len(list.Parents) != 2 || list.Parents[0].Sequence != 77 {
			t.Fatal("investment state changed")
		}
		p := list.Parents[1]
		if p.Type != ResourceParentWorld || p.Sequence != uint32(attempt+1) || len(p.Children) != 1 {
			t.Fatal("world publication", p)
		}
		level, fractional, fraction := missionWorldLevels(t, p.Children[0].Body)
		if level != 2 || fraction != float32(25.0/4100) || fractional != 2+float32(25.0/4100) {
			t.Fatal("stale committed level", level, fractional, fraction)
		}
	}
	// Later committed XP must win even when the caller retries the old award.
	later := award
	later.EventID = "later"
	later.Progressions = []db.ActivityProgressionAward{{Slot: d.Slot, Amount: 4100}}
	if _, _, err := store.ApplyActivityAward(ctx, later); err != nil {
		t.Fatal(err)
	}
	if _, applied, err := store.ApplyActivityAward(ctx, award); err != nil || applied {
		t.Fatal("old award repeated", applied, err)
	}
	var current ResourceList
	if err := s.appendMissionProgressionWorld(ctx, c.ID, &current); err != nil {
		t.Fatal(err)
	}
	if level, _, _ := missionWorldLevels(t, current.Parents[0].Children[0].Body); level != 3 {
		t.Fatal("retry restored old level", level)
	}
	var list ResourceList
	if err := s.appendMissionProgressionWorld(ctx, "foreign", &list); err == nil || len(list.Parents) != 0 {
		t.Fatal("foreign character publication accepted")
	}
}
