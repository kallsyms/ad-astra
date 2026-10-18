(function(ctx) {
    function present(id) { MissionCommon.presentation(ctx, id); }
    var common = AuthoredStrikeCommon;
    // Controllers and incarnations are authored. Cohort timing and the
    // quantized retreat witnesses reconstruct normal-mode server policy.
    var warrensGroups = ["sq_captain", "sq_vandals_right", "sq_sniper_rock",
        "sq_vandal_sword_left", "sq_vandal_sword_right"];
    var eyeGroups = ["sq_eye_capt_bouncer", "sq_eye_shock_vandals", "sq_eye_dagger_dregs"];

    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
    function objective(id) { ctx.emit("objective.activate", {id:id}); }
    function startPhase(phase, encounter, target) {
        ctx.state.phase = phase;
        ctx.state.clearedGroups = {};
        effect(encounter);
        objective(target);
    }
    function retireBoss(name, encounter) {
        if (ctx.state.retreats[name]) return;
        ctx.state.retreats[name] = true;
        effect(encounter);
    }
    function finishWarrens() {
        if (!ctx.state.retreats["warrens-taniks"]) return;
        ctx.state.boardingEarned = true;
        ctx.state.phase = "board";
        effect("lift-open");
        objective("board");
    }
    function finishEye() {
        if (!ctx.state.retreats["eye-taniks"] ||
            !eyeGroups.every(function(name) { return ctx.state.clearedGroups[name]; })) return;
        ctx.state.eyeComplete = true;
        startPhase("walker", "walker", "walker");
    }
    function beginFinal() {
        if (ctx.state.phase !== "chase" || !ctx.state.retreats["chase-taniks"] ||
            !ctx.state.finalEntered) return;
        startPhase("final", "final", "taniks");
    }
    function completeTaniks() {
        if (ctx.state.completed || ctx.state.phase !== "final" || ctx.state.scene !== "ketch" ||
            !ctx.state.boardingEarned || !ctx.state.eyeComplete || !ctx.state.walkerComplete ||
            !common.actorDead(ctx.state, "final-taniks")) return;
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        effect("finished");
        present("complete");
        ctx.emit("activity.complete", {id:"shadow-thief"});
    }
    function enterScene() {
        if (ctx.state.scene === "launch-tubes") {
            ctx.state.phase = "approach";
            effect("launch-tubes");
            objective("approach");
        } else if (ctx.state.scene === "warrens") {
            if (ctx.state.boardingEarned) {
                ctx.state.phase = "board";
                effect("lift-open");
                objective("board");
            } else {
                ctx.state.retreats = {};
                startPhase("warrens", "warrens", "warrens");
            }
        } else if (ctx.state.scene === "ketch" && ctx.state.boardingEarned) {
            if (ctx.state.phase === "board") present("boarding");
            // A scene allocation owns fresh actor generations. Restore only
            // earned traversal gates; never borrow a departed actor's death.
            ctx.state.finalEntered = false;
            ctx.state.reinforcements = 0;
            delete ctx.state.retreats["eye-taniks"];
            delete ctx.state.retreats["chase-taniks"];
            if (ctx.state.walkerComplete) {
                startPhase("chase", "chase", "chase");
            } else if (ctx.state.eyeComplete) {
                startPhase("walker", "walker", "walker");
            } else {
                startPhase("eye", "eye", "eye");
            }
        }
    }
    function activeBoss(name) {
        return ctx.state.phase === "warrens-taniks" && name === "warrens-taniks" ||
            ctx.state.phase === "eye" && name === "eye-taniks" ||
            ctx.state.phase === "walker" && name === "walker" ||
            ctx.state.phase === "chase" && name === "chase-taniks" ||
            ctx.state.phase === "final" && name === "final-taniks";
    }
    function retreatAt(name, vitality) {
        // Native Taniks responses use finer fractions (70/65/60/59/57/55%).
        // The actor wire exposes four bits. Preserve native responses and use
        // conservative coarse observations for the server's traversal gate.
        var threshold = name === "warrens-taniks" ? 10 : name === "eye-taniks" ? 9 : 8;
        var baseline = ctx.state.baselines[name];
        if (baseline === undefined) {
            ctx.state.baselines[name] = vitality;
            return vitality === 0;
        }
        return vitality <= threshold && vitality < baseline;
    }
    function actorProgress(name, vitality) {
        // A real terminal report paired with the bound zero getter also
        // witnesses a one-shot incarnation without an intermediate fraction.
        if (common.actorDead(ctx.state, name)) vitality = 0;
        if (name === "walker") {
            if (common.actorDead(ctx.state, name)) {
                ctx.state.walkerComplete = true;
                effect("walker-cleared");
                startPhase("chase", "chase", "chase");
            }
        } else if (name === "final-taniks") {
            completeTaniks();
            if (ctx.state.completed || vitality === null || vitality <= 0) return;
            [5, 2].forEach(function(threshold, index) {
                if (vitality <= threshold && ctx.state.reinforcements <= index) {
                    ctx.state.reinforcements = index + 1;
                    effect("final-reinforcements-" + (index + 1));
                }
            });
        } else if (vitality !== null && retreatAt(name, vitality)) {
            // A one-shot introduction is a retreat witness, never final death.
            if (name === "warrens-taniks") {
                retireBoss(name, "warrens-retreat");
                finishWarrens();
            } else if (name === "eye-taniks") {
                retireBoss(name, "eye-retreat");
                finishEye();
            } else {
                retireBoss(name, "chase-retreat");
                beginFinal();
            }
        }
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.retreats = {};
        ctx.state.baselines = {};
        ctx.state.clearedGroups = {};
        ctx.state.walkerSupportCleared = false;
        ctx.state.boardingEarned = false;
        ctx.state.eyeComplete = false;
        ctx.state.walkerComplete = false;
        ctx.state.finalEntered = false;
        ctx.state.reinforcements = 0;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "approach";
        ctx.state.presentationArrivalPending = true;
        objective("approach");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch || event.id === ctx.state.scene) return;
        common.enterScene(ctx.state, event.id);
        ctx.state.baselines = {};
        enterScene();
        if (ctx.state.presentationArrivalPending) {
            present("arrival");
            delete ctx.state.presentationArrivalPending;
        }
    });
    ctx.on("strike.squad", function(event) {
        var required = ctx.state.phase === "warrens" ? warrensGroups :
            ctx.state.phase === "eye" ? eyeGroups : [];
        if (required.indexOf(event.name) < 0) {
            if (typeof event.name === "string" && event.name.indexOf("optional:") === 0) {
                var walkerSupport = event.name === "optional:sq_front_right_captain";
                if (walkerSupport && ctx.state.phase !== "walker") return;
                if (common.observeSquad(ctx, event) && walkerSupport)
                    ctx.state.walkerSupportCleared = true;
            }
            return;
        }
        if (!common.observeSquad(ctx, event)) return;
        ctx.state.clearedGroups[event.name] = true;
        if (ctx.state.phase === "warrens" &&
            required.every(function(name) { return ctx.state.clearedGroups[name]; }))
            startPhase("warrens-taniks", "warrens-boss", "warrens");
        else if (ctx.state.phase === "eye") finishEye();
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "ketch" ||
            event.name !== "final-room" || !ctx.state.walkerComplete) return;
        ctx.state.finalEntered = true;
        beginFinal();
    });
    ctx.on("strike.actor", function(event) {
        if (!activeBoss(event.name)) return;
        var vitality = common.observeActor(ctx.state, event);
        actorProgress(event.name, vitality);
    });
    ctx.on("strike.actor.killed", function(event) {
        if (!activeBoss(event.name)) return;
        common.observeKill(ctx.state, event);
        actorProgress(event.name, common.actorDead(ctx.state, event.name) ? 0 : null);
    });
    ctx.on("strike.observation.restarted", function() { common.restartObservations(ctx.state); });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (ctx.state.completed || !ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
        ctx.state.walkerSupportCleared = false;
        ctx.state.baselines = {};
        enterScene();
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (MissionCommon.isCheckpointWipe(event) &&
            (["warrens", "warrens-taniks", "eye", "walker", "chase", "final"].indexOf(ctx.state.phase) >= 0 ||
                event.checkpointWipe === true &&
                    (MissionCommon.checkpointScene(ctx.state, event) === "launch-tubes" && ctx.state.phase === "approach" ||
                     MissionCommon.checkpointScene(ctx.state, event) === "warrens" && ctx.state.phase === "board" && ctx.state.boardingEarned)))
            MissionCommon.interruptCheckpoint(ctx.state, event);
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
        ctx.emit("activity.results", {id:"shadow-thief"});
    });
})
