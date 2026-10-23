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
    function cohort(id, restart) {
        effect(restart ? "restart/" + id : "resume/" + id);
        var actors = id === "kell-guard" ? guards : id === "draksis" ? ["draksis"] : [];
        actors.forEach(function(name) {
            if (!ctx.state.actorRecoveryPending || !ctx.state.actorRecoveryPending[name]) return;
            if (!restart && !ctx.state.clearedActors[name]) effect("recover-actor/" + name);
            // Publication/retry belongs to the durable command after emit.
            // A committed cohort restart already supplies its new lifetime.
            delete ctx.state.actorRecoveryPending[name];
        });
    }
    function rememberRetiredRequiredActors() {
        if (ctx.state.completed) return;
        var actors = ctx.state.scene === "lair" && ctx.state.phase === "kell-guard" ? guards :
            ctx.state.scene === "ketch" && ctx.state.phase === "kill-draksis" ? ["draksis"] : [];
        actors.forEach(function(name) {
            var actor = ctx.state.actors[name];
            if (ctx.state.clearedActors[name] || !actor || !Number.isInteger(actor.generation) || actor.generation <= 0 ||
                actor.generation !== actor.authorityGeneration || actor.retired !== true || actor.bodyVitality !== 0) return;
            // Explicit retirement without the separate terminal earns no kill.
            // Losing that proof must not retain an unavailable required life.
            if (!ctx.state.actorRecoveryPending) ctx.state.actorRecoveryPending = {};
            ctx.state.actorRecoveryPending[name] = true;
        });
    }
    function music(owner, mask, restore) {
        if (!restore && ctx.state.musicOwner === owner && ctx.state.musicMask === mask) return;
        ctx.state.musicOwner = owner;
        ctx.state.musicMask = mask;
        var command = "stop";
        if (owner === "intro") command = "intro";
        else if (owner === "dock") command = mask === 8 ? "dock-ramp" : mask === 4 ? "dock-lower" : "dock-low";
        else if (owner === "ketch") command = mask === 4 ? "ketch-throne" : mask === 2 ? "ketch-hall" : "ketch-silent";
        effect("music/" + command);
    }
    function refreshMusic() {
        if (!ctx.state.scene || ctx.state.phase === "loading" || ctx.state.interrupted) return;
        if (ctx.state.musicOwner === "dock" && ["lair", "cinders"].indexOf(ctx.state.scene) < 0 ||
            ctx.state.musicOwner === "ketch" && ctx.state.scene !== "ketch" ||
            ctx.state.musicOwner === "intro" && ctx.state.scene === "ketch") {
            music("stop", 0);
        } else if (ctx.state.musicOwner && ctx.state.musicOwner !== "stop") {
            music(ctx.state.musicOwner, ctx.state.musicMask, true);
        }
    }
    function releaseMusicForRetry() {
        // Arrival is finite and already owned. An encounter retry must not
        // reintroduce it after its native playlist may have finished.
        if (ctx.state.musicOwner === "intro") music("stop", 0);
        else effect("music/stop");
    }
    function allCleared(names, collection) {
        return names.every(function(name) { return collection[name] === true; });
    }
    function advance() {
        if (ctx.state.scene === "lair" && ctx.state.phase === "kell-guard" && allCleared(guards, ctx.state.clearedActors)) {
            ctx.state.guardsCleared = true;
            ctx.state.phase = "find-draksis";
            if (ctx.state.presentationGuardClearOwned === true) common.presentation(ctx, "md_vn06_010_36");
            ctx.state.presentationGuardClearOwned = false;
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
            if (ctx.state.presentationBossOwned === true) common.presentation(ctx, "md_vn06_020_40");
            ctx.state.presentationBossOwned = false;
            effect("draksis");
            objective("kill-draksis");
        } else if (ctx.state.scene === "ketch" && ctx.state.phase === "kill-draksis" && ctx.state.clearedActors.draksis) {
            ctx.state.completed = true;
            ctx.state.phase = "mission_complete";
            music("stop", 0);
            effect("finished");
            if (ctx.state.presentationVictoryOwned === true) common.presentation(ctx, "md_vn06_020_60");
            ctx.state.presentationVictoryOwned = false;
            effect("presentation_triggers");
            ctx.emit("activity.complete", {id: "scourge-of-winter"});
            ctx.emit("strike.quest.credit", {id: "scourge-of-winter.complete"});
        }
    }
    function restoreScene(restart) {
        if (ctx.state.phase === "loading") return;
        if (ctx.state.scene === "lair" && !ctx.state.guardsCleared) {
            ctx.state.phase = "kell-guard";
            cohort("kell-guard", restart);
            if (ctx.state.lairSupportActive) cohort("lair-support", restart);
            objective("kell-guard");
        } else if (ctx.state.scene === "cinders" && ctx.state.guardsCleared) {
            if (ctx.state.boardingCleared) {
                ctx.state.phase = "assault-throne";
                effect("travel");
                objective("assault-throne");
            } else if (ctx.state.dockReached && allCleared(groups.dock, ctx.state.clearedGroups)) {
                ctx.state.phase = "storm-ketch";
                cohort("boarding", restart);
                objective("storm-ketch");
            } else {
                ctx.state.phase = "find-draksis";
                cohort("dock", restart);
                objective(ctx.state.dockReached ? "storm-ketch" : "find-draksis");
            }
        } else if (ctx.state.scene === "ketch" && ctx.state.boardingCleared) {
            if (ctx.state.interiorCleared) {
                ctx.state.phase = "kill-draksis";
                cohort("draksis", restart);
                objective("kill-draksis");
            } else {
                ctx.state.phase = "assault-throne";
                if (ctx.state.ketchEntered) cohort("interior", restart);
                else effect("ketch-entry");
                objective("assault-throne");
            }
        } else {
            effect("travel");
            objective(ctx.state.boardingCleared ? "assault-throne" : ctx.state.guardsCleared ? "find-draksis" : "hideout");
        }
        if (ctx.state.scene === "headlands" && ctx.state.presentationArrivalPending === true) {
            common.presentation(ctx, "md_vn06_010_10");
            ctx.state.presentationArrivalPending = false;
            music("intro", 0);
        }
        effect("presentation_triggers");
        refreshMusic();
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
        ctx.state.presentationFresh = true;
        ctx.state.presentationArrivalPending = true;
        ctx.state.presentationBossOwned = false;
        ctx.state.presentationVictoryOwned = false;
        ctx.state.presentationGuardClearOwned = false;
        ctx.state.musicOwner = "stop";
        ctx.state.musicMask = 0;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "enter-hideout";
        objective("hideout");
        if (ctx.state.scene) restoreScene();
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch || event.observationEpoch !== ctx.state.observationEpoch) return;
        if (event.id === ctx.state.scene && !ctx.state.needsRestore) return;
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else {
            rememberRetiredRequiredActors();
            common.enterScene(ctx.state, event.id);
        }
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        if (ctx.state.scene === "lair" || ctx.state.scene === "cinders" || ctx.state.scene === "ketch") {
            ctx.state.presentationArrivalPending = false;
        }
        restoreScene();
    });
    ctx.on("strike.trigger", function(event) {
        // The shared dispatcher admits only the owned enabled controller on
        // its current reporter; the event carries that scoped occurrence.
        if (!common.accept(ctx.state, event)) return;
        var approach = ["ember-caves", "lair"].indexOf(ctx.state.scene) >= 0 &&
            ctx.state.presentationFresh === true && !ctx.state.guardsCleared;
        if (approach && event.name === "narrative-lair-approach" && ctx.state.presentationApproachDone !== true) {
            common.presentation(ctx, "md_vn06_010_25");
            ctx.state.presentationApproachDone = true;
        } else if (approach && event.name === "narrative-lair-entry" && ctx.state.presentationLairDone !== true) {
            common.presentation(ctx, "md_vn06_010_30");
            ctx.state.presentationLairDone = true;
        } else if (approach && ctx.state.scene === "lair" && ctx.state.phase === "kell-guard" &&
            event.name === "narrative-guards" && ctx.state.presentationGuardDone !== true) {
            common.presentation(ctx, "md_vn06_010_34");
            ctx.state.presentationGuardDone = true;
        } else if (ctx.state.guardsCleared && !ctx.state.boardingCleared &&
            ["lair", "cinders"].indexOf(ctx.state.scene) >= 0 && event.name === "music-dock-start") {
            music("dock", 2);
        } else if (ctx.state.scene === "cinders" && ctx.state.guardsCleared && !ctx.state.boardingCleared &&
            event.name === "music-dock-lower") {
            music("dock", 4);
        } else if (ctx.state.scene === "cinders" && ctx.state.guardsCleared && !ctx.state.boardingCleared &&
            event.name === "music-dock-ramp") {
            music("dock", 8);
        } else if (ctx.state.scene === "ketch" && ctx.state.boardingCleared && ctx.state.ketchEntered &&
            ["music-ketch-start", "music-ketch-hall", "music-ketch-throne"].indexOf(event.name) >= 0) {
            music("ketch", event.name === "music-ketch-throne" ? 4 : event.name === "music-ketch-hall" ? 2 : 1);
        } else if (ctx.state.scene === "lair" && ctx.state.phase === "kell-guard" && !ctx.state.guardsCleared &&
            event.name === "lair-bottom" && !ctx.state.lairSupportActive) {
            ctx.state.lairSupportActive = true;
            effect("lair-support");
        } else if (ctx.state.scene === "cinders" && ctx.state.guardsCleared && ctx.state.phase === "find-draksis" && event.name === "dock" && !ctx.state.dockReached) {
            ctx.state.dockReached = true;
            AuthoredStrikeCommon.presentation(ctx, "md_vn06_010_50");
            effect("dock");
            objective("storm-ketch");
        } else if (ctx.state.scene === "ketch" && ctx.state.boardingCleared && ctx.state.phase === "assault-throne") {
            if (event.name === "ketch-entry" && !ctx.state.ketchEntered) {
                ctx.state.ketchEntered = true;
                AuthoredStrikeCommon.presentation(ctx, "md_vn06_020_20");
                effect("interior");
            } else if (event.name === "throne" && ctx.state.ketchEntered && !ctx.state.throneReached) {
                ctx.state.throneReached = true;
                ctx.state.presentationBossOwned = true;
                effect("throne");
            }
        }
        advance();
        if (!ctx.state.completed) effect("presentation_triggers");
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
        if (ctx.state.scene === "ketch" && ctx.state.clearedGroups[event.name] !== true) {
            ctx.state.presentationBossOwned = true;
        }
        ctx.state.clearedGroups[event.name] = true;
        advance();
    });
    function actor(event, killed) {
        var expected = ctx.state.scene === "lair" && ctx.state.phase === "kell-guard" ? guards :
            ctx.state.scene === "ketch" && ctx.state.phase === "kill-draksis" ? ["draksis"] : [];
        if (expected.indexOf(event.name) < 0 || !common.accept(ctx.state, event)) return;
        var alreadyCleared = ctx.state.clearedActors[event.name] === true;
        if (killed) common.observeKill(ctx.state, event);
        else common.observeActor(ctx.state, event);
        if (common.actorDead(ctx.state, event.name)) {
            ctx.state.clearedActors[event.name] = true;
            if (ctx.state.actorRecoveryPending) delete ctx.state.actorRecoveryPending[event.name];
            if (!alreadyCleared) {
                if (event.name === "draksis") ctx.state.presentationVictoryOwned = true;
                else ctx.state.presentationGuardClearOwned = true;
            }
        }
        advance();
        if (!ctx.state.completed) effect("presentation_triggers");
    }
    ctx.on("strike.actor", function(event) { actor(event, false); });
    ctx.on("strike.actor.killed", function(event) { actor(event, true); });
    ctx.on("strike.observation.restarted", function() {
        rememberRetiredRequiredActors();
        common.restartObservations(ctx.state);
        ctx.state.needsRestore = true;
        ctx.state.sceneToRestore = ctx.state.scene;
        ctx.state.scene = "";
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat)) MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (MissionCommon.isCheckpointWipe(event) && ["kell-guard", "find-draksis", "storm-ketch", "assault-throne", "kill-draksis"].indexOf(ctx.state.phase) >= 0 &&
            MissionCommon.interruptCheckpoint(ctx.state, event) && event.checkpointWipe === undefined) {
            // Old journals used an immediate interruption, not a cancellable proposal.
            releaseMusicForRetry();
        }
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        releaseMusicForRetry();
        common.retry(ctx.state);
        restoreScene(true);
    });
    ctx.on("player.respawned", function(event) {
        if (!ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (event.checkpointCancelled === true) { refreshMusic(); return; }
        rememberRetiredRequiredActors();
        common.restartObservations(ctx.state);
        restoreScene();
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id: "scourge-of-winter"});
    });
})
