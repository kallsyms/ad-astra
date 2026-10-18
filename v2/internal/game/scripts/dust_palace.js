(function(ctx) {
    function present(id) { if (!configuredPolicy) MissionCommon.presentation(ctx, id); }
    var common = AuthoredStrikeCommon;
    var flayers = ["arc-flayer", "solar-flayer", "void-flayer"];
    // Membership and ordering are reconstructed policy over the original
    // mars_portal_1 resources. The later Taken scenario is separate content.
    var defenders = [
        ["sq_gate01_cabal01a", "sq_gate01_cabal01b", "sq_gate01_cabal02", "sq_gate01_cabal03a", "sq_gate01_cabal03b", "sq_gate01_miniboss"],
        ["sq_gate02_cabal01", "sq_gate02_cabal02a", "sq_gate02_cabal02b", "sq_gate02_cabal03", "sq_gate02_cabal04", "sq_gate02_miniboss"],
        ["sq_gate03_cabal01", "sq_gate03_cabal02", "sq_gate03_psion03", "sq_gate03_psion04", "sq_gate03_miniboss"]
    ];
    var approach = {
        "atrium": ["sq_atriumlower_cabal01a", "sq_atriumlower_cabal01b", "sq_atriumlower_cabal02a", "sq_atriumlower_cabal02b", "sq_atriumupper_cabal01", "sq_atriumupper_cabal02"],
        "overwatch": ["sq_foyer_psion01", "sq_foyer_psion02", "sq_foyer_cabal03", "sq_foyer_cabal04", "sq_foyer_cabal05"],
        "cortex": ["sq_courtyard_cabal01a", "sq_courtyard_cabal01b", "sq_courtyard_cabal02"]
    };
    var activity = "dust-palace";
    var configuredPolicy = null;
    if (typeof DustPalaceEncounterPolicy === "object") {
        configuredPolicy = DustPalaceEncounterPolicy;
        activity = DustPalaceEncounterPolicy.activity;
    }
    function encounterPolicy() {
        if (configuredPolicy === null) return {defenders:defenders, approach:approach};
        return configuredPolicy.branches[ctx.state.branch];
    }
    function effect(id) {
        var policy = encounterPolicy();
        var population = policy.populations && policy.populations[id] || id;
        if (configuredPolicy && configuredPolicy.blights[population]) {
            configuredPolicy.blights[population].forEach(function(name) { ctx.state.activeBlights[name] = true; });
        }
        ctx.emit("encounter.activate", {id:population});
    }
    function objective(id) { ctx.emit("objective.activate", {id:id}); }
    function resetGroups(groups) {
        ctx.state.clearedGroups = {};
        groups.forEach(function(name) { delete ctx.state.squads[name]; });
    }
    function openEarnedDoors() {
        // A fresh current-scene constructor does not allocate earlier maps'
        // device wrappers. Restore only doors physically owned by this scene;
        // doorsOpened still retains all earned progression for later reentry.
        for (var gate = 1; gate <= ctx.state.doorsOpened; gate++) {
            if (ctx.state.scene === "palace" && gate <= 2 || ctx.state.scene === "overwatch" && gate === 3)
                effect("door-open-" + gate);
        }
    }
    function offerConsole(gate) {
        ctx.state.gate = gate;
        ctx.state.phase = "deploy-ghost";
        effect("console-" + gate);
        objective("console-" + gate);
    }
    function clearApproach(name, gate) {
        ctx.state.phase = "clear-approach";
        ctx.state.approach = name;
        ctx.state.gate = gate;
        resetGroups(encounterPolicy().approach[name]);
        effect("clear-" + name);
        objective("clear-" + name);
    }
    function enterEncounter() {
        openEarnedDoors();
        if (ctx.state.scene === "palace") {
            if (ctx.state.doorsOpened === 0) {
                effect("palace-entrance");
                offerConsole(1);
            } else if (ctx.state.doorsOpened === 1) clearApproach("atrium", 2);
            else { ctx.state.phase = "travel"; objective("reach-overwatch"); }
        } else if (ctx.state.scene === "overwatch" && ctx.state.doorsOpened >= 2) {
            if (ctx.state.doorsOpened === 2) clearApproach("overwatch", 3);
            else { ctx.state.phase = "travel"; objective("reach-cortex"); }
        } else if (ctx.state.scene === "cortex" && ctx.state.doorsOpened === 3) {
            // A new arena allocation is a fresh encounter. No previous actor's
            // terminal witnesses or partial Flayer deaths cross this boundary.
            ctx.state.deadFlayers = {};
            clearApproach("cortex", 4);
        }
    }
    function observeFlayerDeath(name) {
        if (ctx.state.phase !== "flayers" || ctx.state.scene !== "cortex" ||
            flayers.indexOf(name) < 0 || ctx.state.deadFlayers[name] || !common.actorDead(ctx.state, name)) return;
        ctx.state.deadFlayers[name] = true;
        var deaths = flayers.filter(function(id) { return ctx.state.deadFlayers[id]; }).length;
        if (deaths === flayers.length) {
            ctx.state.completed = true;
            ctx.state.phase = "mission_complete";
            effect("flayers-finished");
            present("complete");
            ctx.emit("activity.complete", {id:activity});
        } else effect("flayer-reinforcements-" + deaths);
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        // Branch choice is reconstructed policy over the installed com01
        // resources. Persist it once; retries and reconnects never reroll it.
        if (configuredPolicy) {
            ctx.state.branch = ctx.seed % 2 === 0 ? "taken" : "vex";
            ctx.state.activeBlights = {};
        }
        ctx.state.phase = "loading";
        ctx.state.doorsOpened = 0;
        ctx.state.gate = 1;
        ctx.state.clearedGroups = {};
        ctx.state.deadFlayers = {};
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "travel";
        ctx.state.presentationArrivalPending = true;
        objective("reach-palace");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch || event.id === ctx.state.scene) return;
        common.enterScene(ctx.state, event.id);
        if (configuredPolicy) ctx.state.activeBlights = {};
        enterEncounter();
        if (ctx.state.presentationArrivalPending) {
            present("arrival");
            delete ctx.state.presentationArrivalPending;
        }
    });
    ctx.on("strike.interaction", function(event) {
        if (ctx.state.phase !== "deploy-ghost" || event.name !== "console-" + ctx.state.gate ||
            !common.accept(ctx.state, event)) return;
        if (ctx.state.gate < 4) {
            ctx.state.phase = "defend-gate";
            resetGroups(encounterPolicy().defenders[ctx.state.gate - 1]);
            effect("defense-" + ctx.state.gate);
            objective("defense-" + ctx.state.gate);
        } else {
            ctx.state.phase = "flayers";
            ctx.state.deadFlayers = {};
            effect("flayers");
            objective("flayers");
        }
    });
    ctx.on("strike.squad", function(event) {
        var policy = encounterPolicy();
        var required = ctx.state.phase === "defend-gate" ? policy.defenders[ctx.state.gate - 1] :
            ctx.state.phase === "clear-approach" ? policy.approach[ctx.state.approach] : [];
        if (!required || required.indexOf(event.name) < 0) {
            if (typeof event.name === "string" && event.name.indexOf("optional:") === 0) common.observeSquad(ctx, event);
            return;
        }
        if (!common.observeSquad(ctx, event)) return;
        ctx.state.clearedGroups[event.name] = true;
        if (!required.every(function(name) { return ctx.state.clearedGroups[name]; })) return;
        if (ctx.state.phase === "clear-approach") offerConsole(ctx.state.gate);
        else {
            ctx.state.doorsOpened = ctx.state.gate;
            effect("door-open-" + ctx.state.gate);
            if (ctx.state.gate === 1) clearApproach("atrium", 2);
            else {
                ctx.state.phase = "travel";
                objective(ctx.state.gate === 2 ? "reach-overwatch" : "reach-cortex");
            }
        }
    });
    ctx.on("strike.object", function(event) {
        if (!configuredPolicy || !ctx.state.activeBlights[event.name]) return;
        var object = common.observeObject(ctx.state, event);
        if (object === null || !object.boundDead) return;
        delete ctx.state.activeBlights[event.name];
        effect("blight-cleared-" + event.name);
    });
    ctx.on("strike.actor", function(event) {
        if (ctx.state.phase !== "flayers" || flayers.indexOf(event.name) < 0) return;
        common.observeActor(ctx.state, event);
        observeFlayerDeath(event.name);
    });
    ctx.on("strike.actor.killed", function(event) {
        if (ctx.state.phase !== "flayers" || flayers.indexOf(event.name) < 0) return;
        common.observeKill(ctx.state, event);
        observeFlayerDeath(event.name);
    });
    ctx.on("strike.observation.restarted", function() { common.restartObservations(ctx.state); });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (ctx.state.completed || !ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
        enterEncounter();
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (MissionCommon.isCheckpointWipe(event) &&
            (["clear-approach", "deploy-ghost", "defend-gate", "flayers"].indexOf(ctx.state.phase) >= 0 ||
                event.checkpointWipe === true && ctx.state.phase === "travel" &&
                    (MissionCommon.checkpointScene(ctx.state, event) === "palace" || MissionCommon.checkpointScene(ctx.state, event) === "overwatch")))
            MissionCommon.interruptCheckpoint(ctx.state, event);
    });
    ctx.on("player.respawned", function(event) {
        if (event.checkpointCancelled === true) {
            if (event.scene === MissionCommon.checkpointScene(ctx.state) && event.epoch === ctx.state.sceneEpoch) {
                MissionCommon.finishCheckpointCancellation(ctx.state, event);
                ctx.state.interrupted = false;
            }
            return;
        }
        if (event.scene === MissionCommon.checkpointScene(ctx.state) && event.epoch === ctx.state.sceneEpoch && ctx.state.interrupted) {
            MissionCommon.finishCheckpointCancellation(ctx.state, event);
            ctx.state.interrupted = false;
            common.restartObservations(ctx.state);
        }
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:activity});
    });
})
