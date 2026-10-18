(function(ctx) {
    var common = AuthoredStrikeCommon;
    var required = {
        "outpost-wave-1": ["sq_taken_outpost_wave1_platform_major"],
        "outpost-wave-2": ["sq_taken_outpost_wave2_behind_major", "sq_taken_outpost_wave2_garage_major", "sq_taken_outpost_wave2_center_major"],
        "arena-wave-1": ["sq_taken_gatehouse_arena_stage1[0]", "sq_taken_gatehouse_arena_stage1[1]", "sq_taken_gatehouse_arena_stage1[2]", "sq_taken_gatehouse_arena_stage1[3]"],
        "arena-wave-2": ["sq_taken_gatehouse_arena_stage2[0]", "sq_taken_gatehouse_arena_stage2[1]", "sq_taken_gatehouse_arena_stage2[2]", "sq_taken_gatehouse_arena_stage2[3]"],
        "arena-wave-3": ["sq_taken_gatehouse_arena_stage3[0]", "sq_taken_gatehouse_arena_stage3[1]", "sq_taken_gatehouse_arena_stage3[2]", "sq_taken_gatehouse_arena_stage3[3]"],
        "taken-corridor": ["sq_tank_taken_upper", "sq_tank_taken_middle_right", "sq_tank_taken_middle_center", "sq_tank_taken_middle_left", "sq_tank_taken_middle_back", "sq_tank_taken_exit"],
        "clear-arena": ["sq_tank_taken_bossroom_anchor", "sq_tank_taken_bossroom_fodder", "sq_tank_cabal_bossroom_defenders"]
    };
    function objective(ctx, id) { ctx.emit("objective.activate", {id:id}); }
    function encounter(ctx, id) { ctx.emit("encounter.activate", {id:id}); }
    function begin(ctx, phase, presentation, population) {
        ctx.state.phase = phase;
        common.retry(ctx.state);
        objective(ctx, presentation);
        encounter(ctx, population || phase);
    }
    function lure(ctx, number) {
        ctx.state.arenaStage = number;
        begin(ctx, "arena-lure-" + number, "arena-scan");
    }
    function finish(ctx) {
        if (ctx.state.completed) return;
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        encounter(ctx, "valus-finished");
        MissionCommon.emitCombat(ctx, {}, MissionCommon.strikeCombat);
        ctx.emit("activity.complete", {id:"cerberus-vae-iii-taken"});
    }
    function allCleared(state, names) {
        return names.every(function(name) { return state.squads[name] && state.squads[name].cleared; });
    }
    function advanceSquads(ctx) {
        var state = ctx.state;
        var names = required[state.phase];
        if (!names || !allCleared(state, names)) return;
        if (state.phase === "outpost-wave-1") {
            state.outpostRound = 2;
            begin(ctx, "outpost-wave-2", "outpost-majors");
        } else if (state.phase === "outpost-wave-2") {
            state.outpostCleared = true;
            begin(ctx, "outpost-console", "outpost-console");
        } else if (state.phase.indexOf("arena-wave-") === 0) {
            var completed = state.arenaStage;
            state.arenaCleared = completed;
            if (completed < 3) lure(ctx, completed + 1);
            else begin(ctx, "gate-lord", "gate-lord");
        } else if (state.phase === "taken-corridor") {
            begin(ctx, "clear-arena", "valus");
        } else if (state.phase === "clear-arena") {
            state.reinforcementRound = 0;
            begin(ctx, "valus", "valus");
        }
    }
    function actors(ctx) {
        var state = ctx.state;
        if (state.phase === "gate-lord" && common.actorDead(state, "gate-lord")) {
            state.gateLordDead = true;
            state.phase = "travel";
            encounter(ctx, "gate-lord-finished");
            objective(ctx, "land-tank");
        } else if (state.phase === "valus" && common.actorDead(state, "valus")) finish(ctx);
    }
    function restore(ctx) {
        var state = ctx.state;
        if (!state.garageScanned) {
            state.phase = "garage";
            objective(ctx, "garage");
            if (state.scene === "mesa") encounter(ctx, "garage");
        } else if (state.scene === "iron-line") {
            objective(ctx, "outpost");
            encounter(ctx, "iron-line");
        } else if (state.scene === "trenchworks" && !state.gateLordDead) {
            if (!state.outpostCleared) begin(ctx, "outpost-wave-" + state.outpostRound, "outpost-majors");
            else if (!state.outpostScanned) begin(ctx, "outpost-console", "outpost-console");
            else if (state.arenaCleared < 3) lure(ctx, state.arenaCleared + 1);
            else begin(ctx, "gate-lord", "gate-lord");
        } else if (state.scene === "land-tank" && state.gateLordDead) {
            state.reinforcementRound = 0;
            begin(ctx, "taken-corridor", "land-tank", "land-tank");
        } else {
            state.phase = "travel";
            objective(ctx, state.gateLordDead ? "land-tank" : "outpost");
        }
    }

    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "garage";
        ctx.state.garageScanned = false;
        ctx.state.outpostRound = 1;
        ctx.state.outpostCleared = false;
        ctx.state.outpostScanned = false;
        ctx.state.arenaStage = 0;
        ctx.state.arenaCleared = 0;
        ctx.state.gateLordDead = false;
        ctx.state.reinforcementRound = 0;
    });

    function onEvent(eventType, event) {
        var state = ctx.state;
        if (eventType === "activity.ready") {
            if (state.ready || state.completed) return;
            state.ready = true;
            objective(ctx, state.garageScanned ? "outpost" : "garage");
        } else if (eventType === "strike.scene.ready") {
            if (state.completed || event.epoch !== state.sceneEpoch ||
                event.observationEpoch !== state.observationEpoch || event.id === state.scene) return;
            common.enterScene(state, event.id);
            restore(ctx);
        } else if (eventType === "strike.checkpoint.retry" && !state.completed && state.interrupted &&
            event.scene === MissionCommon.checkpointScene(state) && event.epoch === state.sceneEpoch + 1) {
            if (!MissionCommon.beginCheckpointRetry(state, event)) return;
            common.retry(state);
            state.sceneEpoch = event.epoch;
            restore(ctx);
        } else if (eventType === "strike.interaction" && common.accept(state, event)) {
            if (state.phase === "garage" && state.scene === "mesa" && event.name === "garage") {
                state.garageScanned = true;
                state.phase = "travel";
                encounter(ctx, "garage-finished");
                objective(ctx, "outpost");
            } else if (state.phase === "outpost-console" && state.scene === "trenchworks" &&
                event.name === "outpost-console") {
                state.outpostScanned = true;
                encounter(ctx, "outpost-console-finished");
                lure(ctx, 1);
            }
        } else if (eventType === "strike.trigger" && common.accept(state, event) &&
            state.scene === "trenchworks" && state.phase === "arena-lure-" + state.arenaStage &&
            event.name === state.phase) {
            begin(ctx, "arena-wave-" + state.arenaStage, "arena-scan");
        } else if (eventType === "strike.squad") {
            var names = required[state.phase] || [];
            if (names.indexOf(event.name) >= 0 && common.observeSquad(ctx, event)) advanceSquads(ctx);
        } else if ((eventType === "strike.actor" || eventType === "strike.actor.killed") &&
            (state.phase === "gate-lord" || state.phase === "valus") && event.name === state.phase) {
            if (eventType === "strike.actor.killed") common.observeKill(state, event);
            else {
                var health = common.observeActor(state, event);
                if (state.phase === "valus" && health !== null) {
                    if (health <= 10 && state.reinforcementRound === 0) {
                        state.reinforcementRound = 1;
                        encounter(ctx, "valus-reinforcements-1");
                    }
                    if (health <= 5 && state.reinforcementRound === 1) {
                        state.reinforcementRound = 2;
                        encounter(ctx, "valus-reinforcements-2");
                    }
                }
            }
            actors(ctx);
        } else if (eventType === "combat.report") {
            if (MissionCommon.accountCombat(state, event, MissionCommon.strikeCombat))
                MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
            if (!state.completed && MissionCommon.isCheckpointWipe(event) &&
                (state.phase !== "garage" && state.phase !== "travel" || event.checkpointWipe === true &&
                    MissionCommon.checkpointScene(state, event) === "trenchworks" && state.phase === "travel" && state.gateLordDead)) MissionCommon.interruptCheckpoint(state, event);
        } else if (eventType === "mission.countdown.elapsed" && state.completed && state.phase !== "results") {
            state.phase = "results";
            ctx.emit("activity.results", {id:"cerberus-vae-iii-taken"});
        }

    }
    ctx.on("activity.ready", function(event) { onEvent("activity.ready", event); });
    ctx.on("strike.scene.ready", function(event) { onEvent("strike.scene.ready", event); });
    ctx.on("strike.checkpoint.retry", function(event) { onEvent("strike.checkpoint.retry", event); });
    ctx.on("strike.interaction", function(event) { onEvent("strike.interaction", event); });
    ctx.on("strike.trigger", function(event) { onEvent("strike.trigger", event); });
    ctx.on("strike.squad", function(event) { onEvent("strike.squad", event); });
    ctx.on("strike.actor", function(event) { onEvent("strike.actor", event); });
    ctx.on("strike.actor.killed", function(event) { onEvent("strike.actor.killed", event); });
    ctx.on("combat.report", function(event) { onEvent("combat.report", event); });
    ctx.on("mission.countdown.elapsed", function(event) { onEvent("mission.countdown.elapsed", event); });
    ctx.on("strike.observation.restarted", function() { common.restartObservations(ctx.state); });
    ctx.on("player.respawned", function(event) {
        if (event.checkpointCancelled === true) {
            if (event.scene === MissionCommon.checkpointScene(ctx.state) && event.epoch === ctx.state.sceneEpoch) {
                MissionCommon.finishCheckpointCancellation(ctx.state, event);
                ctx.state.interrupted = false;
            }
            return;
        }
        if (event.scene === MissionCommon.checkpointScene(ctx.state) && event.epoch === ctx.state.sceneEpoch && ctx.state.interrupted) {
            MissionCommon.finishCheckpointCancellation(ctx.state, event);
            ctx.state.interrupted = false;
            common.restartObservations(ctx.state);
        }
    });
})
