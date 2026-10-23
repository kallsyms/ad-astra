(function(ctx) {
    var common = AuthoredStrikeCommon;
    var princes = ["prince-1", "prince-2", "prince-3"];
    var introGroups = ["sq_chainroom_melee1", "sq_chainroom_support1"];
    var practiceGroups = ["sq_chainroom_wave0_melee3", "sq_chainroom_wave0_support2"];
    var princeGroups = ["sq_chainroom_wave1_melee1", "sq_chainroom_wave2_support3", "sq_chainroom_wave3_melee3"];
    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
    function objective(id) { ctx.emit("objective.activate", {id:id}); }
    function requiredActors() {
        if (ctx.state.scene !== "gatehouse" || ctx.state.phase !== "princes" ||
            !ctx.state.swordClaimed || !ctx.state.practiceCleared) return [];
        var stage = ctx.state.princeStage || 0;
        return stage >= 1 && stage <= 3 ? [princes[stage - 1]] : [];
    }
    function rememberRequiredActors() {
        if (ctx.state.completed) return;
        var pending = ctx.state.requiredActorRecoveries || (ctx.state.requiredActorRecoveries = {});
        requiredActors().forEach(function(name) {
            var actor = ctx.state.actors[name];
            if (!actor || ctx.state.clearedActors[name] === true || common.actorDead(ctx.state, name) ||
                !Number.isInteger(actor.generation) || actor.generation <= 0 || actor.generation >= 2147483647 ||
                actor.generation !== actor.authorityGeneration || !Number.isInteger(actor.sequence) || actor.sequence <= 0 ||
                actor.retired !== true || actor.bodyVitality !== 0) return;
            // Only a current unavailable life needs a refight. This diagnostic
            // is not a death, and live siblings/earned clears stay untouched.
            pending[name] = true;
        });
    }
    function recoverRequiredActors() {
        if (ctx.state.completed || ctx.state.interrupted) return;
        var pending = ctx.state.requiredActorRecoveries || {};
        requiredActors().forEach(function(name) {
            if (pending[name] !== true || ctx.state.clearedActors[name] === true) return;
            effect("recover-actor/" + name);
            // The durable outbox now owns the single recovery intent.
            delete pending[name];
        });
    }
    function music(mask, force) {
        if (ctx.state.swordMusicMask === mask && !force) return;
        ctx.state.swordMusicMask = mask;
        effect(mask ? "music/" + mask : "music/stop");
    }
    function restoreMusic(force) {
        // Observation resets temporarily clear scene; they are not departures.
        if (!ctx.state.scene || ctx.state.completed || ctx.state.interrupted) return;
        if (ctx.state.scene === "gatehouse" && ctx.state.swordClaimed) {
            var stage = ctx.state.princeStage || 0;
            music(stage === 3 ? 16 : stage === 2 ? 8 : stage === 1 ? 4 : 2, force);
        }
    }
    function beginPrince(stage) {
        ctx.state.princeStage = stage;
        ctx.state.phase = "princes";
        effect("prince-" + stage);
        if (stage === 1) common.presentation(ctx, "princes-coming");
        restoreMusic(false);
        objective("princes");
    }
    function nextUnclearedPrince(stage) {
        while (stage <= 3 && ctx.state.clearedActors[princes[stage - 1]] === true) stage++;
        return stage;
    }
    function finishPrinces(presentEnding) {
        if (ctx.state.completed) return;
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        music(0);
        effect("cleanup");
        // A legacy snapshot with all three earned deaths may finish its
        // gameplay facts without inventing a historical finite ending.
        if (presentEnding) common.presentation(ctx, "finished");
        ctx.emit("activity.complete", {id:"sword-crota"});
        ctx.emit("strike.quest.credit", {id:"sword-crota.complete"});
    }
    function checkPractice() {
        if (ctx.state.phase !== "practice" || !ctx.state.swordClaimed || ctx.state.practiceCleared ||
            !practiceGroups.every(function(name) { return ctx.state.clearedGroups[name] === true; })) return;
        // Both guides distinguish sword practice from the three Prince fights.
        // This finite allocated-cohort gate is reconstruction, not a census of
        // every hidden Hive in a recording or a fitted elapsed-time delay.
        ctx.state.practiceCleared = true;
        var stage = nextUnclearedPrince(1);
        if (stage <= 3) beginPrince(stage);
        else finishPrinces(false);
    }
    function checkBanuk() {
        if (ctx.state.banukDefeated || ctx.state.scene !== "hellmouth") return;
        var squad = ctx.state.squads.banuk;
        var terminal = ctx.state.banukTerminal;
        // Quota consumption includes failed placements. The named terminal
        // must independently corroborate this admitted world generation.
        if (!squad || !terminal || squad.authorityGeneration !== terminal.authorityGeneration ||
            squad.generation !== terminal.authorityGeneration ||
            !Array.isArray(squad.consumedByTemplate) || squad.consumedByTemplate[1] < 1) return;
        ctx.state.banukDefeated = true;
        common.presentation(ctx, "banuk");
        ctx.state.phase = "reach-gatehouse";
        effect("banuk-cleared");
        objective("gatehouse");
    }
    function checkIntro() {
        if (ctx.state.introCleared || ctx.state.scene !== "gatehouse" || !ctx.state.banukDefeated) return;
        if (ctx.state.clearedActors["overlook-knight"] !== true || ctx.state.clearedActors.wizard !== true ||
            !introGroups.every(function(name) { return ctx.state.clearedGroups[name] === true; })) return;
        ctx.state.introCleared = true;
        common.presentation(ctx, "claim");
        ctx.state.phase = "claim-sword";
        effect("sword");
        objective("sword");
    }
    function checkPrinces() {
        if (ctx.state.completed || ctx.state.scene !== "gatehouse" || !ctx.state.swordClaimed) return;
        var stage = ctx.state.princeStage || 0;
        if (stage < 1 || ctx.state.clearedActors[princes[stage - 1]] !== true) return;
        // Qualified fixed-actor death earns the next Prince. Surviving adds
        // neither hold this transition nor get retired by it.
        var next = nextUnclearedPrince(stage + 1);
        if (next <= 3) { beginPrince(next); return; }
        // The retail end follows the third Prince; no additional Ghost or
        // deposit interaction is introduced from an unrelated controller.
        finishPrinces(true);
    }
    function restore() {
        if (ctx.state.scene === "hellmouth" && !ctx.state.banukDefeated) {
            ctx.state.phase = "banuk";
            effect("banuk");
            objective("banuk");
        } else if (ctx.state.scene === "gatehouse" && ctx.state.banukDefeated) {
            if (ctx.state.swordClaimed) {
                var legacy = typeof ctx.state.practiceCleared !== "boolean" || !Number.isInteger(ctx.state.princeStage);
                if (legacy) {
                    // Old production used wave0 before pickup and enabled all
                    // Princes together. Its old quota clears cannot establish
                    // post-pickup practice. Preserve every earned actor death,
                    // but publish one fresh practice cohort before continuing.
                    ctx.state.practiceCleared = false;
                    ctx.state.princeStage = 0;
                    practiceGroups.forEach(function(name) {
                        delete ctx.state.clearedGroups[name];
                        delete ctx.state.squads[name];
                    });
                }
                ctx.state.phase = ctx.state.practiceCleared ? "princes" : "practice";
                recoverRequiredActors();
                effect(legacy ? "restore-legacy-practice" : "restore-princes");
                objective("princes");
                restoreMusic(true);
            } else if (ctx.state.introCleared) {
                ctx.state.phase = "claim-sword";
                effect("sword");
                objective("sword");
            } else {
                ctx.state.phase = "clear-gatehouse";
                effect("intro");
                objective("clear");
            }
        } else objective(ctx.state.banukDefeated ? "gatehouse" : "hellmouth");
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.requiredActorRecoveries = {};
        ctx.state.phase = "loading";
        ctx.state.banukDefeated = false;
        ctx.state.banukTerminal = null;
        ctx.state.introCleared = false;
        ctx.state.swordClaimed = false;
        ctx.state.practiceCleared = false;
        ctx.state.princeStage = 0;
        ctx.state.swordMusicMask = 0;
        ctx.state.landingPending = true;
        ctx.state.clearedActors = {};
        ctx.state.clearedGroups = {};
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "reach-hellmouth";
        objective("hellmouth");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch ||
            (event.id === ctx.state.scene && !ctx.state.needsRestore)) return;
        var restoring = ctx.state.needsRestore === true;
        var initialAdmission = !restoring && ctx.state.scene === "" && ctx.state.sceneEpoch === 0 && ctx.state.observationEpoch === 0;
        var previousScene = ctx.state.scene || ctx.state.sceneToRestore;
        if (previousScene === "gatehouse" && event.id !== "gatehouse") music(0);
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else {
            if (!ctx.state.banukDefeated) ctx.state.banukTerminal = null;
            rememberRequiredActors();
            common.enterScene(ctx.state, event.id);
        }
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        restore();
        // No Sword-specific landing capture establishes a Playing delay.
        // Fresh route admission is a qualified reconstruction, never a timer.
        if (ctx.state.landingPending === true) {
            ctx.state.landingPending = false;
            if (initialAdmission && event.id === "route-1") common.presentation(ctx, "landing");
        }
        if (!restoring && event.id === "gatehouse" && ctx.state.banukDefeated)
            common.presentation(ctx, "tracking");
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event)) return;
        if (ctx.state.scene === "hellmouth" && ctx.state.phase === "banuk" && event.name === "henge")
            common.presentation(ctx, "ritual");
        if (ctx.state.scene === "gatehouse" && ctx.state.phase === "clear-gatehouse" && event.name === "overlook-exit")
            common.presentation(ctx, "sword-close");
    });
    ctx.on("strike.quest.kill", function(event) {
        if (ctx.state.scene !== "hellmouth" || ctx.state.phase !== "banuk" ||
            !common.accept(ctx.state, event) || event.name !== "banuk" ||
            event.combatantHash !== 0xeb3f498b || !Number.isInteger(event.authorityGeneration) ||
            event.authorityGeneration <= 0) return;
        ctx.state.banukTerminal = {authorityGeneration:event.authorityGeneration};
        checkBanuk();
    });
    ctx.on("strike.squad", function(event) {
        if (event.name === "banuk" && ctx.state.scene === "hellmouth" && ctx.state.phase === "banuk") {
            if (!common.accept(ctx.state, event)) return;
            var squad = ctx.state.squads.banuk || (ctx.state.squads.banuk = {});
            MissionCommon.observeQuotaClear(squad, event);
            checkBanuk();
        } else if (ctx.state.scene === "gatehouse" && ctx.state.phase === "clear-gatehouse" &&
            introGroups.indexOf(event.name) >= 0 && common.observeSquad(ctx, event)) {
            ctx.state.clearedGroups[event.name] = true;
            checkIntro();
        } else if (ctx.state.scene === "gatehouse" && ctx.state.phase === "practice" &&
            practiceGroups.indexOf(event.name) >= 0 && common.observeSquad(ctx, event)) {
            ctx.state.clearedGroups[event.name] = true;
            checkPractice();
        } else if (ctx.state.scene === "gatehouse" && ctx.state.phase === "princes" &&
            princeGroups.indexOf(event.name) >= 0 && princeGroups.indexOf(event.name) < ctx.state.princeStage &&
            common.observeSquad(ctx, event)) {
            ctx.state.clearedGroups[event.name] = true;
        }
    });
    function actor(event, terminal) {
        if (ctx.state.scene !== "gatehouse" || !ctx.state.banukDefeated || !common.accept(ctx.state, event)) return;
        var permitted = !ctx.state.introCleared && ["overlook-knight", "wizard"].indexOf(event.name) >= 0 ||
            ctx.state.swordClaimed && ctx.state.phase === "princes" && event.name === princes[ctx.state.princeStage - 1];
        if (!permitted) return;
        if (terminal) common.observeKill(ctx.state, event);
        else common.observeActor(ctx.state, event);
        if (permitted && common.actorDead(ctx.state, event.name)) ctx.state.clearedActors[event.name] = true;
        checkIntro();
        if (princes.indexOf(event.name) >= 0) checkPrinces();
    }
    ctx.on("strike.actor", function(event) { actor(event, false); });
    ctx.on("strike.actor.killed", function(event) { actor(event, true); });
    ctx.on("strike.object", function(event) {
        if (ctx.state.scene !== "gatehouse" || event.name !== "sword" || !ctx.state.introCleared) return;
        var object = common.observeCarry(ctx, event);
        if (!object || ctx.state.swordClaimed || object.hasLiveEntity !== true || object.hasParent !== true ||
            object.parentIsSelectedCharacter !== true || !object.parentPlayerSensor ||
            object.parentCharacterKey === "0000000000000000") return;
        ctx.state.swordClaimed = true;
        common.presentation(ctx, "equip");
        ctx.state.phase = "practice";
        effect("practice");
        restoreMusic(false);
        objective("princes");
    });
    ctx.on("strike.carry.batch-complete", function(event) {
        if (ctx.state.scene === "gatehouse" && ctx.state.introCleared && !ctx.state.completed)
            common.recoverRequiredCarry(ctx, event, "sword");
    });
    ctx.on("strike.observation.restarted", function() {
        rememberRequiredActors();
        common.restartObservations(ctx.state);
        if (!ctx.state.banukDefeated) ctx.state.banukTerminal = null;
        ctx.state.needsRestore = true;
        ctx.state.sceneToRestore = ctx.state.scene;
        ctx.state.scene = "";
    });
    ctx.on("combat.report", function(event) {
        if (!ctx.state.completed && MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (event.checkpointWipe === true && MissionCommon.isCheckpointWipe(event) && MissionCommon.checkpointScene(ctx.state, event) === "gatehouse" && ["clear-gatehouse", "claim-sword", "practice", "princes"].indexOf(ctx.state.phase) >= 0)
            MissionCommon.interruptCheckpoint(ctx.state, event);
    });
    // A qualified true wipe reconstructs this restricted scene's entry.
    // Prior scenes, personal statistics and earned movie/scan facts survive.
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        ctx.state.requiredActorRecoveries = {};
        // A proposed wipe can still be cancelled by a revive. Retire the old
        // playing occurrence only when the owned reload/retry commits.
        music(0);
        effect("checkpoint-reset");
        common.retry(ctx.state);
        ctx.state.introCleared = false;
        ctx.state.swordClaimed = false;
        ctx.state.practiceCleared = false;
        ctx.state.princeStage = 0;
        ctx.state.clearedActors = {};
        ctx.state.clearedGroups = {};
        restore();
    });
    ctx.on("player.respawned", function(event) {
        event = event || {};
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        // Pending wipes never stopped music; cancellation preserves the exact
        // same occurrence without appending another presentation command.
        if (event.checkpointCancelled === true) return;
        rememberRequiredActors();
        common.restartObservations(ctx.state);
        recoverRequiredActors();
        restoreMusic(true);
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"sword-crota"});
    });
})
