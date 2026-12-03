(function(ctx) {
    var common = AuthoredStrikeCommon;
    var policy = ROICampaignPolicy;

    function stage() { return policy.stages[ctx.state.stageIndex]; }
    function validClock(at) {
        return Number.isSafeInteger(at) && at > 0;
    }
    function startEscape(at) {
        var duration = stage().timeLimitMillis;
        if (!duration || ctx.state.escapeDeadline || !validClock(at) ||
            !Number.isSafeInteger(at + duration)) return false;
        ctx.state.escapeDeadline = at + duration;
        return true;
    }
    function expireEscape(at) {
        if (ctx.state.escapeExpired === true || !stage().timeLimitMillis ||
            !ctx.state.escapeDeadline || !validClock(at) || at < ctx.state.escapeDeadline ||
            ctx.state.scene !== stage().scene) return;
        ctx.state.escapeExpired = true;
        ctx.state.interrupted = true;
        ctx.state.checkpointRequired = true;
        present(false);
    }
    function rewindEscape() {
        if (!stage().timeLimitMillis) return;
        ctx.state.stageIndex--;
        delete ctx.state.earnedStages[stage().id];
        delete ctx.state.escapeDeadline;
        delete ctx.state.escapeExpired;
        delete ctx.state.checkpointRequired;
    }
    function present(retry) {
        if (ctx.state.completed || (ctx.state.interrupted && ctx.state.escapeExpired !== true)) return;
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
    function validArtilleryReceipt(receipt, state) {
        if (!receipt || typeof receipt.scope !== "string" ||
            !Number.isInteger(receipt.generation) || receipt.generation < 1 || receipt.generation > 0x7fffffff ||
            !Number.isInteger(receipt.liveSequence) || receipt.liveSequence < 1 ||
            !Number.isInteger(receipt.retiredSequence) || receipt.retiredSequence <= receipt.liveSequence ||
            receipt.retiredSequence > 0xffffffff) return false;
        // The journal belongs to one activity. A legacy receipt identifies
        // its observation scope, which may precede the saved retry epoch.
        var scope = /^[0-9a-f]{64}\/[0-9a-f]{16}\/[0-9a-f]{16}\/[0-9a-f]+\/[0-9a-f]{2}\/[0-9a-f]{64}\/(\d+)\/(\d+)\/(\d+)$/.exec(receipt.scope);
        return scope !== null && Number(scope[1]) <= state.sceneEpoch && Number(scope[2]) <= state.observationEpoch &&
            Number(scope[3]) > 0 && Number(scope[3]) <= state.interactionRevision;
    }
    function retainArtilleryProofs(state, receipts) {
        var retained = {};
        var current = policy.stages[state.stageIndex];
        if (policy.kind !== "the-plaguelands" || !current || current.id !== "disable-guns") return retained;
        var proofs = state.stageProofs || {};
        current.conditions.forEach(function(condition) {
            if (condition.type !== "bound-object-dead") return;
            var proof = "bound-object-dead/" + condition.name;
            if (proofs[proof] === true || receipts && validArtilleryReceipt(receipts[condition.name], state)) retained[proof] = true;
        });
        return retained;
    }
    if (policy.kind === "the-plaguelands") {
        ctx.version(1);
        ctx.migrate(0, function(state) {
            var current = policy.stages[state.stageIndex];
            if (current && current.id === "disable-guns")
                state.stageProofs = retainArtilleryProofs(state, state.plagueDestructibleRetirements);
        });
    }
    function earn(type, event, retiredCinematic) {
        if (retiredCinematic !== true && !accepts(type, event)) return false;
        if (stage().timeLimitMillis) {
            if (!validClock(event.atUnixMilli) || !ctx.state.escapeDeadline ||
                event.atUnixMilli < ctx.state.escapeDeadline - stage().timeLimitMillis) return false;
            if (event.atUnixMilli >= ctx.state.escapeDeadline) {
                expireEscape(event.atUnixMilli);
                return false;
            }
        }
        ctx.state.stageProofs[type + "/" + event.name] = true;
        if (!stage().conditions.every(function(condition) {
            return ctx.state.stageProofs[condition.type + "/" + condition.name] === true;
        })) {
            ctx.emit("encounter.activate", {id:"current"});
            return false;
        }
        var finishedEscape = Boolean(stage().timeLimitMillis);
        if (finishedEscape) delete ctx.state.escapeDeadline;
        ctx.state.earnedStages[stage().id] = true;
        ctx.state.stageIndex++;
        ctx.state.stageProofs = {};
        ctx.state.interactionRevision++;
        if (ctx.state.stageIndex < policy.stages.length) {
            if (finishedEscape) ctx.emit("encounter.activate", {id:"finished"});
            startEscape(event.atUnixMilli);
            present(false);
            return true;
        }
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        ctx.emit("encounter.activate", {id: "finished"});
        ctx.emit("activity.complete", {id: policy.kind});
        return true;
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
        var previousScene = ctx.state.scene;
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else common.enterScene(ctx.state, event.id);
        if (ctx.state.escapeExpired === true) ctx.state.interrupted = true;
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        ctx.state.interactionRevision++;
        ctx.state.scanSequences = {};
        var ready = {name: previousScene, scene:ctx.state.scene, epoch:ctx.state.sceneEpoch,
            observationEpoch:ctx.state.observationEpoch};
        // A transition witness needs both settled scenes in this observation
        // epoch. Do not present the old objective after advancing to the next.
        if (previousScene !== "" && earn("scene-from", ready)) return;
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
    ctx.on("roi.escape.started", function(event) {
        if (ctx.state.completed || ctx.state.interrupted || event.scene !== ctx.state.scene ||
            ctx.state.scene !== stage().scene || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch) return;
        if (startEscape(event.atUnixMilli)) {
            ctx.state.interactionRevision++;
            present(false);
        }
    });
    ctx.on("roi.escape.elapsed", function(event) {
        if (ctx.state.completed || event.deadline !== ctx.state.escapeDeadline) return;
        expireEscape(event.atUnixMilli);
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
        if (accepts("carried",event)) {
            var relic = common.observeCarry(ctx,event);
            if (relic && relic.hasLiveEntity && relic.parentIsSelectedCharacter && relic.parentPlayerSensor) earn("carried",event);
            return;
        }
        if (common.accept(ctx.state,event) && stage().scene === ctx.state.scene &&
            (stage().carries || []).indexOf(event.name) >= 0) {
            common.observeCarry(ctx,event);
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
    // This source-qualified F4 withdrawal is a separate witness from a
    // requested bound-dead value. The adapter admits only Plaguelands' exact
    // installed targets against committed and published authority.
    ctx.on("roi.plague.destructible.scope", function(event) {
        if (policy.kind !== "the-plaguelands" || typeof event.scope !== "string" ||
            event.scope === ctx.state.plagueDestructibleScope) return;
        ctx.state.plagueDestructibleScope = event.scope;
        ctx.state.plagueDestructibleScopeRevision = (ctx.state.plagueDestructibleScopeRevision || 0) + 1;
        ctx.state.plagueDestructibleLives = {};
    });
    ctx.on("roi.plague.destructible.sample", function(event) {
        var phase = ctx.state.phase;
        if (policy.kind !== "the-plaguelands" || (phase !== "destroy-shield-generators" && phase !== "disable-guns") ||
            !accepts("bound-object-dead", event) ||
            !event.scope || event.scope !== ctx.state.plagueDestructibleScope ||
            event.scopeRevision !== ctx.state.plagueDestructibleScopeRevision ||
            !Number.isInteger(event.generation) || event.generation <= 0 ||
            !Number.isInteger(event.sequence) || event.sequence <= 0 ||
            typeof event.live !== "boolean" || typeof event.bound !== "boolean" ||
            ctx.state.stageProofs["bound-object-dead/" + event.name] === true) return;
        var lives = ctx.state.plagueDestructibleLives;
        var previous = lives[event.name];
        if (previous && previous.generation === event.generation &&
            previous.sequence >= event.sequence) return;
        if (event.live && event.bound) {
            lives[event.name] = {generation:event.generation, sequence:event.sequence};
            return;
        }
        if (event.live || event.bound || !previous || previous.generation !== event.generation) return;
        ctx.state.plagueDestructibleRetirements = ctx.state.plagueDestructibleRetirements || {};
        ctx.state.plagueDestructibleRetirements[event.name] = {scope: event.scope, generation:event.generation,
            liveSequence:previous.sequence, retiredSequence:event.sequence};
        earn("bound-object-dead", event);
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
        var sceneToRestore = ctx.state.scene || ctx.state.sceneToRestore;
        common.restartObservations(ctx.state);
        if (ctx.state.completed) return;
        ctx.state.needsRestore = true;
        ctx.state.sceneToRestore = sceneToRestore;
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
        rewindEscape();
        ctx.state.stageProofs = retainArtilleryProofs(ctx.state);
        ctx.state.interactionRevision++;
        ctx.state.scanSequences = {};
        present(true);
    });
    ctx.on("player.respawned", function(event) {
        if (ctx.state.checkpointRequired === true || !ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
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
