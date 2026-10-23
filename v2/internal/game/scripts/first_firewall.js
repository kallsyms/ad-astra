(function(ctx) {
    var common = AuthoredStrikeCommon;
    // Installed sq_minions_a/b/c/d rosters. C's second half uses10..14;
    // ordinal candidate order is the puzzle, not an inferred kill sequence.
    var waves = FirstFirewallWaves;
    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
    function music(enabled, force) {
        if ((ctx.state.musicActive === true) === enabled && !force) return;
        ctx.state.musicActive = enabled;
        effect(enabled ? "music/rasputin" : "music/stop");
    }
    function restoreMusic(force) {
        // A temporary empty scene during observation replacement is not a
        // departure. Native volumes select among the allowed spatial choices.
        if (!ctx.state.scene || ctx.state.interrupted) return;
        music(!ctx.state.completed && ctx.state.phase !== "loading" &&
            ctx.state.phase !== "approach" &&
            (ctx.state.scene === "bunker" || ctx.state.scene === "vault"), force);
    }
    function restore() {
        if (ctx.state.completed || ctx.state.phase === "loading") return;
        var phase = ctx.state.phase;
        ctx.emit("objective.activate", {id:phase === "approach" ? "approach" : phase === "console" ? "console" : "defend"});
        ctx.emit("encounter.activate", {id:"current"});
        restoreMusic(false);
    }
    function finish() {
        if (ctx.state.phase !== "boss" || !common.actorDead(ctx.state, "kandorak")) return;
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        music(false, false);
        ctx.emit("encounter.activate", {id:"finished"});
        // The matched electrical sound follows the restored-power terminal
        // in the original recording. No fitted video delay is added here.
        common.presentation(ctx, "lights-restored");
        common.presentation(ctx, "outro");
        ctx.emit("activity.complete", {id:"first-firewall"});
    }
    function observePuzzleActor(event) {
        if (ctx.state.scene !== "vault" || ctx.state.phase !== "waves") return;
        var current = waves[ctx.state.wave];
        if (current.indexOf(event.name) < 0) return;
        common.observeActor(ctx.state, event);
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.wave = 0;
        ctx.state.clearedCohorts = {};
        ctx.state.musicActive = false;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "approach";
        restore();
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch || event.id === ctx.state.scene) return;
        common.enterScene(ctx.state, event.id);
        restore();
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event)) return;
        if (ctx.state.scene === "bunker" && ctx.state.phase === "approach" && event.name === "bunker") {
            ctx.state.phase = "console";
            restore();
        } else if (ctx.state.scene === "vault" && ctx.state.phase === "console" && event.name === "console") {
            ctx.state.phase = "waves";
            ctx.state.wave = 0;
            restore();
        }
    });
    ctx.on("strike.actor", function(event) {
        observePuzzleActor(event);
        if (ctx.state.scene !== "vault" || ctx.state.phase !== "boss" || event.name !== "kandorak") return;
        common.observeActor(ctx.state, event);
        finish();
    });
    ctx.on("strike.actor.killed", function(event) {
        if (ctx.state.scene !== "vault" || ctx.state.phase !== "boss" || event.name !== "kandorak") return;
        common.observeKill(ctx.state, event);
        finish();
    });
    ctx.on("strike.actor.cohort.dead", function(event) {
        if (!common.accept(ctx.state, event) || event.trusted !== true ||
            ctx.state.scene !== "vault" || ctx.state.phase !== "waves" ||
            !Number.isInteger(event.authorityGeneration) || event.authorityGeneration <= 0) return;
        var groups = FirstFirewallCohorts[ctx.state.wave];
        var group = groups.find(function(candidate) { return candidate.id === event.id; });
        if (!group || ctx.state.clearedCohorts[group.id] || !event.actors ||
            Object.keys(event.actors).length !== group.actors.length ||
            !Array.isArray(event.terminalSerials) || event.terminalSerials.length !== group.actors.length) return;
        var serials = {};
        if (!event.terminalSerials.every(function(serial) {
            if (!Number.isInteger(serial) || serial <= 0 || serial > 4294967295 || serials[serial]) return false;
            serials[serial] = true;
            return true;
        })) return;
        if (!group.actors.every(function(name) {
            var actor = event.actors[name];
            return actor && actor.generation === event.authorityGeneration &&
                Number.isInteger(actor.liveSequence) && actor.liveSequence > 0 &&
                Number.isInteger(actor.retiredZeroSequence) && actor.retiredZeroSequence > actor.liveSequence;
        })) return;
        ctx.state.clearedCohorts[group.id] = true;
        if (!groups.every(function(candidate) { return ctx.state.clearedCohorts[candidate.id]; })) return;
        ctx.state.wave++;
        if (ctx.state.wave === waves.length) ctx.state.phase = "boss";
        restore();
    });
    ctx.on("strike.observation.restarted", function() {
        if (ctx.state.musicActive === true) restoreMusic(true);
        common.restartObservations(ctx.state);
        ctx.state.scene = "";
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (ctx.state.completed || !ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        music(false, false);
        common.retry(ctx.state);
        // The encounter restarts at the console. Partial wave counts cannot
        // survive a fresh allocation or manufacture a solved formation.
        ctx.state.phase = "console";
        ctx.state.wave = 0;
        ctx.state.clearedCohorts = {};
        restore();
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (common.isCheckpointWipe(event) && MissionCommon.checkpointScene(ctx.state, event) === "vault") {
            var interrupted = ctx.state.interrupted;
            MissionCommon.interruptCheckpoint(ctx.state, event);
            // A proposed shared wipe can be cancelled by a revive. Legacy
            // immediate interruption has already accepted the retirement.
            if (!interrupted && ctx.state.interrupted && event.checkpointWipe !== true) music(false, false);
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
        music(false, false);
        ctx.state.phase = "console";
        ctx.state.wave = 0;
        ctx.state.clearedCohorts = {};
        ctx.state.actors = {};
        ctx.state.squads = {};
        common.restartObservations(ctx.state);
        restore();
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"first-firewall"});
    });
})
