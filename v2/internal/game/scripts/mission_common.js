// Shared mechanics only. Mission scripts own phase gates, completion, rewards,
// and which squad observations count as witnesses.
var MissionCommon = {
    storyCombat: {strictPrecision:false, initialPrimary:false, awardXP:true},
    strikeCombat: {strictPrecision:true, initialPrimary:true, awardXP:false},
    accountCombat: function(state, event, policy) {
        if (!state.stats) {
            state.stats = policy.initialPrimary ? {kills:0, primary:0, precision:0, deaths:0} :
                {kills:0, precision:0, deaths:0};
        }
        if (event.kind === "kill") {
            state.stats.kills++;
            if (event.primary === true) {
                if (policy.initialPrimary) state.stats.primary++;
                else state.stats.primary = (state.stats.primary || 0) + 1;
            }
            if (policy.strictPrecision ? event.precision === true : !!event.precision) state.stats.precision++;
            return true;
        }
        if (event.kind === "death") {
            state.stats.deaths++;
            return true;
        }
        return false;
    },
    emitCombat: function(ctx, event, policy) {
        ctx.emit("activity.stats", {id:"current"});
        if (policy.awardXP && event.kind === "kill" && event.xp > 0)
            ctx.emit("activity.xp", {id:"combat", amount:event.xp});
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
        if (policy.trackEveryCount && event.memberCount !== undefined) squad.memberCount = event.memberCount;
        if (event.state === 4) {
            squad.active = true;
            squad.savedClear = false;
            squad.populationWitness = false;
        } else if (policy.positiveState3 && event.state === 3 && event.memberCount > 0) {
            if (!squad.active) squad.populationWitness = true;
            squad.active = true;
            squad.savedClear = false;
        }
        if (!policy.trackEveryCount && squad.populationWitness && event.memberCount !== undefined)
            squad.memberCount = event.memberCount;
        squad.cleared = event.state === 2 && squad.active &&
            (!squad.populationWitness || squad.memberCount === 0);
    }
};
