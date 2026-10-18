(function(ctx) {
    var common = AuthoredStrikeCommon;
    var princes = ["prince-1", "prince-2", "prince-3"];
    var introGroups = ["sq_chainroom_wave0_melee3", "sq_chainroom_wave0_support2"];
    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
    function objective(id) { ctx.emit("objective.activate", {id:id}); }
    function checkBanuk() {
        if (ctx.state.banukDefeated || ctx.state.scene !== "hellmouth") return;
        var squad = ctx.state.squads.banuk;
        var terminal = ctx.state.banukTerminal;
        // Quota consumption includes failed placements. The named terminal
        // must independently corroborate this admitted world generation.
        if (!squad || !terminal || squad.authorityGeneration !== terminal.authorityGeneration ||
            squad.generation !== terminal.authorityGeneration ||
            !Array.isArray(squad.consumedByTemplate) || squad.consumedByTemplate[1] < 1) return;
        ctx.state.banukDefeated = true;
        common.presentation(ctx, "banuk");
        ctx.state.phase = "reach-gatehouse";
        effect("banuk-cleared");
        objective("gatehouse");
    }
    function checkIntro() {
        if (ctx.state.introCleared || ctx.state.scene !== "gatehouse" || !ctx.state.banukDefeated) return;
        if (ctx.state.clearedActors["overlook-knight"] !== true || ctx.state.clearedActors.wizard !== true ||
            !introGroups.every(function(name) { return ctx.state.clearedGroups[name] === true; })) return;
        ctx.state.introCleared = true;
        common.presentation(ctx, "claim");
        ctx.state.phase = "claim-sword";
        effect("sword");
        objective("sword");
    }
    function checkPrinces() {
        if (ctx.state.completed || ctx.state.scene !== "gatehouse" || !ctx.state.swordClaimed) return;
        if (!princes.every(function(name) { return ctx.state.clearedActors[name] === true; })) {
            objective("princes");
            return;
        }
        // The retail end follows the third Prince; no additional Ghost or
        // deposit interaction is introduced from an unrelated controller.
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        effect("cleanup");
        common.presentation(ctx, "finished");
        ctx.emit("activity.complete", {id:"sword-crota"});
        ctx.emit("strike.quest.credit", {id:"sword-crota.complete"});
    }
    function restore() {
        if (ctx.state.scene === "hellmouth" && !ctx.state.banukDefeated) {
            ctx.state.phase = "banuk";
            effect("banuk");
            objective("banuk");
        } else if (ctx.state.scene === "gatehouse" && ctx.state.banukDefeated) {
            if (ctx.state.swordClaimed) {
                ctx.state.phase = "princes";
                effect("princes");
                objective("princes");
            } else if (ctx.state.introCleared) {
                ctx.state.phase = "claim-sword";
                effect("sword");
                objective("sword");
            } else {
                ctx.state.phase = "clear-gatehouse";
                effect("intro");
                objective("clear");
            }
        } else objective(ctx.state.banukDefeated ? "gatehouse" : "hellmouth");
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.banukDefeated = false;
        ctx.state.banukTerminal = null;
        ctx.state.introCleared = false;
        ctx.state.swordClaimed = false;
        ctx.state.clearedActors = {};
        ctx.state.clearedGroups = {};
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "reach-hellmouth";
        objective("hellmouth");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch ||
            (event.id === ctx.state.scene && !ctx.state.needsRestore)) return;
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else {
            if (!ctx.state.banukDefeated) ctx.state.banukTerminal = null;
            common.enterScene(ctx.state, event.id);
        }
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        restore();
    });
    ctx.on("strike.quest.kill", function(event) {
        if (ctx.state.scene !== "hellmouth" || ctx.state.phase !== "banuk" ||
            !common.accept(ctx.state, event) || event.name !== "banuk" ||
            event.combatantHash !== 0xeb3f498b || !Number.isInteger(event.authorityGeneration) ||
            event.authorityGeneration <= 0) return;
        ctx.state.banukTerminal = {authorityGeneration:event.authorityGeneration};
        checkBanuk();
    });
    ctx.on("strike.squad", function(event) {
        if (event.name === "banuk" && ctx.state.scene === "hellmouth" && ctx.state.phase === "banuk") {
            if (!common.accept(ctx.state, event)) return;
            var squad = ctx.state.squads.banuk || (ctx.state.squads.banuk = {});
            MissionCommon.observeQuotaClear(squad, event);
            checkBanuk();
        } else if (ctx.state.scene === "gatehouse" && ctx.state.phase === "clear-gatehouse" &&
            introGroups.indexOf(event.name) >= 0 && common.observeSquad(ctx, event)) {
            ctx.state.clearedGroups[event.name] = true;
            checkIntro();
        }
    });
    function actor(event, terminal) {
        if (ctx.state.scene !== "gatehouse" || !ctx.state.banukDefeated || !common.accept(ctx.state, event)) return;
        var permitted = !ctx.state.introCleared && ["overlook-knight", "wizard"].indexOf(event.name) >= 0 ||
            ctx.state.swordClaimed && princes.indexOf(event.name) >= 0;
        if (!permitted) return;
        if (terminal) common.observeKill(ctx.state, event);
        else common.observeActor(ctx.state, event);
        if (permitted && common.actorDead(ctx.state, event.name)) ctx.state.clearedActors[event.name] = true;
        checkIntro();
        if (princes.indexOf(event.name) >= 0) checkPrinces();
    }
    ctx.on("strike.actor", function(event) { actor(event, false); });
    ctx.on("strike.actor.killed", function(event) { actor(event, true); });
    ctx.on("strike.object", function(event) {
        if (ctx.state.scene !== "gatehouse" || event.name !== "sword" || !ctx.state.introCleared) return;
        var object = common.observeCarry(ctx, event);
        if (!object || ctx.state.swordClaimed || object.hasLiveEntity !== true || object.hasParent !== true ||
            object.parentIsSelectedCharacter !== true || !object.parentPlayerSensor ||
            object.parentCharacterKey === "0000000000000000") return;
        ctx.state.swordClaimed = true;
        common.presentation(ctx, "equip");
        ctx.state.phase = "princes";
        effect("princes");
        objective("princes");
    });
    ctx.on("strike.carry.batch-complete", function(event) {
        if (ctx.state.scene === "gatehouse" && ctx.state.introCleared && !ctx.state.completed)
            common.recoverRequiredCarry(ctx, event, "sword");
    });
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
        if (!ctx.state.banukDefeated) ctx.state.banukTerminal = null;
        ctx.state.needsRestore = true;
        ctx.state.sceneToRestore = ctx.state.scene;
        ctx.state.scene = "";
    });
    ctx.on("combat.report", function(event) {
        if (!ctx.state.completed && MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (event.checkpointWipe === true && MissionCommon.isCheckpointWipe(event) && MissionCommon.checkpointScene(ctx.state, event) === "gatehouse" && ["clear-gatehouse", "claim-sword", "princes"].indexOf(ctx.state.phase) >= 0)
            MissionCommon.interruptCheckpoint(ctx.state, event);
    });
    // A qualified true wipe reconstructs this restricted scene's entry.
    // Prior scenes, personal statistics and earned movie/scan facts survive.
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
        ctx.state.introCleared = false;
        ctx.state.swordClaimed = false;
        ctx.state.clearedActors = {};
        ctx.state.clearedGroups = {};
        restore();
    });
    ctx.on("player.respawned", function(event) {
        event = event || {};
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (event.checkpointCancelled === true) return;
        common.restartObservations(ctx.state);
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"sword-crota"});
    });
})
