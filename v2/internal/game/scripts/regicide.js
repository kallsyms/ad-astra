(function(ctx) {
    var common = AuthoredStrikeCommon;
    var asylumSquads = [
        "asylum:door_minion1_squad", "asylum:door_minion2_squad",
        "asylum:door_minion3_squad", "asylum:door_minion4_squad",
        "asylum:door_minion5_squad", "asylum:door_minion6_squad",
        "asylum:door_minion7_squad", "asylum:door_minion8_squad",
        "asylum:door_anchor1_squad", "asylum:door_anchor2_squad", "asylum:door_anchor3_squad"
    ];

    var optionalPhases = {
        "optional:hive_minion1_squad":"wall-portal",
        "optional:hive_minion2_squad":"wall-portal",
        "optional:hive_anchor1_squad":"wall-portal",
        "optional:taken_minion1_squad":"wall-portal",
        "optional:taken_anchor1_squad":"wall-portal",
        "optional:arena_minion1_squad":"henchmen",
        "optional:arena_minion2_squad":"henchmen",
        "optional:stage1_minion1_squad":"oryx",
        "optional:stage1_minion2_squad":"oryx",
        "optional:stage1_minion3_squad":"oryx",
        "optional:stage1_anchor1_squad":"oryx",
        "optional:stage1_anchor2_squad":"oryx",
        "optional:stage1_anchor3_squad":"oryx"
    };

    function restore() {
        var state = ctx.state;
        if (!state.ready || state.completed || state.interrupted) return;
        state.populationReset = state.populationScene !== state.scene ||
            state.populationPhase !== state.phase || state.populationEpoch !== state.sceneEpoch ||
            state.populationObserver !== state.observationEpoch;
        state.populationScene = state.scene;
        state.populationPhase = state.phase;
        state.populationEpoch = state.sceneEpoch;
        state.populationObserver = state.observationEpoch;
        ctx.emit("encounter.activate", {id:"restore"});
        var objective = {
            "wall-approach":"wall", "wall-portal":"wall-portal", "tower-approach":"tower",
            "asylum":"asylum", "henchmen-approach":"henchmen", "henchmen":"henchmen",
            "tower-portal":"tower-portal", "shroud":"shroud", "orb-approach":"orb",
            "oryx-approach":"oryx", "oryx":"oryx"
        }[state.phase];
        if (objective) ctx.emit("objective.activate", {id:objective});
    }
    function phase(name) {
        ctx.state.phase = name;
        restore();
    }
    function finishActor(name) {
        if (!common.actorDead(ctx.state, name)) return;
        if (ctx.state.phase === "henchmen" && ctx.state.scene === "asylum") {
            // Ta'aun may die before Baxx has even supplied its first getter.
            // Each unique source actor earns its own current-life terminal.
            if (ctx.state.henchmenDead[name] === true) return;
            ctx.state.henchmenDead[name] = true;
            if (ctx.state.henchmenDead.taaun && ctx.state.henchmenDead.baxx) {
                common.presentation(ctx, "henchmen-defeated");
                phase("tower-portal");
            } else restore();
        } else if (name === "oryx" && ctx.state.phase === "oryx" && ctx.state.scene === "altar") {
            ctx.state.oryxDead = true;
            ctx.state.phase = "outro";
            ctx.emit("encounter.activate", {id:"finished"});
            ctx.emit("cinematic.activate", {id:"outro"});
        }
    }
    function actorAllowed(name) {
        return ctx.state.phase === "henchmen" && ctx.state.scene === "asylum" &&
            (name === "taaun" || name === "baxx") ||
            ctx.state.phase === "oryx" && ctx.state.scene === "altar" && name === "oryx";
    }
    function resetAttempt() {
        if (ctx.state.phase === "asylum") ctx.state.asylumClears = {};
        if (ctx.state.phase === "henchmen") ctx.state.henchmenDead = {};
        // Earned travel and the complete Asylum clear survive. A partial boss
        // attempt and its getter/terminal observations never cross a retry.
        ctx.state.clearedOptional = {};
    }

    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.ready = false;
        ctx.state.phase = "loading";
        ctx.state.asylumClears = {};
        ctx.state.henchmenDead = {};
        ctx.state.clearedOptional = {};
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.ready = true;
        phase("wall-approach");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch || event.id === ctx.state.scene) return;
        var replaced = ctx.state.scene !== "";
        common.enterScene(ctx.state, event.id);
        if (replaced) resetAttempt();
        restore();
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event)) return;
        var state = ctx.state;
        if (state.phase === "wall-approach" && state.scene === "mausoleum" && event.name === "wall-arrival") {
            state.wallReached = true;
            phase("wall-portal");
        } else if (state.phase === "wall-portal" && state.scene === "mausoleum" && event.name === "wall-enter") {
            state.wallPortalEntered = true;
            phase("tower-approach");
        } else if (state.phase === "tower-approach" && state.scene === "asylum" && event.name === "tower-arrival") {
            state.asylumClears = {};
            phase("asylum");
        } else if (state.phase === "henchmen-approach" && state.scene === "asylum" && event.name === "henchmen") {
            state.henchmenDead = {};
            phase("henchmen");
        } else if (state.phase === "tower-portal" && state.scene === "asylum" && event.name === "tower-enter") {
            state.towerPortalEntered = true;
            phase("shroud");
        } else if (state.phase === "shroud" && state.scene === "trenchway" && event.name === "bridge") {
            phase("orb-approach");
        } else if (state.phase === "orb-approach" && state.scene === "trenchway" && event.name === "orb-arrival") {
            state.orbReached = true;
            phase("oryx-approach");
        } else if (state.phase === "oryx-approach" && state.scene === "altar" && event.name === "oryx-line") {
            phase("oryx");
        }
    });
    ctx.on("strike.squad", function(event) {
        var state = ctx.state;
        // Reject future-phase events before they can alter common's sequence
        // or cleared cache. Quota exhaustion is not a personal kill counter.
        if (state.phase === "asylum" && state.scene === "asylum" && asylumSquads.indexOf(event.name) >= 0) {
            if (!common.observeSquad(ctx, event)) return;
            state.asylumClears[event.name] = true;
            if (asylumSquads.every(function(name) { return state.asylumClears[name]; })) {
                state.asylumCleared = true;
                phase("henchmen-approach");
            }
        } else if (typeof event.name === "string" && event.name.indexOf("optional:") === 0) {
            var allowed = optionalPhases[event.name] === state.phase;
            if (!allowed || !common.observeSquad(ctx, event)) return;
            state.clearedOptional[event.name] = true;
            restore();
        }
    });
    ctx.on("strike.actor", function(event) {
        if (!actorAllowed(event.name)) return;
        common.observeActor(ctx.state, event);
        finishActor(event.name);
    });
    ctx.on("strike.actor.killed", function(event) {
        if (!actorAllowed(event.name)) return;
        common.observeKill(ctx.state, event);
        finishActor(event.name);
    });
    ctx.on("regicide.outro.retired", function() {
        if (ctx.state.phase !== "outro" || !ctx.state.oryxDead || ctx.state.completed) return;
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        ctx.emit("activity.complete", {id:"regicide"});
        ctx.emit("strike.quest.credit", {id:"regicide.complete"});
    });
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
        resetAttempt();
        ctx.state.scene = "";
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (ctx.state.completed || !ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
        resetAttempt();
        restore();
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        var original = ["asylum", "henchmen", "oryx"].indexOf(ctx.state.phase) >= 0;
        var added = ["henchmen-approach", "orb-approach", "oryx-approach"].indexOf(ctx.state.phase) >= 0;
        if (common.isCheckpointWipe(event) && (original || (added && event.checkpointWipe === true)))
            MissionCommon.interruptCheckpoint(ctx.state, event);
    });
    ctx.on("player.respawned", function(event) {
        if (event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch || !ctx.state.interrupted) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        // A teammate revived before the shared reset committed. Keep current
        // populations, scanner challenges and earned attempt state intact.
        if (event.checkpointCancelled === true) return;
        common.restartObservations(ctx.state);
        resetAttempt();
        restore();
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"regicide"});
    });
})
