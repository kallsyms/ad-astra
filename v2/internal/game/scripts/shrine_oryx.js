(function(ctx) {
    var common = AuthoredStrikeCommon;
    // This ordinary179 definition already selects InitialInsertion8/route-1.
    // Interior checkpoint fixtures and historical joins do not own its arrival.
    var initialArrivalScene = "route-1";
    var chamberGroups = ["sq_chamber_trooper_a", "sq_chamber_trooper_b"];
    var minionGroups = [
        ["sq_minions_a_trooper_a", "sq_minions_a_thrall_a"],
        ["sq_minions_b_trooper_a", "sq_minions_b_wizard_a"], ["sq_minions_c_trooper_a", "sq_minions_c_knight_a"]
    ];
    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
    function objective(id) { ctx.emit("objective.activate", {id:id}); }
    function requiredActors() {
        if (ctx.state.scene === "gatehouse" && ctx.state.phase === "assassinate-baron" && !ctx.state.frigorisDefeated)
            return ["frigoris"];
        if (ctx.state.scene === "shrine" && ctx.state.phase === "kill-sardok" && ctx.state.ghostDeployed && !ctx.state.sardokDefeated)
            return ["sardok"];
        return [];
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
    var approaches = {
        "gate-entry": ["sq_entry_trooper_a"],
        "gate-ledge": ["sq_ledge_dreg_a", "sq_ledge_vandal_a"],
        "gate-temple": ["sq_chain_wizard", "sq_temple_shank_a", "sq_temple_vandal_a"],
        "gate-hall": ["sq_hall_dreg_a", "sq_hall_vandal_a"],
        "wisdom-fallen": ["sq_slope_dreg_a"],
        "wisdom-neck": ["sq_ledge_dreg_a", "sq_neck_knight"],
        "wisdom-reactor": ["sq_reactor_knight", "sq_reactor_anchor"],
        "reactor-entry": ["sq_ledge_dreg_a", "sq_entry_trooper_a"],
        "reactor-storage": ["sq_storage_trooper_a", "sq_storage_thrall_a"],
        "reactor-foyer": ["sq_foyer_thrall_a", "sq_foyer_knight"]
    };
    var approachActors = {"servitor":"gate-ledge", "bridge-knight":"wisdom-fallen", "storage-ogre":"reactor-storage"};
    function approachScene(id) {
        return id.indexOf("gate-") === 0 ? "gatehouse" : id.indexOf("wisdom-") === 0 ? "wisdom" : "shrine";
    }
    function travel(id) {
        // Old earned snapshots do not acquire historical finite speech.
        if (!ctx.state.travelCues || ctx.state.travelCues[id]) return;
        ctx.state.travelCues[id] = true;
        common.presentation(ctx, id);
    }
    function music(mask, force) {
        if (!force && ctx.state.musicMask === mask) return;
        ctx.state.musicMask = mask;
        effect(mask ? "music/" + mask : "music/stop");
    }
    function restoreMusic(force) {
        if (ctx.state.completed || ctx.state.interrupted || ctx.state.scene !== "shrine" || !ctx.state.shrineReached || ctx.state.sardokDefeated) return;
        music(ctx.state.chamberCleared ? 4 : 2, force);
    }
    function activate(id, restoring) { effect((restoring ? "restore-" : "") + id); }
    function restoreApproaches() {
        if (!ctx.state.approachStages) ctx.state.approachStages = {};
        Object.keys(approaches).forEach(function(id) {
            if (ctx.state.approachStages[id] && approachScene(id) === ctx.state.scene) activate(id, true);
        });
    }
    function restore(restoring) {
        if (ctx.state.completed) return;

        if (!Number.isInteger(ctx.state.reinforcements)) {
            // Older earned boss snapshots published every optional cohort,
            // without observing their clears. Keep that uncertainty explicit
            // and never recreate those possibly exhausted troops on Resume.
            ctx.state.reinforcements = ctx.state.ghostDeployed ? 2 : 0;
            ctx.state.legacyMinionsUnobserved = ctx.state.ghostDeployed === true;
        }
        if (!ctx.state.frigorisDefeated) {
            if (ctx.state.scene === "gatehouse") {
                ctx.state.phase = "assassinate-baron";
                recoverRequiredActors();
                activate("baron", restoring);
                objective("baron");
            } else {
                ctx.state.phase = "enter-hellmouth";
                objective("hellmouth");
            }
            return;
        }
        if (ctx.state.scene !== "shrine") {
            ctx.state.phase = "find-shrine";
            if (ctx.state.scene === "gatehouse") activate("baron-retired", restoring);
            if (ctx.state.scene === "wisdom") activate("wisdom", restoring);
            objective(ctx.state.scene === "wisdom" ? "wisdom" : "shrine");
            return;
        }
        if (!ctx.state.shrineReached) {
            ctx.state.phase = "find-shrine";
            activate("shrine-approach", restoring);
            objective("shrine");
        } else if (!ctx.state.chamberCleared) {
            ctx.state.phase = "take-out-hive";
            activate("chamber", restoring);
            objective("hive");
            restoreMusic(restoring);
        } else if (!ctx.state.ghostDeployed) {
            ctx.state.phase = "weaken-shrine";
            activate("ghost", restoring);
            objective("ghost");
            restoreMusic(restoring);
        } else if (!ctx.state.sardokDefeated) {
            ctx.state.phase = "kill-sardok";
            recoverRequiredActors();
            activate("sardok", restoring);
            objective("sardok");
            restoreMusic(restoring);
        } else {
            ctx.state.phase = "destroy-shrine";
            activate("core", restoring);
            objective("core");
        }
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.requiredActorRecoveries = {};
        ctx.state.phase = "loading";
        ctx.state.arrivalPresentationPending = true;
        ctx.state.introPresentationActive = false;
        ctx.state.travelCues = {};
        ctx.state.visitedScenes = {};
        ctx.state.approachStages = {};
        ctx.state.approachClears = {};
        ctx.state.clearedActors = {};
        ctx.state.musicMask = 0;
        ctx.state.frigorisDefeated = false;
        ctx.state.shrineReached = false;
        ctx.state.chamberCleared = false;
        ctx.state.ghostDeployed = false;
        ctx.state.sardokDefeated = false;
        ctx.state.reinforcements = 0;
        ctx.state.legacyMinionsUnobserved = false;
        ctx.state.clearedGroups = {};
        ctx.state.coreLive = null;
        ctx.state.coreRemovalObserved = false;
        ctx.state.pendingCoreTerminal = null;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "enter-hellmouth";
        objective("hellmouth");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch ||
            (event.id === ctx.state.scene && !ctx.state.needsRestore)) return;
        var previous = ctx.state.needsRestore ? ctx.state.sceneToRestore : ctx.state.scene;
        var restoring = ctx.state.needsRestore || !!(ctx.state.visitedScenes && ctx.state.visitedScenes[event.id]);
        if (previous === "shrine" && event.id !== "shrine") music(0);
        if (ctx.state.introPresentationActive && previous && previous !== event.id) {
            effect("music/intro-stop");
            ctx.state.introPresentationActive = false;
        }
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else {
            rememberRequiredActors();
            common.enterScene(ctx.state, event.id);
        }
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        ctx.state.coreLive = null;
        ctx.state.coreRemovalObserved = false;
        ctx.state.pendingCoreTerminal = null;
        restore(restoring);
        restoreApproaches();
        if (!restoring) effect("routes-" + event.id);
        if (ctx.state.arrivalPresentationPending === true) {
            ctx.state.arrivalPresentationPending = false;
            if (event.id === initialArrivalScene) {
                ctx.state.introPresentationActive = true;
                effect("music/intro");
                travel("landing");
            }
        }
        if (ctx.state.frigorisDefeated && event.id === "route-14") travel("tunnels");
        // Native entry volume is at the first Shrine view, before the chamber.
        if (ctx.state.frigorisDefeated && event.id === "shrine" && !restoring) common.presentation(ctx, "shrine");
        if (!ctx.state.visitedScenes) ctx.state.visitedScenes = {};
        ctx.state.visitedScenes[event.id] = true;
    });
    ctx.on("strike.trigger", function(event) {
        if (common.accept(ctx.state, event) && approaches[event.name] && approachScene(event.name) === ctx.state.scene &&
            (ctx.state.scene === "gatehouse" ? !ctx.state.frigorisDefeated : ctx.state.frigorisDefeated)) {
            if (!ctx.state.approachStages) ctx.state.approachStages = {};
            if (!ctx.state.approachStages[event.name]) {
                ctx.state.approachStages[event.name] = true;
                effect(event.name);
                if (event.name === "gate-entry") travel("fallen-near");
                if (event.name === "gate-hall") travel("baron-near");
                if (event.name === "wisdom-fallen") travel("wisdom-fallen");
            }
            return;
        }
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "shrine" ||
            !ctx.state.frigorisDefeated || ctx.state.shrineReached || event.name !== "shrine-approach") return;
        ctx.state.shrineReached = true;
        restore(false);
    });
    ctx.on("strike.interaction", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "shrine" ||
            ctx.state.phase !== "weaken-shrine" || !ctx.state.chamberCleared ||
            ctx.state.ghostDeployed || event.name !== "ghost") return;
        ctx.state.ghostDeployed = true;
        common.presentation(ctx, "deploy");
        restore(false);
    });
    function actor(event, terminal) {
        if (!common.accept(ctx.state, event)) return;
        var baron = ctx.state.scene === "gatehouse" && ctx.state.phase === "assassinate-baron" && event.name === "frigoris";
        var boss = ctx.state.scene === "shrine" && ctx.state.phase === "kill-sardok" &&
            ctx.state.ghostDeployed && event.name === "sardok";
        var stage = approachActors[event.name];
        if (stage && approachScene(stage) === ctx.state.scene && ctx.state.approachStages && ctx.state.approachStages[stage]) {
            if (terminal) common.observeKill(ctx.state, event);
            else common.observeActor(ctx.state, event);
            if (common.actorDead(ctx.state, event.name)) {
                if (!ctx.state.clearedActors) ctx.state.clearedActors = {};
                ctx.state.clearedActors[event.name] = true;
            }
            return;
        }
        if (!baron && !boss) return;
        var health = null;
        if (terminal) common.observeKill(ctx.state, event);
        else health = common.observeActor(ctx.state, event);
        // Prima describes additional enemies at 70% and 40%. BODY is a
        // raw 4-bit observation. Interior code k decodes (k-.5)/14, so 10
        // (67.86%) and 6 (39.29%) are the first representable crossings.
        // These are approximations, not recovered script constants. Zero cannot
        // release an unearned reinforcement round.
        if (boss && health !== null && health > 0) {
            [10, 6].forEach(function(threshold, index) {
                if (health <= threshold && ctx.state.reinforcements <= index) {
                    ctx.state.reinforcements = index + 1;
                    effect("reinforcements-" + (index + 1));
                }
            });
        }
        if (!common.actorDead(ctx.state, event.name)) return;
        if (baron) {
            ctx.state.frigorisDefeated = true;
            common.presentation(ctx, "baron");
        } else {
            ctx.state.sardokDefeated = true;
            music(0);
            common.presentation(ctx, "core");
        }
        restore(false);
    }
    ctx.on("strike.actor", function(event) { actor(event, false); });
    ctx.on("strike.actor.killed", function(event) { actor(event, true); });
    ctx.on("strike.squad", function(event) {
        if (common.accept(ctx.state, event)) {
            var approach = Object.keys(approaches).find(function(id) {
                return approachScene(id) === ctx.state.scene && ctx.state.approachStages && ctx.state.approachStages[id] && approaches[id].indexOf(event.name) >= 0;
            });
            if (approach) {
                if (common.observeSquad(ctx, event)) {
                    if (!ctx.state.approachClears) ctx.state.approachClears = {};
                    if (!ctx.state.approachClears[approach]) ctx.state.approachClears[approach] = {};
                    ctx.state.approachClears[approach][event.name] = true;
                }
                return;
            }
        }
        if (common.accept(ctx.state, event) && ctx.state.scene === "shrine" &&
            ctx.state.phase === "kill-sardok") {
            for (var index = 0; index <= ctx.state.reinforcements; index++) {
                if (minionGroups[index].indexOf(event.name) >= 0 && common.observeSquad(ctx, event))
                    ctx.state.clearedGroups[event.name] = true;
            }
            return;
        }
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "shrine" ||
            ctx.state.phase !== "take-out-hive" || chamberGroups.indexOf(event.name) < 0) return;
        if (common.observeSquad(ctx, event)) ctx.state.clearedGroups[event.name] = true;
        if (!chamberGroups.every(function(name) { return ctx.state.clearedGroups[name] === true; })) return;
        ctx.state.chamberCleared = true;
        common.presentation(ctx, "ghost");
        restore(false);
    });
    ctx.on("strike.object", function(event) {
        if (ctx.state.scene !== "shrine" || event.name !== "core") return;
        var object = common.observeObject(ctx.state, event);
        if (!object) return;
        if (object.hasLiveEntity === true) {
            // Native can report the current allocation only once, before
            // Sardok dies. Preserve that witness through earned phase changes.
            ctx.state.coreLive = {generation:object.authorityGeneration,
                observationEpoch:ctx.state.observationEpoch, sequence:object.sequence};
        } else if (ctx.state.phase !== "destroy-shrine" || !ctx.state.sardokDefeated) {
            // An earlier disappearance cannot become a later core diagnostic.
            ctx.state.coreLive = null;
            ctx.state.pendingCoreTerminal = null;
        } else if (object.boundDead === true && ctx.state.coreLive &&
                   ctx.state.coreLive.generation === object.authorityGeneration &&
                   ctx.state.coreLive.observationEpoch === ctx.state.observationEpoch &&
                   object.sequence > ctx.state.coreLive.sequence) {
            // Presence/removal is useful diagnostic evidence, not a destruction
            // terminal. No mission-complete, rewards or credit are emitted here.
            ctx.state.coreRemovalObserved = true;
        }
    });
    ctx.on("shrine-oryx.core-terminal", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "shrine" ||
            ctx.state.phase !== "destroy-shrine" || !ctx.state.sardokDefeated ||
            typeof event.serial !== "string" || !/^[0-9a-f]{8}$/.test(event.serial) ||
            event.serial === "00000000" || typeof event.resourceJoin !== "string" ||
            !/^[0-9a-f]{16}$/.test(event.resourceJoin) ||
            !Number.isFinite(event.atUnixMilli) || !Number.isFinite(event.expiresAtUnixMilli) ||
            event.expiresAtUnixMilli <= event.atUnixMilli) return;
        ctx.state.pendingCoreTerminal = null;
        var object = ctx.state.objects.core, live = ctx.state.coreLive;
        if (event.qualified !== true || !object || !live || object.hasLiveEntity !== true ||
            object.generation !== object.authorityGeneration ||
            object.authorityGeneration !== event.generation ||
            live.generation !== object.authorityGeneration || live.sequence !== object.sequence ||
            live.observationEpoch !== ctx.state.observationEpoch) return;
        ctx.state.pendingCoreTerminal = {generation:object.authorityGeneration,
            sequence:object.sequence, epoch:ctx.state.sceneEpoch,
            observationEpoch:ctx.state.observationEpoch, resourceJoin:event.resourceJoin,
            serial:event.serial, atUnixMilli:event.atUnixMilli,
            expiresAtUnixMilli:event.expiresAtUnixMilli};
    });
    ctx.on("shrine-oryx.core-observation", function(event) {
        var pending = ctx.state.pendingCoreTerminal;
        if (!pending || !common.accept(ctx.state, event) || ctx.state.scene !== "shrine" ||
            ctx.state.phase !== "destroy-shrine" || !ctx.state.sardokDefeated ||
            event.name !== "core" || !Number.isInteger(event.sequence) || event.sequence <= 0) return;
        var object = ctx.state.objects.core;
        if (!object || object.sequence !== event.sequence || event.sequence <= pending.sequence) return;
        ctx.state.pendingCoreTerminal = null;
        if (event.removed !== true || event.generation !== pending.generation ||
            event.resourceJoin !== pending.resourceJoin || pending.epoch !== ctx.state.sceneEpoch ||
            pending.observationEpoch !== ctx.state.observationEpoch ||
            !Number.isFinite(event.atUnixMilli) || event.atUnixMilli < pending.atUnixMilli ||
            event.atUnixMilli > pending.expiresAtUnixMilli || object.hasLiveEntity !== false ||
            object.boundDead !== true || object.generation !== pending.generation ||
            object.authorityGeneration !== pending.generation || !ctx.state.coreRemovalObserved) return;
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        effect("cleanup");
        common.presentation(ctx, "finished");
        ctx.emit("activity.complete", {id:"shrine-oryx"});
    });
    ctx.on("shrine-oryx.core-terminal.invalidated", function(event) {
        if (common.accept(ctx.state, event)) ctx.state.pendingCoreTerminal = null;
    });
    ctx.on("strike.observation.restarted", function() {
        rememberRequiredActors();
        common.restartObservations(ctx.state);
        ctx.state.coreLive = null;
        ctx.state.coreRemovalObserved = false;
        ctx.state.pendingCoreTerminal = null;
        ctx.state.needsRestore = true;
        ctx.state.sceneToRestore = ctx.state.scene;
        ctx.state.scene = "";
    });
    ctx.on("combat.report", function(event) {
        if (!ctx.state.completed && MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (event.checkpointWipe === true && MissionCommon.isCheckpointWipe(event) && (MissionCommon.checkpointScene(ctx.state, event) === "wisdom" && ctx.state.phase === "find-shrine" || MissionCommon.checkpointScene(ctx.state, event) === "shrine" && ["find-shrine", "take-out-hive", "weaken-shrine", "kill-sardok", "destroy-shrine"].indexOf(ctx.state.phase) >= 0))
            if (MissionCommon.interruptCheckpoint(ctx.state, event) && !ctx.state.checkpointTarget) music(0);
    });
    // A qualified true wipe reconstructs this restricted scene's entry.
    // Prior scenes, personal statistics and earned movie/scan facts survive.
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        ctx.state.requiredActorRecoveries = {};
        music(0);
        effect("checkpoint-reset");
        common.retry(ctx.state);
        if (!ctx.state.approachStages) ctx.state.approachStages = {};
        if (!ctx.state.approachClears) ctx.state.approachClears = {};
        Object.keys(approaches).forEach(function(id) {
            if (approachScene(id) === ctx.state.scene) {
                delete ctx.state.approachStages[id];
                delete ctx.state.approachClears[id];
            }
        });
        Object.keys(approachActors).forEach(function(id) {
            if (approachScene(approachActors[id]) === ctx.state.scene && ctx.state.clearedActors) delete ctx.state.clearedActors[id];
        });
        ctx.state.coreLive = null;
        ctx.state.coreRemovalObserved = false;
        ctx.state.pendingCoreTerminal = null;
        if (ctx.state.scene === "shrine") {
            ctx.state.shrineReached = false;
            ctx.state.chamberCleared = false;
            ctx.state.ghostDeployed = false;
            ctx.state.sardokDefeated = false;
            ctx.state.reinforcements = 0;
            ctx.state.legacyMinionsUnobserved = false;
            ctx.state.clearedGroups = {};
        }
        restore(false);
        effect("routes-" + ctx.state.scene);
    });
    ctx.on("player.respawned", function(event) {
        event = event || {};
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (event.checkpointCancelled === true) return;
        rememberRequiredActors();
        common.restartObservations(ctx.state);
        ctx.state.coreLive = null;
        ctx.state.coreRemovalObserved = false;
        ctx.state.pendingCoreTerminal = null;
        recoverRequiredActors();
        restoreMusic(true);
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"shrine-oryx"});
    });
})
