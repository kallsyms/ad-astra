// Shared mechanics only. Mission scripts own phase gates, completion, rewards,
// and which squad observations count as witnesses.
var MissionCommon = {
    // The registered adapter opts into an independently captured native-tick
    // interval. The deadline is durable state; its Go timer only wakes this
    // handler and never delays gameplay objectives behind presentation.
    bindStartupPresentation: function(ctx) {
        ctx.on("mission.startup.presentation.armed", function(event) {
            if (ctx.state.startupPresentation) return;
            ctx.state.startupPresentation = {
                deadline:event.deadline, targetTick:event.targetTick,
                sceneIndex:event.sceneIndex, nativeEpoch:event.nativeEpoch,
                occurrence:event.occurrence, seed:event.seed, status:"pending"
            };
        });
        ctx.on("mission.startup.presentation.elapsed", function(event) {
            var pending = ctx.state.startupPresentation;
            if (!pending || pending.status !== "pending" || event.deadline !== pending.deadline) return;
            if (event.cancelled === true) { pending.status = "retired"; return; }
            if (event.atUnixMilli < pending.deadline) return;
            MissionCommon.presentation(ctx, "startup-landing");
            pending.issuedObservationEpoch = ctx.state.observationEpoch || 0;
            pending.status = "issued";
        });
    },
    // One-shot narrative intent belongs to the durable activity, not its
    // current player observations or checkpoint attempt. The caller still owns
    // the event/phase predicate and grants the exact presentation/<id> command.
    // State and command commit atomically; this does not acknowledge playback,
    // subtitles, per-player hearing or completion of the sequence asset.
    presentation: function(ctx, id, ownership) {
        if (typeof id !== "string" || !id) throw new Error("presentation cue needs a name");
        var key = "presentation/" + id;
        var cues = ctx.state.presentationCues || (ctx.state.presentationCues = {});
        if (Object.prototype.hasOwnProperty.call(cues, key)) return false;
        ownership = ownership || "scene";
        var source = {owner:ownership};
        if (ownership === "scene") {
            if (typeof ctx.state.scene !== "string" || !ctx.state.scene ||
                !Number.isSafeInteger(ctx.state.sceneEpoch) || ctx.state.sceneEpoch < 0)
                throw new Error("presentation cue needs its current scene occurrence");
            source.scene = ctx.state.scene;
            source.epoch = ctx.state.sceneEpoch;
        } else if (ownership !== "activity") {
            throw new Error("invalid presentation ownership");
        }
        ctx.emit("encounter.activate", {id:key});
        cues[key] = source;
        return true;
    },
    // A modern target comes only from the server's qualified current-life
    // death event. Shared traversal remains unchanged until its real retry.
    checkpointEventTarget: function(state, event) {
        if (!event || event.checkpointWipe !== true || !event.checkpointTarget) return null;
        var target = event.checkpointTarget;
        if (typeof target.scene !== "string" || !target.scene ||
            !Number.isInteger(target.index) || target.index < 0 ||
            !Number.isSafeInteger(target.epoch) || target.epoch <= 0 ||
            target.phase !== state.phase || target.epoch !== state.sceneEpoch) return null;
        return target;
    },
    checkpointScene: function(state, event) {
        if (event && event.checkpointWipe === true &&
            Object.prototype.hasOwnProperty.call(event, "checkpointTarget")) {
            var incoming = this.checkpointEventTarget(state, event);
            return incoming ? incoming.scene : "";
        }
        var target = state.checkpointTarget;
        if (!target) return state.scene;
        return target.epoch === state.sceneEpoch &&
            (target.phase === state.phase || state.checkpointRequired === true) ? target.scene : "";
    },
    interruptCheckpoint: function(state, event) {
        if (event && Object.prototype.hasOwnProperty.call(event, "checkpointTarget")) {
            var target = this.checkpointEventTarget(state, event);
            if (!target) return false;
            state.checkpointTarget = {scene:target.scene, phase:target.phase,
                index:target.index, epoch:target.epoch};
        }
        state.interrupted = true;
        return true;
    },
    beginCheckpointRetry: function(state, event) {
        if (!state.checkpointTarget) return true; // Exact historical handler guards remain in place.
        if (!state.interrupted || event.scene !== this.checkpointScene(state) ||
            event.epoch !== state.sceneEpoch + 1) return false;
        // This existing retry is delivered only after the owned native reload
        // and fresh player barrier. It selects the reconstructed encounter;
        // it does not fabricate an ordinary traversal observation.
        state.scene = state.checkpointTarget.scene;
        delete state.checkpointTarget;
        return true;
    },
    retireCheckpointTarget: function(state) {
        if (!state.checkpointTarget) return;
        delete state.checkpointTarget;
        // Forced encounter failure survives individual resurrection and
        // ordinary transport replacement independently of this dead life.
        if (state.checkpointRequired !== true) state.interrupted = false;
    },
    finishCheckpointCancellation: function(state, event) {
        if (event && event.checkpointCancelled === true && state.checkpointTarget &&
            event.scene === this.checkpointScene(state) && event.epoch === state.sceneEpoch)
            delete state.checkpointTarget;
    },
    isCheckpointWipe: function(event) {
        if (event.kind !== "death") return false;
        // New server events carry explicit admission/scene/party-qualified
        // permission. An explicit false must never fall back to solo status.
        if (Object.prototype.hasOwnProperty.call(event, "checkpointWipe"))
            return event.checkpointWipe === true;
        // Retained journals predate the qualified field. Replay their original
        // solo policy; new party events always carry the field above.
        return event.solo === true || event.teamWipe === true;
    },
    storyCombat: {strictPrecision:false, initialPrimary:false, awardXP:true},
    strikeCombat: {strictPrecision:true, initialPrimary:true, awardXP:false},
    bindDeathStatistics: function(ctx, allowed) {
        this.originalOwner = ctx.owner;
        ctx.on("combat.death-statistics", function(event) {
            if (event.kind !== "death" || ctx.state.completed || ctx.state.phase === "postgame" ||
                (allowed && !allowed(ctx.state))) return;
            // Initialize primary too: a death can precede the first kill in a
            // strike, whose strict policy later increments that numeric field.
            if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
                MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        });
    },
    accountCombat: function(state, event, policy) {
        // The adapter commits the shared personal statistic before dispatching
        // an attached stream's independent mission failure effects.
        if (event.kind === "death" && event.statisticsRecorded === true) return true;
        if (!state.stats) state.stats = {kills:0, primary:0, precision:0, deaths:0};
        var personal;
        if (typeof event.participant === "string" && event.participant.length > 0) {
            if (!state.participantStats) {
                // A retained solo snapshot predates participant accounting.
                // Its immutable launch owner retains the old counters even
                // when the first new report belongs to an admitted guest.
                state.participantStats = {};
                state.participantStats[MissionCommon.originalOwner] = {
                    kills:state.stats.kills || 0, primary:state.stats.primary || 0,
                    precision:state.stats.precision || 0, deaths:state.stats.deaths || 0
                };
            }
            personal = state.participantStats[event.participant];
            if (!personal) {
                personal = {kills:0, primary:0, precision:0, deaths:0};
                state.participantStats[event.participant] = personal;
            }
        }
        if (event.kind === "kill") {
            state.stats.kills++;
            if (personal) personal.kills++;
            if (event.primary === true) {
                if (policy.initialPrimary) state.stats.primary++;
                else state.stats.primary = (state.stats.primary || 0) + 1;
                if (personal) personal.primary++;
            }
            if (policy.strictPrecision ? event.precision === true : !!event.precision) {
                state.stats.precision++;
                if (personal) personal.precision++;
            }
            return true;
        }
        if (event.kind === "death") {
            state.stats.deaths++;
            if (personal) personal.deaths++;
            return true;
        }
        return false;
    },
    emitCombat: function(ctx, event, policy) {
        if (event.kind === "death" && event.statisticsRecorded === true) return;
        ctx.emit("activity.stats", {id:"current"});
        if (policy.awardXP && event.kind === "kill" && event.xp > 0) {
            var award = {id:"combat", amount:event.xp};
            if (typeof event.participant === "string" && event.participant.length > 0)
                award.participant = event.participant;
            ctx.emit("activity.xp", award);
        }
    },
    newerSequence: function(previous, sequence) {
        return !previous || !(sequence <= previous.sequence);
    },
    observeState: function(squad, event) {
        if (!this.newerSequence(squad, event.sequence)) return false;
        squad.sequence = event.sequence;
        squad.state = event.state;
        return true;
    },
    interruptSquad: function(squad, earnedField) {
        squad[earnedField] = !!squad[earnedField] || (squad.active && squad.cleared);
        if (squad.cleared) squad.state = 2;
        squad.active = false;
        squad.cleared = false;
    },
    resumeSquad: function(squad, earnedField) {
        squad.active = !!squad[earnedField];
        squad.cleared = squad.active && squad.state === 2;
    },
    // Consumed quota is scoped to the acknowledged authority generation. It
    // includes unsuccessful placements and retired actors, so exhaustion means
    // the requested cohort is finished, not that every member was killed.
    // The native reference-filtered member count is not a total population and
    // cannot gate completion. Combat incidents independently award kill credit.
    observeQuotaClear: function(squad, event) {
        function counter(value) { return Number.isInteger(value) && value >= 0 && value <= 2147483647; }
        function vector(value) { return Array.isArray(value) && value.length <= 8 && value.every(counter); }
        if (!Number.isInteger(event.sequence) || event.sequence <= 0 || event.sequence > 4294967295 ||
            !counter(event.authorityGeneration) || !vector(event.quota) ||
            !event.quota.some(function(count) { return count > 0; }) ||
            (event.generation !== undefined && !counter(event.generation)) ||
            (event.consumedByTemplate !== undefined && !vector(event.consumedByTemplate)) ||
            !this.newerSequence(squad, event.sequence)) return false;
        squad.sequence = event.sequence;
        if (squad.authorityGeneration !== event.authorityGeneration) {
            squad.authorityGeneration = event.authorityGeneration;
            delete squad.generation;
            delete squad.consumedByTemplate;
            delete squad.completedGeneration;
        }
        if (event.generation !== undefined) squad.generation = event.generation;
        if (squad.generation !== event.authorityGeneration ||
            squad.completedGeneration === event.authorityGeneration) return false;
        if (event.consumedByTemplate !== undefined) squad.consumedByTemplate = event.consumedByTemplate;
        if (!squad.consumedByTemplate || squad.consumedByTemplate.length < event.quota.length ||
            !event.quota.every(function(count, index) { return squad.consumedByTemplate[index] >= count; })) return false;
        squad.completedGeneration = event.authorityGeneration;
        return true;
    },
    observeSimpleClear: function(squad, event, earnedField) {
        if (event.state === 4) {
            squad.active = true;
            squad[earnedField] = false;
        }
        squad.cleared = event.state === 2 && squad.active;
    },
    // Native4 is an independent activity witness. A positive-count state3
    // instead needs an observed zero count before state2 can clear. The mission
    // chooses which groups admit state3 and which presence reopens an earned clear.
    observePopulationClear: function(squad, event, policy) {
        var presence = event.state === 3 || event.state === 4;
        if (policy.reopenOnPresence && presence && (squad.savedClear || squad.cleared)) {
            squad.active = false;
            squad.savedClear = false;
            delete squad.memberCount;
            delete squad.populationWitness;
        }
        // State and member count are independently sparse native fields. A
        // state3 transition may omit the positive count sent while state1.
        if (policy.trackEveryCount && event.memberCount !== undefined) squad.memberCount = event.memberCount;
        if (event.state === 4) {
            squad.active = true;
            squad.savedClear = false;
            squad.populationWitness = false;
        } else if (policy.positiveState3 && event.state === 3 &&
            (policy.trackEveryCount ? squad.memberCount : event.memberCount) > 0) {
            if (!squad.active) squad.populationWitness = true;
            squad.active = true;
            squad.savedClear = false;
        }
        if (!policy.trackEveryCount && squad.populationWitness && event.memberCount !== undefined)
            squad.memberCount = event.memberCount;
        // A native4 witness permits sparse depletion, but cannot override a
        // known live population in missions that retain every count.
        var populated = policy.trackEveryCount && squad.memberCount > 0;
        squad.cleared = event.state === 2 && squad.active && !populated &&
            (!squad.populationWitness || squad.memberCount === 0);
    }
};
