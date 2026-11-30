package bap

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func openTestScriptedActivity(
	t *testing.T,
	ctx context.Context,
	id string,
	selection DirectorSelection,
) *activityInstance {
	t.Helper()
	def, ok := activityDefinitions[selection]
	if !ok {
		t.Fatalf("missing activityDefinition for selection %+v", selection)
	}
	gameDef, ok := def.gameDefinition()
	if !ok {
		t.Fatalf("activity %q has no gameDefinition", def.Kind)
	}
	gameDef.ActivityHash = selection.ActivityHash
	rt, err := game.OpenDefinition(ctx, id, "test-owner", gameDef, nil)
	if err != nil {
		t.Fatalf("OpenDefinition(%s): %v", def.Kind, err)
	}
	if err := rt.Dispatch(ctx, game.Event{ID: "created", Type: "activity.created"}); err != nil {
		t.Fatalf("Dispatch(activity.created): %v", err)
	}
	policyCopy := def
	return &activityInstance{
		id:        id,
		owner:     "test-owner",
		kind:      def.Kind,
		selection: selection,
		policy:    &policyCopy,
		game:      rt,
	}
}

func TestReloadMissionScriptsHotReloadAndMigrate(t *testing.T) {
	ctx := context.Background()
	scriptsDir := t.TempDir()
	if err := game.SetScriptsDir(scriptsDir); err != nil {
		t.Fatalf("SetScriptsDir: %v", err)
	}
	t.Cleanup(func() {
		if err := game.SetScriptsDir(""); err != nil {
			t.Fatalf("reset scripts dir: %v", err)
		}
	})

	scriptPath := filepath.Join(scriptsDir, "dark_within.js")
	v1Script := `(function(ctx) {
		ctx.version(1);
		ctx.on("activity.created", function() {
			ctx.state.phase = "v1_ready";
			ctx.state.counter = 5;
		});
		ctx.on("custom.ping", function() {
			ctx.state.counter = (ctx.state.counter || 0) + 1;
		});
	})`
	if err := os.WriteFile(scriptPath, []byte(v1Script), 0o644); err != nil {
		t.Fatalf("write v1 script: %v", err)
	}

	active := openTestScriptedActivity(t, ctx, "inst-dark-1", darkWithinActivity)
	retired := openTestScriptedActivity(t, ctx, "inst-dark-retired", darkWithinActivity)
	retired.setRetired(true)
	unscripted := &activityInstance{id: "inst-unscripted", kind: "tower"}

	reg := NewRegistry()
	mainSess := &Session{id: "sess-main", role: "main", activity: active}
	activitySess := &Session{id: "sess-act", role: "activity", activity: active}
	retiredSess := &Session{id: "sess-retired", role: "main", activity: retired}
	unscriptedSess := &Session{id: "sess-unscripted", role: "main", activity: unscripted}
	closedSess := &Session{id: "sess-closed", role: "main", activity: active}
	closedSess.closed.Store(true)
	for _, s := range []*Session{mainSess, activitySess, retiredSess, unscriptedSess, closedSess} {
		reg.register(s)
	}

	before := active.game.Snapshot()
	if before.StateVersion != 1 {
		t.Fatalf("initial StateVersion = %d, want 1", before.StateVersion)
	}

	// Unchanged script must report "unchanged" with zero revision bump.
	report, err := reg.ReloadMissionScripts(ctx)
	if err != nil {
		t.Fatalf("ReloadMissionScripts(unchanged): %v", err)
	}
	if report.Checked != 1 || report.Unchanged != 1 || report.Reloaded != 0 || report.Failed != 0 {
		t.Fatalf("unchanged report = %+v, want checked=1 unchanged=1", report)
	}
	if len(report.Results) != 1 || report.Results[0].Status != ScriptReloadStatusUnchanged {
		t.Fatalf("unchanged results = %+v", report.Results)
	}
	if gotRev := active.game.Snapshot().Revision; gotRev != before.Revision {
		t.Fatalf("unchanged reload bumped revision from %d to %d", before.Revision, gotRev)
	}

	// Update script on disk with version bump and state migration.
	v2Script := `(function(ctx) {
		ctx.version(2);
		ctx.migrate(1, function(s) {
			s.migrated = true;
			s.counter = (s.counter || 0) * 10;
			return s;
		});
		ctx.on("activity.created", function() {
			ctx.state.phase = "v2_ready";
			ctx.state.counter = 5;
		});
		ctx.on("custom.ping", function() {
			ctx.state.counter = (ctx.state.counter || 0) + 100;
		});
	})`
	if err := os.WriteFile(scriptPath, []byte(v2Script), 0o644); err != nil {
		t.Fatalf("write v2 script: %v", err)
	}

	report, err = reg.ReloadMissionScripts(ctx)
	if err != nil {
		t.Fatalf("ReloadMissionScripts(v2): %v", err)
	}
	if report.Checked != 1 || report.Reloaded != 1 || report.Unchanged != 0 || report.Failed != 0 {
		t.Fatalf("reloaded report = %+v, want checked=1 reloaded=1", report)
	}
	if len(report.Results) != 1 {
		t.Fatalf("expected 1 result, got %+v", report.Results)
	}
	res := report.Results[0]
	if res.InstanceID != "inst-dark-1" || res.Activity != "dark-within" || res.Status != ScriptReloadStatusReloaded || res.StateVersion != 2 || res.Error != "" {
		t.Fatalf("unexpected reload result: %+v", res)
	}
	if res.ScriptHash == "" || res.ScriptHash == before.ScriptHash {
		t.Fatalf("expected updated ScriptHash, before=%q after=%q", before.ScriptHash, res.ScriptHash)
	}

	after := active.game.Snapshot()
	if after.StateVersion != 2 {
		t.Fatalf("after.StateVersion = %d, want 2", after.StateVersion)
	}
	if after.State["migrated"] != true {
		t.Fatalf("migration did not run: state=%v", after.State)
	}
	if after.State["counter"] != float64(50) {
		t.Fatalf("migrated counter = %v, want 50", after.State["counter"])
	}

	// Verify the new handler executes on the live instance.
	if err := active.game.Dispatch(ctx, game.Event{ID: "ping-1", Type: "custom.ping"}); err != nil {
		t.Fatalf("Dispatch(custom.ping): %v", err)
	}
	if got := active.game.Snapshot().State["counter"]; got != float64(150) {
		t.Fatalf("counter after v2 handler = %v, want 150", got)
	}

	// Verify JSON serialization of report carries expected fields.
	rawJSON, err := json.Marshal(report)
	if err != nil {
		t.Fatalf("marshal report: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(rawJSON, &decoded); err != nil {
		t.Fatalf("unmarshal report: %v", err)
	}
	if decoded["reloaded"] != float64(1) || decoded["checked"] != float64(1) {
		t.Fatalf("unexpected JSON report: %s", string(rawJSON))
	}

	// Subsequent reload without file edits is unchanged with zero revision bump.
	revAfterPing := active.game.Snapshot().Revision
	report2, err := reg.ReloadMissionScripts(ctx)
	if err != nil {
		t.Fatalf("second ReloadMissionScripts: %v", err)
	}
	if report2.Unchanged != 1 || report2.Reloaded != 0 {
		t.Fatalf("second reload report = %+v, want unchanged=1", report2)
	}
	if gotRev := active.game.Snapshot().Revision; gotRev != revAfterPing {
		t.Fatalf("unchanged second reload bumped revision from %d to %d", revAfterPing, gotRev)
	}
}

func TestReloadMissionScriptsSyntaxErrorIsolation(t *testing.T) {
	ctx := context.Background()
	scriptsDir := t.TempDir()
	if err := game.SetScriptsDir(scriptsDir); err != nil {
		t.Fatalf("SetScriptsDir: %v", err)
	}
	t.Cleanup(func() {
		if err := game.SetScriptsDir(""); err != nil {
			t.Fatalf("reset scripts dir: %v", err)
		}
	})

	darkPath := filepath.Join(scriptsDir, "dark_within.js")
	warmindPath := filepath.Join(scriptsDir, "warmind.js")

	darkV1 := `(function(ctx) {
		ctx.version(1);
		ctx.on("activity.created", function() { ctx.state.alive = "dark-v1"; ctx.state.pings = 0; });
		ctx.on("custom.ping", function() { ctx.state.pings = (ctx.state.pings || 0) + 1; });
	})`
	warmindV1 := `(function(ctx) {
		ctx.version(1);
		ctx.on("activity.created", function() { ctx.state.stage = 1; });
	})`
	if err := os.WriteFile(darkPath, []byte(darkV1), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(warmindPath, []byte(warmindV1), 0o644); err != nil {
		t.Fatal(err)
	}

	darkInst := openTestScriptedActivity(t, ctx, "inst-a-dark", darkWithinActivity)
	warmindInst := openTestScriptedActivity(t, ctx, "inst-b-warmind", warmindActivity)

	reg := NewRegistry()
	reg.register(&Session{id: "sess-dark", role: "main", activity: darkInst})
	reg.register(&Session{id: "sess-warmind", role: "main", activity: warmindInst})

	darkBefore := darkInst.game.Snapshot()

	// Break dark_within.js with a syntax error, while updating warmind.js validly.
	if err := os.WriteFile(darkPath, []byte(`(function(ctx) { SYNTAX ERROR {{{`), 0o644); err != nil {
		t.Fatal(err)
	}
	warmindV2 := `(function(ctx) {
		ctx.version(2);
		ctx.migrate(1, function(s) { s.stage = 2; return s; });
		ctx.on("activity.created", function() { ctx.state.stage = 2; });
	})`
	if err := os.WriteFile(warmindPath, []byte(warmindV2), 0o644); err != nil {
		t.Fatal(err)
	}

	report, err := reg.ReloadMissionScripts(ctx)
	if err != nil {
		t.Fatalf("ReloadMissionScripts: %v", err)
	}
	if report.Checked != 2 || report.Failed != 1 || report.Reloaded != 1 || report.Unchanged != 0 {
		t.Fatalf("report = %+v, want checked=2 failed=1 reloaded=1", report)
	}

	byID := make(map[string]ScriptReloadInstanceResult, len(report.Results))
	for _, r := range report.Results {
		byID[r.InstanceID] = r
	}
	if r := byID["inst-a-dark"]; r.Status != ScriptReloadStatusFailed || r.Error == "" {
		t.Fatalf("expected dark-within failure result, got %+v", r)
	}
	if r := byID["inst-b-warmind"]; r.Status != ScriptReloadStatusReloaded || r.StateVersion != 2 {
		t.Fatalf("expected warmind reloaded v2, got %+v", r)
	}

	// Verify dark-within stayed completely intact on its old script and still processes events.
	darkAfter := darkInst.game.Snapshot()
	if darkAfter.ScriptHash != darkBefore.ScriptHash || darkAfter.Revision != darkBefore.Revision {
		t.Fatalf("failed reload mutated dark-within snapshot: before=%+v after=%+v", darkBefore, darkAfter)
	}
	if err := darkInst.game.Dispatch(ctx, game.Event{ID: "still-works", Type: "custom.ping"}); err != nil {
		t.Fatalf("old dark-within handler failed after broken reload: %v", err)
	}
	if got := darkInst.game.Snapshot().State["pings"]; got != float64(1) {
		t.Fatalf("old handler pings = %v, want 1", got)
	}

	// Verify warmind migrated cleanly despite the sibling syntax error.
	if got := warmindInst.game.Snapshot().State["stage"]; got != float64(2) {
		t.Fatalf("warmind stage = %v, want 2", got)
	}
}

func TestReloadMissionScriptsDeduplicatesSharedFireteamGameAndLockOrder(t *testing.T) {
	ctx := context.Background()
	scriptsDir := t.TempDir()
	if err := game.SetScriptsDir(scriptsDir); err != nil {
		t.Fatalf("SetScriptsDir: %v", err)
	}
	t.Cleanup(func() {
		if err := game.SetScriptsDir(""); err != nil {
			t.Fatalf("reset scripts dir: %v", err)
		}
	})

	scriptPath := filepath.Join(scriptsDir, "dark_within.js")
	if err := os.WriteFile(scriptPath, []byte(`(function(ctx){ ctx.version(1); ctx.on("activity.created", function(){ ctx.state.n = 1; }); })`), 0o644); err != nil {
		t.Fatal(err)
	}

	host := openTestScriptedActivity(t, ctx, "inst-shared", darkWithinActivity)
	hostSess := &Session{id: "sess-host", role: "main", activity: host}
	host.initializeMissionGroup(hostSess)

	guest := &activityInstance{
		id:        host.id,
		owner:     "guest-owner",
		kind:      host.kind,
		selection: host.selection,
		policy:    host.policy,
		game:      host.game,
	}
	guest.mu.bind(&host.group.events)
	guest.metaMu.Lock()
	guest.group = host.group
	guest.metaMu.Unlock()
	guestSess := &Session{id: "sess-guest", role: "main", activity: guest}

	reg := NewRegistry()
	reg.register(hostSess)
	reg.register(guestSess)

	if err := os.WriteFile(scriptPath, []byte(`(function(ctx){ ctx.version(2); ctx.migrate(1, function(s){ s.n = 2; return s; }); ctx.on("activity.created", function(){ ctx.state.n = 2; }); })`), 0o644); err != nil {
		t.Fatal(err)
	}

	// Exercise concurrent ReloadMissionScripts, Sessions(), and activity lock acquisition
	// under -race and -tags=lockorder.
	var wg sync.WaitGroup
	wg.Add(3)
	var firstReport ScriptReloadReport
	var firstErr error
	go func() {
		defer wg.Done()
		firstReport, firstErr = reg.ReloadMissionScripts(ctx)
	}()
	go func() {
		defer wg.Done()
		for range 10 {
			_, _ = reg.ReloadMissionScripts(ctx)
			_ = reg.Sessions()
		}
	}()
	go func() {
		defer wg.Done()
		for range 10 {
			host.mu.Lock()
			_ = host.game.Snapshot()
			host.mu.Unlock()
		}
	}()
	wg.Wait()

	if firstErr != nil {
		t.Fatalf("ReloadMissionScripts: %v", firstErr)
	}
	if firstReport.Checked != 1 {
		t.Fatalf("expected shared fireteam game to be checked once, got %+v", firstReport)
	}
	if got := host.game.Snapshot().StateVersion; got != 2 {
		t.Fatalf("final StateVersion = %d, want 2", got)
	}
}
