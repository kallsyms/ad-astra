package bap

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestImportedOrbisOnlyProgressionAndActivityFactsUseInstalledIndices(t *testing.T) {
	ctx := t.Context()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "guardian.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, err := store.ResolveShadNetAccount(ctx, "orbis-progressions", "42", "Guardian")
	if err != nil {
		t.Fatal(err)
	}
	owner, err := store.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	character := identity.Character{Base: identity.CharacterBase{MembershipID: "123", CharacterID: "456"}, Level: 40}
	source := json.RawMessage(`{"levelProgression":{"progressionHash":1716568313,"currentProgress":346000},"progressions":[{"progressionHash":2576753410,"currentProgress":3546,"dailyProgress":64,"weeklyProgress":205}]}`)
	result, err := owner.ImportBungieCharacter(ctx, identity.Snapshot{
		MembershipType: investment.MembershipPlayStation, MembershipID: "123", Character: character, Progression: source,
		Activities: json.RawMessage(`{"available":[{"activityHash":103493304,"isCompleted":true},{"activityHash":260765522,"canLead":true,"isCompleted":false}]}`),
	})
	if err != nil || result.ImportedProgressions != 2 {
		t.Fatalf("imported %d progression counters: %v", result.ImportedProgressions, err)
	}
	c, err := owner.Character(ctx, result.CharacterID)
	if err != nil {
		t.Fatal(err)
	}
	key, err := parseHexUint64(c.RuntimeKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := orbisCharacterRows(ctx, owner, key)
	if err != nil {
		t.Fatal(err)
	}
	fields := orbisInvestmentSpans(t, rows[0].Body, SchemaSelectedCharacter)
	// 56578's King of the Mountain and Wrath completion flags occupy native
	// history slots 1275 and 1363. Raid availability alone grants no completion.
	if len(fields[11].Children) != 2560 {
		t.Fatal("selected character omitted its 56578 history array")
	}
	for slot, want := range map[int]uint64{1275: uint64(investment.HistoryTrue), 1363: 0} {
		field := fields[11].Children[slot]
		if !field.Present || field.Value != want {
			t.Fatalf("native history slot %d = %d, want %d", slot, field.Value, want)
		}
	}
	r := newBubbleReader(rows[0].Body)
	r.Position = fields[8].Start + 1
	count := r.u(7)
	var found bool
	for range count {
		var counters [3]int32
		for i := range counters {
			if !r.bit() {
				t.Fatal("missing accumulation window")
			}
			counters[i] = int32(uint32(r.u(32)) ^ 0x80000000)
		}
		if !r.bit() {
			t.Fatal("missing progression definition")
		}
		if index := uint16(r.u(16)) ^ 0x8000; index == 197 {
			if found || counters != [3]int32{3546, 64, 205} {
				t.Fatalf("duplicate or incorrect progression at 56578 index 197: %v", counters)
			}
			found = true
		}
	}
	if !found || r.err != nil || r.Position != fields[8].End {
		t.Fatal("missing native progression or malformed field", r.err)
	}
}
