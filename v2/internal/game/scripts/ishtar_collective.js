(function(ctx) {
    var common = AuthoredStrikeCommon;
    var siteSquads = ["sq_fallen01", "sq_fallen02", "sq_fallen06"];
    var waveSquads = [
        ["sq_wave1_v1", "sq_wave1_v3"],
        ["sq_wave2_v3", "sq_wave2_v6"],
        ["sq_wave3_v1", "sq_wave3_v3"]
    ];
    function objective(id) { ctx.emit("objective.activate", {id:id}); }
    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
    function updateMusic(restore) {
        if (["cliffs", "ruins", "campus"].indexOf(ctx.state.scene) < 0) return;
        var target = ctx.state.checkpointTarget;
        var pendingCheckpoint = target && target.scene === ctx.state.scene &&
            target.phase === ctx.state.phase && target.epoch === ctx.state.sceneEpoch;
        // The defense recordings share stems between two authored playlists.
        // Keep the bounded allowed set; wave number does not identify a switch.
        // A qualified modern proposal can still be cancelled by a revive.
        // Keep its native occurrence until the checkpoint retry commits.
        var mode = !ctx.state.completed && (!ctx.state.interrupted || pendingCheckpoint) &&
            ctx.state.scene === "campus" && ctx.state.phase === "defense" ? "defense" : "stop";
        if (ctx.state.musicMode === mode && !restore) return;
        ctx.state.musicMode = mode;
        effect("music/" + mode);
    }
    function beginWave(number, announce) {
        ctx.state.phase = "defense";
        ctx.state.wave = number;
        ctx.state.currentClears = {};
        effect("wave_" + number);
        objective("defense");
        if (announce && number === 2) common.presentation(ctx, "seq_vn02_020_s060");
        if (announce && number === 3) common.presentation(ctx, "seq_vn02_020_s065");
        updateMusic();
    }
    function resumeScene() {
        if (ctx.state.scene === "cliffs") {
            if (ctx.state.phase === "cyclops" || ctx.state.phase === "collect_core" || ctx.state.phase === "campus") {
                effect(ctx.state.phase);
                objective(ctx.state.phase);
                if (ctx.state.ready === true && ctx.state.phase === "cyclops" &&
                    ctx.state.presentationArrivalPending === true) {
                    common.presentation(ctx, "seq_vn02_010_s010");
                    ctx.state.presentationArrivalPending = false;
                }
            }
        } else if (ctx.state.scene === "ruins" && ctx.state.coreRecovered === true &&
            ctx.state.phase === "campus" && ctx.state.presentationTravelPending === true) {
            common.presentation(ctx, "seq_vn02_020_s010");
        } else if (ctx.state.scene === "campus" && ctx.state.coreRecovered === true) {
            if (ctx.state.phase === "campus" || ctx.state.phase === "clear_site") {
                if (ctx.state.presentationTravelPending === true) {
                    common.presentation(ctx, "seq_vn02_020_s020");
                    ctx.state.presentationTravelPending = false;
                }
                ctx.state.phase = "clear_site";
                ctx.state.currentClears = {};
                effect("clear_site");
                objective("clear_site");
            } else if (ctx.state.phase === "analyze" || ctx.state.phase === "return_ghost") {
                effect(ctx.state.phase);
                objective(ctx.state.phase);
            } else if (ctx.state.phase === "defense") {
                beginWave(ctx.state.wave);
            }
        }
        updateMusic();
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.ready = false;
        ctx.state.coreRecovered = false;
        ctx.state.wave = 0;
        ctx.state.currentClears = {};
        ctx.state.musicMode = "stop";
        ctx.state.presentationArrivalPending = true;
        ctx.state.presentationTravelPending = false;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.ready || ctx.state.completed) return;
        ctx.state.ready = true;
        if (ctx.state.phase === "loading") ctx.state.phase = "cyclops";
        resumeScene();
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch || event.id === ctx.state.scene) return;
        common.enterScene(ctx.state, event.id);
        resumeScene();
    });
    ctx.on("strike.squad", function(event) {
        if (event.name === "optional:cyclops_support") {
            common.observeSquad(ctx, event);
            return;
        }
        if (ctx.state.scene === "cliffs" && ctx.state.phase === "cyclops" && event.name === "cyclops") {
            if (!common.observeSquad(ctx, event)) return;
            ctx.state.cyclopsCleared = true;
            ctx.state.phase = "collect_core";
            effect("collect_core");
            objective("collect_core");
            return;
        }
        if (ctx.state.scene !== "campus" || ctx.state.coreRecovered !== true) return;
        var required = ctx.state.phase === "clear_site" ? siteSquads :
            ctx.state.phase === "defense" ? waveSquads[ctx.state.wave - 1] : [];
        if (required.indexOf(event.name) < 0 || !common.observeSquad(ctx, event)) return;
        ctx.state.currentClears[event.name] = true;
        if (!required.every(function(name) { return ctx.state.currentClears[name]; })) return;
        if (ctx.state.phase === "clear_site") {
            ctx.state.siteCleared = true;
            ctx.state.phase = "analyze";
            effect("analyze");
            objective("analyze");
            common.presentation(ctx, "seq_vn02_020_s030");
        } else if (ctx.state.wave < 3) {
            beginWave(ctx.state.wave + 1, true);
        } else {
            ctx.state.defenseComplete = true;
            ctx.state.phase = "return_ghost";
            effect("return_ghost");
            objective("return_ghost");
            updateMusic();
        }
    });
    // The adapter admits owned2863 against the enabled primary F35 and the
    // current authenticated world reporter. The exact installed+50 Target is
    // independent of kills, quotas and the unknown F35 authority integer.
    ctx.on("strike.pickup", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.ready !== true ||
            ctx.state.scene !== "cliffs" || ctx.state.phase !== "collect_core" ||
            ctx.state.cyclopsCleared !== true || ctx.state.coreRecovered === true ||
            event.trusted !== true || event.name !== "core_pickup" ||
            event.target !== 0x8c52c41d || event.mapBubble !== 10 ||
            !Number.isInteger(event.serial) || event.serial <= 0 || event.serial > 4294967295) return;
        ctx.state.corePickupSerial = event.serial;
        ctx.state.coreRecovered = true;
        ctx.state.presentationTravelPending = true;
        AuthoredStrikeCommon.presentation(ctx, "seq_vn02_010_s024");
        ctx.state.phase = "campus";
        effect("campus");
        objective("campus");
    });
    ctx.on("strike.interaction", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "campus" ||
            ctx.state.coreRecovered !== true) return;
        if (ctx.state.phase === "analyze" && event.name === "analyze") {
            ctx.state.analyzed = true;
            AuthoredStrikeCommon.presentation(ctx, "seq_vn02_020_s040");
            beginWave(1);
        }
    });
    ctx.on("strike.trigger", function(event) {
        if (common.accept(ctx.state, event) && ctx.state.ready === true &&
            ctx.state.scene === "cliffs" && ctx.state.phase === "cyclops" &&
            ctx.state.coreRecovered !== true && event.name === "mind-core-approach") {
            common.presentation(ctx, "seq_vn02_010_s015");
            return;
        }
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "campus" ||
            ctx.state.phase !== "return_ghost" || ctx.state.defenseComplete !== true ||
            ctx.state.coreRecovered !== true || event.name !== "return_ghost") return;
        ctx.state.returnedGhost = true;
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        effect("finished");
        AuthoredStrikeCommon.presentation(ctx, "seq_vn02_020_s080");
        ctx.emit("activity.complete", {id:"ishtar-collective"});
    });
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
        updateMusic(true);
        ctx.state.ready = false;
        ctx.state.scene = "";
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        // Preserve the original phase scope when replaying unstamped journals.
        var legacyPhase = ["cyclops", "clear_site", "defense"].indexOf(ctx.state.phase) >= 0;
        if (MissionCommon.isCheckpointWipe(event) && (event.checkpointWipe !== undefined || legacyPhase) &&
            ["cyclops", "clear_site", "analyze", "defense", "return_ghost"].indexOf(ctx.state.phase) >= 0) {
            if (MissionCommon.interruptCheckpoint(ctx.state, event)) updateMusic();
        }
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        // beginCheckpointRetry retires the proposal before the new attempt.
        // Publish the old release before resumeScene reasserts earned defense.
        updateMusic();
        common.retry(ctx.state);
        resumeScene();
    });
    ctx.on("player.respawned", function(event) {
        if (!ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (event.checkpointCancelled === true) { updateMusic(); return; }
        common.restartObservations(ctx.state);
        updateMusic();
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"ishtar-collective"});
    });
})
