(function(ctx) {
    function present(id) { MissionCommon.presentation(ctx, id); }
    var common = AuthoredStrikeCommon;
    var guards = ["guard_1", "guard_2", "guard_3", "guard_4", "guard_5", "guard_6"];
    function music(mask, restore) {
        if (ctx.state.nexusMusicMask === mask && !restore) return;
        ctx.state.nexusMusicMask = mask;
        ctx.emit("encounter.activate", {id:mask ? "nexus_music_" + mask : "nexus_music_stop"});
    }
    function restoreMusic() {
        if (ctx.state.scene === "ruins" && ctx.state.phase === "boss" && !ctx.state.interrupted)
            music(ctx.state.reinforcements >= 2 ? 4 : 2, true);
    }
    function recoverUnavailableSekrion() {
        if (ctx.state.completed || ctx.state.scene !== "ruins" || ctx.state.phase !== "boss") return;
        var proof = common.unavailableActorRecovery(ctx.state, "sekrion", ctx.state.sekrionRecovery,
            ctx.state.sekrionRetiredProof);
        if (!proof) return;
        // Passive proof can describe a newer published life than held active
        // bookkeeping. Only the accessor qualifies its generation and attempt.
        ctx.state.sekrionRecovery = {generation:proof.generation, epoch:proof.epoch, issued:true};
        ctx.emit("encounter.activate", {id:"nexus_recover_sekrion"});
    }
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
        delete ctx.state.sekrionRecovery;
        delete ctx.state.sekrionRetiredProof;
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
        music(0);
        present("complete");
        ctx.emit("activity.complete", {id:"nexus"});
    }
    ctx.on("activity.ready", function() {
        if (ctx.state.ready) return;
        common.initialize(ctx.state);
        ctx.state.ready = true;
        ctx.state.engineeringComplete = false;
        ctx.state.clearedApproachGroups = {};
        ctx.state.nexusMusicMask = 0;
        ctx.state.presentationArrivalPending = true;
        objective("approach", "nexus_engineering");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (!ctx.state.ready || ctx.state.completed || event.id === ctx.state.scene) return;
        // Only committed authored destinations retire arena music. A transient
        // observation reset during reconnect keeps the earned activation age.
        if (ctx.state.scene === "ruins" && ["commons", "engineering", "dig_site"].indexOf(event.id) >= 0)
            music(0);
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
            // The line is positively heard on the upper route. Its exact
            // retail volume remains unresolved; use the first earned Dig Site
            // admission without replaying it from an older completed snapshot.
            if (ctx.state.engineeringComplete && ctx.state.presentationDigSitePending) {
                present("dig-site");
                delete ctx.state.presentationDigSitePending;
            }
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
            ctx.state.presentationDigSitePending = true;
            ctx.emit("encounter.activate", {id:"nexus_engineering_clear"});
            present("upper-open");
            objective("travel", "nexus_travel");
        } else {
            present("boss-open");
            objective("boss", "nexus_boss");
            ctx.emit("encounter.activate", {id:"nexus_boss"});
            // A/B recordings support this passage during the earned boss fight.
            // This is an inferred event anchor, not a recovered native timer.
            music(2);
            spawnEnforcer();
        }
    });
    ctx.on("strike.trigger", function(event) {
        // This authored player trigger is paired with the overlook dialogue.
        // Arrival alone is insufficient, and a late crossing after the guard
        // encounter cannot invent a missed earlier announcement.
        if (!common.accept(ctx.state, event) || event.name !== "overlook" ||
            ctx.state.scene !== "ruins" || ctx.state.phase !== "guards" ||
            !ctx.state.engineeringComplete) return;
        present("overlook");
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
                // The second allowed passage is heard while Sekrion is alive
                // late in both fights; use the existing final support gate.
                if (index === 1) music(4);
            }
        });
    });
    ctx.on("strike.actor.killed", function(event) {
        if (ctx.state.phase !== "boss" || event.name !== "sekrion") return;
        common.observeKill(ctx.state, event);
        completeBoss();
    });
    ctx.on("strike.sekrion.recovery.acknowledged", function(event) {
        if (!common.accept(ctx.state, event)) return;
        var request = ctx.state.sekrionRecovery;
        var actor = ctx.state.actors.sekrion;
        // This separate producer checks the successful selected writer; the
        // generic actor getter can otherwise describe still-staged authority.
        if (request && request.epoch === ctx.state.sceneEpoch && actor &&
            Number.isInteger(event.generation) && event.generation > 0 && event.generation !== request.generation &&
            actor.generation === event.generation && actor.authorityGeneration === event.generation &&
            actor.sequence === event.sequence)
            delete ctx.state.sekrionRecovery;
    });
    ctx.on("strike.sekrion.retirement-qualified", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.phase !== "boss") return;
        var actor = ctx.state.actors.sekrion;
        if (actor && actor.generation === event.generation && actor.authorityGeneration === event.generation &&
            actor.sequence === event.sequence && actor.retired === true && actor.bodyVitality === 0)
            ctx.state.sekrionRetiredProof = {generation:event.generation, sequence:event.sequence,
                epoch:ctx.state.sceneEpoch, observationEpoch:ctx.state.observationEpoch};
    });
    ctx.on("strike.observation.restarted", function() {
        if (ctx.state.ready) {
            recoverUnavailableSekrion();
            delete ctx.state.sekrionRetiredProof;
            common.restartObservations(ctx.state);
            ctx.state.upperOccupied = false;
            ctx.state.upperSequence = 0;
            delete ctx.state.enforcerDeadline;
            restoreMusic();
        }
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.ready || ctx.state.completed || !ctx.state.interrupted ||
            event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        // A proposed modern wipe can still be cancelled. Retire playback only
        // after the checkpoint reload and fresh-player barrier commit retry.
        music(0);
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
                (MissionCommon.checkpointScene(ctx.state, event) === "engineering" || MissionCommon.checkpointScene(ctx.state, event) === "dig_site"))) {
            // Historical interruption already stops this occurrence; modern
            // proposals retain it until retry commits or a revive cancels it.
            if (MissionCommon.interruptCheckpoint(ctx.state, event) && event.checkpointWipe !== true)
                music(0);
        }
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
    });
    ctx.on("player.respawned", function(event) {
        if (event.checkpointCancelled === true) {
            if (event.scene === MissionCommon.checkpointScene(ctx.state) && event.epoch === ctx.state.sceneEpoch) {
                MissionCommon.finishCheckpointCancellation(ctx.state, event);
                ctx.state.interrupted = false;
                restoreMusic();
            }
            return;
        }
        if (event.scene === MissionCommon.checkpointScene(ctx.state) && event.epoch === ctx.state.sceneEpoch && ctx.state.interrupted) {
            MissionCommon.finishCheckpointCancellation(ctx.state, event);
            ctx.state.interrupted = false;
            recoverUnavailableSekrion();
            delete ctx.state.sekrionRetiredProof;
            common.restartObservations(ctx.state);
            restoreMusic();
        }
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"nexus"});
    });
})
