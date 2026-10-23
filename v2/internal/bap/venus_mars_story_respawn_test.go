package bap

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/kallsyms/ad-astra/v2/internal/game"
)

func TestVenusMarsStoryRespawnPoliciesSeparateRestrictionAndRecovery(t *testing.T) {
	// Guide-supported area/interaction boundaries are independent of the older
	// recovery registrations. In particular, a private scene or a registered
	// checkpoint never supplies the prerequisite flags in this fixture.
	for _, test := range []struct {
		name       string
		definition activityDefinition
		scene      string
		phase      string
		index      int32
		earned     map[string]any
	}{
		{"stranger", aStrangersCallDefinitionFor(181, 10), "academy", "defense", 64, map[string]any{"confluxComplete": true}},
		{"ishtar", ishtarCollectiveDefinition(), "campus", "analyze", 168, map[string]any{"coreRecovered": true}},
		{"archive", theArchiveDefinition(), "vault", "repair-1", 208, map[string]any{"accessOpened": true}},
		{"scourge", scourgeOfWinterDefinition(), "cinders", "storm-ketch", 48, map[string]any{"guardsCleared": true}},
		{"gate-lord", eyeGateLordDefinition(), "steps", "summon", 104, map[string]any{"campusCleared": true}},
		{"exclusion", exclusionZoneDefinition(), "checkpoint", "console", 24, map[string]any{"assaultComplete": true}},
		{"buried", buriedCityDefinition(), "atrium", "office", 0, map[string]any{"feedScanned": true}},
		{"spire", gardensSpireDefinition(), "gatehouse", "wall", 72, map[string]any{"towerScanned": true}},
		{"tide", risingTideDefinition(), "lobby", "south", 96, map[string]any{"scanScanned": true}},
		{"garden", blackGardenDefinition(), "upper", "hydra", 200, map[string]any{"catacombsReached": true}},
		{"kell", aKellRisingDefinition(), "den", "defense-2", 184, map[string]any{"summitCleared": true, "dockSkolasRemoved": true}},
		{"fang", silentFangDefinition(), "highway", "captain", 112, map[string]any{"breachReached": true}},
		{"ruling", rulingHouseDefinition(), "kings-watch", "reach-barons", 32, map[string]any{"servitorACleared": true, "servitorBCleared": true}},
		{"wolves", wolvesGambitDefinition(), "vault", "oracles", 128, map[string]any{"vaultReached": true}},
		{"ransom", queensRansomDefinition(), "terminus", "capture", 192, map[string]any{"liftActivated": true}},
	} {
		t.Run(test.name, func(t *testing.T) {
			policy := test.definition.RespawnRestriction
			if policy == nil || policy.Evaluate == nil || test.definition.Checkpoints == nil {
				t.Fatal("ordinary activity lost its explicit restriction or recovery capability")
			}
			if index, restricted := policy.Evaluate(restrictionSceneFixture(t, test.definition, nil)); index != -1 || restricted {
				t.Fatal("cold state enabled a restricted private scene")
			}
			state := map[string]any{"scene": test.scene, "phase": test.phase}
			for key, value := range test.earned {
				state[key] = value
			}
			if index, restricted := policy.Evaluate(restrictionSceneFixture(t, test.definition, state)); !restricted || index != test.index {
				t.Fatal("earned source boundary did not select its own scene", index, restricted)
			}
			if _, err := checkpointDefinitionFor(test.definition, test.scene, test.phase); err != nil {
				t.Fatal("restricted phase has no current-scene reconstruction", err)
			}
			for key := range test.earned {
				state[key] = false
				if _, restricted := policy.Evaluate(restrictionSceneFixture(t, test.definition, state)); restricted {
					t.Fatal("future private scene bypassed prerequisite", key)
				}
				state[key] = true
			}
			for key, value := range map[string]any{"completed": true, "phase": "loading", "scene": "foreign"} {
				prior, existed := state[key]
				state[key] = value
				if _, restricted := policy.Evaluate(restrictionSceneFixture(t, test.definition, state)); restricted {
					t.Fatal("terminal, cold or foreign state retained restriction", key)
				}
				if existed {
					state[key] = prior
				} else {
					delete(state, key)
				}
			}
		})
	}
}

func TestVenusMarsEarlierRecoveryDoesNotBecomeDarkness(t *testing.T) {
	for _, test := range []struct {
		definition activityDefinition
		scene      string
		phase      string
	}{
		{ishtarCollectiveDefinition(), "cliffs", "cyclops"},
		{scourgeOfWinterDefinition(), "lair", "kell-guard"},
		{rulingHouseDefinition(), "grottos", "servitor-a"},
		{rulingHouseDefinition(), "refinery", "servitor-b"},
		{wolvesGambitDefinition(), "ruins", "ruins-approach"},
	} {
		if _, err := checkpointDefinitionFor(test.definition, test.scene, test.phase); err != nil {
			t.Fatal("earlier recovery capability was deleted", test.scene, err)
		}
		if _, restricted := test.definition.RespawnRestriction.Evaluate(restrictionSceneFixture(t, test.definition, map[string]any{"scene": test.scene, "phase": test.phase})); restricted {
			t.Fatal("registered recovery manufactured an earlier retail restriction", test.definition.Kind, test.phase)
		}
	}
}

func TestBlackGardenLowerExitAndSeparateBossReentry(t *testing.T) {
	policy := blackGardenDefinition().RespawnRestriction
	state := map[string]any{"scene": "upper", "catacombsReached": true, "hydraDefeated": true,
		"lowerReached": true, "movieRetired": true, "worshippersCleared": true}
	state["phase"] = "reach-lower"
	if _, restricted := policy.Evaluate(restrictionSceneFixture(t, blackGardenDefinition(), state)); restricted {
		t.Fatal("upper Hydra clear did not open the documented unrestricted descent")
	}
	state["scene"] = "lower"
	for _, phase := range []string{"reach-lower", "heart-cinematic"} {
		state["phase"] = phase
		if _, restricted := policy.Evaluate(restrictionSceneFixture(t, blackGardenDefinition(), state)); restricted {
			t.Fatal("restriction leaked into lower travel or the movie", phase)
		}
	}
	for _, phase := range []string{"clusters", "conflux", "heart", "worshippers"} {
		state["phase"] = phase
		if index, restricted := policy.Evaluate(restrictionSceneFixture(t, blackGardenDefinition(), state)); index != 104 || !restricted {
			t.Fatal("earned lower cluster/Heart interval did not rearm", phase)
		}
	}
	state["lowerReached"] = false
	state["phase"] = "clusters"
	if _, restricted := policy.Evaluate(restrictionSceneFixture(t, blackGardenDefinition(), state)); restricted {
		t.Fatal("a future cluster phase bypassed its actual source approach volume")
	}
	state["lowerReached"] = true
	state["phase"] = "progeny-a"
	if index, restricted := policy.Evaluate(restrictionSceneFixture(t, blackGardenDefinition(), state)); index != 104 || !restricted {
		t.Fatal("separate earned boss interval did not rearm its own map")
	}
	state["movieRetired"] = false
	if _, restricted := policy.Evaluate(restrictionSceneFixture(t, blackGardenDefinition(), state)); restricted {
		t.Fatal("preloaded boss phase bypassed actual movie retirement")
	}
}

func TestTheArchiveEarnedDoorClearsRestrictionBeforeSeparateVaultEntry(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, theArchiveDefinition(), theArchiveSpec())
	policy := trial.activity.RespawnRestriction
	trial.send("strike.scene.ready", map[string]any{"id": "hall"})
	for name, counts := range map[string][]int{
		"sq_downstairs_shanks": {1}, "sq_downstairs01": {1, 1}, "sq_downstairs02": {1, 1},
		"sq_back_mc": {1}, "sq_anchor_vault01": {0, 1}, "sq_anchor_vault02": {1}, "sq_upper_sniper": {1},
	} {
		venusStoryCheckpointQuota(trial, name, counts...)
	}
	trial.killFixed(0, "hall-captain")
	if trial.runtime.Snapshot().State["phase"] != "access" {
		t.Fatal("actual Hall clear did not expose Ghost access")
	}
	if index, restricted := policy.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); index != 0 || !restricted {
		t.Fatal("Hall restriction ended before the actual door interaction")
	}
	trial.send("strike.interaction", map[string]any{"name": "access", "epoch": -1})
	if _, restricted := policy.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); !restricted {
		t.Fatal("a stale access interaction cleared the current restriction")
	}
	trial.send("strike.interaction", map[string]any{"name": "access"})
	state := trial.runtime.Snapshot().State
	if state["accessOpened"] != true || state["phase"] != "reach-vault" {
		t.Fatal("the earned door did not expose Vault travel")
	}
	if _, restricted := policy.Evaluate(restrictionSceneFixture(t, trial.activity, state)); restricted {
		t.Fatal("Hall restriction crossed the retail off interval after the door opened")
	}
	if _, err := checkpointDefinitionFor(trial.activity, "hall", "reach-vault"); err != nil {
		t.Fatal("unrestricted travel lost its independent recovery capability", err)
	}
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": false})
	if trial.runtime.Snapshot().State["interrupted"] == true {
		t.Fatal("ordinary travel death interrupted the mission")
	}
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "hall"})
	if _, restricted := policy.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); restricted {
		t.Fatal("same-scene reconnect rearmed the cleared Hall zone")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "vault"})
	if index, restricted := policy.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); index != 208 || !restricted {
		t.Fatal("earned Archive entry did not start its separate restricted interval")
	}
}

func TestRisingTideEarnedExitTunnelRetainsCurrentMapAndCheckpointRecovery(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, risingTideDefinition(), risingTideSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "battleground"})
	trial.send("strike.trigger", map[string]any{"name": "battleground"})
	venusStoryCheckpointQuota(trial, "cloud_d_dropship_encounter._squad[0]", 3, 1)
	trial.send("strike.interaction", map[string]any{"name": "scan"})
	trial.send("strike.scene.ready", map[string]any{"id": "lobby"})
	trial.send("strike.trigger", map[string]any{"name": "lobby"})
	if trial.runtime.Snapshot().State["phase"] != "reach-south" {
		t.Fatal("source lobby occupancy did not expose the next ordinary passage")
	}
	if index, restricted := trial.activity.RespawnRestriction.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); index != 96 || !restricted {
		t.Fatal("restriction flickered off between the lobby and south passage")
	}
	if _, err := checkpointDefinitionFor(trial.activity, "lobby", "reach-south"); err != nil {
		t.Fatal("restricted south passage has no safe recovery", err)
	}
	trial.send("strike.trigger", map[string]any{"name": "south"})
	// Installed lobby F29:35/36/37/38 release the northern cohorts before the
	// broad mission passage33. Supply those earned producers in this driver.
	for _, name := range []string{"north-platform", "north-entered", "north-pit", "north-mid"} {
		trial.send("strike.trigger", map[string]any{"name": name})
	}
	trial.send("strike.trigger", map[string]any{"name": "north"})
	for name, count := range map[string]int{
		"sq_n_plat_support1": 2, "sq_n_mezz_support1": 2, "sq_n_cloud1_support1": 2,
		"sq_n_cloud1_support2": 2, "sq_n_cloud1_support3": 2, "sq_n_cloud2_support1": 1,
		"sq_n_cloud2_support2": 1, "sq_n_cloud2_support3": 1, "sq_n_cloud2_support4": 1, "sq_n_pit_turret_support1": 2,
	} {
		venusStoryCheckpointQuota(trial, name, count)
	}
	trial.killFixed(96, "cyclops")
	before := trial.runtime.Snapshot().State
	if before["phase"] != "reach-subway" {
		t.Fatal("actual northern clear did not earn the subway objective")
	}
	old, err := risingTideObjectiveCommands("subway")
	if err != nil {
		t.Fatal(err)
	}
	oldLife := old[0].State.(ActivityLifetimeState)
	if oldLife.MapBubble != 22 {
		t.Fatal("negative control no longer reproduces the old target-map mismatch")
	}
	commands, err := risingTideEffects(game.Command{Type: "objective.activate", Objective: "subway"}, before)
	if err != nil {
		t.Fatal(err)
	}
	newLife := commands[0].State.(ActivityLifetimeState)
	if newLife.MapBubble != 12 {
		t.Fatal("earned Freehold exit tunnel lost its current Playing map", newLife)
	}
	newLife.MapBubble = oldLife.MapBubble
	if !reflect.DeepEqual(newLife, oldLife) || !reflect.DeepEqual(commands[1:], old[1:]) {
		t.Fatal("current-map correction changed phase/hash, spawn fields or the Tharsis waypoint")
	}
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
	core, _ := trial.resetRetry(96)
	life := core.MissionAuthority[StorySensorKey{storyCommonRegistry, 16, 3}].(ActivityLifetimeState)
	if life.MapBubble != 12 || trial.runtime.Snapshot().State["phase"] != "reach-subway" {
		t.Fatal("same-scene checkpoint did not reconstruct the earned exit tunnel", life)
	}
	for _, key := range []string{"scanScanned", "northCleared", "cyclopsDefeated", "clearedGroups", "clearedActors"} {
		if !reflect.DeepEqual(before[key], trial.runtime.Snapshot().State[key]) {
			t.Fatal("exit tunnel recovery discarded a prior earned gate", key)
		}
	}
	trial.send("strike.scene.ready", map[string]any{"id": "subway"})
	if index, restricted := trial.activity.RespawnRestriction.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); index != 176 || !restricted {
		t.Fatal("Tharsis entry lost restriction before its next source volume")
	}
	if _, err := checkpointDefinitionFor(trial.activity, "subway", "reach-subway"); err != nil {
		t.Fatal("restricted Tharsis approach has no recovery", err)
	}
	unmodified, err := risingTideEffects(game.Command{Type: "objective.activate", Objective: "subway"}, trial.runtime.Snapshot().State)
	if err != nil || !reflect.DeepEqual(unmodified, old) {
		t.Fatal("Freehold fix rewrote the later Tharsis map", err)
	}
}

func TestQueensRansomEarnedLiftClearsRestrictionUntilTerminus(t *testing.T) {
	trial := venusStoryRansomLiftTrial(t)
	if _, restricted := trial.activity.RespawnRestriction.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); restricted {
		t.Fatal("retail lift-control clear did not end the Juncture restriction")
	}
	if _, err := checkpointDefinitionFor(trial.activity, "juncture", "ascend"); err != nil {
		t.Fatal("unrestricted lift travel lost its safe reconstruction capability", err)
	}
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": false})
	if trial.runtime.Snapshot().State["interrupted"] == true {
		t.Fatal("ordinary lift-travel death was treated as a qualified wipe")
	}
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "juncture"})
	if _, restricted := trial.activity.RespawnRestriction.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); restricted {
		t.Fatal("reconnect rearmed the already cleared Juncture zone")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "terminus"})
	if index, restricted := trial.activity.RespawnRestriction.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); index != 192 || !restricted {
		t.Fatal("earned Terminus entry did not begin its separate restricted interval")
	}
}

func TestBuriedCityEarnedAtriumExitClearsRestrictionBeforeOverwatch(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, buriedCityDefinition(), buriedCitySpec())
	trial.send("strike.scene.ready", map[string]any{"id": "hollows"})
	trial.send("strike.trigger", map[string]any{"name": "city"})
	trial.send("strike.trigger", map[string]any{"name": "signal"})
	trial.send("strike.interaction", map[string]any{"name": "feed"})
	trial.send("strike.scene.ready", map[string]any{"id": "atrium"})
	trial.send("strike.trigger", map[string]any{"name": "atrium-entry"})
	for name, count := range map[string]int{"sq_office_cabal_support1": 2, "sq_office_cabal_support2": 2,
		"sq_office_cabal_support3": 1, "sq_office_cabal_support4": 1, "sq_office_cabal_support5": 1, "sq_office_cabal_support6": 1} {
		venusStoryCheckpointQuota(trial, name, count)
	}
	if _, restricted := trial.activity.RespawnRestriction.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); !restricted {
		t.Fatal("office clear ended restriction before the actual atrium passage")
	}
	trial.send("strike.trigger", map[string]any{"name": "atrium-exit", "epoch": -1})
	if trial.runtime.Snapshot().State["atriumTraversed"] == true {
		t.Fatal("stale passage ended the current restricted interval")
	}
	trial.send("strike.trigger", map[string]any{"name": "atrium-exit"})
	if _, restricted := trial.activity.RespawnRestriction.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); restricted {
		t.Fatal("earned Dust Palace exit retained restriction during Overwatch travel")
	}
	trial.send("strike.observation.restarted", nil)
	trial.send("strike.scene.ready", map[string]any{"id": "atrium"})
	if _, restricted := trial.activity.RespawnRestriction.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); restricted {
		t.Fatal("reconnect rearmed the departed Dust Palace zone")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "penthouse"})
	if index, restricted := trial.activity.RespawnRestriction.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); index != 136 || !restricted {
		t.Fatal("earned Overwatch admission did not rearm its own restricted interval")
	}
}

func TestBlackGardenActualHydraClearAndLowerVolumeSeparateRestrictionIntervals(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, blackGardenDefinition(), blackGardenSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "valley"})
	trial.send("strike.trigger", map[string]any{"name": "valley"})
	for index, count := range []int{1, 2, 1, 1, 1, 1} {
		venusStoryCheckpointQuota(trial, fmt.Sprintf("scp_vexcloud_gate._squad[%d]", index), count)
	}
	trial.send("strike.trigger", map[string]any{"name": "gate"})
	trial.send("strike.scene.ready", map[string]any{"id": "catacombs"})
	trial.send("strike.trigger", map[string]any{"name": "catacombs"})
	trial.send("strike.scene.ready", map[string]any{"id": "upper"})
	trial.send("strike.trigger", map[string]any{"name": "upper"})
	trial.killFixed(200, "cyclops")
	trial.send("strike.trigger", map[string]any{"name": "pit"})
	if _, restricted := trial.activity.RespawnRestriction.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); !restricted {
		t.Fatal("Hydra encounter lost its upper restricted interval")
	}
	trial.killFixed(200, "hydra")
	if trial.runtime.Snapshot().State["phase"] != "reach-lower" {
		t.Fatal("actual Hydra death did not earn the descent")
	}
	if _, restricted := trial.activity.RespawnRestriction.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); restricted {
		t.Fatal("upper restriction leaked across the actual Hydra clear")
	}
	trial.send("strike.scene.ready", map[string]any{"id": "lower"})
	if _, restricted := trial.activity.RespawnRestriction.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); restricted {
		t.Fatal("map preload bypassed the lower cluster approach volume")
	}
	trial.send("strike.trigger", map[string]any{"name": "lower", "epoch": -1})
	if trial.runtime.Snapshot().State["lowerReached"] == true {
		t.Fatal("stale lower volume earned cluster entry")
	}
	trial.send("strike.trigger", map[string]any{"name": "lower"})
	if index, restricted := trial.activity.RespawnRestriction.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); index != 104 || !restricted {
		t.Fatal("actual lower volume did not start the retail cluster Darkness Zone")
	}
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
	core, _ := trial.resetRetry(104)
	if trial.runtime.Snapshot().State["phase"] != "clusters" || trial.runtime.Snapshot().State["hydraDefeated"] != true ||
		trial.runtime.Snapshot().State["lowerReached"] != true {
		t.Fatal("cluster checkpoint lost earned descent or skipped the two scans")
	}
	life := core.MissionAuthority[StorySensorKey{storyCommonRegistry, 16, 3}].(ActivityLifetimeState)
	if life.MapBubble != 13 {
		t.Fatal("cluster checkpoint used a foreign lifetime map")
	}
	for _, name := range []string{"west", "east", "conflux"} {
		trial.send("strike.interaction", map[string]any{"name": name})
	}
	trial.send("strike.trigger", map[string]any{"name": "heart"})
	if trial.runtime.Snapshot().State["phase"] != "heart-cinematic" {
		t.Fatal("actual scans and threshold did not request the movie")
	}
	if _, restricted := trial.activity.RespawnRestriction.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); restricted {
		t.Fatal("Heart movie retained the gameplay restriction")
	}
	trial.send("black-garden.heart.retired", map[string]any{"id": "heart"})
	if index, restricted := trial.activity.RespawnRestriction.Evaluate(restrictionSceneFixture(t, trial.activity, trial.runtime.Snapshot().State)); index != 104 || !restricted {
		t.Fatal("actual movie retirement did not restore the worshipper restricted interval")
	}
}

func TestVenusMarsEarnedDeparturesKeepRecoveryWithoutRestriction(t *testing.T) {
	for _, test := range []struct {
		definition activityDefinition
		state      map[string]any
	}{
		{exclusionZoneDefinition(), map[string]any{"scene": "bunker", "phase": "reach-checkpoint", "assaultComplete": true}},
		{exclusionZoneDefinition(), map[string]any{"scene": "checkpoint", "phase": "reach-valley", "assaultComplete": true, "keyCollected": true}},
		{gardensSpireDefinition(), map[string]any{"scene": "gatehouse", "phase": "reach-warbase", "towerScanned": true, "gateScanned": true}},
		{gardensSpireDefinition(), map[string]any{"scene": "gatehouse", "phase": "travel", "towerScanned": true, "gateScanned": true}},
	} {
		if _, restricted := test.definition.RespawnRestriction.Evaluate(restrictionSceneFixture(t, test.definition, test.state)); restricted {
			t.Fatal("earned departure retained the cleared restricted interval", test.definition.Kind, test.state)
		}
		if _, err := checkpointDefinitionFor(test.definition, test.state["scene"].(string), test.state["phase"].(string)); err != nil {
			t.Fatal("unrestricted departure lost existing safe reconstruction", err)
		}
	}
}

func venusStoryCheckpointQuota(trial *earnedCheckpointTrial, name string, counts ...int) {
	trial.t.Helper()
	trial.send("strike.squad", map[string]any{"name": name, "generation": 4, "authorityGeneration": 4,
		"quota": counts, "consumedByTemplate": counts})
}

func venusStoryKellDenTrial(t *testing.T) *earnedCheckpointTrial {
	t.Helper()
	trial := newEarnedCheckpointTrial(t, aKellRisingDefinition(), aKellRisingSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "coves"})
	trial.send("strike.trigger", map[string]any{"name": "pool"})
	trial.send("strike.actor", map[string]any{"name": "walker", "generation": 4, "authorityGeneration": 4, "bodyVitality": 14, "retired": false})
	trial.send("strike.actor.killed", map[string]any{"name": "walker", "authorityGeneration": 4, "killed": true, "requiresDeathWitness": true, "allowsRetiredDeathWitness": true})
	trial.send("strike.actor", map[string]any{"name": "walker", "generation": 4, "authorityGeneration": 4, "bodyVitality": 0, "retired": true})
	for _, name := range []string{"deck_servitor_major_squads[0]", "deck_shank_shock_turret_squads[0]", "deck_shank_shock_turret_squads[1]"} {
		venusStoryCheckpointQuota(trial, name, 1)
	}
	trial.send("strike.scene.ready", map[string]any{"id": "dock"})
	trial.send("strike.trigger", map[string]any{"name": "skolas-approach"})
	trial.send("strike.actor", map[string]any{"name": "skolas", "generation": 4, "authorityGeneration": 4, "bodyVitality": 14, "retired": false})
	trial.send("strike.actor", map[string]any{"name": "skolas", "generation": 4, "authorityGeneration": 4, "bodyVitality": 0, "retired": true})
	for _, name := range []string{"cliff_shank_sniper_squads[0]", "cliff_dreg_squads[0]", "cliff_servitor_squads[0]"} {
		venusStoryCheckpointQuota(trial, name, 1)
	}
	trial.send("strike.trigger", map[string]any{"name": "summit"})
	venusStoryCheckpointQuota(trial, "summit_vandal_squads[0]", 1)
	venusStoryCheckpointQuota(trial, "summit_captain_major_squads[0]", 1)
	trial.send("strike.scene.ready", map[string]any{"id": "den"})
	trial.send("strike.trigger", map[string]any{"name": "ledge"})
	trial.send("strike.trigger", map[string]any{"name": "den-flee"})
	venusStoryCheckpointQuota(trial, "mesa_captain_spear_squad", 1)
	venusStoryCheckpointQuota(trial, "mesa_dreg_squads[0]", 1)
	if trial.runtime.Snapshot().State["phase"] != "defense-1" {
		t.Fatal("ordinary prerequisites did not reach final-cave defense", trial.runtime.Snapshot().State)
	}
	return trial
}

func TestAKellRisingCheckpointRestoresPartialDefenseWithoutReplayingEarnedGates(t *testing.T) {
	trial := venusStoryKellDenTrial(t)
	venusStoryCheckpointQuota(trial, "pit_shank_sniper_squads[0]", 1)
	before := trial.runtime.Snapshot().State
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": false})
	if trial.runtime.Snapshot().State["interrupted"] == true {
		t.Fatal("ordinary solo respawn was converted into a wipe")
	}
	trial.death()
	if trial.runtime.Snapshot().State["interrupted"] == true {
		t.Fatal("historical solo death gained a recovery behavior absent from its original script")
	}
	trial.send("combat.report", map[string]any{"kind": "death", "solo": false, "teamWipe": true, "checkpointWipe": true})
	core, _ := trial.resetRetry(184)
	state := trial.runtime.Snapshot().State
	for _, key := range []string{"deckCleared", "dockSkolasRemoved", "summitCleared", "denFleeTriggered", "captainsCleared", "defenseCompleted", "clearedGroups"} {
		if !reflect.DeepEqual(state[key], before[key]) {
			t.Fatal("checkpoint discarded an earned gate or cohort", key)
		}
	}
	if state["phase"] != "defense-1" || state["completed"] == true {
		t.Fatal("retry skipped remaining combat")
	}
	for _, expected := range []struct {
		name  string
		count int16
	}{{"pit_shank_sniper_squads[0]", 0}, {"pit_dreg_squads[0]", 2}} {
		key := earnedCheckpointSensor(t, "a-kell-rising", aKellRisingDen, expected.name, 1)
		actual := core.MissionAuthority[key].(SquadSensorState)
		if actual.DesiredMemberCounts == nil || !reflect.DeepEqual(*actual.DesiredMemberCounts, []int16{expected.count}) {
			t.Fatal("reset demand lost cleared/remaining distinction", expected.name, actual)
		}
	}
	trial.send("strike.squad", map[string]any{"name": "pit_dreg_squads[0]", "generation": 4, "authorityGeneration": 4,
		"epoch": before["sceneEpoch"], "quota": []int{1}, "consumedByTemplate": []int{1}})
	if trial.runtime.Snapshot().State["phase"] != "defense-1" {
		t.Fatal("old attempt completed the remaining defense group")
	}
}

func venusStoryRansomLiftTrial(t *testing.T) *earnedCheckpointTrial {
	t.Helper()
	trial := newEarnedCheckpointTrial(t, queensRansomDefinition(), queensRansomSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "juncture"})
	trial.send("strike.trigger", map[string]any{"name": "lower"})
	for _, name := range []string{"sq_fallen_entrance", "sq_fallen_btm01", "sq_major_vandal_blade"} {
		venusStoryCheckpointQuota(trial, name, 1)
	}
	venusStoryCheckpointQuota(trial, "sq_vex_btm01", 1, 1)
	venusStoryCheckpointQuota(trial, "sq_vex_btm03", 1, 0)
	trial.send("strike.object", map[string]any{"name": "lift", "generation": 4, "authorityGeneration": 4,
		"authorityInteractionRevision": 1, "authorityInteractionActive": false, "interactionRevision": 1, "interactionActive": true})
	if trial.runtime.Snapshot().State["phase"] != "ascend" {
		t.Fatal("owned lift acknowledgement did not earn ascent")
	}
	return trial
}

func TestQueensRansomCheckpointReconstructsEarnedLiftEntityBeforeMotion(t *testing.T) {
	trial := venusStoryRansomLiftTrial(t)
	venusStoryNewRecoveryDeath(trial)
	core, _ := trial.resetRetry(96)
	key := earnedCheckpointSensor(t, "queens-ransom", queensRansomLower, "pf_tower_elevator._object", 4)
	state, ok := core.MissionAuthority[key].(ObjectInitialState)
	if !ok || !state.Enabled {
		t.Fatal("fresh checkpoint retained the cold disabled lift", state)
	}
	if trial.runtime.Snapshot().State["liftActivated"] != true || trial.runtime.Snapshot().State["phase"] != "ascend" {
		t.Fatal("retry replayed or skipped the earned lift interaction")
	}
}

func TestQueensRansomLaterCheckpointRetainsTimedPlatformsAndFreshCaptureWitness(t *testing.T) {
	trial := venusStoryRansomLiftTrial(t)
	trial.send("strike.scene.ready", map[string]any{"id": "terminus"})
	trial.send("strike.trigger", map[string]any{"name": "ascend"})
	trial.send("strike.trigger", map[string]any{"name": "chasm"})
	venusStoryCheckpointQuota(trial, "sq_top_front01", 1, 1)
	venusStoryCheckpointQuota(trial, "sq_captain", 1)
	trial.send("strike.trigger", map[string]any{"name": "boss"})
	venusStoryCheckpointQuota(trial, "sq_servitor01", 1)
	venusStoryCheckpointQuota(trial, "sq_servitor02", 1)
	trial.send("strike.actor", map[string]any{"name": "skolas", "generation": 4, "authorityGeneration": 4, "bodyVitality": 6, "retired": false})
	trial.send("strike.actor", map[string]any{"name": "skolas", "generation": 4, "authorityGeneration": 4, "bodyVitality": 3, "retired": false})
	if trial.runtime.Snapshot().State["phase"] != "capture" {
		t.Fatal("real positive decline did not earn pending capture")
	}
	venusStoryNewRecoveryDeath(trial)
	core, commands := trial.resetRetry(192)
	for _, row := range queensRansomTimedBlockSource(t).Source.Objects {
		key := StorySensorKey{queensRansomTimedBlocks, 4, row.Index}
		state, ok := core.MissionAuthority[key].(ObjectInitialState)
		if !ok || !state.Enabled || state.Arguments != nil {
			t.Fatal("late reset lost an earned native timed platform or replaced its timer", key, state)
		}
	}
	if trial.runtime.Snapshot().State["completed"] == true || trial.runtime.Snapshot().State["captureRequested"] != true {
		t.Fatal("pending capture was lost or converted into completion")
	}
	for _, command := range commands {
		if command.Type == "activity.complete" || command.Type == "strike.quest.credit" {
			t.Fatal("checkpoint fabricated a reward/completion boundary")
		}
	}
	trial.send("strike.actor", map[string]any{"name": "skolas", "generation": 4, "authorityGeneration": 4, "bodyVitality": 0, "retired": true})
	if trial.runtime.Snapshot().State["completed"] == true {
		t.Fatal("retirement without a fresh live birth completed capture")
	}
	trial.send("strike.actor", map[string]any{"name": "skolas", "generation": 4, "authorityGeneration": 4, "bodyVitality": 3, "retired": false})
	trial.send("strike.actor", map[string]any{"name": "skolas", "generation": 4, "authorityGeneration": 4, "bodyVitality": 0, "retired": true})
	if trial.runtime.Snapshot().State["completed"] != true {
		t.Fatal("newer bound retirement did not finish the already earned capture")
	}
	if err := trial.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
		t.Fatal(err)
	}
}

func venusStoryNewRecoveryDeath(trial *earnedCheckpointTrial) {
	trial.t.Helper()
	// Decode the independent original native death fixture, then demonstrate
	// why old unstamped journals keep their original non-checkpoint behavior.
	trial.death()
	if trial.runtime.Snapshot().State["interrupted"] == true {
		trial.t.Fatal("old journal acquired new Queen's Ransom interruption")
	}
	trial.send("combat.report", map[string]any{"kind": "death", "solo": true, "checkpointWipe": true})
	if trial.runtime.Snapshot().State["interrupted"] != true {
		trial.t.Fatal("runtime-qualified modern death did not enter checkpoint recovery")
	}
}

func TestVenusMarsNewCheckpointsCancelPartyWipeWithoutResettingLiveEncounter(t *testing.T) {
	for _, kind := range []string{"kell", "queen"} {
		t.Run(kind, func(t *testing.T) {
			var trial *earnedCheckpointTrial
			if kind == "kell" {
				trial = venusStoryKellDenTrial(t)
				venusStoryCheckpointQuota(trial, "pit_shank_sniper_squads[0]", 1)
			} else {
				trial = venusStoryRansomLiftTrial(t)
				trial.send("strike.scene.ready", map[string]any{"id": "terminus"})
				trial.send("strike.trigger", map[string]any{"name": "ascend"})
				trial.send("strike.trigger", map[string]any{"name": "chasm"})
				venusStoryCheckpointQuota(trial, "sq_top_front01", 1, 1)
				venusStoryCheckpointQuota(trial, "sq_captain", 1)
				trial.send("strike.trigger", map[string]any{"name": "boss"})
				venusStoryCheckpointQuota(trial, "sq_servitor01", 1)
				venusStoryCheckpointQuota(trial, "sq_servitor02", 1)
				trial.send("strike.actor", map[string]any{"name": "skolas", "generation": 4, "authorityGeneration": 4, "bodyVitality": 6, "retired": false})
			}
			death := map[string]any{"kind": "death", "solo": false, "teamWipe": true, "checkpointWipe": true}
			if kind == "kell" {
				// A classified pending reset carries its target. The legacy
				// targetless path has already stopped music and must restore it
				// on cancellation; this test exercises an uncommitted reset.
				state := trial.runtime.Snapshot().State
				death["checkpointTarget"] = map[string]any{
					"scene": "den", "phase": state["phase"], "index": 184, "epoch": state["sceneEpoch"],
				}
			}
			trial.send("combat.report", death)
			if trial.runtime.Snapshot().State["interrupted"] != true {
				t.Fatal("qualified party wipe did not interrupt the earned encounter")
			}
			if err := trial.runtime.Drain(t.Context(), func(game.Command) error { return nil }); err != nil {
				t.Fatal(err)
			}
			before := trial.runtime.Snapshot().State
			trial.send("player.respawned", map[string]any{"checkpointCancelled": true, "scene": "foreign"})
			trial.send("player.respawned", map[string]any{"checkpointCancelled": true, "epoch": -1})
			if !reflect.DeepEqual(before, trial.runtime.Snapshot().State) {
				t.Fatal("foreign or old cancellation changed a current encounter")
			}
			trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
			before["interrupted"] = false
			if kind == "kell" {
				delete(before, "checkpointTarget") // The cancelled reset no longer owns a destination.
			}
			after := trial.runtime.Snapshot()
			if !reflect.DeepEqual(before, after.State) || len(after.Pending) != 0 {
				t.Fatal("party revive changed observations, earned progress, actor witnesses or NPC demand")
			}
		})
	}
}

func TestWolvesGambitPartyReviveRetainsPartialOracleWindowUntilCommittedRetry(t *testing.T) {
	trial := newEarnedCheckpointTrial(t, wolvesGambitDefinition(), wolvesGambitSpec())
	trial.send("strike.scene.ready", map[string]any{"id": "ruins"})
	trial.send("strike.trigger", map[string]any{"name": "ruins-arrival"})
	trial.send("strike.scene.ready", map[string]any{"id": "vault"})
	trial.send("strike.trigger", map[string]any{"name": "vault-arrival"})
	trial.send("strike.trigger", map[string]any{"name": "oracle-arrival"})
	for name, counts := range map[string][]int{
		"sq_intro_cap": {1}, "sq_intro_cap_a": {1}, "enc_intro_wave._squad[0]": {1, 1},
		"enc_intro_wave._squad[1]": {1}, "enc_intro_wave._squad[2]": {1}, "enc_intro_wave._squad[3]": {1},
		"enc_intro_wave._squad[4]": {1}, "enc_intro_wave._squad[5]": {1}, "enc_intro_snipe._squad[0]": {1}, "enc_intro_snipe._squad[1]": {1},
	} {
		trial.send("strike.squad", map[string]any{"name": name, "generation": 4, "authorityGeneration": 4,
			"quota": counts, "consumedByTemplate": counts, "atUnixMilli": 1_000_000})
	}
	object := func(name string, at int) {
		trial.send("strike.object", map[string]any{"name": name, "generation": 4, "authorityGeneration": 4,
			"hasLiveEntity": false, "boundDead": true, "atUnixMilli": at})
	}
	object("oracle-do", 1_000_100)
	before := trial.runtime.Snapshot().State
	if before["phase"] != "oracles" || before["oracleDead"].(map[string]any)["oracle-do"] != true || before["oracleWindowDeadline"].(float64) <= 1_000_100 {
		t.Fatal("actual opening and one bound Oracle did not establish the live window")
	}
	authority, err := wolvesGambitEffects(game.Command{Type: "encounter.activate", Objective: "current"}, before)
	if err != nil {
		t.Fatal(err)
	}
	trial.send("combat.report", map[string]any{"kind": "death", "solo": false, "teamWipe": true, "checkpointWipe": true})
	trial.send("player.respawned", map[string]any{"checkpointCancelled": true})
	after := trial.runtime.Snapshot().State
	for _, key := range []string{"phase", "sceneEpoch", "observationEpoch", "openingCleared", "oracleDead", "oracleWindowDeadline", "oracleWindowRevision", "objects", "squads"} {
		if !reflect.DeepEqual(before[key], after[key]) {
			t.Fatal("precommit revive discarded the live Oracle window", key)
		}
	}
	restored, err := wolvesGambitEffects(game.Command{Type: "encounter.activate", Objective: "current"}, after)
	if err != nil || !reflect.DeepEqual(authority, restored) {
		t.Fatal("precommit revive changed production Oracle/NPC authority", err)
	}
	object("oracle-ti", 1_000_200)
	if state := trial.runtime.Snapshot().State; len(state["oracleDead"].(map[string]any)) != 2 || state["oracleWindowDeadline"] != float64(1_000_200+game.WolvesOracleWindowDurationMillis) {
		t.Fatal("next earned appearance did not receive its own deadline")
	}
	trial.send("combat.report", map[string]any{"kind": "death", "solo": false, "teamWipe": true, "checkpointWipe": true})
	_, _ = trial.resetRetry(128)
	state := trial.runtime.Snapshot().State
	if state["openingCleared"] != true || state["phase"] != "oracle-approach" || len(state["oracleDead"].(map[string]any)) != 0 || state["oracleWindowDeadline"] != float64(0) ||
		state["oracleWindowRevision"] != before["oracleWindowRevision"].(float64)+2 {
		t.Fatal("committed retry did not reset exactly the unfinished Oracle window")
	}
}

func TestQueensRansomCitadelPlayingMapPreservesTargetPhaseAndSpawnFields(t *testing.T) {
	old, err := queensRansomObjectiveCommands("lower")
	if err != nil {
		t.Fatal(err)
	}
	before := old[0].State.(ActivityLifetimeState)
	if before.MapBubble != 12 {
		t.Fatal("negative control no longer reproduces the old Juncture-target map")
	}
	commands, err := queensRansomEffects(game.Command{Type: "objective.activate", Objective: "lower"},
		map[string]any{"scene": "citadel", "phase": "approach"})
	if err != nil {
		t.Fatal(err)
	}
	after := commands[0].State.(ActivityLifetimeState)
	if after.MapBubble != 4 || after.Phase != ActivityLifetimePlaying {
		t.Fatal("current Citadel did not publish its own Playing map", after)
	}
	// Compare every remaining lifetime field, including Unknown4C4 and the
	// separate spawn override/name. The destination remains the lower tower.
	after.MapBubble = before.MapBubble
	if !reflect.DeepEqual(after, before) || !reflect.DeepEqual(commands[1:], old[1:]) {
		t.Fatal("map correction changed phase/hash, spawn policy or F32 destination")
	}
	for _, scene := range []string{"ruins", "juncture", "terminus"} {
		unmodified, err := queensRansomEffects(game.Command{Type: "objective.activate", Objective: "lower"},
			map[string]any{"scene": scene, "phase": "approach"})
		if err != nil || !reflect.DeepEqual(unmodified, old) {
			t.Fatal("narrow Citadel fix changed an unqualified travel state", scene, err)
		}
	}
}

func TestQueensRansomCitadelColdResetAndActualTransition(t *testing.T) {
	definition := queensRansomDefinition()
	checkpoint, err := checkpointDefinitionFor(definition, "citadel", "approach")
	if err != nil {
		t.Fatal(err)
	}
	body, err := definition.Checkpoints.Generate("citadel")
	if err != nil {
		t.Fatal(err)
	}
	for _, resume := range []bool{false, true} {
		wire, err := checkpoint.lifecycle(body, resume)
		if err != nil {
			t.Fatal(err)
		}
		records, err := readInitialSensorRecords(wire)
		if err != nil {
			t.Fatal(err)
		}
		life, err := readActivityLifetimeRecord(records[StorySensorKey{storyCommonRegistry, 16, 3}])
		if err != nil || life.MapBubble != 4 || life.SpawnOverrideSlice != -1 || life.SpawnPointName != EmptyDefinitionHash {
			t.Fatal("Citadel reset chose a destination map or invented a spawn", life, err)
		}
	}
	queensRansomRegisterForTest(t)
	main := newPeerPublicationSession(t, NewRegistry(), nil, t.Name())
	main.outbound = make(chan outboundBatch, 8)
	startTriggerAdmissionWriter(t, main)
	if _, err := main.resourceActivity.selectActivity(queensRansomSelection); err != nil {
		t.Fatal(err)
	}
	if err := main.selectMissionInstance(t.Context(), true, 1, queensRansomSelection); err != nil {
		t.Fatal(err)
	}
	primary, join := admitTriggerReporter(t, main, "ransom-citadel-restriction", 215)
	runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(primary.serviceToken, SASendClientHeartbeat, []byte{0}, 0))
	core := primary.selectedCore
	current := func(index int32, pending bool) {
		t.Helper()
		var writer SchemaBitWriter
		writer.WriteBit(true)
		ref := &worldReference{bubbleReference: bubbleReference{Index: index, Ordinal: index, Hash: EmptyDefinitionHash, Kind: 1}}
		authority := worldAuthority{Current: ref}
		if pending {
			authority = worldAuthority{Requested: ref, State: resourcePointer(int8(2))}
		} else {
			authority.Requested = &worldReference{bubbleReference: bubbleReference{Index: -1, Ordinal: -1, Hash: EmptyDefinitionHash}}
			authority.State = resourcePointer(int8(0))
		}
		writeWorldDelta(&writer, authority)
		runTriggerAdmissionRequest(t, primary, NewSelectedAccountRequest(join.ServiceToken, SAClientAuthoritativeDataUpdate, writer.Bytes(), 0))
	}
	current(224, false)
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 28, 1, true, false))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 28, 2, true, true))
	current(32, true)
	current(32, false)
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 4, 3, true, false))
	if main.missionInstance().game.Snapshot().State["scene"] == "citadel" {
		t.Fatal("Citadel Ready-only bypassed fresh Started")
	}
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 4, 4, true, true))
	state := main.missionInstance().game.Snapshot().State
	life := core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState)
	if state["scene"] != "citadel" || state["phase"] != "approach" || life.MapBubble != 4 || life.Phase != ActivityLifetimePlaying {
		t.Fatal("actual admitted Citadel projector lost the narrow map correction", state, life)
	}
	current(96, true)
	current(96, false)
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 12, 5, true, false))
	runTriggerAdmissionRequest(t, primary, startupPlayerSensorRequest(t, join, core.primaryPlayerSensorKey(), 12, 6, true, true))
	state = main.missionInstance().game.Snapshot().State
	life = core.MissionAuthority[core.lifetimeSensorKey()].(ActivityLifetimeState)
	if state["scene"] != "juncture" || life.MapBubble != 12 {
		t.Fatal("Citadel correction leaked into actual next-scene admission", state, life)
	}
}
