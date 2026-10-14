(function(ctx) {
    var common = AuthoredStrikeCommon;
    var chamberGroups = ["sq_chamber_trooper_a", "sq_chamber_trooper_b"];
    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
    function objective(id) { ctx.emit("objective.activate", {id:id}); }
    function restore() {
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
        restore();
    });
    ctx.on("strike.interaction", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "shrine" ||
            ctx.state.phase !== "weaken-shrine" || !ctx.state.chamberCleared ||
            ctx.state.ghostDeployed || event.name !== "ghost") return;
        ctx.state.ghostDeployed = true;
        restore();
    });
    function actor(event, terminal) {
        if (!common.accept(ctx.state, event)) return;
        var baron = ctx.state.scene === "gatehouse" && ctx.state.phase === "assassinate-baron" && event.name === "frigoris";
        var boss = ctx.state.scene === "shrine" && ctx.state.phase === "kill-sardok" &&
            ctx.state.ghostDeployed && event.name === "sardok";
        if (!baron && !boss) return;
        if (terminal) common.observeKill(ctx.state, event);
        else common.observeActor(ctx.state, event);
        if (!common.actorDead(ctx.state, event.name)) return;
        if (baron) ctx.state.frigorisDefeated = true;
        else ctx.state.sardokDefeated = true;
        restore();
    }
    ctx.on("strike.actor", function(event) { actor(event, false); });
    ctx.on("strike.actor.killed", function(event) { actor(event, true); });
    ctx.on("strike.squad", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "shrine" ||
            ctx.state.phase !== "take-out-hive" || chamberGroups.indexOf(event.name) < 0) return;
        if (common.observeSquad(ctx, event)) ctx.state.clearedGroups[event.name] = true;
        if (!chamberGroups.every(function(name) { return ctx.state.clearedGroups[name] === true; })) return;
        ctx.state.chamberCleared = true;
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
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"shrine-oryx"});
    });
})
