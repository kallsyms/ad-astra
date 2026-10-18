(function(ctx) {
    function present(id) { MissionCommon.presentation(ctx, id); }
    var common = AuthoredStrikeCommon;
    var guards = ["guard_1", "guard_2", "guard_3", "guard_4", "guard_5", "guard_6"];
    // Retail recurs while players remain on the ledge. Its exact interval is
    // unrecovered; keep the reconstruction explicit and one live cohort only.
    var enforcerRespawnMilliseconds = 30000;
    function spawnEnforcer() {
        if (ctx.state.phase !== "boss" || !ctx.state.upperOccupied || ctx.state.enforcerActive) return;
        delete ctx.state.enforcerDeadline;
        ctx.state.enforcerActive = true;
        ctx.state.enforcerRevision++;
        delete ctx.state.squads.enforcer;
        ctx.emit("encounter.activate", {id:"nexus_enforcer"});
    }
    function cleared(names) {
        return names.every(function(name) {
            return ctx.state.squads[name] && ctx.state.squads[name].cleared;
        });
    }
    function objective(phase, name) {
        ctx.state.phase = phase;
        ctx.emit("objective.activate", {id:name});
    }
    function startEngineering() {
        if (ctx.state.engineeringComplete) return;
        ctx.state.servitorStage = 1;
        present("servitors");
        objective("servitors", "nexus_servitors");
        ctx.emit("encounter.activate", {id:"nexus_engineering"});
    }
    function startArena() {
        if (!ctx.state.engineeringComplete) return;
        ctx.state.reinforcements = 0;
        ctx.state.upperOccupied = false;
        ctx.state.upperSequence = 0;
        ctx.state.enforcerActive = false;
        ctx.state.enforcerRevision = 0;
        delete ctx.state.enforcerDeadline;
        objective("guards", "nexus_guards");
        ctx.emit("encounter.activate", {id:"nexus_guards"});
    }
    function completeBoss() {
        if (ctx.state.phase !== "boss" || !common.actorDead(ctx.state, "sekrion")) return;
        ctx.state.completed = true;
        delete ctx.state.enforcerDeadline;
        ctx.state.phase = "mission_complete";
        ctx.emit("encounter.activate", {id:"nexus_finished"});
        present("complete");
        ctx.emit("activity.complete", {id:"nexus"});
    }
    ctx.on("activity.ready", function() {
        if (ctx.state.ready) return;
        common.initialize(ctx.state);
        ctx.state.ready = true;
        ctx.state.engineeringComplete = false;
        ctx.state.clearedApproachGroups = {};
        ctx.state.presentationArrivalPending = true;
        objective("approach", "nexus_engineering");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (!ctx.state.ready || ctx.state.completed || event.id === ctx.state.scene) return;
        common.enterScene(ctx.state, event.id);
        // A native area unload removes its allocated actors. Reconstruct an
        // unfinished fight on return; completed earlier gates remain earned.
        if (event.id === "engineering" && !ctx.state.engineeringComplete) {
            startEngineering();
        } else if (event.id === "engineering" && ctx.state.engineeringComplete) {
            ctx.emit("encounter.activate", {id:"nexus_engineering_clear"});
            objective("travel", "nexus_travel");
        } else if (event.id === "ruins" && ctx.state.engineeringComplete) {
            startArena();
        } else if (event.id === "dig_site") {
            ctx.emit("encounter.activate", {id:"nexus_dig_site"});
        }
        if (ctx.state.presentationArrivalPending) {
            present("arrival");
            delete ctx.state.presentationArrivalPending;
        }
    });
    ctx.on("strike.squad", function(event) {
        if (typeof event.name === "string" && event.name.indexOf("optional:") === 0) {
            if (common.observeSquad(ctx, event)) {
                if (!ctx.state.clearedApproachGroups) ctx.state.clearedApproachGroups = {};
                ctx.state.clearedApproachGroups[event.name] = true;
            }
            return;
        }
        if (event.name === "enforcer") {
            if (ctx.state.phase === "boss" && common.observeSquad(ctx, event)) {
                ctx.state.enforcerActive = false;
                if (ctx.state.upperOccupied && Number.isFinite(event.atUnixMilli))
                    ctx.state.enforcerDeadline = event.atUnixMilli + enforcerRespawnMilliseconds;
            }
            return;
        }
        var required = ctx.state.phase === "servitors" ?
            (ctx.state.servitorStage === 1 ? ["servitor_1"] : ["servitor_2", "servitor_3"]) :
            ctx.state.phase === "guards" ? guards : [];
        if (required.indexOf(event.name) < 0 || !common.observeSquad(ctx, event)) return;
        if (!cleared(required)) {
            if (ctx.state.phase === "servitors") ctx.emit("objective.activate", {id:"nexus_servitors"});
            return;
        }
        if (ctx.state.phase === "servitors") {
            if (ctx.state.servitorStage === 1) {
                ctx.state.servitorStage = 2;
                ctx.emit("objective.activate", {id:"nexus_servitors"});
                ctx.emit("encounter.activate", {id:"nexus_servitors_2"});
                return;
            }
            ctx.state.engineeringComplete = true;
            ctx.emit("encounter.activate", {id:"nexus_engineering_clear"});
            present("upper-open");
            objective("travel", "nexus_travel");
        } else {
            present("boss-open");
            objective("boss", "nexus_boss");
            ctx.emit("encounter.activate", {id:"nexus_boss"});
            spawnEnforcer();
        }
    });
    ctx.on("strike.monitor", function(event) {
        if (!common.accept(ctx.state, event) || event.name !== "upper_ledge" ||
            !Number.isInteger(event.sequence) || event.sequence <= ctx.state.upperSequence) return;
        ctx.state.upperSequence = event.sequence;
        ctx.state.upperOccupied = event.count > 0;
        if (!ctx.state.upperOccupied) delete ctx.state.enforcerDeadline;
        else if (!ctx.state.enforcerDeadline) spawnEnforcer();
    });
    ctx.on("strike.enforcer.elapsed", function(event) {
        if (ctx.state.completed || ctx.state.interrupted || event.scene !== ctx.state.scene ||
            event.epoch !== ctx.state.sceneEpoch || event.revision !== ctx.state.enforcerRevision ||
            event.deadline !== ctx.state.enforcerDeadline || event.atUnixMilli < event.deadline) return;
        delete ctx.state.enforcerDeadline;
        spawnEnforcer();
    });
    ctx.on("strike.actor", function(event) {
        if (ctx.state.phase !== "boss" || event.name !== "sekrion") return;
        var health = common.observeActor(ctx.state, event);
        completeBoss();
        if (ctx.state.completed || health === null || health <= 0) return;
        // Conservative reconstruction of two reinforcement rounds. Native
        // shield rotation belongs to Sekrion's actor, not this health policy.
        [10, 5].forEach(function(threshold, index) {
            if (health <= threshold && ctx.state.reinforcements <= index) {
                ctx.state.reinforcements = index + 1;
                ctx.emit("encounter.activate", {id:"nexus_adds_" + (index + 1)});
            }
        });
    });
    ctx.on("strike.actor.killed", function(event) {
        if (ctx.state.phase !== "boss" || event.name !== "sekrion") return;
        common.observeKill(ctx.state, event);
        completeBoss();
    });
    ctx.on("strike.observation.restarted", function() {
        if (ctx.state.ready) {
            common.restartObservations(ctx.state);
            ctx.state.upperOccupied = false;
            ctx.state.upperSequence = 0;
            delete ctx.state.enforcerDeadline;
        }
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.ready || ctx.state.completed || !ctx.state.interrupted ||
            event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
        if (ctx.state.scene === "engineering") {
            if (ctx.state.engineeringComplete) {
                ctx.emit("encounter.activate", {id:"nexus_engineering_clear"});
                objective("travel", "nexus_travel");
            } else startEngineering();
        }
        if (ctx.state.scene === "dig_site" && ctx.state.engineeringComplete) {
            ctx.emit("encounter.activate", {id:"nexus_dig_site"});
            objective("travel", "nexus_travel");
        }
        if (ctx.state.scene === "ruins") startArena();
    });
    ctx.on("combat.report", function(event) {
        if (!ctx.state.ready || ctx.state.completed) return;
        if (MissionCommon.isCheckpointWipe(event) && (ctx.state.phase === "servitors" ||
            ctx.state.phase === "guards" || ctx.state.phase === "boss" ||
            event.checkpointWipe === true && ctx.state.phase === "travel" && ctx.state.engineeringComplete &&
                (MissionCommon.checkpointScene(ctx.state, event) === "engineering" || MissionCommon.checkpointScene(ctx.state, event) === "dig_site"))) MissionCommon.interruptCheckpoint(ctx.state, event);
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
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
        ctx.emit("activity.results", {id:"nexus"});
    });
})
