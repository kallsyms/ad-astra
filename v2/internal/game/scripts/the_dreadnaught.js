(function(ctx) {
    var common = AuthoredStrikeCommon;
    var cores = ["breech", "passage", "wall"];
    function objective(id) { ctx.emit("objective.activate", {id:id}); }
    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
    function music(stage) {
        ctx.state.musicStage = stage;
        effect("music/" + stage);
    }
    function coreCount() {
        return cores.filter(function(name) { return ctx.state.coreDead[name] === true; }).length;
    }
    function wave(id) {
        var waves = ctx.state.populationWaves || (ctx.state.populationWaves = {});
        if (waves[id]) return;
        waves[id] = true;
        effect("wave/" + id);
    }
    function restoreMusic() {
        if (ctx.state.completed) music("stopped");
        else if (ctx.state.scene === "hull" && ctx.state.phase === "outro")
            music(ctx.state.musicStage === "ending" ? "ending" : "stopped");
        else if (ctx.state.scene === "hull" && ctx.state.phase === "tank")
            music(ctx.state.tankSeen === true ? "tank" : "beacon");
        else if ((ctx.state.scene === "cores" || ctx.state.scene === "hull") && allCoresDead())
            music(ctx.state.musicStage === "core-exit" ? "core-exit" : "hull-travel");
        else if (ctx.state.scene === "cores" && ctx.state.phase === "cores")
            music(coreCount() === 2 ? "core-2" : coreCount() === 1 ? "core-1" : "infiltrate");
        else if (ctx.state.scene === "landing" && ctx.state.phase === "infiltrate")
            music(ctx.state.musicStage === "arrival" ? "arrival" : "infiltrate");
        else music("stopped");
    }
    function allCoresDead() {
        return cores.every(function(name) { return ctx.state.coreDead[name] === true; });
    }
    function armCores() {
        var revision = ctx.state.scanRevision;
        if (!Number.isInteger(revision) || revision < 0 || revision >= 2147483647)
            throw new Error("Dreadnaught core scan revision exhausted");
        ctx.state.scanRevision = revision + 1;
        ctx.state.scanSequences = {};
        effect("cores");
    }
    function armTraversal() {
        var revision = ctx.state.traversalRevision;
        // A reviewed older snapshot has no traversal observations. Begin its
        // new diagnostic revision at zero without changing earned facts.
        if (revision === undefined) revision = 0;
        if (!Number.isInteger(revision) || revision < 0 || revision >= 2147483647)
            throw new Error("Dreadnaught traversal revision exhausted");
        ctx.state.traversalRevision = revision + 1;
        ctx.state.traversalSequences = {};
        ctx.state.traversalReports = {};
        effect("traversal");
    }
    function rememberUnavailableGoliath() {
        if (ctx.state.phase !== "tank" || ctx.state.tankDead || ctx.state.completed) return;
        var proof = common.unavailableActorRecovery(ctx.state, "goliath", ctx.state.goliathRecoveryIssued);
        if (!proof) return;
        // Passive publication proof survives held gameplay. Record its exact
        // life before observation invalidation; it never earns Goliath death.
        ctx.state.goliathRecoveryIssued = {generation:proof.generation, epoch:proof.epoch, issued:true};
        ctx.state.goliathRecoveryPending = true;
    }
    function resume(reset) {
        if (ctx.state.scene === "landing" && ctx.state.phase === "infiltrate") {
            objective("infiltrate");
            effect(reset ? "population-retry" : "population-restore");
            armTraversal();
        } else if (ctx.state.scene === "cores" && ctx.state.phase === "cores") {
            objective("cores");
            armCores();
            armTraversal();
            effect(reset ? "population-retry" : "population-restore");
        } else if (ctx.state.scene === "hull" && ctx.state.phase === "beacon") {
            objective("beacon");
            effect("beacon");
            effect(reset ? "population-retry" : "population-restore");
        } else if (ctx.state.scene === "hull" && ctx.state.phase === "tank") {
            objective("tank");
            effect(reset ? "tank" : "tank-restore");
            if (ctx.state.goliathRecoveryPending) {
                if (!reset) effect("goliath-recover");
                // The emitted command owns failed/frozen delivery; a repeated
                // reset without a current getter cannot renew this life again.
                delete ctx.state.goliathRecoveryPending;
            }
            effect(reset ? "population-retry" : "population-restore");
        } else if (ctx.state.scene === "hull" && ctx.state.phase === "outro") {
            ctx.emit("cinematic.activate", {id:"dustoff"});
        }
    }
    function finishCore(name) {
        if (ctx.state.scene !== "cores" || ctx.state.phase !== "cores" ||
            !ctx.state.coreScanned[name] || ctx.state.coreDead[name]) return;
        var object = ctx.state.objects[name];
        var witness = ctx.state.coreLive[name];
        if (!object || object.boundDead !== true || !witness ||
            witness.generation !== object.authorityGeneration ||
            witness.observationEpoch !== ctx.state.observationEpoch) return;
        creditCore(name);
    }
    function rememberCoreLives() {
        var lives = ctx.state.coreRecoveryLives || (ctx.state.coreRecoveryLives = {});
        var current = ctx.state.coreLive || {};
        cores.forEach(function(name) {
            if (!ctx.state.coreDead[name] && current[name]) lives[name] = current[name];
        });
    }
    function recoverCore(name, object, event) {
        var lives = ctx.state.coreRecoveryLives || {};
        var prior = lives[name], current = ctx.state.coreLive[name];
        if (!ctx.state.coreScanned[name] || ctx.state.coreDead[name] ||
            object.hasLiveEntity !== false || object.boundDead !== true || !prior ||
            prior.generation !== object.authorityGeneration ||
            current && current.generation === object.authorityGeneration &&
                current.observationEpoch === ctx.state.observationEpoch) return;
        // A former live observation authorizes replacement only. It cannot
        // corroborate death after readmission. The projector rechecks the
        // current getter and published lifetime before issuing a restart.
        var requests = ctx.state.coreRecoveryRequests || (ctx.state.coreRecoveryRequests = {});
        var previous = requests[name];
        var producer = typeof event.producerCharacter === "string" ? event.producerCharacter : "";
        var join = typeof event.resourceJoin === "string" ? event.resourceJoin : "";
        if (previous && previous.generation === object.authorityGeneration &&
            previous.epoch === ctx.state.sceneEpoch &&
            previous.observationEpoch === ctx.state.observationEpoch &&
            previous.producerCharacter === producer && previous.resourceJoin === join) return;
        requests[name] = {generation:object.authorityGeneration, sequence:object.sequence,
            scene:ctx.state.scene, epoch:ctx.state.sceneEpoch,
            observationEpoch:ctx.state.observationEpoch,
            producerCharacter:producer, resourceJoin:join};
        effect("core-state");
    }
    function creditCore(name) {
        ctx.state.coreDead[name] = true;
        if (ctx.state.coreRecoveryLives) delete ctx.state.coreRecoveryLives[name];
        if (ctx.state.coreRecoveryRequests) delete ctx.state.coreRecoveryRequests[name];
        var destroyed = Object.keys(ctx.state.coreDead).filter(function(id) { return ctx.state.coreDead[id] === true; }).length;
        common.presentation(ctx, "core-" + destroyed);
        effect("sound/core-destroyed");
        music(destroyed === 3 ? "core-exit" : "core-" + destroyed);
        if (destroyed === 1) wave("taken-cores");
        effect("core-state");
        if (allCoresDead()) {
            ctx.state.phase = "beacon";
            effect("traversal");
            objective("beacon");
        }
    }
    function finishTank() {
        if (ctx.state.scene !== "hull" || ctx.state.phase !== "tank" ||
            !ctx.state.beaconPlaced || !allCoresDead() || !common.actorDead(ctx.state, "goliath")) return;
        ctx.state.tankDead = true;
        ctx.state.phase = "outro";
        common.presentation(ctx, "tank-defeated");
        music("ending");
        ctx.emit("cinematic.activate", {id:"dustoff"});
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.coreScanned = {};
        ctx.state.coreDead = {};
        ctx.state.coreLive = {};
        ctx.state.coreRecoveryLives = {};
        ctx.state.coreRecoveryRequests = {};
        ctx.state.pendingCoreTerminal = null;
        ctx.state.optionalClears = {};
        ctx.state.scanRevision = 0;
        ctx.state.scanSequences = {};
        ctx.state.traversalRevision = 0;
        ctx.state.traversalSequences = {};
        ctx.state.traversalReports = {};
        ctx.state.beaconPlaced = false;
        ctx.state.tankDead = false;
        ctx.state.landingAdmitted = false;
        ctx.state.populationWaves = {};
        ctx.state.cueInputs = {};
        ctx.state.coreApproached = {};
        ctx.state.musicStage = "stopped";
        ctx.state.tankSeen = false;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "infiltrate";
        objective("infiltrate");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch || event.id === ctx.state.scene) return;
        rememberUnavailableGoliath();
        rememberCoreLives();
        common.enterScene(ctx.state, event.id);
        ctx.state.coreLive = {};
        if (event.id !== "cores") {
            // Backtracking can retain the same dead native allocation. Keep
            // its noncrediting prior-life permission for a later readmission;
            // only the source-scoped request and death witness are retired.
            ctx.state.coreRecoveryRequests = {};
        }
        ctx.state.pendingCoreTerminal = null;
        if (event.id === "cores" && ctx.state.phase === "infiltrate") ctx.state.phase = "cores";
        var freshLanding = event.id === "landing" && ctx.state.phase === "infiltrate" && ctx.state.landingAdmitted === false;
        resume(false);
        if (freshLanding) {
            ctx.state.landingAdmitted = true;
            common.presentation(ctx, "landing-briefing");
            music("arrival");
        } else restoreMusic();
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.completed) return;
        var inputs = ctx.state.cueInputs || (ctx.state.cueInputs = {});
        if (ctx.state.scene === "landing" && ctx.state.phase === "infiltrate") {
            if (event.name === "near-platform" && !inputs.orb) {
                inputs.orb = true;
                common.presentation(ctx, "orb");
                music("infiltrate");
            } else if (event.name === "chasm" && !inputs.chasm) {
                inputs.chasm = true;
                common.presentation(ctx, "vanished-bridge");
            } else if (event.name === "cave1") wave("caves");
        } else if (ctx.state.scene === "cores") {
            if (ctx.state.phase === "cores") {
                if (event.name === "core-view" && !inputs.hall) {
                    inputs.hall = true;
                    common.presentation(ctx, "hall-arrival");
                } else if (event.name === "defend") wave("hall-intro");
                else if (typeof event.name === "string" && event.name.indexOf("capture:") === 0) {
                    var name = event.name.substring(8);
                    if (cores.indexOf(name) < 0 || ctx.state.coreDead[name]) return;
                    var approached = ctx.state.coreApproached || (ctx.state.coreApproached = {});
                    if (approached[name]) return;
                    approached[name] = true;
                    if (!inputs.weapon) {
                        inputs.weapon = true;
                        common.presentation(ctx, "weapon-shield");
                    }
                }
            } else if (ctx.state.phase === "beacon" && allCoresDead() && event.name === "core-exit" && !inputs.coreExit) {
                inputs.coreExit = true;
                common.presentation(ctx, "hull-directions");
            }
        } else if (ctx.state.scene === "hull" && ctx.state.phase === "beacon" && allCoresDead()) {
            if (event.name === "hull-view" && !inputs.hullView) {
                inputs.hullView = true;
                common.presentation(ctx, "cabal-ship");
            } else if (event.name === "investigate-cabal") wave("hull-brawl");
        }
    });
    ctx.on("strike.ghost-link", function(event) {
        var name = typeof event.name === "string" && event.name.indexOf("scan:") === 0 ? event.name.slice(5) : "";
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "cores" || ctx.state.phase !== "cores" ||
            cores.indexOf(name) < 0 || ctx.state.coreDead[name] ||
            !Number.isInteger(event.sequence) || event.sequence <= 0 ||
            event.sequence <= (ctx.state.scanSequences[name] || 0) ||
            event.authorityRevision !== ctx.state.scanRevision || event.restartRevision !== event.authorityRevision ||
            typeof event.scanning !== "boolean" || !Number.isFinite(event.normalizedProgress) ||
            event.normalizedProgress < 0) return;
        ctx.state.scanSequences[name] = event.sequence;
        if (event.normalizedProgress < 1 || ctx.state.coreScanned[name]) return;
        ctx.state.coreScanned[name] = true;
        effect("core-state");
    });
    // These are current native observations, not traversal or core credit.
    // No source-qualified scan-to-bridge command has been recovered.
    ctx.on("the-dreadnaught.traversal", function(event) {
        if (!common.accept(ctx.state, event) ||
            !(ctx.state.scene === "landing" && ctx.state.phase === "infiltrate" ||
              ctx.state.scene === "cores" && ctx.state.phase === "cores") ||
            event.revision !== ctx.state.traversalRevision ||
            !Number.isInteger(event.sequence) || event.sequence <= 0 ||
            event.sequence <= (ctx.state.traversalSequences[event.name] || 0)) return;
        if (event.name === "highlight" && typeof event.scanning === "boolean" &&
            Number.isFinite(event.normalizedProgress) && event.normalizedProgress >= 0) {
            ctx.state.traversalReports[event.name] = {scanning:event.scanning, normalizedProgress:event.normalizedProgress};
        } else if (["activate", "deactivate"].indexOf(event.name) >= 0 &&
                   Number.isInteger(event.count) && event.count >= 0) {
            ctx.state.traversalReports[event.name] = {count:event.count};
        } else return;
        ctx.state.traversalSequences[event.name] = event.sequence;
    });
    ctx.on("strike.object", function(event) {
        if (cores.indexOf(event.name) < 0 || ctx.state.scene !== "cores" || ctx.state.phase !== "cores") return;
        var qualifiedSource = typeof event.producerCharacter === "string" &&
            /^[0-9a-f]{16}$/.test(event.producerCharacter) && event.producerCharacter !== "0000000000000000" &&
            typeof event.resourceJoin === "string" && /^[0-9a-f]{16}$/.test(event.resourceJoin);
        var previous = ctx.state.objects[event.name];
        if (qualifiedSource && previous && common.accept(ctx.state, event) &&
            Number.isInteger(event.sequence) && event.sequence > 0 &&
            Number.isInteger(event.authorityGeneration) && event.authorityGeneration > 0 &&
            event.generation === event.authorityGeneration &&
            (previous.producerCharacter !== event.producerCharacter || previous.resourceJoin !== event.resourceJoin)) {
            // Only opted-in committed native inputs carry these identities.
            // Per-receiver sequences may overlap after authority handoff; keep
            // earned facts and replacement permission, never the old source's
            // current death witness or a correlated terminal candidate.
            delete ctx.state.objects[event.name];
            delete ctx.state.coreLive[event.name];
            ctx.state.pendingCoreTerminal = null;
        }
        var object = common.observeObject(ctx.state, event);
        if (!object) return;
        if (qualifiedSource) {
            object.producerCharacter = event.producerCharacter;
            object.resourceJoin = event.resourceJoin;
        }
        if (object.hasLiveEntity === true) {
            ctx.state.coreLive[event.name] = {generation:object.authorityGeneration,
                observationEpoch:ctx.state.observationEpoch, sequence:object.sequence};
            var lives = ctx.state.coreRecoveryLives || (ctx.state.coreRecoveryLives = {});
            lives[event.name] = ctx.state.coreLive[event.name];
            if (ctx.state.coreRecoveryRequests) delete ctx.state.coreRecoveryRequests[event.name];
        }
        finishCore(event.name);
        recoverCore(event.name, object, event);
    });
    // This captured terminal has no placement identity. Correlation is a
    // mission-local reconstruction: only one scanned live allocation may be
    // eligible, and its next newer core observation must be removal. Player
    // updates between terminal and removal do not consume the candidate.
    ctx.on("the-dreadnaught.core-terminal", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "cores" || ctx.state.phase !== "cores" ||
            typeof event.serial !== "string" || !/^[0-9a-f]{8}$/.test(event.serial) || event.serial === "00000000" ||
            typeof event.resourceJoin !== "string" || !/^[0-9a-f]{16}$/.test(event.resourceJoin) ||
            !Number.isFinite(event.atUnixMilli) || !Number.isFinite(event.expiresAtUnixMilli) ||
            event.expiresAtUnixMilli <= event.atUnixMilli) return;
        ctx.state.pendingCoreTerminal = null;
        if (event.qualified !== true || !event.generations) return;
        var eligible = cores.filter(function(name) {
            var object = ctx.state.objects[name], witness = ctx.state.coreLive[name];
            return ctx.state.coreScanned[name] && !ctx.state.coreDead[name] && object && witness &&
                object.hasLiveEntity === true && object.generation === object.authorityGeneration &&
                object.authorityGeneration === event.generations[name] &&
                witness.generation === object.authorityGeneration && witness.sequence === object.sequence &&
                witness.observationEpoch === ctx.state.observationEpoch;
        });
        if (eligible.length !== 1) return;
        var name = eligible[0], object = ctx.state.objects[name];
        ctx.state.pendingCoreTerminal = {name:name, generation:object.authorityGeneration,
            sequence:object.sequence, epoch:ctx.state.sceneEpoch, observationEpoch:ctx.state.observationEpoch,
            resourceJoin:event.resourceJoin, serial:event.serial, atUnixMilli:event.atUnixMilli,
            expiresAtUnixMilli:event.expiresAtUnixMilli};
    });
    ctx.on("the-dreadnaught.core-observation", function(event) {
        var pending = ctx.state.pendingCoreTerminal;
        if (!pending || !common.accept(ctx.state, event) || ctx.state.scene !== "cores" || ctx.state.phase !== "cores" ||
            !Number.isInteger(event.sequence) || event.sequence <= 0) return;
        var object = ctx.state.objects[event.name];
        if (!object || object.sequence !== event.sequence) return;
        // A duplicate/older sample does not consume or corroborate a terminal.
        if (event.name === pending.name && event.sequence <= pending.sequence) return;
        ctx.state.pendingCoreTerminal = null;
        if (event.name !== pending.name || event.generation !== pending.generation || event.removed !== true ||
            event.resourceJoin !== pending.resourceJoin || pending.epoch !== ctx.state.sceneEpoch ||
            pending.observationEpoch !== ctx.state.observationEpoch || object.hasLiveEntity !== false ||
            !Number.isFinite(event.atUnixMilli) || event.atUnixMilli < pending.atUnixMilli ||
            event.atUnixMilli > pending.expiresAtUnixMilli ||
            object.generation !== pending.generation || object.authorityGeneration !== pending.generation ||
            !ctx.state.coreScanned[event.name] || ctx.state.coreDead[event.name]) return;
        creditCore(event.name);
    });
    ctx.on("strike.interaction", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "hull" || ctx.state.phase !== "beacon" ||
            event.name !== "beacon" || !allCoresDead() || ctx.state.beaconPlaced) return;
        ctx.state.beaconPlaced = true;
        ctx.state.phase = "tank";
        effect("beacon");
        effect("tank");
        objective("tank");
        common.presentation(ctx, "beacon-tank");
        effect("sound/beacon-alarm");
        music("beacon");
    });
    ctx.on("strike.actor", function(event) {
        if (ctx.state.scene !== "hull" || ctx.state.phase !== "tank" || event.name !== "goliath") return;
        var observed = common.observeActor(ctx.state, event);
        var actor = ctx.state.actors && ctx.state.actors.goliath;
        if (observed && actor && actor.generation === actor.authorityGeneration &&
            actor.bodyVitality > 0 && actor.retired !== true && !ctx.state.tankSeen) {
            ctx.state.tankSeen = true;
            music("tank");
        }
        finishTank();
    });
    ctx.on("strike.actor.killed", function(event) {
        if (ctx.state.scene !== "hull" || ctx.state.phase !== "tank" || event.name !== "goliath") return;
        common.observeKill(ctx.state, event);
        finishTank();
    });
    ctx.on("strike.squad", function(event) {
        if (typeof event.name === "string" && event.name.indexOf("optional:") === 0 &&
            common.observeSquad(ctx, event)) ctx.state.optionalClears[event.name] = true;
    });
    ctx.on("the-dreadnaught.dustoff.retired", function() {
        if (ctx.state.completed || ctx.state.phase !== "outro" || !ctx.state.tankDead ||
            !ctx.state.beaconPlaced || !allCoresDead()) return;
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        common.presentation(ctx, "foothold");
        music("stopped");
        ctx.emit("activity.complete", {id:"the-dreadnaught"});
        ctx.emit("strike.quest.credit", {id:"the-dreadnaught.complete"});
    });
    ctx.on("strike.observation.restarted", function() {
        rememberUnavailableGoliath();
        rememberCoreLives();
        common.restartObservations(ctx.state);
        ctx.state.scene = "";
        ctx.state.scanSequences = {};
        ctx.state.coreLive = {};
        ctx.state.pendingCoreTerminal = null;
        ctx.state.traversalSequences = {};
        ctx.state.traversalReports = {};
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (ctx.state.completed || !ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
        ctx.state.coreLive = {};
        ctx.state.coreRecoveryLives = {};
        ctx.state.coreRecoveryRequests = {};
        ctx.state.pendingCoreTerminal = null;
        music("stopped");
        resume(true);
        restoreMusic();
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (common.isCheckpointWipe(event) &&
            ["cores", "tank"].indexOf(ctx.state.phase) >= 0) MissionCommon.interruptCheckpoint(ctx.state, event);
    });
    ctx.on("player.respawned", function(event) {
        if (event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch || !ctx.state.interrupted) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        // A teammate revived before the shared reset committed. Keep current
        // populations, scanner challenges and earned attempt state intact.
        if (event.checkpointCancelled === true) return;
        rememberUnavailableGoliath();
        rememberCoreLives();
        common.restartObservations(ctx.state);
        ctx.state.coreLive = {};
        ctx.state.pendingCoreTerminal = null;
        ctx.state.scanSequences = {};
        resume(false);
        restoreMusic();
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"the-dreadnaught"});
    });
})
