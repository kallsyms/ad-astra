(function(ctx) {
    var common = AuthoredStrikeCommon;
    var entrySquads = ["sq_center01", "sq_mid_goblins"];
    var waveSquads = [
        ["sq_def_center01"],
        ["sq_def_center02", "sq_mid_snipers"],
        ["sq_def_anchor01"]
    ];
    function objective(name) { ctx.emit("objective.activate", {id:name}); }
    function effect(name) { ctx.emit("encounter.activate", {id:name}); }
    function beginWave(number) {
        ctx.state.phase = "defense";
        ctx.state.wave = number;
        ctx.state.currentClears = {};
        effect("wave_" + number);
        objective("defense");
    }
    function resumeScene() {
        if (ctx.state.scene === "coast") {
            if (ctx.state.phase === "sensor_1" || ctx.state.phase === "sensor_2") {
                effect(ctx.state.phase);
                objective(ctx.state.phase);
            } else if (ctx.state.phase === "academy") {
                effect("academy");
                objective("academy");
            }
        } else if (ctx.state.scene === "academy") {
            if (ctx.state.phase === "academy" || ctx.state.phase === "entry_clear") {
                ctx.state.phase = "entry_clear";
                ctx.state.currentClears = {};
                effect("entry_clear");
                objective("entry_clear");
            } else if (ctx.state.phase === "conflux") {
                effect("conflux");
                objective("conflux");
            } else if (ctx.state.phase === "defense") {
                // Earlier complete waves remain earned. A partial wave is a
                // new native cohort on unload/wipe, with fresh quota witnesses.
                beginWave(ctx.state.wave);
            }
        }
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.ready = false;
        ctx.state.wave = 0;
        ctx.state.currentClears = {};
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
        common.enterScene(ctx.state, event.id);
        resumeScene();
    });
    ctx.on("strike.interaction", function(event) {
        if (!common.accept(ctx.state, event)) return;
        if (ctx.state.scene === "coast" && ctx.state.phase === "sensor_1" && event.name === "sensor_1") {
            ctx.state.sensor1Complete = true;
            AuthoredStrikeCommon.presentation(ctx, "md_vn01_010_60");
            ctx.state.phase = "sensor_2";
            effect("sensor_2");
            objective("sensor_2");
        } else if (ctx.state.scene === "coast" && ctx.state.phase === "sensor_2" && event.name === "sensor_2") {
            ctx.state.sensor2Complete = true;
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
    });
    ctx.on("strike.squad", function(event) {
        if (typeof event.name === "string" && event.name.indexOf("optional:") === 0) {
            common.observeSquad(ctx, event);
            return;
        }
        if (ctx.state.scene !== "academy") return;
        var required = ctx.state.phase === "entry_clear" ? entrySquads :
            ctx.state.phase === "defense" ? waveSquads[ctx.state.wave - 1] : [];
        if (required.indexOf(event.name) < 0 || !common.observeSquad(ctx, event)) return;
        ctx.state.currentClears[event.name] = true;
        if (!required.every(function(name) { return ctx.state.currentClears[name]; })) return;
        if (ctx.state.phase === "entry_clear") {
            ctx.state.entryComplete = true;
            ctx.state.phase = "conflux";
            effect("conflux");
            objective("conflux");
        } else if (ctx.state.wave < 3) {
            beginWave(ctx.state.wave + 1);
        } else {
            ctx.state.phase = "outro";
            ctx.state.defenseComplete = true;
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
        if (MissionCommon.isCheckpointWipe(event) &&
            ["entry_clear", "defense"].indexOf(ctx.state.phase) >= 0) MissionCommon.interruptCheckpoint(ctx.state, event);
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
        resumeScene();
    });
    ctx.on("player.respawned", function(event) {
        if (!ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (event.checkpointCancelled === true) return;
        common.restartObservations(ctx.state);
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"a-strangers-call"});
    });
})
