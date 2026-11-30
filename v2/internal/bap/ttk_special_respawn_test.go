package bap

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestTTKSpecialRestrictionBoundariesFollowRetailRecovery(t *testing.T) {
	t.Parallel()
	last := newEarnedCheckpointTrial(t, lastRitesDefinition(), lastRitesSpec())
	last.send("strike.scene.ready", map[string]any{"id": "abyss"})
	lastPolicy := last.activity.RespawnRestriction
	if _, restricted := lastPolicy.Evaluate(restrictionSceneFixture(t, last.activity, last.runtime.Snapshot().State)); restricted {
		t.Fatal("ordinary Abyss death acquired Lens restriction")
	}
	last.send("strike.trigger", map[string]any{"name": "abyss-exit"})
	if _, restricted := lastPolicy.Evaluate(restrictionSceneFixture(t, last.activity, last.runtime.Snapshot().State)); restricted {
		t.Fatal("prepared Lens objective restricted current Abyss")
	}
	last.send("strike.scene.ready", map[string]any{"id": "lens"})
	if state := last.runtime.Snapshot().State; state["phase"] != "key" || state["lensEntered"] != true {
		t.Fatal("actual Lens admission did not earn the source boundary", state)
	}
	if index, restricted := lastPolicy.Evaluate(restrictionSceneFixture(t, last.activity, last.runtime.Snapshot().State)); index != 32 || !restricted {
		t.Fatal("admitted Lens failed to enter observed Darkness Zone", index, restricted)
	}
	ttkCancelledWipe(t, last)
	// The restriction persists across the bridge and funeral travel. Those
	// phases are not declared off merely because their local squads are clear.
	for _, phase := range []string{"key", "deposit", "bridge", "hallway", "funeral", "survive", "extract"} {
		state := map[string]any{"scene": "lens", "phase": phase, "lensEntered": true}
		if index, restricted := lastPolicy.Evaluate(restrictionSceneFixture(t, last.activity, state)); index != 32 || !restricted {
			t.Fatal("Lens travel lost its enclosing restriction", phase, index, restricted)
		}
		state["lensEntered"] = false
		if _, restricted := lastPolicy.Evaluate(restrictionSceneFixture(t, last.activity, state)); restricted {
			t.Fatal("unearned future phase acquired Lens restriction", phase)
		}
		state["lensEntered"], state["completed"] = true, true
		if _, restricted := lastPolicy.Evaluate(restrictionSceneFixture(t, last.activity, state)); restricted {
			t.Fatal("extracted/completed activity retained restriction", phase)
		}
	}
	definition := prometheanCodeDefinition()
	if definition.Checkpoints == nil {
		t.Fatal("ordinary recovery capability was removed")
	}
	for _, phase := range []string{"entry", "hall", "depths"} {
		state := map[string]any{"scene": "mine", "phase": phase, "bunkerCleared": true}
		if index, restricted := definition.RespawnRestriction.Evaluate(restrictionSceneFixture(t, definition, state)); index != 128 || !restricted {
			t.Fatal("earned Mine combat lost observed restriction", phase)
		}
		state["bunkerCleared"] = false
		if _, restricted := definition.RespawnRestriction.Evaluate(restrictionSceneFixture(t, definition, state)); restricted {
			t.Fatal("future Mine bypassed earned bunker", phase)
		}
	}
	for _, state := range []map[string]any{{"scene": "bunker", "phase": "bunker"}, {"scene": "mine", "phase": "codes", "bunkerCleared": true, "depthsCleared": true}} {
		if index, restricted := definition.RespawnRestriction.Evaluate(restrictionSceneFixture(t, definition, state)); index != -1 || restricted {
			t.Fatal("plain-shield retail interval remained restricted", state)
		}
	}
}

func TestShadowCallRestrictionKeepsTimeoutDistinctFromDeath(t *testing.T) {
	t.Parallel()
	trial := newEarnedCheckpointTrial(t, shadowCallDefinition(), shadowCallSpec())
	policy := trial.activity.RespawnRestriction
	if _, restricted := policy.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); restricted {
		t.Fatal("cold race restricted respawn")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "spire", "atUnixMilli": 1000})
	state := trial.runtime.Snapshot().State
	if index, restricted := policy.Evaluate(restrictionSceneFixture(t, trial.activity, state)); index != 8 || !restricted || state["deadline"] != float64(241000) {
		t.Fatal("earned timed ascent failed", state)
	}
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": false})
	if trial.runtime.Snapshot().State["interrupted"] == true {
		t.Fatal("normal-respawn classification interrupted the race")
	}
	trial.send("strike.collectible", map[string]any{"name": "chest", "atUnixMilli": 2000})
	trial.send("strike.quest.kill", map[string]any{"name": "wizards", "serial": "partial", "authorityGeneration": 1, "atUnixMilli": 3000})
	ttkCancelledWipe(t, trial)
	if index, restricted := policy.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); index != 8 || !restricted {
		t.Fatal("chest incorrectly cleared timed-attempt restriction")
	}
	trial.send("strike.shadow.elapsed", map[string]any{"deadline": float64(241000), "atUnixMilli": 241000})
	state = trial.runtime.Snapshot().State
	if state["phase"] != "failed" || state["checkpointRequired"] != true {
		t.Fatal("timeout lost its independent reset requirement", state)
	}
	if _, restricted := policy.Evaluate(restrictionSceneFixture(t, trial.activity, state)); restricted {
		t.Fatal("terminal timeout retained native respawn restriction")
	}
	trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
	if trial.runtime.Snapshot().State["checkpointRequired"] != true || trial.runtime.Snapshot().State["interrupted"] != true {
		t.Fatal("revive cancellation bypassed the independent timeout failure")
	}
	if _, err := checkpointDefinitionFor(trial.activity, "spire", "failed"); err != nil {
		t.Fatal("unrestricted timeout lost retry capability", err)
	}
	trial.send("player.respawned", nil)
	if trial.runtime.Snapshot().State["phase"] != "failed" {
		t.Fatal("ordinary respawn bypassed timeout")
	}
	trial.send("strike.checkpoint.retry", map[string]any{"epoch": state["sceneEpoch"].(float64) + 1})
	trial.send("strike.shadow.start", map[string]any{"atUnixMilli": 250000})
	trial.send("strike.shadow.elapsed", map[string]any{"deadline": float64(241000), "atUnixMilli": 251000})
	if index, restricted := policy.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); index != 8 || !restricted {
		t.Fatal("fresh race failed to rearm or old timer retired it")
	}
}

func TestTTKCinematicPoliciesAreManagedUnrestricted(t *testing.T) {
	t.Parallel()
	wanted := map[string]bool{"awoken": false, "speaker": false, "key-awaits": false, "heroes-return": false, "hangar-stakes": false, "city-arrival": false}
	for _, definition := range activityDefinitions {
		if _, owned := wanted[definition.Kind]; !owned {
			continue
		}
		wanted[definition.Kind] = true
		policy := definition.RespawnRestriction
		if policy == nil {
			t.Fatal("cinematic retained unmanaged restriction", definition.Kind)
		}
		for _, state := range []map[string]any{nil, {"scene": "first", "phase": "first-film"}, {"scene": "second", "phase": "second-film"}, {"completed": true}} {
			if index, restricted := policy.Evaluate(missionRespawnRestrictionContext{State: state, SceneIndex: -1}); index != -1 || restricted {
				t.Fatal("cinematic restricted respawn", definition.Kind, index, restricted)
			}
		}
	}
	for kind, seen := range wanted {
		if !seen {
			t.Fatal("cinematic fixture did not cover required activity", kind)
		}
	}
}

func TestFirstFirewallRestrictionStartsAtVaultBeforeConsole(t *testing.T) {
	t.Parallel()
	trial := newEarnedCheckpointTrial(t, firstFirewallDefinition(), firstFirewallSpec())
	policy := trial.activity.RespawnRestriction
	trial.send("strike.scene.ready", map[string]any{"id": "vault"})
	if _, restricted := policy.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); restricted {
		t.Fatal("unearned future vault admission restricted respawn")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "bunker"})
	trial.send("strike.trigger", map[string]any{"name": "bunker"})
	if _, restricted := policy.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); restricted {
		t.Fatal("prepared vault objective restricted bunker travel")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "vault"})
	if index, restricted := policy.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); index != 136 || !restricted {
		t.Fatal("admitted console boundary failed to enter observed restriction")
	}
	trial.send("strike.trigger", map[string]any{"name": "console"})
	state := trial.runtime.Snapshot().State
	if state["phase"] != "waves" {
		t.Fatal("actual terminal did not begin the formations", state)
	}
	if _, restricted := policy.Evaluate(restrictionSceneFixture(t, trial.activity, state)); !restricted {
		t.Fatal("terminal interaction cleared enclosing vault restriction")
	}
	ttkCancelledWipe(t, trial)
	for _, phase := range []string{"console", "waves", "boss"} {
		if _, err := checkpointDefinitionFor(trial.activity, "vault", phase); err != nil {
			t.Fatal("restricted vault phase lacks reconstruction", phase, err)
		}
	}
	trial.send("strike.observation.restarted", nil)
	if _, restricted := policy.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); restricted {
		t.Fatal("replacement transport inherited old scene admission")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "vault"})
	if _, restricted := policy.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); !restricted {
		t.Fatal("owned reentry lost earned wave interval")
	}
}

func ttkRestriction(t *testing.T, trial *earnedCheckpointTrial, current int32, want bool) {
	t.Helper()
	state := trial.runtime.Snapshot().State
	index, restricted := trial.activity.RespawnRestriction.Evaluate(missionRespawnRestrictionContext{State: state, SceneIndex: current})
	if restricted != want || want && index != current || !want && index != -1 {
		t.Fatal("unexpected restriction for earned state", index, restricted, state)
	}
	if want {
		if _, err := checkpointDefinitionFor(trial.activity, state["scene"].(string), state["phase"].(string)); err != nil {
			t.Fatal("published restricted interval has no reconstruction", err)
		}
	}
}

func ttkCancelledWipe(t *testing.T, trial *earnedCheckpointTrial, cancellationCommands ...game.Command) {
	t.Helper()
	prior := trial.runtime.Snapshot()
	trial.send("combat.report", map[string]any{"kind": "death", "solo": false, "checkpointWipe": true})
	before := trial.runtime.Snapshot()
	if before.State["interrupted"] != true {
		t.Fatal("qualified death never entered a cancellable interruption", before.State)
	}
	for key, value := range prior.State {
		if key != "stats" && key != "interrupted" && !reflect.DeepEqual(value, before.State[key]) {
			t.Fatal("uncommitted wipe prematurely changed current attempt state", key, value, before.State[key])
		}
	}
	for _, invalid := range []map[string]any{
		{"scene": "foreign", "checkpointCancelled": true},
		{"epoch": before.State["sceneEpoch"].(float64) - 1, "checkpointCancelled": true},
	} {
		trial.send("player.respawned", invalid)
		if !reflect.DeepEqual(before.State, trial.runtime.Snapshot().State) || len(before.Pending) != len(trial.runtime.Snapshot().Pending) {
			t.Fatal("foreign or old revive cancellation changed the attempt")
		}
	}
	issuedAfter := time.Now().UnixMilli()
	trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
	issuedBefore := time.Now().UnixMilli()
	before.State["interrupted"] = false
	after := trial.runtime.Snapshot()
	if !reflect.DeepEqual(before.State, after.State) || len(after.Pending) != len(before.Pending)+len(cancellationCommands) {
		t.Fatal("revive cancellation reset NPC observations, scan revisions or earned attempt state", before.State, after.State)
	}
	for index, command := range before.Pending {
		if !reflect.DeepEqual(command, after.Pending[index]) {
			t.Fatal("revive cancellation changed an existing pending command", command, after.Pending[index])
		}
	}
	for index, expected := range cancellationCommands {
		actual := after.Pending[len(before.Pending)+index]
		if actual.IssuedAtUnixMilli < issuedAfter || actual.IssuedAtUnixMilli > issuedBefore {
			t.Fatal("cancellation command lost its actual emission time", actual)
		}
		expected.ID = fmt.Sprintf("%d/%d", trial.serial, index)
		expected.IssuedAtUnixMilli = actual.IssuedAtUnixMilli
		if !reflect.DeepEqual(expected, actual) {
			t.Fatal("unexpected cancellation presentation command", expected, actual)
		}
	}
}

func TestComingWarInvestigationRetryDoesNotSpawnTheFutureArena(t *testing.T) {
	t.Parallel()
	trial := newEarnedCheckpointTrial(t, comingWarDefinition(), comingWarSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "impactsite"})
	trial.send("strike.trigger", map[string]any{"name": "enter-base"})
	ttkRestriction(t, trial, 24, false)
	trial.send("strike.scene.ready", map[string]any{"id": "base"})
	ttkRestriction(t, trial, 8, true)
	trial.send("strike.trigger", map[string]any{"name": "investigate"})
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
	if trial.runtime.Snapshot().State["interrupted"] == true {
		t.Fatal("new interval changed an unstamped historical death")
	}
	ttkCancelledWipe(t, trial)
	trial.send("combat.report", map[string]any{"kind": "death", "solo": false, "checkpointWipe": true})
	core, commands := trial.resetRetry(8)
	state := trial.runtime.Snapshot().State
	if state["phase"] != "investigate" || state["investigated"] != true || state["syrokDead"] != false {
		t.Fatal("investigation retry skipped the reveal or lost the earned investigation", state)
	}
	life := core.MissionAuthority[StorySensorKey{storyCommonRegistry, 16, 3}].(ActivityLifetimeState)
	if life.Phase != ActivityLifetimePlaying || life.PhaseIndex != 2 || life.MapBubble != 1 {
		t.Fatal("investigation retry never republished its own Playing lifetime", life)
	}
	for _, command := range commands {
		if command.Type == "encounter.activate" && command.Objective == "survive" {
			t.Fatal("early retry allocated the future Syrok encounter")
		}
	}
	trial.send("strike.trigger", map[string]any{"name": "reveal"})
	ttkRestriction(t, trial, 8, true)
	trial.clear("arena-psions-left", "arena-psions-right")
	trial.killFixed(8, "syrok")
	ttkRestriction(t, trial, 8, false)
}

func TestDreadnaughtRestrictionNeedsEarnedBeaconAndEndsBeforeDustoff(t *testing.T) {
	t.Parallel()
	trial := newEarnedCheckpointTrial(t, theDreadnaughtDefinition(), theDreadnaughtSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "cores"})
	ttkRestriction(t, trial, 72, false)
	for _, name := range []string{"breech", "passage", "wall"} {
		trial.send("strike.object", map[string]any{"name": name, "generation": 3, "authorityGeneration": 3, "hasLiveEntity": true})
		revision := trial.runtime.Snapshot().State["scanRevision"]
		trial.send("strike.ghost-link", map[string]any{"name": "scan:" + name, "authorityRevision": revision,
			"restartRevision": revision, "scanning": false, "normalizedProgress": 1})
		trial.send("strike.object", map[string]any{"name": name, "generation": 3, "authorityGeneration": 3, "hasLiveEntity": false, "boundDead": true})
	}
	trial.send("strike.scene.ready", map[string]any{"id": "hull"})
	ttkRestriction(t, trial, 8, false)
	trial.send("strike.interaction", map[string]any{"name": "beacon"})
	ttkRestriction(t, trial, 8, true)
	ttkCancelledWipe(t, trial)
	trial.send("combat.report", map[string]any{"kind": "death", "solo": false, "checkpointWipe": true})
	trial.resetRetry(8)
	ttkRestriction(t, trial, 8, true)
	if !theDreadnaughtAllCoresDead(trial.runtime.Snapshot().State) || trial.runtime.Snapshot().State["beaconPlaced"] != true {
		t.Fatal("tank retry replenished the earned cores or beacon")
	}
	trial.killFixed(8, "goliath")
	if trial.runtime.Snapshot().State["phase"] != "outro" || trial.runtime.Snapshot().State["completed"] == true {
		t.Fatal("tank death skipped the film retirement boundary")
	}
	ttkRestriction(t, trial, 8, false)
}

func ttkObjectReceipt(trial *earnedCheckpointTrial, name string) {
	trial.t.Helper()
	trial.send("strike.object", map[string]any{"name": name, "generation": 4, "authorityGeneration": 4,
		"hasLiveEntity": true, "authorityInteractionActive": false, "authorityInteractionRevision": 2,
		"interactionActive": true, "interactionRevision": 2})
}

func TestLostToLightActualCrystalGapRearmsEscapeAndRetainsRelicGates(t *testing.T) {
	t.Parallel()
	trial := newEarnedCheckpointTrial(t, lostToLightDefinition(), lostToLightSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "grave"})
	ttkRestriction(t, trial, 88, true)
	ttkCancelledWipe(t, trial)
	trial.send("combat.report", map[string]any{"kind": "death", "solo": false, "checkpointWipe": true})
	core, _ := trial.resetRetry(88)
	if trial.runtime.Snapshot().State["crystalCollected"] != false || len(trial.runtime.Snapshot().State["delivered"].(map[string]any)) != 0 {
		t.Fatal("inbound retry manufactured the crystal or a relic deposit")
	}
	for _, name := range []string{"first_door_device", "second_door_device"} {
		key := earnedCheckpointSensor(t, "lost-to-light", lostLightGrave, name, 22)
		state := core.MissionAuthority[key].(DeviceControllerState)
		if len(state.Channels) == 0 || state.Channels[0].Target != 1 {
			t.Fatal("inbound retry closed the route before crystal collection", name, state)
		}
	}
	trial.send("strike.scene.ready", map[string]any{"id": "chamber"})
	ttkRestriction(t, trial, 80, true)
	trial.send("strike.trigger", map[string]any{"name": "boss-approach"})
	trial.send("strike.actor", map[string]any{"name": "baxx", "generation": 4, "authorityGeneration": 4, "bodyVitality": 15})
	trial.send("strike.actor", map[string]any{"name": "baxx", "generation": 4, "authorityGeneration": 4, "bodyVitality": 3})
	if trial.runtime.Snapshot().State["phase"] != "crystal" {
		t.Fatal("current weakened Baxx did not reach the real crystal gap")
	}
	ttkRestriction(t, trial, 80, false)
	trial.send("mission.countdown.elapsed", nil)
	if trial.runtime.Snapshot().State["completed"] == true {
		t.Fatal("fake ending retired the activity before escape")
	}
	ttkObjectReceipt(trial, "crystal")
	ttkRestriction(t, trial, 80, true)
	trial.send("strike.scene.ready", map[string]any{"id": "grave"})
	ttkRestriction(t, trial, 88, true)
	trial.send("strike.trigger", map[string]any{"name": "door-1"})
	ttkObjectReceipt(trial, "husk-1-0-deposit")
	trial.send("strike.trigger", map[string]any{"name": "door-2"})
	for _, id := range []string{"husk-2-0-deposit", "husk-2-1-deposit"} {
		ttkObjectReceipt(trial, id)
	}
	trial.send("strike.scene.ready", map[string]any{"id": "temple"})
	ttkRestriction(t, trial, 24, true)
	before := trial.runtime.Snapshot().State
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
	trial.resetRetry(24)
	state := trial.runtime.Snapshot().State
	if len(state["delivered"].(map[string]any)) != 3 || state["phase"] != before["phase"] || state["completed"] == true {
		t.Fatal("Temple retry fabricated pickup or lost completed Grave doors", state)
	}
}

func TestRegicideRestrictedBridgeTravelHasRecoveryAndCurrentLifetime(t *testing.T) {
	t.Parallel()
	trial := newEarnedCheckpointTrial(t, regicideDefinition(), regicideSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "mausoleum"})
	trial.send("strike.trigger", map[string]any{"name": "wall-arrival"})
	trial.send("strike.trigger", map[string]any{"name": "wall-enter"})
	trial.send("strike.scene.ready", map[string]any{"id": "asylum"})
	trial.send("strike.trigger", map[string]any{"name": "tower-arrival"})
	ttkRestriction(t, trial, 136, true)
	for _, kind := range []struct {
		name  string
		count int
	}{{"minion", 8}, {"anchor", 3}} {
		for i := 1; i <= kind.count; i++ {
			trial.clear(fmt.Sprintf("asylum:door_%s%d_squad", kind.name, i))
		}
	}
	ttkRestriction(t, trial, 136, true)
	trial.send("strike.trigger", map[string]any{"name": "henchmen"})
	trial.killFixed(136, "taaun")
	trial.killFixed(136, "baxx")
	ttkRestriction(t, trial, 136, false)
	trial.send("strike.trigger", map[string]any{"name": "tower-enter"})
	trial.send("strike.scene.ready", map[string]any{"id": "trenchway"})
	ttkRestriction(t, trial, 128, false)
	trial.send("strike.trigger", map[string]any{"name": "bridge"})
	ttkRestriction(t, trial, 128, true)
	trial.send("strike.trigger", map[string]any{"name": "orb-arrival"})
	ttkRestriction(t, trial, 128, true)
	// The objective now points to Oryx, while its restriction remains in the
	// actually admitted Trenchway map. Preserve phase/hash and destination F32.
	commands, err := trial.spec.Effects(game.Command{Type: "objective.activate", Objective: "oryx"}, trial.runtime.Snapshot().State)
	if err != nil {
		t.Fatal(err)
	}
	for _, command := range commands {
		if life, ok := command.State.(ActivityLifetimeState); ok && (life.MapBubble != 16 || life.PhaseIndex != 7 || life.PhaseHash != regicidePhases[7]) {
			t.Fatal("next objective map suppressed current restricted bridge travel", life)
		}
	}
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true})
	if trial.runtime.Snapshot().State["interrupted"] == true {
		t.Fatal("new bridge interval changed historical journal deaths")
	}
	ttkCancelledWipe(t, trial)
	trial.send("combat.report", map[string]any{"kind": "death", "solo": false, "checkpointWipe": true})
	core, _ := trial.resetRetry(128)
	for _, name := range []string{"bridge00", "bridge01", "bridge02", "bridge03", "bridge04"} {
		key := earnedCheckpointSensor(t, "regicide", regicideBridge, name, 4)
		if !core.MissionAuthority[key].(ObjectInitialState).Enabled {
			t.Fatal("retry withdrew the bridge physical producer", name)
		}
	}
	trial.send("strike.scene.ready", map[string]any{"id": "altar"})
	ttkRestriction(t, trial, 104, true)
	trial.send("strike.trigger", map[string]any{"name": "oryx-line"})
	trial.killFixed(104, "oryx")
	ttkRestriction(t, trial, 104, false)
}

func TestEnemyTerminalReviveCancellationPreservesChallengeAndTravelRetry(t *testing.T) {
	t.Parallel()
	trial := newEarnedCheckpointTrial(t, enemyOfMyEnemyDefinition(), enemyOfMyEnemySpec())
	trial.send("strike.scene.ready", map[string]any{"id": "hull"})
	ttkRestriction(t, trial, 8, true)
	for _, name := range []string{"sq_cabal_initial_center", "sq_cabal_initial_left", "sq_cabal_initial_right"} {
		trial.send("strike.squad", map[string]any{"name": name, "generation": 4, "authorityGeneration": 4,
			"quota": []int{1, 1}, "consumedByTemplate": []int{1, 1}})
	}
	trial.clear("sq_cabal_miniboss")
	ttkRestriction(t, trial, 8, true)
	trial.send("combat.report", map[string]any{"kind": "death", "solo": false, "checkpointWipe": true})
	trial.resetRetry(8)
	trial.send("strike.scene.ready", map[string]any{"id": "hold"})
	trial.clear("_sq_front_room_floor_fodder")
	// The source terminal-room trigger allocates its defenders; clearing the
	// front room alone no longer pretends that the terminal fight has started.
	trial.send("strike.trigger", map[string]any{"name": "terminal-fight"})
	trial.send("strike.squad", map[string]any{"name": "_sq_final_room_terminal_core", "generation": 4, "authorityGeneration": 4,
		"quota": []int{1, 1}, "consumedByTemplate": []int{1, 1}})
	ttkRestriction(t, trial, 96, true)
	ttkCancelledWipe(t, trial)
	revision := trial.runtime.Snapshot().State["scanRevision"]
	trial.send("strike.ghost-link", map[string]any{"name": "terminal", "authorityRevision": revision,
		"restartRevision": revision, "scanning": false, "normalizedProgress": 1})
	ttkRestriction(t, trial, 96, true)
	trial.send("combat.report", map[string]any{"kind": "death", "solo": false, "checkpointWipe": true})
	trial.resetRetry(96)
	if state := trial.runtime.Snapshot().State; state["terminalScanned"] != true || state["phase"] != "wall" {
		t.Fatal("restricted terminal-to-Mausoleum travel retry lost the actual scan", state)
	}
	trial.send("strike.scene.ready", map[string]any{"id": "mausoleum"})
	ttkRestriction(t, trial, 152, true)
}

func TestPrometheanAndDreadPatrolCancellationDoesNotRestartAttempt(t *testing.T) {
	t.Parallel()
	prom := newEarnedCheckpointTrial(t, prometheanCodeDefinition(), prometheanCodeSpec())
	prom.send("strike.scene.ready", map[string]any{"id": "bunker"})
	ttkRestriction(t, prom, 40, false)
	prom.clear("centurion_squad")
	prom.send("strike.squad", map[string]any{"name": "psion_squad", "generation": 4, "authorityGeneration": 4,
		"quota": []int{1, 1, 1}, "consumedByTemplate": []int{1, 1, 1}})
	prom.send("strike.scene.ready", map[string]any{"id": "mine"})
	ttkRestriction(t, prom, 128, true)
	ttkCancelledWipe(t, prom)
	// Dread Patrol is deliberately unrestricted. The old journal path still
	// has cancellation handling, and must not reset timers or earned beacons.
	patrol := newEarnedCheckpointTrial(t, dreadPatrolDefinition(), dreadPatrolSpec())
	patrol.send("strike.scene.ready", map[string]any{"id": "hull"})
	ttkRestriction(t, patrol, 8, false)
	ttkCancelledWipe(t, patrol, game.Command{Type: "encounter.activate", Objective: "music/intro"})
}

func TestLastRitesReviveCancellationRetainsSurvivalDeadlineUntilResetCommit(t *testing.T) {
	t.Parallel()
	trial := newEarnedCheckpointTrial(t, lastRitesDefinition(), lastRitesSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "lens"})
	trial.send("strike.object", map[string]any{"name": "husk", "generation": 2, "authorityGeneration": 2,
		"hasLiveEntity": true, "hasParent": true, "parentIsSelectedCharacter": true,
		"parentCharacterKey": "200000000ef35ec8", "parentPlayerSensor": map[string]any{"registry": storyCommonRegistry, "family": 12, "index": 5}})
	ttkObjectReceipt(trial, "deposit")
	trial.send("strike.trigger", map[string]any{"name": "bridge-end"})
	trial.send("strike.trigger", map[string]any{"name": "hallway-end"})
	revision := trial.runtime.Snapshot().State["scanRevision"]
	trial.send("strike.ghost-link", map[string]any{"name": "coffin", "authorityRevision": revision,
		"restartRevision": revision, "scanning": false, "normalizedProgress": 1, "atUnixMilli": 1000})
	state := trial.runtime.Snapshot().State
	if state["phase"] != "survive" || state["survivalDeadline"] != float64(181000) {
		t.Fatal("earned coffin did not start the real reconstructed attempt", state)
	}
	ttkCancelledWipe(t, trial)
	trial.send("combat.report", map[string]any{"kind": "death", "solo": false, "checkpointWipe": true})
	trial.resetRetry(32)
	if _, stale := trial.runtime.Snapshot().State["survivalDeadline"]; stale {
		t.Fatal("committed retry retained the old attempt's deadline")
	}
	trial.send("last-rites.clock", map[string]any{"atUnixMilli": 400000})
	if state := trial.runtime.Snapshot().State; state["survivalDeadline"] != float64(580000) || state["coffinScanned"] != true {
		t.Fatal("fresh current attempt lost coffin progress or reused an old deadline", state)
	}
}
