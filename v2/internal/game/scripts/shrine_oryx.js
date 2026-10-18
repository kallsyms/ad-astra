(function(ctx) {
    var common = AuthoredStrikeCommon;
    var chamberGroups = ["sq_chamber_trooper_a", "sq_chamber_trooper_b"];
    var minionGroups = [
        ["sq_minions_a_trooper_a", "sq_minions_a_thrall_a"],
        ["sq_minions_b_trooper_a"], ["sq_minions_c_trooper_a"]
    ];
    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
    function objective(id) { ctx.emit("objective.activate", {id:id}); }
    function restore() {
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
                effect("baron");
                objective("baron");
            } else {
                ctx.state.phase = "enter-hellmouth";
                objective("hellmouth");
            }
            return;
        }
        if (ctx.state.scene !== "shrine") {
            ctx.state.phase = "find-shrine";
            if (ctx.state.scene === "gatehouse") effect("baron-retired");
            if (ctx.state.scene === "wisdom") effect("wisdom");
            objective(ctx.state.scene === "wisdom" ? "wisdom" : "shrine");
            return;
        }
        if (!ctx.state.shrineReached) {
            ctx.state.phase = "find-shrine";
            effect("shrine-approach");
            objective("shrine");
        } else if (!ctx.state.chamberCleared) {
            ctx.state.phase = "take-out-hive";
            effect("chamber");
            objective("hive");
        } else if (!ctx.state.ghostDeployed) {
            ctx.state.phase = "weaken-shrine";
            effect("ghost");
            objective("ghost");
        } else if (!ctx.state.sardokDefeated) {
            ctx.state.phase = "kill-sardok";
            effect("sardok");
            objective("sardok");
        } else {
            ctx.state.phase = "destroy-shrine";
            effect("core");
            objective("core");
        }
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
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
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else common.enterScene(ctx.state, event.id);
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        ctx.state.coreLive = null;
        ctx.state.coreRemovalObserved = false;
        ctx.state.pendingCoreTerminal = null;
        restore();
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "shrine" ||
            !ctx.state.frigorisDefeated || ctx.state.shrineReached || event.name !== "shrine-approach") return;
        ctx.state.shrineReached = true;
        common.presentation(ctx, "shrine");
        restore();
    });
    ctx.on("strike.interaction", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "shrine" ||
            ctx.state.phase !== "weaken-shrine" || !ctx.state.chamberCleared ||
            ctx.state.ghostDeployed || event.name !== "ghost") return;
        ctx.state.ghostDeployed = true;
        common.presentation(ctx, "deploy");
        restore();
    });
    function actor(event, terminal) {
        if (!common.accept(ctx.state, event)) return;
        var baron = ctx.state.scene === "gatehouse" && ctx.state.phase === "assassinate-baron" && event.name === "frigoris";
        var boss = ctx.state.scene === "shrine" && ctx.state.phase === "kill-sardok" &&
            ctx.state.ghostDeployed && event.name === "sardok";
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
            common.presentation(ctx, "core");
        }
        restore();
    }
    ctx.on("strike.actor", function(event) { actor(event, false); });
    ctx.on("strike.actor.killed", function(event) { actor(event, true); });
    ctx.on("strike.squad", function(event) {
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
        restore();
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
        common.presentation(ctx, "finished");
        ctx.emit("activity.complete", {id:"shrine-oryx"});
    });
    ctx.on("shrine-oryx.core-terminal.invalidated", function(event) {
        if (common.accept(ctx.state, event)) ctx.state.pendingCoreTerminal = null;
    });
    ctx.on("strike.observation.restarted", function() {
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
            MissionCommon.interruptCheckpoint(ctx.state, event);
    });
    // A qualified true wipe reconstructs this restricted scene's entry.
    // Prior scenes, personal statistics and earned movie/scan facts survive.
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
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
        restore();
    });
    ctx.on("player.respawned", function(event) {
        event = event || {};
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (event.checkpointCancelled === true) return;
        common.restartObservations(ctx.state);
        ctx.state.coreLive = null;
        ctx.state.coreRemovalObserved = false;
        ctx.state.pendingCoreTerminal = null;
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"shrine-oryx"});
    });
})
