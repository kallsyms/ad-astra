var AuthoredStrikeCommon = {
    isCheckpointWipe: function(event) {
        return MissionCommon.isCheckpointWipe(event);
    },
    initialize: function(state) {
        state.scene = "";
        state.sceneEpoch = 0;
        state.observationEpoch = 0;
        state.squads = {};
        state.actors = {};
        state.objects = {};
        state.carryRevisions = {};
        state.carryRecoveryRequests = {};
        state.actorCohortRecoveryRequests = {};
        state.actorAvailability = {};
        state.presentationCues = {};
        state.interrupted = false;
        state.completed = false;
        state.stats = {kills:0, primary:0, precision:0, deaths:0};
    },
    presentation: function(ctx, id, ownership) {
        return MissionCommon.presentation(ctx, id, ownership);
    },
    accept: function(state, event) {
        return !state.completed && !state.interrupted && event.scene === state.scene &&
            event.epoch === state.sceneEpoch && event.observationEpoch === state.observationEpoch;
    },
    enterScene: function(state, id) {
        state.scene = id;
        this.retry(state);
    },
    retry: function(state) {
        delete state.checkpointTarget;
        this.advanceCarryRevisions(state);
        state.sceneEpoch++;
        state.squads = {};
        state.actors = {};
        state.objects = {};
        state.carryRecoveryRequests = {};
        state.actorCohortRecoveryRequests = {};
        state.actorAvailability = {};
        state.interrupted = false;
    },
    restartObservations: function(state) {
        MissionCommon.retireCheckpointTarget(state);
        this.advanceCarryRevisions(state);
        state.observationEpoch++;
        state.objects = {};
        state.carryRecoveryRequests = {};
        state.actorCohortRecoveryRequests = {};
        state.actorAvailability = {};
        Object.keys(state.squads).forEach(function(name) {
            var squad = state.squads[name];
            squad.sequence = 0;
            delete squad.generation;
            delete squad.consumedByTemplate;
        });
        Object.keys(state.actors).forEach(function(name) {
            var actor = state.actors[name];
            actor.sequence = 0;
            delete actor.generation;
            delete actor.bodyVitality;
            delete actor.shieldVitality;
            // Terminal proof belongs to the observation epoch that admitted
            // it. A later getter cannot corroborate an earlier connection.
            delete actor.killReported;
            delete actor.requiresDeathWitness;
            delete actor.allowsRetiredDeathWitness;
            delete actor.destructionReported;
            delete actor.destructionSequence;
            delete actor.destructionCurrentLifetime;
            delete actor.killTerminalSequence;
            actor.boundWitness = false;
        });
    },
    // Only the adapter's opted-in, committed and successfully published F2
    // observations enter here. A pending checkpoint may hold active actors,
    // kills and objectives while this separate availability record stays live.
    recordActorAvailability: function(state, event) {
        if (state.completed || event.scene !== state.scene || event.epoch !== state.sceneEpoch ||
            event.observationEpoch !== state.observationEpoch || typeof event.name !== "string" || !event.name ||
            !Number.isInteger(event.sequence) || event.sequence <= 0 ||
            !Number.isInteger(event.generation) || event.generation <= 0 || event.generation > 2147483647 ||
            event.generation !== event.authorityGeneration || typeof event.retired !== "boolean" ||
            event.bodyVitality !== undefined && (!Number.isInteger(event.bodyVitality) || event.bodyVitality < 0 || event.bodyVitality > 15)) return;
        var observations = state.actorAvailability || (state.actorAvailability = {});
        var previous = observations[event.name];
        if (previous && (event.generation < previous.generation ||
            event.generation === previous.generation && event.sequence <= previous.sequence)) return;
        var observation = previous && previous.generation === event.generation ? previous : {};
        observation.generation = event.generation;
        observation.sequence = event.sequence;
        observation.retired = event.retired;
        observation.scene = event.scene;
        observation.epoch = event.epoch;
        observation.observationEpoch = event.observationEpoch;
        if (event.bodyVitality !== undefined) observation.bodyVitality = event.bodyVitality;
        observations[event.name] = observation;
    },
    // An issued request suppresses only its exact life. A separately published
    // new generation can become unavailable during a hold before active actor
    // bookkeeping acknowledges it; that newer life must not inherit the guard.
    unavailableActorRecovery: function(state, name, pending, legacyQualified) {
        var proof = (state.actorAvailability || {})[name];
        // Retained journals can predate passive collection. The owner may
        // supply only its existing independently qualified retirement receipt;
        // an ordinary retired actor is never enough. A newer passive living
        // observation always wins over the old receipt.
        if (!proof && legacyQualified) {
            var actor = (state.actors || {})[name];
            if (actor && Number.isInteger(actor.generation) && actor.generation > 0 && actor.generation < 2147483647 &&
                actor.generation === actor.authorityGeneration && actor.retired === true && actor.bodyVitality === 0 &&
                legacyQualified.generation === actor.generation && legacyQualified.sequence === actor.sequence &&
                legacyQualified.epoch === state.sceneEpoch &&
                (legacyQualified.observationEpoch === undefined || legacyQualified.observationEpoch === state.observationEpoch)) {
                proof = {generation:actor.generation, sequence:actor.sequence, retired:true, bodyVitality:0,
                    scene:state.scene, epoch:state.sceneEpoch, observationEpoch:state.observationEpoch};
            }
        }
        if (!proof || proof.scene !== state.scene || proof.epoch !== state.sceneEpoch ||
            proof.observationEpoch !== state.observationEpoch || !proof.retired || proof.bodyVitality !== 0) return null;
        if (pending && pending.issued && pending.epoch === proof.epoch && pending.generation === proof.generation &&
            (!pending.name || pending.name === name) && (!pending.scene || pending.scene === proof.scene)) return null;
        return proof;
    },
    nextCarryRevision: function(state, name) {
        if (!state.carryRevisions) state.carryRevisions = {};
        var previous = state.carryRevisions[name] || 0;
        if (!Number.isInteger(previous) || previous < 0 || previous >= 2147483647)
            throw new Error("carry interaction revision exhausted");
        state.carryRevisions[name] = previous + 1;
        return previous + 1;
    },
    advanceCarryRevisions: function(state) {
        var common = this;
        Object.keys(state.carryRevisions || {}).forEach(function(name) {
            var revision = common.nextCarryRevision(state, name);
            if (state.objects && state.objects[name]) state.objects[name].carryRevision = revision;
        });
    },
    refreshCarryAuthorization: function(ctx) {
        this.advanceCarryRevisions(ctx.state);
        ctx.emit("encounter.activate", {id:"strike.carry.changed"});
    },
    observeCarry: function(ctx, event) {
        var previous = ctx.state.objects && ctx.state.objects[event.name];
        var identity = previous && previous.carryIdentity;
        var hadLiveEntity = previous && previous.authorityGeneration === event.authorityGeneration &&
            previous.hadLiveEntity === true;
        var object = this.observeObject(ctx.state, event);
        if (!object) return null;
        object.hadLiveEntity = hadLiveEntity || object.hasLiveEntity;
        var player = object.parentPlayerSensor;
        var parent = object.hasLiveEntity && object.hasParent && player &&
            object.parentCharacterKey !== "0000000000000000" ?
            object.parentCharacterKey + "/" + player.registry + "/" + player.index : "";
        object.carryIdentity = object.authorityGeneration + "/" + parent;
        if (identity !== object.carryIdentity) {
            object.carryRevision = this.nextCarryRevision(ctx.state, event.name);
            ctx.emit("encounter.activate", {id:"strike.carry.changed"});
        }
        return object;
    },
    recoverRequiredCarry: function(ctx, event, name) {
        var state = ctx.state;
        if (!this.accept(state, event) || typeof name !== "string" || !name ||
            !Array.isArray(event.boundDeaths) || typeof event.resourceJoin !== "string" ||
            !/^[0-9a-f]{16}$/.test(event.resourceJoin)) return false;
        var object = state.objects && state.objects[name];
        if (!object || object.hadLiveEntity !== true || object.hasLiveEntity !== false ||
            object.boundDead !== true || object.generation !== object.authorityGeneration) return false;
        var currentDeath = event.boundDeaths.some(function(death) {
            return death.name === name && death.authorityGeneration === object.authorityGeneration &&
                death.sequence === object.sequence;
        });
        if (!currentDeath) return false;
        var requests = state.carryRecoveryRequests || (state.carryRecoveryRequests = {});
        var previous = requests[name];
        if (previous && previous.authorityGeneration === object.authorityGeneration &&
            previous.epoch === state.sceneEpoch && previous.observationEpoch === state.observationEpoch &&
            previous.resourceJoin === event.resourceJoin) return false;
        requests[name] = {
            scene:state.scene, epoch:state.sceneEpoch, observationEpoch:state.observationEpoch,
            resourceJoin:event.resourceJoin, authorityGeneration:object.authorityGeneration,
            sequence:object.sequence
        };
        ctx.emit("encounter.activate", {id:"strike.carry.recover"});
        return true;
    },
    pendingCohortCheckpoint: function(state) {
        var target = state.checkpointTarget;
        return state.interrupted === true && state.completed !== true && state.checkpointRequired !== true &&
            typeof state.phase === "string" && state.phase.length > 0 &&
            target && target.scene === state.scene && target.phase === state.phase &&
            target.epoch === state.sceneEpoch && Number.isInteger(target.index) && target.index >= 0;
    },
    recordCohortRecovery: function(state,event) {
        if (!this.pendingCohortCheckpoint(state) || event.qualified !== true ||
            typeof event.id !== "string" || !event.id || event.scene !== state.scene ||
            event.epoch !== state.sceneEpoch || event.observationEpoch !== state.observationEpoch ||
            !Number.isInteger(event.authorityGeneration) || event.authorityGeneration <= 0 || event.authorityGeneration >= 2147483647 ||
            typeof event.resourceJoin !== "string" || !/^[0-9a-f]{16}$/.test(event.resourceJoin) || event.resourceJoin === "0000000000000000" ||
            typeof event.character !== "string" || !/^[0-9a-f]{16}$/.test(event.character) || event.character === "0000000000000000") return;
        var requests = state.actorCohortRecoveryRequests || (state.actorCohortRecoveryRequests = {});
        requests[event.id] = {scene:event.scene, epoch:event.epoch, observationEpoch:event.observationEpoch,
            authorityGeneration:event.authorityGeneration, resourceJoin:event.resourceJoin, character:event.character, requested:false};
    },
    recoverCancelledCohorts: function(ctx,event) {
        var state = ctx.state;
        if (event.checkpointCancelled !== true || !this.pendingCohortCheckpoint(state) ||
            event.scene !== state.scene || event.epoch !== state.sceneEpoch) return;
        var due = false;
        Object.keys(state.actorCohortRecoveryRequests || {}).forEach(function(id) {
            var request = state.actorCohortRecoveryRequests[id];
            if (!request.requested && request.scene === state.scene && request.epoch === state.sceneEpoch &&
                request.observationEpoch === state.observationEpoch) {
                request.requested = true;
                due = true;
            }
        });
        if (due) ctx.emit("encounter.activate", {id:"strike.cohort.recover"});
    },
    observeSquad: function(ctx, event) {
        var state = ctx.state;
        if (!this.accept(state, event)) return false;
        var squad = state.squads[event.name] || (state.squads[event.name] = {});
        if (squad.authorityGeneration !== event.authorityGeneration) squad.cleared = false;
        if (!MissionCommon.observeQuotaClear(squad, event)) return false;
        squad.cleared = true;
        // Native consumption does not clear retained spawn demand. Make the
        // earned clear durable before another scene can recreate this cohort.
        ctx.emit("encounter.activate", {id:"strike.retire-cleared"});
        return true;
    },
    observeActor: function(state, event) {
        if (!this.accept(state, event) || !Number.isInteger(event.sequence) || event.sequence <= 0 ||
            !Number.isInteger(event.authorityGeneration) || event.authorityGeneration < 0) return null;
        var actor = state.actors[event.name] || (state.actors[event.name] = {});
        if (actor.authorityGeneration !== event.authorityGeneration) {
            actor = state.actors[event.name] = {authorityGeneration:event.authorityGeneration};
        }
        if (!MissionCommon.newerSequence(actor, event.sequence)) return null;
        actor.sequence = event.sequence;
        if (event.generation !== undefined) actor.generation = event.generation;
        if (actor.generation !== actor.authorityGeneration) return null;
        actor.retired = event.retired;
        if (event.bodyVitality !== undefined) actor.bodyVitality = event.bodyVitality;
        if (event.shieldVitality !== undefined) actor.shieldVitality = event.shieldVitality;
        // Unbound getters supply full/zero defaults. Intermediate vitality
        // witnesses an allocated native damage component in this generation.
        if (!actor.retired && ((actor.bodyVitality > 0 && actor.bodyVitality < 15) ||
            (actor.shieldVitality > 0 && actor.shieldVitality < 15))) actor.boundWitness = true;
        return actor.boundWitness && !actor.retired && actor.bodyVitality !== undefined ? actor.bodyVitality : null;
    },
    observeObject: function(state, event) {
        if (!this.accept(state, event) || !Number.isInteger(event.sequence) || event.sequence <= 0 ||
            !Number.isInteger(event.authorityGeneration) || event.authorityGeneration <= 0 ||
            event.generation !== event.authorityGeneration) return null;
        if (!state.objects) state.objects = {};
        var object = state.objects[event.name];
        if (!object || object.authorityGeneration !== event.authorityGeneration) {
            object = state.objects[event.name] = {authorityGeneration:event.authorityGeneration};
        }
        if (!MissionCommon.newerSequence(object, event.sequence)) return null;
        object.generation = event.generation;
        object.sequence = event.sequence;
        object.hasLiveEntity = event.hasLiveEntity === true;
        // The adapter only emits this proof after the native getter supplied
        // the requested bound-entity value. Disappearance alone is not death.
        object.boundDead = event.boundDead === true;
        if (typeof event.hasParent === "boolean" &&
            typeof event.parentCharacterKey === "string" && /^[0-9a-f]{16}$/.test(event.parentCharacterKey) &&
            typeof event.parentIsSelectedCharacter === "boolean") {
            object.hasParent = event.hasParent;
            object.parentCharacterKey = event.parentCharacterKey;
            object.parentIsSelectedCharacter = event.hasParent &&
                event.parentCharacterKey !== "0000000000000000" && event.parentIsSelectedCharacter;
            delete object.parentPlayerSensor;
            var player = event.parentPlayerSensor;
            if (event.hasParent && player && Number.isInteger(player.registry) &&
                player.registry >= 0 && player.registry <= 4294967295 && player.family === 12 &&
                Number.isInteger(player.index) && player.index >= 0 && player.index <= 32767)
                object.parentPlayerSensor = {registry:player.registry, family:12, index:player.index};
        } else if (!object.hasLiveEntity) {
            delete object.hasParent;
            delete object.parentCharacterKey;
            delete object.parentIsSelectedCharacter;
            delete object.parentPlayerSensor;
        }
        if (!Number.isInteger(event.authorityInteractionRevision) ||
            event.authorityInteractionActive !== false) {
            delete object.authorityInteractionRevision;
            delete object.interactionActive;
            delete object.interactionRevision;
        } else {
            if (object.authorityInteractionRevision !== event.authorityInteractionRevision) {
                delete object.interactionActive;
                delete object.interactionRevision;
            }
            object.authorityInteractionRevision = event.authorityInteractionRevision;
            if (Number.isInteger(event.interactionRevision) && typeof event.interactionActive === "boolean" &&
                event.interactionRevision === object.authorityInteractionRevision) {
                object.interactionRevision = event.interactionRevision;
                object.interactionActive = event.interactionActive;
            }
        }
        object.interactionAccepted = object.interactionActive === true &&
            object.interactionRevision === object.authorityInteractionRevision;
        return object;
    },
    observeObjectDestruction: function(state, event) {
        // A named-object terminal report has a producer serial and current
        // controller authority, not the F4 getter's generation or sequence.
        if (!this.accept(state, event) || event.destroyed !== true ||
            !Number.isInteger(event.authorityGeneration) || event.authorityGeneration <= 0 || event.authorityGeneration > 2147483647 ||
            !Number.isInteger(event.terminalSerial) || event.terminalSerial <= 0 || event.terminalSerial > 4294967295 ||
            !Number.isInteger(event.objectToken) || event.objectToken <= 0 || event.objectToken > 4294967295 ||
            event.objectToken === 2166136261) return null;
        var object = state.objects[event.name];
        if (!object || object.authorityGeneration !== event.authorityGeneration) {
            object = state.objects[event.name] = {authorityGeneration:event.authorityGeneration};
        }
        if (object.destructionReported === true) return null;
        object.destructionReported = true;
        object.terminalSerial = event.terminalSerial;
        object.destructionToken = event.objectToken;
        return object;
    },
    observeKill: function(state, event) {
        if (!this.accept(state, event) || event.killed !== true ||
            !Number.isInteger(event.authorityGeneration) || event.authorityGeneration < 0) return false;
        var actor = state.actors[event.name] || (state.actors[event.name] = {});
        if (actor.authorityGeneration !== event.authorityGeneration) {
            actor = state.actors[event.name] = {authorityGeneration:event.authorityGeneration};
        }
        actor.killReported = true;
        actor.requiresDeathWitness = event.requiresDeathWitness === true;
        // Only the adapter's independently decoded lethal publication class
        // can corroborate a zero coalesced with native lifetime retirement.
        actor.allowsRetiredDeathWitness = actor.allowsRetiredDeathWitness === true ||
            event.allowsRetiredDeathWitness === true;
        if (!Number.isInteger(actor.killTerminalSequence) && this.currentTerminalSequence(actor, event))
            actor.killTerminalSequence = event.currentLifetimeSequence;
        return this.actorDead(state, event.name);
    },
    currentTerminalSequence: function(actor, event) {
        // This sequence is the adapter's preterminal observation boundary,
        // not a wire allocation identifier or an intermediate vitality sample.
        return actor && actor.generation === event.authorityGeneration &&
            actor.authorityGeneration === event.authorityGeneration && actor.retired === false &&
            Number.isInteger(event.terminalSerial) && event.terminalSerial > 0 && event.terminalSerial <= 4294967295 &&
            Number.isInteger(event.currentLifetimeSequence) && event.currentLifetimeSequence > 0 &&
            event.currentLifetimeSequence <= 4294967295 && actor.sequence === event.currentLifetimeSequence &&
            (actor.bodyVitality !== 0 || actor.boundWitness === true);
    },
    observeDestruction: function(state, event) {
        // The adapter admits a separate typed fixed-actor destruction report.
        // It supplies no player kill or quest credit, and still needs a fresh
        // retirement getter after the report. Earlier quantized zero is not
        // sufficient. Never move that boundary on duplicate publication.
        if (!this.accept(state, event) || event.destroyed !== true ||
            !Number.isInteger(event.authorityGeneration) || event.authorityGeneration < 0) return false;
        var actor = state.actors[event.name];
        var currentLifetime = this.currentTerminalSequence(actor, event);
        if (!actor || actor.generation !== event.authorityGeneration ||
            actor.authorityGeneration !== event.authorityGeneration ||
            actor.retired !== false || !Number.isInteger(actor.sequence) || actor.sequence <= 0 ||
            (!currentLifetime && (actor.boundWitness !== true || !Number.isInteger(actor.bodyVitality) ||
                actor.bodyVitality < 0 || actor.bodyVitality >= 15))) return false;
        if (actor.destructionReported === true) return false;
        actor.destructionReported = true;
        actor.destructionSequence = actor.sequence;
        actor.destructionCurrentLifetime = currentLifetime;
        return false;
    },
    actorDead: function(state, name) {
        var actor = state.actors[name];
        if (actor && actor.destructionReported === true &&
            (actor.boundWitness === true || actor.destructionCurrentLifetime === true) &&
            actor.generation === actor.authorityGeneration && actor.bodyVitality === 0 &&
            actor.retired === true && Number.isInteger(actor.destructionSequence) &&
            MissionCommon.newerSequence({sequence:actor.destructionSequence}, actor.sequence)) return true;
        if (actor && actor.killReported === true && actor.generation === actor.authorityGeneration &&
            actor.bodyVitality === 0 && actor.retired === true && Number.isInteger(actor.killTerminalSequence) &&
            MissionCommon.newerSequence({sequence:actor.killTerminalSequence}, actor.sequence)) return true;
        // Native00257e88 writes full vitality for enabled/unbound/nonretired
        // actors and zero only for unbound/retired actors. The sensed-state
        // getter002581e0 refreshes these values before exposing the record.
        // Matching-generation zero with retired=false is a bound getter,
        // including a one-shot kill without intermediate health. Native
        // Cyclops death coalesces the final zero and retirement in one record;
        // that older path needs the adapter's typed lethal publication proof and a
        // prior bound witness in this generation and epoch. Ordinary terminal
        // reports cannot turn a later cleanup/default zero into this bound
        // proof. The distinct current-terminal sequence path above requires
        // its own prior nonretired observation and a newer retirement getter.
        // Retirement alone and unbound default zero cannot establish death.
        // Kill paths independently require the owned terminal combat report.
        return !!(actor && actor.killReported === true && (!actor.requiresDeathWitness ||
            (actor.generation === actor.authorityGeneration && actor.bodyVitality === 0 &&
                (actor.retired === false || actor.retired === true && actor.boundWitness === true &&
                    actor.allowsRetiredDeathWitness === true))));
    }
};
