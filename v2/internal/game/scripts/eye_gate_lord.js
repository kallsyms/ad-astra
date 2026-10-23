(function(ctx) {
    var common = AuthoredStrikeCommon;
    var gates = ["gate-pocket", "gate-01", "gate-02", "gate-03", "gate-05", "gate-06"];
    function effect(id) { ctx.emit("encounter.activate", {id: id}); }
    function objective(id) { ctx.emit("objective.activate", {id: id}); }
    function allGatesCleared() {
        return ctx.state.gatesCleared === true;
    }
    function loseGateProof() {
        if (ctx.state.scene === "campus" && ctx.state.scanned && !ctx.state.campusCleared && !ctx.state.gatesCleared)
            ctx.state.gateRecoveryPending = true;
    }
    function cohort(id, restart) { effect((restart ? "restart/" : "resume/") + id); }
    function music(owner, mask, refresh) {
        if (!refresh && ctx.state.musicOwner === owner && ctx.state.musicMask === mask) return;
        ctx.state.musicOwner = owner;
        ctx.state.musicMask = mask;
        effect("music/" + (owner === "steps" ? (mask === 4 ? "boss" : "ascent") : owner));
    }
    function refreshMusic() {
        if (ctx.state.interrupted || !ctx.state.scene) return;
        if (ctx.state.clearedActors.zydron === true) { music("stop", 0); return; }
        if (ctx.state.scene === "campus" && ctx.state.scanned && !ctx.state.campusCleared) music("campus", 2, true);
        else if (ctx.state.scene === "steps" && ctx.state.campusCleared) music("steps", ctx.state.summoned ? 4 : 2, true);
        else if (ctx.state.musicOwner !== "intro" || ctx.state.scene !== "headlands") music("stop", 0);
        // A finite intro is emitted only by the fresh landing. Refresh does
        // not reintroduce it if a replacement has no retained sequence age.
    }
    function releaseMusicForRetry() {
        if (ctx.state.musicOwner === "intro") music("stop", 0);
        else effect("music/stop");
    }
    function restoreScene(restart) {
        if (!ctx.state.scanned) {
            ctx.state.phase = ctx.state.scene === "citadel" ?
                (ctx.state.clearedGroups["conflux-guards"] ? "scan-node" : "clear-conflux") : "reach-node";
            cohort(ctx.state.scene === "citadel" ? "citadel" : "travel", restart);
            objective("scan-node");
        } else if (!ctx.state.campusCleared) {
            ctx.state.phase = ctx.state.scene === "campus" ? "clear-campus" : "find-steps";
            var campusCohort = "campus";
            if (ctx.state.scene === "campus" && ctx.state.gateRecoveryPending === true && !ctx.state.gatesCleared) {
                // Native gate terminals share one identity. A new observer
                // cannot recover which gates died from a discarded partial
                // proof, so only that unsatisfied finite group refights.
                if (!restart) campusCohort = "campus-gate-recovery";
                ctx.state.gateRecoveryPending = false;
            }
            cohort(ctx.state.scene === "campus" ? campusCohort : "travel", restart);
            objective("find-steps");
        } else if (!ctx.state.summoned) {
            ctx.state.phase = ctx.state.scene === "steps" ?
                (ctx.state.topReached ? "summon" : "ascend-steps") : "find-steps";
            cohort(ctx.state.scene === "steps" ? (ctx.state.topReached ? "summon" : "steps") : "travel", restart);
            objective(ctx.state.topReached ? "summon" : "ascend-steps");
        } else {
            ctx.state.phase = "kill-gate-lord";
            cohort(ctx.state.scene === "steps" ? "boss" : "travel", restart);
            objective("kill-gate-lord");
        }
        if (ctx.state.scene === "steps" && ctx.state.campusCleared && !ctx.state.summoned) {
            if (ctx.state.stepsMidReached) cohort("steps-mid", restart);
            if (ctx.state.stepsTopReached) cohort("steps-top", restart);
        }
        effect("presentation_triggers");
        refreshMusic();
        recoverRetiredRequiredActor();
    }
    function advance() {
        if (ctx.state.scene === "campus" && ctx.state.phase === "clear-campus" &&
            allGatesCleared() && ctx.state.clearedGroups["hydra"]) {
            ctx.state.campusCleared = true;
            music("stop", 0);
            effect("finished");
            ctx.state.phase = "find-steps";
            objective("ascend-steps");
        } else if (ctx.state.scene === "steps" && ctx.state.phase === "kill-gate-lord" &&
                   ctx.state.clearedActors.zydron) {
            ctx.state.completed = true;
            ctx.state.phase = "mission_complete";
            music("stop", 0);
            effect("finished");
            if (ctx.state.presentationVictoryOwned === true) common.presentation(ctx, "md_vn07_020_120");
            ctx.state.presentationVictoryOwned = false;
            effect("presentation_triggers");
            ctx.emit("activity.complete", {id: "eye-of-a-gate-lord"});
            ctx.emit("strike.quest.credit", {id: "eye-of-a-gate-lord.complete"});
        }
    }
    function rememberRetiredRequiredActor() {
        if (ctx.state.completed || ctx.state.scene !== "steps" || ctx.state.phase !== "kill-gate-lord" ||
            !(ctx.state.summoned) || ctx.state.clearedActors.zydron === true) return;
        var actor = ctx.state.actors && ctx.state.actors.zydron;
        // restartObservations removes generation/vitality, but a stale retired
        // boolean may remain. Only an explicit current lifetime can request it.
        if (actor && Number.isInteger(actor.generation) && actor.generation > 0 &&
            actor.generation === actor.authorityGeneration && actor.retired === true && actor.bodyVitality === 0)
            ctx.state.zydronRecoveryPending = true;
    }
    function recoverRetiredRequiredActor() {
        if (ctx.state.zydronRecoveryPending !== true || ctx.state.completed || ctx.state.scene !== "steps" ||
            ctx.state.phase !== "kill-gate-lord" || !(ctx.state.summoned) || ctx.state.clearedActors.zydron === true) return;
        // The durable command owns intent after this transaction commits.
        // Failed scheduling/writes retain its same immutable publication plan.
        effect("recover-zydron");
        delete ctx.state.zydronRecoveryPending;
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
        ctx.state.presentationFresh = true;
        ctx.state.presentationArrivalPending = true;
        ctx.state.musicOwner = "stop";
        ctx.state.musicMask = 0;
        ctx.state.gateRecoveryPending = false;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.completed || ctx.state.phase !== "loading") return;
        common.enterScene(ctx.state, "headlands");
        restoreScene();
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch || event.observationEpoch !== ctx.state.observationEpoch) return;
        if (event.id === "headlands" && ctx.state.scene === "headlands" && ctx.state.presentationArrivalPending === true) {
            ctx.state.presentationArrivalPending = false;
            common.presentation(ctx, "md_vn07_010_10");
            music("intro", 0);
        }
        if (event.id === ctx.state.scene && !ctx.state.needsRestore) return;
        if (event.id !== ctx.state.scene) { rememberRetiredRequiredActor(); loseGateProof(); }
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else common.enterScene(ctx.state, event.id);
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        if (event.id !== "headlands") ctx.state.presentationArrivalPending = false;
        if (event.id === "citadel" && ctx.state.presentationFresh === true && !ctx.state.scanned && !ctx.state.presentationCitadelDone) {
            ctx.state.presentationCitadelDone = true;
            common.presentation(ctx, "md_vn07_010_30");
        }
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
    ctx.on("strike.actor.cohort.terminal-receipt", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "campus" || ctx.state.phase !== "clear-campus" ||
            ctx.state.presentationFresh !== true || ctx.state.campusCleared || ctx.state.gatesCleared ||
            event.id !== "transfer-gates" || event.eligible !== true ||
            !Number.isInteger(event.serial) || event.serial <= 0 || event.serial > 4294967295) return;
        // A qualified terminal establishes progress without assigning its
        // shared combat identity to an individual gate. The existing finite
        // cohort proof still independently owns the all-six milestone.
        common.presentation(ctx, "md_vn07_020_50");
    });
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
        if (common.accept(ctx.state, event) && ctx.state.presentationFresh === true && !ctx.state.interrupted) {
            var line = "";
            if (ctx.state.scanned && !ctx.state.campusCleared && ["waking-ruins", "campus"].indexOf(ctx.state.scene) >= 0 && event.name === "narrative-campus-approach") line = "md_vn07_020_10";
            else if (ctx.state.phase === "clear-campus" && ctx.state.scene === "campus" && event.name === "narrative-gates") line = "md_vn07_020_20";
            else if (ctx.state.campusCleared && !ctx.state.summoned && ["campus", "steps"].indexOf(ctx.state.scene) >= 0 && event.name === "narrative-steps-approach") line = "md_vn07_020_60";
            else if (ctx.state.campusCleared && !ctx.state.summoned && ctx.state.scene === "steps" && event.name === "narrative-lower-steps") line = "md_vn07_020_70";
            if (line) {
                common.presentation(ctx, line);
                effect("presentation_triggers");
                return;
            }
        }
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
        if (ctx.state.presentationFresh === true) common.presentation(ctx, "md_vn07_020_100");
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
        ctx.state.presentationVictoryOwned = ctx.state.presentationFresh === true;
        AuthoredStrikeCommon.presentation(ctx, "md_vn07_020_80");
        restoreScene();
    });
    ctx.on("strike.observation.restarted", function() {
        loseGateProof();
        rememberRetiredRequiredActor();
        common.restartObservations(ctx.state);
        ctx.state.monitorSequence = 0;
        ctx.state.needsRestore = true;
        ctx.state.sceneToRestore = ctx.state.scene;
        ctx.state.scene = "";
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat)) MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (MissionCommon.isCheckpointWipe(event) && MissionCommon.interruptCheckpoint(ctx.state, event) && event.checkpointWipe === undefined) {
            // Historical journals interrupted immediately. Modern qualified
            // checkpointWipe is cancellable until beginCheckpointRetry.
            releaseMusicForRetry();
        }
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        releaseMusicForRetry();
        delete ctx.state.zydronRecoveryPending;
        common.retry(ctx.state);
        ctx.state.monitorSequence = 0;
        restoreScene(true);
    });
    ctx.on("player.respawned", function(event) {
        if (!ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (event.checkpointCancelled === true) { refreshMusic(); return; }
        loseGateProof();
        rememberRetiredRequiredActor();
        common.restartObservations(ctx.state);
        ctx.state.monitorSequence = 0;
        restoreScene();
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id: "eye-of-a-gate-lord"});
    });
})
