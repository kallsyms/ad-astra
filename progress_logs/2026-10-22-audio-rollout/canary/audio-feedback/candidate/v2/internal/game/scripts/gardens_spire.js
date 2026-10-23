(function(ctx) {
    var common = AuthoredStrikeCommon;
    var towerScanCue = "seq_d_o1_s08";
    var eyeScanCue = "seq_d_o3_s08";
    var ambushReleaseCues = {
        "ambush-2": "seq_wave_announce2",
        "ambush-3": "seq_wave_announce3"
    };
    var bossWaveAHealth = 11;
    var bossWaveBHealth = 6;
    var groups = {
        "ambush-1": ["sq_wave_1_b"],
        "ambush-2": ["sq_wave_2_a", "sq_wave_2_b"],
        "ambush-3": ["sq_wave_3_a", "sq_wave_3_b"],
        preboss: ["sq_preboss1", "sq_preboss2", "sq_preboss3", "sq_preboss4", "sq_preboss5", "sq_preboss6"]
    };
    var postGate = ["sq_miniboss", "sq_miniboss_backup"];
    var firstActors = ["wave1-psion1", "wave1-psion2", "wave1-leg1", "wave1-leg2"];
    function effect(id) { ctx.emit("encounter.activate", {id: id}); }
    function objective(id) { ctx.emit("objective.activate", {id: id}); }
    function choose(phase, encounter, target, force) {
        if (!force && ctx.state.phase === phase) {
            effect("refresh");
            return;
        }
        ctx.state.phase = phase;
        effect(encounter);
        // e002/e030 co-publish these controllers with the wave demand.
        // Durable intent survives refresh, checkpoint retry and scene reentry;
        // the client owns media selection and playback after this release.
        if (ambushReleaseCues[encounter]) common.presentation(ctx, ambushReleaseCues[encounter]);
        objective(target);
    }
    function allCleared(stage) {
        if (!groups[stage].every(function(name) { return ctx.state.clearedGroups[name] === true; })) return false;
        return stage !== "ambush-1" || firstActors.every(function(name) { return ctx.state.clearedActors[name] === true; });
    }
    function restoreScene(force) {
        function project(phase, encounter, target) { choose(phase, encounter, target, force); }
        if (ctx.state.scene === "rubicon" && !ctx.state.rubiconReached) {
            project("rubicon", "rubicon", "rubicon");
        } else if (ctx.state.scene === "mesa" && ctx.state.rubiconReached && !ctx.state.towerScanned) {
            if (!ctx.state.mesaReached) project("mesa", "mesa", "mesa");
            else project("tower", "tower", "tower");
        } else if (ctx.state.scene === "gatehouse" && ctx.state.towerScanned && !ctx.state.gateScanned) {
            if (!ctx.state.gatehouseReached) project("gatehouse", "gatehouse", "gatehouse");
            else if (!ctx.state.wallReached) project("wall", "wall", "wall");
            else if (!ctx.state.clearedAmbushes["1"]) project("ambush-1", "ambush-1", "ambush");
            else if (!ctx.state.clearedAmbushes["2"]) project("ambush-2", "ambush-2", "ambush");
            else if (!ctx.state.clearedAmbushes["3"]) project("ambush-3", "ambush-3", "ambush");
            else project("gate", "gate", "gate");
        } else if (ctx.state.scene === "gatehouse" && ctx.state.gateScanned) {
            // Optional post-gate demand is issued once by the owned action.
            // Restore doors/navigation without recreating killed combatants.
            project("reach-warbase", "travel", "warbase");
        } else if (ctx.state.scene === "warbase" && ctx.state.gateScanned) {
            if (!ctx.state.warbaseReached) project("warbase", "warbase", "warbase");
            else if (!ctx.state.prebossCleared) project("preboss", "preboss", "preboss");
            else if (!ctx.state.ascended) project("ascend", "ascend", "ascend");
            else if (!ctx.state.wakeScanned) project("wake", "wake", "wake");
            else if (!ctx.state.primusDefeated) {
                project("primus", "primus", "primus");
                if (force && ctx.state.bossWaveA) effect("boss-wave-a");
                if (force && ctx.state.bossWaveB) effect("boss-wave-b");
            } else project("claim", "claim", "claim");
        } else {
            var target = !ctx.state.rubiconReached ? "rubicon" : !ctx.state.towerScanned ? "mesa" :
                !ctx.state.gateScanned ? "gatehouse" : "warbase";
            project("travel", "travel", target);
        }
    }
    function finishAmbush(stage) {
        if (!allCleared(stage)) return;
        ctx.state.clearedAmbushes[stage.substring(7)] = true;
        restoreScene();
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.rubiconReached = false;
        ctx.state.mesaReached = false;
        ctx.state.towerScanned = false;
        ctx.state.gatehouseReached = false;
        ctx.state.wallReached = false;
        ctx.state.gateScanned = false;
        ctx.state.warbaseReached = false;
        ctx.state.ascended = false;
        ctx.state.prebossCleared = false;
        ctx.state.wakeScanned = false;
        ctx.state.bossWaveA = false;
        ctx.state.bossWaveB = false;
        ctx.state.primusDefeated = false;
        ctx.state.claimScanned = false;
        ctx.state.clearedGroups = {};
        ctx.state.clearedActors = {};
        ctx.state.clearedAmbushes = {};
        ctx.state.clearedBridgePairs = {};
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase === "loading") choose("rubicon", "travel", "rubicon");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch || event.observationEpoch !== ctx.state.observationEpoch) return;
        if (event.id === ctx.state.scene && !ctx.state.needsRestore) return;
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else common.enterScene(ctx.state, event.id);
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        restoreScene(true);
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event)) return;
        var changed = false;
        if (ctx.state.scene === "rubicon" && ctx.state.phase === "rubicon" && event.name === "rubicon" && !ctx.state.rubiconReached) {
            ctx.state.rubiconReached = true;
            changed = true;
        } else if (ctx.state.scene === "mesa" && ctx.state.phase === "mesa" && event.name === "mesa" && ctx.state.rubiconReached && !ctx.state.mesaReached) {
            ctx.state.mesaReached = true;
            changed = true;
        } else if (ctx.state.scene === "gatehouse" && ctx.state.towerScanned && !ctx.state.gateScanned) {
            if (ctx.state.phase === "gatehouse" && event.name === "gatehouse" && !ctx.state.gatehouseReached) {
                ctx.state.gatehouseReached = true;
                changed = true;
            } else if (ctx.state.phase === "wall" && event.name === "wall" && ctx.state.gatehouseReached && !ctx.state.wallReached) {
                ctx.state.wallReached = true;
                changed = true;
            }
        } else if (ctx.state.scene === "warbase" && ctx.state.gateScanned) {
            if (ctx.state.phase === "warbase" && event.name === "warbase" && !ctx.state.warbaseReached) {
                ctx.state.warbaseReached = true;
                effect("bridge");
                changed = true;
            } else if (event.name === "ascend" && ctx.state.warbaseReached && !ctx.state.ascended &&
                ["preboss", "ascend"].indexOf(ctx.state.phase) >= 0) {
                // Keep the actual passage even if the preceding fight's last
                // retirement arrives later. It does not expose the Eye early.
                ctx.state.ascended = true;
                changed = true;
            }
        }
        if (changed) restoreScene();
    });
    ctx.on("strike.interaction", function(event) {
        if (!common.accept(ctx.state, event)) return;
        if (ctx.state.scene === "mesa" && ctx.state.phase === "tower" && event.name === "tower" &&
            ctx.state.rubiconReached && ctx.state.mesaReached && !ctx.state.towerScanned) {
            ctx.state.towerScanned = true;
            common.presentation(ctx, towerScanCue);
            choose("reach-gatehouse", "travel", "gatehouse");
        } else if (ctx.state.scene === "gatehouse" && ctx.state.phase === "gate" && event.name === "gate" &&
            ctx.state.clearedAmbushes["1"] && ctx.state.clearedAmbushes["2"] && ctx.state.clearedAmbushes["3"] && !ctx.state.gateScanned) {
            ctx.state.gateScanned = true;
            effect("post-gate");
            choose("reach-warbase", "travel", "warbase");
        } else if (ctx.state.scene === "warbase" && ctx.state.phase === "wake" && event.name === "wake" &&
            ctx.state.prebossCleared && ctx.state.ascended && !ctx.state.wakeScanned) {
            ctx.state.wakeScanned = true;
            // Retail f59857 retains marker/start tick while allowing choices 0+1.
            // This owned action issues intent once; native playback stays client-owned.
            common.presentation(ctx, "seq_music_warbase");
            common.presentation(ctx, eyeScanCue);
            choose("primus", "primus", "primus");

        } else if (ctx.state.scene === "warbase" && ctx.state.phase === "claim" && event.name === "claim" &&
            ctx.state.wakeScanned && ctx.state.primusDefeated && !ctx.state.claimScanned) {
            ctx.state.claimScanned = true;
            ctx.state.completed = true;
            ctx.state.phase = "mission_complete";
            effect("finished");
            ctx.emit("activity.complete", {id: "gardens-spire"});
        }
    });
    ctx.on("strike.squad", function(event) {
        var stage = ctx.state.phase;
        if (ctx.state.scene === "gatehouse" && ctx.state.gateScanned && postGate.indexOf(event.name) >= 0) {
            // Retire earned optional quotas, but never make travel depend on
            // their deaths or reissue their full demand on a refresh/reopen.
            if (ctx.state.clearedGroups[event.name] !== true && common.observeSquad(ctx, event))
                ctx.state.clearedGroups[event.name] = true;
            return;
        }
        if (!groups[stage] || groups[stage].indexOf(event.name) < 0 || !common.observeSquad(ctx, event)) return;
        ctx.state.clearedGroups[event.name] = true;
        if (stage.indexOf("ambush-") === 0) finishAmbush(stage);
        else if (stage === "preboss" && allCleared(stage)) {
            ctx.state.prebossCleared = true;
            restoreScene();
        }
    });
    function actor(event, killed) {
        var first = ctx.state.scene === "gatehouse" && ctx.state.phase === "ambush-1" && firstActors.indexOf(event.name) >= 0;
        var boss = ctx.state.scene === "warbase" && ctx.state.phase === "primus" && event.name === "primus" && ctx.state.wakeScanned;
        if ((!first && !boss) || !common.accept(ctx.state, event)) return;
        var health = null;
        if (killed) common.observeKill(ctx.state, event);
        else health = common.observeActor(ctx.state, event);
        if (boss && health !== null && health > 0) {
            // Retail health milestones are projected from fresh quantized
            // native vitality; no timer or assumed damage starts a wave.
            if (health <= bossWaveAHealth && !ctx.state.bossWaveA) {
                ctx.state.bossWaveA = true;
                effect("boss-wave-a");
            }
            if (health <= bossWaveBHealth && !ctx.state.bossWaveB) {
                ctx.state.bossWaveB = true;
                effect("boss-wave-b");
            }
        }
        if (!common.actorDead(ctx.state, event.name) || ctx.state.clearedActors[event.name] === true) return;
        ctx.state.clearedActors[event.name] = true;
        if (first) finishAmbush("ambush-1");
        else {
            ctx.state.primusDefeated = true;
            restoreScene();
        }
    }
    ctx.on("strike.actor", function(event) { actor(event, false); });
    ctx.on("strike.actor.killed", function(event) { actor(event, true); });
    ctx.on("strike.actor.cohort.dead", function(event) {
        if (!common.accept(ctx.state, event) || !event.trusted || ctx.state.scene !== "warbase" ||
            !ctx.state.warbaseReached || ["bridge-leg1", "bridge-leg2", "bridge-leg3", "bridge-leg4"].indexOf(event.id) < 0 ||
            ctx.state.clearedBridgePairs[event.id]) return;
        ctx.state.clearedBridgePairs[event.id] = true;
        var member = event.id.substring(7);
        ctx.state.clearedActors["bridge-a-" + member] = true;
        ctx.state.clearedActors["bridge-b-" + member] = true;
    });
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
        ctx.state.needsRestore = true;
        ctx.state.sceneToRestore = ctx.state.scene;
        ctx.state.scene = "";
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat)) MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (MissionCommon.isCheckpointWipe(event) && ["gatehouse", "warbase"].indexOf(MissionCommon.checkpointScene(ctx.state, event)) >= 0) MissionCommon.interruptCheckpoint(ctx.state, event);
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
        restoreScene(true);
    });
    ctx.on("player.respawned", function(event) {
        if (!ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (event.checkpointCancelled === true) return;
        common.restartObservations(ctx.state);
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id: "gardens-spire"});
    });
})
