(function(ctx) {
    var common = AuthoredStrikeCommon;
    var groups = {
        captain: ["captain_squad", "dreg_squads[0]", "dreg_squads[1]"],
        "wave-1": ["enc_fa_drop_a._squad[0]", "enc_fa_drop_a._squad[1]", "enc_fa_drop_a._squad[2]", "enc_fa_drop_a._squad[3]"],
        "wave-2": ["enc_fa_drop_b._squad[0]", "enc_fa_drop_b._squad[1]", "enc_fa_drop_b._squad[2]"],
        "wave-3": ["enc_fa_drop_c._squad[0]", "enc_fa_drop_c._squad[1]", "enc_fa_drop_c._squad[2]"]
    };
    function effect(id) { ctx.emit("encounter.activate", {id: id}); }
    function objective(id) { ctx.emit("objective.activate", {id: id}); }
    function restore() {
        if (!ctx.state.breachReached) {
            ctx.state.phase = "reach-breach";
            effect(ctx.state.scene === "breach" ? "breach" : "travel");
            objective("breach");
        } else if (!ctx.state.highwayReached || ctx.state.scene !== "highway") {
            ctx.state.phase = "reach-highway";
            effect("highway-approach");
            objective("highway");
        } else if (!ctx.state.captainCleared) {
            ctx.state.phase = "captain";
            effect("captain");
            objective("captain");
        } else {
            ctx.state.phase = "wave-" + (ctx.state.wavesCleared + 1);
            effect(ctx.state.phase);
            objective("final-wave");
        }
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.breachReached = false;
        ctx.state.highwayReached = false;
        ctx.state.captainCleared = false;
        ctx.state.wavesCleared = 0;
        ctx.state.clearedGroups = {};
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "reach-breach";
        objective("breach");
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
        if (initialAdmission && event.id === "divide" &&
            !ctx.state.breachReached && !ctx.state.highwayReached) AuthoredStrikeCommon.presentation(ctx, "landing_dialog");
        restore();
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event)) return;
        if (event.name === "breach" && ctx.state.scene === "breach" &&
            ctx.state.phase === "reach-breach" && !ctx.state.breachReached) {
            ctx.state.breachReached = true;
            AuthoredStrikeCommon.presentation(ctx, "traps_dialog");
        } else if (event.name === "highway" && ctx.state.scene === "highway" &&
                   ctx.state.phase === "reach-highway" && ctx.state.breachReached && !ctx.state.highwayReached) {
            ctx.state.highwayReached = true;
            AuthoredStrikeCommon.presentation(ctx, "highway_enter_dialog");
        } else return;
        restore();
    });
    ctx.on("strike.squad", function(event) {
        var phase = ctx.state.phase;
        if (ctx.state.scene !== "highway" || !groups[phase] || groups[phase].indexOf(event.name) < 0 ||
            !common.observeSquad(ctx, event)) return;
        ctx.state.clearedGroups[event.name] = true;
        if (!groups[phase].every(function(name) { return ctx.state.clearedGroups[name] === true; })) return;
        if (phase === "captain") {
            ctx.state.captainCleared = true;
        } else {
            ctx.state.wavesCleared++;
            if (ctx.state.wavesCleared === 3) {
                ctx.state.completed = true;
                ctx.state.phase = "mission_complete";
                effect("finished");
                AuthoredStrikeCommon.presentation(ctx, "mission_done_dialog");
                ctx.emit("activity.complete", {id: "the-silent-fang"});
                ctx.emit("strike.quest.credit", {id: "the-silent-fang.complete"});
                return;
            }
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
        ctx.emit("activity.results", {id: "the-silent-fang"});
    });
})
