(function(ctx) {
    var common = AuthoredStrikeCommon;
    var groups = {
        office: ["sq_office_cabal_support1", "sq_office_cabal_support2", "sq_office_cabal_support3", "sq_office_cabal_support4", "sq_office_cabal_support5", "sq_office_cabal_support6"],
        atrium: ["sq_atrium_dn_cabal_support1", "sq_atrium_dn_cabal_support2", "sq_atrium_dn_cabal_support3", "sq_atrium_dn_cabal_support4", "sq_atrium_dn_vex_support1", "sq_atrium_dn_vex_support2", "sq_atrium_up_cabal_support1", "sq_atrium_up_cabal_support2", "sq_atrium_up_cabal_support3"],
        "room-1": ["sq_room0_support1", "sq_room1_anchor1", "sq_room1_support1", "sq_room1_support2", "sq_room1_support3", "sq_room1_support4", "sq_room1_support5", "sq_room1_support6"],
        "room-2": ["sq_room2_support1", "sq_room2_support2"],
        "wave-1": ["sq_room3_wave1_support1", "sq_room3_wave1_support2", "sq_room3_wave1_support3"],
        "wave-2": ["sq_room3_wave2_support1", "sq_room3_wave2_support2", "sq_room3_wave2_support3"],
        "wave-3": ["sq_room3_wave3_support1", "sq_room3_wave3_support2", "sq_room3_wave3_support3"]
    };
    function effect(id) { ctx.emit("encounter.activate", {id: id}); }
    function objective(id) { ctx.emit("objective.activate", {id: id}); }
    function cleared(id) {
        return groups[id].every(function(name) { return ctx.state.clearedGroups[name] === true; });
    }
    function choose(phase, encounter, target, force, allocationRetry) {
        if (!force && ctx.state.phase === phase) {
            // Newly earned occupancy updates the remaining triggers. It
            // must not restart the cohort that is still being fought.
            effect("refresh");
            objective(target);
            return;
        }
        ctx.state.phase = phase;
        effect(allocationRetry && groups[encounter] ? "retry/" + encounter : encounter);
        objective(target);
        effect("music");
    }
    function restoreScene(force, allocationRetry) {
        function project(phase, encounter, target) { choose(phase, encounter, target, force, allocationRetry); }
        if (ctx.state.scene === "hollows" && !ctx.state.feedScanned) {
            if (!ctx.state.cityReached) project("reach-city", "city", "city");
            else if (!ctx.state.signalLocated) project("signal", "signal", "signal");
            else project("feed", "feed", "feed");
        } else if (ctx.state.scene === "atrium" && ctx.state.feedScanned) {
            if (!ctx.state.atriumEntered) project("enter-atrium", "travel", "skyscraper");
            else if (!ctx.state.officeCleared) project("office", "office", "ascend");
            else if (!ctx.state.atriumTraversed) project("atrium", "atrium", "ascend");
            else project("reach-overwatch", "travel", "overwatch");
        } else if (ctx.state.scene === "penthouse" && ctx.state.feedScanned && ctx.state.officeCleared && ctx.state.atriumTraversed) {
            if (!ctx.state.penthouseReached) project("reach-overwatch", "overwatch", "overwatch");
            // Occupants guard the approach before the broad room2/3 recon
            // volume. The later traversal must not be needed to spawn them.
            else if (!ctx.state.room1Cleared) project("room-1", "room-1", ctx.state.reconReached ? "cabal" : "recon");
            else if (!ctx.state.reconReached) project("recon", "recon", "recon");
            else if (!ctx.state.room2Entered) project("reach-room-2", "travel", "cabal");
            else if (!ctx.state.room2Cleared) project("room-2", "room-2", "cabal");
            else if (!ctx.state.room3Entered) project("reach-room-3", "travel", "cabal");
            else if (!ctx.state.clearedWaves["1"]) project("wave-1", "wave-1", "cabal");
            else if (!ctx.state.clearedWaves["2"]) project("wave-2", "wave-2", "cabal");
            else if (!ctx.state.majorEntered) project("await-major", "await-major", "cabal");
            else if (!ctx.state.clearedWaves["3"] || ctx.state.clearedActors.major !== true) project("wave-3", "wave-3", "cabal");
            else {
                common.presentation(ctx, "seq_d_penthouse_travel_s01");
                project("machine", "machine", "machine");
            }
        } else {
            // A future preload cannot manufacture a passage or expose a scan.
            var target = !ctx.state.feedScanned ? "city" : !ctx.state.officeCleared || !ctx.state.atriumTraversed ? "skyscraper" : "overwatch";
            project("travel", "travel", target);
        }
        recoverRetiredRequiredActor();
    }
    function rememberRetiredRequiredActor() {
        if (ctx.state.completed || ctx.state.scene !== "penthouse" || ctx.state.phase !== "wave-3" ||
            !(ctx.state.majorEntered) || ctx.state.clearedActors.major === true) return;
        var actor = ctx.state.actors && ctx.state.actors.major;
        // restartObservations removes generation/vitality, but a stale retired
        // boolean may remain. Only an explicit current lifetime can request it.
        if (actor && Number.isInteger(actor.generation) && actor.generation > 0 &&
            actor.generation === actor.authorityGeneration && actor.retired === true && actor.bodyVitality === 0)
            ctx.state.majorRecoveryPending = true;
    }
    function recoverRetiredRequiredActor() {
        if (ctx.state.majorRecoveryPending !== true || ctx.state.completed || ctx.state.scene !== "penthouse" ||
            ctx.state.phase !== "wave-3" || !(ctx.state.majorEntered) || ctx.state.clearedActors.major === true) return;
        // The durable command owns intent after this transaction commits.
        // Failed scheduling/writes retain its same immutable publication plan.
        effect("recover-major");
        delete ctx.state.majorRecoveryPending;
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.cityReached = false;
        ctx.state.signalLocated = false;
        ctx.state.downtownOverlookReached = false;
        ctx.state.feedScanned = false;
        ctx.state.atriumEntered = false;
        ctx.state.officeCleared = false;
        ctx.state.atriumTraversed = false;
        ctx.state.penthouseReached = false;
        ctx.state.reconReached = false;
        ctx.state.room1Cleared = false;
        ctx.state.room2Entered = false;
        ctx.state.room2Cleared = false;
        ctx.state.room3Entered = false;
        ctx.state.majorEntered = false;
        ctx.state.machineScanned = false;
        ctx.state.clearedGroups = {};
        ctx.state.clearedActors = {};
        ctx.state.clearedWaves = {};
        ctx.state.musicIntroRetired = false;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        choose("reach-city", "travel", "city");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch || event.observationEpoch !== ctx.state.observationEpoch) return;
        if (event.id === ctx.state.scene && !ctx.state.needsRestore) return;
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else { rememberRetiredRequiredActor(); common.enterScene(ctx.state, event.id); }
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        if (event.id === "barrens" && !ctx.state.feedScanned) {
            common.presentation(ctx, "seq_m_intro_s01");
            common.presentation(ctx, "seq_d_plains_lz_s01");
        } else if (event.id === "hollows" && !ctx.state.feedScanned) {
            common.presentation(ctx, "seq_d_downtown_travel_s01");
        }
        restoreScene(true);
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event)) return;
        var changed = false;
        if (ctx.state.scene === "hollows" && !ctx.state.feedScanned) {
            if (event.name === "city" && ctx.state.phase === "reach-city" && !ctx.state.cityReached) {
                ctx.state.cityReached = true;
                changed = true;
            } else if (event.name === "downtown-overlook" && ctx.state.phase === "signal" && ctx.state.cityReached && !ctx.state.downtownOverlookReached) {
                ctx.state.downtownOverlookReached = true;
                common.presentation(ctx, "seq_d_downtown_travel_s02");
                changed = true;
            } else if (event.name === "signal" && ctx.state.phase === "signal" && ctx.state.cityReached && !ctx.state.signalLocated) {
                ctx.state.signalLocated = true;
                common.presentation(ctx, "seq_d_downtown_obj_s01");
                changed = true;
            }
        } else if (ctx.state.scene === "atrium" && ctx.state.feedScanned) {
            if (event.name === "atrium-entry" && ctx.state.phase === "enter-atrium" && !ctx.state.atriumEntered) {
                ctx.state.atriumEntered = true;
                common.presentation(ctx, "seq_d_downtown_to_atrium_s01");
                changed = true;
            } else if (event.name === "atrium-exit" && ctx.state.phase === "atrium" && ctx.state.officeCleared && !ctx.state.atriumTraversed) {
                ctx.state.atriumTraversed = true;
                common.presentation(ctx, "seq_d_atrium_to_penthouse_s01");
                common.presentation(ctx, "seq_d_atrium_to_penthouse_sfx01");
                changed = true;
            }
        } else if (ctx.state.scene === "penthouse" && ctx.state.atriumTraversed) {
            if (event.name === "overwatch" && ctx.state.phase === "reach-overwatch" && !ctx.state.penthouseReached) {
                ctx.state.penthouseReached = true;
                ctx.state.musicIntroRetired = true;
                changed = true;
            } else if (event.name === "recon" && ["recon", "room-1"].indexOf(ctx.state.phase) >= 0 && ctx.state.penthouseReached && !ctx.state.reconReached) {
                ctx.state.reconReached = true;
                changed = true;
            } else if (ctx.state.reconReached && ["room-1", "reach-room-2", "room-2", "reach-room-3", "wave-1", "wave-2", "await-major", "wave-3"].indexOf(ctx.state.phase) >= 0) {
                // Actual occupancy may precede the preceding cohort's last
                // retirement. Retain that earned occurrence, then wait for
                // the combat gate; no future actor is allocated early.
                if (event.name === "room-2" && !ctx.state.room2Entered) {
                    ctx.state.room2Entered = true;
                    changed = true;
                } else if (event.name === "room-3" && ctx.state.room1Cleared && !ctx.state.room3Entered) {
                    ctx.state.room3Entered = true;
                    changed = true;
                } else if (event.name === "major-entry" && !ctx.state.majorEntered) {
                    ctx.state.majorEntered = true;
                    changed = true;
                }
            }
        }
        if (changed) {
            restoreScene();
            effect("music");
        }
    });
    ctx.on("strike.interaction", function(event) {
        if (!common.accept(ctx.state, event)) return;
        if (ctx.state.scene === "hollows" && ctx.state.phase === "feed" && event.name === "feed" &&
            ctx.state.cityReached && ctx.state.signalLocated && !ctx.state.feedScanned) {
            ctx.state.feedScanned = true;
            AuthoredStrikeCommon.presentation(ctx, "seq_d_downtown_obj_s02");
            choose("enter-atrium", "travel", "skyscraper");
        } else if (ctx.state.scene === "penthouse" && ctx.state.phase === "machine" && event.name === "machine" &&
            ctx.state.feedScanned && ctx.state.officeCleared && ctx.state.atriumTraversed && ctx.state.room1Cleared &&
            ctx.state.room2Cleared && ctx.state.room3Entered && ctx.state.majorEntered &&
            ctx.state.clearedWaves["1"] && ctx.state.clearedWaves["2"] && ctx.state.clearedWaves["3"] && ctx.state.clearedActors.major === true && !ctx.state.machineScanned) {
            ctx.state.machineScanned = true;
            ctx.state.completed = true;
            ctx.state.phase = "mission_complete";
            effect("finished");
            AuthoredStrikeCommon.presentation(ctx, "seq_d_penthouse_obj_s03");
            ctx.emit("activity.complete", {id: "buried-city"});
        }
    });
    ctx.on("strike.squad", function(event) {
        var stage = ctx.state.scene === "atrium" && ctx.state.phase === "office" ? "office" :
            ctx.state.scene === "atrium" && ["atrium", "reach-overwatch"].indexOf(ctx.state.phase) >= 0 ? "atrium" :
            ctx.state.scene === "penthouse" && groups[ctx.state.phase] ? ctx.state.phase : "";
        if (!stage || groups[stage].indexOf(event.name) < 0 || !common.observeSquad(ctx, event)) return;
        ctx.state.clearedGroups[event.name] = true;
        if (stage === "atrium" || !cleared(stage)) return;
        if (stage === "office") ctx.state.officeCleared = true;
        else if (stage === "room-1") ctx.state.room1Cleared = true;
        else if (stage === "room-2") ctx.state.room2Cleared = true;
        else ctx.state.clearedWaves[stage.substring(5)] = true;
        restoreScene();
    });
    function actor(event, killed) {
        var optional = ctx.state.scene === "atrium" && ["atrium", "reach-overwatch"].indexOf(ctx.state.phase) >= 0 &&
            ["harpy-1", "harpy-2", "minotaur", "centurion"].indexOf(event.name) >= 0;
        var major = ctx.state.scene === "penthouse" && ctx.state.phase === "wave-3" && event.name === "major" && ctx.state.majorEntered;
        if ((!optional && !major) || !common.accept(ctx.state, event)) return;
        if (killed) common.observeKill(ctx.state, event);
        else common.observeActor(ctx.state, event);
        if (!common.actorDead(ctx.state, event.name) || ctx.state.clearedActors[event.name] === true) return;
        ctx.state.clearedActors[event.name] = true;
        if (major && ctx.state.clearedWaves["3"]) restoreScene();
    }
    ctx.on("strike.actor", function(event) { actor(event, false); });
    ctx.on("strike.actor.killed", function(event) { actor(event, true); });
    ctx.on("strike.observation.restarted", function() {
        rememberRetiredRequiredActor();
        common.restartObservations(ctx.state);
        ctx.state.needsRestore = true;
        ctx.state.sceneToRestore = ctx.state.scene;
        ctx.state.scene = "";
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat)) MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        // Preserve the original phase scope when replaying unstamped journals.
        var legacyPhase = ["office", "atrium", "room-1", "room-2", "wave-1", "wave-2", "wave-3", "await-major"].indexOf(ctx.state.phase) >= 0;
        if (MissionCommon.isCheckpointWipe(event) && (event.checkpointWipe !== undefined || legacyPhase) &&
            ["enter-atrium", "office", "atrium", "reach-overwatch", "recon", "room-1", "reach-room-2", "room-2", "reach-room-3", "wave-1", "wave-2", "wave-3", "await-major", "machine"].indexOf(ctx.state.phase) >= 0 && MissionCommon.interruptCheckpoint(ctx.state, event)) {
            if (event.checkpointWipe !== true) {
                ctx.state.musicIntroRetired = true;
                effect("music-stop");
            }
        }
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        ctx.state.musicIntroRetired = true;
        effect("music-stop");
        delete ctx.state.majorRecoveryPending;
        common.retry(ctx.state);
        restoreScene(true, true);
    });
    ctx.on("player.respawned", function(event) {
        if (!ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (event.checkpointCancelled === true) {
            effect("music");
            return;
        }
        rememberRetiredRequiredActor();
        common.restartObservations(ctx.state);
        recoverRetiredRequiredActor();
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id: "buried-city"});
    });
})
