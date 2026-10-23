(function(ctx) {
    // The guide supplies ordered Ghost access, two repairs and extraction.
    // Installed cohorts/candidates are exact; finite demand and grouping below
    // reconstruct the ordinary mission without a guessed progress timer.
    var hallGroups = ["sq_downstairs_shanks", "sq_downstairs01", "sq_downstairs02", "sq_back_mc", "sq_anchor_vault01", "sq_anchor_vault02", "sq_upper_sniper"];
    var defenseGroups = [
        ["sq_wave0_f1", "sq_wave0_f2", "sq_wave1_f1", "sq_wave1_f2", "sq_wave1_f3", "sq_wave1_f4"],
        ["sq_wave2_f1", "sq_wave2_f2", "sq_wave2_f3", "sq_wave2_f4", "sq_int1_f1", "sq_int1_f2", "sq_int1_f3", "sq_int1_f4", "sq_int1_f5"],
        ["sq_wave3_f1", "sq_wave3_f2", "sq_wave3_f3", "sq_wave3_f4", "sq_wave3_f5", "sq_int2_f1", "sq_int2_f2", "sq_int2_f3", "sq_int2_f4", "sq_int2_f6"],
        ["sq_wave4_f1", "sq_wave4_f2", "sq_wave4_f3", "sq_wave4_f4", "sq_wave4_f5", "sq_wave4_f6"]
    ];
    var defenseActors = [[], [], ["vault-vandal-1", "vault-vandal-2"], ["vault-servitor"]];
    var interruptionGroups = [
        ["sq_int1_f1", "sq_int1_f2", "sq_int1_f3", "sq_int1_f4", "sq_int1_f5"],
        ["sq_int2_f1", "sq_int2_f2", "sq_int2_f3", "sq_int2_f4", "sq_int2_f6"]
    ];
    function effect(id) { ctx.emit("encounter.activate", {id: id}); }
    function objective(id) { ctx.emit("objective.activate", {id: id}); }
    function cohort(id, resume, restart) {
        effect(restart ? "restart/" + id : resume ? "resume/" + id : id);
        var actors = id === "hall" ? ["hall-captain"] : id === "defense-4" ? ["vault-servitor"] :
            id === "defense-3" || id === "repair-2" ? defenseActors[2] : [];
        actors.forEach(function(name) {
            if (!ctx.state.actorRecoveryPending || !ctx.state.actorRecoveryPending[name]) return;
            if (!restart && !ctx.state.clearedActors[name]) effect("recover-actor/" + name);
            // The emitted command owns publication and frozen retries. A cold
            // checkpoint restart already renews the actor with its cohort.
            delete ctx.state.actorRecoveryPending[name];
        });
    }
    function rememberRetiredRequiredActors() {
        if (ctx.state.completed) return;
        var actors = ctx.state.scene === "hall" && ctx.state.phase === "clear-hall" ? ["hall-captain"] :
            ctx.state.scene === "vault" && ctx.state.phase === "defend" ? defenseActors[ctx.state.defenseWave - 1] :
            ctx.state.scene === "vault" && ctx.state.phase === "repair-2" ? defenseActors[2] : [];
        actors.forEach(function(name) {
            var actor = ctx.state.actors[name];
            if (ctx.state.clearedActors[name] || !actor || !Number.isInteger(actor.generation) || actor.generation <= 0 ||
                actor.generation !== actor.authorityGeneration || actor.retired !== true || actor.bodyVitality !== 0) return;
            // No independent terminal means no earned death. Once observation
            // proof is discarded, only this unavailable life needs a refight.
            if (!ctx.state.actorRecoveryPending) ctx.state.actorRecoveryPending = {};
            ctx.state.actorRecoveryPending[name] = true;
        });
    }
    function updateMusic(restore) {
        if (!ctx.state.scene || ctx.state.phase === "loading" || ctx.state.interrupted) return;
        var mode = "stop";
        if (!ctx.state.completed) {
            if (ctx.state.scene === "hall") mode = "hall";
            else if (ctx.state.scene === "vault" && ctx.state.ghostDeployed && !ctx.state.defenseComplete) {
                mode = ctx.state.defenseWave === 4 ? "final" : "defense";
            } else if (ctx.state.musicIntroOwned === true) mode = "intro";
        }
        if (!restore && ctx.state.musicMode === mode) return;
        ctx.state.musicMode = mode;
        effect("music/" + mode);
    }
    function cleared(names, collection) {
        return names.every(function(name) { return collection[name] === true; });
    }
    function beginDefense(number, resume, restart) {
        ctx.state.phase = "defend";
        ctx.state.defenseWave = number;
        cohort("defense-" + number, resume, restart);
        objective(number >= 3 ? "clear-final" : "defend");
        updateMusic();
    }
    function finishCurrentCohort() {
        if (ctx.state.scene === "hall" && ctx.state.phase === "clear-hall") {
            if (!cleared(hallGroups, ctx.state.clearedGroups) || !ctx.state.clearedActors["hall-captain"]) return;
            ctx.state.hallCleared = true;
            ctx.state.phase = "access";
            ctx.state.presentationArchiveApproachEligible = true;
            effect("access");
            objective("access");
            effect("presentation_triggers");
        } else if (ctx.state.scene === "vault" && ctx.state.phase === "defend") {
            var wave = ctx.state.defenseWave;
            if (!cleared(defenseGroups[wave - 1], ctx.state.clearedGroups) ||
                !cleared(defenseActors[wave - 1], ctx.state.clearedActors)) return;
            ctx.state.clearedWaves[String(wave)] = true;
            if (wave === 1 || wave === 2) {
                ctx.state.phase = "repair-" + wave;
                AuthoredStrikeCommon.presentation(ctx, wave === 1 ? "seq_vn05_020_s070" : "seq_vn05_020_s100");
                effect(ctx.state.phase);
                objective(ctx.state.phase);
            } else if (wave === 3) beginDefense(4);
            else {
                ctx.state.defenseComplete = true;
                ctx.state.phase = "extract";
                updateMusic();
                AuthoredStrikeCommon.presentation(ctx, "seq_vn05_020_s127");
                effect("extract");
                objective("extract");
            }
        }
    }
    function restoreCurrentScene(restart) {
        if (ctx.state.phase === "loading") return;
        if (ctx.state.scene === "hall") {
            if (ctx.state.accessOpened) { ctx.state.phase = "reach-vault"; effect("vault"); objective("vault"); }
            else if (ctx.state.hallCleared) { ctx.state.phase = "access"; effect("access"); objective("access"); }
            else { ctx.state.phase = "clear-hall"; cohort("hall", !restart, restart); objective("clear-hall"); }
            if (ctx.state.phase === "clear-hall" && ctx.state.presentationHallEligible === true) {
                AuthoredStrikeCommon.presentation(ctx, "seq_vn05_010_s030");
                ctx.state.presentationHallEligible = false;
            }
        } else if (ctx.state.scene === "vault" && ctx.state.accessOpened) {
            if (!ctx.state.ghostDeployed) { ctx.state.phase = "core"; effect("core"); objective("core"); }
            else if (ctx.state.defenseComplete) { ctx.state.phase = "extract"; effect("extract"); objective("extract"); }
            else if (ctx.state.clearedWaves["1"] && !ctx.state.repairs[0]) { ctx.state.phase = "repair-1"; cohort("repair-1", !restart, restart); objective("repair-1"); }
            else if (ctx.state.clearedWaves["2"] && !ctx.state.repairs[1]) { ctx.state.phase = "repair-2"; cohort("repair-2", !restart, restart); objective("repair-2"); }
            else beginDefense(ctx.state.defenseWave || 1, !restart, restart);
        } else {
            // Travel does not allocate a distant encounter or expose its token.
            objective(ctx.state.accessOpened ? "vault" : "hall");
        }
        if (ctx.state.scene === "route-3" && ctx.state.presentationArrivalPending === true) {
            AuthoredStrikeCommon.presentation(ctx, "seq_vn05_010_s010");
            ctx.state.presentationArrivalPending = false;
            ctx.state.musicIntroOwned = true;
        }
        effect("presentation_triggers");
        updateMusic();
    }
    ctx.on("activity.created", function() {
        AuthoredStrikeCommon.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.clearedGroups = {};
        ctx.state.clearedActors = {};
        ctx.state.clearedWaves = {};
        ctx.state.hallCleared = false;
        ctx.state.accessOpened = false;
        ctx.state.ghostDeployed = false;
        ctx.state.repairs = [false, false];
        ctx.state.defenseWave = 0;
        ctx.state.defenseComplete = false;
        ctx.state.musicMode = "stop";
        ctx.state.musicIntroOwned = false;
        ctx.state.presentationArrivalPending = true;
        ctx.state.presentationHallEligible = true;
        ctx.state.presentationArchiveApproachEligible = false;
        ctx.state.presentationVaultArrivalEligible = false;
        ctx.state.presentationGreetingEligible = false;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "reach-hall";
        objective("hall");
        if (ctx.state.scene) restoreCurrentScene();
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch || event.observationEpoch !== ctx.state.observationEpoch) return;
        if (event.id === ctx.state.scene && !ctx.state.needsRestore) return;
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else {
            rememberRetiredRequiredActors();
            AuthoredStrikeCommon.enterScene(ctx.state, event.id);
        }
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        if (ctx.state.scene === "hall" || ctx.state.scene === "vault") ctx.state.musicIntroOwned = false;
        restoreCurrentScene();
    });
    ctx.on("strike.trigger", function(event) {
        if (!AuthoredStrikeCommon.accept(ctx.state, event)) return;
        if (ctx.state.scene === "hall" && ctx.state.phase === "access" &&
            ctx.state.presentationArchiveApproachEligible === true && event.name === "archive-approach") {
            AuthoredStrikeCommon.presentation(ctx, "seq_vn05_010_s060");
            ctx.state.presentationArchiveApproachEligible = false;
        } else if (ctx.state.presentationVaultArrivalEligible === true && event.name === "vault-threshold" &&
            ((ctx.state.scene === "hall" && ctx.state.phase === "reach-vault") ||
             (ctx.state.scene === "vault" && ctx.state.phase === "core"))) {
            AuthoredStrikeCommon.presentation(ctx, "seq_vn05_020_s010");
            ctx.state.presentationVaultArrivalEligible = false;
        } else if (ctx.state.scene === "vault" && ctx.state.phase === "core" &&
            ctx.state.presentationGreetingEligible === true && event.name === "vault-greeting") {
            AuthoredStrikeCommon.presentation(ctx, "seq_vn05_020_s020");
            ctx.state.presentationGreetingEligible = false;
        } else return;
        effect("presentation_triggers");
    });
    ctx.on("strike.squad", function(event) {
        var expected = ctx.state.scene === "hall" && ctx.state.phase === "clear-hall" ? hallGroups :
            ctx.state.scene === "vault" && ctx.state.phase === "defend" ? defenseGroups[ctx.state.defenseWave - 1] :
            ctx.state.scene === "vault" && ctx.state.phase === "repair-1" ? interruptionGroups[0] :
            ctx.state.scene === "vault" && ctx.state.phase === "repair-2" ? interruptionGroups[1] : [];
        if (expected.indexOf(event.name) < 0 || !AuthoredStrikeCommon.observeSquad(ctx, event)) return;
        ctx.state.clearedGroups[event.name] = true;
        finishCurrentCohort();
    });
    function acceptActor(event, killed) {
        var expected = ctx.state.scene === "hall" && ctx.state.phase === "clear-hall" ? ["hall-captain"] :
            ctx.state.scene === "vault" && ctx.state.phase === "defend" ? defenseActors[ctx.state.defenseWave - 1] :
            ctx.state.scene === "vault" && ctx.state.phase === "repair-2" ? defenseActors[2] : [];
        if (expected.indexOf(event.name) < 0 || !AuthoredStrikeCommon.accept(ctx.state, event)) return;
        if (killed) AuthoredStrikeCommon.observeKill(ctx.state, event);
        else AuthoredStrikeCommon.observeActor(ctx.state, event);
        if (AuthoredStrikeCommon.actorDead(ctx.state, event.name)) {
            ctx.state.clearedActors[event.name] = true;
            if (ctx.state.actorRecoveryPending) delete ctx.state.actorRecoveryPending[event.name];
        }
        finishCurrentCohort();
    }
    ctx.on("strike.actor", function(event) { acceptActor(event, false); });
    ctx.on("strike.actor.killed", function(event) { acceptActor(event, true); });
    ctx.on("strike.interaction", function(event) {
        if (!AuthoredStrikeCommon.accept(ctx.state, event)) return;
        if (ctx.state.scene === "hall" && ctx.state.phase === "access" && ctx.state.hallCleared && event.name === "access") {
            ctx.state.accessOpened = true;
            ctx.state.presentationVaultArrivalEligible = true;
            ctx.state.presentationGreetingEligible = true;
            AuthoredStrikeCommon.presentation(ctx, "seq_vn05_010_s070");
            ctx.state.phase = "reach-vault";
            effect("vault");
            objective("vault");
        } else if (ctx.state.scene === "vault" && ctx.state.accessOpened) {
            if (ctx.state.phase === "core" && event.name === "core" && !ctx.state.ghostDeployed) {
                ctx.state.ghostDeployed = true;
                AuthoredStrikeCommon.presentation(ctx, "seq_vn05_020_s040");
                beginDefense(1);
            } else if (ctx.state.phase === "repair-1" && event.name === "repair-1" && !ctx.state.repairs[0]) {
                ctx.state.repairs[0] = true;
                AuthoredStrikeCommon.presentation(ctx, "seq_vn05_020_s090");
                beginDefense(2);
            } else if (ctx.state.phase === "repair-2" && event.name === "repair-2" && !ctx.state.repairs[1]) {
                ctx.state.repairs[1] = true;
                AuthoredStrikeCommon.presentation(ctx, "seq_vn05_020_s110");
                beginDefense(3);
            } else if (ctx.state.phase === "extract" && ctx.state.defenseComplete && ctx.state.repairs[0] && ctx.state.repairs[1] && event.name === "extract") {
                ctx.state.completed = true;
                ctx.state.phase = "mission_complete";
                updateMusic();
                effect("finished");
                AuthoredStrikeCommon.presentation(ctx, "seq_vn05_020_s130");
                effect("presentation_triggers");
                ctx.emit("activity.complete", {id: "the-archive"});
            }
        }
        if (!ctx.state.completed) effect("presentation_triggers");
    });
    ctx.on("strike.observation.restarted", function() {
        rememberRetiredRequiredActors();
        AuthoredStrikeCommon.restartObservations(ctx.state);
        ctx.state.needsRestore = true;
        ctx.state.sceneToRestore = ctx.state.scene;
        ctx.state.scene = "";
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat)) MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        // Preserve the original phase scope when replaying unstamped journals.
        var legacyPhase = ["clear-hall", "defend"].indexOf(ctx.state.phase) >= 0;
        if (MissionCommon.isCheckpointWipe(event) && (event.checkpointWipe !== undefined || legacyPhase) && ["clear-hall", "access", "reach-vault", "core", "defend", "repair-1", "repair-2", "extract"].indexOf(ctx.state.phase) >= 0) MissionCommon.interruptCheckpoint(ctx.state, event);
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        if (ctx.state.musicMode === "hall" || ctx.state.musicMode === "defense" || ctx.state.musicMode === "final") {
            ctx.state.musicMode = "stop";
            effect("music/stop");
        }
        AuthoredStrikeCommon.retry(ctx.state);
        restoreCurrentScene(true);
    });
    ctx.on("player.respawned", function(event) {
        if (!ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (event.checkpointCancelled === true) { updateMusic(true); return; }
        rememberRetiredRequiredActors();
        AuthoredStrikeCommon.restartObservations(ctx.state);
        restoreCurrentScene();
        updateMusic(true);
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id: "the-archive"});
    });
})
