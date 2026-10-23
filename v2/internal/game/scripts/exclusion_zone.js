(function(ctx) {
    // Original ordinary193 connection20 supplies the cohorts and their order.
    // Native route/passenger acknowledgements anchor deployment; unexplained
    // publication delays are not reproduced with fitted server timers.
    var assaultGroups = [
        ["sq_base_phalanx", "sq_base_legionary_a", "sq_base_legionary_b", "sq_base_legionary_c"],
        ["sq_sand_legionary_a", "sq_sand_legionary_b", "sq_sand_legionary_c", "sq_anchor_centurion"]
    ];
    var cohorts = {
        "base-legionaries": ["sq_base_legionary_a", "sq_base_legionary_b", "sq_base_legionary_c"],
        "base-phalanx": ["sq_base_phalanx"],
        "base-backups": ["sq_backup_legionary_a", "sq_backup_legionary_b"],
        "sand-centurion": ["sq_anchor_centurion"],
        "sand-legionaries": ["sq_sand_legionary_a", "sq_sand_legionary_b", "sq_sand_legionary_c"],
        "checkpoint-road": ["sq_road_front_phalanx", "sq_road_overlook_phalanx", "sq_road_overlook_legionary", "sq_bunker_legionary_a", "sq_bunker_legionary_b"],
        "checkpoint-bunker": ["sq_bunker_legionary_c", "sq_bunker_legionary_d"],
        "boss-phalanxes": ["sq_boss_phalanx_a", "sq_boss_phalanx_b", "sq_boss_phalanx_c"],
        "boss-psions": ["sq_boss_psion_a", "sq_boss_psion_b", "sq_boss_psion_c"],
        "boss-legionaries": ["sq_boss_legionary_a", "sq_boss_legionary_b"]
    };
    function ensureState() {
        if (ctx.state.issuedCohorts) return;
        // Old snapshots already allocated ordinary ground cohorts. Retain that
        // serving contract rather than attaching a second copy to a new ship.
        ctx.state.issuedCohorts = {};
        ctx.state.transports = {};
        ctx.state.legacyPopulation = ctx.state.controlHacked === true;
        ctx.state.bracusDeployed = ctx.state.consoleScanned === true;
        ctx.state.assaultExitReached = ctx.state.assaultWave === 2;
        ctx.state.musicIntroRetired = true;
        ctx.state.checkpointMusicArmed = ctx.state.assaultComplete === true;
        ctx.state.checkpointReached = ctx.state.consoleScanned === true;
        if (ctx.state.controlHacked) ["base-legionaries", "base-phalanx"].forEach(function(id) { ctx.state.issuedCohorts[id] = true; });
        if (ctx.state.assaultWave === 2 || ctx.state.assaultComplete) ["sand-centurion", "sand-legionaries"].forEach(function(id) { ctx.state.issuedCohorts[id] = true; });
        if (ctx.state.consoleScanned || ctx.state.phase === "console") ["checkpoint-road", "checkpoint-bunker"].forEach(function(id) { ctx.state.issuedCohorts[id] = true; });
        if (ctx.state.consoleScanned) ["boss-phalanxes", "boss-psions", "boss-legionaries"].forEach(function(id) { ctx.state.issuedCohorts[id] = true; });
    }
    function effect(id) { ctx.emit("encounter.activate", {id: id}); }
    function objective(id) { ctx.emit("objective.activate", {id: id}); }
    function presentation(id) { AuthoredStrikeCommon.presentation(ctx, id); }
    function release(id) {
        if (ctx.state.issuedCohorts[id]) return;
        ctx.state.issuedCohorts[id] = true;
        effect(id);
    }
    function startTransport(name) {
        ensureState();
        if (ctx.state.transports[name] || ctx.state.legacyPopulation) return;
        ctx.state.transports[name] = {stage: 0, path: 0, passengers: 0, generation: 0, sequence: 0, departed: false};
        effect("transport-" + name + "-start");
    }
    function beginAssault(number) {
        ctx.state.phase = "assault";
        ctx.state.assaultWave = number;
        startTransport(number === 1 ? "base" : "sand");
        if (ctx.state.legacyPopulation) {
            (number === 1 ? ["base-legionaries", "base-phalanx"] : ["sand-centurion", "sand-legionaries"]).forEach(release);
        }
        effect("population-restore");
        effect("music");
        objective("assault");
    }
    function allCleared(names) {
        return names.every(function(name) { return ctx.state.clearedGroups[name] === true; });
    }
    function updateAssault() {
        if (ctx.state.scene !== "bunker" || ctx.state.phase !== "assault") return;
        if (ctx.state.assaultWave === 1 && allCleared(assaultGroups[0])) {
            ctx.state.clearedWaves["1"] = true;
            if (ctx.state.assaultExitReached || ctx.state.legacyPopulation) beginAssault(2);
        }
        if (ctx.state.assaultWave !== 2 || !allCleared(assaultGroups[1]) || (!ctx.state.legacyPopulation && !allCleared(cohorts["base-backups"]))) return;
        ctx.state.clearedWaves["2"] = true;
        ctx.state.assaultComplete = true;
        ctx.state.musicIntroRetired = true;
        ctx.state.phase = "reach-checkpoint";
        effect("music");
        // These four controllers are coarmed in the original output. Their
        // later spatial/conditional execution belongs to the native sequences.
        ["seq_dialog_plains_base_complete", "seq_dialog_plains_battleground_transition",
            "seq_dialog_battleground", "seq_dialog_battleground_checkpoint_transition"].forEach(presentation);
        effect("travel");
        objective("checkpoint");
    }
    function finishKey() {
        if (ctx.state.keyEarned || !ctx.state.keyReported || ctx.state.clearedActors.bracus !== true) return;
        ctx.state.keyEarned = true;
        effect("music");
        ["seq_dialog_checkpoint_loot_complete", "seq_dialog_valley_gate_near", "seq_dialog_valley_overlook"].forEach(presentation);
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
        ensureState();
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
                startTransport("boss");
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
        effect("population-restore");
        effect("music");
        recoverRetiredRequiredActor();
    }
    function rememberRetiredRequiredActor() {
        if (ctx.state.completed || ctx.state.scene !== "checkpoint" || ctx.state.phase !== "bracus" ||
            !(ctx.state.bracusDeployed && !ctx.state.keyEarned) || ctx.state.clearedActors.bracus === true) return;
        var actor = ctx.state.actors && ctx.state.actors.bracus;
        // restartObservations removes generation/vitality, but a stale retired
        // boolean may remain. Only an explicit current lifetime can request it.
        if (actor && Number.isInteger(actor.generation) && actor.generation > 0 &&
            actor.generation === actor.authorityGeneration && actor.retired === true && actor.bodyVitality === 0)
            ctx.state.bracusRecoveryPending = true;
    }
    function recoverRetiredRequiredActor() {
        if (ctx.state.bracusRecoveryPending !== true || ctx.state.completed || ctx.state.scene !== "checkpoint" ||
            ctx.state.phase !== "bracus" || !(ctx.state.bracusDeployed && !ctx.state.keyEarned) || ctx.state.clearedActors.bracus === true) return;
        // The durable command owns intent after this transaction commits.
        // Failed scheduling/writes retain its same immutable publication plan.
        effect("recover-bracus");
        delete ctx.state.bracusRecoveryPending;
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
        ctx.state.issuedCohorts = {};
        ctx.state.transports = {};
        ctx.state.assaultExitReached = false;
        ctx.state.checkpointMusicArmed = false;
        ctx.state.checkpointReached = false;
        ctx.state.musicIntroRetired = false;
        ctx.state.musicRetried = false;
        ctx.state.legacyPopulation = false;
        ctx.state.bracusDeployed = false;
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
            rememberRetiredRequiredActor();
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
            presentation("seq_dialog_plains_vent_complete");
            ctx.state.phase = "control";
            effect("control");
            effect("music");
            objective("control");
        } else if (ctx.state.scene === "bunker" && ctx.state.phase === "control" && event.name === "control" && ctx.state.ventOpened && !ctx.state.controlHacked) {
            ctx.state.controlHacked = true;
            presentation("seq_dialog_plains_control_complete");
            beginAssault(1);
        } else if (ctx.state.scene === "checkpoint" && ctx.state.phase === "console" && event.name === "console" && ctx.state.assaultComplete && !ctx.state.consoleScanned) {
            ctx.state.consoleScanned = true;
            presentation("seq_dialog_checkpoint_console_complete");
            ctx.state.phase = "bracus";
            effect("bracus");
            startTransport("boss");
            effect("music");
            objective("key");
        } else if (ctx.state.scene === "valley" && ctx.state.phase === "monitor" && event.name === "monitor" && ctx.state.keyEarned && ctx.state.assaultComplete && ctx.state.consoleScanned) {
            ctx.state.completed = true;
            ctx.state.phase = "mission_complete";
            effect("finished");
            effect("music");
            presentation("seq_dialog_valley_monitor_complete");
            ctx.emit("activity.complete", {id: "exclusion-zone"});
        }
    });
    ctx.on("strike.squad", function(event) {
        if (!AuthoredStrikeCommon.accept(ctx.state, event)) return;
        ensureState();
        var issued = Object.keys(ctx.state.issuedCohorts).some(function(id) {
            return ctx.state.issuedCohorts[id] === true && cohorts[id].indexOf(event.name) >= 0;
        });
        if (!issued) return;
        if (!AuthoredStrikeCommon.observeSquad(ctx, event)) return;
        ctx.state.clearedGroups[event.name] = true;
        updateAssault();
    });
    ctx.on("strike.trigger", function(event) {
        if (!AuthoredStrikeCommon.accept(ctx.state, event)) return;
        if (ctx.state.scene === "bunker") {
            if (event.name === "dunes" && !ctx.state.controlHacked) presentation("seq_dialog_plains_dunes");
            if (event.name === "control-approach" && ctx.state.ventOpened && !ctx.state.controlHacked) presentation("seq_dialog_plains_control");
            if (event.name === "control-near" && ctx.state.ventOpened && !ctx.state.controlHacked) presentation("seq_dialog_plains_control_near");
            if (event.name === "assault-door" && ctx.state.controlHacked && !ctx.state.assaultComplete) {
                ctx.state.assaultExitReached = true;
                updateAssault();
            }
        }
        if (event.name === "checkpoint-music" && ctx.state.assaultComplete && !ctx.state.keyEarned) {
            ctx.state.checkpointMusicArmed = true;
            effect("music");
        }
        if (ctx.state.scene === "checkpoint" && ctx.state.assaultComplete) {
            if (event.name === "checkpoint-road") release("checkpoint-road");
            if (event.name === "checkpoint-enter") {
                ctx.state.checkpointReached = true;
                presentation("seq_dialog_checkpoint_console");
                effect("music");
            }
            if (event.name === "checkpoint-bunker") {
                release("checkpoint-bunker");
                presentation("checkpoint/seq_cabal_announce");
            }
        }
    });
    ctx.on("exclusion.transport", function(event) {
        if (!AuthoredStrikeCommon.accept(ctx.state, event) || !Number.isInteger(event.generation) || event.generation <= 0 ||
            event.generation !== event.authorityGeneration || !Number.isInteger(event.sequence) || event.sequence <= 0) return;
        ensureState();
        var ship = ctx.state.transports[event.name];
        if (!ship || (event.name === "boss" ? ctx.state.scene !== "checkpoint" || ctx.state.phase !== "bracus" :
            ctx.state.scene !== "bunker" || ctx.state.phase !== "assault")) return;
        if (ship.generation !== event.generation) {
            ship.generation = event.generation;
            ship.sequence = 0;
            ship.path = 0;
            ship.passengers = 0;
        }
        if (event.sequence <= ship.sequence) return;
        ship.sequence = event.sequence;
        if (Number.isInteger(event.path) && event.path >= 0) ship.path = Math.max(ship.path, event.path);
        if (ship.departed) {
            if (ship.path >= ship.departurePath + 2 && !ship.departureAdvanced) {
                ship.departureAdvanced = true;
                effect("transport-" + event.name + "-advance");
            }
            if (ship.path >= ship.departurePath + 3 && !ship.retired) {
                ship.retired = true;
                effect("transport-" + event.name + "-stop");
            }
            return;
        }
        if (Number.isInteger(event.passengers) && event.passengers >= 0 && event.passengers <= 4 && ship.stage > 0)
            ship.passengers = Math.max(ship.passengers, event.passengers);
        if (event.name === "boss" && ship.path >= 2 && !ship.arrivalAdvanced) {
            ship.arrivalAdvanced = true;
            effect("transport-boss-approach");
        }
        var stages = event.name === "base" ? ["base-legionaries", "base-phalanx", "base-backups"] :
            event.name === "sand" ? ["sand-centurion", "sand-legionaries"] : ["boss-phalanxes", "boss-psions", "boss-arrival"];
        var arrival = event.name === "boss" ? 3 : 1;
        var required = event.name === "boss" ? [0, 1, 3] : [0, 1, 2];
        if (ship.path < arrival) return;
        if (ship.stage < stages.length && ship.passengers >= required[ship.stage]) {
            var stage = stages[ship.stage];
            ship.stage++;
            if (stage === "boss-arrival") {
                ctx.state.bracusDeployed = true;
                effect("boss-arrival");
            } else release(stage);
            effect("transport-" + event.name + "-attach-" + ship.stage);
        }
        if (event.name === "base" && ship.stage > 0) presentation("seq_dialog_plains_base_alert");
        if (event.name === "base" && ship.passengers >= 3) presentation("seq_dialog_plains_base_arrive");
        var finalAcknowledgement = event.name === "boss" ? 4 : 3;
        if (ship.stage === stages.length && ship.passengers >= finalAcknowledgement) {
            ship.departed = true;
            ship.departurePath = ship.path;
            effect("transport-" + event.name + "-depart");
        }
    });
    function acceptBracus(event, killed) {
        ensureState();
        if (ctx.state.scene !== "checkpoint" || ctx.state.phase !== "bracus" || event.name !== "bracus" ||
            !ctx.state.bracusDeployed || !AuthoredStrikeCommon.accept(ctx.state, event)) return;
        if (killed) AuthoredStrikeCommon.observeKill(ctx.state, event);
        else AuthoredStrikeCommon.observeActor(ctx.state, event);
        var actor = ctx.state.actors.bracus;
        if (actor && actor.boundWitness === true && actor.bodyVitality > 0 && actor.bodyVitality < 15) release("boss-legionaries");
        if (AuthoredStrikeCommon.actorDead(ctx.state, "bracus")) ctx.state.clearedActors.bracus = true;
        finishKey();
    }
    function roadActor(event, killed) {
        if (ctx.state.scene !== "checkpoint" || !ctx.state.issuedCohorts["checkpoint-road"] ||
            ["road-legionary-a", "road-legionary-b", "road-legionary-c"].indexOf(event.name) < 0 ||
            !AuthoredStrikeCommon.accept(ctx.state, event)) return;
        if (killed) AuthoredStrikeCommon.observeKill(ctx.state, event);
        else AuthoredStrikeCommon.observeActor(ctx.state, event);
        if (AuthoredStrikeCommon.actorDead(ctx.state, event.name)) ctx.state.clearedActors[event.name] = true;
    }
    ctx.on("strike.actor", function(event) { ensureState(); roadActor(event, false); acceptBracus(event, false); });
    ctx.on("strike.actor.killed", function(event) { ensureState(); roadActor(event, true); acceptBracus(event, true); });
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
        ensureState();
        Object.keys(ctx.state.transports).forEach(function(name) {ctx.state.transports[name].sequence = 0;});
        discardPartialKey();
        rememberRetiredRequiredActor();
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
        if (MissionCommon.isCheckpointWipe(event) && (event.checkpointWipe !== undefined || legacyPhase) && ["vent", "control", "assault", "reach-checkpoint", "console", "bracus", "reach-valley"].indexOf(ctx.state.phase) >= 0 &&
            MissionCommon.interruptCheckpoint(ctx.state, event) && event.checkpointWipe !== true) {
            ctx.state.musicIntroRetired = true;
            effect("music-stop");
        }
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        ctx.state.musicIntroRetired = true;
        ctx.state.musicRetried = true;
        effect("music-stop");
        ensureState();
        // A committed retry restarts the current fight, including deaths from
        // a partial attempt. Completed mission milestones remain earned.
        if (ctx.state.scene === "bunker" && !ctx.state.assaultComplete) {
            ctx.state.assaultWave = 1;
            ctx.state.assaultExitReached = false;
            ctx.state.clearedWaves = {};
            ["base-legionaries", "base-phalanx", "base-backups", "sand-centurion", "sand-legionaries"].forEach(function(id) {
                delete ctx.state.issuedCohorts[id];
                cohorts[id].forEach(function(name) { delete ctx.state.clearedGroups[name]; });
            });
            delete ctx.state.transports.base;
            delete ctx.state.transports.sand;
        }
        if (ctx.state.scene === "checkpoint" && !ctx.state.keyEarned) {
            ctx.state.bracusDeployed = false;
            ctx.state.clearedActors = {};
            ["checkpoint-road", "checkpoint-bunker", "boss-phalanxes", "boss-psions", "boss-legionaries"].forEach(function(id) {
                delete ctx.state.issuedCohorts[id];
                cohorts[id].forEach(function(name) { delete ctx.state.clearedGroups[name]; });
            });
            delete ctx.state.transports.boss;
        }
        discardPartialKey();
        delete ctx.state.bracusRecoveryPending;
        AuthoredStrikeCommon.retry(ctx.state);
        effect("checkpoint-reset");
        restoreCurrentScene();
    });
    ctx.on("player.respawned", function(event) {
        if (!ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        effect("music");
        if (event.checkpointCancelled === true) return;
        discardPartialKey();
        rememberRetiredRequiredActor();
        AuthoredStrikeCommon.restartObservations(ctx.state);
        recoverRetiredRequiredActor();
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id: "exclusion-zone"});
    });
})
