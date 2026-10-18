(function(ctx) {
    // The retail route supplies four Ghost accesses, two bunker assault waves,
    // Bracus's access key and the survey post. Finite demand is reconstruction.
    var assaultGroups = [
        ["sq_base_phalanx", "sq_base_legionary_a", "sq_base_legionary_b", "sq_base_legionary_c"],
        ["sq_sand_legionary_a", "sq_sand_legionary_b", "sq_sand_legionary_c", "sq_anchor_phalanx", "sq_anchor_centurion"]
    ];
    function effect(id) { ctx.emit("encounter.activate", {id: id}); }
    function objective(id) { ctx.emit("objective.activate", {id: id}); }
    function beginAssault(number) {
        ctx.state.phase = "assault";
        ctx.state.assaultWave = number;
        effect("assault-" + number);
        objective("assault");
    }
    function finishKey() {
        if (ctx.state.keyEarned || !ctx.state.keyReported || ctx.state.clearedActors.bracus !== true) return;
        ctx.state.keyEarned = true;
        AuthoredStrikeCommon.presentation(ctx, "seq_dialog_checkpoint_loot_complete");
        ctx.state.phase = "reach-valley";
        effect("key-earned");
        objective("monitor");
    }
    function discardPartialKey() {
        // A complete earned key survives travel. An unpaired callback cannot
        // borrow a boss witness from another admission or observation epoch.
        if (!ctx.state.keyEarned) ctx.state.keyReported = false;
    }
    function restoreCurrentScene() {
        if (ctx.state.scene === "bunker") {
            if (!ctx.state.ventOpened) {
                ctx.state.phase = "vent";
                effect("vent");
                objective("vent");
            } else if (!ctx.state.controlHacked) {
                ctx.state.phase = "control";
                effect("control");
                objective("control");
            } else if (!ctx.state.assaultComplete) {
                beginAssault(ctx.state.assaultWave || 1);
            } else {
                effect("travel");
                objective(ctx.state.keyEarned ? "monitor" : "checkpoint");
            }
        } else if (ctx.state.scene === "checkpoint" && ctx.state.assaultComplete) {
            if (ctx.state.keyEarned) {
                ctx.state.phase = "reach-valley";
                effect("key-earned");
                objective("monitor");
            } else if (!ctx.state.consoleScanned) {
                ctx.state.phase = "console";
                effect("console");
                objective("console");
            } else {
                ctx.state.phase = "bracus";
                effect("bracus");
                objective("key");
            }
        } else if (ctx.state.scene === "valley" && ctx.state.keyEarned) {
            ctx.state.phase = "monitor";
            effect("monitor");
            objective("monitor");
        } else {
            // Future preload and travel cannot expose a distant interaction.
            effect("travel");
            objective(ctx.state.keyEarned ? "monitor" : ctx.state.assaultComplete ? "checkpoint" : "vent");
        }
    }
    ctx.on("activity.created", function() {
        AuthoredStrikeCommon.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.ventOpened = false;
        ctx.state.controlHacked = false;
        ctx.state.assaultWave = 0;
        ctx.state.assaultComplete = false;
        ctx.state.clearedWaves = {};
        ctx.state.clearedGroups = {};
        ctx.state.clearedActors = {};
        ctx.state.consoleScanned = false;
        ctx.state.keyReported = false;
        ctx.state.keyEarned = false;
        ctx.state.pickupSerials = {};
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "reach-bunker";
        objective("vent");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch || event.observationEpoch !== ctx.state.observationEpoch) return;
        if (event.id === ctx.state.scene && !ctx.state.needsRestore) return;
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else {
            discardPartialKey();
            AuthoredStrikeCommon.enterScene(ctx.state, event.id);
        }
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        restoreCurrentScene();
    });
    ctx.on("strike.interaction", function(event) {
        if (!AuthoredStrikeCommon.accept(ctx.state, event)) return;
        if (ctx.state.scene === "bunker" && ctx.state.phase === "vent" && event.name === "vent" && !ctx.state.ventOpened) {
            ctx.state.ventOpened = true;
            AuthoredStrikeCommon.presentation(ctx, "seq_dialog_plains_vent_complete");
            ctx.state.phase = "control";
            effect("control");
            objective("control");
        } else if (ctx.state.scene === "bunker" && ctx.state.phase === "control" && event.name === "control" && ctx.state.ventOpened && !ctx.state.controlHacked) {
            ctx.state.controlHacked = true;
            AuthoredStrikeCommon.presentation(ctx, "seq_dialog_plains_control_complete");
            beginAssault(1);
        } else if (ctx.state.scene === "checkpoint" && ctx.state.phase === "console" && event.name === "console" && ctx.state.assaultComplete && !ctx.state.consoleScanned) {
            ctx.state.consoleScanned = true;
            AuthoredStrikeCommon.presentation(ctx, "seq_dialog_checkpoint_console_complete");
            ctx.state.phase = "bracus";
            effect("bracus");
            objective("key");
        } else if (ctx.state.scene === "valley" && ctx.state.phase === "monitor" && event.name === "monitor" && ctx.state.keyEarned && ctx.state.assaultComplete && ctx.state.consoleScanned) {
            ctx.state.completed = true;
            ctx.state.phase = "mission_complete";
            effect("finished");
            AuthoredStrikeCommon.presentation(ctx, "seq_dialog_valley_monitor_complete");
            ctx.emit("activity.complete", {id: "exclusion-zone"});
        }
    });
    ctx.on("strike.squad", function(event) {
        if (!AuthoredStrikeCommon.accept(ctx.state, event)) return;
        var expected = ctx.state.scene === "bunker" && ctx.state.phase === "assault" ? assaultGroups[ctx.state.assaultWave - 1] : [];
        var checkpointPopulation = ctx.state.scene === "checkpoint" && ["console", "bracus"].indexOf(ctx.state.phase) >= 0;
        if (expected.indexOf(event.name) < 0 && !checkpointPopulation) return;
        if (!AuthoredStrikeCommon.observeSquad(ctx, event)) return;
        ctx.state.clearedGroups[event.name] = true;
        if (ctx.state.scene !== "bunker" || ctx.state.phase !== "assault") return;
        if (expected.indexOf(event.name) < 0 || !expected.every(function(name) { return ctx.state.clearedGroups[name] === true; })) return;
        ctx.state.clearedWaves[String(ctx.state.assaultWave)] = true;
        if (ctx.state.assaultWave === 1) beginAssault(2);
        else {
            ctx.state.assaultComplete = true;
            AuthoredStrikeCommon.presentation(ctx, "seq_dialog_plains_base_complete");
            ctx.state.phase = "reach-checkpoint";
            effect("travel");
            objective("checkpoint");
        }
    });
    function acceptBracus(event, killed) {
        if (ctx.state.scene !== "checkpoint" || ctx.state.phase !== "bracus" || event.name !== "bracus" || !AuthoredStrikeCommon.accept(ctx.state, event)) return;
        if (killed) AuthoredStrikeCommon.observeKill(ctx.state, event);
        else AuthoredStrikeCommon.observeActor(ctx.state, event);
        if (AuthoredStrikeCommon.actorDead(ctx.state, "bracus")) ctx.state.clearedActors.bracus = true;
        finishKey();
    }
    ctx.on("strike.actor", function(event) { acceptBracus(event, false); });
    ctx.on("strike.actor.killed", function(event) { acceptBracus(event, true); });
    ctx.on("strike.pickup", function(event) {
        if (!AuthoredStrikeCommon.accept(ctx.state, event) || ctx.state.scene !== "checkpoint" || ctx.state.phase !== "bracus" ||
            ctx.state.keyEarned || event.trusted !== true || event.name !== "key" || event.target !== 0x0cd4d5f7 ||
            event.mapBubble !== 3 || !Number.isInteger(event.serial) || event.serial <= 0 || event.serial > 4294967295) return;
        var serial = String(event.serial);
        if (ctx.state.pickupSerials[serial]) return;
        ctx.state.pickupSerials[serial] = true;
        ctx.state.keyReported = true;
        finishKey();
    });
    ctx.on("strike.observation.restarted", function() {
        discardPartialKey();
        AuthoredStrikeCommon.restartObservations(ctx.state);
        ctx.state.needsRestore = true;
        ctx.state.sceneToRestore = ctx.state.scene;
        ctx.state.scene = "";
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat)) MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        // Preserve the original phase scope when replaying unstamped journals.
        var legacyPhase = ["assault", "bracus"].indexOf(ctx.state.phase) >= 0;
        if (MissionCommon.isCheckpointWipe(event) && (event.checkpointWipe !== undefined || legacyPhase) && ["vent", "control", "assault", "reach-checkpoint", "console", "bracus", "reach-valley"].indexOf(ctx.state.phase) >= 0) MissionCommon.interruptCheckpoint(ctx.state, event);
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        discardPartialKey();
        AuthoredStrikeCommon.retry(ctx.state);
        restoreCurrentScene();
    });
    ctx.on("player.respawned", function(event) {
        if (!ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (event.checkpointCancelled === true) return;
        discardPartialKey();
        AuthoredStrikeCommon.restartObservations(ctx.state);
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id: "exclusion-zone"});
    });
})
