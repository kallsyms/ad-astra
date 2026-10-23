(function(ctx) {
    function present(id) { if (!policy.taken) MissionCommon.presentation(ctx, id); }
    var common = AuthoredStrikeCommon;
    var policy = UndyingMindPolicy;
    // Finite populations, wave grouping and health thresholds are explicit
    // reconstruction policy. Each member still uses its authored native AI.
    var original = {
        "lower-initial": {objective:"lower", next:"lower-wave-1", groups:["sq_harpy_right", "sq_harpy_left", "sq_sniper_right", "sq_sniper_left"]},
        "lower-wave-1": {objective:"lower", next:"lower-wave-2", groups:["wave_1_back._squad[0]", "wave_1_front._squad[0]", "wave_1_front_1._squad[0]"]},
        "lower-wave-2": {objective:"lower", next:"lower-wave-3", groups:["wave_2_front._squad[0]", "wave_2_top._squad[0]", "wave_2_top_1._squad[0]", "wave_2_harpy1._squad[0]", "wave_2_harpy2._squad[0]"]},
        "lower-wave-3": {objective:"lower", groups:["wave_3_back._squad[0]", "wave_boss._squad[0]", "wave_3_harpy1._squad[0]", "wave_3_harpy2._squad[0]"]},
        "upper-residents": {objective:"upper", next:"cyclops", groups:["sq_bottom", "sq_bottom_1", "sq_stair_a", "sq_stair_b", "sq_stair_c", "sq_stair_d", "sq_stair_upper"]},
        "boss-entry": {objective:"hypogeum", groups:["sq_entry_probe", "sq_entry_anchor", "sq_entry_upper"]}
    };
    var taken = {
        "lower-initial": {objective:"lower", next:"lower-polyps", groups:["sq_initial_vex_left_1", "sq_initial_vex_left_2", "sq_initial_vex_right_1", "sq_initial_vex_right_2", "sq_initial_vex_sniper", "sq_initial_taken_base", "sq_initial_taken_center", "sq_initial_taken_left", "sq_initial_taken_right"]},
        "lower-polyps": {objective:"lower-polyps", next:"lower-taken-boss", objects:["lower-polyp-a", "lower-polyp-b1", "lower-polyp-b2", "lower-polyp-b3"]},
        "lower-taken-boss": {objective:"lower-taken-boss", groups:["sq_taken_blight_boss_1", "sq_taken_blight_boss_2"]},
        "upper-residents": {objective:"upper", next:"upper-polyps", groups:["sq_initial_taken_1", "sq_initial_taken_2", "sq_initial_vex_1", "sq_initial_vex_2"]},
        "upper-polyps": {objective:"upper-polyps", next:"upper-necro", objects:["upper-polyp-1", "upper-polyp-2"]},
        "upper-necro": {objective:"upper-necro", actor:"necromancer", next:"cyclops"},
        "boss-entry": {objective:"hypogeum", groups:["sq_hypo_vex_intro", "sq_hypo_vex_gate"]}
    };
    var stages = policy.taken ? taken : original;
    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
    function refreshMusic() { if (!policy.taken) effect("music-state"); }
    function objective(id) { ctx.emit("objective.activate", {id:id}); }
    function start(stage) {
        ctx.state.phase = stage;
        ctx.state.cleared = {};
        var definition = stages[stage];
        if (definition && definition.groups) definition.groups.forEach(function(name) { delete ctx.state.squads[name]; });
        ctx.state.objects = {};
        effect(stage);
        objective(definition ? definition.objective : stage === "cyclops" ? "cyclops" : "boss");
    }
    function finishStage() {
        var stage = stages[ctx.state.phase];
        if (!stage) return;
        var required = stage.groups || stage.objects;
        if (required && !required.every(function(name) { return ctx.state.cleared[name]; })) return;
        if (stage.actor && !common.actorDead(ctx.state, stage.actor)) return;
        if (stage.next) {
            start(stage.next);
        } else if (ctx.state.scene === "lower") {
            ctx.state.lowerCleared = true;
            ctx.state.phase = "travel";
            effect("lower-finished");
            objective("upper");
        } else if (ctx.state.scene === "boss-room") {
            ctx.state.entryCleared = true;
            if (ctx.state.bossTrigger) start("boss");
        }
    }
    function finishBoss() {
        if (ctx.state.phase !== "boss" || !ctx.state.bossDefeated ||
            (policy.requireMorgath && !ctx.state.morgathCleared)) return;
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        effect("boss-finished");
        present("complete");
        ctx.emit("activity.complete", {id:policy.activity});
    }
    function reconcileMorgath() {
        if (ctx.state.morgathCleared) return;
        var squad = ctx.state.squads.sq_named_knight;
        var kill = ctx.state.morgathKill;
        // Quota includes failed placements. Keep the controller admitted until
        // the selected player's terminal incident corroborates this generation.
        if (!squad || !Number.isInteger(squad.completedGeneration) || !kill ||
            squad.completedGeneration !== kill.authorityGeneration) return;
        squad.cleared = true;
        ctx.state.morgathCleared = true;
        effect("strike.retire-cleared");
        if (!ctx.state.morgathCredit) {
            ctx.state.morgathCredit = true;
            ctx.emit("strike.quest.credit", {id:"undying.morgath"});
        }
        finishBoss();
    }
    function enterEncounter(retry) {
        // Ordinary departures retain the current stage and earned clears.
        // Checkpoint retry resets only the encounter in the active room.
        if (ctx.state.scene === "lower" && ctx.state.lowerCleared && !ctx.state.upperCleared && ctx.state.phase === "travel") {
            // The restriction continues to the Oculator. A wipe before upper
            // admission keeps the earned lower gate and restores its route;
            // it does not replay the lower waves or borrow an upper spawn.
            effect("lower-finished");
            objective("upper");
        } else if (ctx.state.scene === "lower" && !ctx.state.lowerCleared &&
            (retry || ctx.state.phase === "travel")) start("lower-initial");
        else if (ctx.state.scene === "upper" && ctx.state.lowerCleared && !ctx.state.upperCleared &&
            (retry || ctx.state.phase === "travel")) start("upper-residents");
        else if (ctx.state.scene === "boss-room" && ctx.state.upperCleared &&
            (retry || ctx.state.phase === "travel")) {
            ctx.state.entryCleared = false;
            ctx.state.bossTrigger = false;
            ctx.state.bossAdds = 0;
            ctx.state.morgathStarted = false;
            ctx.state.morgathCleared = false;
            ctx.state.morgathKill = null;
            ctx.state.morgathCredit = false;
            ctx.state.bossDefeated = false;
            start("boss-entry");
        }
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.lowerCleared = false;
        ctx.state.upperCleared = false;
        ctx.state.bossAdds = 0;
        ctx.state.morgathStarted = false;
        ctx.state.morgathCleared = false;
        ctx.state.morgathKill = null;
        ctx.state.morgathCredit = false;
        ctx.state.bossDefeated = false;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "travel";
        ctx.state.presentationArrivalPending = true;
        objective("lower");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || ctx.state.interrupted || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch || event.id === ctx.state.scene) return;
        common.enterScene(ctx.state, event.id);
        enterEncounter(false);
        refreshMusic();
        if (ctx.state.presentationArrivalPending) {
            present("arrival");
            delete ctx.state.presentationArrivalPending;
        }
    });
    ctx.on("strike.squad", function(event) {
        if (ctx.state.phase === "boss" && event.name === "sq_named_knight" && ctx.state.morgathStarted) {
            if (policy.requireMorgath) {
                if (!common.accept(ctx.state, event)) return;
                var squad = ctx.state.squads[event.name] || (ctx.state.squads[event.name] = {});
                MissionCommon.observeQuotaClear(squad, event);
                reconcileMorgath();
                return;
            }
            if (!common.observeSquad(ctx, event)) return;
            ctx.state.morgathCleared = true;
            finishBoss();
            return;
        }
        var stage = stages[ctx.state.phase];
        if (!stage || !stage.groups || stage.groups.indexOf(event.name) < 0 || !common.observeSquad(ctx, event)) return;
        ctx.state.cleared[event.name] = true;
        finishStage();
    });
    ctx.on("strike.object", function(event) {
        var stage = stages[ctx.state.phase];
        if (!stage || !stage.objects || stage.objects.indexOf(event.name) < 0) return;
        var object = common.observeObject(ctx.state, event);
        if (!object || !object.boundDead) return;
        ctx.state.cleared[event.name] = true;
        finishStage();
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event) || event.name !== "boss-start" || ctx.state.scene !== "boss-room" ||
            ctx.state.phase !== "boss-entry") return;
        ctx.state.bossTrigger = true;
        if (ctx.state.entryCleared) start("boss");
    });
    function actor(event, killed) {
        var stage = stages[ctx.state.phase];
        var admitted = event.name === "cyclops" && ctx.state.phase === "cyclops" ||
            stage && event.name === stage.actor || event.name === "undying-mind" && ctx.state.phase === "boss";
        if (!admitted) return;
        var vitality = killed ? null : common.observeActor(ctx.state, event);
        if (killed) common.observeKill(ctx.state, event);
        if (event.name === "cyclops" && common.actorDead(ctx.state, "cyclops")) {
            ctx.state.upperCleared = true;
            ctx.state.phase = "travel";
            effect("upper-finished");
            objective("hypogeum");
        } else if (stage && event.name === stage.actor) finishStage();
        else if (event.name === "undying-mind") {
            if (common.actorDead(ctx.state, "undying-mind")) ctx.state.bossDefeated = true;
            if (vitality !== null && vitality > 0) {
                var round = vitality <= 5 ? 2 : vitality <= 10 ? 1 : 0;
                while (ctx.state.bossAdds < round) {
                    ctx.state.bossAdds++;
                    effect("boss-adds-" + ctx.state.bossAdds);
                }
                if (policy.taken && vitality <= 7 && !ctx.state.morgathStarted) {
                    ctx.state.morgathStarted = true;
                    effect("morgath");
                }
            }
            // A one-shot still admits the quest actor before testing its
            // required death, so boss damage cannot skip Hunger Pangs.
            if (policy.requireMorgath && ctx.state.bossDefeated && !ctx.state.morgathStarted) {
                ctx.state.morgathStarted = true;
                effect("morgath");
            }
            finishBoss();
        }
    }
    ctx.on("strike.actor", function(event) { actor(event, false); });
    ctx.on("strike.actor.killed", function(event) { actor(event, true); });
    ctx.on("strike.quest.kill", function(event) {
        if (!policy.requireMorgath || ctx.state.phase !== "boss" || !ctx.state.morgathStarted ||
            event.name !== "sq_named_knight" || !common.accept(ctx.state, event) ||
            event.combatantHash !== policy.morgathCombatant || event.requiresDeathWitness !== false ||
            !Number.isInteger(event.authorityGeneration) || event.authorityGeneration < 0) return;
        var previous = ctx.state.morgathKill;
        if (previous && previous.authorityGeneration === event.authorityGeneration) return;
        ctx.state.morgathKill = {authorityGeneration:event.authorityGeneration};
        reconcileMorgath();
    });
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
        refreshMusic();
    });
    ctx.on("combat.report", function(event) {
        var wasInterrupted = ctx.state.interrupted;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        var earnedLowerTravel = event.checkpointWipe === true && MissionCommon.checkpointScene(ctx.state, event) === "lower" &&
            ctx.state.phase === "travel" && ctx.state.lowerCleared && !ctx.state.upperCleared;
        if (MissionCommon.isCheckpointWipe(event) && !ctx.state.completed &&
            (stages[ctx.state.phase] || ["cyclops", "boss"].indexOf(ctx.state.phase) >= 0 || earnedLowerTravel))
            MissionCommon.interruptCheckpoint(ctx.state, event);
        if (!wasInterrupted && ctx.state.interrupted) refreshMusic();
    });
    ctx.on("player.respawned", function(event) {
        if (event.checkpointCancelled === true) {
            if (event.scene === MissionCommon.checkpointScene(ctx.state) && event.epoch === ctx.state.sceneEpoch) {
                MissionCommon.finishCheckpointCancellation(ctx.state, event);
                ctx.state.interrupted = false;
                refreshMusic();
            }
            return;
        }
        if (event.scene === MissionCommon.checkpointScene(ctx.state) && event.epoch === ctx.state.sceneEpoch) {
            MissionCommon.finishCheckpointCancellation(ctx.state, event);
            ctx.state.interrupted = false;
            refreshMusic();
        }
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (ctx.state.completed || !ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        // A cancellable proposal retains current music. Only this committed
        // retry closes the old attempt before the fresh encounter selection.
        if (!policy.taken) effect("music-stop");
        common.retry(ctx.state);
        ctx.state.sceneEpoch = event.epoch;
        enterEncounter(true);
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:policy.activity});
    });
})
