(function(ctx) {
    var common = AuthoredStrikeCommon;
    function validTime(at) {
        return Number.isSafeInteger(at) && at > 0 && at <= Number.MAX_SAFE_INTEGER - ShadowCallDurationMillis;
    }
    function project() {
        if (ctx.state.scene !== "spire" || ctx.state.phase === "loading") return;
        ctx.emit("objective.activate", {id:ctx.state.completed ? "complete" : ctx.state.phase === "failed" ? "failed" : "race"});
        ctx.emit("encounter.activate", {id:ctx.state.completed || ctx.state.phase === "failed" ? "finished" : "current"});
    }
    function start(at) {
        if (!validTime(at) || ctx.state.scene !== "spire" || ctx.state.phase !== "waiting") return;
        ctx.state.deadline = at + ShadowCallDurationMillis;
        ctx.state.phase = "ascent";
        project();
    }
    function expire(at) {
        if (ctx.state.completed || ctx.state.deadline <= 0 || !validTime(at) || at < ctx.state.deadline) return false;
        ctx.state.phase = "failed";
        ctx.state.interrupted = true;
        ctx.state.checkpointRequired = true;
        project();
        return true;
    }
    function accept(event) {
        if (!validTime(event.atUnixMilli) || event.atUnixMilli < ctx.state.deadline - ShadowCallDurationMillis) return false;
        if (expire(event.atUnixMilli)) return false;
        return common.accept(ctx.state, event) && ctx.state.scene === "spire" && ctx.state.deadline > 0;
    }
    function finish() {
        var boss = ctx.state.squads["wizards"];
        if (ctx.state.phase !== "wizards" || ctx.state.wizardKills < 3 || !boss || !boss.cleared || boss.authorityGeneration !== ctx.state.wizardKillGeneration) return;
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        ctx.state.deadline = 0;
        project();
        ctx.emit("activity.complete", {id:"shadow-call"});
    }
    function resetWizardEvidence() {
        ctx.state.wizardKills = 0;
        ctx.state.wizardKillGeneration = 0;
        ctx.state.wizardKillSerials = {};
    }
    ctx.on("activity.created",function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.deadline = 0;
        resetWizardEvidence();
    });
    ctx.on("activity.ready",function() {
        if (ctx.state.phase === "loading") ctx.state.phase = "waiting";
    });
    ctx.on("strike.shadow.start",function(event) { start(event.atUnixMilli); });
    ctx.on("strike.scene.ready",function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch || event.observationEpoch !== ctx.state.observationEpoch || event.id === ctx.state.scene) return;
        var failed = ctx.state.phase === "failed";
        common.enterScene(ctx.state,event.id);
        // The checkpoint-required failure survives re-admission and cannot
        // be cancelled by a fresh player getter or connection.
        if (failed) ctx.state.interrupted = true;
        start(event.atUnixMilli);
        if (!expire(event.atUnixMilli)) project();
    });
    ctx.on("strike.collectible",function(event) {
        if (!accept(event) || ctx.state.phase !== "ascent" || event.name !== "chest") return;
        ctx.state.phase = "wizards";
        resetWizardEvidence();
        project();
    });
    ctx.on("strike.squad",function(event) {
        if (!accept(event)) return;
        if (event.name !== "wizards") {
            common.observeSquad(ctx,event);
            return;
        }
        var boss = ctx.state.squads.wizards || (ctx.state.squads.wizards = {});
        if (boss.authorityGeneration !== event.authorityGeneration) boss.cleared = false;
        if (!MissionCommon.observeQuotaClear(boss,event)) return;
        boss.cleared = true;
        // A final death incident can follow the quota report. Retain this
        // allocation's combat authority until all three deaths arrive; the
        // completion projection retires demand after both witnesses agree.
        finish();
    });
    ctx.on("strike.quest.kill",function(event) {
        if (!accept(event) || ctx.state.phase !== "wizards" || event.name !== "wizards" || typeof event.serial !== "string") return;
        if (!Number.isInteger(event.authorityGeneration) || event.authorityGeneration <= 0) return;
        if (ctx.state.wizardKillGeneration !== event.authorityGeneration) {
            resetWizardEvidence();
            ctx.state.wizardKillGeneration = event.authorityGeneration;
        }
        if (ctx.state.wizardKillSerials[event.serial]) return;
        ctx.state.wizardKillSerials[event.serial] = true;
        ctx.state.wizardKills = Math.min(3,ctx.state.wizardKills + 1);
        finish();
    });
    ctx.on("strike.shadow.elapsed",function(event) {
        if (event.deadline !== ctx.state.deadline) return;
        expire(event.atUnixMilli);
    });
    ctx.on("strike.observation.restarted",function() {
        common.restartObservations(ctx.state);
        ctx.state.scene = "";
        // Recreated allocations cannot inherit a prior Wizard kill count.
        // The earned chest stays open and the original deadline still applies.
        resetWizardEvidence();
    });
    ctx.on("combat.report",function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state,event,MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx,event,MissionCommon.strikeCombat);
        if (common.isCheckpointWipe(event)) MissionCommon.interruptCheckpoint(ctx.state, event);
    });
    ctx.on("strike.checkpoint.retry",function(event) {
        if (ctx.state.completed || !ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
        ctx.state.checkpointRequired = false;
        ctx.state.phase = "waiting";
        ctx.state.deadline = 0;
        resetWizardEvidence();
        // The scheduler starts the new clock only after owned play resumes.
    });
    ctx.on("player.respawned",function(event) {
        if (ctx.state.checkpointRequired || !ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        // A teammate revived before the shared reset committed. Keep current
        // populations, scanner challenges and earned attempt state intact.
        if (event.checkpointCancelled === true) return;
        common.restartObservations(ctx.state);
        resetWizardEvidence();
        // Projection restarts the final population. A consumed old quota
        // cannot retire that replacement or corroborate its new deaths.
        delete ctx.state.squads.wizards;
        project();
    });
    ctx.on("mission.countdown.elapsed",function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results",{id:"shadow-call"});
    });
})
