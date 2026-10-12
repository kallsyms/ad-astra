(function(ctx) {
    // Package categories/routes are authored. The three-wave grouping and
    // finite four reinforcement rounds reconstruct the retail walkthrough;
    // exact population counts and overlap are explicit server policy.
    var gateWaves = [
        ["sq_wave_left01", "sq_wave_left_sustain01"],
        ["sq_wave_right01", "sq_wave_right_sustain01"],
        ["sq_wave_left03", "sq_wave_right03", "sq_wave_rear03", "sq_wave_boss"]
    ];
    var suffixes = ["1st", "2nd", "3rd", "4th"];
    function effect(name) { ctx.emit("encounter.activate", {id:name}); }
    function objective(name) { ctx.emit("objective.activate", {id:name}); }
    function activeGroups() {
        if (ctx.state.phase === "gate-defense") return gateWaves[ctx.state.gateWave - 1];
        if (ctx.state.phase !== "phogoth" || !ctx.state.reinforcementRound) return [];
        var suffix = suffixes[ctx.state.reinforcementRound - 1];
        return ["sq_bossbattle_reinf01_" + suffix, "sq_bossbattle_reinf02_" + suffix, "sq_bossbattle_reinf03_" + suffix];
    }
    function gateWave(number) {
        ctx.state.phase = "gate-defense";
        ctx.state.gateWave = number;
        ctx.state.clearedGroups = {};
        gateWaves[number - 1].forEach(function(name) { delete ctx.state.squads[name]; });
        effect("gate-wave-" + number);
    }
    function reinforcement(number) {
        ctx.state.reinforcementRound = number;
        ctx.state.clearedGroups = {};
        effect("phogoth-reinforcements-" + number);
    }
    function completeBoss() {
        if (ctx.state.completed || ctx.state.scene !== "pits" || !ctx.state.gateComplete ||
            (ctx.state.phase !== "phogoth" && ctx.state.phase !== "phogoth-chained") ||
            !AuthoredStrikeCommon.actorDead(ctx.state, "phogoth")) return;
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        effect("phogoth-cleanup");
        ctx.emit("activity.complete", {id:"summoning-pits"});
    }
    function enterEncounter() {
        if (ctx.state.scene === "gatehouse") {
            if (ctx.state.gateComplete) {
                ctx.state.phase = "reach-phogoth";
                effect("gate-open");
                objective("reach-phogoth");
            } else if (ctx.state.gateWave > 0) {
                ctx.state.phase = "gate-defense";
                effect("gate-restore-" + ctx.state.gateWave);
                objective("defend-gate");
            } else {
                ctx.state.phase = "deploy-ghost";
                ctx.state.gateWave = 0;
                effect("gate-approach");
                objective("deploy-ghost");
            }
        } else if (ctx.state.scene === "route-5" && ctx.state.gateComplete) {
            ctx.state.phase = "reach-phogoth";
            objective("reach-pits");
        } else if (ctx.state.scene === "pits" && ctx.state.gateComplete) {
            // A scene unload ends the arena attempt. Its new actor and
            // reinforcement cohorts must have fresh death/clear witnesses.
            ctx.state.bossStarted = true;
            ctx.state.bossReleased = false;
            ctx.state.phase = "phogoth-chained";
            ctx.state.reinforcementRound = 0;
            effect("phogoth-chained");
            objective("phogoth");
        }
    }
    ctx.on("activity.created", function() {
        AuthoredStrikeCommon.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.gateComplete = false;
        ctx.state.gateWave = 0;
        ctx.state.reinforcementRound = 0;
        ctx.state.clearedGroups = {};
        ctx.state.bossStarted = false;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "reach-gate";
        objective("reach-gate");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch || event.id === ctx.state.scene) return;
        AuthoredStrikeCommon.enterScene(ctx.state, event.id);
        enterEncounter();
    });
    ctx.on("strike.interaction", function(event) {
        if (!AuthoredStrikeCommon.accept(ctx.state, event) || event.name !== "gate-ghost" ||
            ctx.state.scene !== "gatehouse" || ctx.state.phase !== "deploy-ghost") return;
        objective("defend-gate");
        gateWave(1);
    });
    ctx.on("strike.squad", function(event) {
        if (activeGroups().indexOf(event.name) < 0 || !AuthoredStrikeCommon.observeSquad(ctx, event)) return;
        ctx.state.clearedGroups[event.name] = true;
        if (!activeGroups().every(function(name) { return ctx.state.clearedGroups[name]; })) return;
        if (ctx.state.phase === "gate-defense") {
            if (ctx.state.gateWave < gateWaves.length) gateWave(ctx.state.gateWave + 1);
            else {
                ctx.state.gateComplete = true;
                ctx.state.phase = "reach-phogoth";
                effect("gate-open");
                objective("reach-phogoth");
            }
        } else if (ctx.state.reinforcementRound < suffixes.length) {
            reinforcement(ctx.state.reinforcementRound + 1);
        }
    });
    ctx.on("strike.actor", function(event) {
        if (event.name !== "phogoth") return;
        var health = AuthoredStrikeCommon.observeActor(ctx.state, event);
        if (ctx.state.phase === "phogoth-chained" && health !== null && health > 0 && health < 15) {
            ctx.state.phase = "phogoth";
            ctx.state.bossReleased = true;
            effect("phogoth-release");
            reinforcement(1);
        }
        completeBoss();
    });
    ctx.on("strike.actor.killed", function(event) {
        if (event.name !== "phogoth") return;
        AuthoredStrikeCommon.observeKill(ctx.state, event);
        completeBoss();
    });
    ctx.on("strike.observation.restarted", function() {
        AuthoredStrikeCommon.restartObservations(ctx.state);
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (ctx.state.completed || !ctx.state.interrupted || event.scene !== ctx.state.scene ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        AuthoredStrikeCommon.retry(ctx.state);
        if (ctx.state.scene === "gatehouse") ctx.state.gateWave = 0;
        if (ctx.state.scene === "pits") ctx.state.bossStarted = false;
        ctx.state.clearedGroups = {};
        enterEncounter();
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (event.kind === "death" && event.solo === true && (ctx.state.phase === "gate-defense" ||
            ctx.state.phase === "phogoth-chained" || ctx.state.phase === "phogoth")) ctx.state.interrupted = true;
    });
    ctx.on("player.respawned", function(event) {
        if (event.scene === ctx.state.scene && event.epoch === ctx.state.sceneEpoch && ctx.state.interrupted) {
            ctx.state.interrupted = false;
            AuthoredStrikeCommon.restartObservations(ctx.state);
        }
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"summoning-pits"});
    });
})
