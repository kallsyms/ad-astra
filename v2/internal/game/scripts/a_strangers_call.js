(function(ctx) {
    var common = AuthoredStrikeCommon;
    var waveSquads = [
        ["sq_def_center01"],
        ["sq_def_center02", "sq_mid_snipers"],
        ["sq_def_anchor01"]
    ];
    function objective(name) { ctx.emit("objective.activate", {id:name}); }
    function effect(name) { ctx.emit("encounter.activate", {id:name}); }
    function updateMusic(restore) {
        if (["coast", "academy", "outro"].indexOf(ctx.state.scene) < 0) return;
        // A checkpoint countdown is cancellable. It does not release the
        // playing handle; only the committed retry below creates a new age.
        if (ctx.state.interrupted) return;
        var mode = "stop";
        if (!ctx.state.completed) {
            if (ctx.state.scene === "academy" && ctx.state.phase === "defense") {
                mode = ctx.state.wave === 3 ? "final" : "defense";
            } else if (ctx.state.musicApproachOwned === true &&
                ((ctx.state.scene === "coast" && ctx.state.phase === "academy") ||
                (ctx.state.scene === "academy" && ctx.state.phase === "conflux"))) {
                mode = "approach";
            } else if (ctx.state.scene === "coast" && ctx.state.musicIntroOwned === true) {
                mode = "intro";
            }
        }
        if (!restore && ctx.state.musicMode === mode) return;
        ctx.state.musicMode = mode;
        effect("music/" + mode);
    }
    function beginWave(number) {
        ctx.state.phase = "defense";
        ctx.state.wave = number;
        ctx.state.currentClears = {};
        effect("wave_" + number);
        objective("defense");
        updateMusic();
    }
    function resumeScene() {
        if (ctx.state.scene === "coast") {
            if (ctx.state.phase === "sensor_1" || ctx.state.phase === "sensor_2") {
                effect(ctx.state.phase);
                objective(ctx.state.phase);
                if (ctx.state.ready === true && ctx.state.phase === "sensor_1" &&
                    ctx.state.presentationArrivalPending === true) {
                    common.presentation(ctx, "md_vn01_010_15");
                    ctx.state.presentationArrivalPending = false;
                    ctx.state.musicIntroOwned = true;
                }
            } else if (ctx.state.phase === "academy") {
                effect("academy");
                objective("academy");
            }
        } else if (ctx.state.scene === "academy" &&
            ctx.state.sensor1Complete === true && ctx.state.sensor2Complete === true) {
            if (["academy", "entry_clear", "conflux"].indexOf(ctx.state.phase) >= 0) {
                // Both recordings enter an empty room. Historical entry_clear
                // snapshots migrate without demanding the disproved cohort.
                if (ctx.state.phase === "entry_clear") effect("retire_legacy_entry");
                ctx.state.phase = "conflux";
                effect("conflux");
                objective("conflux");
            } else if (ctx.state.phase === "defense") {
                // Earlier complete waves remain earned. A partial wave is a
                // new native cohort on unload/wipe, with fresh quota witnesses.
                beginWave(ctx.state.wave);
            }
        }
        effect("presentation_triggers");
        updateMusic();
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.ready = false;
        ctx.state.wave = 0;
        ctx.state.currentClears = {};
        ctx.state.musicMode = "stop";
        ctx.state.musicIntroOwned = false;
        ctx.state.musicApproachOwned = false;
        ctx.state.presentationArrivalPending = true;
        ctx.state.presentationSensorApproachEligible = false;
        ctx.state.presentationAcademyEligible = false;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.ready || ctx.state.completed) return;
        ctx.state.ready = true;
        if (ctx.state.phase === "loading") ctx.state.phase = "sensor_1";
        resumeScene();
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch || event.id === ctx.state.scene) return;
        if (ctx.state.scene === "coast") ctx.state.musicIntroOwned = false;
        common.enterScene(ctx.state, event.id);
        resumeScene();
    });
    ctx.on("strike.trigger", function(event) {
        if (ctx.state.ready !== true || !common.accept(ctx.state, event)) return;
        if (ctx.state.scene === "coast" && ctx.state.phase === "sensor_2" &&
            event.name === "sensor-approach" && ctx.state.presentationSensorApproachEligible === true) {
            common.presentation(ctx, "md_vn01_010_70");
            ctx.state.presentationSensorApproachEligible = false;
        } else if (ctx.state.scene === "academy" && ctx.state.phase === "conflux" &&
            event.name === "academy-tunnel" && ctx.state.presentationAcademyEligible === true) {
            common.presentation(ctx, "md_vn01_020_30");
            ctx.state.presentationAcademyEligible = false;
        } else if (ctx.state.scene === "coast" && ctx.state.phase === "academy" &&
            ctx.state.sensor1Complete === true && ctx.state.sensor2Complete === true && event.name === "music-approach") {
            ctx.state.musicApproachOwned = true;
            updateMusic();
        } else return;
        effect("presentation_triggers");
    });
    ctx.on("strike.interaction", function(event) {
        if (!common.accept(ctx.state, event)) return;
        if (ctx.state.scene === "coast" && ctx.state.phase === "sensor_1" && event.name === "sensor_1") {
            ctx.state.sensor1Complete = true;
            ctx.state.presentationSensorApproachEligible = true;
            AuthoredStrikeCommon.presentation(ctx, "md_vn01_010_60");
            ctx.state.phase = "sensor_2";
            effect("sensor_2");
            objective("sensor_2");
        } else if (ctx.state.scene === "coast" && ctx.state.phase === "sensor_2" && event.name === "sensor_2") {
            ctx.state.sensor2Complete = true;
            ctx.state.presentationAcademyEligible = true;
            // Retail acknowledges this scan before its later route line.
            // That follow-up has a separate, still unresolved producer.
            AuthoredStrikeCommon.presentation(ctx, "md_vn01_010_80");
            ctx.state.phase = "academy";
            effect("academy");
            objective("academy");
        } else if (ctx.state.scene === "academy" && ctx.state.phase === "conflux" && event.name === "conflux") {
            ctx.state.confluxComplete = true;
            AuthoredStrikeCommon.presentation(ctx, "md_vn01_020_60");
            beginWave(1);
        }
        effect("presentation_triggers");
    });
    ctx.on("strike.squad", function(event) {
        if (typeof event.name === "string" && event.name.indexOf("optional:") === 0) {
            common.observeSquad(ctx, event);
            return;
        }
        if (ctx.state.scene !== "academy") return;
        var required = ctx.state.phase === "defense" ? waveSquads[ctx.state.wave - 1] : [];
        if (required.indexOf(event.name) < 0 || !common.observeSquad(ctx, event)) return;
        ctx.state.currentClears[event.name] = true;
        if (!required.every(function(name) { return ctx.state.currentClears[name]; })) return;
        if (ctx.state.wave < 3) {
            beginWave(ctx.state.wave + 1);
        } else {
            ctx.state.phase = "outro";
            ctx.state.defenseComplete = true;
            updateMusic();
            effect("finished");
            ctx.emit("cinematic.activate", {id:"outro"});
        }
    });
    ctx.on("stranger.outro.retired", function() {
        if (ctx.state.phase !== "outro" || ctx.state.completed) return;
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        ctx.emit("activity.complete", {id:"a-strangers-call"});
        ctx.emit("strike.quest.credit", {id:"a-strangers-call.complete"});
    });
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
        ctx.state.ready = false;
        // Reconcile the fresh admitted scene before reconstructing controllers;
        // retained scene names are not current native allocation witnesses.
        ctx.state.scene = "";
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (MissionCommon.isCheckpointWipe(event) && ctx.state.phase === "defense") {
            MissionCommon.interruptCheckpoint(ctx.state, event);
        }
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        // The solo recording returns a first-defense wipe to an empty
        // conflux and requires another actual Deploy. Later-wave reset
        // boundaries remain unqualified, so retain their earned policy.
        var rescan = ctx.state.scene === "academy" && ctx.state.phase === "defense" && ctx.state.wave === 1;
        if (ctx.state.musicMode === "defense" || ctx.state.musicMode === "final") {
            ctx.state.musicMode = "stop";
            effect("music/stop");
        }
        common.retry(ctx.state);
        if (rescan) {
            ctx.state.confluxComplete = false;
            // The coast approach predicate is behind this Academy checkpoint;
            // it cannot own a newly started retry occurrence here.
            ctx.state.musicApproachOwned = false;
            ctx.state.phase = "conflux";
            ctx.state.wave = 0;
            ctx.state.currentClears = {};
            effect("retire_first_defense");
        }
        resumeScene();
    });
    ctx.on("player.respawned", function(event) {
        if (!ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (event.checkpointCancelled === true) {
            updateMusic(true);
            return;
        }
        common.restartObservations(ctx.state);
        updateMusic(true);
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"a-strangers-call"});
    });
})
