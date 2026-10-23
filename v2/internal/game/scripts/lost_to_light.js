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
    function restore(reset) {
        if (!ctx.state.ready || ctx.state.completed) return;
        var state = ctx.state;
        if (!Number.isInteger(state.firstDoorScanRevision) || state.firstDoorScanRevision <= 0) state.firstDoorScanRevision = 1;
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
        state.populationRetry = reset === true;
        state.populationReset = reset === true || state.populationScene !== state.scene || state.populationPhase !== state.phase;
        state.populationScene = state.scene;
        state.populationPhase = state.phase;
        state.populationObserver = state.observationEpoch;
        ctx.emit("encounter.activate", {id:"restore"});
        ctx.emit("objective.activate", {id:objective});
        restoreAV();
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
            common.presentation(ctx, "baxx-weakened");
            restore();
        }
    }


    function music(stage) {
        ctx.state.musicStage = stage;
        ctx.emit("encounter.activate", {id:"music/" + stage});
    }
    function wave(id) {
        var waves = ctx.state.populationWaves || (ctx.state.populationWaves = {});
        if (waves[id]) return;
        waves[id] = true;
        ctx.emit("encounter.activate", {id:"wave/" + id});
    }
    function restoreAV() {
        var state = ctx.state;
        // These allow authored predicates to select, rather than asserting a
        // server volume event or forcing Wwise State. Keep the arena choice
        // through the unqualified escape branches until another earned stage.
        if (state.completed) return;
        if (state.scene === "grave" && !state.crystalCollected) music("grave");
        else if (state.scene === "chamber") music("arena");
        else if (state.scene === "temple" && state.crystalCollected && activeDoor() >= 3)
            music(activeDoor() === 4 ? "surface" : "third-door");
        else if (state.scene === "grave" && state.crystalCollected) music("arena");
        else music("stopped");
        ctx.emit("encounter.activate", {id:"wave-restore"});
    }
    function avTrigger(event) {
        var state = ctx.state;
        if (!state.crystalCollected && state.scene === "grave" && state.phase === "travel") {
            if (event.name === "ambient_first_ambush_trigger") { wave("grave-middle"); return true; }
            if (event.name === "ambient_second_ambush_trigger") { wave("grave-rear"); return true; }
        }
        if (state.scene === "temple" && state.phase === "exit" && activeDoor() === 4 &&
            event.name === "ambush_e_trigger") {
            common.presentation(ctx, "surface-warning");
            return true;
        }
        return false;
    }
    var inbound = {
        circle:["ambient_squads[0]", "ambient_squads[1]", "ambient_squads[2]"],
        grave:["ambient_hunter_squads[0]", "ambient_hunter_squads[1]", "ambient_skirmisher_squads[0]",
            "ambient_skirmisher_squads[1]", "ambient_skirmisher_squads[2]"],
        chamber:["ambient_squads[0]", "ambient_squads[1]", "ambient_squads[2]", "ambient_squads[3]",
            "ambient_squads[4]", "ambient_squads[5]"]
    };
    function observeInbound(event) {
        var state = ctx.state, names = inbound[state.scene] || [];
        if (state.crystalCollected || names.indexOf(event.name.replace(/^inbound:[0-9a-f]+:/, "")) < 0) return false;
        if (!common.accept(state, event) || !common.observeSquad(ctx, event)) return true;
        if (!state.squads[event.name].cleared) return true;
        state.clearedOptional[event.name] = true;
        if (state.scene === "circle") common.presentation(ctx, "crystal-mission");
        if (state.scene === "chamber" && state.phase === "boss-approach") {
            if (event.name === "inbound:72133705:ambient_squads[1]") {
                wave("chamber-bridge");
                common.presentation(ctx, "feeding-thrall");
            } else if (event.name === "inbound:72133705:ambient_squads[3]") wave("chamber-rear");
        }
        return true;
    }
    ctx.on("strike.ghost-link", function(event) {
        var state = ctx.state;
        if (!common.accept(state, event) || state.scene !== "grave" || state.phase !== "door-1" ||
            !state.crystalCollected || state.firstDoorScanned || event.name !== "first-door-scan" ||
            !Number.isInteger(event.sequence) || event.sequence <= (state.firstDoorScanSequence || 0) ||
            event.authorityRevision !== state.firstDoorScanRevision || event.restartRevision !== event.authorityRevision ||
            !Number.isInteger(event.authorityRevision) || event.authorityRevision <= 0 ||
            typeof event.scanning !== "boolean" || !Number.isFinite(event.normalizedProgress) || event.normalizedProgress < 0) return;
        state.firstDoorScanSequence = event.sequence;
        if (event.scanning || event.normalizedProgress < 1) return;
        state.firstDoorScanned = true;
        common.presentation(ctx, "toland-journal");
        ctx.emit("encounter.activate", {id:"first-door-scan"});
    });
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
        ctx.state.populationWaves = {};
        ctx.state.firstDoorScanRevision = 1;
        ctx.state.firstDoorScanned = false;
        ctx.state.firstDoorScanSequence = 0;
        ctx.state.musicStage = "stopped";
        ctx.state.avIntroduced = false;
        ctx.state.avArrivalPending = true;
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
        var fresh = !ctx.state.needsRestore;
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else common.enterScene(ctx.state, event.id);
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        restore();
        var firstAdmission = fresh && ctx.state.avArrivalPending === true;
        if (fresh) ctx.state.avArrivalPending = false;
        if (fresh && ctx.state.scene === "circle" && !ctx.state.crystalCollected) {
            if (firstAdmission && ctx.state.avIntroduced === false) {
                ctx.state.avIntroduced = true;
                common.presentation(ctx, "journal-arrival");
            }
            wave("circle");
        } else if (fresh && !ctx.state.crystalCollected && ctx.state.scene === "grave") wave("grave-front");
        else if (fresh && !ctx.state.crystalCollected && ctx.state.scene === "chamber") wave("chamber-front");
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event)) return;
        if (avTrigger(event)) return;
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
            music("stopped");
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
        if (observeInbound(event)) return;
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
        ctx.state.firstDoorScanSequence = 0;
        ctx.state.avArrivalPending = false;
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
        ctx.state.firstDoorScanRevision = (ctx.state.firstDoorScanRevision || 1) + 1;
        ctx.state.firstDoorScanSequence = 0;
        music("stopped");
        restore(true);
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
        ctx.state.firstDoorScanRevision = (ctx.state.firstDoorScanRevision || 1) + 1;
        ctx.state.firstDoorScanSequence = 0;
        music("stopped");
        restore(true);
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"lost-to-light"});
    });
})
