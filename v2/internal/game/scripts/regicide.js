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

    function presentation(id) {
        if (!ctx.state.cueInputs) ctx.state.cueInputs = {};
        ctx.state.cueInputs[id] = true;
        common.presentation(ctx, id);
    }
    function music(mask, refresh) {
        if (ctx.state.musicMask === mask && !refresh) return;
        ctx.state.musicMask = mask;
        ctx.emit("encounter.activate", {id:"music/" + mask});
    }
    function baxxAvailable() {
        // Older snapshots already recorded independent Ta'aun death but have
        // no reinforcement flag. That earned release must remain usable.
        return ctx.state.baxxReleased === true || ctx.state.henchmenDead.taaun === true;
    }
    function restoreMusic(refresh) {
        var state = ctx.state;
        // Empty scene is an observation replacement, not a committed departure.
        if (!state.scene || !state.ready || state.interrupted) return;
        var route = ["hull", "mausoleum", "founts", "asylum", "trenchway", "altar"];
        if (state.completed || state.phase === "outro" || route.indexOf(state.scene) < 0) {
            music(0, refresh);
            return;
        }
        var mask = 0;
        if (state.phase === "wall-approach" && state.musicIntroActive === true) mask = 1;
        else if (state.phase === "wall-portal") mask = 4;
        else if (state.phase === "tower-approach") mask = state.fountsAdmitted === true ? 64 : 4;
        else if (state.phase === "asylum" || state.phase === "henchmen-approach") mask = 64;
        else if (state.phase === "henchmen") mask = baxxAvailable() ? 512 : 256;
        else if (["tower-portal", "shroud", "orb-approach", "oryx-approach"].indexOf(state.phase) >= 0) mask = 512;
        else if (state.phase === "oryx") mask = state.musicMistEarned === true ? 65536 : 8192;
        music(mask, refresh);
    }
    function releaseBaxx() {
        if (ctx.state.baxxReleased === true) return;
        ctx.state.baxxReleased = true;
        restore();
    }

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
        restoreMusic(true);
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
            // A one-shot Ta'aun kill must also release the reinforcement even
            // if no intermediate damaged getter was observed.
            if (name === "taaun") ctx.state.baxxReleased = true;
            if (ctx.state.henchmenDead.taaun && ctx.state.henchmenDead.baxx) {
                common.presentation(ctx, "henchmen-defeated");
                phase("tower-portal");
            } else restore();
        } else if (name === "oryx" && ctx.state.phase === "oryx" && ctx.state.scene === "altar") {
            ctx.state.oryxDead = true;
            ctx.state.phase = "outro";
            music(0, false);
            ctx.emit("encounter.activate", {id:"finished"});
            ctx.emit("cinematic.activate", {id:"outro"});
        }
    }
    function actorAllowed(name) {
        return ctx.state.phase === "henchmen" && ctx.state.scene === "asylum" &&
            (name === "taaun" || name === "baxx" && baxxAvailable()) ||
            ctx.state.phase === "oryx" && ctx.state.scene === "altar" && name === "oryx";
    }
    function resetAttempt() {
        if (ctx.state.phase === "asylum") ctx.state.asylumClears = {};
        if (ctx.state.phase === "henchmen") {
            ctx.state.henchmenDead = {};
            ctx.state.baxxReleased = false;
        }
        if (ctx.state.phase === "oryx") ctx.state.musicMistEarned = false;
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
        ctx.state.cueInputs = {};
        ctx.state.landingPending = true;
        ctx.state.mausoleumCuePending = true;
        ctx.state.musicIntroActive = false;
        ctx.state.musicMistEarned = false;
        ctx.state.baxxReleased = false;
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
        if (ctx.state.scene === "hull" && event.id !== "mausoleum") ctx.state.musicIntroActive = false;
        common.enterScene(ctx.state, event.id);
        if (replaced) resetAttempt();
        if (ctx.state.phase === "wall-approach" && ctx.state.landingPending === true && event.id === "hull") {
            ctx.state.musicIntroActive = true;
            presentation("landing-briefing");
        }
        ctx.state.landingPending = false;
        if (ctx.state.phase === "wall-approach" && event.id === "mausoleum" && ctx.state.mausoleumCuePending === true) {
            ctx.state.mausoleumCuePending = false;
            presentation("mausoleum-arrival");
        }
        if (ctx.state.phase === "tower-approach" && ctx.state.wallPortalEntered === true && event.id === "founts") {
            ctx.state.fountsAdmitted = true;
            if (ctx.state.fountsCuePending === true) {
                ctx.state.fountsCuePending = false;
                presentation("founts-arrival");
            }
        }
        if (ctx.state.phase === "shroud" && ctx.state.towerPortalEntered === true && event.id === "trenchway" &&
            ctx.state.trenchwayCuePending === true) {
            ctx.state.trenchwayCuePending = false;
            presentation("trenchway-arrival");
        }
        restore();
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event)) return;
        var state = ctx.state;
        if (state.phase === "wall-approach" && state.scene === "mausoleum" && event.name === "wall-arrival") {
            state.wallReached = true;
            state.musicIntroActive = false;
            phase("wall-portal");
        } else if (state.phase === "wall-portal" && state.scene === "mausoleum" && event.name === "wall-enter") {
            state.wallPortalEntered = true;
            state.fountsCuePending = true;
            presentation("rupture-entered");
            phase("tower-approach");
        } else if (state.phase === "tower-approach" && state.scene === "asylum" && event.name === "tower-arrival") {
            state.asylumClears = {};
            presentation("asylum-arrival");
            phase("asylum");
        } else if (state.phase === "henchmen-approach" && state.scene === "asylum" && event.name === "henchmen") {
            state.henchmenDead = {};
            state.baxxReleased = false;
            presentation("henchmen-introduction");
            phase("henchmen");
        } else if (state.phase === "tower-portal" && state.scene === "asylum" && event.name === "tower-enter") {
            state.towerPortalEntered = true;
            state.trenchwayCuePending = true;
            phase("shroud");
        } else if (state.phase === "shroud" && state.scene === "trenchway" && event.name === "bridge") {
            phase("orb-approach");
        } else if (state.phase === "orb-approach" && state.scene === "trenchway" && event.name === "orb-arrival") {
            state.orbReached = true;
            phase("oryx-approach");
        } else if (state.phase === "oryx-approach" && state.scene === "altar" && event.name === "oryx-line") {
            state.musicMistEarned = false;
            presentation("oryx-introduction");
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
        var body = common.observeActor(ctx.state, event);
        // Guide-backed approximate stage anchors, not extracted native health
        // constants. Neither changes a kill gate or implements mist mechanics.
        if (event.authorityGeneration > 0 && event.name === "taaun" && ctx.state.phase === "henchmen" && body > 0 && body <= 9)
            releaseBaxx();
        if (event.authorityGeneration > 0 && event.name === "oryx" && ctx.state.phase === "oryx" && body > 0 && body <= 4 &&
            ctx.state.musicMistEarned !== true) {
            ctx.state.musicMistEarned = true;
            restoreMusic(false);
        }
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
        music(0, false);
        ctx.state.musicIntroActive = false;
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
        if (common.isCheckpointWipe(event) && (original || (added && event.checkpointWipe === true))) {
            MissionCommon.interruptCheckpoint(ctx.state, event);
            if (ctx.state.interrupted && event.checkpointWipe !== true) {
                ctx.state.musicIntroActive = false;
                music(0, false);
            }
        }
    });
    ctx.on("player.respawned", function(event) {
        if (event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch || !ctx.state.interrupted) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        // A teammate revived before the shared reset committed. Keep current
        // populations, scanner challenges and earned attempt state intact.
        if (event.checkpointCancelled === true) {
            restoreMusic(false);
            return;
        }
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
