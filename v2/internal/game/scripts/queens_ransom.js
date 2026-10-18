(function(ctx) {
    var common = AuthoredStrikeCommon;
    var groups = {
        "lower-clear": ["sq_fallen_entrance", "sq_fallen_btm01", "sq_major_vandal_blade", "sq_vex_btm01", "sq_vex_btm03"],
        "upper-clear": ["sq_top_front01", "sq_captain"],
        servitors: ["sq_servitor01", "sq_servitor02"]
    };
    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
    function objective(id) { ctx.emit("objective.activate", {id:id}); }
    function activate(phase, goal) {
        ctx.state.phase = phase;
        effect(phase);
        objective(goal);
    }
    function allCleared(id) {
        return groups[id].every(function(name) { return ctx.state.clearedGroups[name] === true; });
    }
    function restore() {
        if (!ctx.state.lowerReached || ctx.state.scene !== "juncture" && !ctx.state.liftActivated) {
            activate("approach", "lower");
        } else if (!ctx.state.lowerCleared) {
            activate("lower-clear", "clear");
        } else if (!ctx.state.liftActivated) {
            activate("lift", "lift");
        } else if (ctx.state.scene !== "terminus" || !ctx.state.ascended) {
            activate("ascend", "ascend");
        } else if (!ctx.state.chasmCrossed) {
            activate("chasm", "chasm");
        } else if (!ctx.state.upperCleared) {
            activate("upper-clear", "boss");
        } else if (!ctx.state.bossReached) {
            activate("boss-approach", "boss");
        } else if (!ctx.state.servitorsCleared) {
            activate("servitors", "capture");
        } else {
            effect("skolas");
            if (ctx.state.captureRequested) activate("capture", "capture");
            else {
                ctx.state.phase = "damage-skolas";
                objective("capture");
            }
        }
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.lowerReached = false;
        ctx.state.lowerCleared = false;
        ctx.state.liftActivated = false;
        ctx.state.ascended = false;
        ctx.state.chasmCrossed = false;
        ctx.state.upperCleared = false;
        ctx.state.bossReached = false;
        ctx.state.servitorsCleared = false;
        ctx.state.captureRequested = false;
        ctx.state.clearedGroups = {};
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        objective("lower");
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
        if (initialAdmission && event.id === "ruins" &&
            !ctx.state.lowerReached && !ctx.state.liftActivated) AuthoredStrikeCommon.presentation(ctx, "landing_dialog");
        restore();
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event)) return;
        if (ctx.state.scene === "juncture" && event.name === "lower" && !ctx.state.lowerReached)
            ctx.state.lowerReached = true;
        else if (ctx.state.scene === "terminus" && ctx.state.liftActivated) {
            if (event.name === "ascend" && !ctx.state.ascended) {
                ctx.state.ascended = true;
                AuthoredStrikeCommon.presentation(ctx, "grav_enter_dialog");
            }
            else if (event.name === "chasm" && ctx.state.ascended && !ctx.state.chasmCrossed) {
                ctx.state.chasmCrossed = true;
                AuthoredStrikeCommon.presentation(ctx, "jump_end_dialog");
            }
            else if (event.name === "boss" && ctx.state.upperCleared && !ctx.state.bossReached) ctx.state.bossReached = true;
            else return;
        } else return;
        restore();
    });
    ctx.on("strike.object", function(event) {
        if (ctx.state.phase !== "lift" || ctx.state.scene !== "juncture" || event.name !== "lift") return;
        var object = common.observeObject(ctx.state, event);
        if (!object || !object.interactionAccepted) return;
        ctx.state.liftActivated = true;
        restore();
    });
    ctx.on("strike.squad", function(event) {
        var phase = ctx.state.phase;
        if (!common.accept(ctx.state, event) || !groups[phase] || groups[phase].indexOf(event.name) < 0) return;
        if (common.observeSquad(ctx, event)) ctx.state.clearedGroups[event.name] = true;
        if (!allCleared(phase)) return;
        if (phase === "lower-clear") ctx.state.lowerCleared = true;
        else if (phase === "upper-clear") ctx.state.upperCleared = true;
        else {
            ctx.state.servitorsCleared = true;
            AuthoredStrikeCommon.presentation(ctx, "skolas_spawn_dialog");
        }
        restore();
    });
    ctx.on("strike.actor", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "terminus" ||
            !ctx.state.servitorsCleared || event.name !== "skolas") return;
        var previous = ctx.state.actors.skolas;
        var previousSequence = previous && previous.sequence;
        var previousBody = previous && previous.bodyVitality;
        var previousGeneration = previous && previous.generation;
        var previousAuthority = previous && previous.authorityGeneration;
        var body = common.observeActor(ctx.state, event);
        var actor = ctx.state.actors.skolas;
        if (ctx.state.phase === "damage-skolas") {
            // Positive BODY<=3 is a reconstructed capture threshold. Require
            // a newer decline from a current bound value above that threshold;
            // a first low/default getter and an ordinary kill cannot capture.
            if (body === null || body <= 0 || body > 3 || !Number.isInteger(previousBody) || previousBody <= 3 ||
                previousGeneration !== event.authorityGeneration || previousAuthority !== event.authorityGeneration ||
                !Number.isInteger(previousSequence) || event.sequence <= previousSequence) return;
            ctx.state.captureRequested = true;
            activate("capture", "capture");
        } else if (ctx.state.phase === "capture" && actor && actor.boundWitness === true && actor.retired === true &&
            actor.generation === event.authorityGeneration && actor.sequence === event.sequence &&
            Number.isInteger(previousSequence) && event.sequence > previousSequence) {
            ctx.state.completed = true;
            ctx.state.phase = "complete";
            AuthoredStrikeCommon.presentation(ctx, "mission_done_dialog");
            ctx.emit("activity.complete", {id:"queens-ransom"});
            ctx.emit("strike.quest.credit", {id:"queens-ransom.complete"});
        }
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
        // Old journals had no Queen's Ransom retry handler; their solo deaths
        // must not gain new interruption behavior during replay.
        if (event.checkpointWipe !== undefined && MissionCommon.isCheckpointWipe(event) &&
            ((MissionCommon.checkpointScene(ctx.state, event) === "citadel" && ctx.state.phase === "approach") ||
             (MissionCommon.checkpointScene(ctx.state, event) === "juncture" && ["approach", "lower-clear", "lift", "ascend"].indexOf(ctx.state.phase) >= 0) ||
             (MissionCommon.checkpointScene(ctx.state, event) === "terminus" && ctx.state.liftActivated &&
              ["ascend", "chasm", "upper-clear", "boss-approach", "servitors", "damage-skolas", "capture"].indexOf(ctx.state.phase) >= 0)))
            MissionCommon.interruptCheckpoint(ctx.state, event);
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
        restore();
    });
    ctx.on("player.respawned", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (event.checkpointCancelled === true) return;
        common.restartObservations(ctx.state);
        restore();
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"queens-ransom"});
    });
})
