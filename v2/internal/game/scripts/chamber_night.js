(function(ctx) {
    var common = AuthoredStrikeCommon;
    var witches = ["witch-a", "witch-b", "witch-c"];
    // Each list is a finite reconstructed cohort. Source alternatives identify
    // member categories; they do not establish a retail population or timing.
    var waves = [
        ["sq_thrall", "sq_knights_a", "sq_troopers_a"],
        ["sq_thrall_exploders_b1", "sq_knights_b", "sq_troopers_b"],
        ["telthor", "sq_thrall_miniboss", "sq_troopers_c"]
    ];
    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
    function objective(id) { ctx.emit("objective.activate", {id:id}); }
    function cracksDone() { return ctx.state.cracks["crack-a"] && ctx.state.cracks["crack-b"]; }
    function beginWave(number) {
        ctx.state.phase = "destroy-hive";
        ctx.state.wave = number;
        effect("wave-" + number);
        objective("hive");
    }
    function checkWave() {
        if (ctx.state.phase !== "destroy-hive" || ctx.state.scene !== "grave") return;
        if (!waves[ctx.state.wave - 1].every(function(name) { return ctx.state.clearedGroups[name] === true; })) return;
        if (ctx.state.wave === 3 && !ctx.state.telthorDefeated) return;
        if (ctx.state.wave < waves.length) beginWave(ctx.state.wave + 1);
        else {
            ctx.state.hiveCleared = true;
            common.presentation(ctx, "shard");
            ctx.state.phase = "investigate-shard";
            effect("shard");
            objective("shard");
        }
    }
    function checkTelthor() {
        var squad = ctx.state.squads.telthor;
        var terminal = ctx.state.telthorTerminal;
        if (ctx.state.telthorDefeated || !squad || !terminal ||
            squad.authorityGeneration !== terminal.authorityGeneration ||
            squad.generation !== terminal.authorityGeneration ||
            !Array.isArray(squad.consumedByTemplate) || squad.consumedByTemplate[0] < 1) return;
        ctx.state.telthorDefeated = true;
        checkWave();
    }
    function checkWitches() {
        if (ctx.state.phase !== "kill-witches" || !witches.every(function(name) {
            return ctx.state.clearedActors[name] === true;
        })) return;
        ctx.state.witchesCleared = true;
        beginWave(1);
    }
    function restore() {
        if (!cracksDone()) {
            if (ctx.state.scene === "hellmouth") effect("cracks");
            ctx.state.phase = "scan-cracks";
            objective("cracks");
        } else if (!ctx.state.movieRetired) {
            if (ctx.state.scene === "temple") {
                if (ctx.state.movieRequested) {
                    ctx.state.phase = "gate-cinematic";
                    // The ordinary movie/return manager retains its pending
                    // activation. A scene.ready at the return must not create
                    // a second command while its retirement is being committed.
                } else {
                    ctx.state.phase = "approach-gate";
                    effect("gate");
                    objective("gate");
                }
            } else if (ctx.state.scene !== "gate-movie") {
                ctx.state.phase = "reach-temple";
                objective("temple");
            }
        } else if (ctx.state.scene === "grave") {
            if (ctx.state.hiveCleared) {
                ctx.state.phase = "investigate-shard";
                effect("shard");
                objective("shard");
            } else if (ctx.state.witchesCleared) beginWave(ctx.state.wave || 1);
            else if (ctx.state.ritualReached) {
                ctx.state.phase = "kill-witches";
                effect("witches");
                objective("witches");
            } else {
                ctx.state.phase = "find-ritual";
                effect("ritual-approach");
                objective("ritual");
            }
        } else {
            ctx.state.phase = "reach-grave";
            if (ctx.state.scene === "temple") effect("temple-open");
            objective("grave");
        }
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.cracks = {};
        ctx.state.movieRequested = false;
        ctx.state.movieRetired = false;
        ctx.state.ritualReached = false;
        ctx.state.witchesCleared = false;
        ctx.state.hiveCleared = false;
        ctx.state.wave = 0;
        ctx.state.clearedActors = {};
        ctx.state.clearedGroups = {};
        ctx.state.telthorTerminal = null;
        ctx.state.telthorDefeated = false;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "scan-cracks";
        objective("cracks");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch ||
            (event.id === ctx.state.scene && !ctx.state.needsRestore)) return;
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else {
            if (!ctx.state.telthorDefeated) ctx.state.telthorTerminal = null;
            common.enterScene(ctx.state, event.id);
        }
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        restore();
    });
    ctx.on("strike.interaction", function(event) {
        if (!common.accept(ctx.state, event)) return;
        if (ctx.state.scene === "hellmouth" && ctx.state.phase === "scan-cracks" &&
            ["crack-a", "crack-b"].indexOf(event.name) >= 0) {
            if (ctx.state.cracks[event.name]) return;
            ctx.state.cracks[event.name] = true;
            common.presentation(ctx, cracksDone() ? "scans-complete" : "first-scan");
            effect(cracksDone() ? "cracks-finished" : "cracks");
            if (cracksDone()) ctx.state.phase = "reach-temple";
            objective(cracksDone() ? "temple" : "cracks");
        } else if (ctx.state.scene === "grave" && ctx.state.phase === "investigate-shard" &&
            ctx.state.hiveCleared && event.name === "shard") {
            ctx.state.completed = true;
            ctx.state.phase = "mission_complete";
            effect("cleanup");
            common.presentation(ctx, "finished");
            ctx.emit("activity.complete", {id:"chamber-night"});
            ctx.emit("strike.quest.credit", {id:"chamber-night.complete"});
        }
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event)) return;
        if (ctx.state.scene === "temple" && ctx.state.phase === "approach-gate" &&
            cracksDone() && event.name === "gate-approach" && !ctx.state.movieRequested) {
            ctx.state.movieRequested = true;
            ctx.state.phase = "gate-cinematic";
            ctx.emit("cinematic.activate", {id:"chamber-night-gate"});
        } else if (ctx.state.scene === "grave" && ctx.state.phase === "find-ritual" &&
            ctx.state.movieRetired && event.name === "ritual-approach") {
            ctx.state.ritualReached = true;
            ctx.state.phase = "kill-witches";
            effect("witches");
            objective("witches");
        }
    });
    ctx.on("chamber-night.gate-cinematic-retired", function() {
        if (ctx.state.completed || !ctx.state.movieRequested || ctx.state.movieRetired ||
            ctx.state.phase !== "gate-cinematic") return;
        ctx.state.movieRetired = true;
        restore();
    });
    function actor(event, terminal) {
        if (ctx.state.scene !== "grave" || ctx.state.phase !== "kill-witches" ||
            witches.indexOf(event.name) < 0 || !common.accept(ctx.state, event)) return;
        if (terminal) common.observeKill(ctx.state, event);
        else common.observeActor(ctx.state, event);
        if (common.actorDead(ctx.state, event.name)) ctx.state.clearedActors[event.name] = true;
        checkWitches();
    }
    ctx.on("strike.actor", function(event) { actor(event, false); });
    ctx.on("strike.actor.killed", function(event) { actor(event, true); });
    ctx.on("strike.quest.kill", function(event) {
        if (ctx.state.scene !== "grave" || ctx.state.phase !== "destroy-hive" || ctx.state.wave !== 3 ||
            !common.accept(ctx.state, event) || event.name !== "telthor" ||
            event.combatantHash !== 0x1ba8ebe4 || !Number.isInteger(event.authorityGeneration) ||
            event.authorityGeneration <= 0) return;
        ctx.state.telthorTerminal = {authorityGeneration:event.authorityGeneration};
        checkTelthor();
    });
    ctx.on("strike.squad", function(event) {
        if (ctx.state.scene !== "grave" || ctx.state.phase !== "destroy-hive" ||
            waves[ctx.state.wave - 1].indexOf(event.name) < 0 || !common.accept(ctx.state, event)) return;
        if (common.observeSquad(ctx, event)) ctx.state.clearedGroups[event.name] = true;
        if (event.name === "telthor") checkTelthor();
        checkWave();
    });
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
        if (!ctx.state.telthorDefeated) ctx.state.telthorTerminal = null;
        ctx.state.needsRestore = true;
        ctx.state.sceneToRestore = ctx.state.scene;
        ctx.state.scene = "";
    });
    ctx.on("combat.report", function(event) {
        if (!ctx.state.completed && MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (event.checkpointWipe === true && MissionCommon.isCheckpointWipe(event) && (MissionCommon.checkpointScene(ctx.state, event) === "temple" && ctx.state.phase === "reach-grave" || MissionCommon.checkpointScene(ctx.state, event) === "grave" && ["find-ritual", "kill-witches", "destroy-hive", "investigate-shard"].indexOf(ctx.state.phase) >= 0))
            MissionCommon.interruptCheckpoint(ctx.state, event);
    });
    // A qualified true wipe reconstructs this restricted scene's entry.
    // Prior scenes, personal statistics and earned movie/scan facts survive.
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
        if (ctx.state.scene === "grave") {
            ctx.state.ritualReached = false;
            ctx.state.witchesCleared = false;
            ctx.state.hiveCleared = false;
            ctx.state.wave = 0;
            ctx.state.clearedActors = {};
            ctx.state.clearedGroups = {};
            ctx.state.telthorTerminal = null;
            ctx.state.telthorDefeated = false;
        }
        restore();
    });
    ctx.on("player.respawned", function(event) {
        event = event || {};
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (event.checkpointCancelled === true) return;
        common.restartObservations(ctx.state);
        if (!ctx.state.telthorDefeated) ctx.state.telthorTerminal = null;
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"chamber-night"});
    });
})
