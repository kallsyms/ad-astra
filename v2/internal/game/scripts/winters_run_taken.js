(function(ctx) {
    var common = AuthoredStrikeCommon;
    var dockClear = ["dock:sq_fallen01", "dock:sq_fallen02", "dock:sq_taken01", "dock:sq_taken02", "dock:sq_taken_top", "dock:sq_taken_snipers"];
    var waves = [
        ["dock:sq_wave01_taken_anchor", "dock:sq_wave01_taken_fodder01", "dock:sq_wave01_taken_fodder02"],
        ["dock:sq_wave02_taken_anchor", "dock:sq_wave02_taken_fodder01", "dock:sq_wave02_taken_fodder02", "dock:sq_wave02_taken_snipers"],
        ["dock:sq_wave03_taken_anchor", "dock:sq_wave03_taken_fodder01", "dock:sq_wave03_taken_fodder02"]
    ];
    var arenaClear = ["arena:sq_fallen_init", "arena:sq_init_taken"];
    var arenaReinforcements = ["arena:sq_taken_melee01", "arena:sq_taken_melee02", "arena:sq_taken_ranged01", "arena:sq_taken_ranged02", "arena:sq_taken_sniper01", "arena:sq_taken_sniper02"];
    function objective(phase, id) {
        ctx.state.phase = phase;
        if (ctx.state.scene === "dock") ctx.state.dockPhase = phase;
        if (ctx.state.scene === "arena") ctx.state.arenaPhase = phase;
        ctx.emit("objective.activate", {id: id});
    }
    function encounter(id) { ctx.emit("encounter.activate", {id: id}); }
    function allClear(names) {
        return names.every(function(name) { return ctx.state.earnedSquads[name] === true; });
    }
    function startDock() {
        ctx.state.dockStarted = true;
        forgetScene("dock:");
        ctx.state.wave = 0;
        objective("dock_clear", "dock_clear");
        encounter("dock_clear");
    }
    function startArena() {
        ctx.state.arenaStarted = true;
        forgetScene("arena:");
        ctx.state.summonOccupied = false;
        ctx.state.reinforcements = 0;
        objective("arena_clear", "arena_clear");
        encounter("arena_clear");
    }
    function forgetScene(prefix) {
        Object.keys(ctx.state.earnedSquads).forEach(function(name) {
            if (name.indexOf(prefix) === 0) delete ctx.state.earnedSquads[name];
        });
    }
    function resumeDock() {
        var phase = ctx.state.dockPhase;
        objective(phase, phase === "defense" ? "defense" : phase);
        encounter(phase === "dock_clear" ? "dock_resume" : phase === "defense" ? "wave_" + ctx.state.wave : "terminal");
    }
    function resumeArena() {
        var phase = ctx.state.arenaPhase;
        objective(phase, phase === "arena_reinforcements" ? "arena_taken" : phase);
        if (phase === "arena_clear" || phase === "arena_taken") encounter("arena_resume");
        else if (phase === "nixis") {
            encounter("nixis_resume");
            if (ctx.state.reinforcements > 0) encounter("boss_adds_1");
            if (ctx.state.reinforcements > 1) encounter("boss_adds_2");
        } else encounter(phase);
    }
    function summon() {
        if (ctx.state.phase !== "summon" || !ctx.state.summonOccupied) return;
        objective("nixis", "nixis");
        encounter("nixis");
    }
    function finish() {
        if (ctx.state.phase !== "nixis" || !common.actorDead(ctx.state, "nixis")) return;
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        encounter("finished");
        ctx.emit("activity.complete", {id: "winters-run-taken"});
    }
    ctx.on("activity.ready", function() {
        if (ctx.state.ready) return;
        common.initialize(ctx.state);
        ctx.state.ready = true;
        ctx.state.dockComplete = false;
        ctx.state.earnedSquads = {};
        objective("approach", "approach");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (!ctx.state.ready || ctx.state.completed || event.id === ctx.state.scene) return;
        common.enterScene(ctx.state, event.id);
        if (event.id === "winters_lair") {
            if (ctx.state.phase === "approach") objective("approach", "approach");
            if (!ctx.state.lairVisited) {
                ctx.state.lairVisited = true;
                encounter("winters_lair");
            }
        } else if (event.id === "dock" && !ctx.state.dockComplete) {
            if (ctx.state.dockStarted) resumeDock();
            else startDock();
        }
        else if (event.id === "ash_coves" && ctx.state.dockComplete && !ctx.state.ashVisited) {
            ctx.state.ashVisited = true;
            encounter("ash_coves");
        } else if (event.id === "arena" && ctx.state.dockComplete) {
            if (ctx.state.arenaStarted) resumeArena();
            else startArena();
        }
    });
    ctx.on("strike.squad", function(event) {
        var required = ctx.state.phase === "dock_clear" ? dockClear :
            ctx.state.phase === "defense" ? waves[ctx.state.wave - 1] :
            (ctx.state.phase === "arena_clear" || ctx.state.phase === "arena_taken") ? arenaClear :
            ctx.state.phase === "arena_reinforcements" ? arenaReinforcements : [];
        if (required.indexOf(event.name) < 0) {
            // Only optional cohorts can retire outside the active gate. A stale
            // or future wave must not earn progression before it is admitted.
            if (ctx.state.scene === "winters_lair" || ctx.state.scene === "ash_coves" || ctx.state.phase === "nixis")
                common.observeSquad(ctx, event);
            return;
        }
        if (!common.observeSquad(ctx, event)) return;
        ctx.state.earnedSquads[event.name] = true;
        if (ctx.state.phase === "dock_clear" && allClear(dockClear)) {
            objective("terminal", "terminal");
            encounter("terminal");
        } else if (ctx.state.phase === "defense" && allClear(waves[ctx.state.wave - 1])) {
            if (ctx.state.wave < waves.length) {
                ctx.state.wave++;
                encounter("wave_" + ctx.state.wave);
            } else {
                ctx.state.dockComplete = true;
                objective("travel", "travel");
                encounter("dock_open");
            }
        } else if (ctx.state.phase === "arena_clear" || ctx.state.phase === "arena_taken") {
            if (ctx.state.phase === "arena_clear" && allClear(["arena:sq_fallen_init"]))
                objective("arena_taken", "arena_taken");
            if (allClear(arenaClear)) {
                objective("arena_reinforcements", "arena_taken");
                encounter("arena_reinforcements");
            }
        } else if (ctx.state.phase === "arena_reinforcements" && allClear(arenaReinforcements)) {
            objective("summon", "summon");
            encounter("summon");
            summon();
        }
    });
    ctx.on("strike.interaction", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.phase !== "terminal" || event.name !== "ghost_terminal") return;
        ctx.state.wave = 1;
        objective("defense", "defense");
        encounter("wave_1");
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event) || event.name !== "summon" || ctx.state.scene !== "arena") return;
        ctx.state.summonOccupied = true;
        summon();
    });
    ctx.on("strike.actor", function(event) {
        if (ctx.state.phase !== "nixis" || event.name !== "nixis") return;
        var health = common.observeActor(ctx.state, event);
        finish();
        if (ctx.state.completed || health === null || health <= 0) return;
        // Two reconstructed Taken support rounds; native Nixis remains vulnerable.
        [10, 5].forEach(function(threshold, index) {
            if (health <= threshold && ctx.state.reinforcements <= index) {
                ctx.state.reinforcements = index + 1;
                encounter("boss_adds_" + (index + 1));
            }
        });
    });
    ctx.on("strike.actor.killed", function(event) {
        if (ctx.state.phase !== "nixis" || event.name !== "nixis") return;
        common.observeKill(ctx.state, event);
        finish();
    });
    ctx.on("strike.observation.restarted", function() {
        if (ctx.state.ready) common.restartObservations(ctx.state);
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.ready || ctx.state.completed || !ctx.state.interrupted ||
            event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
        if (ctx.state.scene === "dock") {
            if (ctx.state.dockComplete) {
                objective("travel", "travel");
                encounter("dock_open");
            } else startDock();
        }
        else if (ctx.state.scene === "winters_lair" && ctx.state.phase === "approach") {
            objective("approach", "approach");
            encounter("winters_lair");
        }
        else if (ctx.state.scene === "ash_coves" && ctx.state.dockComplete) {
            objective("travel", "travel");
            encounter("ash_coves");
        }
        else if (ctx.state.scene === "arena" && ctx.state.dockComplete) startArena();
    });
    ctx.on("combat.report", function(event) {
        if (!ctx.state.ready || ctx.state.completed) return;
        if (MissionCommon.isCheckpointWipe(event) &&
            (MissionCommon.checkpointScene(ctx.state, event) === "dock" || MissionCommon.checkpointScene(ctx.state, event) === "arena" || event.checkpointWipe === true &&
                (MissionCommon.checkpointScene(ctx.state, event) === "winters_lair" && ctx.state.phase === "approach" ||
                    MissionCommon.checkpointScene(ctx.state, event) === "ash_coves" && ctx.state.dockComplete && ctx.state.phase === "travel"))) MissionCommon.interruptCheckpoint(ctx.state, event);
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
    });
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
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id: "winters-run-taken"});
    });
})
