(function(ctx) {
    var common = AuthoredStrikeCommon;
    var guards = ["guard-rifle", "guard-blade-1", "guard-blade-2"];
    var lairSupport = ["sq_den_ledge01", "sq_ledge_sniper01"];
    var groups = {
        dock: ["sq_den_entrance", "sq_dock01", "sq_dock_anchor"],
        boarding: ["sq_bridge01", "sq_bridge02", "sq_bay01", "sq_bay_captain", "sq_bay_vandals"],
        interior: ["sq_equipment01", "sq_hall_dregs", "sq_hall_vandals", "sq_control_anchor", "sq_control_servitor"]
    };
    function effect(id) { ctx.emit("encounter.activate", {id: id}); }
    function objective(id) { ctx.emit("objective.activate", {id: id}); }
    function allCleared(names, collection) {
        return names.every(function(name) { return collection[name] === true; });
    }
    function advance() {
        if (ctx.state.scene === "lair" && ctx.state.phase === "kell-guard" && allCleared(guards, ctx.state.clearedActors)) {
            ctx.state.guardsCleared = true;
            ctx.state.phase = "find-draksis";
            effect("finished");
            objective("find-draksis");
        } else if (ctx.state.scene === "cinders" && ctx.state.phase === "find-draksis" &&
                   ctx.state.dockReached && allCleared(groups.dock, ctx.state.clearedGroups)) {
            ctx.state.phase = "storm-ketch";
            effect("boarding");
            objective("storm-ketch");
        } else if (ctx.state.scene === "cinders" && ctx.state.phase === "storm-ketch" &&
                   allCleared(groups.boarding, ctx.state.clearedGroups)) {
            ctx.state.boardingCleared = true;
            ctx.state.phase = "assault-throne";
            effect("finished");
            objective("assault-throne");
        } else if (ctx.state.scene === "ketch" && ctx.state.phase === "assault-throne" && ctx.state.ketchEntered &&
                   ctx.state.throneReached && allCleared(groups.interior, ctx.state.clearedGroups)) {
            ctx.state.interiorCleared = true;
            ctx.state.phase = "kill-draksis";
            effect("draksis");
            objective("kill-draksis");
        } else if (ctx.state.scene === "ketch" && ctx.state.phase === "kill-draksis" && ctx.state.clearedActors.draksis) {
            ctx.state.completed = true;
            ctx.state.phase = "mission_complete";
            effect("finished");
            ctx.emit("activity.complete", {id: "scourge-of-winter"});
            ctx.emit("strike.quest.credit", {id: "scourge-of-winter.complete"});
        }
    }
    function restoreScene() {
        if (ctx.state.scene === "lair" && !ctx.state.guardsCleared) {
            ctx.state.phase = "kell-guard";
            effect("kell-guard");
            if (ctx.state.lairSupportActive) effect("lair-support");
            objective("kell-guard");
        } else if (ctx.state.scene === "cinders" && ctx.state.guardsCleared) {
            if (ctx.state.boardingCleared) {
                ctx.state.phase = "assault-throne";
                effect("travel");
                objective("assault-throne");
            } else if (ctx.state.dockReached && allCleared(groups.dock, ctx.state.clearedGroups)) {
                ctx.state.phase = "storm-ketch";
                effect("boarding");
                objective("storm-ketch");
            } else {
                ctx.state.phase = "find-draksis";
                effect("dock");
                objective("find-draksis");
            }
        } else if (ctx.state.scene === "ketch" && ctx.state.boardingCleared) {
            if (ctx.state.interiorCleared) {
                ctx.state.phase = "kill-draksis";
                effect("draksis");
                objective("kill-draksis");
            } else {
                ctx.state.phase = "assault-throne";
                effect(ctx.state.ketchEntered ? "interior" : "ketch-entry");
                objective("assault-throne");
            }
        } else {
            effect("travel");
            objective(ctx.state.boardingCleared ? "assault-throne" : ctx.state.guardsCleared ? "find-draksis" : "hideout");
        }
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.clearedGroups = {};
        ctx.state.clearedActors = {};
        ctx.state.guardsCleared = false;
        ctx.state.lairSupportActive = false;
        ctx.state.dockReached = false;
        ctx.state.boardingCleared = false;
        ctx.state.ketchEntered = false;
        ctx.state.throneReached = false;
        ctx.state.interiorCleared = false;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "enter-hideout";
        objective("hideout");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch || event.observationEpoch !== ctx.state.observationEpoch) return;
        if (event.id === ctx.state.scene && !ctx.state.needsRestore) return;
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else common.enterScene(ctx.state, event.id);
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        restoreScene();
    });
    ctx.on("strike.trigger", function(event) {
        // The shared dispatcher admits only the owned enabled controller on
        // its current reporter; the event carries that scoped occurrence.
        if (!common.accept(ctx.state, event)) return;
        if (ctx.state.scene === "lair" && ctx.state.phase === "kell-guard" && !ctx.state.guardsCleared &&
            event.name === "lair-bottom" && !ctx.state.lairSupportActive) {
            ctx.state.lairSupportActive = true;
            effect("lair-support");
        } else if (ctx.state.scene === "cinders" && ctx.state.guardsCleared && ctx.state.phase === "find-draksis" && event.name === "dock" && !ctx.state.dockReached) {
            ctx.state.dockReached = true;
            AuthoredStrikeCommon.presentation(ctx, "md_vn06_010_50");
            effect("dock");
        } else if (ctx.state.scene === "ketch" && ctx.state.boardingCleared && ctx.state.phase === "assault-throne") {
            if (event.name === "ketch-entry" && !ctx.state.ketchEntered) {
                ctx.state.ketchEntered = true;
                AuthoredStrikeCommon.presentation(ctx, "md_vn06_020_20");
                effect("interior");
            } else if (event.name === "throne" && ctx.state.ketchEntered && !ctx.state.throneReached) {
                ctx.state.throneReached = true;
                effect("throne");
            }
        }
        advance();
    });
    ctx.on("strike.squad", function(event) {
        if (ctx.state.scene === "lair" && ctx.state.phase === "kell-guard" && ctx.state.lairSupportActive &&
            lairSupport.indexOf(event.name) >= 0) {
            if (common.observeSquad(ctx, event)) ctx.state.clearedGroups[event.name] = true;
            return;
        }
        var expected = ctx.state.scene === "cinders" && ctx.state.phase === "find-draksis" ? groups.dock :
            ctx.state.scene === "cinders" && ctx.state.phase === "storm-ketch" ? groups.boarding :
            ctx.state.scene === "ketch" && ctx.state.phase === "assault-throne" && ctx.state.ketchEntered ? groups.interior : [];
        if (expected.indexOf(event.name) < 0 || !common.observeSquad(ctx, event)) return;
        ctx.state.clearedGroups[event.name] = true;
        advance();
    });
    function actor(event, killed) {
        var expected = ctx.state.scene === "lair" && ctx.state.phase === "kell-guard" ? guards :
            ctx.state.scene === "ketch" && ctx.state.phase === "kill-draksis" ? ["draksis"] : [];
        if (expected.indexOf(event.name) < 0 || !common.accept(ctx.state, event)) return;
        if (killed) common.observeKill(ctx.state, event);
        else common.observeActor(ctx.state, event);
        if (common.actorDead(ctx.state, event.name)) ctx.state.clearedActors[event.name] = true;
        advance();
    }
    ctx.on("strike.actor", function(event) { actor(event, false); });
    ctx.on("strike.actor.killed", function(event) { actor(event, true); });
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
        ctx.state.needsRestore = true;
        ctx.state.sceneToRestore = ctx.state.scene;
        ctx.state.scene = "";
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat)) MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (MissionCommon.isCheckpointWipe(event) && ["kell-guard", "find-draksis", "storm-ketch", "assault-throne", "kill-draksis"].indexOf(ctx.state.phase) >= 0)
            MissionCommon.interruptCheckpoint(ctx.state, event);
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
        restoreScene();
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
        ctx.emit("activity.results", {id: "scourge-of-winter"});
    });
})
