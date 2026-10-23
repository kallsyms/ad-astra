(function(ctx) {
    var common = AuthoredStrikeCommon;
    var groups = {
        "ambush-1": ["sq_wave_1_b"],
        "ambush-2": ["sq_wave_2_a", "sq_wave_2_b"],
        "ambush-3": ["sq_wave_3_a", "sq_wave_3_b"],
        preboss: ["sq_preboss1", "sq_preboss2"]
    };
    var postGate = ["sq_miniboss", "sq_miniboss_backup"];
    var bridgeGroups = {
        sq_bridge_b_a: "bridgeCloseReached", sq_lastline: "bridgeCloseReached",
        sq_lastline_top_a: "bridgeSpawnReached", sq_bridge_b_b: "bridgeSecondReached",
        sq_bridge_b_c: "prebossReached", sq_boss_intro: "wakeScanned",
        sq_boss_wave_a: "bossWaveA", sq_boss_wave_b: "bossWaveB", sq_boss_reinforce: "bossReinforced"
    };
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
        if (encounter === "ambush-1") common.presentation(ctx, "seq_wave_announce1");
        if (encounter === "ambush-2") common.presentation(ctx, "seq_wave_announce2");
        if (encounter === "ambush-3") common.presentation(ctx, "seq_wave_announce3");
        if (encounter === "gate") common.presentation(ctx, "seq_d_o2_s065");
        if (encounter === "wake") common.presentation(ctx, "seq_d_o3_s07");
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
            project("reach-warbase", "travel", "warbase");
        } else if (ctx.state.scene === "warbase" && ctx.state.gateScanned) {
            if (!ctx.state.warbaseReached) project("warbase", "warbase", "warbase");
            else if (!ctx.state.prebossCleared) project("preboss", "refresh", "preboss");
            else if (!ctx.state.ascended) project("ascend", "ascend", "ascend");
            else if (!ctx.state.wakeScanned) project("wake", "wake", "wake");
            else if (!ctx.state.primusDefeated) {
                project("primus", "primus", "primus");
                if (force && ctx.state.bossWaveA) effect("boss-wave-a");
                if (force && ctx.state.bossWaveB) effect("boss-wave-b");
                if (force && ctx.state.bossReinforced) effect("boss-reinforce");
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
        ctx.state.bridgeCloseReached = false;
        ctx.state.bridgeSpawnReached = false;
        ctx.state.bridgeSecondReached = false;
        ctx.state.prebossReached = false;
        ctx.state.wakeScanned = false;
        ctx.state.primusRoarPending = false;
        ctx.state.bossWaveA = false;
        ctx.state.bossWaveB = false;
        ctx.state.bossReinforced = false;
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
        if (event.id === "warbase" && ctx.state.gateScanned) ctx.state.musicIntroRetired = true;
        restoreScene(true);
        if (event.id === "gatehouse" && ctx.state.towerScanned)
            common.presentation(ctx, "seq_d_o2_s01");
        if (event.id === "warbase" && ctx.state.gateScanned)
            common.presentation(ctx, "seq_d_o3_s01");
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event)) return;
        var changed = false;
        if (ctx.state.scene === "rubicon" && ctx.state.phase === "rubicon" && event.name === "rubicon" && !ctx.state.rubiconReached) {
            ctx.state.rubiconReached = true;
            changed = true;
        } else if (ctx.state.scene === "mesa" && ctx.state.phase === "mesa" && event.name === "mesa" && ctx.state.rubiconReached && !ctx.state.mesaReached) {
            ctx.state.mesaReached = true;
            // Retail arms these together despite different subtitle spans.
            // Keep their native event graphs instead of adding a server delay.
            common.presentation(ctx, "seq_d_o1_s06");
            common.presentation(ctx, "seq_d_o1_s07");
            changed = true;
        } else if (ctx.state.scene === "gatehouse" && ctx.state.towerScanned && !ctx.state.gateScanned) {
            if (ctx.state.phase === "gatehouse" && event.name === "gatehouse" && !ctx.state.gatehouseReached) {
                ctx.state.gatehouseReached = true;
                common.presentation(ctx, "seq_d_o2_s02");
                changed = true;
            } else if (ctx.state.phase === "wall" && event.name === "wall" && ctx.state.gatehouseReached && !ctx.state.wallReached) {
                ctx.state.wallReached = true;
                changed = true;
            }
        } else if (ctx.state.scene === "warbase" && ctx.state.gateScanned) {
            if (ctx.state.phase === "warbase" && event.name === "warbase" && !ctx.state.warbaseReached) {
                ctx.state.warbaseReached = true;
                common.presentation(ctx, "seq_d_o3_s03");
                common.presentation(ctx, "seq_d_o3_s04");
                changed = true;
            } else if (ctx.state.warbaseReached && !ctx.state.wakeScanned && event.name === "bridge-close" && !ctx.state.bridgeCloseReached) {
                ctx.state.bridgeCloseReached = true;
                effect("bridge");
                common.presentation(ctx, "warbase/seq_wave_announce1");
            } else if (ctx.state.warbaseReached && !ctx.state.wakeScanned && event.name === "bridge-spawn" && !ctx.state.bridgeSpawnReached) {
                ctx.state.bridgeSpawnReached = true;
                effect("bridge-top");
            } else if (ctx.state.warbaseReached && !ctx.state.wakeScanned && event.name === "bridge-second" && !ctx.state.bridgeSecondReached) {
                ctx.state.bridgeSecondReached = true;
                effect("bridge-second");
            } else if (ctx.state.warbaseReached && !ctx.state.wakeScanned && event.name === "preboss" && !ctx.state.prebossReached) {
                ctx.state.prebossReached = true;
                effect("preboss");
            } else if (event.name === "ascend" && ctx.state.warbaseReached && !ctx.state.ascended &&
                ["preboss", "ascend"].indexOf(ctx.state.phase) >= 0) {
                // Keep the actual passage even if the preceding fight's last
                // retirement arrives later. It does not expose the Eye early.
                ctx.state.ascended = true;
                common.presentation(ctx, "seq_d_o3_s06");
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
            AuthoredStrikeCommon.presentation(ctx, "seq_d_o1_s08");
            choose("reach-gatehouse", "travel", "gatehouse");
        } else if (ctx.state.scene === "gatehouse" && ctx.state.phase === "gate" && event.name === "gate" &&
            ctx.state.clearedAmbushes["1"] && ctx.state.clearedAmbushes["2"] && ctx.state.clearedAmbushes["3"] && !ctx.state.gateScanned) {
            ctx.state.gateScanned = true;
            choose("reach-warbase", "post-gate", "warbase");
        } else if (ctx.state.scene === "warbase" && ctx.state.phase === "wake" && event.name === "wake" &&
            ctx.state.prebossCleared && ctx.state.ascended && !ctx.state.wakeScanned) {
            ctx.state.wakeScanned = true;
            ctx.state.primusRoarPending = true;
            choose("primus", "primus", "primus");
            AuthoredStrikeCommon.presentation(ctx, "seq_d_o3_s08");
        } else if (ctx.state.scene === "warbase" && ctx.state.phase === "claim" && event.name === "claim" &&
            ctx.state.wakeScanned && ctx.state.primusDefeated && !ctx.state.claimScanned) {
            ctx.state.claimScanned = true;
            ctx.state.completed = true;
            ctx.state.phase = "mission_complete";
            effect("finished");
            common.presentation(ctx, "seq_music_ascent");
            common.presentation(ctx, "seq_d_o3_s12");
            ctx.emit("activity.complete", {id: "gardens-spire"});
        }
    });
    ctx.on("strike.squad", function(event) {
        var stage = ctx.state.phase;
        if (ctx.state.scene === "gatehouse" && ctx.state.gateScanned && postGate.indexOf(event.name) >= 0) {
            if (ctx.state.clearedGroups[event.name] !== true && common.observeSquad(ctx, event))
                ctx.state.clearedGroups[event.name] = true;
            return;
        }
        if (ctx.state.scene === "warbase" && ctx.state[bridgeGroups[event.name]] === true) {
            if (ctx.state.clearedGroups[event.name] !== true && common.observeSquad(ctx, event))
                ctx.state.clearedGroups[event.name] = true;
            return;
        }
        if (stage === "preboss" && !ctx.state.prebossReached) return;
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
        var observed = ctx.state.actors[event.name];
        // Retail roar follows allocation, well after wake VO. A fresh matching
        // nonzero generation supplies a best-effort event anchor without a
        // guessed wait; full/zero vitality does not prove a bound damage getter.
        if (boss && !killed && ctx.state.primusRoarPending === true && observed && observed.sequence === event.sequence &&
            observed.authorityGeneration === event.authorityGeneration && observed.generation === event.generation &&
            event.generation > 0 && observed.retired === false) {
            ctx.state.primusRoarPending = false;
            common.presentation(ctx, "warbase/seq_ogreroar_close");
        }
        if (boss && health !== null && health > 0) {
            // Best-effort policy uses fresh quantized vitality. Original
            // A/B demand is later than the 11/6 observations: this recovers
            // counts and progression, not those unexplained retail delays.
            if (health <= 11 && !ctx.state.bossWaveA) {
                ctx.state.bossWaveA = true;
                effect("boss-wave-a");
                common.presentation(ctx, "warbase/seq_wave_announce_drop1");
            }
            if (health <= 6 && !ctx.state.bossWaveB) {
                ctx.state.bossWaveB = true;
                effect("boss-wave-b");
                common.presentation(ctx, "warbase/seq_wave_announce_drop2");
            }
            if (health <= 4 && !ctx.state.bossReinforced) {
                ctx.state.bossReinforced = true;
                effect("boss-reinforce");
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
        if (MissionCommon.isCheckpointWipe(event) && ["gatehouse", "warbase"].indexOf(MissionCommon.checkpointScene(ctx.state, event)) >= 0) {
            if (MissionCommon.interruptCheckpoint(ctx.state, event) && event.checkpointWipe !== true) {
                ctx.state.musicIntroRetired = true;
                effect("music-stop");
            }
        }
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        // A proposed wipe may still be cancelled. Retire the playing native
        // occurrence only when retry commits; preserve stop-before-start order.
        ctx.state.musicIntroRetired = true;
        effect("music-stop");
        common.retry(ctx.state);
        restoreScene(true);
    });
    ctx.on("player.respawned", function(event) {
        if (!ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        effect("music");
        if (event.checkpointCancelled === true) return;
        common.restartObservations(ctx.state);
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id: "gardens-spire"});
    });
})
