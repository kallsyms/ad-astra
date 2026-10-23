(function(ctx) {
    var common = AuthoredStrikeCommon;
    var stationSquads = ["sq_fallen_controlentrance01", "sq_fallen_controlentrance_guards"];
    var routeSquads = ["sq_fallen_corridor01a", "sq_fallen_corridor01b", "sq_fallen_corridor02a", "sq_fallen_corridor02b",
        "sq_fallen_corridor01d", "sq_fallen_landing01", "sq_fallen_flank01", "sq_fallen_raised01"];
    var lunarSquads = ["sq_hive_upper01", "sq_hive_upper02", "sq_hive_upper03",
        "sq_fallen_upper_front01", "sq_fallen_upper_back01", "sq_fallen_upper_sniper01", "sq_fallen_upper_anchors01"];
    var waveSquads = [
        ["sq_hive_assault_thrall_first1", "sq_hive_assault_heavy01a"],
        ["sq_hive_assault_trooper02a", "sq_hive_assault_heavy02a"],
        ["sq_hive_assault_trooper03a", "sq_hive_assault_heavy03a"]
    ];
    // Positive capture demand identifies these cohorts but does not establish
    // their hidden progression predicate. Preserve the existing required gates.
    var additionalSquads = ["sq_fallen_controlentrance_shanks", "sq_hive_assault_thrall_first2",
        "sq_hive_assault_trooper02b", "sq_hive_assault_trooper03b", "sq_hive_assault_trooper03c"];
    function objective(id) { ctx.emit("objective.activate", {id:id}); }
    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
    function recoveryQuota() {
        if (!Number.isInteger(ctx.state.recoveryQuota) || ctx.state.recoveryQuota < 1 || ctx.state.recoveryQuota > 3)
            ctx.state.recoveryQuota = 3 - ctx.state.recoveredGhosts;
    }
    function renewArrayMonitors() {
        var prior = ctx.state.arrayMonitorRevision || 0;
        if (!Number.isInteger(prior) || prior < 0 || prior >= 2147483647)
            throw new Error("Last Array monitor revision exhausted");
        ctx.state.arrayMonitorRevision = prior + 1;
        ctx.state.monitorSequences = {};
    }
    function beginWave(number, retained) {
        ctx.state.phase = "defense";
        ctx.state.wave = number;
        if (!retained) ctx.state.currentClears = {};
        var stages = ctx.state.defenseExtraStages || (ctx.state.defenseExtraStages = {});
        stages["wave_" + number] = true;
        effect("wave_" + number);
        effect("defense-extra");
        if (number >= 2) {
            ctx.state.pressureReleased = true;
            effect("assault-pressure");
        }
        objective("defense");
    }
    function resumeScene() {
        if (ctx.state.scene === "lunar_upper") {
            if (ctx.state.phase === "reach_ghosts") ctx.state.lunarReleased = true;
            if (ctx.state.lunarReleased === true) effect("lunar-skirmish");
        }
        if (ctx.state.phase === "reach_ghosts" || ctx.state.phase === "recover_ghosts") {
            if (ctx.state.phase === "recover_ghosts") recoveryQuota();
            effect(ctx.state.phase);
            objective(ctx.state.phase);
        } else if (ctx.state.scene === "array") {
            if (!ctx.state.arrayMonitorRevision) renewArrayMonitors();
            effect("monitors");
            if (ctx.state.phase === "station") {
                if (!ctx.state.routeReleased) ctx.state.routeReleased = {};
                ctx.state.routeReleased.corridor = true;
                effect("route");
                if (ctx.state.stationReleased) effect("station");
                objective("station");
            } else if (ctx.state.phase === "terminal") {
                objective("station");
                effect("terminal");
            } else if (ctx.state.phase === "defense") {
                if (ctx.state.wave > 0) beginWave(ctx.state.wave, true);
                else objective("defense");
            } else if (ctx.state.phase === "finish") {
                objective("finish");
                effect("finish");
            }
            if (ctx.state.phase !== "station") effect("route");
            effect("defense-extra");
            effect("fixed-actors");
            if (ctx.state.pressureReleased) effect("assault-pressure");
            if (ctx.state.arrayMusicEarned) effect("music-state");
        }
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.ready = false;
        ctx.state.recoveredGhosts = 0;
        ctx.state.ghostPickupSerials = {};
        ctx.state.recoveryExhausted = false;
        ctx.state.wave = 0;
        ctx.state.currentClears = {};
        ctx.state.defenseExtraStages = {};
        ctx.state.lunarReleased = false;
        ctx.state.optionalClears = {};
        ctx.state.routeReleased = {};
        ctx.state.routeClears = {};
        ctx.state.fixedClears = {};
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.ready || ctx.state.completed) return;
        ctx.state.ready = true;
        if (ctx.state.phase === "loading") ctx.state.phase = "reach_ghosts";
        resumeScene();
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch || event.id === ctx.state.scene) return;
        common.enterScene(ctx.state, event.id);
        if (event.id === "lunar_upper" && ctx.state.phase === "reach_ghosts") common.presentation(ctx, "lunar");
        if (event.id === "array") {
            renewArrayMonitors();
            if (ctx.state.phase === "station" && ctx.state.recoveredGhosts === 3) {
                ctx.state.arrayMusicEarned = true;
                common.presentation(ctx, "station");
            }
        } else if (ctx.state.arrayMusicEarned) {
            effect("music-stop");
        }
        // This event is emitted only after the fresh owned primary reports
        // Current and Ready/Started. Opening-ready is a once-only receipt and
        // is not dispatched again after an observation restart.
        ctx.state.ready = true;
        resumeScene();
    });
    ctx.on("last-array.monitor", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.ready !== true || ctx.state.scene !== "array" ||
            event.revision !== ctx.state.arrayMonitorRevision || !Number.isInteger(event.sequence) || event.sequence <= 0) return;
        var sequences = ctx.state.monitorSequences || (ctx.state.monitorSequences = {});
        if (event.sequence <= (sequences[event.name] || 0)) return;
        sequences[event.name] = event.sequence;
        if (!(event.count > 0)) return;
        if (ctx.state.phase === "station") {
            if (!ctx.state.routeReleased) ctx.state.routeReleased = {};
            if (["corridor-ambush", "outdoor", "guards"].indexOf(event.name) >= 0 && !ctx.state.routeReleased[event.name]) {
                ctx.state.routeReleased[event.name] = true;
                effect("route");
                effect("fixed-actors");
            } else if (event.name === "station" && !ctx.state.stationReleased) {
                ctx.state.stationReleased = true;
                effect("station");
            }
        } else if (ctx.state.phase === "defense" && ctx.state.wave === 0 && event.name === "assault") {
            // Source outdoor occupancy after the accepted console is an
            // inferred earliest release, not the original Tombship deadline.
            common.presentation(ctx, "assault");
            beginWave(1);
        }
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event)) return;
        if (ctx.state.scene === "lunar_upper" && ctx.state.phase === "reach_ghosts" && event.name === "skywatch-route") {
            common.presentation(ctx, "skywatch-route");
        } else if (ctx.state.scene === "skywatch" && ctx.state.phase === "reach_ghosts" && event.name === "find_ghosts") {
            ctx.state.phase = "recover_ghosts";
            common.presentation(ctx, "ghost-search");
            recoveryQuota();
            effect("recover_ghosts");
            objective("recover_ghosts");
        } else if (ctx.state.ready === true && ctx.state.scene === "array" && ctx.state.phase === "finish" &&
            ctx.state.defenseComplete === true && event.name === "finish_approach") {
            ctx.state.completed = true;
            ctx.state.phase = "mission_complete";
            effect("finished");
            common.presentation(ctx, "finished");
            ctx.emit("activity.complete", {id:"last-array"});
        }
    });
    // The shared adapter admits the owned2863 drop-consume class against the
    // exact enabled primary F35 target and current world/primary readiness.
    // Kills, generic collectibles and the unknown F35 integer supply no count.
    ctx.on("strike.pickup", function(event) {
        if (ctx.state.recoveryInterrupted || !common.accept(ctx.state, event) || ctx.state.ready !== true ||
            ctx.state.scene !== "skywatch" || ctx.state.phase !== "recover_ghosts" ||
            event.trusted !== true || event.name !== "ghost_pickup" ||
            event.target !== 0xda728072 || event.mapBubble !== 0 ||
            !Number.isInteger(event.serial) || event.serial <= 0 || event.serial > 4294967295) return;
        var serial = String(event.serial);
        var pickups = ctx.state.ghostPickupSerials || (ctx.state.ghostPickupSerials = {});
        if (pickups[serial]) return;
        pickups[serial] = true;
        ctx.state.recoveredGhosts++;
        common.presentation(ctx, "pickup-" + ctx.state.recoveredGhosts);
        if (ctx.state.recoveredGhosts !== 3) return;
        ctx.state.phase = "station";
        effect("ghosts_recovered");
        objective("station");
    });
    ctx.on("strike.interaction", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "array") return;
        if (ctx.state.phase === "terminal" && event.name === "terminal") {
            ctx.state.terminalComplete = true;
            common.presentation(ctx, "deploy");
            ctx.state.phase = "defense";
            ctx.state.wave = 0;
            ctx.state.currentClears = {};
            // A new echoed authority asks for current occupancy even when a
            // participant entered outside before deployment. Old positives
            // cannot borrow this later eligibility or an unpublished rearm.
            renewArrayMonitors();
            effect("monitors");
            objective("defense");
        }
    });
    function fixedActor(event, killed) {
        var stage = event.name === "corridor-fixed" ? "corridor-ambush" : "guards";
        if (ctx.state.scene !== "array" || ["corridor-fixed", "guards-fixed-1", "guards-fixed-2", "guards-fixed-3"].indexOf(event.name) < 0 ||
            !ctx.state.routeReleased || !ctx.state.routeReleased[stage] || !common.accept(ctx.state, event)) return;
        if (killed) common.observeKill(ctx.state, event);
        else common.observeActor(ctx.state, event);
        if (!common.actorDead(ctx.state, event.name)) return;
        if (!ctx.state.fixedClears) ctx.state.fixedClears = {};
        if (ctx.state.fixedClears[event.name]) return;
        ctx.state.fixedClears[event.name] = true;
        effect("fixed-actors");
    }
    ctx.on("strike.actor", function(event) { fixedActor(event, false); });
    ctx.on("strike.actor.killed", function(event) { fixedActor(event, true); });
    ctx.on("strike.squad", function(event) {
        if (ctx.state.scene === "lunar_upper" && ctx.state.lunarReleased === true &&
            lunarSquads.indexOf(event.name) >= 0) {
            if (common.observeSquad(ctx, event)) {
                if (!ctx.state.optionalClears) ctx.state.optionalClears = {};
                ctx.state.optionalClears[event.name] = true;
            }
            return;
        }
        if (ctx.state.scene === "skywatch" && ctx.state.phase === "recover_ghosts" &&
            event.name === "recovery_vandals") {
            if (common.observeSquad(ctx, event)) {
                ctx.state.recoveryExhausted = true;
                effect("recovery_exhausted");
            }
            return;
        }
        if (ctx.state.scene !== "array") return;
        if (routeSquads.indexOf(event.name) >= 0 || additionalSquads.indexOf(event.name) >= 0 || event.name === "assault-pressure") {
            if (common.observeSquad(ctx, event)) {
                if (!ctx.state.routeClears) ctx.state.routeClears = {};
                var name = event.name === "assault-pressure" ? "sq_hive_assault_thrall[0]" : event.name;
                ctx.state.routeClears[name] = true;
                if (additionalSquads.indexOf(event.name) < 0)
                    effect(event.name === "assault-pressure" ? "assault-pressure" : "route");
            }
            return;
        }
        var required = ctx.state.phase === "station" ? stationSquads :
            ctx.state.phase === "defense" ? (waveSquads[ctx.state.wave - 1] || []) : [];
        if (ctx.state.phase === "station" && !ctx.state.stationReleased) return;
        if (required.indexOf(event.name) < 0 || !common.observeSquad(ctx, event)) return;
        ctx.state.currentClears[event.name] = true;
        if (!required.every(function(name) { return ctx.state.currentClears[name]; })) return;
        if (ctx.state.phase === "station") {
            ctx.state.stationCleared = true;
            common.presentation(ctx, "terminal");
            ctx.state.phase = "terminal";
            objective("station");
            effect("terminal");
        } else if (ctx.state.wave < 3) {
            beginWave(ctx.state.wave + 1);
        } else {
            ctx.state.defenseComplete = true;
            common.presentation(ctx, "defense-clear");
            // The original active63 update precedes its explicit stop before
            // the player returns. The bank owns its40s tail, not this script.
            effect("music-stop");
            ctx.state.phase = "finish";
            objective("finish");
            effect("finish");
        }
    });
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
        if (ctx.state.scene === "array") renewArrayMonitors();
        ctx.state.ready = false;
        ctx.state.scene = "";
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (event.kind === "death" && ctx.state.phase === "recover_ghosts" &&
            (event.solo === true || event.teamWipe === true)) {
            // Preserve the retained journal's original observation hold. New
            // ordinary deaths have explicit false and use no checkpoint flag.
            if (event.checkpointWipe === undefined) MissionCommon.interruptCheckpoint(ctx.state, event);
            else ctx.state.recoveryInterrupted = true;
        }
        if (MissionCommon.isCheckpointWipe(event) &&
            (["station", "defense"].indexOf(ctx.state.phase) >= 0 ||
                event.checkpointWipe === true && ctx.state.phase === "terminal")) {
            if (MissionCommon.interruptCheckpoint(ctx.state, event) && event.checkpointWipe !== true)
                effect("music-stop");
        }
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        effect("music-stop");
        ctx.state.currentClears = {};
        ctx.state.defenseExtraStages = {};
        ctx.state.pressureReleased = false;
        if (ctx.state.phase === "station") {
            ctx.state.routeReleased = {};
            ctx.state.routeClears = {};
            ctx.state.stationReleased = false;
            ctx.state.fixedClears = {};
        }
        common.retry(ctx.state);
        renewArrayMonitors();
        resumeScene();
    });
    ctx.on("player.respawned", function(event) {
        event = event || {};
        if ((!ctx.state.interrupted && !ctx.state.recoveryInterrupted) || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (ctx.state.scene === "array" && ctx.state.arrayMusicEarned) effect("music-state");
        if (event.checkpointCancelled === true) return;
        ctx.state.recoveryInterrupted = false;
        common.restartObservations(ctx.state);
        // Public Skywatch has no Darkness checkpoint. Only the existing owned
        // personal-respawn incident starts another finite supply occurrence;
        // reconnect and quota exhaustion alone never replenish this cohort.
        if (ctx.state.phase === "recover_ghosts") {
            ctx.state.recoveryQuota = 3 - ctx.state.recoveredGhosts;
            ctx.state.recoveryExhausted = false;
            delete ctx.state.squads.recovery_vandals;
            effect("recover_ghosts_retry");
            objective("recover_ghosts");
        }
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"last-array"});
    });
})
