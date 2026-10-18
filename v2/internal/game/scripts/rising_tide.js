(function(ctx) {
    var common = AuthoredStrikeCommon;
    var groups = {
        guards: ["cloud_d_dropship_encounter._squad[0]"],
        south: ["sq_s_cloud1_support1", "sq_s_cloud1_support2", "sq_s_cloud2_support1", "sq_s_cloud2_support2",
            "sq_s_back_support1", "sq_s_back_support2", "sq_s_back_support3", "sq_s_cloud3_support1"],
        north: ["sq_n_plat_support1", "sq_n_mezz_support1", "sq_n_cloud1_support1", "sq_n_cloud1_support2",
            "sq_n_cloud1_support3", "sq_n_cloud2_support1", "sq_n_cloud2_support2", "sq_n_cloud2_support3",
            "sq_n_cloud2_support4", "sq_n_pit_turret_support1"],
        subway: ["sq_plat_wide_support1", "sq_plat_wide_support2", "sq_plat_wide_support3", "sq_plat_wide_support4",
            "sq_plat_thin_support1", "sq_plat_thin_support2", "sq_warpgate1_support1", "sq_warpgate1_support2",
            "sq_warpgate1_support3", "sq_warpgate1_support4", "sq_warpgate2_support1", "sq_warpgate2_support2",
            "sq_warpgate2_support3", "sq_warpgate2_support4", "sq_warpgate3_anchor1", "sq_warpgate3_support1",
            "sq_warpgate3_support2", "sq_warpgate4_major_anchor1", "sq_warpgate4_support1", "sq_warpgate4_support2",
            "sq_warpgate5_anchor1", "sq_warpgate5_support1", "sq_warpgate5_support2"]
    };
    function effect(id) { ctx.emit("encounter.activate", {id: id}); }
    function objective(id) { ctx.emit("objective.activate", {id: id}); }
    function cleared(id) {
        return groups[id].every(function(name) { return ctx.state.clearedGroups[name] === true; });
    }
    function choose(phase, encounter, target, force) {
        if (!force && ctx.state.phase === phase) {
            effect("refresh");
            return;
        }
        ctx.state.phase = phase;
        effect(encounter);
        objective(target);
    }
    function restoreScene(force) {
        function project(phase, encounter, target) { choose(phase, encounter, target, force); }
        if (ctx.state.scene === "battleground" && !ctx.state.scanScanned) {
            if (!ctx.state.battlegroundReached) project("battleground", "battleground", "battleground");
            else if (!ctx.state.guardsCleared) project("guards", "guards", "scan");
            else project("scan", "scan", "scan");
        } else if (ctx.state.scene === "lobby" && ctx.state.scanScanned) {
            if (!ctx.state.lobbyReached) project("lobby", "lobby", "lobby");
            else if (!ctx.state.southReached) project("reach-south", "travel", "south");
            else if (!ctx.state.northReached) project("south", "south", "north");
            else if (!ctx.state.northCleared || !ctx.state.cyclopsDefeated) project("north", "north", "north");
            else project("reach-subway", "travel", "subway");
        } else if (ctx.state.scene === "subway" && ctx.state.scanScanned && ctx.state.northCleared && ctx.state.cyclopsDefeated) {
            if (!ctx.state.subwayReached) project("reach-subway", "travel", "subway");
            else if (!ctx.state.gatesCleared) project("subway", "subway", "gates");
            else if (!ctx.state.subwayCleared) project("clear-vex", force ? "subway" : "refresh", "vex");
            else project("claim", "claim", "claim");
        } else {
            // Current/Ready in a future scene never creates a passage,
            // population credit or an interaction in the preceding scene.
            var target = !ctx.state.scanScanned ? "battleground" :
                !ctx.state.northCleared || !ctx.state.cyclopsDefeated ? "lobby" : "subway";
            project("travel", "travel", target);
        }
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.battlegroundReached = false;
        ctx.state.guardsCleared = false;
        ctx.state.scanScanned = false;
        ctx.state.lobbyReached = false;
        ctx.state.southReached = false;
        ctx.state.northReached = false;
        ctx.state.northCleared = false;
        ctx.state.cyclopsDefeated = false;
        ctx.state.subwayReached = false;
        ctx.state.gatesCleared = false;
        ctx.state.subwayCleared = false;
        ctx.state.claimScanned = false;
        ctx.state.clearedGroups = {};
        ctx.state.clearedActors = {};
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase === "loading") choose("battleground", "travel", "battleground");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch || event.observationEpoch !== ctx.state.observationEpoch) return;
        if (event.id === ctx.state.scene && !ctx.state.needsRestore) return;
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else common.enterScene(ctx.state, event.id);
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        restoreScene(true);
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event)) return;
        var changed = false;
        if (ctx.state.scene === "battleground" && ctx.state.phase === "battleground" && event.name === "battleground" && !ctx.state.battlegroundReached) {
            ctx.state.battlegroundReached = true;
            changed = true;
        } else if (ctx.state.scene === "lobby" && ctx.state.scanScanned) {
            if (event.name === "lobby" && ctx.state.phase === "lobby" && !ctx.state.lobbyReached) {
                ctx.state.lobbyReached = true;
                AuthoredStrikeCommon.presentation(ctx, "seq_d_lobby_dark_s01");
                changed = true;
            } else if (event.name === "south" && ctx.state.lobbyReached && !ctx.state.southReached) {
                ctx.state.southReached = true;
                changed = true;
            } else if (event.name === "north" && ctx.state.southReached && !ctx.state.northReached) {
                ctx.state.northReached = true;
                changed = true;
            }
        } else if (ctx.state.scene === "subway" && ctx.state.scanScanned && ctx.state.northCleared && ctx.state.cyclopsDefeated &&
            event.name === "subway" && !ctx.state.subwayReached) {
            ctx.state.subwayReached = true;
            changed = true;
        }
        if (changed) restoreScene();
    });
    ctx.on("strike.interaction", function(event) {
        if (!common.accept(ctx.state, event)) return;
        if (ctx.state.scene === "battleground" && ctx.state.phase === "scan" && event.name === "scan" &&
            ctx.state.battlegroundReached && ctx.state.guardsCleared && !ctx.state.scanScanned) {
            ctx.state.scanScanned = true;
            AuthoredStrikeCommon.presentation(ctx, "seq_d_bg_obj_s01");
            choose("reach-lobby", "travel", "lobby");
        } else if (ctx.state.scene === "subway" && ctx.state.phase === "claim" && event.name === "claim" &&
            ctx.state.subwayReached && ctx.state.gatesCleared && ctx.state.subwayCleared && !ctx.state.claimScanned) {
            ctx.state.claimScanned = true;
            ctx.state.completed = true;
            ctx.state.phase = "mission_complete";
            effect("finished");
            AuthoredStrikeCommon.presentation(ctx, "seq_d_subway_obj_s01");
            ctx.emit("activity.complete", {id: "rising-tide"});
        }
    });
    ctx.on("strike.squad", function(event) {
        var stage = ctx.state.phase === "guards" ? "guards" : ctx.state.phase === "south" ? "south" :
            ctx.state.phase === "north" ? "north" : ctx.state.scene === "subway" && ctx.state.subwayReached ? "subway" : "";
        if (!stage || groups[stage].indexOf(event.name) < 0 || !common.observeSquad(ctx, event)) return;
        ctx.state.clearedGroups[event.name] = true;
        // South is real navigation with optional combat. Its respawning/cloud
        // producers do not become invented story completion gates.
        if (stage === "south" || !cleared(stage)) return;
        if (stage === "guards") ctx.state.guardsCleared = true;
        else if (stage === "north") ctx.state.northCleared = true;
        else ctx.state.subwayCleared = true;
        restoreScene();
    });
    function cyclops(event, killed) {
        if (ctx.state.scene !== "lobby" || ctx.state.phase !== "north" || event.name !== "cyclops" || !common.accept(ctx.state, event)) return;
        if (killed) common.observeKill(ctx.state, event);
        else common.observeActor(ctx.state, event);
        if (!common.actorDead(ctx.state, "cyclops") || ctx.state.cyclopsDefeated) return;
        ctx.state.cyclopsDefeated = true;
        ctx.state.clearedActors.cyclops = true;
        restoreScene();
    }
    ctx.on("strike.actor", function(event) {
        if (event.name === "cyclops") {
            cyclops(event, false);
            return;
        }
        // The shared finite collector needs each gate's fresh native getters.
        // Observation does not assign an indistinguishable terminal or credit.
        if (ctx.state.scene === "subway" && ctx.state.subwayReached && !ctx.state.gatesCleared &&
            ["gate-1", "gate-2", "gate-3", "gate-4", "gate-5"].indexOf(event.name) >= 0 && common.accept(ctx.state, event)) {
            common.observeActor(ctx.state, event);
        }
    });
    ctx.on("strike.actor.killed", function(event) { cyclops(event, true); });
    ctx.on("strike.actor.cohort.dead", function(event) {
        if (!common.accept(ctx.state, event) || !event.trusted || event.id !== "transfer-gates" ||
            ctx.state.scene !== "subway" || !ctx.state.subwayReached || ctx.state.gatesCleared) return;
        ctx.state.gatesCleared = true;
        ["gate-1", "gate-2", "gate-3", "gate-4", "gate-5"].forEach(function(id) { ctx.state.clearedActors[id] = true; });
        restoreScene();
    });
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
        ctx.state.needsRestore = true;
        ctx.state.sceneToRestore = ctx.state.scene;
        ctx.state.scene = "";
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat)) MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        // Preserve the original phase scope when replaying unstamped journals.
        var legacyPhase = ["south", "north", "subway", "clear-vex"].indexOf(ctx.state.phase) >= 0;
        if (MissionCommon.isCheckpointWipe(event) && (event.checkpointWipe !== undefined || legacyPhase) && ["lobby", "reach-south", "south", "north", "reach-subway", "subway", "clear-vex", "claim"].indexOf(ctx.state.phase) >= 0) MissionCommon.interruptCheckpoint(ctx.state, event);
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
        restoreScene(true);
    });
    ctx.on("player.respawned", function(event) {
        if (!ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (event.checkpointCancelled === true) return;
        common.restartObservations(ctx.state);
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id: "rising-tide"});
    });
})
