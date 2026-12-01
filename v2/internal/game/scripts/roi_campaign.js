(function(ctx) {
    var common = AuthoredStrikeCommon;
    var policy = ROICampaignPolicy;

    function stage() { return policy.stages[ctx.state.stageIndex]; }
    function present(retry) {
        if (ctx.state.completed || ctx.state.interrupted) return;
        ctx.state.phase = stage().id;
        if (stage().cinematic) {
            ctx.emit("cinematic.activate", {id:stage().cinematic});
            return;
        }
        ctx.emit("objective.activate", {id: stage().id});
        if (ctx.state.scene !== "") ctx.emit("encounter.activate", {id: retry ? "retry" : "current"});
    }
    function accepts(type, event) {
        return common.accept(ctx.state, event) && stage().scene === ctx.state.scene &&
            stage().conditions.some(function(condition) {
                return condition.type === type && condition.name === event.name;
            });
    }
    function earn(type, event, retiredCinematic) {
        if (retiredCinematic !== true && !accepts(type, event)) return;
        ctx.state.stageProofs[type + "/" + event.name] = true;
        if (!stage().conditions.every(function(condition) {
            return ctx.state.stageProofs[condition.type + "/" + condition.name] === true;
        })) {
            ctx.emit("encounter.activate", {id:"current"});
            return;
        }
        ctx.state.earnedStages[stage().id] = true;
        ctx.state.stageIndex++;
        ctx.state.stageProofs = {};
        ctx.state.interactionRevision++;
        if (ctx.state.stageIndex < policy.stages.length) {
            present(false);
            return;
        }
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        ctx.emit("encounter.activate", {id: "finished"});
        ctx.emit("activity.complete", {id: policy.kind});
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.stageIndex = 0;
        ctx.state.stageProofs = {};
        ctx.state.earnedStages = {};
        ctx.state.interactionRevision = 1;
        ctx.state.scanSequences = {};
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase === "loading") present(false);
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch ||
            (event.id === ctx.state.scene && !ctx.state.needsRestore)) return;
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else common.enterScene(ctx.state, event.id);
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        ctx.state.interactionRevision++;
        ctx.state.scanSequences = {};
        present(false);
        earn("scene", {name:event.id, scene:ctx.state.scene, epoch:ctx.state.sceneEpoch,
            observationEpoch:ctx.state.observationEpoch});
    });
    ctx.on("strike.trigger", function(event) { earn("trigger", event); });
    ctx.on("roi.monitor", function(event) {
        if (event.trusted !== true || event.revision !== ctx.state.interactionRevision ||
            !Number.isInteger(event.sequence) || event.sequence <= 0 || !Number.isInteger(event.count) || event.count <= 0) return;
        earn("monitor",event);
    });
    ctx.on("strike.squad", function(event) {
        if (accepts("squad", event) && common.observeSquad(ctx, event)) earn("squad", event);
    });
    ctx.on("strike.ghost-link", function(event) {
        if (!accepts("ghost-link", event) || !Number.isInteger(event.sequence) || event.sequence <= 0 ||
            event.sequence <= (ctx.state.scanSequences[event.name] || 0) ||
            event.authorityRevision !== ctx.state.interactionRevision ||
            event.restartRevision !== event.authorityRevision || typeof event.scanning !== "boolean" ||
            !Number.isFinite(event.normalizedProgress) || event.normalizedProgress < 0) return;
        ctx.state.scanSequences[event.name] = event.sequence;
        if (event.normalizedProgress >= 1) earn("ghost-link", event);
    });
    ctx.on("strike.object", function(event) {
        if (common.accept(ctx.state,event) && stage().scene === ctx.state.scene &&
            (stage().carries || []).indexOf(event.name) >= 0) {
            common.observeCarry(ctx,event);
            return;
        }
        if (accepts("carried",event)) {
            var relic = common.observeCarry(ctx,event);
            if (relic && relic.hasLiveEntity && relic.parentIsSelectedCharacter && relic.parentPlayerSensor) earn("carried",event);
            return;
        }
        if (accepts("carry-deposit",event)) {
            var deposit = common.observeObject(ctx.state,event);
            if (deposit && deposit.interactionAccepted) {
                common.refreshCarryAuthorization(ctx);
                earn("carry-deposit",event);
            }
            return;
        }
        if (accepts("bound-object-dead", event)) {
            var previous = ctx.state.objects[event.name];
            var lived = previous && previous.authorityGeneration === event.authorityGeneration && previous.hadLiveEntity === true;
            var bound = common.observeObject(ctx.state, event);
            if (!bound) return;
            bound.hadLiveEntity = lived || bound.hasLiveEntity;
            // The requested native bound-entity value exists only for a valid,
            // nonremoved entity. Together with the explicit damage-death bit,
            // this differs from a missing/unloaded object's ordinary false.
            if (bound.hadLiveEntity && bound.boundDead) earn("bound-object-dead", event);
            return;
        }
        if (!accepts("interaction", event)) return;
        var object = common.observeObject(ctx.state, event);
        if (object && object.interactionAccepted &&
            object.authorityInteractionRevision === ctx.state.interactionRevision) earn("interaction", event);
    });
    ctx.on("strike.object.destroyed", function(event) {
        if (accepts("object-destroyed", event) && common.observeObjectDestruction(ctx.state, event))
            earn("object-destroyed", event);
    });
    ctx.on("strike.carry.batch-complete", function(event) {
        if (!common.accept(ctx.state,event) || stage().scene !== ctx.state.scene) return;
        (stage().carries || []).forEach(function(id) {
            if (ctx.state.stageProofs["carry-deposit/" + id + "-deposit"] !== true)
                common.recoverRequiredCarry(ctx,event,id);
        });
    });
    ctx.on("strike.actor", function(event) {
        if (!common.accept(ctx.state,event) || stage().scene !== ctx.state.scene ||
            (stage().actors || []).indexOf(event.name) < 0) return;
        common.observeActor(ctx.state, event);
        if (common.actorDead(ctx.state, event.name)) earn("actor", event);
    });
    ctx.on("strike.actor.killed", function(event) {
        if (accepts("actor", event) && common.observeKill(ctx.state, event)) earn("actor", event);
    });
    ctx.on("strike.actor.cohort.dead", function(event) {
        if (event.trusted !== true) return;
        event.name = event.id;
        earn("cohort", event);
    });
    ctx.on("roi.cinematic.retired", function(event) {
        if (ctx.state.completed || stage().cinematic !== event.id || !Number.isInteger(event.serial) || event.serial <= 0) return;
        earn("cinematic-retired", {name:event.id}, true);
    });
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
        if (ctx.state.completed) return;
        ctx.state.needsRestore = true;
        ctx.state.sceneToRestore = ctx.state.scene;
        ctx.state.scene = "";
        ctx.state.interactionRevision++;
        ctx.state.scanSequences = {};
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (MissionCommon.isCheckpointWipe(event)) MissionCommon.interruptCheckpoint(ctx.state, event);
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1 || !MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
        ctx.state.stageProofs = {};
        ctx.state.interactionRevision++;
        ctx.state.scanSequences = {};
        present(true);
    });
    ctx.on("player.respawned", function(event) {
        if (!ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (event.checkpointCancelled !== true) {
            common.restartObservations(ctx.state);
            ctx.state.interactionRevision++;
            ctx.state.scanSequences = {};
        }
        present(false);
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:policy.kind});
    });
})
