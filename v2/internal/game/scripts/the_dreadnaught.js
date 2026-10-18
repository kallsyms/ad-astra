(function(ctx) {
    var common = AuthoredStrikeCommon;
    var cores = ["breech", "passage", "wall"];
    function objective(id) { ctx.emit("objective.activate", {id:id}); }
    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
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
    function resume() {
        if (ctx.state.scene === "landing" && ctx.state.phase === "infiltrate") {
            objective("infiltrate");
            effect("infiltrate");
            armTraversal();
        } else if (ctx.state.scene === "cores" && ctx.state.phase === "cores") {
            objective("cores");
            armCores();
            armTraversal();
        } else if (ctx.state.scene === "hull" && ctx.state.phase === "beacon") {
            objective("beacon");
            effect("beacon");
        } else if (ctx.state.scene === "hull" && ctx.state.phase === "tank") {
            objective("tank");
            effect("tank");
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
    function creditCore(name) {
        ctx.state.coreDead[name] = true;
        var destroyed = Object.keys(ctx.state.coreDead).filter(function(id) { return ctx.state.coreDead[id] === true; }).length;
        common.presentation(ctx, "core-" + destroyed);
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
        ctx.emit("cinematic.activate", {id:"dustoff"});
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.coreScanned = {};
        ctx.state.coreDead = {};
        ctx.state.coreLive = {};
        ctx.state.pendingCoreTerminal = null;
        ctx.state.optionalClears = {};
        ctx.state.scanRevision = 0;
        ctx.state.scanSequences = {};
        ctx.state.traversalRevision = 0;
        ctx.state.traversalSequences = {};
        ctx.state.traversalReports = {};
        ctx.state.beaconPlaced = false;
        ctx.state.tankDead = false;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "infiltrate";
        objective("infiltrate");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch || event.id === ctx.state.scene) return;
        common.enterScene(ctx.state, event.id);
        ctx.state.coreLive = {};
        ctx.state.pendingCoreTerminal = null;
        if (event.id === "cores" && ctx.state.phase === "infiltrate") ctx.state.phase = "cores";
        resume();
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
        var object = common.observeObject(ctx.state, event);
        if (!object) return;
        if (object.hasLiveEntity === true)
            ctx.state.coreLive[event.name] = {generation:object.authorityGeneration,
                observationEpoch:ctx.state.observationEpoch, sequence:object.sequence};
        finishCore(event.name);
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
    });
    ctx.on("strike.actor", function(event) {
        if (ctx.state.scene !== "hull" || ctx.state.phase !== "tank" || event.name !== "goliath") return;
        common.observeActor(ctx.state, event);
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
        ctx.emit("activity.complete", {id:"the-dreadnaught"});
        ctx.emit("strike.quest.credit", {id:"the-dreadnaught.complete"});
    });
    ctx.on("strike.observation.restarted", function() {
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
        ctx.state.pendingCoreTerminal = null;
        resume();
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
        common.restartObservations(ctx.state);
        ctx.state.coreLive = {};
        ctx.state.pendingCoreTerminal = null;
        ctx.state.scanSequences = {};
        resume();
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"the-dreadnaught"});
    });
})
