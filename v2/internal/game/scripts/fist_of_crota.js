(function(ctx) {
    var common = AuthoredStrikeCommon;
    var ritual = "ritual_spawn_of_crota_prefab.ritual_acolytes_squad";
    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
    function objective(id) { ctx.emit("objective.activate", {id:id}); }
    function music(mode, force) {
        var previous = ctx.state.musicMode || "";
        if (previous === mode && !force) return;
        if (previous === "intro" && mode !== "intro") effect("music/intro-stop");
        if ((previous === "approach" || previous === "boss") && mode !== "approach" && mode !== "boss")
            effect("music/bonzo-stop");
        ctx.state.musicMode = mode;
        if (mode) effect("music/" + mode);
    }
    function restoreMusic(force) {
        // An absent scene during primary replacement is not a departure.
        if (!ctx.state.scene || ctx.state.completed || ctx.state.interrupted) return;
        var mode = "";
        if (ctx.state.scene === "blast" && ctx.state.musicMode === "intro") mode = "intro";
        if (ctx.state.scene === "grotto" && ctx.state.bladeDefeated)
            mode = ctx.state.bossStarted ? "boss" : "approach";
        music(mode, force);
    }
    function beginBlade() {
        if (ctx.state.scene !== "refinery" || ctx.state.phase !== "ritual" || ctx.state.bladeDefeated) return;
        ctx.state.ritualAdmitted = true;
        ctx.state.phase = "blade";
        // Both reviewed recordings show the ritual/Blade before all nearby
        // Acolytes are gone. The authored local monitor supplies a bounded
        // approach anchor; the native effect owns its visual timing.
        effect("blade");
    }
    function restoreScene() {
        if (ctx.state.scene === "blast") {
            ctx.state.phase = "blast";
            effect("blast");
            objective("grotto");
        } else if (ctx.state.scene === "refinery") {
            ctx.state.phase = ctx.state.bladeDefeated ? "passage" :
                (ctx.state.ritualCleared || ctx.state.ritualAdmitted) ? "blade" : "ritual";
            if (ctx.state.phase === "blade" && !ctx.state.ritualCleared) effect("ritual-restore");
            effect(ctx.state.phase);
            objective("grotto");
        } else if (ctx.state.scene === "grotto" && ctx.state.bladeDefeated) {
            ctx.state.phase = ctx.state.bossStarted ? "boss" : "approach";
            effect(ctx.state.phase);
            objective(ctx.state.bossStarted ? "fight" : "approach");
            if (ctx.state.bossStarted && ctx.state.thrallReleased) effect("boss-thrall");
            if (ctx.state.bossStarted && ctx.state.acolytesReleased) effect("boss-acolytes");
        } else {
            objective("grotto");
        }
        restoreMusic(false);
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.ready = false;
        ctx.state.ritualCleared = false;
        ctx.state.ritualAdmitted = false;
        ctx.state.bladeDefeated = false;
        ctx.state.bossStarted = false;
        ctx.state.thrallReleased = false;
        ctx.state.acolytesReleased = false;
        ctx.state.musicIntroPending = true;
        ctx.state.musicMode = "";
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.ready || ctx.state.completed) return;
        ctx.state.ready = true;
        restoreScene();
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch ||
            event.id === ctx.state.scene && !ctx.state.needsRestore) return;
        var restoring = ctx.state.needsRestore === true;
        var initialAdmission = !restoring && ctx.state.scene === "" && ctx.state.sceneEpoch === 0 && ctx.state.observationEpoch === 0;
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else common.enterScene(ctx.state, event.id);
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        delete ctx.state.ritualApproachSequence;
        if (ctx.state.musicIntroPending === true) {
            ctx.state.musicIntroPending = false;
            if (initialAdmission && event.id === "blast") music("intro", false);
        }
        restoreScene();
        if (initialAdmission && event.id === "blast" && !ctx.state.bladeDefeated && !ctx.state.ritualCleared) common.presentation(ctx, "landing");
        if (!restoring && event.id === "refinery" && !ctx.state.bladeDefeated) common.presentation(ctx, "refinery");
        if (event.id === "grotto" && ctx.state.bladeDefeated && ctx.state.presentationGrottoPending === true) {
            ctx.state.presentationGrottoPending = false;
            common.presentation(ctx, "grotto");
        }
    });
    ctx.on("strike.squad", function(event) {
        if (ctx.state.scene === "refinery" && (ctx.state.phase === "ritual" || ctx.state.phase === "blade") && event.name === ritual) {
            if (!common.observeSquad(ctx, event)) return;
            ctx.state.ritualCleared = true;
            // Preserve the already supported current-quota route. Clearing
            // this cohort is sufficient, but no longer the only Blade entry.
            beginBlade();
            return;
        }
        // Passage and reinforcement quotas stop their own finite supply. They
        // do not replace a named boss death or require clearing optional adds.
        common.observeSquad(ctx, event);
    });
    ctx.on("strike.monitor", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "refinery" ||
            ctx.state.phase !== "ritual" || event.name !== "ritual_approach" ||
            !Number.isInteger(event.count) || event.count < 0 ||
            !Number.isInteger(event.sequence) || event.sequence <= 0 ||
            !MissionCommon.newerSequence({sequence:ctx.state.ritualApproachSequence}, event.sequence)) return;
        ctx.state.ritualApproachSequence = event.sequence;
        if (event.count > 0) beginBlade();
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "grotto" ||
            ctx.state.phase !== "approach" || !ctx.state.bladeDefeated ||
            event.name !== "boss_approach") return;
        ctx.state.bossStarted = true;
        ctx.state.phase = "boss";
        effect("boss");
        objective("fight");
        restoreMusic(false);
    });
    function observeActor(event, killed) {
        if (!common.accept(ctx.state, event)) return;
        if (killed) common.observeKill(ctx.state, event);
        else common.observeActor(ctx.state, event);
        if (event.name === "blade" && ctx.state.scene === "refinery" &&
            ctx.state.phase === "blade" && (ctx.state.ritualCleared || ctx.state.ritualAdmitted) && common.actorDead(ctx.state, "blade")) {
            ctx.state.bladeDefeated = true;
            // The matched warning occurs during the later tunnel traversal in
            // both recordings. Keep the source's four-second sequence delay;
            // an earned Grottos admission is the reconstructed travel anchor.
            ctx.state.presentationGrottoPending = true;
            ctx.state.phase = "passage";
            effect("passage");
            return;
        }
        if (event.name !== "sardon" || ctx.state.scene !== "grotto" ||
            ctx.state.phase !== "boss" || !ctx.state.bossStarted) return;
        var actor = ctx.state.actors.sardon;
        // Two ordered finite add releases reconstruct the guide's damage
        // stages. Native quantized vitality is not a decoded retail threshold.
        if (!killed && actor && actor.boundWitness && !actor.retired) {
            if (!ctx.state.thrallReleased && actor.bodyVitality <= 10) {
                ctx.state.thrallReleased = true;
                effect("boss-thrall");
            }
            if (!ctx.state.acolytesReleased && actor.bodyVitality <= 5) {
                ctx.state.acolytesReleased = true;
                effect("boss-acolytes");
            }
        }
        if (!common.actorDead(ctx.state, "sardon")) return;
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        music("", false);
        effect("finished");
        common.presentation(ctx, "finished");
        ctx.emit("activity.complete", {id:"fist-of-crota"});
    }
    ctx.on("strike.actor", function(event) { observeActor(event, false); });
    ctx.on("strike.actor.killed", function(event) { observeActor(event, true); });
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
        restoreMusic(true);
        delete ctx.state.ritualApproachSequence;
        ctx.state.needsRestore = true;
        ctx.state.sceneToRestore = ctx.state.scene;
        ctx.state.scene = "";
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (MissionCommon.isCheckpointWipe(event) && MissionCommon.checkpointScene(ctx.state, event) === "grotto" &&
            (ctx.state.bossStarted || event.checkpointWipe === true && ctx.state.phase === "approach"))
            if (MissionCommon.interruptCheckpoint(ctx.state, event) && event.checkpointWipe !== true)
                music("", false);
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        // Modern proposed wipes may be cancelled. Only their committed retry
        // retires the old occurrence; legacy interruption already stopped it.
        music("", false);
        common.retry(ctx.state);
        ctx.state.bossStarted = false;
        ctx.state.thrallReleased = false;
        ctx.state.acolytesReleased = false;
        restoreScene();
    });
    ctx.on("player.respawned", function(event) {
        event = event || {};
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (event.checkpointCancelled === true) { restoreMusic(false); return; }
        common.restartObservations(ctx.state);
        restoreMusic(false);
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"fist-of-crota"});
    });
})
