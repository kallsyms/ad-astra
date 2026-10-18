(function(ctx) {
    var common = AuthoredStrikeCommon;
    var oracles = ["oracle-ti", "oracle-do", "oracle-fa", "oracle-re", "oracle-mi", "oracle-so"];
    var opening = ["sq_intro_cap", "sq_intro_cap_a", "enc_intro_wave._squad[0]", "enc_intro_wave._squad[1]",
        "enc_intro_wave._squad[2]", "enc_intro_wave._squad[3]", "enc_intro_wave._squad[4]",
        "enc_intro_wave._squad[5]", "enc_intro_snipe._squad[0]", "enc_intro_snipe._squad[1]"];
    var finale = ["sq_cap_add_1_a", "sq_cap_add_1_b", "sq_cap_add_2_a", "sq_cap_add_2_b",
        "sq_cap_add_3_a", "sq_cap_add_3_b", "sq_cap_add_1_rush", "sq_cap_add_2_rush", "sq_cap_add_3_rush"];

    function project() {
        ctx.emit("objective.activate", {id:"current"});
        ctx.emit("encounter.activate", {id:"current"});
    }
    function cleared(names) {
        return names.every(function(name) { return ctx.state.squads[name] && ctx.state.squads[name].cleared === true; });
    }
    function resetOracles() {
        ctx.state.oracleDead = {};
        ctx.state.oracleWindowDeadline = 0;
        ctx.state.oracleWindowRevision++;
        oracles.forEach(function(name) { delete ctx.state.objects[name]; });
    }
    function restoreScene() {
        if (!ctx.state.ready || ctx.state.completed) return;
        if (!ctx.state.ruinsReached) ctx.state.phase = "ruins-approach";
        else if (ctx.state.scene !== "vault") ctx.state.phase = "vault-approach";
        else if (!ctx.state.vaultReached) ctx.state.phase = "vault-approach";
        else if (!ctx.state.arenaReached) ctx.state.phase = "opening-approach";
        else if (!ctx.state.openingCleared) ctx.state.phase = "opening";
        else if (!ctx.state.oraclesCleared) ctx.state.phase = "oracle-approach";
        else ctx.state.phase = "finale";
        project();
    }
    function finish() {
        if (ctx.state.phase !== "finale" || !ctx.state.captainsCleared || !ctx.state.spearCleared || !cleared(finale)) return;
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        project();
        AuthoredStrikeCommon.presentation(ctx, "mission_done_dialog");
        ctx.emit("activity.complete", {id:"wolves-gambit"});
        ctx.emit("strike.quest.credit", {id:"wolves-gambit.complete"});
    }
    function expired(event) {
        return Number.isInteger(event.atUnixMilli) && event.atUnixMilli >= ctx.state.oracleWindowDeadline;
    }
    function expireWindow() {
        resetOracles();
        ctx.state.phase = "oracle-approach";
        // This reconstructed checkpoint retries the six objects, never the
        // already earned opening. The next real vault trigger starts a round.
        ctx.emit("encounter.activate", {id:"oracle-reset"});
        project();
    }
    function startWindow(at) {
        ctx.state.phase = "oracle-approach";
        if (!Number.isInteger(at) || at <= 0 || at > 9007199254740991 - WolvesOracleWindowDurationMillis) {
            project();
            return;
        }
        resetOracles();
        ctx.state.phase = "oracles";
        ctx.state.oracleWindowDeadline = at + WolvesOracleWindowDurationMillis;
        ctx.emit("encounter.activate", {id:"oracle-reset"});
        project();
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.ready = false;
        ctx.state.phase = "loading";
        ctx.state.ruinsReached = false;
        ctx.state.vaultReached = false;
        ctx.state.arenaReached = false;
        ctx.state.openingCleared = false;
        ctx.state.oraclesCleared = false;
        ctx.state.captainsCleared = false;
        ctx.state.spearCleared = false;
        ctx.state.oracleDead = {};
        ctx.state.oracleWindowDeadline = 0;
        ctx.state.oracleWindowRevision = 0;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.ready || ctx.state.completed) return;
        ctx.state.ready = true;
        restoreScene();
    });
    ctx.on("strike.scene.ready", function(event) {
        if (!ctx.state.ready || ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch ||
            event.id === ctx.state.scene && !ctx.state.needsRestore) return;
        // A restored/advanced instance without an old cue journal has not
        // performed a new landing. Only the first ordinary admission owns it.
        var initialAdmission = ctx.state.scene === "" && ctx.state.sceneEpoch === 0 &&
            ctx.state.observationEpoch === 0 && ctx.state.needsRestore !== true;
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else common.enterScene(ctx.state, event.id);
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        if (initialAdmission && event.id === "ruins" &&
            !ctx.state.ruinsReached && !ctx.state.vaultReached) AuthoredStrikeCommon.presentation(ctx, "landing_dialog");
        if (!ctx.state.oraclesCleared) resetOracles();
        restoreScene();
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event)) return;
        if (ctx.state.scene === "ruins" && ctx.state.phase === "ruins-approach" && event.name === "ruins-arrival") {
            ctx.state.ruinsReached = true;
            AuthoredStrikeCommon.presentation(ctx, "warp_ruins_enter_dialog");
            restoreScene();
        } else if (ctx.state.scene === "vault" && ctx.state.phase === "vault-approach" &&
                   ctx.state.ruinsReached && event.name === "vault-arrival") {
            ctx.state.vaultReached = true;
            AuthoredStrikeCommon.presentation(ctx, "raid_bridge_enter_dialog");
            restoreScene();
        } else if (ctx.state.scene === "vault" && ctx.state.phase === "opening-approach" &&
                   ctx.state.vaultReached && event.name === "oracle-arrival") {
            ctx.state.arenaReached = true;
            restoreScene();
        } else if (ctx.state.scene === "vault" && ctx.state.phase === "oracle-approach" &&
                   ctx.state.openingCleared && event.name === "oracle-arrival" &&
                   Number.isInteger(event.atUnixMilli) && event.atUnixMilli > 0 &&
                   event.atUnixMilli <= 9007199254740991 - WolvesOracleWindowDurationMillis) {
            startWindow(event.atUnixMilli);
        }
    });
    ctx.on("strike.squad", function(event) {
        var required = ctx.state.phase === "opening" ? opening : ctx.state.phase === "finale" ? finale : [];
        if (required.indexOf(event.name) < 0 || !common.accept(ctx.state, event) || !common.observeSquad(ctx, event)) return;
        if (ctx.state.phase === "opening" && cleared(opening)) {
            ctx.state.openingCleared = true;
            // Lower trough29 reaches the combat floor. The upper entrance30
            // is already behind the player; its old callback cannot start
            // this window. Start on the last genuinely exhausted cohort.
            startWindow(event.atUnixMilli);
        } else finish();
    });
    ctx.on("strike.object", function(event) {
        if (ctx.state.scene !== "vault" || ctx.state.phase !== "oracles" ||
            oracles.indexOf(event.name) < 0 || !common.accept(ctx.state, event) ||
            !Number.isInteger(event.atUnixMilli) ||
            event.atUnixMilli < ctx.state.oracleWindowDeadline - WolvesOracleWindowDurationMillis) return;
        if (expired(event)) { expireWindow(); return; }
        var object = common.observeObject(ctx.state, event);
        if (!object || !object.boundDead || object.hasLiveEntity || ctx.state.oracleDead[event.name] === true) return;
        ctx.state.oracleDead[event.name] = true;
        if (!oracles.every(function(name) { return ctx.state.oracleDead[name] === true; })) {
            ctx.emit("objective.activate", {id:"current"});
            return;
        }
        ctx.state.oraclesCleared = true;
        AuthoredStrikeCommon.presentation(ctx, "fallen_kill_dialog");
        ctx.state.oracleWindowDeadline = 0;
        restoreScene();
    });
    ctx.on("strike.oracle.window.elapsed", function(event) {
        if (ctx.state.phase !== "oracles" || !common.accept(ctx.state, event) ||
            event.deadline !== ctx.state.oracleWindowDeadline || event.revision !== ctx.state.oracleWindowRevision ||
            !expired(event)) return;
        expireWindow();
    });
    ctx.on("strike.actor.cohort.dead", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.phase !== "finale" || event.id !== "captains" || !event.trusted) return;
        ctx.state.captainsCleared = true;
        project();
        finish();
    });
    function spear(event, killed, destroyed) {
        if (ctx.state.phase !== "finale" || event.name !== "captain-spear" || !common.accept(ctx.state, event)) return;
        if (killed) common.observeKill(ctx.state, event);
        else if (destroyed) common.observeDestruction(ctx.state, event);
        else common.observeActor(ctx.state, event);
        if (!common.actorDead(ctx.state, "captain-spear")) return;
        ctx.state.spearCleared = true;
        project();
        finish();
    }
    ctx.on("strike.actor", function(event) {
        if (ctx.state.phase === "finale" &&
            (event.name === "captain-left" || event.name === "captain-right") && common.accept(ctx.state, event)) {
            common.observeActor(ctx.state, event);
        }
        spear(event, false, false);
    });
    ctx.on("strike.actor.killed", function(event) { spear(event, true, false); });
    ctx.on("strike.actor.destroyed", function(event) { spear(event, false, true); });
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
        if (!ctx.state.oraclesCleared) resetOracles();
        ctx.state.needsRestore = true;
        ctx.state.sceneToRestore = ctx.state.scene;
        ctx.state.scene = "";
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (MissionCommon.isCheckpointWipe(event)) {
            MissionCommon.interruptCheckpoint(ctx.state, event);
            // A current qualified party wipe can still be cancelled by a
            // revive before checkpoint commit. Keep its live Oracle window
            // intact until retry. Unstamped journals retain their old reset.
            if (event.checkpointWipe === undefined && !ctx.state.oraclesCleared) resetOracles();
        }
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        if (!ctx.state.oraclesCleared && ctx.state.oracleWindowDeadline > 0) resetOracles();
        common.retry(ctx.state);
        restoreScene();
    });
    ctx.on("player.respawned", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (event.checkpointCancelled === true) return;
        common.restartObservations(ctx.state);
        restoreScene();
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"wolves-gambit"});
    });
})
