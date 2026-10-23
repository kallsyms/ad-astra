(function(ctx) {
    function present(id) { MissionCommon.presentation(ctx, id); }
    var directorPresentation = typeof BlightedChaliceDirectorPresentation !== "undefined" &&
        BlightedChaliceDirectorPresentation === true;
    function presentDirector(id) {
        if (directorPresentation) present(id);
    }
    var common = AuthoredStrikeCommon;
    // Wave membership is server encounter policy over authored controllers.
    // Deposits and boss death are separate native observations, not kill totals.
    var openingTaken = ["opening-taken-left", "opening-taken-right"];
    var hiveWaves = [
        ["hive-thrall-1", "hive-floor-1"],
        ["hive-thrall-2", "hive-floor-2", "hive-upper-2"],
        ["hive-thrall-3", "hive-floor-3", "hive-upper-3"]
    ];
    var worshipers = ["shrine-worshipers"];
    var passageBlights = ["blight-door", "blight-reactor", "blight-reactor-tunnel", "blight-outer-tunnel"];

    function effect(name) { ctx.emit("encounter.activate", {id:name}); }
    function objective(name) { ctx.emit("objective.activate", {id:name}); }
    function music(mask) {
        if (!directorPresentation) return;
        // A qualified modern target is a cancellable proposal. Keep its
        // current native handle; only committed retry closes that attempt.
        if (ctx.state.interrupted && ctx.state.checkpointTarget) return;
        ctx.emit("encounter.activate", {id:"chalice-music-" + mask});
    }
    function restoreMusic() {
        if (ctx.state.interrupted || ctx.state.phase === "postgame") music(0);
        else if (ctx.state.completed) music(ctx.state.musicEndingEarned === true ? 32 : 0);
        else if (ctx.state.scene === "pits" && !ctx.state.gateComplete &&
            ["opening-taken", "hive-wave", "husk-deposit"].indexOf(ctx.state.phase) >= 0) music(2);
        else if (ctx.state.scene === "shrine" && ctx.state.phase === "malok")
            music(ctx.state.malokPhase >= 2 ? 16 : 8);
        else music(0);
    }
    function requiredGroups() {
        if (ctx.state.phase === "opening-taken") return openingTaken;
        if (ctx.state.phase === "hive-wave") return hiveWaves[ctx.state.locksOpened];
        if (ctx.state.phase === "acolytes") return worshipers;
        return [];
    }
    function cancelBlightRefresh() {
        if (ctx.state.blightRefreshPending && !ctx.state.completed)
            ctx.state.blightCycle = ctx.state.blightRefreshFrom;
        ctx.state.blightRefreshPending = false;
        delete ctx.state.blightRefreshFrom;
    }
    function beginHiveWave() {
        present("runes");
        ctx.state.phase = "hive-wave";
        ctx.state.huskReady = false;
        ctx.state.clearedGroups = {};
        hiveWaves[ctx.state.locksOpened].forEach(function(name) { delete ctx.state.squads[name]; });
        objective("chalice-hive");
        effect("chalice-hive-" + (ctx.state.locksOpened + 1));
    }
    function offerHusk() {
        ctx.state.phase = "husk-deposit";
        ctx.state.huskReady = true;
        objective("chalice-husk");
        effect("chalice-husk-" + (ctx.state.locksOpened + 1));
    }
    function enterScene() {
        if (ctx.state.scene === "pits") {
            for (var lock = 1; lock <= ctx.state.locksOpened; lock++)
                effect("chalice-unlock-" + lock);
            if (ctx.state.gateComplete) {
                effect("chalice-pits-open");
                objective("chalice-hunt");
            } else if (ctx.state.huskReady) {
                // A new scene allocation gives an unspent key a fresh native
                // object, while earned locks remain open and cannot pay twice.
                offerHusk();
            } else if (ctx.state.openingComplete) {
                beginHiveWave();
            } else {
                ctx.state.phase = "opening-taken";
                ctx.state.clearedGroups = {};
                effect("chalice-introduction");
                objective("chalice-exit");
            }
            restoreMusic();
        } else if (ctx.state.gateComplete && ctx.state.scene === "wormway") {
            ctx.state.phase = "hunt";
            effect("chalice-wormway");
            objective("chalice-hunt");
        } else if (ctx.state.gateComplete && ctx.state.scene === "wisdom") {
            ctx.state.phase = "hunt";
            // Both reviewed recordings place this exchange on the approach
            // from the Circle of Bones to the Hall of Wisdom. The admitted
            // scene is a reconstructed anchor, not an original F5 timestamp.
            if (ctx.state.presentationHuntPending === true) {
                ctx.state.presentationHuntPending = false;
                presentDirector("hunt");
            }
            effect("chalice-wisdom");
            objective("chalice-shrine");
        } else if (ctx.state.gateComplete && ctx.state.scene === "shrine") {
            // A skipped approach must not become historical speech on a
            // later return through Wisdom.
            ctx.state.presentationHuntPending = false;
            // Leaving a live boss scene forfeits that attempt, not the earned
            // opening gate. Its new actor never borrows old death witnesses.
            ctx.state.phase = "outer-blight";
            ctx.state.malokPhase = 0;
            ctx.state.blightCycle = 0;
            ctx.state.blightRefreshPending = false;
            delete ctx.state.blightRefreshFrom;
            ctx.state.clearedGroups = {};
            ctx.state.clearedBlights = {};
            present("shrine");
            effect("chalice-shrine-approach");
            objective("chalice-blight");
        }
    }
    function completeMalok() {
        if (ctx.state.completed || ctx.state.scene !== "shrine" || ctx.state.phase !== "malok" ||
            !ctx.state.gateComplete || !common.actorDead(ctx.state, "malok")) return;
        ctx.state.completed = true;
        cancelBlightRefresh();
        ctx.state.phase = "mission_complete";
        // The short authored final row is an inferred earned ending, not a
        // server timer or a second speech sequence. Same descriptor retains
        // the native music handle while its Switch changes.
        ctx.state.musicEndingEarned = true;
        music(32);
        effect("chalice-finished");
        ctx.emit("strike.quest.credit", {id:"chalice.complete"});
        present("complete");
        ctx.emit("activity.complete", {id:"blighted-chalice"});
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.locksOpened = 0;
        ctx.state.openingComplete = false;
        ctx.state.gateComplete = false;
        ctx.state.huskReady = false;
        ctx.state.clearedGroups = {};
        ctx.state.clearedBlights = {};
        ctx.state.blightRefreshPending = false;
        ctx.state.presentationHuntPending = false;
        ctx.state.presentationBlightWarningPending = false;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "arrival";
        objective("chalice-exit");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch || event.id === ctx.state.scene) return;
        cancelBlightRefresh();
        // Only an admitted scene departure closes music. Observation resets
        // and temporary reconnect state do not travel through this path.
        music(0);
        common.enterScene(ctx.state, event.id);
        enterScene();
        common.refreshCarryAuthorization(ctx);
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "pits" ||
            event.name !== "malok-introduction" || ctx.state.introRetreated) return;
        ctx.state.introRetreated = true;
        effect("chalice-introduction-retreat");
    });
    ctx.on("strike.squad", function(event) {
        var groups = requiredGroups();
        if (groups.indexOf(event.name) < 0) {
            if (typeof event.name === "string" && event.name.indexOf("optional:") === 0)
                common.observeSquad(ctx, event);
            return;
        }
        if (!common.observeSquad(ctx, event)) return;
        ctx.state.clearedGroups[event.name] = true;
        if (!groups.every(function(name) { return ctx.state.clearedGroups[name]; })) return;
        if (ctx.state.phase === "opening-taken") {
            ctx.state.openingComplete = true;
            ctx.state.introRetreated = true;
            effect("chalice-introduction-retreat");
            beginHiveWave();
        } else if (ctx.state.phase === "hive-wave") offerHusk();
        else {
            ctx.state.phase = "malok";
            ctx.state.malokPhase = 0;
            ctx.state.blightCycle = 0;
            effect("chalice-malok");
            objective("chalice-malok");
            music(8);
        }
    });
    ctx.on("strike.object", function(event) {
        if (/^husk-[123]$/.test(event.name)) {
            common.observeCarry(ctx, event);
            return;
        }
        if (typeof event.name === "string" && event.name.indexOf("husk-lock-") === 0 &&
            (ctx.state.scene !== "pits" || ctx.state.phase !== "husk-deposit" || !ctx.state.huskReady ||
                event.name !== "husk-lock-" + (ctx.state.locksOpened + 1))) return;
        var object = common.observeObject(ctx.state, event);
        if (object === null) return;
        if (ctx.state.scene === "pits" && ctx.state.phase === "husk-deposit" && ctx.state.huskReady &&
            event.name === "husk-lock-" + (ctx.state.locksOpened + 1) && object.interactionAccepted) {
            ctx.state.huskReady = false;
            ctx.state.locksOpened++;
            effect("chalice-unlock-" + ctx.state.locksOpened);
            if (ctx.state.locksOpened === 3) {
                ctx.state.gateComplete = true;
                if (directorPresentation) {
                    // Old gate-complete snapshots have neither pending
                    // intent. Only a newly earned deposit arms these cues.
                    ctx.state.presentationHuntPending = true;
                    ctx.state.presentationBlightWarningPending = true;
                }
                ctx.state.phase = "hunt";
                music(0);
                effect("chalice-pits-open");
                objective("chalice-hunt");
            } else beginHiveWave();
        } else if (ctx.state.scene === "shrine" && ctx.state.phase === "outer-blight" &&
            event.name === "entrance-blight" && object.boundDead) {
            ctx.state.phase = "acolytes";
            ctx.state.clearedGroups = {};
            // The warning accompanies entry to the final acolyte room after
            // the blight gate. Require the earned bound-dead transition;
            // streaming absence cannot start the speech or open the door.
            if (ctx.state.presentationBlightWarningPending === true) {
                ctx.state.presentationBlightWarningPending = false;
                presentDirector("blight-warning");
            }
            effect("chalice-shrine-clear");
            effect("chalice-acolytes");
            objective("chalice-acolytes");
        } else if (ctx.state.scene === "shrine" && object.boundDead &&
            ["outer-blight", "acolytes", "malok"].indexOf(ctx.state.phase) >= 0 &&
            (passageBlights.indexOf(event.name) >= 0 || ctx.state.phase === "malok" &&
                ["left", "center", "right"].some(function(side) { return event.name === "blight-" + side; })) &&
            !ctx.state.clearedBlights[event.name]) {
            ctx.state.clearedBlights[event.name] = true;
            effect("chalice-" + event.name + "-clear");
        }
    });
    ctx.on("strike.actor", function(event) {
        if (ctx.state.phase !== "malok" || event.name !== "malok") return;
        var vitality = common.observeActor(ctx.state, event);
        completeMalok();
        if (ctx.state.completed || vitality === null || vitality <= 0) return;
        // Retail changes from Boomer to napalm at 75%, then Axion Darts at
        // 25%. With four-bit vitality, wait for the first observation known
        // to be below each threshold rather than switching prematurely.
        [11, 3].forEach(function(threshold, index) {
            if (vitality <= threshold && ctx.state.malokPhase <= index) {
                ctx.state.malokPhase = index + 1;
                effect("chalice-malok-phase-" + (index + 1));
                // Source-backed late passage; the existing final-quarter
                // attack gate is the reconstructed anchor, not a row ordinal.
                if (index === 1) music(16);
            }
        });
        // Blights and attendants return per reconstructed 10% health lost, independently of
        // the attack stages. Coalescing a large hit into one refresh avoids
        // spawning obsolete intermediate cohorts. Healing and duplicate
        // observations never reset the high-water mark.
        var cycle = Math.floor((15 - vitality) * 2 / 3);
        if (cycle > ctx.state.blightCycle) {
            if (!ctx.state.blightRefreshPending) ctx.state.blightRefreshFrom = ctx.state.blightCycle;
            ctx.state.blightCycle = cycle;
            ctx.state.blightRefreshPending = true;
        }
    });
    ctx.on("strike.chalice.sense-complete", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "shrine" ||
            ctx.state.phase !== "malok" || !ctx.state.blightRefreshPending) return;
        // All getters in one C06 belong to the authority copied before its
        // dispatch. Settle their clears before creating replacement sources.
        ctx.state.clearedBlights = {};
        ctx.state.blightRefreshPending = false;
        delete ctx.state.blightRefreshFrom;
        effect("chalice-blights-refresh");
    });
    ctx.on("strike.carry.batch-complete", function(event) {
        var required = ctx.state.scene === "pits" && ctx.state.phase === "husk-deposit" &&
            ctx.state.huskReady && !ctx.state.gateComplete && ctx.state.locksOpened < 3 ?
            "husk-" + (ctx.state.locksOpened + 1) : "";
        common.recoverRequiredCarry(ctx, event, required);
    });
    ctx.on("strike.actor.killed", function(event) {
        if (ctx.state.phase !== "malok" || event.name !== "malok") return;
        common.observeKill(ctx.state, event);
        completeMalok();
    });
    ctx.on("strike.observation.restarted", function() {
        cancelBlightRefresh();
        common.restartObservations(ctx.state);
        common.refreshCarryAuthorization(ctx);
        restoreMusic();
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (ctx.state.completed || !ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        music(0);
        cancelBlightRefresh();
        common.retry(ctx.state);
        common.refreshCarryAuthorization(ctx);
        ctx.state.huskReady = false;
        enterScene();
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (MissionCommon.isCheckpointWipe(event) &&
            (["opening-taken", "hive-wave", "husk-deposit", "outer-blight", "acolytes", "malok"].indexOf(ctx.state.phase) >= 0 ||
                event.checkpointWipe === true && ctx.state.gateComplete && ctx.state.phase === "hunt" &&
                    (MissionCommon.checkpointScene(ctx.state, event) === "pits" || MissionCommon.checkpointScene(ctx.state, event) === "wormway" || MissionCommon.checkpointScene(ctx.state, event) === "wisdom"))) {
            MissionCommon.interruptCheckpoint(ctx.state, event);
            if (ctx.state.interrupted) music(0);
            if (event.checkpointWipe !== true) common.refreshCarryAuthorization(ctx);
        }
    });
    ctx.on("player.respawned", function(event) {
        if (event.checkpointCancelled === true) {
            if (event.scene === MissionCommon.checkpointScene(ctx.state) && event.epoch === ctx.state.sceneEpoch) {
                MissionCommon.finishCheckpointCancellation(ctx.state, event);
                ctx.state.interrupted = false;
                restoreMusic();
            }
            return;
        }
        if (event.scene === MissionCommon.checkpointScene(ctx.state) && event.epoch === ctx.state.sceneEpoch && ctx.state.interrupted) {
            MissionCommon.finishCheckpointCancellation(ctx.state, event);
            ctx.state.interrupted = false;
            cancelBlightRefresh();
            common.restartObservations(ctx.state);
            common.refreshCarryAuthorization(ctx);
            restoreMusic();
        }
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        music(0);
        ctx.emit("activity.results", {id:"blighted-chalice"});
    });
})
