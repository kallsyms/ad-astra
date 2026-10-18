(function(ctx) {
    var common = AuthoredStrikeCommon;
    var barons = ["sq_boss_devils", "sq_boss_wolves", "sq_boss_kings"];

    function effect(id) { ctx.emit("encounter.activate", {id: id}); }
    function objective(id) { ctx.emit("objective.activate", {id: id}); }
    function restore() {
        if (!ctx.state.grottosReached) {
            ctx.state.phase = "reach-grottos";
            effect(ctx.state.scene === "grottos" ? "grottos" : "travel");
            objective("grottos");
        } else if (!ctx.state.servitorACleared) {
            ctx.state.phase = "servitor-a";
            effect(ctx.state.scene === "grottos" ? "servitor-a" : "travel");
            objective("servitor-a");
        } else if (!ctx.state.refineryReached) {
            ctx.state.phase = "reach-refinery";
            effect(ctx.state.scene === "refinery" ? "refinery" : "travel");
            objective("refinery");
        } else if (!ctx.state.servitorBCleared) {
            ctx.state.phase = "servitor-b";
            effect(ctx.state.scene === "refinery" ? "servitor-b" : "travel");
            objective("servitor-b");
        } else if (!ctx.state.kingsWatchReached) {
            ctx.state.phase = "reach-kings-watch";
            effect(ctx.state.scene === "kings-watch" ? "kings-watch" : "travel");
            objective("kings-watch");
        } else if (!ctx.state.baronsReached) {
            ctx.state.phase = "reach-barons";
            effect(ctx.state.scene === "kings-watch" ? "kings-watch" : "travel");
            objective("barons-approach");
        } else {
            ctx.state.phase = "barons";
            effect(ctx.state.scene === "kings-watch" ? "barons" : "travel");
            objective("barons");
        }
    }

    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.grottosReached = false;
        ctx.state.servitorACleared = false;
        ctx.state.refineryReached = false;
        ctx.state.servitorBCleared = false;
        ctx.state.kingsWatchReached = false;
        ctx.state.baronsReached = false;
        ctx.state.clearedGroups = {};
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "reach-grottos";
        objective("grottos");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch ||
            (event.id === ctx.state.scene && !ctx.state.needsRestore)) return;
        // A restored/advanced instance without an old cue journal has not
        // performed a new landing. Only the first ordinary admission owns it.
        var initialAdmission = ctx.state.scene === "" && ctx.state.sceneEpoch === 0 &&
            ctx.state.observationEpoch === 0 && ctx.state.needsRestore !== true;
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else common.enterScene(ctx.state, event.id);
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        if (initialAdmission && event.id === "grottos" &&
            !ctx.state.grottosReached && !ctx.state.servitorACleared) AuthoredStrikeCommon.presentation(ctx, "landing_dialog");
        if (event.id === "refinery" && ctx.state.servitorACleared && !ctx.state.refineryReached) {
            ctx.state.refineryReached = true;
            AuthoredStrikeCommon.presentation(ctx, "refinery_enter_dialog");
        }
        if (event.id === "kings-watch" && ctx.state.servitorBCleared && !ctx.state.kingsWatchReached) {
            ctx.state.kingsWatchReached = true;
            AuthoredStrikeCommon.presentation(ctx, "command_enter_dialog");
        }
        restore();
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event)) return;
        if (event.name === "grottos" && ctx.state.scene === "grottos" &&
            ctx.state.phase === "reach-grottos" && !ctx.state.grottosReached) {
            ctx.state.grottosReached = true;
            AuthoredStrikeCommon.presentation(ctx, "grotto_enter_dialog");
        } else if (event.name === "barons" && ctx.state.scene === "kings-watch" &&
                   ctx.state.phase === "reach-barons" && ctx.state.kingsWatchReached &&
                   ctx.state.servitorACleared && ctx.state.servitorBCleared && !ctx.state.baronsReached) {
            ctx.state.baronsReached = true;
        } else return;
        restore();
    });
    ctx.on("strike.squad", function(event) {
        var stage = ctx.state.phase;
        var servitorA = stage === "servitor-a" && ctx.state.scene === "grottos" && event.name === "servitor-a";
        var servitorB = stage === "servitor-b" && ctx.state.scene === "refinery" && event.name === "servitor-b";
        var baron = stage === "barons" && ctx.state.scene === "kings-watch" && barons.indexOf(event.name) >= 0;
        if ((!servitorA && !servitorB && !baron) || !common.observeSquad(ctx, event)) return;
        ctx.state.clearedGroups[event.name] = true;
        if (servitorA) {
            ctx.state.servitorACleared = true;
            AuthoredStrikeCommon.presentation(ctx, "servitor_a_done_dialog");
        } else if (servitorB) {
            ctx.state.servitorBCleared = true;
            AuthoredStrikeCommon.presentation(ctx, "servitor_b_done_dialog");
        }
        else if (barons.every(function(name) { return ctx.state.clearedGroups[name] === true; })) {
            ctx.state.completed = true;
            ctx.state.phase = "mission_complete";
            effect("finished");
            AuthoredStrikeCommon.presentation(ctx, "mission_done_dialog");
            ctx.emit("activity.complete", {id: "ruling-house"});
            ctx.emit("strike.quest.credit", {id: "ruling-house.complete"});
            return;
        }
        restore();
    });
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
        if (ctx.state.completed) return;
        ctx.state.needsRestore = true;
        ctx.state.sceneToRestore = ctx.state.scene;
        ctx.state.scene = "";
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (MissionCommon.isCheckpointWipe(event)) MissionCommon.interruptCheckpoint(ctx.state, event);
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
        restore();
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
        ctx.emit("activity.results", {id: "ruling-house"});
    });
})
