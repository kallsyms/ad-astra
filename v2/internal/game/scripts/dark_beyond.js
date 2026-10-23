(function(ctx) {
    // Fixed actor placements, tokens and phase order are package facts. The
    // finite two-wave defense and court population are reconstructed policy;
    // candidate alternatives do not imply quantities or retail scheduling.
    var residents = ["interior-back-1", "interior-back-2", "interior-back-3",
        "interior-melee", "interior-front-1", "interior-front-2", "interior-front-3", "interior-captain"];
    var gateHive = ["gate-knight", "gate-acolyte-a", "gate-acolyte-b", "gate-acolyte-c",
        "gate-thrall-a", "gate-thrall-b", "gate-thrall-c"];
    var defense = ["sq_drop_initial", "sq_drop_d"];
    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
    function objective(id) { ctx.emit("objective.activate", {id:id}); }
    function allActors(names) {
        return names.every(function(name) { return ctx.state.clearedActors[name] === true; });
    }
    function currentActors() {
        if (ctx.state.scene === "accelerator" && ctx.state.acceleratorScanned && !ctx.state.acceleratorComplete) return residents;
        if (ctx.state.phase === "temple-hive") return gateHive;
        if (ctx.state.phase === "temple-court") return ["vurok"];
        return [];
    }
    function travelVoice(id) {
        if (!ctx.state.travelCues || ctx.state.travelCues[id]) return;
        ctx.state.travelCues[id] = true;
        AuthoredStrikeCommon.presentation(ctx, id);
    }
    function music(kind, mask, force) {
        var field = kind + "MusicMask";
        if (!force && ctx.state[field] === mask) return;
        ctx.state[field] = mask;
        effect("music/" + kind + "/" + (mask || "stop"));
    }
    function restoreMusic(force) {
        if (ctx.state.completed || ctx.state.interrupted) return;
        if (ctx.state.scene === "accelerator" && ctx.state.acceleratorScanned && !ctx.state.acceleratorComplete)
            music("accelerator", 2, force);
        if (ctx.state.scene !== "temple" || !ctx.state.anchorScanned) return;
        if (ctx.state.wizardCleared) {
            // An old completed fight does not earn a finite historical ending.
            if (ctx.state.templeEndingEarned) music("temple", 64, force);
        } else if (ctx.state.guardianMovieRetired) music("temple", 8, force);
        else if (ctx.state.templeMusicEarned) music("temple", 2, force);
    }
    function beginDefense(number, restoring) {
        ctx.state.phase = "accelerator-defense";
        ctx.state.defenseWave = number;
        effect((restoring ? "restore-defense-" : "defense-") + number);
        objective("defend");
    }
    function courtObjective() {
        // Legacy Court journals already presented the Wizard objective and
        // can be beyond its foyer. Do not require a historical new crossing.
        objective(ctx.state.wizardApproached === false ? "find-ghost" : "wizard");
    }
    function checkActors() {
        if (ctx.state.phase === "temple-hive" && allActors(gateHive)) {
            ctx.state.hiveCleared = true;
            AuthoredStrikeCommon.presentation(ctx, "ghost-detected");
            ctx.state.phase = "temple-court";
            effect("temple-court");
            courtObjective();
        } else if (ctx.state.phase === "temple-court" && allActors(["vurok"]) &&
            ctx.state.clearedGroups.sq_court_low_b === true) {
            ctx.state.wizardCleared = true;
            ctx.state.templeEndingEarned = true;
            music("temple", 64);
            ctx.state.phase = "collect-ghost";
            effect("final-ghost");
            objective("ghost");
        }
    }
    function restoreCurrentScene(restoring) {
        // Old scanned journals predate the explicit presentation field. Existing
        // defense/completion facts earn that scan; no actor deaths are invented.
        if (ctx.state.defenseWave > 0 || ctx.state.acceleratorComplete) ctx.state.acceleratorScanned = true;
        if (ctx.state.scene === "accelerator") {
            if (!ctx.state.acceleratorComplete) {
                if (ctx.state.defenseWave) {
                    effect(restoring ? "restore-accelerator-residents" : "accelerator-residents");
                    beginDefense(ctx.state.defenseWave, restoring);
                }
                else {
                    // Original535 constructs the room actors disabled. Both
                    // recordings and guides place their arrival after Ghost.
                    // The exact later retail allocation callback is unobserved.
                    ctx.state.phase = "scan-accelerator";
                    effect("accelerator-terminal");
                    objective("scan-accelerator");
                }
            } else { effect("accelerator-finished"); objective("moonbase"); }
        } else if (ctx.state.scene === "anchor" && ctx.state.acceleratorComplete) {
            if (ctx.state.anchorScanned) { objective("temple"); }
            else {
                ctx.state.phase = "scan-anchor";
                effect("anchor-terminal");
                objective("moonbase");
            }
        } else if (ctx.state.scene === "temple" && ctx.state.anchorScanned) {
            if (!ctx.state.guardianScanned) {
                ctx.state.phase = "find-guardian";
                effect("dead-guardian");
                objective("guardian");
            } else if (!ctx.state.guardianMovieRetired) {
                ctx.state.phase = "guardian-cinematic";
            } else if (!ctx.state.hiveCleared) {
                ctx.state.phase = "temple-hive";
                effect(restoring ? "restore-temple-hive" : "temple-hive");
                objective("hive");
            } else if (!ctx.state.wizardCleared) {
                ctx.state.phase = "temple-court";
                effect(restoring ? "restore-temple-court" : "temple-court");
                courtObjective();
            } else {
                ctx.state.phase = "collect-ghost";
                effect("final-ghost");
                objective("ghost");
            }
        }
        restoreMusic(restoring);
    }
    ctx.on("activity.created", function() {
        AuthoredStrikeCommon.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.clearedActors = {};
        ctx.state.clearedGroups = {};
        ctx.state.defenseWave = 0;
        ctx.state.acceleratorComplete = false;
        ctx.state.acceleratorScanned = false;
        ctx.state.travelCues = {};
        ctx.state.acceleratorMusicMask = 0;
        ctx.state.templeMusicMask = 0;
        ctx.state.templeMusicEarned = false;
        ctx.state.templeEndingEarned = false;
        ctx.state.anchorScanned = false;
        ctx.state.guardianScanned = false;
        ctx.state.guardianMovieRetired = false;
        ctx.state.hiveCleared = false;
        ctx.state.wizardApproached = false;
        ctx.state.wizardCleared = false;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "reach-accelerator";
        objective("accelerator");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch) return;
        if (event.id === ctx.state.scene && !ctx.state.needsRestore) return;
        var restoring = ctx.state.needsRestore === true;
        var previous = ctx.state.scene || ctx.state.sceneToRestore;
        if (previous === "accelerator" && event.id !== "accelerator") music("accelerator", 0);
        if (previous === "temple" && event.id !== "temple") music("temple", 0);
        if (event.id !== ctx.state.scene) {
            if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
            else AuthoredStrikeCommon.enterScene(ctx.state, event.id);
        }
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        restoreCurrentScene(restoring);
        if (!restoring && event.id === "anchor" && ctx.state.acceleratorComplete && !ctx.state.anchorScanned)
            travelVoice("anchor-approach");
    });
    ctx.on("strike.interaction", function(event) {
        if (!AuthoredStrikeCommon.accept(ctx.state, event)) return;
        if (ctx.state.scene === "accelerator" && ctx.state.phase === "scan-accelerator" && event.name === "accelerator-scan") {
            ctx.state.acceleratorScanned = true;
            AuthoredStrikeCommon.presentation(ctx, "accelerator-scan");
            effect("accelerator-residents");
            music("accelerator", 2);
            beginDefense(1, false);
        } else if (ctx.state.scene === "anchor" && ctx.state.phase === "scan-anchor" && event.name === "anchor-scan" && ctx.state.acceleratorComplete) {
            ctx.state.anchorScanned = true;
            AuthoredStrikeCommon.presentation(ctx, "anchor-scan");
            ctx.state.phase = "reach-temple";
            objective("temple");
        } else if (ctx.state.scene === "temple" && ctx.state.phase === "find-guardian" && event.name === "dead-guardian" && ctx.state.anchorScanned) {
            ctx.state.guardianScanned = true;
            ctx.state.phase = "guardian-cinematic";
            ctx.emit("cinematic.activate", {id:"dark-beyond-dead-guardian"});
        } else if (ctx.state.scene === "temple" && ctx.state.phase === "collect-ghost" && event.name === "final-ghost" && ctx.state.wizardCleared) {
            music("temple", 0);
            ctx.state.completed = true;
            ctx.state.phase = "mission_complete";
            effect("cleanup");
            AuthoredStrikeCommon.presentation(ctx, "finished");
            ctx.emit("activity.complete", {id:"dark-beyond"});
            ctx.emit("strike.quest.credit", {id:"dark-beyond.complete"});
        }
    });
    ctx.on("dark-beyond.guardian-cinematic-retired", function() {
        if (ctx.state.completed || !ctx.state.guardianScanned || ctx.state.guardianMovieRetired ||
            ctx.state.phase !== "guardian-cinematic") return;
        ctx.state.guardianMovieRetired = true;
        if (ctx.state.scene === "temple") restoreCurrentScene(false);
    });
    ctx.on("strike.trigger", function(event) {
        if (!AuthoredStrikeCommon.accept(ctx.state, event)) return;
        if (ctx.state.scene === "temple" && ctx.state.phase === "temple-court" &&
            ctx.state.hiveCleared && !ctx.state.wizardCleared &&
            ctx.state.wizardApproached === false && event.name === "wizard-near") {
            // Source F29:49 owns the earlier Wizard foyer, distinct from the
            // farther Ghost-room trigger. This changes only presentation.
            ctx.state.wizardApproached = true;
            objective("wizard");
        }
        if (ctx.state.scene === "accelerator") {
            if (!ctx.state.acceleratorScanned && !ctx.state.acceleratorComplete) {
                if (event.name === "accelerator-objective") travelVoice("accelerator-near");
                if (event.name === "accelerator-enter") travelVoice("equipment-recent");
            }
            if (ctx.state.acceleratorComplete && event.name === "accelerator-exit") travelVoice("colony-route");
        }
        if (ctx.state.scene !== "temple" || !ctx.state.anchorScanned || ctx.state.guardianScanned) return;
        if (event.name === "temple-approach") {
            ctx.state.templeMusicEarned = true;
            restoreMusic(false);
            travelVoice("hollow-ground");
        }
        if (event.name === "temple-objective") travelVoice("temple-found");
        if (event.name === "guardian-down") travelVoice("guardian-found");
    });
    ctx.on("strike.squad", function(event) {
        var name = ctx.state.phase === "accelerator-defense" ? defense[ctx.state.defenseWave - 1] :
            ctx.state.phase === "temple-court" ? "sq_court_low_b" : "";
        if (!name || event.name !== name || !AuthoredStrikeCommon.observeSquad(ctx, event)) return;
        ctx.state.clearedGroups[name] = true;
        if (ctx.state.phase === "accelerator-defense") {
            if (ctx.state.defenseWave === 1) beginDefense(2, false);
            else {
                ctx.state.acceleratorComplete = true;
                ctx.state.phase = "reach-anchor";
                effect("accelerator-finished");
                travelVoice("sparrow-linked");
                objective("moonbase");
            }
        } else checkActors();
    });
    function acceptActor(event, terminal) {
        if (currentActors().indexOf(event.name) < 0 || !AuthoredStrikeCommon.accept(ctx.state, event)) return;
        if (terminal) AuthoredStrikeCommon.observeKill(ctx.state, event);
        else AuthoredStrikeCommon.observeActor(ctx.state, event);
        if (AuthoredStrikeCommon.actorDead(ctx.state, event.name)) ctx.state.clearedActors[event.name] = true;
        checkActors();
    }
    ctx.on("strike.actor", function(event) { acceptActor(event, false); });
    ctx.on("strike.actor.killed", function(event) { acceptActor(event, true); });
    ctx.on("strike.observation.restarted", function() {
        AuthoredStrikeCommon.restartObservations(ctx.state);
        ctx.state.needsRestore = true;
        // The adapter must admit a fresh Current/player before reconstruction.
        // A retained scene name otherwise suppresses its scene.ready event.
        ctx.state.sceneToRestore = ctx.state.scene;
        ctx.state.scene = "";
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (event.checkpointWipe === true && MissionCommon.isCheckpointWipe(event) && ["temple-hive", "temple-court", "collect-ghost"].indexOf(ctx.state.phase) >= 0)
            MissionCommon.interruptCheckpoint(ctx.state, event);
    });
    // A qualified true wipe reconstructs this restricted scene's entry.
    // Prior scenes, personal statistics and earned movie/scan facts survive.
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        music("temple", 0);
        AuthoredStrikeCommon.retry(ctx.state);
        ctx.state.templeEndingEarned = false;
        ctx.state.hiveCleared = false;
        ctx.state.wizardApproached = false;
        ctx.state.wizardCleared = false;
        gateHive.concat(["vurok"]).forEach(function(name) { delete ctx.state.clearedActors[name]; });
        delete ctx.state.clearedGroups.sq_court_low_b;
        restoreCurrentScene(false);
    });
    ctx.on("player.respawned", function(event) {
        event = event || {};
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (event.checkpointCancelled === true) return;
        AuthoredStrikeCommon.restartObservations(ctx.state);
        restoreMusic(true);
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"dark-beyond"});
    });
})
