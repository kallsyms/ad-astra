(function(ctx) {
    function present(id) { MissionCommon.presentation(ctx, id); }
    var common = AuthoredStrikeCommon;
    var dockClear = ["dock:sq_fallen01", "dock:sq_fallen02", "dock:sq_vex01", "dock:sq_vex02"];
    var waves = [
        ["dock:sq_wave01_minotaur", "dock:sq_wave01_goblins01", "dock:sq_wave01_goblins02"],
        ["dock:sq_wave02_goblins01", "dock:sq_wave02_goblins02", "dock:sq_wave02_hobgoblins", "dock:sq_wave02_snipers"],
        ["dock:sq_wave03_hydra", "dock:sq_wave03_harpies01", "dock:sq_wave03_harpies02"]
    ];
    var arenaClear = ["arena:sq_vex", "arena:sq_vex_snipers", "arena:sq_fallen_init"];
    var arenaReinforcements = ["arena:sq_ledge01", "arena:sq_ledge02", "arena:sq_ledge03", "arena:sq_lower01"];
    function objective(phase, id) {
        ctx.state.phase = phase;
        ctx.emit("objective.activate", {id:id});
        music();
    }
    function encounter(id) { ctx.emit("encounter.activate", {id:id}); }
    // Music is current earned state, not once-only narrative delivery. The
    // projector selects source-backed allowed sets; native banks own their
    // introductions, transitions and stop tails.
    function music() { encounter("music"); }
    function allClear(names) {
        return names.every(function(name) { return ctx.state.squads[name] && ctx.state.squads[name].cleared; });
    }
    function startDock() {
        ctx.state.wave = 0;
        objective("dock_clear", "dock_clear");
        encounter("dock_clear");
    }
    function restoreCompletedDock() {
        objective("travel", "travel");
        encounter("dock_open");
    }
    function startArena() {
        present("cell");
        ctx.state.summonOccupied = false;
        ctx.state.reinforcements = 0;
        objective("arena_clear", "arena_clear");
        encounter("arena_clear");
    }
    function summon() {
        if (ctx.state.phase !== "summon" || !ctx.state.summonOccupied) return;
        present("summon");
        objective("aksor", "aksor");
        encounter("aksor");
    }
    function finish() {
        if (ctx.state.phase !== "aksor" || !common.actorDead(ctx.state, "aksor")) return;
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        music();
        encounter("finished");
        present("complete");
        ctx.emit("activity.complete", {id:"winters-run"});
    }
    ctx.on("activity.ready", function() {
        if (ctx.state.ready) return;
        common.initialize(ctx.state);
        ctx.state.ready = true;
        ctx.state.dockComplete = false;
        ctx.state.presentationArrivalPending = true;
        // Both recordings begin in playable Headlands with the finite intro
        // already underway. First fresh scene admission is an inferred startup
        // anchor; its native asset owns the duration. Older ready snapshots do
        // not acquire a new intro or replay it on reconnection.
        ctx.state.musicIntroPending = true;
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
        } else if (event.id === "dock") {
            if (ctx.state.dockComplete) restoreCompletedDock();
            else startDock();
        }
        else if (event.id === "ash_coves" && ctx.state.dockComplete && !ctx.state.ashVisited) {
            ctx.state.ashVisited = true;
            encounter("ash_coves");
            // The recorded line occurs in the post-defense tunnel. Its exact
            // retail volume remains unresolved; use the first earned scene
            // admission and do not invent prior narration for older snapshots.
            if (ctx.state.phase === "travel" && ctx.state.presentationCommsPending) {
                present("comms");
                delete ctx.state.presentationCommsPending;
            }
        } else if (event.id === "arena" && ctx.state.dockComplete) startArena();
        // Even backtracking without a new objective must retire the music of
        // the departed room. Retained authority keeps an unchanged cue's age.
        music();
        if (ctx.state.musicIntroPending) {
            encounter("music_intro");
            delete ctx.state.musicIntroPending;
        }
        if (ctx.state.presentationArrivalPending) {
            present("arrival");
            delete ctx.state.presentationArrivalPending;
        }
    });
    ctx.on("strike.squad", function(event) {
        var required = ctx.state.phase === "dock_clear" ? dockClear :
            ctx.state.phase === "defense" ? waves[ctx.state.wave - 1] :
            ctx.state.phase === "arena_clear" ? arenaClear :
            ctx.state.phase === "arena_reinforcements" ? arenaReinforcements : [];
        if (required.indexOf(event.name) < 0) {
            if ((event.name === "arena:sq_ledge_sniper01" || event.name === "arena:sq_ledge_sniper02") &&
                ctx.state.reinforcements < 2) return;
            // Only optional cohorts can retire outside the active gate. A stale
            // or future wave must not earn progression before it is admitted.
            if (ctx.state.scene === "winters_lair" || ctx.state.scene === "ash_coves" || ctx.state.phase === "aksor")
                common.observeSquad(ctx, event);
            return;
        }
        if (!common.observeSquad(ctx, event)) return;
        if (ctx.state.phase === "dock_clear" && allClear(dockClear)) {
            present("breach");
            objective("terminal", "terminal");
            encounter("terminal");
        } else if (ctx.state.phase === "defense" && allClear(waves[ctx.state.wave - 1])) {
            if (ctx.state.wave < waves.length) {
                ctx.state.wave++;
                encounter("wave_" + ctx.state.wave);
            } else {
                ctx.state.dockComplete = true;
                ctx.state.presentationCommsPending = true;
                present("open");
                restoreCompletedDock();
            }
        } else if (ctx.state.phase === "arena_clear" && allClear(arenaClear)) {
            objective("arena_reinforcements", "arena_clear");
            encounter("arena_reinforcements");
        } else if (ctx.state.phase === "arena_reinforcements" && allClear(arenaReinforcements)) {
            objective("summon", "summon");
            summon();
        }
    });
    ctx.on("strike.interaction", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.phase !== "terminal" || event.name !== "ghost_terminal") return;
        ctx.state.wave = 1;
        present("locked");
        objective("defense", "defense");
        encounter("wave_1");
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event) || event.name !== "summon" || ctx.state.scene !== "arena") return;
        ctx.state.summonOccupied = true;
        summon();
    });
    ctx.on("strike.actor", function(event) {
        if (ctx.state.phase !== "aksor" || event.name !== "aksor") return;
        var health = common.observeActor(ctx.state, event);
        finish();
        if (ctx.state.completed || health === null || health <= 0) return;
        // Normal-mode support rounds; no Heroic/Epic-only Captain escalation.
        [10, 5].forEach(function(threshold, index) {
            if (health <= threshold && ctx.state.reinforcements <= index) {
                ctx.state.reinforcements = index + 1;
                encounter("boss_adds_" + (index + 1));
            }
        });
    });
    ctx.on("strike.actor.killed", function(event) {
        if (ctx.state.phase !== "aksor" || event.name !== "aksor") return;
        common.observeKill(ctx.state, event);
        finish();
    });
    ctx.on("strike.observation.restarted", function() {
        if (ctx.state.ready) {
            common.restartObservations(ctx.state);
            music();
        }
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.ready || ctx.state.completed || !ctx.state.interrupted ||
            event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        // Pending wipes can be cancelled. Retire the native occurrence only
        // once retry commits, including the finite approach intro.
        encounter("music_stop");
        common.retry(ctx.state);
        ctx.state.sceneEpoch = event.epoch;
        if (ctx.state.scene === "dock") {
            if (ctx.state.dockComplete) restoreCompletedDock();
            else startDock();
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
                    MissionCommon.checkpointScene(ctx.state, event) === "ash_coves" && ctx.state.dockComplete && ctx.state.phase === "travel"))) {
            if (MissionCommon.interruptCheckpoint(ctx.state, event) &&
                (event.checkpointWipe !== true || !ctx.state.checkpointTarget)) encounter("music_stop");
        }
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
    });
    ctx.on("player.respawned", function(event) {
        if (event.checkpointCancelled === true) {
            if (event.scene === MissionCommon.checkpointScene(ctx.state) && event.epoch === ctx.state.sceneEpoch) {
                MissionCommon.finishCheckpointCancellation(ctx.state, event);
                ctx.state.interrupted = false;
                music();
            }
            return;
        }
        if (event.scene === MissionCommon.checkpointScene(ctx.state) && event.epoch === ctx.state.sceneEpoch && ctx.state.interrupted) {
            MissionCommon.finishCheckpointCancellation(ctx.state, event);
            ctx.state.interrupted = false;
            common.restartObservations(ctx.state);
            music();
        }
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"winters-run"});
    });
})
