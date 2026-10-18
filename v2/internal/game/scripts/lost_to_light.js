(function(ctx) {
    var common = AuthoredStrikeCommon;
    var relics = ["husk-1-0", "husk-2-0", "husk-2-1", "husk-3-0", "husk-3-1", "husk-3-2"];
    var optionalPhases = {
        "optional:boss_thrall_squads[0]":"weaken", "optional:boss_thrall_squads[1]":"weaken",
        "optional:taken_boss_squad":"escape-chamber", "optional:ambush_chaser_squads[0]":"escape-chamber",
        "optional:ambush_a_skirmisher_squads[0]":"door-1",
        "optional:ambush_b_orb_guardian_squads[0]":"door-2",
        "optional:ambush_c_orb_guardian_squads[0]":"door-2",
        "optional:ambush_c_orb_guardian_squads[1]":"door-2",
        "optional:ambush_d_wave_1_anchor_squads[0]":"door-3",
        "optional:ambush_d_wave_1_sniper_squads[0]":"door-3",
        "optional:ambush_e_skirmisher_squads[0]":"exit"
    };

    function doorComplete(door) {
        return relics.filter(function(id) { return id.indexOf("husk-" + door + "-") === 0; })
            .every(function(id) { return ctx.state.delivered[id] === true; });
    }
    function activeDoor() {
        if (!ctx.state.crystalCollected) return 0;
        return !doorComplete(1) ? 1 : !doorComplete(2) ? 2 : !doorComplete(3) ? 3 : 4;
    }
    function restore() {
        if (!ctx.state.ready || ctx.state.completed) return;
        var state = ctx.state;
        var objective = "travel";
        if (state.scene === "chamber") {
            state.phase = state.crystalCollected ? "escape-chamber" : state.baxxWeakened ? "crystal" :
                state.bossApproached ? "weaken" : "boss-approach";
            objective = state.crystalCollected ? "escape" : state.baxxWeakened ? "crystal" :
                state.bossApproached ? "weaken" : "travel";
        } else if (state.crystalCollected && state.scene === "grave") {
            state.door = activeDoor();
            state.phase = state.door > 2 ? "escape-grave" :
                state.doorApproached[state.door] ? "door-" + state.door : "approach-" + state.door;
            objective = state.door > 2 ? "escape" : "relic";
        } else if (state.crystalCollected && state.scene === "temple") {
            state.door = activeDoor();
            state.phase = state.door < 3 ? "return-grave" : state.door === 4 ? "exit" :
                state.doorApproached[3] ? "door-3" : "approach-3";
            objective = state.door === 4 ? "exit" : state.door === 3 ? "relic" : "escape";
        } else {
            state.phase = "travel";
            objective = state.crystalCollected ? "escape" : "travel";
        }
        state.populationReset = state.populationScene !== state.scene || state.populationPhase !== state.phase ||
            state.populationObserver !== state.observationEpoch;
        state.populationScene = state.scene;
        state.populationPhase = state.phase;
        state.populationObserver = state.observationEpoch;
        ctx.emit("encounter.activate", {id:"restore"});
        ctx.emit("objective.activate", {id:objective});
    }
    function weaken(event, killed, destroyed) {
        if (!common.accept(ctx.state, event) || event.name !== "baxx" ||
            ctx.state.scene !== "chamber" || ctx.state.phase !== "weaken" || ctx.state.baxxWeakened) return;
        var health = null;
        if (killed) common.observeKill(ctx.state, event);
        else if (destroyed) common.observeDestruction(ctx.state, event);
        else health = common.observeActor(ctx.state, event);
        // The guide specifies near death but no numerical threshold. Three
        // of fifteen is an explicit reconstruction, observed in the current
        // allocated life. A genuine one-shot terminal is also sufficient;
        // neither cleanup zero nor a prior-life report may release the crystal.
        if ((health !== null && health > 0 && health <= 3) || common.actorDead(ctx.state, "baxx")) {
            ctx.state.baxxWeakened = true;
            restore();
        }
    }

    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.ready = false;
        ctx.state.phase = "loading";
        ctx.state.bossApproached = false;
        ctx.state.baxxWeakened = false;
        ctx.state.crystalCollected = false;
        ctx.state.delivered = {};
        ctx.state.clearedOptional = {};
        ctx.state.doorApproached = {};
        ctx.state.door = 0;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.ready || ctx.state.completed) return;
        ctx.state.ready = true;
        restore();
    });
    ctx.on("strike.scene.ready", function(event) {
        if (!ctx.state.ready || ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch ||
            event.id === ctx.state.scene && !ctx.state.needsRestore) return;
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else common.enterScene(ctx.state, event.id);
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        restore();
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event)) return;
        if (ctx.state.scene === "chamber" && ctx.state.phase === "boss-approach" && event.name === "boss-approach") {
            ctx.state.bossApproached = true;
            restore();
            return;
        }
        var door = activeDoor();
        if ((ctx.state.scene === "grave" && door <= 2 || ctx.state.scene === "temple" && door === 3) &&
            ctx.state.crystalCollected && ctx.state.phase === "approach-" + door && event.name === "door-" + door) {
            ctx.state.doorApproached[door] = true;
            common.presentation(ctx, "door-" + door);
            restore();
        } else if (ctx.state.scene === "temple" && ctx.state.phase === "exit" &&
                   door === 4 && event.name === "exterior") {
            ctx.state.completed = true;
            common.presentation(ctx, "exit");
            ctx.state.phase = "mission_complete";
            ctx.emit("encounter.activate", {id:"finished"});
            ctx.emit("activity.complete", {id:"lost-to-light"});
            ctx.emit("strike.quest.credit", {id:"lost-to-light.complete"});
        }
    });
    ctx.on("strike.actor", function(event) { weaken(event, false, false); });
    ctx.on("strike.actor.killed", function(event) { weaken(event, true, false); });
    ctx.on("strike.actor.destroyed", function(event) { weaken(event, false, true); });
    ctx.on("strike.squad", function(event) {
        if (optionalPhases[event.name] !== ctx.state.phase ||
            !common.accept(ctx.state, event) || !common.observeSquad(ctx, event)) return;
        if (ctx.state.squads[event.name].cleared === true) {
            // Native zero-demand cleanup can replace the transient getter's
            // generation. Keep the earned finite exhaustion separately so a
            // later deposit/reentry cannot turn cleanup into a fresh supply.
            ctx.state.clearedOptional[event.name] = true;
        }
    });
    ctx.on("strike.object", function(event) {
        if (!common.accept(ctx.state, event)) return;
        if (relics.indexOf(event.name) >= 0) {
            common.observeCarry(ctx, event);
            return;
        }
        var object = common.observeObject(ctx.state, event);
        if (!object || !object.interactionAccepted) return;
        if (event.name === "crystal" && ctx.state.scene === "chamber" && ctx.state.phase === "crystal") {
            ctx.state.crystalCollected = true;
            common.presentation(ctx, "crystal");
            restore();
            return;
        }
        var id = event.name.replace(/-deposit$/, "");
        var door = activeDoor();
        if (relics.indexOf(id) < 0 || event.name === id ||
            ctx.state.phase !== "door-" + door || id.indexOf("husk-" + door + "-") !== 0 ||
            ctx.state.delivered[id]) return;
        // The common adapter arms this exact receipt only after the relic's
        // current native attachment resolves to the selected player's sensor.
        ctx.state.delivered[id] = true;
        common.refreshCarryAuthorization(ctx);
        restore();
    });
    ctx.on("strike.carry.batch-complete", function(event) {
        if (!common.accept(ctx.state, event)) return;
        var door = activeDoor();
        relics.forEach(function(id) {
            if (ctx.state.phase === "door-" + door && id.indexOf("husk-" + door + "-") === 0 &&
                !ctx.state.delivered[id]) common.recoverRequiredCarry(ctx, event, id);
        });
    });
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
        ctx.state.needsRestore = true;
        ctx.state.sceneToRestore = ctx.state.scene;
        ctx.state.scene = "";
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (common.isCheckpointWipe(event)) MissionCommon.interruptCheckpoint(ctx.state, event);
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
        restore();
    });
    ctx.on("player.respawned", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        // A teammate revived before the shared reset committed. Keep current
        // populations, scanner challenges and earned attempt state intact.
        if (event.checkpointCancelled === true) return;
        common.restartObservations(ctx.state);
        restore();
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"lost-to-light"});
    });
})
