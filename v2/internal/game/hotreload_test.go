package game_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestScriptLoaderDiskOverlayAndFallback(t *testing.T) {
	t.Cleanup(func() {
		if err := game.SetScriptsDir(""); err != nil {
			t.Fatalf("reset scripts dir: %v", err)
		}
	})

	dir := t.TempDir()
	// Reject invalid overlay paths before configuring a valid one.
	if err := game.SetScriptsDir(filepath.Join(dir, "does-not-exist")); err == nil {
		t.Fatal("expected error for missing scripts dir")
	}
	notADir := filepath.Join(dir, "file.js")
	if err := os.WriteFile(notADir, []byte("// file"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := game.SetScriptsDir(notADir); err == nil {
		t.Fatal("expected error for file passed as scripts dir")
	}

	// Capture embedded baselines before enabling overlay.
	embeddedWarmind, err := game.LoadScript("warmind.js")
	if err != nil {
		t.Fatalf("load embedded warmind.js: %v", err)
	}
	embeddedCommon, err := game.LoadScript("mission_common.js")
	if err != nil {
		t.Fatalf("load embedded mission_common.js: %v", err)
	}
	embeddedShield, err := game.LoadScript("shield_brothers.js")
	if err != nil {
		t.Fatalf("load embedded shield_brothers.js: %v", err)
	}

	if err := game.SetScriptsDir(dir); err != nil {
		t.Fatalf("SetScriptsDir: %v", err)
	}
	if got := game.ScriptsDir(); got != dir {
		// On macOS, TempDir may live under /var -> /private/var symlink, so compare resolved paths.
		wantAbs, _ := filepath.Abs(dir)
		if got != wantAbs {
			t.Fatalf("ScriptsDir()=%q, want %q", got, wantAbs)
		}
	}

	// Path traversal and invalid filenames must be rejected.
	for _, bad := range []string{"", ".", "..", "../secret.js", "sub/restoration.js", `sub\restoration.js`, "/etc/passwd", "a..b.js", "foo\x00.js"} {
		if _, err := game.LoadScript(bad); err == nil {
			t.Fatalf("LoadScript(%q) succeeded, expected rejection", bad)
		}
	}

	// Override mission_common.js, restoration.js, shield_brothers.js, and crotas_end_council.js.
	const (
		commonMarker  = "// OVERLAY_COMMON_MARKER"
		restoreMarker = "// OVERLAY_RESTORATION_MARKER"
		shieldMarker  = "// OVERLAY_SHIELD_MARKER"
		crotaMarker   = "// OVERLAY_CROTA_COUNCIL_MARKER"
	)
	if err := os.WriteFile(filepath.Join(dir, "mission_common.js"), []byte(commonMarker+"\n"+embeddedCommon), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "restoration.js"), []byte(restoreMarker+"\n(function(ctx){})"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "shield_brothers.js"), []byte(shieldMarker+"\n"+embeddedShield), 0o644); err != nil {
		t.Fatal(err)
	}
	embeddedCouncil, err := game.LoadScript("crotas_end_council.js")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "crotas_end_council.js"), []byte(crotaMarker+"\n"+embeddedCouncil), 0o644); err != nil {
		t.Fatal(err)
	}

	// Overridden files load from disk.
	gotRestore, err := game.LoadScript("restoration.js")
	if err != nil || !strings.Contains(gotRestore, restoreMarker) {
		t.Fatalf("LoadScript(restoration.js) did not pick up overlay: err=%v", err)
	}
	if src := game.RestorationDefinition().Source; !strings.Contains(src, restoreMarker) || !strings.Contains(src, commonMarker) {
		t.Fatal("RestorationDefinition().Source missing overlay restoration.js or mission_common.js")
	}
	if src := game.ShieldBrothersDefinition().Source; !strings.Contains(src, shieldMarker) || !strings.Contains(src, commonMarker) {
		t.Fatal("ShieldBrothersDefinition().Source missing overlay shield_brothers.js or mission_common.js")
	}
	if src := game.CrotasEndDefinition(false).Source; !strings.Contains(src, crotaMarker) || !strings.Contains(src, commonMarker) {
		t.Fatal("CrotasEndDefinition().Source missing overlay crotas_end_council.js or mission_common.js")
	}
	if def, ok := game.BuiltinDefinition("dark-within"); !ok || !strings.Contains(def.Source, commonMarker) {
		t.Fatal("BuiltinDefinition(dark-within) missing overlay mission_common.js")
	}

	// Untouched script falls back to embedded content, while still picking up overlaid mission_common.js.
	gotWarmind, err := game.LoadScript("warmind.js")
	if err != nil || gotWarmind != embeddedWarmind {
		t.Fatalf("LoadScript(warmind.js) did not fall back to embedded: err=%v", err)
	}
	warmindDef := game.WarmindDefinition()
	if !strings.Contains(warmindDef.Source, embeddedWarmind) || !strings.Contains(warmindDef.Source, commonMarker) {
		t.Fatal("WarmindDefinition() did not combine embedded warmind.js with overlay mission_common.js")
	}

	// Restoring embedded-only mode drops overlay markers.
	if err := game.SetScriptsDir(""); err != nil {
		t.Fatal(err)
	}
	if game.ScriptsDir() != "" {
		t.Fatalf("expected empty ScriptsDir(), got %q", game.ScriptsDir())
	}
	if src := game.RestorationDefinition().Source; strings.Contains(src, restoreMarker) || strings.Contains(src, commonMarker) {
		t.Fatal("RestorationDefinition() retained overlay content after SetScriptsDir(\"\")")
	}
}

func TestScriptRequireModulesAndCycles(t *testing.T) {
	t.Cleanup(func() {
		_ = game.SetScriptsDir("")
	})
	dir := t.TempDir()
	if err := game.SetScriptsDir(dir); err != nil {
		t.Fatal(err)
	}

	writeMod := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	writeMod("math_helper.js", `exports.addTen = function(n) { return n + 10; };`)
	writeMod("policy_helper.js", `
		var m = require("math_helper");
		module.exports = { label: "v1", compute: function(n) { return m.addTen(n); } };
	`)
	writeMod("return_helper.js", `return { kind: "returned" };`)
	writeMod("cached_counter.js", `
		var loads = 0;
		loads++;
		module.exports = { loads: loads, token: {} };
	`)

	def := game.Definition{
		Activity: "require-test",
		Source: `(function(ctx) {
			var policy = ctx.require("policy_helper");
			var ret = ctx.require("return_helper.js");
			var c1 = ctx.require("cached_counter");
			var c2 = ctx.require("cached_counter.js");
			ctx.on("run", function(event) {
				ctx.state.label = policy.label;
				ctx.state.value = policy.compute(event.n);
				ctx.state.kind = ret.kind;
				ctx.state.sameCache = (c1.token === c2.token);
			});
		})`,
	}

	ctx := context.Background()
	inst, err := game.OpenDefinition(ctx, "req-1", "owner", def, nil)
	if err != nil {
		t.Fatalf("OpenDefinition with require: %v", err)
	}
	if err := inst.Dispatch(ctx, game.Event{ID: "e1", Type: "run", Data: map[string]any{"n": 7}}); err != nil {
		t.Fatal(err)
	}
	st := inst.Snapshot().State
	if st["label"] != "v1" || st["value"] != float64(17) || st["kind"] != "returned" || st["sameCache"] != true {
		t.Fatalf("unexpected require state: %+v", st)
	}

	// Editing a required helper on disk and reloading picks up the new module code.
	writeMod("policy_helper.js", `
		var m = require("math_helper");
		module.exports = { label: "v2", compute: function(n) { return m.addTen(n) * 2; } };
	`)
	if err := inst.ReloadDefinition(ctx, def); err != nil {
		t.Fatalf("ReloadDefinition after helper edit: %v", err)
	}
	if err := inst.Dispatch(ctx, game.Event{ID: "e2", Type: "run", Data: map[string]any{"n": 7}}); err != nil {
		t.Fatal(err)
	}
	st = inst.Snapshot().State
	if st["label"] != "v2" || st["value"] != float64(34) {
		t.Fatalf("expected updated helper output after reload, got %+v", st)
	}

	// Mutual cycle must be rejected.
	writeMod("cycle_a.js", `module.exports = require("cycle_b");`)
	writeMod("cycle_b.js", `module.exports = require("cycle_a");`)
	_, err = game.OpenDefinition(ctx, "req-cycle", "owner", game.Definition{
		Activity: "require-test",
		Source:   `(function(ctx) { ctx.require("cycle_a"); })`,
	}, nil)
	if err == nil || !strings.Contains(err.Error(), "cyclic require") {
		t.Fatalf("expected cyclic require error, got %v", err)
	}

	// Self-cycle must be rejected.
	writeMod("self_cycle.js", `module.exports = ctx.require("self_cycle.js");`)
	_, err = game.OpenDefinition(ctx, "req-self-cycle", "owner", game.Definition{
		Activity: "require-test",
		Source:   `(function(ctx) { ctx.require("self_cycle"); })`,
	}, nil)
	if err == nil || !strings.Contains(err.Error(), "cyclic require") {
		t.Fatalf("expected self cyclic require error, got %v", err)
	}

	// Path traversal via ctx.require must be rejected.
	_, err = game.OpenDefinition(ctx, "req-traversal", "owner", game.Definition{
		Activity: "require-test",
		Source:   `(function(ctx) { ctx.require("../outside.js"); })`,
	}, nil)
	if err == nil {
		t.Fatal("expected traversal require to fail")
	}

	// Infinite loop inside a required module must be bounded and cannot be caught by JS try/catch.
	writeMod("loop_mod.js", `while (true) {}`)
	_, err = game.OpenDefinition(ctx, "req-loop", "owner", game.Definition{
		Activity: "require-test",
		Source:   `(function(ctx) { try { ctx.require("loop_mod.js"); } catch (e) {} })`,
	}, nil)
	if err == nil {
		t.Fatal("expected infinite loop in required module to time out")
	}
}

func TestReloadDefinitionLiveStateMigration(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "migrate.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	defV0 := game.Definition{
		Activity:     "hot-mission",
		ActivityHash: 0x12345678,
		Source: `(function(ctx) {
			ctx.on("kill", function(e) {
				ctx.state.phase = "combat";
				ctx.state.kills = (ctx.state.kills || 0) + (e.count || 1);
				if (ctx.state.kills === 3) {
					ctx.emit("objective.activate", {id: "stage_1"});
				}
			});
		})`,
		Commands: []game.CommandCapability{
			{Type: "objective.activate", Names: []string{"stage_1"}},
		},
	}

	inst, err := game.OpenDefinition(ctx, "live-mig", "guardian", defV0, store)
	if err != nil {
		t.Fatal(err)
	}
	if inst.Snapshot().StateVersion != 0 {
		t.Fatalf("expected v0 initial StateVersion, got %d", inst.Snapshot().StateVersion)
	}
	if err := inst.Dispatch(ctx, game.Event{ID: "k1", Type: "kill", Data: map[string]any{"count": 3}}); err != nil {
		t.Fatal(err)
	}
	before := inst.Snapshot()
	if before.State["kills"] != float64(3) || len(before.Pending) != 1 {
		t.Fatalf("unexpected pre-migration snapshot: %+v", before)
	}

	// Upgrade live instance from v0 -> v1 (in-place mutation) -> v2 (replacement object),
	// adding a new capability stage_2 while preserving stage_1 for the pending command.
	defV2 := game.Definition{
		Activity:     "hot-mission",
		ActivityHash: 0x12345678,
		Source: `(function(ctx) {
			ctx.version(2);
			ctx.migrate(0, function(state) {
				state.score = (state.kills || 0) * 100;
				delete state.kills;
			});
			ctx.migrate(1, function(state) {
				return {
					phase: state.phase,
					totalScore: state.score + 50,
					migrated: true
				};
			});
			ctx.on("kill", function(e) {
				ctx.state.totalScore = (ctx.state.totalScore || 0) + (e.count || 1) * 100;
				ctx.emit("objective.activate", {id: "stage_2"});
			});
		})`,
		Commands: []game.CommandCapability{
			{Type: "objective.activate", Names: []string{"stage_1", "stage_2"}},
		},
	}

	if err := inst.ReloadDefinition(ctx, defV2); err != nil {
		t.Fatalf("ReloadDefinition v0->v2: %v", err)
	}

	after := inst.Snapshot()
	if after.StateVersion != 2 {
		t.Fatalf("StateVersion=%d, want 2", after.StateVersion)
	}
	if after.Revision != before.Revision+1 {
		t.Fatalf("Revision=%d, want %d", after.Revision, before.Revision+1)
	}
	if after.ScriptHash == before.ScriptHash || after.DefinitionHash == before.DefinitionHash {
		t.Fatalf("hashes did not update: before=%+v after=%+v", before, after)
	}
	if _, hasOld := after.State["kills"]; hasOld {
		t.Fatalf("v0 field kills survived migration: %+v", after.State)
	}
	if after.State["totalScore"] != float64(350) || after.State["migrated"] != true || after.State["phase"] != "combat" {
		t.Fatalf("unexpected migrated state: %+v", after.State)
	}
	if !reflect.DeepEqual(after.Pending, before.Pending) {
		t.Fatalf("pending commands altered during reload: %+v", after.Pending)
	}
	if err := inst.Authorizes(game.Command{Type: "objective.activate", Objective: "stage_2"}); err != nil {
		t.Fatalf("Authorizes did not reflect new capability: %v", err)
	}

	// Verify persisted snapshot matches in-memory state.
	raw, err := store.LoadGameState(ctx, "live-mig")
	if err != nil {
		t.Fatal(err)
	}
	var persisted game.Snapshot
	if err := json.Unmarshal(raw, &persisted); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(persisted, after) {
		t.Fatalf("persisted snapshot differs from memory:\npersisted=%+v\nmemory=%+v", persisted, after)
	}

	// Old event ID remains deduplicated after reload.
	if err := inst.Dispatch(ctx, game.Event{ID: "k1", Type: "kill", Data: map[string]any{"count": 1}}); err != nil {
		t.Fatal(err)
	}
	if inst.Snapshot().Revision != after.Revision {
		t.Fatal("pre-reload event was re-processed")
	}

	// New event uses v2 logic and migrated state + newly authorized command.
	if err := inst.Dispatch(ctx, game.Event{ID: "k2", Type: "kill", Data: map[string]any{"count": 2}}); err != nil {
		t.Fatal(err)
	}
	final := inst.Snapshot()
	if final.State["totalScore"] != float64(550) {
		t.Fatalf("expected totalScore=550 after v2 dispatch, got %+v", final.State)
	}
	if len(final.Pending) != 2 || final.Pending[1].Objective != "stage_2" {
		t.Fatalf("expected stage_2 command emitted, got %+v", final.Pending)
	}
}

type failingCommitStore struct {
	inner      game.Store
	failCommit error
}

func (s *failingCommitStore) LoadGameState(ctx context.Context, id string) ([]byte, error) {
	return s.inner.LoadGameState(ctx, id)
}

func (s *failingCommitStore) CommitGameState(ctx context.Context, id string, rev uint64, state, event []byte, processedIDs ...string) error {
	if s.failCommit != nil {
		return s.failCommit
	}
	return s.inner.CommitGameState(ctx, id, rev, state, event, processedIDs...)
}

func (s *failingCommitStore) GameEventSeen(ctx context.Context, id, eventID string, rev uint64) (bool, error) {
	return s.inner.GameEventSeen(ctx, id, eventID, rev)
}

func TestReloadDefinitionFailureLeavesLiveAndStoredStateUntouched(t *testing.T) {
	ctx := context.Background()
	rawStore, err := db.Open(ctx, filepath.Join(t.TempDir(), "atomic.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer rawStore.Close()
	store := &failingCommitStore{inner: rawStore}

	defV1 := game.Definition{
		Activity:     "atomic-mission",
		ActivityHash: 0xabcdef01,
		Source: `(function(ctx) {
			ctx.version(1);
			ctx.on("tick", function(e) {
				ctx.state.ticks = (ctx.state.ticks || 0) + 1;
				if (e && e.emitNetwork) {
					ctx.emit("objective.activate", {id: "network"});
				}
			});
		})`,
		Commands: []game.CommandCapability{
			{Type: "objective.activate", Names: []string{"network", "array"}},
		},
	}

	inst, err := game.OpenDefinition(ctx, "atomic-1", "guardian", defV1, store)
	if err != nil {
		t.Fatal(err)
	}
	if inst.Snapshot().StateVersion != 1 {
		t.Fatalf("brand-new v1 instance should have StateVersion=1, got %d", inst.Snapshot().StateVersion)
	}
	if err := inst.Dispatch(ctx, game.Event{ID: "t1", Type: "tick", Data: map[string]any{"emitNetwork": true}}); err != nil {
		t.Fatal(err)
	}
	before := inst.Snapshot()
	beforeBytes, err := rawStore.LoadGameState(ctx, "atomic-1")
	if err != nil {
		t.Fatal(err)
	}

	badCases := []struct {
		name string
		def  game.Definition
	}{
		{
			name: "activity mismatch",
			def: game.Definition{
				Activity: "other-mission", ActivityHash: defV1.ActivityHash,
				Source: defV1.Source, Commands: defV1.Commands,
			},
		},
		{
			name: "activity hash mismatch",
			def: game.Definition{
				Activity: defV1.Activity, ActivityHash: 0x99999999,
				Source: defV1.Source, Commands: defV1.Commands,
			},
		},
		{
			name: "syntax error",
			def: game.Definition{
				Activity: defV1.Activity, ActivityHash: defV1.ActivityHash,
				Source: `(function(ctx) { invalid javascript !!!`, Commands: defV1.Commands,
			},
		},
		{
			name: "bind timeout",
			def: game.Definition{
				Activity: defV1.Activity, ActivityHash: defV1.ActivityHash,
				Source: `(function(ctx) { while(true){} })`, Commands: defV1.Commands,
			},
		},
		{
			name: "missing intermediate migration",
			def: game.Definition{
				Activity: defV1.Activity, ActivityHash: defV1.ActivityHash,
				Source: `(function(ctx) {
					ctx.version(3);
					ctx.migrate(1, function(s) { s.v2 = true; });
				})`,
				Commands: defV1.Commands,
			},
		},
		{
			name: "throwing migration",
			def: game.Definition{
				Activity: defV1.Activity, ActivityHash: defV1.ActivityHash,
				Source: `(function(ctx) {
					ctx.version(2);
					ctx.migrate(1, function(s) { s.corrupt = true; throw new Error("boom"); });
				})`,
				Commands: defV1.Commands,
			},
		},
		{
			name: "migration timeout",
			def: game.Definition{
				Activity: defV1.Activity, ActivityHash: defV1.ActivityHash,
				Source: `(function(ctx) {
					ctx.version(2);
					ctx.migrate(1, function(s) { while(true){} });
				})`,
				Commands: defV1.Commands,
			},
		},
		{
			name: "migration returns null",
			def: game.Definition{
				Activity: defV1.Activity, ActivityHash: defV1.ActivityHash,
				Source: `(function(ctx) {
					ctx.version(2);
					ctx.migrate(1, function() { return null; });
				})`,
				Commands: defV1.Commands,
			},
		},
		{
			name: "migration tries to emit command",
			def: game.Definition{
				Activity: defV1.Activity, ActivityHash: defV1.ActivityHash,
				Source: `(function(ctx) {
					ctx.version(2);
					ctx.migrate(1, function(s) { ctx.emit("objective.activate", {id: "array"}); return s; });
				})`,
				Commands: defV1.Commands,
			},
		},
		{
			name: "state version downgrade",
			def: game.Definition{
				Activity: defV1.Activity, ActivityHash: defV1.ActivityHash,
				Source:   `(function(ctx) { ctx.version(0); })`,
				Commands: defV1.Commands,
			},
		},
		{
			name: "pending command incompatible with new capabilities",
			def: game.Definition{
				Activity: defV1.Activity, ActivityHash: defV1.ActivityHash,
				Source:   defV1.Source,
				Commands: []game.CommandCapability{{Type: "objective.activate", Names: []string{"array"}}},
			},
		},
	}

	for _, tc := range badCases {
		t.Run(tc.name, func(t *testing.T) {
			if err := inst.ReloadDefinition(ctx, tc.def); err == nil {
				t.Fatalf("expected ReloadDefinition(%s) to fail", tc.name)
			}
			if got := inst.Snapshot(); !reflect.DeepEqual(got, before) {
				t.Fatalf("in-memory snapshot changed after failed reload (%s):\ngot=%+v\nwant=%+v", tc.name, got, before)
			}
			gotBytes, err := rawStore.LoadGameState(ctx, "atomic-1")
			if err != nil {
				t.Fatal(err)
			}
			if string(gotBytes) != string(beforeBytes) {
				t.Fatalf("persisted store modified after failed reload (%s)", tc.name)
			}
		})
	}

	// Store commit failure during an otherwise valid v1 -> v2 reload must leave live VM untouched.
	defV2 := game.Definition{
		Activity:     defV1.Activity,
		ActivityHash: defV1.ActivityHash,
		Source: `(function(ctx) {
			ctx.version(2);
			ctx.migrate(1, function(s) { s.ticks = s.ticks * 10; });
			ctx.on("tick", function() { ctx.state.ticks += 100; });
		})`,
		Commands: defV1.Commands,
	}
	store.failCommit = errors.New("disk full")
	if err := inst.ReloadDefinition(ctx, defV2); err == nil {
		t.Fatal("expected ReloadDefinition to fail on store commit error")
	}
	store.failCommit = nil
	if got := inst.Snapshot(); !reflect.DeepEqual(got, before) {
		t.Fatalf("in-memory snapshot changed after commit failure: %+v", got)
	}

	// Live VM must still be running the original v1 handler (+1, not +100).
	if err := inst.Dispatch(ctx, game.Event{ID: "t2", Type: "tick"}); err != nil {
		t.Fatalf("dispatch after failed reloads: %v", err)
	}
	if got := inst.Snapshot(); got.StateVersion != 1 || got.State["ticks"] != float64(2) {
		t.Fatalf("live VM was corrupted after failed reloads: %+v", got)
	}
}

func TestOpenDefinitionAutoMigratesPersistedSnapshot(t *testing.T) {
	ctx := context.Background()
	store, err := db.Open(ctx, filepath.Join(t.TempDir(), "reopen-mig.sqlite"), "none")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	defV0 := game.Definition{
		Activity: "reopen-mission",
		Source: `(function(ctx) {
			ctx.on("progress", function(e) {
				ctx.state.phase = "active";
				ctx.state.wave = e.wave;
			});
		})`,
	}

	inst, err := game.OpenDefinition(ctx, "reopen-1", "guardian", defV0, store)
	if err != nil {
		t.Fatal(err)
	}
	if err := inst.Dispatch(ctx, game.Event{ID: "p1", Type: "progress", Data: map[string]any{"wave": 2}}); err != nil {
		t.Fatal(err)
	}
	v0Snap := inst.Snapshot()
	if v0Snap.StateVersion != 0 || v0Snap.State["wave"] != float64(2) {
		t.Fatalf("unexpected v0 snapshot: %+v", v0Snap)
	}

	// Reopen persisted v0 snapshot with a v2 script -> auto-migrates and persists!
	defV2 := game.Definition{
		Activity: "reopen-mission",
		Source: `(function(ctx) {
			ctx.version(2);
			ctx.migrate(0, function(s) {
				s.waveIndex = (s.wave || 0) - 1;
				delete s.wave;
			});
			ctx.migrate(1, function(s) {
				s.encounter = "wave-" + s.waveIndex;
				return s;
			});
			ctx.on("progress", function(e) {
				ctx.state.waveIndex = e.waveIndex;
				ctx.state.encounter = "wave-" + e.waveIndex;
			});
		})`,
	}

	reopened, err := game.OpenDefinition(ctx, "reopen-1", "guardian", defV2, store)
	if err != nil {
		t.Fatalf("OpenDefinition auto-migrate v0->v2: %v", err)
	}
	v2Snap := reopened.Snapshot()
	if v2Snap.StateVersion != 2 || v2Snap.Revision != v0Snap.Revision+1 {
		t.Fatalf("unexpected v2 snapshot metadata: %+v", v2Snap)
	}
	if v2Snap.State["waveIndex"] != float64(1) || v2Snap.State["encounter"] != "wave-1" {
		t.Fatalf("unexpected auto-migrated state: %+v", v2Snap.State)
	}
	if _, hasOld := v2Snap.State["wave"]; hasOld {
		t.Fatalf("old v0 field wave remained: %+v", v2Snap.State)
	}

	// Reopening again with the same v2 script must be a no-op (no extra revision bump).
	reopenedAgain, err := game.OpenDefinition(ctx, "reopen-1", "guardian", defV2, store)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(reopenedAgain.Snapshot(), v2Snap) {
		t.Fatalf("idempotent reopen changed snapshot: %+v", reopenedAgain.Snapshot())
	}

	// Reopening persisted v2 snapshot with a v1 script must refuse downgrade.
	defV1 := game.Definition{
		Activity: "reopen-mission",
		Source:   `(function(ctx) { ctx.version(1); })`,
	}
	if _, err := game.OpenDefinition(ctx, "reopen-1", "guardian", defV1, store); err == nil {
		t.Fatal("expected downgrade on reopen to be rejected")
	}

	// Brand-new instance opened directly with v2 script should NOT run v0->v2 migrations.
	defV2NoMig := game.Definition{
		Activity: "reopen-mission",
		Source: `(function(ctx) {
			ctx.version(2);
			ctx.migrate(0, function() { throw new Error("must not run on fresh instance"); });
			ctx.migrate(1, function() { throw new Error("must not run on fresh instance"); });
		})`,
	}
	fresh, err := game.OpenDefinition(ctx, "reopen-fresh", "guardian", defV2NoMig, store)
	if err != nil {
		t.Fatalf("fresh v2 instance unexpectedly ran migrations: %v", err)
	}
	if fresh.Snapshot().StateVersion != 2 {
		t.Fatalf("fresh v2 instance StateVersion=%d, want 2", fresh.Snapshot().StateVersion)
	}
}

func TestDispatchJSONParseIsolationAndLineSeparators(t *testing.T) {
	ctx := context.Background()
	def := game.Definition{
		Activity: "json-parse-test",
		Source: `(function(ctx) {
			ctx.on("echo", function(event) {
				ctx.state.wasNull = (event === null);
				if (event) {
					ctx.state.text = event.text;
					if (event.nested) {
						ctx.state.seenKey = event.nested.k;
						event.nested.k = "mutated-in-js";
					}
				}
			});
		})`,
	}

	inst, err := game.OpenDefinition(ctx, "jp-1", "owner", def, nil)
	if err != nil {
		t.Fatal(err)
	}

	// Nil event data arrives as JS null.
	if err := inst.Dispatch(ctx, game.Event{ID: "e-null", Type: "echo", Data: nil}); err != nil {
		t.Fatal(err)
	}
	if inst.Snapshot().State["wasNull"] != true {
		t.Fatalf("expected nil Data to arrive as null: %+v", inst.Snapshot().State)
	}

	// Empty object arrives as non-null object.
	if err := inst.Dispatch(ctx, game.Event{ID: "e-empty", Type: "echo", Data: map[string]any{}}); err != nil {
		t.Fatal(err)
	}
	if inst.Snapshot().State["wasNull"] != false {
		t.Fatalf("expected empty map Data to arrive as non-null: %+v", inst.Snapshot().State)
	}

	// Line/paragraph separators (\u2028 / \u2029) and Go map isolation.
	special := "line1\u2028line2\u2029end"
	nested := map[string]any{"k": "original"}
	inputData := map[string]any{"text": special, "nested": nested}
	snapBefore := inst.Snapshot()
	if err := inst.Dispatch(ctx, game.Event{ID: "e-sep", Type: "echo", Data: inputData}); err != nil {
		t.Fatalf("dispatch with U+2028/U+2029 failed: %v", err)
	}
	if nested["k"] != "original" {
		t.Fatalf("JS mutated caller Go map: %+v", nested)
	}
	if snapBefore.State["text"] != nil {
		t.Fatalf("JS mutated prior snapshot Go map: %+v", snapBefore.State)
	}
	snapAfter := inst.Snapshot()
	if snapAfter.State["text"] != special || snapAfter.State["seenKey"] != "original" {
		t.Fatalf("unexpected state after U+2028/U+2029 dispatch: %+v", snapAfter.State)
	}
}
