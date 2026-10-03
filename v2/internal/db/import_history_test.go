package db

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestImportEquipmentDiscoveryAndLegacyRepair(t *testing.T) {
	ctx := context.Background()
	root, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "history.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	account, err := root.ResolveRPCNAccount(ctx, "issuer", "history", "History")
	if err != nil {
		t.Fatal(err)
	}
	s, err := root.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	snap := accountImportSnapshot(t)
	snap.Activities = json.RawMessage(`{"available":[{"activityHash":3120351939,"isCompleted":true},{"activityHash":3120351938,"canLead":true,"canJoin":true,"isCompleted":false},{"activityHash":4294967295,"isCompleted":true}]}`)
	weapon := importedWeapon(t)
	weapon.ID = "owned-weapon"
	def, _ := investment.APIItemByHash(weapon.Hash)
	snap.Inventory.Buckets["Equippable"] = []identity.Bucket{{Hash: def.BucketHash, Items: []identity.Item{weapon}}}
	result, err := s.ImportBungieCharacter(ctx, snap)
	if err != nil {
		t.Fatal(err)
	}
	flag, ok := investment.InventoryDiscoveryFlag(def.BucketHash)
	if !ok {
		t.Fatal("no weapon discovery mapping")
	}
	check := func() {
		t.Helper()
		c, e := s.Character(ctx, result.CharacterID)
		if e != nil {
			t.Fatal(e)
		}
		var p struct {
			History []uint8 `json:"native_history"`
			Version int     `json:"import_history_version"`
		}
		if e = json.Unmarshal([]byte(c.ProgressionJSON), &p); e != nil {
			t.Fatal(e)
		}
		if p.Version != 1 || p.History[flag.SourceSlot] != investment.HistoryTrue {
			t.Fatal("equipment discovery absent")
		}
		if p.History[42] != investment.HistoryTrue {
			t.Fatal("explicit Restoration completion not restored")
		}
		if p.History[40] != 0 || p.History[43] != 0 || p.History[614] != 0 {
			t.Fatal("unowned heavy/intro completion inferred")
		}
	}
	check()
	// An old import with a short native array and unrelated facts is repaired,
	// including a stale legacy override that would otherwise mask discovery.
	profile := `{"created_by":"bungie-import","native_history":[0,3],"custom":{"retained":true},"unlock_flags":{"` + strconv.Itoa(flag.SourceSlot) + `":1}}`
	if _, err = root.db.ExecContext(ctx, `UPDATE characters SET progression_json=? WHERE id=?`, profile, result.CharacterID); err != nil {
		t.Fatal(err)
	}
	if err = root.repairImportedHistory(ctx); err != nil {
		t.Fatal(err)
	}
	check()
	c, _ := s.Character(ctx, result.CharacterID)
	var p map[string]json.RawMessage
	json.Unmarshal([]byte(c.ProgressionJSON), &p)
	var h []uint8
	json.Unmarshal(p["native_history"], &h)
	if h[1] != 3 || string(p["custom"]) != `{"retained":true}` {
		t.Fatal("unrelated history lost")
	}
	// A subsequent deliberate reset must not be undone by startup or retry.
	h[flag.SourceSlot] = 1
	p["native_history"], _ = json.Marshal(h)
	var overrides map[string]uint8
	if err = json.Unmarshal(p["unlock_flags"], &overrides); err != nil {
		t.Fatal(err)
	}
	overrides[strconv.Itoa(flag.SourceSlot)] = 3 // known false on the legacy wire overlay
	p["unlock_flags"], _ = json.Marshal(overrides)
	raw, _ := json.Marshal(p)
	root.db.ExecContext(ctx, `UPDATE characters SET progression_json=? WHERE id=?`, string(raw), result.CharacterID)
	if err = root.repairImportedHistory(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err = s.ImportBungieCharacter(ctx, snap); err != nil {
		t.Fatal(err)
	}
	c, _ = s.Character(ctx, result.CharacterID)
	json.Unmarshal([]byte(c.ProgressionJSON), &p)
	json.Unmarshal(p["native_history"], &h)
	if h[flag.SourceSlot] != 1 {
		t.Fatal("repair repeated")
	}
	// A later retry may supply an optional component missing on first import.
	snap.Activities = json.RawMessage(`{"available":[{"activityHash":2330516073,"canLead":true}]}`)
	if _, err = s.ImportBungieCharacter(ctx, snap); err != nil {
		t.Fatal(err)
	}
	c, err = s.Character(ctx, result.CharacterID)
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal([]byte(c.ProgressionJSON), &p); err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(p["native_history"], &h); err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(p["unlock_flags"], &overrides); err != nil {
		t.Fatal(err)
	}
	if h[41] != 3 || h[flag.SourceSlot] != 1 || overrides[strconv.Itoa(flag.SourceSlot)] != 3 {
		t.Fatal("retry did not isolate newly exported access")
	}
	// Another character cannot inherit discovery merely from the account vault.
	snap.Character.Base.CharacterID = "two"
	snap.Activities = json.RawMessage(`{"available":[]}`)
	snap.Inventory.Buckets = map[string][]identity.Bucket{}
	other, err := s.ImportBungieCharacter(ctx, snap)
	if err != nil {
		t.Fatal(err)
	}
	c, _ = s.Character(ctx, other.CharacterID)
	p = nil
	json.Unmarshal([]byte(c.ProgressionJSON), &p)
	if len(p["native_history"]) != 0 {
		t.Fatal("vault granted character discovery")
	}
}

func TestImportedTowerAccessRepairsMissingIntroHistory(t *testing.T) {
	ctx := context.Background()
	root, err := openBackendStore(t, ctx, filepath.Join(t.TempDir(), "tower.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	account, err := root.ResolveRPCNAccount(ctx, "issuer", "tower-import", "TowerImport")
	if err != nil {
		t.Fatal(err)
	}
	s, err := root.WithAccount(ctx, account.ID)
	if err != nil {
		t.Fatal(err)
	}
	snap := accountImportSnapshot(t)
	snap.Activities = json.RawMessage(`{"available":[{"activityHash":2330516073,"canLead":true,"canJoin":true,"isVisible":true,"isCompleted":false}]}`)
	result, err := s.ImportBungieCharacter(ctx, snap)
	if err != nil {
		t.Fatal(err)
	}
	c, err := s.Character(ctx, result.CharacterID)
	if err != nil {
		t.Fatal(err)
	}
	var p struct {
		History []uint8 `json:"native_history"`
	}
	if err = json.Unmarshal([]byte(c.ProgressionJSON), &p); err != nil {
		t.Fatal(err)
	}
	if p.History[41] != 3 || p.History[40] != 0 || p.History[42] != 0 {
		t.Fatal("expected only standard intro access gate")
	}
	history, err := s.ImportedQuestHistory(ctx, result.CharacterID)
	if err != nil {
		t.Fatal(err)
	}
	if len(history) != 1 {
		t.Fatal("access repair invented quest history", history)
	}
	// The original provider availability/completion fact stays intact.
	access, err := s.ImportedActivityAccess(ctx, result.CharacterID)
	if err != nil {
		t.Fatal(err)
	}
	var a struct {
		Completed bool `json:"isCompleted"`
	}
	json.Unmarshal(access[0], &a)
	if a.Completed {
		t.Fatal("rewrote provider completion")
	}
}

// Exercise the repair independently; production runs it only as a migration.
func (s *Store) repairImportedHistory(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = repairAllImportedHistoryTx(ctx, tx); err != nil {
		return err
	}
	return tx.Commit()
}
