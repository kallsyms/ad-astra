(function(ctx) {
    var common = AuthoredStrikeCommon;
    var graveShriekers = ["sq_m7_shrieker1", "sq_m7_shrieker2", "sq_m7_shrieker3"];

    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
    function objective(id) { ctx.emit("objective.activate", {id:id}); }
    function graveClear() {
        return graveShriekers.every(function(name) {
            return ctx.state.squads[name] && ctx.state.squads[name].cleared === true;
        });
    }
    function restoreScene() {
        if (!ctx.state.ready || ctx.state.completed) return;
        if (ctx.state.scene === "temple") {
            ctx.state.phase = "temple";
            effect(ctx.state.templeReached ? "temple-open" : "temple");
            objective(ctx.state.templeReached ? "selection" : "temple");
        } else if (ctx.state.scene === "grave" && ctx.state.templeReached) {
            ctx.state.phase = ctx.state.graveCleared ? "grave-open" : "grave";
            effect(ctx.state.phase);
            objective("selection");
        } else if (ctx.state.scene === "chamber" && ctx.state.graveCleared) {
            ctx.state.phase = ctx.state.wakersCleared ? "soul" : ctx.state.ogreCleared ? "wakers" :
                ctx.state.chamberStage === "deck" ? "ogre" : ctx.state.chamberStage;
            effect(ctx.state.phase);
            objective(ctx.state.phase === "soul" || ctx.state.phase === "wakers" ? "soul" : "hall");
        } else {
            ctx.state.phase = "travel";
            objective(ctx.state.templeReached ? "selection" : "temple");
        }
    }

    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.ready = false;
        ctx.state.phase = "loading";
        ctx.state.templeReached = false;
        ctx.state.graveCleared = false;
        ctx.state.chamberStage = "twist";
        ctx.state.ogreCleared = false;
        ctx.state.wakersCleared = false;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.ready || ctx.state.completed) return;
        ctx.state.ready = true;
        restoreScene();
    });
    ctx.on("strike.scene.ready", function(event) {
        if (!ctx.state.ready || ctx.state.completed ||
            event.epoch !== ctx.state.sceneEpoch || event.observationEpoch !== ctx.state.observationEpoch ||
            event.id === ctx.state.scene && !ctx.state.needsRestore) return;
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else common.enterScene(ctx.state, event.id);
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        restoreScene();
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event)) return;
        if (ctx.state.scene === "temple" && ctx.state.phase === "temple" && event.name === "temple_arrival") {
            ctx.state.templeReached = true;
            effect("temple-open");
            objective("selection");
            return;
        }
        if (ctx.state.scene !== "chamber" || !ctx.state.graveCleared || ctx.state.ogreCleared) return;
        var next = {twist:{trigger:"cave_approach", stage:"cave"},
                    cave:{trigger:"hall_approach", stage:"hall"},
                    hall:{trigger:"deck_approach", stage:"deck"}};
        var advance = next[ctx.state.chamberStage];
        if (!advance || event.name !== advance.trigger) return;
        ctx.state.chamberStage = advance.stage;
        restoreScene();
    });
    ctx.on("strike.squad", function(event) {
        if (!common.accept(ctx.state, event) || !common.observeSquad(ctx, event)) return;
        // The guide requires the three World’s Grave Shriekers. Population
        // exhaustion remains separate from the selected player's kill count.
        if (ctx.state.scene === "grave" && ctx.state.phase === "grave" && graveClear()) {
            ctx.state.graveCleared = true;
            restoreScene();
        }
    });
    function actor(event, killed, destroyed) {
        if (!common.accept(ctx.state, event)) return;
        if (killed) common.observeKill(ctx.state, event);
        else if (destroyed) common.observeDestruction(ctx.state, event);
        else common.observeActor(ctx.state, event);
        if (ctx.state.scene !== "chamber" || !ctx.state.graveCleared) return;
        if (event.name === "ogre" && ctx.state.phase === "ogre" && common.actorDead(ctx.state, "ogre")) {
            ctx.state.ogreCleared = true;
            common.presentation(ctx, "wakers");
            restoreScene();
        } else if (event.name === "soul" && ctx.state.phase === "soul" && ctx.state.wakersCleared &&
                   common.actorDead(ctx.state, "soul")) {
            ctx.state.completed = true;
            ctx.state.phase = "mission_complete";
            effect("finished");
            common.presentation(ctx, "finished");
            ctx.emit("activity.complete", {id:"the-wakening"});
        }
    }
    ctx.on("strike.actor", function(event) { actor(event, false, false); });
    ctx.on("strike.actor.killed", function(event) { actor(event, true, false); });
    ctx.on("strike.actor.destroyed", function(event) { actor(event, false, true); });
    ctx.on("strike.actor.cohort.dead", function(event) {
        if (!common.accept(ctx.state, event) || !event.trusted || event.id !== "wakers" ||
            ctx.state.scene !== "chamber" || ctx.state.phase !== "wakers" ||
            !ctx.state.ogreCleared || ctx.state.wakersCleared) return;
        // This is one finite four-key proof. No individual Waker terminal or
        // incident ordering is assigned to its indistinguishable wire tuple.
        ctx.state.wakersCleared = true;
        common.presentation(ctx, "crystal");
        restoreScene();
    });
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
        ctx.state.needsRestore = true;
        ctx.state.sceneToRestore = ctx.state.scene;
        ctx.state.scene = "";
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (MissionCommon.isCheckpointWipe(event) &&
            ["temple", "grave", "chamber"].indexOf(MissionCommon.checkpointScene(ctx.state, event)) >= 0) MissionCommon.interruptCheckpoint(ctx.state, event);
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
        restoreScene();
    });
    ctx.on("player.respawned", function(event) {
        event = event || {};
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
        ctx.emit("activity.results", {id:"the-wakening"});
    });
})
