(function(ctx) {
    // Names, identities, phase order and report targets are installed facts.
    // Three finite defense cohorts and their quantities are reconstruction,
    // not a decoded retail wave schedule or personal-kill requirement.
    var waves = [
        [],
        ["sq_m3_push_a_c"],
        ["sq_m3_push_b_a", "sq_m3_push_b_c"]
    ];
    var waveActors = [
        ["pool-thrall-a", "pool-thrall-b", "pool-thrall-c", "pool-thrall-d"],
        [],
        ["late-cleaver-1", "late-cleaver-2"]
    ];
    var hallGroups = {
        landing: ["sq_landing_wizard", "sq_landing_trooper", "sq_hub_wizard", "sq_hub_trooper"],
        bridge: ["sq_bridge_wizard", "sq_bridge_thrall", "sq_bridge_trooper", "sq_bridge_nightmask"]
    };
    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
    function objective(id) { ctx.emit("objective.activate", {id:id}); }
    function requiredActors() {
        if (ctx.state.scene !== "grave" || ctx.state.phase !== "defend" || !ctx.state.ghostDeployed) return [];
        return waveActors[(ctx.state.defenseWave || 0) - 1] || [];
    }
    function rememberRequiredActors() {
        if (ctx.state.completed) return;
        var pending = ctx.state.requiredActorRecoveries || (ctx.state.requiredActorRecoveries = {});
        requiredActors().forEach(function(name) {
            var actor = ctx.state.actors[name];
            if (!actor || ctx.state.clearedActors[name] === true || AuthoredStrikeCommon.actorDead(ctx.state, name) ||
                !Number.isInteger(actor.generation) || actor.generation <= 0 || actor.generation >= 2147483647 ||
                actor.generation !== actor.authorityGeneration || !Number.isInteger(actor.sequence) || actor.sequence <= 0 ||
                actor.retired !== true || actor.bodyVitality !== 0) return;
            // Only a current unavailable life needs a refight. This diagnostic
            // is not a death, and live siblings/earned clears stay untouched.
            pending[name] = true;
        });
    }
    function recoverRequiredActors() {
        if (ctx.state.completed || ctx.state.interrupted) return;
        var pending = ctx.state.requiredActorRecoveries || {};
        requiredActors().forEach(function(name) {
            if (pending[name] !== true || ctx.state.clearedActors[name] === true) return;
            effect("recover-actor/" + name);
            // The durable outbox now owns the single recovery intent.
            delete pending[name];
        });
    }
    function travelVoice(id) {
        // Missing fields in an old journal do not earn historical travel VO.
        if (!ctx.state.travelCues || ctx.state.travelCues[id]) return;
        ctx.state.travelCues[id] = true;
        AuthoredStrikeCommon.presentation(ctx, id);
    }
    function music(mask, force) {
        if (!force && ctx.state.graveMusicMask === mask) return;
        ctx.state.graveMusicMask = mask;
        effect(mask ? "music/" + mask : "music/stop");
    }
    function restoreMusic(force) {
        if (!ctx.state.scene || ctx.state.completed || ctx.state.interrupted) return;
        if (ctx.state.scene === "grave" && ctx.state.keyEarned) {
            if (ctx.state.strengthMusicEarned && ctx.state.graveMusicEarnedMask)
                music(ctx.state.graveMusicEarnedMask, force);
        }
    }
    function beginDefense(number, restoring) {
        ctx.state.phase = "defend";
        ctx.state.defenseWave = number;
        recoverRequiredActors();
        effect((restoring ? "restore-defense-" : "defense-") + number);
        if (!restoring && number === 3) AuthoredStrikeCommon.presentation(ctx, "bekenstein");
        restoreMusic(restoring);
        objective("defend");
    }
    function checkDefense() {
        if (ctx.state.completed || ctx.state.scene !== "grave" || ctx.state.phase !== "defend" || !ctx.state.ghostDeployed) return;
        var index = ctx.state.defenseWave - 1;
        if (!waves[index].every(function(name) { return ctx.state.clearedGroups[name] === true; }) ||
            !waveActors[index].every(function(name) { return ctx.state.clearedActors[name] === true; })) return;
        if (ctx.state.defenseWave < waves.length) { beginDefense(ctx.state.defenseWave + 1, false); return; }
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        music(0);
        effect("cleanup");
        AuthoredStrikeCommon.presentation(ctx, "finished");
        ctx.emit("activity.complete", {id:"worlds-grave"});
        ctx.emit("strike.quest.credit", {id:"worlds-grave.complete"});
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
    function restoreCurrentScene(restoring) {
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
            if (ctx.state.ghostDeployed) beginDefense(ctx.state.defenseWave || 1, restoring);
            else {
                ctx.state.phase = "console";
                effect(restoring ? "restore-console" : "grave-console");
                objective("console");
            }
            if (ctx.state.graveEntryEarned) effect(restoring ? "restore-entry" : "grave-entry");
            if (ctx.state.graveRearEarned) effect("restore-rear");
            if (!ctx.state.ghostDeployed) restoreMusic(restoring);
        } else if (ctx.state.scene === "wisdom" && !ctx.state.keyEarned) {
            if (ctx.state.hallStages) Object.keys(hallGroups).forEach(function(stage) {
                if (ctx.state.hallStages[stage]) effect("restore-hall-" + stage);
            });
            objective("wisdom");
        } else if (!ctx.state.keyEarned) objective("wisdom");
        else objective("grave");
    }
    ctx.on("activity.created", function() {
        AuthoredStrikeCommon.initialize(ctx.state);
        ctx.state.requiredActorRecoveries = {};
        ctx.state.phase = "loading";
        ctx.state.clearedActors = {};
        ctx.state.clearedGroups = {};
        ctx.state.keyReported = false;
        ctx.state.keyEarned = false;
        ctx.state.pickupSerials = {};
        ctx.state.ghostDeployed = false;
        ctx.state.defenseWave = 0;
        ctx.state.travelCues = {};
        ctx.state.hallStages = {};
        ctx.state.graveEntryEarned = false;
        ctx.state.graveRearEarned = false;
        ctx.state.strengthMusicEarned = false;
        ctx.state.graveMusicMask = 0;
        ctx.state.graveMusicEarnedMask = 0;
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
        var previous = ctx.state.scene || ctx.state.sceneToRestore;
        if (previous === "grave" && event.id !== "grave") music(0);
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else {
            if (ctx.state.scene === "circle") resetUnfinishedKey();
            // A committed crossing uses the existing fresh defense allocation
            // on return. It does not need an additional old-life recovery.
            ctx.state.requiredActorRecoveries = {};
            AuthoredStrikeCommon.enterScene(ctx.state, event.id);
        }
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        restoreCurrentScene(restoring);
        if (!restoring && event.id === "grave" && ctx.state.keyEarned && !ctx.state.ghostDeployed) travelVoice("grave-route");
    });
    ctx.on("strike.trigger", function(event) {
        if (!AuthoredStrikeCommon.accept(ctx.state, event)) return;
        if (ctx.state.scene === "wisdom" && !ctx.state.keyEarned) {
            // A new owned approach may allocate current population in an old
            // journal, without retroactively earning omitted travel speech.
            if (!ctx.state.hallStages) ctx.state.hallStages = {};
            var stage = event.name === "wisdom-landing" ? "landing" : event.name === "wisdom-bridge" ? "bridge" : "";
            if (stage && !ctx.state.hallStages[stage]) {
                ctx.state.hallStages[stage] = true;
                effect("hall-" + stage);
            }
        }
        if (ctx.state.scene !== "grave" || !ctx.state.keyEarned) return;
        if (ctx.state.ghostDeployed) {
            if (event.name === "defense-music" && ctx.state.phase === "defend" && ctx.state.defenseWave === 1) {
                // Retail re-arms this already-enabled bubble trigger after
                // Ghost ACK. Its owned report precedes mask31, at the same
                // activation age as mask15; no actor report or timer earns it.
                ctx.state.strengthMusicEarned = true;
                ctx.state.graveMusicEarnedMask = 31;
                restoreMusic(false);
            }
            return;
        }
        if (event.name === "entry-thrall" && !ctx.state.graveEntryEarned) {
            ctx.state.graveEntryEarned = true;
            effect("grave-entry");
        }
        if (event.name === "grave-objective") travelVoice("grave");
        if (event.name === "strength-music" && !ctx.state.strengthMusicEarned) {
            ctx.state.strengthMusicEarned = true;
            ctx.state.graveMusicEarnedMask = 15;
            restoreMusic(false);
        }
    });
    function acceptActor(event, terminal) {
        if (!AuthoredStrikeCommon.accept(ctx.state, event)) return;
        for (var i = 0; i < waveActors.length; i++) {
            if (waveActors[i].indexOf(event.name) >= 0 &&
                (ctx.state.scene !== "grave" || ctx.state.phase !== "defend" || ctx.state.defenseWave !== i + 1)) return;
        }
        if (terminal) AuthoredStrikeCommon.observeKill(ctx.state, event);
        else AuthoredStrikeCommon.observeActor(ctx.state, event);
        if (AuthoredStrikeCommon.actorDead(ctx.state, event.name)) ctx.state.clearedActors[event.name] = true;
        checkDefense();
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
        ctx.state.graveRearEarned = true;
        effect("defense-rear");
        AuthoredStrikeCommon.presentation(ctx, "deploy");
        beginDefense(1, false);
    });
    ctx.on("strike.squad", function(event) {
        var optional = ctx.state.scene === "grave" && (ctx.state.graveEntryEarned && event.name === "sq_m3_thrall_intro" || ctx.state.graveRearEarned && event.name === "sq_m3_rear");
        if (ctx.state.scene === "wisdom" && ctx.state.hallStages) Object.keys(hallGroups).forEach(function(stage) {
            if (ctx.state.hallStages[stage] && hallGroups[stage].indexOf(event.name) >= 0) optional = true;
        });
        if (optional) {
            if (AuthoredStrikeCommon.observeSquad(ctx, event)) ctx.state.clearedGroups[event.name] = true;
            return;
        }
        if (ctx.state.scene !== "grave" || ctx.state.phase !== "defend" || !ctx.state.ghostDeployed ||
            waves[ctx.state.defenseWave - 1].indexOf(event.name) < 0 ||
            !AuthoredStrikeCommon.observeSquad(ctx, event)) return;
        ctx.state.clearedGroups[event.name] = true;
        checkDefense();
    });
    ctx.on("strike.observation.restarted", function() {
        rememberRequiredActors();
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
        ctx.state.requiredActorRecoveries = {};
        music(0);
        effect("checkpoint-reset");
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
            ctx.state.graveEntryEarned = false;
            ctx.state.graveRearEarned = false;
            ctx.state.strengthMusicEarned = false;
            ctx.state.graveMusicEarnedMask = 0;
            ["front-1", "front-2", "front-3", "front-4", "rear-1", "rear-2", "rear-knight-1", "rear-knight-2"].forEach(function(name) {
                delete ctx.state.clearedActors[name];
            });
            waves.forEach(function(names) { names.forEach(function(name) { delete ctx.state.clearedGroups[name]; }); });
            waveActors.forEach(function(names) { names.forEach(function(name) { delete ctx.state.clearedActors[name]; }); });
            delete ctx.state.clearedGroups.sq_m3_thrall_intro;
            delete ctx.state.clearedGroups.sq_m3_rear;
        }
        restoreCurrentScene(false);
    });
    ctx.on("player.respawned", function(event) {
        event = event || {};
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (event.checkpointCancelled === true) return;
        rememberRequiredActors();
        AuthoredStrikeCommon.restartObservations(ctx.state);
        resetUnfinishedKey();
        recoverRequiredActors();
        restoreMusic(true);
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"worlds-grave"});
    });
})
