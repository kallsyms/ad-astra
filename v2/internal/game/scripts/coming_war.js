(function(ctx) {
    var common = AuthoredStrikeCommon;
    var arenaSquads = ["arena-psions-left", "arena-psions-right"];
    function objective(name) { ctx.emit("objective.activate", {id:name}); }
    function effect(name) { ctx.emit("encounter.activate", {id:name}); }
    function battleFinished() {
        if (ctx.state.phase !== "survive" || !ctx.state.syrokDead ||
            !arenaSquads.every(function(name) { return ctx.state.arenaClears[name]; })) return;
        ctx.state.phase = "escape";
        common.presentation(ctx, "abort");
        effect("arena-finished");
        effect("escape");
        objective("escape");
    }
    function observeSyrokDeath() {
        if (ctx.state.scene !== "base" || ctx.state.phase !== "survive" ||
            !common.actorDead(ctx.state, "syrok")) return;
        ctx.state.syrokDead = true;
        battleFinished();
    }
    function resumeEncounter() {
        if (ctx.state.phase === "survive" && ctx.state.scene === "base") {
            // Re-entry starts a fresh partial arena attempt. The initial walk
            // and investigated base remain earned; an old getter cannot kill
            // the new actor generation.
            ctx.state.syrokDead = false;
            ctx.state.arenaClears = {};
            effect("survive");
        } else if (ctx.state.phase === "infiltrate" && ctx.state.scene === "impactsite") {
            effect("approach");
        } else if (ctx.state.phase === "escape" && ctx.state.scene === "base") {
            effect("escape");
        } else if (["escape", "ship"].indexOf(ctx.state.phase) >= 0 && ctx.state.scene === "airfield") {
            effect("airfield");
        }
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.syrokDead = false;
        ctx.state.arenaClears = {};
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "infiltrate";
        objective("infiltrate");
        resumeEncounter();
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch || event.id === ctx.state.scene) return;
        common.enterScene(ctx.state, event.id);
        resumeEncounter();
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event)) return;
        if (ctx.state.phase === "infiltrate" && ctx.state.scene === "impactsite" && event.name === "enter-base") {
            ctx.state.phase = "investigate";
            ctx.state.baseEntered = true;
            common.presentation(ctx, "base-entered");
            objective("investigate");
        } else if (ctx.state.phase === "investigate" && ctx.state.scene === "base" && event.name === "investigate") {
            ctx.state.investigated = true;
        } else if (ctx.state.phase === "investigate" && ctx.state.scene === "base" &&
            event.name === "reveal" && ctx.state.investigated) {
            ctx.state.phase = "survive";
            ctx.state.arenaClears = {};
            effect("survive");
            objective("survive");
        } else if (ctx.state.phase === "escape" && ctx.state.scene === "airfield" && event.name === "airfield") {
            ctx.state.phase = "ship";
            objective("ship");
        } else if (ctx.state.phase === "ship" && ctx.state.scene === "airfield" && event.name === "exfil") {
            ctx.state.phase = "outro";
            ctx.emit("cinematic.activate", {id:"outro"});
        }
    });
    ctx.on("strike.squad", function(event) {
        if (ctx.state.phase === "survive" && ctx.state.scene === "base" && arenaSquads.indexOf(event.name) >= 0) {
            if (!common.observeSquad(ctx, event)) return;
            ctx.state.arenaClears[event.name] = true;
            battleFinished();
        } else if (typeof event.name === "string" && event.name.indexOf("optional:") === 0) {
            common.observeSquad(ctx, event);
        }
    });
    ctx.on("strike.actor", function(event) {
        if (ctx.state.scene !== "base" || ctx.state.phase !== "survive" || event.name !== "syrok") return;
        common.observeActor(ctx.state, event);
        observeSyrokDeath();
    });
    ctx.on("strike.actor.killed", function(event) {
        if (ctx.state.scene !== "base" || ctx.state.phase !== "survive" || event.name !== "syrok") return;
        common.observeKill(ctx.state, event);
        observeSyrokDeath();
    });
    ctx.on("coming-war.outro.retired", function() {
        if (ctx.state.phase !== "outro" || ctx.state.completed) return;
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        ctx.emit("activity.complete", {id:"coming-war"});
        ctx.emit("strike.quest.credit", {id:"coming-war.complete"});
    });
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
        // Reconcile the replacement connection only after its actual player
        // admission. Retaining the old scene would suppress scene.ready and
        // leave the interrupted arena cohort without a fresh publication.
        ctx.state.scene = "";
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (ctx.state.completed || !ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
        // The newly recovered pre-reveal interval must republish Playing
        // investigation after reset without spawning the later Syrok fight.
        if (ctx.state.phase === "investigate" && ctx.state.scene === "base") objective("investigate");
        else resumeEncounter();
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (common.isCheckpointWipe(event) &&
            (ctx.state.phase === "survive" ||
             (ctx.state.phase === "investigate" && event.checkpointWipe === true)))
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
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"coming-war"});
    });
})
