(function(ctx) {
    // Names, identities, phase order and report targets are installed facts.
    // Three finite defense cohorts and their quantities are reconstruction,
    // not a decoded retail wave schedule or personal-kill requirement.
    var waves = [
        ["sq_m3_thrall_intro"],
        ["sq_m3_push_a_c"],
        ["sq_m3_push_b_a", "sq_m3_push_b_c"]
    ];
    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
    function objective(id) { ctx.emit("objective.activate", {id:id}); }
    function beginDefense(number) {
        ctx.state.phase = "defend";
        ctx.state.defenseWave = number;
        effect("defense-" + number);
        objective("defend");
    }
    function resetUnfinishedKey() {
        if (ctx.state.keyEarned) return;
        // A report and corroborating boss destruction must share admission.
        // Reentry can allocate another boss until that pair is earned; retain
        // incident dedup and personal statistics, not an old partial proof.
        ctx.state.keyReported = false;
        delete ctx.state.clearedActors.kranox;
    }
    function finishKey() {
        if (ctx.state.keyEarned || ctx.state.clearedActors.kranox !== true || !ctx.state.keyReported) return;
        ctx.state.keyEarned = true;
        AuthoredStrikeCommon.presentation(ctx, "key");
        ctx.state.phase = "reach-grave";
        effect("key-earned");
        objective("grave");
    }
    function restoreCurrentScene() {
        if (ctx.state.scene === "circle") {
            if (ctx.state.keyEarned) { effect("key-earned"); objective("grave"); }
            else {
                ctx.state.phase = "kranox";
                // The producer is allocated before the fixed boss can die.
                // A sentinel producer may report directly; no walk pickup or
                // investment item is manufactured from a death event.
                effect("kranox");
                objective(ctx.state.clearedActors.kranox === true ? "key" : "kranox");
            }
        } else if (ctx.state.scene === "grave" && ctx.state.keyEarned) {
            if (ctx.state.ghostDeployed) beginDefense(ctx.state.defenseWave || 1);
            else {
                ctx.state.phase = "console";
                effect("grave-console");
                objective("console");
            }
        } else if (!ctx.state.keyEarned) objective("wisdom");
        else objective("grave");
    }
    ctx.on("activity.created", function() {
        AuthoredStrikeCommon.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.clearedActors = {};
        ctx.state.clearedGroups = {};
        ctx.state.keyReported = false;
        ctx.state.keyEarned = false;
        ctx.state.pickupSerials = {};
        ctx.state.ghostDeployed = false;
        ctx.state.defenseWave = 0;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "reach-wisdom";
        objective("wisdom");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch) return;
        if (event.id === ctx.state.scene && !ctx.state.needsRestore) return;
        var restoring = ctx.state.needsRestore === true;
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else {
            if (ctx.state.scene === "circle") resetUnfinishedKey();
            AuthoredStrikeCommon.enterScene(ctx.state, event.id);
        }
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        restoreCurrentScene();
        if (!restoring && event.id === "grave" && ctx.state.keyEarned && !ctx.state.ghostDeployed) AuthoredStrikeCommon.presentation(ctx, "grave");
    });
    function acceptActor(event, terminal) {
        if (!AuthoredStrikeCommon.accept(ctx.state, event)) return;
        if (terminal) AuthoredStrikeCommon.observeKill(ctx.state, event);
        else AuthoredStrikeCommon.observeActor(ctx.state, event);
        if (AuthoredStrikeCommon.actorDead(ctx.state, event.name)) ctx.state.clearedActors[event.name] = true;
        if (ctx.state.scene !== "circle" || ctx.state.phase !== "kranox" || event.name !== "kranox") return;
        if (ctx.state.clearedActors.kranox === true) { finishKey(); if (!ctx.state.keyEarned) objective("key"); }
    }
    ctx.on("strike.actor", function(event) { acceptActor(event, false); });
    ctx.on("strike.actor.killed", function(event) { acceptActor(event, true); });
    ctx.on("strike.pickup", function(event) {
        if (!AuthoredStrikeCommon.accept(ctx.state, event) || ctx.state.scene !== "circle" ||
            ctx.state.phase !== "kranox" || ctx.state.keyEarned || event.trusted !== true ||
            event.name !== "key" || event.target !== 0x9737bf52 || event.mapBubble !== 5 ||
            !Number.isInteger(event.serial) || event.serial <= 0 || event.serial > 4294967295) return;
        var serial = String(event.serial);
        if (ctx.state.pickupSerials[serial]) return;
        ctx.state.pickupSerials[serial] = true;
        ctx.state.keyReported = true;
        finishKey();
    });
    ctx.on("strike.interaction", function(event) {
        if (!AuthoredStrikeCommon.accept(ctx.state, event) || ctx.state.scene !== "grave" ||
            ctx.state.phase !== "console" || !ctx.state.keyEarned || ctx.state.ghostDeployed ||
            event.name !== "console") return;
        ctx.state.ghostDeployed = true;
        AuthoredStrikeCommon.presentation(ctx, "deploy");
        beginDefense(1);
    });
    ctx.on("strike.squad", function(event) {
        if (ctx.state.scene !== "grave" || ctx.state.phase !== "defend" || !ctx.state.ghostDeployed ||
            waves[ctx.state.defenseWave - 1].indexOf(event.name) < 0 ||
            !AuthoredStrikeCommon.observeSquad(ctx, event)) return;
        ctx.state.clearedGroups[event.name] = true;
        if (!waves[ctx.state.defenseWave - 1].every(function(name) { return ctx.state.clearedGroups[name] === true; })) return;
        if (ctx.state.defenseWave < waves.length) beginDefense(ctx.state.defenseWave + 1);
        else {
            ctx.state.completed = true;
            ctx.state.phase = "mission_complete";
            effect("cleanup");
            AuthoredStrikeCommon.presentation(ctx, "finished");
            ctx.emit("activity.complete", {id:"worlds-grave"});
            ctx.emit("strike.quest.credit", {id:"worlds-grave.complete"});
        }
    });
    ctx.on("strike.observation.restarted", function() {
        AuthoredStrikeCommon.restartObservations(ctx.state);
        resetUnfinishedKey();
        ctx.state.needsRestore = true;
        ctx.state.sceneToRestore = ctx.state.scene;
        ctx.state.scene = "";
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (event.checkpointWipe === true && MissionCommon.isCheckpointWipe(event) && (MissionCommon.checkpointScene(ctx.state, event) === "circle" && ["kranox", "reach-grave"].indexOf(ctx.state.phase) >= 0 || MissionCommon.checkpointScene(ctx.state, event) === "grave" && ["console", "defend"].indexOf(ctx.state.phase) >= 0))
            MissionCommon.interruptCheckpoint(ctx.state, event);
    });
    // A qualified true wipe reconstructs this restricted scene's entry.
    // Prior scenes, personal statistics and earned movie/scan facts survive.
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        AuthoredStrikeCommon.retry(ctx.state);
        if (ctx.state.scene === "circle") {
            ctx.state.keyEarned = false;
            ctx.state.keyReported = false;
            ctx.state.pickupSerials = {};
            ["kranox", "arena-trooper-1", "arena-trooper-2", "arena-wizard"].forEach(function(name) {
                delete ctx.state.clearedActors[name];
            });
        } else {
            ctx.state.ghostDeployed = false;
            ctx.state.defenseWave = 0;
            ["front-1", "front-2", "front-3", "front-4", "rear-1", "rear-2", "rear-knight-1", "rear-knight-2"].forEach(function(name) {
                delete ctx.state.clearedActors[name];
            });
            waves.forEach(function(names) { names.forEach(function(name) { delete ctx.state.clearedGroups[name]; }); });
        }
        restoreCurrentScene();
    });
    ctx.on("player.respawned", function(event) {
        event = event || {};
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (event.checkpointCancelled === true) return;
        AuthoredStrikeCommon.restartObservations(ctx.state);
        resetUnfinishedKey();
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"worlds-grave"});
    });
})
