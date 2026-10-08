(function(ctx, policy, raid) {
    // Original-raid guide cadence. These are reconstructed server schedules;
    // shield damage, sword damage and recovery remain the authored boss's job.
    // January2015 guide reports an eight-second Silence barrier and measures
    // enrage from crystal activation, not from the later combat release.
    var summonMillis = 8000, positionMillis = 60000, enrageMillis = 720000;
    var swordMillis = 60000, boomerMillis = 30000, thrallMillis = 15000;
    var oversoulMillis = 10000;
    var initialGuards = [12, 13, 15, 17, 18];
    var repeating = [19, 20, 22, 23];
    function emit(id) { ctx.emit("encounter.activate", {id: "finale-" + id}); }
    function state() { return ctx.state.crota; }
    function valid(event) {
        return ctx.state.phase === "finale" && !ctx.state.interrupted && state() &&
            !state().completed && event.epoch === ctx.state.sceneEpoch &&
            Number.isSafeInteger(event.atUnixMilli) && event.atUnixMilli > 0;
    }
    function request(index) {
        state().squads[index] = {observation: {}, defeated: false};
        emit("spawn-" + index);
        if (index === 11 && policy.hard && (!state().squads[37] || state().squads[37].defeated)) request(37);
    }
    function schedule() {
        var finale = state(), due = [];
        ["summonAt", "positionAt", "enrageAt", "swordAt", "ogresAt"].forEach(function(key) {
            if (finale[key] !== undefined) due.push(finale[key]);
        });
        if (finale.oversoul && finale.oversoul.stage === "active") due.push(finale.oversoul.deadline);
        Object.keys(finale.squads).forEach(function(index) {
            var at = finale.squads[index].respawnAt;
            if (at !== undefined) due.push(at);
        });
        delete finale.deadline;
        if (due.length) finale.deadline = Math.min.apply(null, due);
        finale.revision++;
    }
    function prepare() {
        ctx.state.crota = {stage: "waiting", revision: 0, squads: {}, bossObservation: {}, positionStep: 0, ogreCycle: false};
        emit("prepare");
    }
    function prepareAfterCouncil() {
        if (ctx.state.phase === "finale" && !state()) prepare();
    }
    ctx.on("activity.ready", prepareAfterCouncil);
    // The Council binder runs first and owns its accepted completion.
    ["raid.council.boss", "raid.council.guard", "raid.council.elapsed"].forEach(function(event) {
        ctx.on(event, prepareAfterCouncil);
    });
    ctx.on("raid.checkpoint.retry", function(event) {
        if (ctx.state.phase !== "finale" || !ctx.state.interrupted || event.scene !== "finale" ||
            event.epoch !== ctx.state.sceneEpoch + 1 || !Number.isSafeInteger(event.epoch)) return;
        ctx.state.sceneEpoch = event.epoch;
        ctx.state.interrupted = false;
        ctx.state.checkpointRequired = false;
        ctx.emit("encounter.activate", {id: "bridge-passage-open"});
        ctx.emit("encounter.activate", {id: "hall-barrier-open-0"});
        ctx.emit("encounter.activate", {id: "hall-barrier-open-1"});
        prepare();
        ctx.emit("objective.activate", {id: "finale"});
    });
    ctx.on("raid.observation.restarted", function() {
        var finale = state();
        if (!finale) return;
        delete finale.gatherSequence;
        finale.bossObservation = {};
        // A replacement observer must establish its own live witness. The
        // retained attack and deadline survive reconnect; it is not a reset.
        if (finale.oversoul) finale.oversoul.observation = {};
        Object.keys(finale.squads).forEach(function(index) { finale.squads[index].observation = {}; });
    });
    ctx.on("raid.finale.gather", function(event) {
        if (!valid(event) || state().stage !== "waiting" ||
            !Number.isInteger(event.sequence) || event.sequence <= 0 || event.sequence > 4294967295 ||
            !MissionCommon.newerSequence({sequence: state().gatherSequence}, event.sequence)) return;
        state().gatherSequence = event.sequence;
        // An empty cohort can satisfy native AllMatched; it cannot summon.
        if (!event.all || !Number.isInteger(event.count) || event.count <= 0) return;
        var finale = state();
        finale.stage = "summoning";
        finale.summonAt = event.atUnixMilli + summonMillis;
        finale.enrageAt = event.atUnixMilli + enrageMillis;
        emit("summon");
        request(9);
        initialGuards.forEach(request);
        schedule();
    });
    function startOversoul(now) {
        var finale = state();
        if (finale.oversoul) return;
        finale.oversoul = {stage: "active", deadline: now + oversoulMillis, observation: {}};
        ctx.emit("encounter.activate", {id: "finale-oversoul-start", deadlineUnixMilli: finale.oversoul.deadline});
    }
    ctx.on("combat.report", function(event) {
        if (ctx.state.phase !== "finale" || !state() || event.kind !== "death") return;
        // The shared combat binder already interrupts a solo attempt. Do not
        // summon an attack while that same death is resetting the encounter.
        if (ctx.state.interrupted) {
            if (state().oversoul) {
                delete state().oversoul;
                emit("oversoul-clear");
                schedule();
            }
            return;
        }
        if (!valid(event) || event.personal !== true || state().stage !== "combat") return;
        startOversoul(event.atUnixMilli);
        schedule();
    });
    ctx.on("raid.finale.oversoul", function(event) {
        if (!valid(event) || state().stage !== "combat") return;
        var attack = state().oversoul;
        if (!attack || attack.stage !== "active" || event.atUnixMilli >= attack.deadline ||
            !Number.isInteger(event.authorityGeneration) || event.authorityGeneration <= 0 ||
            event.generation !== event.authorityGeneration ||
            !Number.isInteger(event.sequence) || event.sequence <= 0 || event.sequence > 4294967295 ||
            typeof event.hasLiveEntity !== "boolean") return;
        var observation = attack.observation;
        if (observation.generation !== event.generation) {
            observation = {generation: event.generation};
            attack.observation = observation;
        }
        if (!MissionCommon.newerSequence(observation, event.sequence)) return;
        observation.sequence = event.sequence;
        if (event.hasLiveEntity) {
            observation.live = true;
            return;
        }
        // Missing at initialization, an old generation, and a fresh manager's
        // first empty report are not destruction. This scoped retirement is
        // only attack cancellation; it never grants a kill or raid reward.
        if (!observation.live) return;
        delete state().oversoul;
        emit("oversoul-clear");
        // Retail enrage is continuous pressure. Immediate replacement is
        // reconstructed policy; no authored replacement interval is known.
        if (state().enraged) startOversoul(event.atUnixMilli);
        schedule();
    });
    function startOgres() {
        var finale = state();
        if (finale.ogreCycle) return;
        finale.ogreCycle = true;
        request(27);
        request(29);
        // A Swordbearer already alive remains available. Only the next
        // replacement is held until both witnessed Ogre defeats.
        delete finale.swordAt;
    }
    function enrage(now) {
        var finale = state();
        if (finale.enraged) return;
        delete finale.enrageAt;
        delete finale.positionAt;
        finale.enraged = true;
        emit("enraged");
        startOgres();
        startOversoul(now);
    }
    ctx.on("raid.finale.vitality", function(event) {
        if (!valid(event) || (state().stage !== "summoning" && state().stage !== "combat") ||
            !Number.isInteger(event.authorityGeneration) || event.authorityGeneration <= 0 || event.authorityGeneration > 2147483647 ||
            !Number.isInteger(event.sequence) || event.sequence <= 0 || event.sequence > 4294967295 ||
            typeof event.retired !== "boolean") return;
        function vitality(value) { return Number.isInteger(value) && value >= 0 && value <= 15; }
        if ((event.bodyVitality !== undefined && !vitality(event.bodyVitality)) ||
            (event.shieldVitality !== undefined && !vitality(event.shieldVitality)) ||
            (event.generation !== undefined && event.generation !== event.authorityGeneration)) return;
        // The actor binds during summoning. Its first report acknowledges the
        // generation; later combat reports may contain only changed vitality.
        var finale = state(), observation = finale.bossObservation || {};
        if (observation.generation !== event.authorityGeneration) {
            if (event.generation === undefined) return;
            observation = {generation: event.generation};
            finale.bossObservation = observation;
        }
        if (!MissionCommon.newerSequence(observation, event.sequence)) return;
        observation.sequence = event.sequence;
        if (event.retired) {
            delete observation.bodyVitality;
            delete observation.shieldVitality;
            return;
        }
        if (event.bodyVitality !== undefined) observation.bodyVitality = event.bodyVitality;
        if (event.shieldVitality !== undefined) observation.shieldVitality = event.shieldVitality;
        // Original Hard guides place auto-enrage around15%, after standing.
        // Native vitality has16 codes: code2 is the nearest supported boundary.
        // Intermediate body codes witness a bound getter; unbound fallbacks
        // are0/15. Require newly reported positive shield recovery so stale
        // pre-kneel shield state cannot shorten native sword vulnerability.
        // This is reconstructed timing, not an animation-state observation.
        if (finale.stage === "combat" && policy.hard && !finale.enraged && observation.bodyVitality > 0 && observation.bodyVitality <= 2 &&
            event.shieldVitality > 0) {
            enrage(event.atUnixMilli);
            schedule();
        }
    });
    ctx.on("raid.finale.boss", function(event) {
        if (!valid(event) || state().stage !== "combat" || event.killed !== true) return;
        var finale = state();
        finale.completed = true;
        finale.stage = "completed";
        delete finale.deadline;
        ctx.state.phase = "mission_complete";
        emit("clear");
        ctx.emit("objective.complete", {id: "finale"});
        ctx.emit("activity.complete", {id: policy.hard ? "crotas-end-hard" : "crotas-end"});
    });
    ctx.on("raid.finale.squad", function(event) {
        if (!valid(event) || state().stage === "waiting" || !Number.isInteger(event.index) || event.index === 9) return;
        var finale = state(), squad = finale.squads[event.index];
        if (!squad || squad.defeated || !raid.clearedPopulation(squad.observation, event)) return;
        squad.defeated = true;
        emit("clear-" + event.index);
        if (event.index === 11) {
            if (!finale.ogreCycle) finale.swordAt = event.atUnixMilli + swordMillis;
            // Original Hard's pit Gatekeeper retires with its Swordbearer;
            // killing it is never a prerequisite for the next sword.
            if (policy.hard && finale.squads[37] && !finale.squads[37].defeated) {
                finale.squads[37].defeated = true;
                emit("clear-37");
            }
        }
        if ((event.index === 27 || event.index === 29) && finale.ogreCycle &&
            finale.squads[27].defeated && finale.squads[29].defeated) {
            finale.ogreCycle = false;
            if (!finale.squads[11] || finale.squads[11].defeated) request(11);
            // Original enrage continuously replenishes Ogres. Queue one
            // replacement pair through the durable timer, never a recursive
            // spawn or overlapping live cohorts. Exact retail delay is unknown.
            if (finale.enraged) finale.ogresAt = event.atUnixMilli;
        }
        if (repeating.indexOf(event.index) >= 0) {
            squad.respawnAt = event.atUnixMilli + (event.index <= 20 ? boomerMillis : thrallMillis);
        }
        // Each tower has its own authored follow-up: a Normal Cleaver or
        // Hard Wizard. Keep one outstanding cohort per side across repeats
        // and reconnect. The 30-second Boomer refill remains reconstructed.
        if (event.index === 19 || event.index === 20) {
            var followup = event.index === 19 ? 32 : 31;
            if (!finale.squads[followup] || finale.squads[followup].defeated) request(followup);
        }
        schedule();
    });
    ctx.on("raid.finale.elapsed", function(event) {
        if (!valid(event) || event.revision !== state().revision ||
            state().deadline === undefined || event.atUnixMilli < state().deadline) return;
        var finale = state(), now = event.atUnixMilli;
        if (finale.oversoul && finale.oversoul.stage === "active" && now >= finale.oversoul.deadline) {
            finale.oversoul.stage = "impact";
            emit("oversoul-impact");
        }
        if (finale.summonAt !== undefined && now >= finale.summonAt) {
            delete finale.summonAt;
            finale.stage = "combat";
            finale.positionAt = now + positionMillis;
            emit(policy.hard ? "combat-hard" : "combat-normal");
            request(11);
            repeating.forEach(request);
        }
        if (finale.enrageAt !== undefined && now >= finale.enrageAt) {
            enrage(now);
        }
        if (finale.positionAt !== undefined && now >= finale.positionAt) {
            finale.positionStep = (finale.positionStep + 1) % 4;
            emit("position-" + [0, 1, 0, 2][finale.positionStep]);
            // Missed wall-clock callbacks do not replay a burst of movement
            // or stack multiple Ogre cohorts into the same scene.
            finale.positionAt = now + positionMillis;
            if (finale.positionStep === 3) startOgres();
        }
        if (finale.swordAt !== undefined && now >= finale.swordAt) {
            delete finale.swordAt;
            if (!finale.ogreCycle) request(11);
        }
        if (finale.ogresAt !== undefined && now >= finale.ogresAt) {
            delete finale.ogresAt;
            startOgres();
        }
        Object.keys(finale.squads).forEach(function(index) {
            var squad = finale.squads[index];
            if (squad.respawnAt !== undefined && now >= squad.respawnAt) request(Number(index));
        });
        schedule();
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (ctx.state.phase !== "mission_complete") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id: policy.hard ? "crotas-end-hard" : "crotas-end"});
    });
})
