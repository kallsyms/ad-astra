(function(ctx) {
    var common = AuthoredStrikeCommon;
    var groups = {
        hall:["sq_hall_trooper_a", "sq_hall_trooper_b", "sq_hall_knight_a", "sq_hall_knight_b",
              "sq_hall_thrall_a", "sq_hall_thrall_b", "sq_hall_thrall_c"],
        control:["sq_control_knight", "sq_control_thrall", "sq_control_thrall2", "sq_control_trooper_a", "sq_control_trooper_b"],
        intro:["sq_minions_init_thrall", "sq_minions_init_thrall_1", "sq_minions_init_thrall_2",
               "sq_minions_init_thrall_3", "sq_minions_init_thrall_4", "sq_minions_init_thrall_5"]
    };
    function portals(first, end) {
        var names = [];
        for (var portal = first; portal < end; portal++) {
            ["wizard", "a", "b", "c", "d"].forEach(function(kind) {
                names.push("sq_minions_" + kind + portal);
            });
        }
        return names;
    }
    groups["wave-1"] = portals(0, 1);
    groups["wave-2"] = portals(1, 3);
    groups["wave-3"] = portals(3, 6);
    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
    function objective(id) { ctx.emit("objective.activate", {id:id}); }
    function cleared(id) {
        return groups[id].every(function(name) {
            return ctx.state.squads[name] && ctx.state.squads[name].cleared === true;
        });
    }
    function rememberUnavailableActor() {
        var name = ctx.state.phase === "intro" && !ctx.state.omnigulRetreated ? "omnigul" :
            ctx.state.phase === "boss" && !ctx.state.completed ? "might" : "";
        var actor = name && ctx.state.actors[name];
        if (!actor || !Number.isInteger(actor.generation) || actor.generation <= 0 ||
            actor.generation !== actor.authorityGeneration || actor.retired !== true || actor.bodyVitality !== 0) return;
        // Retired zero alone never earns death. If its proof is invalidated,
        // refight this unavailable actor rather than retaining an exhausted life.
        if (!ctx.state.actorRecoveryPending) ctx.state.actorRecoveryPending = {};
        ctx.state.actorRecoveryPending[name] = true;
    }
    function restoreScene() {
        if (ctx.state.scene === "bunker" || ctx.state.scene === "vault" && ctx.state.bunkerOpened) {
            ctx.state.musicEarned = true;
        }
        if (ctx.state.scene === "bunker") {
            ctx.state.phase = ctx.state.bunkerOpened ? "bunker-open" : "bunker";
            effect(ctx.state.phase);
            objective(ctx.state.bunkerOpened ? "vault" : "bunker");
            common.presentation(ctx, "bunker-music");
        } else if (ctx.state.scene === "vault" && ctx.state.bunkerOpened) {
            ctx.state.phase = !ctx.state.hallCleared ? "hall" : !ctx.state.controlCleared ? "control" :
                !ctx.state.consoleActivated ? "console" : !ctx.state.introCleared ? "intro" :
                ctx.state.wavesCleared < 3 ? "wave-" + (ctx.state.wavesCleared + 1) : "boss";
            if (!ctx.state.hallCleared) common.presentation(ctx, "hive-entry");
            if (ctx.state.omnigulRetreated) effect("retreat");
            effect(ctx.state.phase);
            if (ctx.state.actorRecoveryPending) {
                var recovery = ctx.state.phase === "intro" ? "omnigul" : ctx.state.phase === "boss" ? "might" : "";
                if (recovery && ctx.state.actorRecoveryPending[recovery]) {
                    effect("recover-" + recovery);
                    delete ctx.state.actorRecoveryPending[recovery];
                }
            }
            objective(ctx.state.phase === "boss" ? "might" : ctx.state.consoleActivated ? "defend" : "console");
        } else {
            ctx.state.phase = "travel";
            objective(ctx.state.bunkerOpened ? "vault" : "bunker");
        }
        effect("music-state");
    }
    function advanceIntro() {
        if (ctx.state.phase !== "intro" || !ctx.state.omnigulRetreated || !cleared("intro")) return;
        ctx.state.introCleared = true;
        ctx.state.phase = "wave-1";
        effect("wave-1");
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.ready = false;
        ctx.state.bunkerOpened = false;
        ctx.state.hallCleared = false;
        ctx.state.controlCleared = false;
        ctx.state.consoleActivated = false;
        ctx.state.omnigulRetreated = false;
        ctx.state.introCleared = false;
        ctx.state.wavesCleared = 0;
        ctx.state.musicEarned = false;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.ready || ctx.state.completed) return;
        ctx.state.ready = true;
        restoreScene();
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch || event.observationEpoch !== ctx.state.observationEpoch ||
            event.id === ctx.state.scene && !ctx.state.needsRestore) return;
        var initialAdmission = !ctx.state.scene && ctx.state.sceneEpoch === 0;
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else common.enterScene(ctx.state, event.id);
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        restoreScene();
        if (initialAdmission && (event.id === "route-6" || event.id === "route-7") && !ctx.state.bunkerOpened) {
            common.presentation(ctx, "landing");
        }
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event)) return;
        if (ctx.state.scene === "bunker" && ctx.state.phase === "bunker" && event.name === "bunker_approach") {
            ctx.state.bunkerOpened = true;
            common.presentation(ctx, "bunker-open");
            ctx.state.phase = "bunker-open";
            effect("bunker-open");
            objective("vault");
        } else if (ctx.state.scene === "vault" && ctx.state.phase === "console" &&
                   ctx.state.controlCleared && event.name === "console_approach") {
            ctx.state.consoleActivated = true;
            effect("music-state");
            common.presentation(ctx, "activate");
            ctx.state.phase = "intro";
            effect("intro");
            objective("defend");
        }
    });
    ctx.on("strike.squad", function(event) {
        if (!common.accept(ctx.state, event)) return;
        var phase = ctx.state.phase;
        if (!groups[phase] || groups[phase].indexOf(event.name) < 0 || !common.observeSquad(ctx, event)) return;
        if (!cleared(phase)) return;
        if (phase === "hall") {
            ctx.state.hallCleared = true;
            common.presentation(ctx, "controls");
            ctx.state.phase = "control";
            effect("control");
        } else if (phase === "control") {
            ctx.state.controlCleared = true;
            ctx.state.phase = "console";
            effect("console");
        } else if (phase === "intro") {
            advanceIntro();
        } else {
            ctx.state.wavesCleared++;
            ctx.state.phase = ctx.state.wavesCleared < 3 ? "wave-" + (ctx.state.wavesCleared + 1) : "boss";
            effect(ctx.state.phase);
            if (ctx.state.phase === "boss") objective("might");
        }
    });
    function actor(event, killed) {
        if (!common.accept(ctx.state, event)) return;
        if (killed) common.observeKill(ctx.state, event);
        else common.observeActor(ctx.state, event);
        if (event.name === "omnigul" && ctx.state.scene === "vault" && ctx.state.phase === "intro" &&
            !ctx.state.omnigulRetreated) {
            var observed = ctx.state.actors.omnigul;
            if (!killed && observed && observed.boundWitness && !observed.retired && observed.bodyVitality > 0) common.presentation(ctx, "omnigul");
            // Guide damage makes Omnigul retreat. <=10 is an explicit
            // reconstructed quantized threshold, not a decoded retail script.
            if (common.actorDead(ctx.state, "omnigul") || observed && observed.boundWitness &&
                !observed.retired && observed.bodyVitality <= 10) {
                ctx.state.omnigulRetreated = true;
                effect("retreat");
                advanceIntro();
            }
            return;
        }
        if (event.name !== "might" || ctx.state.scene !== "vault" || ctx.state.phase !== "boss" ||
            ctx.state.wavesCleared !== 3 || !common.actorDead(ctx.state, "might")) return;
        ctx.state.completed = true;
        effect("music-stop");
        ctx.state.phase = "mission_complete";
        effect("finished");
        common.presentation(ctx, "finished");
        ctx.emit("activity.complete", {id:"siege-warmind"});
    }
    ctx.on("strike.actor", function(event) { actor(event, false); });
    ctx.on("strike.actor.killed", function(event) { actor(event, true); });
    ctx.on("strike.observation.restarted", function() {
        rememberUnavailableActor();
        common.restartObservations(ctx.state);
        ctx.state.needsRestore = true;
        ctx.state.sceneToRestore = ctx.state.scene;
        ctx.state.scene = "";
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (MissionCommon.isCheckpointWipe(event) && MissionCommon.checkpointScene(ctx.state, event) === "vault" &&
            MissionCommon.interruptCheckpoint(ctx.state, event) && event.checkpointWipe !== true) effect("music-stop");
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        effect("music-stop");
        common.retry(ctx.state);
        restoreScene();
    });
    ctx.on("player.respawned", function(event) {
        event = event || {};
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (event.checkpointCancelled === true) return;
        rememberUnavailableActor();
        common.restartObservations(ctx.state);
        restoreScene();
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"siege-warmind"});
    });
})
