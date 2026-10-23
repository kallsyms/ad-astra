(function(ctx) {
    var common = AuthoredStrikeCommon;
    var graveShriekers = ["sq_m7_shrieker1", "sq_m7_shrieker2", "sq_m7_shrieker3"];
    var templeStages = ["temple-bowl", "temple-tube", "temple-floor"];

    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
    function objective(id) { ctx.emit("objective.activate", {id:id}); }
    function travel(id) {
        // Historical snapshots cannot earn finite speech during restoration.
        if (!ctx.state.travelCues || ctx.state.travelCues[id]) return;
        ctx.state.travelCues[id] = true;
        common.presentation(ctx, id);
    }
    function migrate() {
        if (!ctx.state.populationClears) {
            ctx.state.populationClears = {};
            Object.keys(ctx.state.squads || {}).forEach(function(name) {
                if (ctx.state.squads[name].cleared === true) ctx.state.populationClears[name] = true;
            });
        }
        if (!ctx.state.templeStages) {
            // Previous policy allocated all Temple groups on admission. Retain
            // that earned uncertainty without inventing any completed deaths.
            ctx.state.templeStages = {};
            if (ctx.state.scene === "temple" || ctx.state.sceneToRestore === "temple" || ctx.state.templeReached)
                templeStages.forEach(function(id) { ctx.state.templeStages[id] = true; });
        }
    }
    function graveClear() {
        return graveShriekers.every(function(name) { return ctx.state.populationClears[name] === true; });
    }
    function music(id, force) {
        if (!force && ctx.state.musicPolicy === id) return;
        ctx.state.musicPolicy = id;
        effect("music/" + id);
    }
    function restoreMusic(force) {
        if (ctx.state.completed || ctx.state.interrupted) return;
        if (ctx.state.scene === "temple" && ctx.state.templeStages["temple-tube"])
            music(ctx.state.templeStages["temple-floor"] ? "launch-2" : "launch-1", force);
        else if (ctx.state.scene === "chamber" && ctx.state.graveCleared)
            music(ctx.state.wakersCleared ? "selection-4" : ctx.state.ogreCleared ? "selection-2" : "selection-1", force);
    }
    function stopMusic() {
        if (ctx.state.musicPolicy && ctx.state.musicPolicy !== "stop") music("stop");
    }
    function prepareRecovery() {
        var scene = ctx.state.scene || ctx.state.sceneToRestore;
        if (scene !== "chamber" || !ctx.state.graveCleared || ctx.state.completed) return;
        if (!ctx.state.recoverActors) ctx.state.recoverActors = {};
        if (ctx.state.ogreCleared && !ctx.state.wakersCleared) {
            // Partial native proof has no individual Waker assignment. Losing
            // its scope requires a fresh whole cohort, never a guessed survivor.
            ctx.state.recoverActors.wakers = true;
            return;
        }
        var id = ctx.state.wakersCleared ? "soul" : ctx.state.chamberStage === "deck" ? "ogre" : "";
        var actor = ctx.state.actors && ctx.state.actors[id];
        if (id && actor && Number.isInteger(actor.authorityGeneration) && actor.authorityGeneration > 0 &&
            (actor.killReported === true || actor.destructionReported === true ||
             actor.generation === actor.authorityGeneration && actor.retired === true))
            ctx.state.recoverActors[id] = true;
    }
    function restoreScene(restarting) {
        if (!ctx.state.ready || ctx.state.completed) return;
        migrate();
        var id = "";
        if (ctx.state.scene === "temple") {
            ctx.state.phase = "temple";
            id = ctx.state.templeReached ? "temple-open" : "temple";
            objective(ctx.state.templeReached ? "selection" : "temple");
        } else if (ctx.state.scene === "grave" && ctx.state.templeReached) {
            ctx.state.phase = ctx.state.graveCleared ? "grave-open" : "grave";
            id = ctx.state.phase;
            objective("selection");
        } else if (ctx.state.scene === "chamber" && ctx.state.graveCleared) {
            ctx.state.phase = ctx.state.wakersCleared ? "soul" : ctx.state.ogreCleared ? "wakers" :
                ctx.state.chamberStage === "deck" ? "ogre" : ctx.state.chamberStage;
            id = ctx.state.phase;
            objective(ctx.state.phase === "soul" || ctx.state.phase === "wakers" ? "soul" : "hall");
        } else {
            ctx.state.phase = "travel";
            objective(ctx.state.templeReached ? "selection" : "temple");
        }
        if (id) {
            var recovering = !restarting && ctx.state.recoverActors && ctx.state.recoverActors[id];
            effect((restarting ? "restart/" : recovering ? "recover/" : "") + id);
            if (recovering) delete ctx.state.recoverActors[id];
        }
        restoreMusic(true);
    }

    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.ready = false;
        ctx.state.phase = "loading";
        ctx.state.templeReached = false;
        ctx.state.templeStages = {};
        ctx.state.populationClears = {};
        ctx.state.visitedScenes = {};
        ctx.state.travelCues = {};
        ctx.state.arrivalPresentationPending = true;
        ctx.state.arrivalPresentationEarned = false;
        ctx.state.introPresentationActive = false;
        ctx.state.musicPolicy = "";
        ctx.state.recoverActors = {};
        ctx.state.graveCleared = false;
        ctx.state.chamberStage = "twist";
        ctx.state.ogreCleared = false;
        ctx.state.wakersCleared = false;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.ready || ctx.state.completed) return;
        ctx.state.ready = true;
        restoreScene(false);
    });
    ctx.on("strike.scene.ready", function(event) {
        if (!ctx.state.ready || ctx.state.completed ||
            event.epoch !== ctx.state.sceneEpoch || event.observationEpoch !== ctx.state.observationEpoch ||
            event.id === ctx.state.scene && !ctx.state.needsRestore) return;
        migrate();
        var previous = ctx.state.needsRestore ? ctx.state.sceneToRestore : ctx.state.scene;
        var restoring = ctx.state.needsRestore || !ctx.state.travelCues ||
            !!(ctx.state.visitedScenes && ctx.state.visitedScenes[event.id]);
        if (previous && previous !== event.id) {
            prepareRecovery();
            if (previous === "temple" || previous === "chamber") stopMusic();
            if (ctx.state.introPresentationActive) {
                effect("music/intro-stop");
                ctx.state.introPresentationActive = false;
            }
        }
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else common.enterScene(ctx.state, event.id);
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        restoreScene(false);
        // Re-enable source monitors only when admitting a scene, not at every
        // population restore. Already-inside reports need no new crossing.
        effect("routes-" + event.id);
        if (ctx.state.arrivalPresentationPending === true) {
            ctx.state.arrivalPresentationPending = false;
            if (event.id === "route-6" && !restoring) {
                ctx.state.introPresentationActive = true;
                ctx.state.arrivalPresentationEarned = true;
                effect("music/intro");
                travel("landing");
            }
        }
        if (!restoring && ctx.state.arrivalPresentationEarned === true && event.id === "temple") travel("temple-near");
        if (!ctx.state.visitedScenes) ctx.state.visitedScenes = {};
        ctx.state.visitedScenes[event.id] = true;
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event)) return;
        migrate();
        if (ctx.state.scene === "temple" && templeStages.indexOf(event.name) >= 0) {
            if (!ctx.state.templeStages[event.name]) {
                ctx.state.templeStages[event.name] = true;
                effect(event.name);
                restoreMusic(false);
            }
            return;
        }
        if (ctx.state.scene === "temple" && event.name === "temple-inner") {
            travel("temple-roar");
            return;
        }
        if (ctx.state.scene === "temple" && ctx.state.phase === "temple" && event.name === "temple_arrival") {
            ctx.state.templeReached = true;
            effect("temple-open");
            objective("selection");
            return;
        }
        if (ctx.state.scene !== "chamber" || !ctx.state.graveCleared) return;
        if (event.name === "selection-near") { travel("selection-near"); return; }
        if (ctx.state.ogreCleared) return;
        var next = {twist:{trigger:"cave_approach", stage:"cave"},
                    cave:{trigger:"hall_approach", stage:"hall"},
                    hall:{trigger:"deck_approach", stage:"deck"}};
        var advance = next[ctx.state.chamberStage];
        if (!advance || event.name !== advance.trigger) return;
        ctx.state.chamberStage = advance.stage;
        if (advance.stage === "deck") travel("deck-near");
        restoreScene(false);
    });
    ctx.on("strike.squad", function(event) {
        if (!common.accept(ctx.state, event)) return;
        migrate();
        if (ctx.state.scene === "grave" && !ctx.state.templeReached ||
            ctx.state.scene === "chamber" && !ctx.state.graveCleared) return;
        if (ctx.state.scene === "temple") {
            var stage = /^sq_bowl_/.test(event.name) ? "temple-bowl" : /^sq_tube_/.test(event.name) ? "temple-tube" :
                /^sq_floor_/.test(event.name) ? "temple-floor" : "";
            if (!stage || !ctx.state.templeStages[stage]) return;
        }
        if (!common.observeSquad(ctx, event)) return;
        ctx.state.populationClears[event.name] = true;
        if (ctx.state.scene === "grave" && ctx.state.phase === "grave" && graveClear()) {
            ctx.state.graveCleared = true;
            restoreScene(false);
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
            restoreScene(false);
        } else if (event.name === "soul" && ctx.state.phase === "soul" && ctx.state.wakersCleared &&
                   common.actorDead(ctx.state, "soul")) {
            ctx.state.completed = true;
            ctx.state.phase = "mission_complete";
            stopMusic();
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
        ctx.state.wakersCleared = true;
        common.presentation(ctx, "crystal");
        restoreScene(false);
    });
    ctx.on("strike.observation.restarted", function() {
        prepareRecovery();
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
            ["temple", "grave", "chamber"].indexOf(MissionCommon.checkpointScene(ctx.state, event)) >= 0 &&
            MissionCommon.interruptCheckpoint(ctx.state, event) && !ctx.state.checkpointTarget) stopMusic();
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        stopMusic();
        common.retry(ctx.state);
        ctx.state.recoverActors = {};
        // Explicit retry may replace this scene's allocated cohorts; ordinary
        // Resume and temporary wipe cancellation never take this branch.
        Object.keys(ctx.state.populationClears || {}).forEach(function(name) {
            if (ctx.state.scene === "temple" && /^(sq_bowl_|sq_tube_|sq_floor_)/.test(name) ||
                ctx.state.scene === "grave" && /^sq_m7_/.test(name) && !ctx.state.graveCleared ||
                ctx.state.scene === "chamber" && !/^sq_m7_/.test(name)) delete ctx.state.populationClears[name];
        });
        restoreScene(true);
        effect("routes-" + ctx.state.scene);
    });
    ctx.on("player.respawned", function(event) {
        event = event || {};
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (event.checkpointCancelled === true) return;
        prepareRecovery();
        common.restartObservations(ctx.state);
        restoreScene(false);
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"the-wakening"});
    });
})
