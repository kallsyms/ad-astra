(function(ctx, options) {
    function present(id) { if (!options.sleeperQuest) MissionCommon.presentation(ctx, id); }
    function refreshMusic() { if (!options.sleeperQuest) ctx.emit("encounter.activate", {id:"music-state"}); }
    options = options || {};
    var common = AuthoredStrikeCommon;
    // Reconstructed occupied maximum budget, independent of native capture.
    // Retail does not qualify its initial duration or all-player exit pauses.
    var downloadMilliseconds = FallenSaberDownloadDurationMillis;
    var bunkerGroups = ["sq_mind_a_fodder", "sq_mind_a_fallen", "sq_mind_a_fallen_1", "sq_mind_a_fallen_anchor"];
    var guards = ["sq_intro_servitor_1", "sq_intro_servitor_2"];

    function objective(phase, name) {
        ctx.state.phase = phase;
        common.refreshCarryAuthorization(ctx);
        ctx.emit("objective.activate", {id:name});
    }
    function pauseDownload() {
        ctx.state.warsatOccupied = false;
        delete ctx.state.downloadSample;
        delete ctx.state.downloadDeadline;
        delete ctx.state.pendingWarsatOccupancy;
    }
    function prepareWarsat() {
        var revision = ctx.state.warsatRevision || 0;
        if (!Number.isInteger(revision) || revision < 0 || revision >= 1073741823)
            throw new Error("Warsat capture reset revision exhausted");
        ctx.state.downloadMilliseconds = 0;
        ctx.state.warsatWave = 0;
        ctx.state.warsatRevision = revision + 1;
        delete ctx.state.objects.warsat_ghost;
        delete ctx.state.warsatStartedAt;
        pauseDownload();
        objective("warsat_await_ghost", "warsat_deploy");
    }
    function beginWarsat(now) {
        if (!options.sleeperQuest) ctx.state.musicIntroActive = false;
        if (!Number.isFinite(now)) return;
        var pending = ctx.state.pendingWarsatOccupancy;
        delete ctx.state.pendingWarsatOccupancy;
        ctx.state.warsatWave = 1;
        ctx.state.phase = "warsat";
        ctx.state.warsatStartedAt = now;
        // The ring can report once before deployment and then remain unchanged.
        // Retain that fact, but start its occupied interval only at the ACK.
        if (pending && pending.count > 0 && Number.isFinite(now) &&
            pending.atUnixMilli <= now && pending.epoch === ctx.state.sceneEpoch &&
            pending.observationEpoch === ctx.state.observationEpoch &&
            pending.revision === ctx.state.warsatRevision) {
            ctx.state.warsatOccupied = true;
            ctx.state.downloadSample = now;
            ctx.state.downloadDeadline = now + 1000;
        }
        objective("warsat", "warsat");
        ctx.emit("encounter.activate", {id:"warsat_wave_1"});
    }
    function prepareShoreScan() {
        var revision = ctx.state.shoreScanRevision === undefined ? 0 : ctx.state.shoreScanRevision;
        if (!Number.isInteger(revision) || revision < 0 || revision >= 2147483647)
            throw new Error("shore Ghost restart revision exhausted");
        ctx.state.shoreScanRevision = revision + 1;
        delete ctx.state.shoreScanSequence;
        delete ctx.state.shoreScanProgress;
        objective("shore_scan", "shore_scan");
    }
    function restoreCompletedWarsat() {
        pauseDownload();
        ctx.emit("objective.complete", {id:"warsat"});
        if (ctx.state.shoreScanComplete) {
            ctx.emit("objective.complete", {id:"shore_scan"});
            objective("reach_bunker", "reach_bunker");
        } else prepareShoreScan();
    }
    function restoreCompletedBunker() {
        // The fresh constructor closes both earned exits and disables the
        // coolant/carry. Restore completion effects without another pickup.
        ctx.emit("objective.complete", {id:"coolant"});
        ctx.emit("objective.complete", {id:"carry"});
        objective("reach_arena", "arena");
    }
    function advanceDownload(now, publish) {
        if (!Number.isFinite(now) || !ctx.state.warsatOccupied || ctx.state.phase !== "warsat") return;
        if (Number.isFinite(ctx.state.downloadSample)) {
            ctx.state.downloadMilliseconds = Math.min(downloadMilliseconds,
                ctx.state.downloadMilliseconds + Math.max(0, now - ctx.state.downloadSample));
        }
        ctx.state.downloadSample = now;
        ctx.state.downloadDeadline = now + 1000;
        if (ctx.state.downloadMilliseconds === downloadMilliseconds) {
            // Expiry is never capture success. Until the authored failure
            // sequence is reconstructed, retire this defense and permit a
            // fresh ordinary Ghost attempt with a new native reset revision.
            ctx.emit("encounter.activate", {id:"warsat_retry"});
            prepareWarsat();
            // The current positive monitor witness remains valid when the
            // receiver retries in this same scene/observation lifetime. Native
            // monitors need not resend an unchanged count before the next ACK.
            ctx.state.pendingWarsatOccupancy = {count:1, atUnixMilli:now,
                epoch:ctx.state.sceneEpoch, observationEpoch:ctx.state.observationEpoch,
                revision:ctx.state.warsatRevision};
            return;
        }
        if (publish !== false) ctx.emit("objective.activate", {id:"warsat"});
    }
    function observeWarsatCapture(event, object) {
        var capture = event.capture;
        if (ctx.state.phase !== "warsat" || !object.hasLiveEntity || !capture ||
            !Number.isFinite(event.atUnixMilli) || event.atUnixMilli < ctx.state.warsatStartedAt ||
            typeof event.resourceJoin !== "string" || !/^[0-9a-f]{16}$/.test(event.resourceJoin) ||
            capture.revision !== ctx.state.warsatRevision ||
            capture.resetRevision !== 2 * ctx.state.warsatRevision + 1 ||
            capture.holdReset !== false || capture.ownerResetRevision !== 0 ||
            !Number.isInteger(capture.playerTeam) || capture.playerTeam < 0 || capture.playerTeam >= 32 ||
            !Number.isInteger(capture.ownerTeam) || capture.ownerTeam < -3 || capture.ownerTeam > 60) return;
        var scope = event.resourceJoin + "/" + capture.revision + "/" + capture.resetRevision + "/" + capture.playerTeam;
        if (object.captureScope !== scope) {
            object.captureScope = scope;
            object.captureBaseline = false;
        }
        // The native terminal resets its fraction to zero while transferring
        // ownership. Require a prior nonlocal owner in this exact lifetime;
        // an endpoint fraction or an already-local first report is insufficient.
        if (capture.ownerTeam !== capture.playerTeam) object.captureBaseline = true;
        else if (object.captureBaseline) {
            advanceDownload(event.atUnixMilli, false);
            if (ctx.state.phase !== "warsat") return;
            ctx.state.warsatComplete = true;
            ctx.state.warsatCaptureTerminal = {atUnixMilli:event.atUnixMilli,
                generation:event.authorityGeneration, sequence:event.sequence,
                revision:capture.revision, resourceJoin:event.resourceJoin};
            restoreCompletedWarsat();
            return;
        }
        // Preserve the finite reconstructed three-wave schedule, with native
        // capture progress supplying its two thresholds independently of time.
        if (Number.isFinite(capture.fractionLowerBound) && capture.fractionLowerBound >= 0 &&
            capture.fractionLowerBound <= 1) {
            while (ctx.state.warsatWave < 3 && capture.fractionLowerBound >= ctx.state.warsatWave / 3) {
                ctx.state.warsatWave++;
                ctx.emit("encounter.activate", {id:"warsat_wave_" + ctx.state.warsatWave});
            }
        }
    }
    function beginBunker() {
        ctx.state.bunkerCleared = {};
        ctx.state.arcHallStarted = false;
        ctx.state.arcHallCleared = {};
        objective("bunker_defense", "bunker");
        ctx.emit("encounter.activate", {id:"bunker_defense"});
    }
    function completeCoolant() {
        ctx.emit("objective.complete", {id:"coolant"});
        objective("carry", "carry");
    }
    function beginArena() {
        ctx.state.guardsCleared = {};
        ctx.state.bossPhase = 0;
        objective("arena_guards", "arena");
        ctx.emit("encounter.activate", {id:"arena_guards"});
    }
    function finishBoss() {
        if (ctx.state.phase !== "boss" || !common.actorDead(ctx.state, "saber")) return;
        ctx.state.completed = true;
        if (!options.sleeperQuest) ctx.state.musicVictoryEarned = true;
        ctx.state.phase = "mission_complete";
        common.refreshCarryAuthorization(ctx);
        ctx.emit("objective.complete", {id:"saber"});
        ctx.emit("strike.quest.credit", {id:"saber.complete"});
        if (options.sleeperQuest) ctx.emit("strike.quest.credit", {id:"saber.sleeper"});
        present("complete");
        ctx.emit("activity.complete", {id:"fallen-saber"});
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        if (!options.sleeperQuest) {
            ctx.state.musicIntroStarted = false;
            ctx.state.musicIntroActive = false;
            ctx.state.musicVictoryEarned = false;
        }
        ctx.state.warsatComplete = false;
        ctx.state.bunkerComplete = false;
        ctx.state.shoreScanComplete = false;
        ctx.state.arcHallStarted = false;
        ctx.state.arcHallCleared = {};
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase === "loading") {
            ctx.state.presentationArrivalPending = true;
            objective("reach_warsat", "approach");
        }
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || ctx.state.interrupted || event.id === ctx.state.scene ||
            event.epoch !== ctx.state.sceneEpoch || event.observationEpoch !== ctx.state.observationEpoch ||
            event.id === "bunker" && !ctx.state.shoreScanComplete) return;
        pauseDownload();
        delete ctx.state.warsatSequence;
        delete ctx.state.shoreScanSequence;
        // The finite intro belongs to this fresh admission, not ordinary
        // reentry or a legacy already-arrived snapshot. Committed departure
        // retires it; observer replacement alone does not.
        if (!options.sleeperQuest && ctx.state.musicIntroActive &&
            event.id !== ctx.state.musicIntroScene && event.id !== "warsat") ctx.state.musicIntroActive = false;
        common.enterScene(ctx.state, event.id);
        if (event.id === "warsat" && ctx.state.phase === "reach_warsat") prepareWarsat();
        else if (event.id === "warsat" && !ctx.state.warsatComplete &&
            (ctx.state.phase === "warsat" || ctx.state.phase === "warsat_await_ghost")) prepareWarsat();
        else if (event.id === "warsat" && ctx.state.warsatComplete &&
            (ctx.state.phase === "shore_scan" || ctx.state.phase === "reach_bunker")) restoreCompletedWarsat();
        else if (event.id === "bunker" && ctx.state.phase === "reach_bunker") beginBunker();
        else if (event.id === "bunker" && ctx.state.bunkerComplete && ctx.state.phase === "reach_arena") restoreCompletedBunker();
        else if (event.id === "bunker" && ctx.state.phase === "carry") {
            objective("carry", "carry");
            if (ctx.state.arcHallStarted) ctx.emit("encounter.activate", {id:"arc_hall"});
        }
        else if (event.id === "arena" && ctx.state.phase === "reach_arena") beginArena();
        refreshMusic();
        if (ctx.state.presentationArrivalPending) {
            if (!options.sleeperQuest && !ctx.state.musicIntroStarted &&
                (ctx.state.phase === "reach_warsat" || ctx.state.phase === "warsat_await_ghost")) {
                ctx.state.musicIntroStarted = true;
                ctx.state.musicIntroActive = true;
                ctx.state.musicIntroScene = event.id;
            }
            present("arrival");
            delete ctx.state.presentationArrivalPending;
        }
    });
    ctx.on("strike.monitor", function(event) {
        if (!common.accept(ctx.state, event) || event.name !== "warsat_ring" ||
            (ctx.state.phase !== "warsat" && ctx.state.phase !== "warsat_await_ghost") ||
            !Number.isInteger(event.count) || event.count < 0 || !Number.isFinite(event.atUnixMilli) ||
            !Number.isInteger(event.sequence) || event.sequence <= 0 ||
            !MissionCommon.newerSequence({sequence:ctx.state.warsatSequence}, event.sequence)) return;
        ctx.state.warsatSequence = event.sequence;
        if (ctx.state.phase === "warsat_await_ghost") {
            ctx.state.pendingWarsatOccupancy = {count:event.count, atUnixMilli:event.atUnixMilli,
                epoch:event.epoch, observationEpoch:event.observationEpoch,
                revision:ctx.state.warsatRevision};
            return;
        }
        // Accrue only the interval whose previous occupancy was known. The
        // new sample then pauses or resumes subsequent download intervals.
        advanceDownload(event.atUnixMilli, false);
        if (ctx.state.phase !== "warsat") return;
        ctx.state.warsatOccupied = event.count > 0;
        if (ctx.state.warsatOccupied) {
            ctx.state.downloadSample = event.atUnixMilli;
            ctx.state.downloadDeadline = event.atUnixMilli + 1000;
        } else pauseDownload();
        ctx.emit("objective.activate", {id:"warsat"});
    });
    ctx.on("strike.download.elapsed", function(event) {
        if (!common.accept(ctx.state, event) || event.deadline !== ctx.state.downloadDeadline ||
            event.atUnixMilli < event.deadline) return;
        advanceDownload(event.atUnixMilli);
    });
    ctx.on("strike.ghost-link", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.phase !== "shore_scan" ||
            event.name !== "shore_ghost" || !Number.isInteger(event.sequence) || event.sequence <= 0 ||
            !Number.isInteger(event.authorityRevision) || event.authorityRevision <= 0 ||
            event.authorityRevision !== ctx.state.shoreScanRevision ||
            event.restartRevision !== event.authorityRevision ||
            typeof event.scanning !== "boolean" || !Number.isFinite(event.normalizedProgress) ||
            event.normalizedProgress < 0 ||
            !MissionCommon.newerSequence({sequence:ctx.state.shoreScanSequence}, event.sequence)) return;
        ctx.state.shoreScanSequence = event.sequence;
        ctx.state.shoreScanProgress = event.normalizedProgress;
        // Native completion clears Scanning and can overshoot the duration.
        // The getter's acknowledged revision and progress prove this scan;
        // the scanning Boolean alone does not prove completion or opening.
        if (event.normalizedProgress >= 1) {
            ctx.state.shoreScanComplete = true;
            ctx.emit("objective.complete", {id:"shore_scan"});
            present("warsat-access");
            objective("reach_bunker", "reach_bunker");
        }
    });
    ctx.on("strike.squad", function(event) {
        var arcHall = event.name === "sq_mind_a_arc_hall" || event.name === "sq_mind_a_arc_hall_3";
        if (arcHall && (ctx.state.phase !== "carry" || !ctx.state.arcHallStarted)) return;
        if (!common.observeSquad(ctx, event)) return;
        if (arcHall) {
            if (!ctx.state.arcHallCleared) ctx.state.arcHallCleared = {};
            ctx.state.arcHallCleared[event.name] = true;
        }
        if (ctx.state.phase === "bunker_defense" && bunkerGroups.indexOf(event.name) >= 0) {
            ctx.state.bunkerCleared[event.name] = true;
            if (bunkerGroups.every(function(name) { return ctx.state.bunkerCleared[name]; })) {
                ctx.emit("objective.complete", {id:"bunker"});
                objective("coolant", "coolant");
            }
        } else if (ctx.state.phase === "arena_guards" && guards.indexOf(event.name) >= 0) {
            ctx.state.guardsCleared[event.name] = true;
            if (guards.every(function(name) { return ctx.state.guardsCleared[name]; })) {
                objective("boss", "saber");
                ctx.emit("encounter.activate", {id:"saber"});
                present("boss-intro");
            }
        }
    });
    ctx.on("strike.object", function(event) {
        if (event.name === "seraph_carry") {
            var carry = common.observeCarry(ctx, event);
            // The original TTK guide places the Exploders after pickup.
            // A fresh, current bound-parent report must identify an admitted
            // fireteam player; proximity, a live loose charge and stale parent
            // state cannot start the finite cohort.
            if (carry && ctx.state.scene === "bunker" && ctx.state.phase === "carry" &&
                !ctx.state.arcHallStarted && carry.hasLiveEntity && event.hasParent === true &&
                carry.parentPlayerSensor && carry.parentCharacterKey !== "0000000000000000") {
                ctx.state.arcHallStarted = true;
                ctx.emit("encounter.activate", {id:"arc_hall"});
            }
            return;
        }
        var object = common.observeObject(ctx.state, event);
        if (!object) return;
        if (event.name === "warsat_ghost" && ctx.state.phase === "warsat_await_ghost" &&
            object.interactionAccepted && object.authorityInteractionRevision === ctx.state.warsatRevision) {
            beginWarsat(event.atUnixMilli);
        } else if (event.name === "coolant" && ctx.state.phase === "coolant" && object.boundDead) {
            completeCoolant();
        } else if (event.name === "deposit" && ctx.state.phase === "carry" && object.interactionAccepted) {
            ctx.state.bunkerComplete = true;
            ctx.emit("objective.complete", {id:"carry"});
            objective("reach_arena", "arena");
        }
        if (event.name === "warsat_ghost") observeWarsatCapture(event, object);
    });
    ctx.on("strike.object.destroyed", function(event) {
        if (event.name !== "coolant" || ctx.state.phase !== "coolant") return;
        if (common.observeObjectDestruction(ctx.state, event)) completeCoolant();
    });
    ctx.on("strike.carry.batch-complete", function(event) {
        var required = ctx.state.phase === "carry" ? "seraph_carry" : "";
        common.recoverRequiredCarry(ctx, event, required);
    });
    ctx.on("strike.actor", function(event) {
        var vitality = common.observeActor(ctx.state, event);
        if (event.name !== "saber" || ctx.state.phase !== "boss") return;
        finishBoss();
        if (ctx.state.completed || vitality === null || vitality <= 0) return;
        // D1 has three weapon modes. Do not import the D2 remake's mandatory
        // immunity/add-clear gates. Native damage and AI remain authoritative.
        var phase = vitality <= 5 ? 2 : vitality <= 10 ? 1 : 0;
        while (ctx.state.bossPhase < phase) {
            ctx.state.bossPhase++;
            ctx.emit("encounter.activate", {id:"boss_phase_" + ctx.state.bossPhase});
        }
    });
    ctx.on("strike.actor.killed", function(event) {
        if (event.name !== "saber" || ctx.state.phase !== "boss") return;
        common.observeKill(ctx.state, event);
        finishBoss();
    });
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
        common.refreshCarryAuthorization(ctx);
        pauseDownload();
        delete ctx.state.warsatSequence;
        delete ctx.state.shoreScanSequence;
        if (ctx.state.phase === "warsat") ctx.emit("objective.activate", {id:"warsat"});
        if (ctx.state.phase === "shore_scan" && !ctx.state.interrupted) prepareShoreScan();
        refreshMusic();
    });
    ctx.on("combat.report", function(event) {
        var wasInterrupted = ctx.state.interrupted;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (MissionCommon.isCheckpointWipe(event) && !ctx.state.completed) {
            MissionCommon.interruptCheckpoint(ctx.state, event);
            if (event.checkpointWipe !== true) {
                common.refreshCarryAuthorization(ctx);
                pauseDownload();
                if (ctx.state.phase === "warsat") ctx.emit("objective.activate", {id:"warsat"});
            }
        }
        if (!wasInterrupted && ctx.state.interrupted) {
            if (!options.sleeperQuest) ctx.state.musicIntroActive = false;
            refreshMusic();
        }
    });
    ctx.on("player.respawned", function(event) {
        if (event.checkpointCancelled === true) {
            if (event.scene === MissionCommon.checkpointScene(ctx.state) && event.epoch === ctx.state.sceneEpoch) {
                MissionCommon.finishCheckpointCancellation(ctx.state, event);
                ctx.state.interrupted = false;
                refreshMusic();
            }
            return;
        }
        if (ctx.state.interrupted && event.scene === MissionCommon.checkpointScene(ctx.state) && event.epoch === ctx.state.sceneEpoch) {
            MissionCommon.finishCheckpointCancellation(ctx.state, event);
            ctx.state.interrupted = false;
            common.restartObservations(ctx.state);
            common.refreshCarryAuthorization(ctx);
            pauseDownload();
            delete ctx.state.warsatSequence;
            delete ctx.state.shoreScanSequence;
            if (ctx.state.phase === "warsat") ctx.emit("objective.activate", {id:"warsat"});
            refreshMusic();
        }
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
        common.refreshCarryAuthorization(ctx);
        ctx.state.sceneEpoch = event.epoch;
        delete ctx.state.warsatSequence;
        if (event.scene === "warsat") {
            if (ctx.state.warsatComplete) restoreCompletedWarsat();
            else prepareWarsat();
        } else if (event.scene === "bunker") {
            if (ctx.state.bunkerComplete) restoreCompletedBunker();
            else beginBunker();
        }
        else if (event.scene === "arena") beginArena();
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (ctx.state.phase !== "mission_complete") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"fallen-saber"});
    });
})
