(function(ctx) {
    function present(id) { MissionCommon.presentation(ctx, id); }
    var common = AuthoredStrikeCommon;
    var approach = ["sq_repair_resident_anchor1"];
    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
    function objective(id) { ctx.emit("objective.activate", {id:id}); }
    function updateMusic(restore) {
        // Video/music evidence supports the Valus encounter boundary. The
        // Retained allowed bits 4 and 8 share one authored predicate. Native
        // highest-eligible priority favours 8; allowing both does not request
        // a playlist mix or establish a health transition.
        var mode = !ctx.state.completed && !ctx.state.interrupted &&
            ctx.state.scene === "land-tank" && ctx.state.phase === "valus" ? "valus" : "stop";
        if (ctx.state.musicMode === mode && !restore) return;
        ctx.state.musicMode = mode;
        effect("music/" + mode);
    }
    function startGoliath() {
        ctx.state.phase = "goliath";
        effect("goliath");
        objective("goliath");
    }
    function enterEncounter() {
        if (ctx.state.scene === "mesa" && !ctx.state.garageScanned) {
            ctx.state.phase = "garage";
            effect("garage");
            objective("garage");
        } else if (ctx.state.scene === "iron-line" && ctx.state.garageScanned) {
            effect("iron-line");
            ctx.state.phase = "travel";
            objective(ctx.state.goliathDead ? "land-tank" : "outpost");
        } else if (ctx.state.scene === "trenchworks" && ctx.state.garageScanned) {
            if (ctx.state.goliathDead) {
                ctx.state.phase = "travel";
                objective("land-tank");
            } else if (ctx.state.guardsDead["guard-1"] && ctx.state.guardsDead["guard-2"] && ctx.state.guardsDead["guard-3"]) {
                startGoliath();
            } else {
                ctx.state.phase = "guards";
                effect(ctx.state.guardsDead["guard-1"] ? "restore-guards" : "first-guard");
                objective("guards");
            }
        } else if (ctx.state.scene === "land-tank" && ctx.state.goliathDead) {
            // Unloading this map ends a partial Valus attempt. Earned guards
            // and the outdoor Goliath remain cleared within this run.
            ctx.state.phase = "clear-arena";
            ctx.state.reinforcementRound = 0;
            ctx.state.clearedApproach = {};
            effect("land-tank");
            objective("land-tank");
        }
        updateMusic();
    }
    function observeDeath(name) {
        if (!common.actorDead(ctx.state, name)) return;
        if (ctx.state.phase === "guards" && ["guard-2", "guard-3"].indexOf(name) >= 0 &&
            ctx.state.guardsDead["guard-1"] && !ctx.state.guardsDead[name]) {
            ctx.state.guardsDead[name] = true;
            if (ctx.state.guardsDead["guard-2"] && ctx.state.guardsDead["guard-3"]) startGoliath();
        } else if (ctx.state.phase === "goliath" && name === "goliath") {
            ctx.state.goliathDead = true;
            ctx.state.phase = "travel";
            objective("land-tank");
        } else if (ctx.state.phase === "valus" && name === "valus") {
            ctx.state.completed = true;
            ctx.state.phase = "mission_complete";
            effect("valus-finished");
            updateMusic();
            present("complete");
            ctx.emit("activity.complete", {id:"cerberus-vae-iii"});
        }
    }
    function actorAdmitted(name) {
        return (ctx.state.phase === "guards" && ctx.state.scene === "trenchworks" &&
            ctx.state.guardsDead["guard-1"] && ["guard-2", "guard-3"].indexOf(name) >= 0) ||
            (ctx.state.phase === "goliath" && ctx.state.scene === "trenchworks" && name === "goliath") ||
            (ctx.state.phase === "valus" && ctx.state.scene === "land-tank" && name === "valus");
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.garageScanned = false;
        ctx.state.guardsDead = {};
        ctx.state.goliathDead = false;
        ctx.state.reinforcementRound = 0;
        ctx.state.clearedApproach = {};
        ctx.state.musicMode = "stop";
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "travel";
        ctx.state.presentationArrivalPending = true;
        objective("garage");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch || event.id === ctx.state.scene) return;
        common.enterScene(ctx.state, event.id);
        enterEncounter();
        if (ctx.state.presentationArrivalPending) {
            present("arrival");
            delete ctx.state.presentationArrivalPending;
        }
    });
    ctx.on("strike.interaction", function(event) {
        if (ctx.state.phase !== "garage" || ctx.state.scene !== "mesa" ||
            event.name !== "garage" || !common.accept(ctx.state, event)) return;
        ctx.state.garageScanned = true;
        ctx.state.phase = "travel";
        effect("garage-finished");
        objective("outpost");
    });
    ctx.on("strike.squad", function(event) {
        if (ctx.state.scene === "trenchworks" && ctx.state.phase === "guards" &&
            event.name === "guard-1" && !ctx.state.guardsDead["guard-1"]) {
            if (!common.observeSquad(ctx, event)) return;
            ctx.state.guardsDead["guard-1"] = true;
            effect("remaining-guards");
        } else if (ctx.state.scene === "land-tank" && ctx.state.phase === "clear-arena" &&
            approach.indexOf(event.name) >= 0) {
            if (!common.observeSquad(ctx, event)) return;
            ctx.state.clearedApproach[event.name] = true;
            if (!approach.every(function(name) { return ctx.state.clearedApproach[name]; })) return;
            ctx.state.phase = "valus";
            effect("valus");
            objective("valus");
            updateMusic();
        } else if (typeof event.name === "string" && event.name.indexOf("optional:") === 0) {
            common.observeSquad(ctx, event);
        }
    });
    ctx.on("strike.actor", function(event) {
        if (!actorAdmitted(event.name)) return;
        var vitality = common.observeActor(ctx.state, event);
        if (ctx.state.phase === "valus" && event.name === "valus" && vitality !== null && vitality > 0) {
            // These are coarse native vitality observations. Reinforcement
            // grouping and thresholds are normal-mode reconstruction policy.
            var round = vitality <= 5 ? 2 : vitality <= 10 ? 1 : 0;
            while (ctx.state.reinforcementRound < round) {
                ctx.state.reinforcementRound++;
                effect("valus-reinforcements-" + ctx.state.reinforcementRound);
            }
        }
        observeDeath(event.name);
    });
    ctx.on("strike.actor.killed", function(event) {
        if (!actorAdmitted(event.name)) return;
        common.observeKill(ctx.state, event);
        observeDeath(event.name);
    });
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
        updateMusic(true);
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (ctx.state.completed || !ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
        enterEncounter();
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (MissionCommon.isCheckpointWipe(event) &&
            (["guards", "goliath", "clear-arena", "valus"].indexOf(ctx.state.phase) >= 0 ||
                event.checkpointWipe === true && MissionCommon.checkpointScene(ctx.state, event) === "trenchworks" && ctx.state.phase === "travel" && ctx.state.goliathDead)) {
            if (MissionCommon.interruptCheckpoint(ctx.state, event) && event.checkpointWipe !== true)
                updateMusic(); // Modern proposals retain playback until the retry commits.
        }
    });
    ctx.on("player.respawned", function(event) {
        if (event.checkpointCancelled === true) {
            if (event.scene === MissionCommon.checkpointScene(ctx.state) && event.epoch === ctx.state.sceneEpoch) {
                MissionCommon.finishCheckpointCancellation(ctx.state, event);
                ctx.state.interrupted = false;
                updateMusic();
            }
            return;
        }
        if (event.scene === MissionCommon.checkpointScene(ctx.state) && event.epoch === ctx.state.sceneEpoch && ctx.state.interrupted) {
            MissionCommon.finishCheckpointCancellation(ctx.state, event);
            ctx.state.interrupted = false;
            common.restartObservations(ctx.state);
            updateMusic();
        }
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"cerberus-vae-iii"});
    });
})
