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
    function requiredActors() {
        if (ctx.state.scene !== "grave" || ctx.state.phase !== "kill-witches" ||
            !ctx.state.ritualReached || ctx.state.witchesCleared) return [];
        return witches;
    }
    function rememberRequiredActors() {
        if (ctx.state.completed) return;
        var pending = ctx.state.requiredActorRecoveries || (ctx.state.requiredActorRecoveries = {});
        requiredActors().forEach(function(name) {
            var actor = ctx.state.actors[name];
            if (!actor || ctx.state.clearedActors[name] === true || common.actorDead(ctx.state, name) ||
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
    function cracksDone() { return ctx.state.cracks["crack-a"] && ctx.state.cracks["crack-b"]; }
    function travelVoice(id) {
        // Missing journal fields do not earn historical finite travel speech.
        if (!ctx.state.travelCues || ctx.state.travelCues[id]) return;
        ctx.state.travelCues[id] = true;
        common.presentation(ctx, id);
    }
    function music(mask, force) {
        if (!force && ctx.state.musicMask === mask) return;
        ctx.state.musicMask = mask;
        effect(mask ? "music/" + mask : "music/stop");
    }
    function restoreMusic(force) {
        if (ctx.state.completed || ctx.state.interrupted || ctx.state.scene !== "grave" || !ctx.state.witchesCleared) return;
        music(ctx.state.wave >= 3 ? 32 : 2, force);
    }
    var approaches = {
        "temple-gate": ["sq_gate_knights"],
        "temple-court": ["sq_court_low_b", "sq_court_high_b"],
        "temple-tube": ["sq_tube_rear", "sq_tube_rear_upper", "sq_tube_thrall_a"],
        "temple-exit": ["sq_end_center_b", "sq_end_center_thrall"],
        "grave-cave": ["sq_cave_thrall", "sq_cave_floor", "sq_cave_ledge"],
        "grave-tower": ["sq_tower", "sq_bridge"],
        "grave-guard": ["sq_annex_troopers", "sq_m5_thrall_a"]
    };
    function earnApproach(id) {
        if (!ctx.state.approachStages) ctx.state.approachStages = {};
        if (ctx.state.approachStages[id]) return;
        ctx.state.approachStages[id] = true;
        effect(id);
    }
    function restoreApproaches() {
        if (!ctx.state.approachStages) ctx.state.approachStages = {};
        Object.keys(approaches).forEach(function(id) {
            if (ctx.state.approachStages[id] && id.indexOf(ctx.state.scene + "-") === 0) effect("restore-" + id);
        });
    }
    function beginWave(number, restoring) {
        ctx.state.phase = "destroy-hive";
        ctx.state.wave = number;
        effect((restoring ? "restore-wave-" : "wave-") + number);
        restoreMusic(restoring);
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
    function restore(restoring) {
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
                effect("restore-shard");
                restoreMusic(restoring);
                objective("shard");
            } else if (ctx.state.witchesCleared) {
                if (ctx.state.wave === 3 && ctx.state.telthorRecoveryPending) {
                    // A lost named terminal cannot be reconstructed from quota
                    // alone. The durable outbox owns this one replacement intent.
                    effect("recover-telthor");
                    ctx.state.telthorRecoveryPending = false;
                }
                beginWave(ctx.state.wave || 1, true);
            }
            else if (ctx.state.ritualReached) {
                ctx.state.phase = "kill-witches";
                recoverRequiredActors();
                effect("restore-witches");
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
        ctx.state.requiredActorRecoveries = {};
        ctx.state.phase = "loading";
        ctx.state.travelCues = {};
        ctx.state.approachStages = {};
        ctx.state.musicMask = 0;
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
        ctx.state.telthorRecoveryPending = false;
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
        var restoring = ctx.state.needsRestore === true && event.id === ctx.state.sceneToRestore;
        var previous = ctx.state.scene;
        if (previous === "grave" && event.id !== "grave") music(0);
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else {
            if (!ctx.state.telthorDefeated) ctx.state.telthorTerminal = null;
            rememberRequiredActors();
            common.enterScene(ctx.state, event.id);
        }
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        restore(restoring);
        if (cracksDone() && event.id === "temple" && !ctx.state.movieRequested) travelVoice("contact");
        if (ctx.state.movieRetired && ["temple", "grave"].indexOf(event.id) >= 0) {
            if (!restoring) effect("routes-" + event.id);
            restoreApproaches();
            if (event.id === "grave" && !ctx.state.ritualReached) earnApproach("grave-cave");
        }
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
            music(0);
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
            travelVoice("signal-lost");
            ctx.state.movieRequested = true;
            ctx.state.phase = "gate-cinematic";
            ctx.emit("cinematic.activate", {id:"chamber-night-gate"});
        } else if (ctx.state.scene === "grave" && ctx.state.phase === "find-ritual" &&
            ctx.state.movieRetired && event.name === "ritual-approach") {
            travelVoice("ritual-near");
            ctx.state.ritualReached = true;
            ctx.state.phase = "kill-witches";
            effect("witches");
            objective("witches");
        } else if (ctx.state.scene === "temple" && cracksDone()) {
            if (!ctx.state.movieRequested && event.name === "temple-signal") travelVoice("signal-noise");
            if (!ctx.state.movieRetired) return;
            if (event.name === "temple-court") earnApproach("temple-court");
            if (event.name === "temple-seeder") { earnApproach("temple-tube"); travelVoice("seeder"); }
            if (event.name === "temple-exit") earnApproach("temple-exit");
        } else if (ctx.state.scene === "grave" && ctx.state.movieRetired && !ctx.state.ritualReached) {
            if (event.name === "grave-tower") earnApproach("grave-tower");
            if (event.name === "grave-guard") earnApproach("grave-guard");
        }
    });
    ctx.on("chamber-night.gate-cinematic-retired", function() {
        if (ctx.state.completed || !ctx.state.movieRequested || ctx.state.movieRetired ||
            ctx.state.phase !== "gate-cinematic") return;
        ctx.state.movieRetired = true;
        effect("routes-temple");
        earnApproach("temple-gate");
        restore(false);
    });
    function actor(event, terminal) {
        if (ctx.state.scene !== "grave" || ctx.state.phase !== "kill-witches" ||
            witches.indexOf(event.name) < 0 || !common.accept(ctx.state, event)) return;
        if (terminal) common.observeKill(ctx.state, event);
        else common.observeActor(ctx.state, event);
        if (ctx.state.clearedActors[event.name] !== true && common.actorDead(ctx.state, event.name)) {
            ctx.state.clearedActors[event.name] = true;
            effect("witch-progress");
        }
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
        if (ctx.state.movieRetired && common.accept(ctx.state, event) && ctx.state.approachStages) {
            var matched = Object.keys(approaches).some(function(id) {
                return ctx.state.approachStages[id] && id.indexOf(ctx.state.scene + "-") === 0 && approaches[id].indexOf(event.name) >= 0;
            });
            if (matched) {
                if (common.observeSquad(ctx, event)) ctx.state.clearedGroups[event.name] = true;
                return;
            }
        }
        if (ctx.state.scene !== "grave" || ctx.state.phase !== "destroy-hive" ||
            waves[ctx.state.wave - 1].indexOf(event.name) < 0 || !common.accept(ctx.state, event)) return;
        if (common.observeSquad(ctx, event)) ctx.state.clearedGroups[event.name] = true;
        if (event.name === "telthor") checkTelthor();
        checkWave();
    });
    ctx.on("strike.observation.restarted", function() {
        if (!ctx.state.telthorDefeated && ctx.state.wave === 3 && ctx.state.clearedGroups.telthor === true) {
            // Only this unpaired boss receipt is discarded. Earned support
            // clears and still-live allocations retain their own lifetimes.
            ctx.state.telthorRecoveryPending = true;
            delete ctx.state.clearedGroups.telthor;
            delete ctx.state.squads.telthor;
        }
        rememberRequiredActors();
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
        ctx.state.requiredActorRecoveries = {};
        music(0);
        effect("checkpoint-reset");
        common.retry(ctx.state);
        if (!ctx.state.approachStages) ctx.state.approachStages = {};
        Object.keys(approaches).forEach(function(id) {
            if (id.indexOf(ctx.state.scene + "-") === 0) {
                delete ctx.state.approachStages[id];
                approaches[id].forEach(function(name) { delete ctx.state.clearedGroups[name]; });
            }
        });
        if (ctx.state.scene === "grave") {
            ctx.state.ritualReached = false;
            ctx.state.witchesCleared = false;
            ctx.state.hiveCleared = false;
            ctx.state.wave = 0;
            ctx.state.clearedActors = {};
            ctx.state.clearedGroups = {};
            ctx.state.telthorTerminal = null;
            ctx.state.telthorDefeated = false;
            ctx.state.telthorRecoveryPending = false;
        }
        restore(false);
        effect("routes-" + ctx.state.scene);
        if (ctx.state.scene === "temple") earnApproach("temple-gate");
        else if (ctx.state.scene === "grave") earnApproach("grave-cave");
    });
    ctx.on("player.respawned", function(event) {
        event = event || {};
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (event.checkpointCancelled === true) return;
        rememberRequiredActors();
        common.restartObservations(ctx.state);
        if (!ctx.state.telthorDefeated) ctx.state.telthorTerminal = null;
        recoverRequiredActors();
        restoreMusic(true);
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"chamber-night"});
    });
})
