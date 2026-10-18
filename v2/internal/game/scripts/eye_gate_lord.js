(function(ctx) {
    var common = AuthoredStrikeCommon;
    var gates = ["gate-pocket", "gate-01", "gate-02", "gate-03", "gate-05", "gate-06"];
    function effect(id) { ctx.emit("encounter.activate", {id: id}); }
    function objective(id) { ctx.emit("objective.activate", {id: id}); }
    function allGatesCleared() {
        return ctx.state.gatesCleared === true;
    }
    function restoreScene() {
        if (!ctx.state.scanned) {
            ctx.state.phase = ctx.state.scene === "citadel" ?
                (ctx.state.clearedGroups["conflux-guards"] ? "scan-node" : "clear-conflux") : "reach-node";
            effect(ctx.state.scene === "citadel" ? "citadel" : "travel");
            objective("scan-node");
        } else if (!ctx.state.campusCleared) {
            ctx.state.phase = ctx.state.scene === "campus" ? "clear-campus" : "find-steps";
            effect(ctx.state.scene === "campus" ? "campus" : "travel");
            objective("find-steps");
        } else if (!ctx.state.summoned) {
            ctx.state.phase = ctx.state.scene === "steps" ?
                (ctx.state.topReached ? "summon" : "ascend-steps") : "find-steps";
            effect(ctx.state.scene === "steps" ? (ctx.state.topReached ? "summon" : "steps") : "travel");
            objective(ctx.state.topReached ? "summon" : "ascend-steps");
        } else {
            ctx.state.phase = "kill-gate-lord";
            effect(ctx.state.scene === "steps" ? "boss" : "travel");
            objective("kill-gate-lord");
        }
        if (ctx.state.scene === "steps" && ctx.state.campusCleared && !ctx.state.summoned) {
            if (ctx.state.stepsMidReached) effect("steps-mid");
            if (ctx.state.stepsTopReached) effect("steps-top");
        }
    }
    function advance() {
        if (ctx.state.scene === "campus" && ctx.state.phase === "clear-campus" &&
            allGatesCleared() && ctx.state.clearedGroups["hydra"]) {
            ctx.state.campusCleared = true;
            effect("finished");
            ctx.state.phase = "find-steps";
            objective("ascend-steps");
        } else if (ctx.state.scene === "steps" && ctx.state.phase === "kill-gate-lord" &&
                   ctx.state.clearedActors.zydron) {
            ctx.state.completed = true;
            ctx.state.phase = "mission_complete";
            effect("finished");
            ctx.emit("activity.complete", {id: "eye-of-a-gate-lord"});
            ctx.emit("strike.quest.credit", {id: "eye-of-a-gate-lord.complete"});
        }
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.clearedGroups = {};
        ctx.state.clearedActors = {};
        ctx.state.scanned = false;
        ctx.state.campusCleared = false;
        ctx.state.gatesCleared = false;
        ctx.state.topReached = false;
        ctx.state.summoned = false;
        ctx.state.stepsMidReached = false;
        ctx.state.stepsTopReached = false;
        ctx.state.monitorSequence = 0;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.completed) return;
        common.enterScene(ctx.state, "headlands");
        restoreScene();
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch || event.observationEpoch !== ctx.state.observationEpoch) return;
        if (event.id === ctx.state.scene && !ctx.state.needsRestore) return;
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else common.enterScene(ctx.state, event.id);
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        restoreScene();
    });
    ctx.on("strike.interaction", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "citadel" || ctx.state.phase !== "scan-node" ||
            !ctx.state.clearedGroups["conflux-guards"] || event.name !== "scan-node" || event.token !== 0xaf82b1e0 || !Number.isInteger(event.serial) || event.serial <= 0 ||
            !Number.isInteger(event.authorityGeneration) || event.authorityGeneration <= 0) return;
        ctx.state.scanned = true;
        // Retail scan input starts this acknowledgement. The later route
        // instruction has a separate, still unresolved producer.
        AuthoredStrikeCommon.presentation(ctx, "md_vn07_010_40");
        ctx.state.phase = "find-steps";
        effect("travel");
        objective("find-steps");
    });
    ctx.on("strike.squad", function(event) {
        var approachFlag = event.name === "optional:sq_mid_hill_snipers" ? "stepsMidReached" :
            event.name === "optional:sq_top_hill01" ? "stepsTopReached" : "";
        if (approachFlag && ctx.state.scene === "steps" && ctx.state.campusCleared && !ctx.state.summoned &&
            ctx.state[approachFlag] && ["ascend-steps", "summon"].indexOf(ctx.state.phase) >= 0) {
            if (common.observeSquad(ctx, event)) ctx.state.clearedGroups[event.name.substring(9)] = true;
            return;
        }
        var expected = ctx.state.scene === "citadel" && ctx.state.phase === "clear-conflux" ? "conflux-guards" :
            ctx.state.scene === "campus" && ctx.state.phase === "clear-campus" ? "hydra" : "";
        if (!expected || event.name !== expected || !common.observeSquad(ctx, event)) return;
        ctx.state.clearedGroups[event.name] = true;
        if (event.name === "conflux-guards") restoreScene();
        advance();
    });
    function actor(event, killed) {
        var expected = ctx.state.scene === "campus" && ctx.state.phase === "clear-campus" ? gates :
            ctx.state.scene === "steps" && ctx.state.phase === "kill-gate-lord" ? ["zydron"] : [];
        if (expected.indexOf(event.name) < 0 || !common.accept(ctx.state, event)) return;
        if (killed) common.observeKill(ctx.state, event);
        else common.observeActor(ctx.state, event);
        if (common.actorDead(ctx.state, event.name)) ctx.state.clearedActors[event.name] = true;
        advance();
    }
    ctx.on("strike.actor", function(event) { actor(event, false); });
    ctx.on("strike.actor.killed", function(event) { actor(event, true); });
    ctx.on("strike.actor.cohort.dead", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "campus" || ctx.state.phase !== "clear-campus" ||
            event.id !== "transfer-gates" || event.trusted !== true ||
            !Number.isInteger(event.authorityGeneration) || event.authorityGeneration <= 0 ||
            !Array.isArray(event.terminalSerials) || event.terminalSerials.length !== gates.length ||
            !event.actors || gates.some(function(name) { return !event.actors[name]; })) return;
        var serials = {};
        for (var i = 0; i < event.terminalSerials.length; i++) {
            var serial = event.terminalSerials[i];
            if (!Number.isInteger(serial) || serial <= 0 || serial > 4294967295 || serials[serial]) return;
            serials[serial] = true;
        }
        for (var j = 0; j < gates.length; j++) {
            var proof = event.actors[gates[j]];
            if (proof.generation !== event.authorityGeneration || !Number.isInteger(proof.liveSequence) ||
                proof.liveSequence <= 0 || !Number.isInteger(proof.retiredZeroSequence) ||
                proof.retiredZeroSequence <= proof.liveSequence) return;
        }
        // The adapter proves this finite group; it does not assign a repeated
        // combat-report identity to a particular gate or invent player kills.
        ctx.state.gatesCleared = true;
        advance();
    });
    ctx.on("strike.trigger", function(event) {
        if (common.accept(ctx.state, event) && ctx.state.scene === "steps" && ctx.state.campusCleared && !ctx.state.summoned &&
            ["ascend-steps", "summon"].indexOf(ctx.state.phase) >= 0) {
            if (event.name === "steps-mid" && !ctx.state.stepsMidReached) {
                ctx.state.stepsMidReached = true;
                effect("steps-mid");
                return;
            }
            if (event.name === "steps-top" && !ctx.state.stepsTopReached) {
                ctx.state.stepsTopReached = true;
                effect("steps-top");
                return;
            }
        }
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "steps" || !ctx.state.campusCleared ||
            ctx.state.phase !== "ascend-steps" || event.name !== "top-stairs") return;
        ctx.state.topReached = true;
        ctx.state.monitorSequence = 0;
        restoreScene();
    });
    ctx.on("strike.monitor", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "steps" || ctx.state.phase !== "summon" ||
            !ctx.state.topReached || event.name !== "pillar" || !Number.isInteger(event.sequence) ||
            event.sequence <= ctx.state.monitorSequence) return;
        ctx.state.monitorSequence = event.sequence;
        // Native AllMatched may describe an empty participant filter.
        if (!Number.isInteger(event.count) || event.count <= 0) return;
        ctx.state.summoned = true;
        AuthoredStrikeCommon.presentation(ctx, "md_vn07_020_80");
        restoreScene();
    });
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
        ctx.state.monitorSequence = 0;
        ctx.state.needsRestore = true;
        ctx.state.sceneToRestore = ctx.state.scene;
        ctx.state.scene = "";
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat)) MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (MissionCommon.isCheckpointWipe(event)) MissionCommon.interruptCheckpoint(ctx.state, event);
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
        ctx.state.monitorSequence = 0;
        restoreScene();
    });
    ctx.on("player.respawned", function(event) {
        if (!ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (event.checkpointCancelled === true) return;
        common.restartObservations(ctx.state);
        ctx.state.monitorSequence = 0;
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id: "eye-of-a-gate-lord"});
    });
})
