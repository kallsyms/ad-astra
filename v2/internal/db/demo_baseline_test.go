package db

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func TestLegacyDemoBaselineUpgradePreservesOwnedState(t *testing.T) {
	for _, version := range []string{"unversioned", "materialized_v7"} {
		for _, seed := range []string{"tower-solo-gold", "guardian-intro"} {
			t.Run(version+"/"+seed, func(t *testing.T) {
				ctx := context.Background()
				path := filepath.Join(t.TempDir(), "upgrade.sqlite")
				s, err := openBackendStore(t, ctx, path, seed)
				if err != nil {
					t.Fatal(err)
				}
				_, character, err := s.SelectedAccount(ctx)
				if err != nil {
					t.Fatal(err)
				}
				var profile map[string]json.RawMessage
				if err := json.Unmarshal([]byte(character.ProgressionJSON), &profile); err != nil {
					t.Fatal(err)
				}
				delete(profile, investment.NativeValuesProgressionKey)
				profile["grimoire_score"] = json.RawMessage(`0`)
				profile["native_history"] = json.RawMessage(`[]`)
				profile["earned_receipt"] = json.RawMessage(`{"claimed":true,"amount":0}`)
				if version == "unversioned" {
					delete(profile, "inventory_state_version")
					makeGameStoreUnversioned(t, s)
				} else {
					// Version6 already materialized the inventory. Missing baseline repair
					// must not recreate a later dismantled possession.
					var key string
					if err := s.db.QueryRow(`SELECT runtime_key_hex FROM items WHERE container='backpack' ORDER BY runtime_key_hex LIMIT 1`).Scan(&key); err != nil {
						t.Fatal(err)
					}
					if _, err := s.db.Exec(`DELETE FROM items WHERE runtime_key_hex=?`, key); err != nil {
						t.Fatal(err)
					}
					rewindDemoBaselineMigration(t, s)
					profile["large_custom_value"] = json.RawMessage(`18446744073709551615`)
				}
				encoded, err := json.Marshal(profile)
				if err != nil {
					t.Fatal(err)
				}
				execDemoFixture(t, s, `UPDATE characters SET progression_json=? WHERE id=?`, string(encoded), character.ID)
				execDemoFixture(t, s, `DELETE FROM account_history`)
				execDemoFixture(t, s, `DELETE FROM account_offers`)
				execDemoFixture(t, s, `INSERT INTO quest_reward_claims(character_id,step_hash,runtime_key_hex,receipt_json) VALUES(?,17,'earned-key','{"awarded":true}')`, character.ID)
				items, err := s.ListItems(ctx)
				if err != nil {
					t.Fatal(err)
				}
				s.Close()
				s, err = openBackendStore(t, ctx, path, "none")
				if err != nil {
					t.Fatal(err)
				}
				defer s.Close()
				upgraded, err := s.Character(ctx, character.ID)
				if err != nil {
					t.Fatal(err)
				}
				got, err := investment.CharacterNativeValues(upgraded.ProgressionJSON)
				if err != nil || !reflect.DeepEqual(got, investment.DemoNativeValues(seed == "guardian-intro")) {
					t.Fatal("missing character baseline", err)
				}
				var after map[string]json.RawMessage
				if err := json.Unmarshal([]byte(upgraded.ProgressionJSON), &after); err != nil {
					t.Fatal(err)
				}
				for key, value := range profile {
					// The old inventory migration may reorder object properties.
					// Compare JSON values while preserving exact large integers.
					var expected, actual any
					for _, entry := range []struct {
						raw    json.RawMessage
						target *any
					}{{value, &expected}, {after[key], &actual}} {
						decoder := json.NewDecoder(bytes.NewReader(entry.raw))
						decoder.UseNumber()
						if err := decoder.Decode(entry.target); err != nil {
							t.Fatal(err)
						}
					}
					if !reflect.DeepEqual(expected, actual) {
						t.Fatalf("changed owned profile field %s: %s -> %s", key, value, after[key])
					}
				}
				for table, want := range map[string][]byte{"account_history": investment.DemoAccountHistory(seed == "guardian-intro"), "account_offers": investment.DemoAccountOffers(seed == "guardian-intro")} {
					var raw string
					if err := s.db.QueryRow(`SELECT state_hex FROM ` + table + ` WHERE account_id='local-account'`).Scan(&raw); err != nil || raw != hex.EncodeToString(want) {
						t.Fatal("missing account baseline", table, err)
					}
				}
				if afterItems, err := s.ListItems(ctx); err != nil || !reflect.DeepEqual(items, afterItems) {
					t.Fatal("baseline migration changed possessions", err)
				}
				var receipt string
				if err := s.db.QueryRow(`SELECT receipt_json FROM quest_reward_claims WHERE character_id=? AND step_hash=17`, character.ID).Scan(&receipt); err != nil || receipt != `{"awarded":true}` {
					t.Fatal("lost earned receipt", receipt, err)
				}
				var applied string
				if err := s.db.QueryRow(`SELECT applied_at FROM schema_migrations WHERE name=?`, demoBaselineMigrationName).Scan(&applied); err != nil {
					t.Fatal(err)
				}
				// A deliberate later removal must remain missing after baseline migration. Open is
				// not an automatic seed repair operation, even when a seed is requested.
				execDemoFixture(t, s, `UPDATE characters SET progression_json=? WHERE id=?`, string(encoded), character.ID)
				execDemoFixture(t, s, `DELETE FROM account_history`)
				execDemoFixture(t, s, `DELETE FROM account_offers`)
				reopened, err := openBackendStore(t, ctx, path, seed)
				if err != nil {
					t.Fatal(err)
				}
				defer reopened.Close()
				again, err := reopened.Character(ctx, character.ID)
				if err != nil || again.ProgressionJSON != string(encoded) {
					t.Fatal("reopen reseeded character", err)
				}
				for _, table := range []string{"account_history", "account_offers"} {
					var count int
					if err := reopened.db.QueryRow(`SELECT count(*) FROM ` + table).Scan(&count); err != nil || count != 0 {
						t.Fatal("reopen reseeded account", table, err)
					}
				}
				var stamp string
				if err := reopened.db.QueryRow(`SELECT applied_at FROM schema_migrations WHERE name=?`, demoBaselineMigrationName).Scan(&stamp); err != nil || stamp != applied {
					t.Fatal("migration ran again", err)
				}
			})
		}
	}
}

func TestLegacyDemoBaselinePreservesExplicitValues(t *testing.T) {
	values := map[string]string{"null": `null`, "empty": `[]`, "invalid_scalar": `0`, "custom": `[17,-9]`, "zero_array": "[" + strings.Repeat("0,", investment.NativeValueEntryCount-1) + "0]"}
	for name, value := range values {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "values.sqlite")
			s, err := openBackendStore(t, ctx, path, "tower-solo-gold")
			if err != nil {
				t.Fatal(err)
			}
			raw := `{"inventory_state_version":1,"native_values":` + value + `,"native_history":[],"grimoire_score":0}`
			execDemoFixture(t, s, `UPDATE characters SET progression_json=?`, raw)
			history, offers := strings.Repeat("00", investment.AccountHistoryEntryCount), strings.Repeat("03", investment.AccountOfferEntryCount)
			execDemoFixture(t, s, `UPDATE account_history SET state_hex=?`, history)
			execDemoFixture(t, s, `UPDATE account_offers SET state_hex=?`, offers)
			rewindDemoBaselineMigration(t, s)
			s.Close()
			s, err = openBackendStore(t, ctx, path, "none")
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			c, err := s.Character(ctx, "titan-light8")
			if err != nil || c.ProgressionJSON != raw {
				t.Fatal("present native values were rewritten", c.ProgressionJSON, err)
			}
			for table, expected := range map[string]string{"account_history": history, "account_offers": offers} {
				var got string
				if err := s.db.QueryRow(`SELECT state_hex FROM ` + table).Scan(&got); err != nil || got != expected {
					t.Fatal("present account baseline changed", table, err)
				}
			}
		})
	}
}

func TestLegacyDemoBaselineRespectsProvenanceAndAccountScope(t *testing.T) {
	for _, mode := range []string{"new_character", "imported_character", "unmarked", "stale_marker_created", "character_import_receipt", "account_import_receipt", "two_demos", "mixed_account", "null_profile", "ambiguous_intro"} {
		t.Run(mode, func(t *testing.T) {
			ctx := context.Background()
			path := filepath.Join(t.TempDir(), "scope.sqlite")
			s, err := openBackendStore(t, ctx, path, "tower-solo-gold")
			if err != nil {
				t.Fatal(err)
			}
			execDemoFixture(t, s, `UPDATE characters SET progression_json='{"inventory_state_version":1}'`)
			execDemoFixture(t, s, `DELETE FROM account_history`)
			execDemoFixture(t, s, `DELETE FROM account_offers`)
			rewindDemoBaselineMigration(t, s)
			switch mode {
			case "new_character", "imported_character", "unmarked":
				execDemoFixture(t, s, `UPDATE characters SET appearance_json=?`, `{"source":"`+mode+`"}`)
			case "stale_marker_created":
				execDemoFixture(t, s, `UPDATE characters SET progression_json='{"created_by":"bap-0x01f5"}'`)
			case "character_import_receipt":
				execDemoFixture(t, s, `INSERT INTO bungie_imports(membership_type,membership_id,source_character_id,account_id,character_id,snapshot_json,result_json,created_at) VALUES(1,'membership','source','local-account','deleted-character','{}','{}','old')`)
			case "account_import_receipt":
				execDemoFixture(t, s, `INSERT INTO bungie_account_imports(membership_type,membership_id,account_id) VALUES(1,'membership','local-account')`)
			case "two_demos", "mixed_account":
				appearance := `{"source":"titan-light8"}`
				if mode == "mixed_account" {
					appearance = `{"source":"bungie-import"}`
				}
				execDemoFixture(t, s, `INSERT INTO characters(id,account_id,runtime_key_hex,class,appearance_json,progression_json,created_at,updated_at) VALUES('second','local-account','200000000000abcd','titan',?,'{"guardian_intro":true,"inventory_state_version":1}','old','old')`, appearance)
			case "null_profile":
				execDemoFixture(t, s, `UPDATE characters SET progression_json='null'`)
			case "ambiguous_intro":
				execDemoFixture(t, s, `UPDATE characters SET progression_json='{"guardian_intro":null}'`)
			}
			before, err := s.Character(ctx, "titan-light8")
			if err != nil {
				t.Fatal(err)
			}
			s.Close()
			s, err = openBackendStore(t, ctx, path, "none")
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			after, err := s.Character(ctx, "titan-light8")
			if err != nil {
				t.Fatal(err)
			}
			if mode == "two_demos" || mode == "mixed_account" {
				values, err := investment.CharacterNativeValues(after.ProgressionJSON)
				if err != nil || !reflect.DeepEqual(values, investment.DemoNativeValues(false)) {
					t.Fatal("lost unambiguous character baseline", err)
				}
			} else if after.ProgressionJSON != before.ProgressionJSON {
				t.Fatal("non-demo or ambiguous profile changed")
			}
			for _, table := range []string{"account_history", "account_offers"} {
				var count int
				if err := s.db.QueryRow(`SELECT count(*) FROM ` + table).Scan(&count); err != nil || count != 0 {
					t.Fatal("ambiguous/non-demo account acquired baseline", mode, table, err)
				}
			}
		})
	}
}

const demoBaselineMigrationName = "missing-legacy-demo-baselines"

func rewindDemoBaselineMigration(t *testing.T, store *Store) {
	t.Helper()
	var version int
	if err := store.db.QueryRow(`SELECT version FROM schema_migrations WHERE name=?`, demoBaselineMigrationName).Scan(&version); err != nil {
		t.Fatal(err)
	}
	execDemoFixture(t, store, `DELETE FROM schema_migrations WHERE version>=?`, version)
}

func execDemoFixture(t *testing.T, store *Store, query string, args ...any) {
	t.Helper()
	if _, err := store.db.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}
