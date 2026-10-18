(function(ctx) {
    var common = AuthoredStrikeCommon;
    function objective(id) { ctx.emit("objective.activate", {id:id}); }
    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
    function rememberElevatorClear() {
        var squad = ctx.state.squads && ctx.state.squads["optional:elevator_squad"];
        if (squad && squad.cleared === true && Number.isInteger(squad.authorityGeneration) &&
            squad.authorityGeneration > 0 &&
            squad.completedGeneration === squad.authorityGeneration)
            ctx.state.elevatorCleared = true;
    }
    function armLift() {
        var revision = ctx.state.liftRevision || 0;
        if (!Number.isInteger(revision) || revision < 0 || revision >= 2147483647)
            throw new Error("Cayde lift revision exhausted");
        ctx.state.liftRevision = revision + 1;
        ctx.state.liftSequences = {};
        effect("lift");
    }
    function armScan() {
        var revision = ctx.state.scanRevision || 0;
        if (!Number.isInteger(revision) || revision < 0 || revision >= 2147483647)
            throw new Error("Cayde gantry scan revision exhausted");
        ctx.state.scanRevision = revision + 1;
        ctx.state.scanSequence = 0;
        effect("scan");
    }
    function resume() {
        if (ctx.state.scene !== "spire") return;
        // Arrival at the gantry is earned separately from the seven-member
        // quota. A fresh lower recovery never inherits an old moving car.
        if (!ctx.state.liftArrived) {
            ctx.state.selectedLift = "";
            ctx.state.liftMode = "bottom";
        }
        armLift();
        if (["spire", "elevator", "bridge", "scan", "climb", "boss", "cache"].indexOf(ctx.state.phase) >= 0)
            objective(ctx.state.phase);
        if (ctx.state.phase === "scan") armScan();
        else if (ctx.state.phase === "boss" && !ctx.state.bossDead) effect("boss");
        else if (ctx.state.phase === "cache" && ctx.state.bossDead) effect("cache");
        else if (ctx.state.bridgePowered) effect("bridge");
        else if (["elevator", "bridge"].indexOf(ctx.state.phase) >= 0) effect("elevator");
    }
    function bossDeath() {
        if (ctx.state.scene !== "spire" || ctx.state.phase !== "boss" ||
            !common.actorDead(ctx.state, "echo")) return;
        ctx.state.bossDead = true;
        common.presentation(ctx, "echo-defeated");
        ctx.state.phase = "cache";
        effect("cache");
        objective("cache");
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.bridgePowered = false;
        ctx.state.bossDead = false;
        ctx.state.scanRevision = 0;
        ctx.state.scanSequence = 0;
        ctx.state.elevatorCleared = false;
        ctx.state.liftRevision = 0;
        ctx.state.liftArrived = false;
        ctx.state.selectedLift = "";
        ctx.state.liftMode = "bottom";
        ctx.state.liftSequences = {};
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "approach";
        objective("approach");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch || event.id === ctx.state.scene) return;
        rememberElevatorClear();
        common.enterScene(ctx.state, event.id);
        resume();
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event)) return;
        if (ctx.state.scene === "blast" && ctx.state.phase === "approach" && event.name === "goto-ship") {
            ctx.state.phase = "spire";
            objective("spire");
        } else if (ctx.state.scene === "spire" && ctx.state.phase === "spire" && event.name === "goto-ball") {
            ctx.state.phase = "elevator";
            effect("elevator");
            objective("elevator");
        } else if (ctx.state.scene === "spire" && ctx.state.phase === "bridge" &&
            ctx.state.elevatorCleared && ctx.state.liftArrived && event.name === "goto-bridge") {
            ctx.state.phase = "scan";
            armScan();
            objective("scan");
        } else if (ctx.state.scene === "spire" && ctx.state.phase === "climb" &&
            ctx.state.bridgePowered && event.name === "checkpoint") {
            if (!ctx.state.climbCheckpoint) {
                ctx.state.climbCheckpoint = true;
                objective("climb");
            }
        } else if (ctx.state.scene === "spire" && ctx.state.phase === "climb" &&
            ctx.state.bridgePowered && event.name === "goto-boss") {
            ctx.state.phase = "boss";
            effect("boss");
            objective("boss");
        }
    });
    ctx.on("strike.ghost-link", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "spire" ||
            ctx.state.phase !== "scan" || event.name !== "gantry-ghost" ||
            !Number.isInteger(event.sequence) || event.sequence <= 0 ||
            !Number.isInteger(event.authorityRevision) || event.authorityRevision <= 0 ||
            event.authorityRevision !== ctx.state.scanRevision || event.restartRevision !== event.authorityRevision ||
            typeof event.scanning !== "boolean" || !Number.isFinite(event.normalizedProgress) ||
            event.normalizedProgress < 0 || event.sequence <= ctx.state.scanSequence) return;
        ctx.state.scanSequence = event.sequence;
        if (event.normalizedProgress < 1) return;
        ctx.state.bridgePowered = true;
        common.presentation(ctx, "bridge-powered");
        ctx.state.phase = "climb";
        effect("bridge");
        objective("climb");
    });
    ctx.on("strike.actor", function(event) {
        if (ctx.state.scene !== "spire" || ctx.state.phase !== "boss" || event.name !== "echo") return;
        common.observeActor(ctx.state, event);
        bossDeath();
    });
    ctx.on("strike.actor.killed", function(event) {
        if (ctx.state.scene !== "spire" || ctx.state.phase !== "boss" || event.name !== "echo") return;
        common.observeKill(ctx.state, event);
        bossDeath();
    });
    ctx.on("strike.squad", function(event) {
        if (typeof event.name !== "string" || event.name.indexOf("optional:") !== 0) return;
        if (common.observeSquad(ctx, event) && ctx.state.scene === "spire" &&
            ctx.state.phase === "elevator" && event.name === "optional:elevator_squad") {
            ctx.state.elevatorCleared = true;
            // Refresh the echoed challenge even if the player was already
            // standing in the boarding volume when the quota exhausted.
            armLift();
        }
    });
    ctx.on("cayde.lift.monitor", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "spire" ||
            event.revision !== ctx.state.liftRevision || !Number.isInteger(event.sequence) || event.sequence <= 0 ||
            !Number.isInteger(event.count) || event.count < 0 || typeof event.name !== "string" ||
            !/^[abc]:(bottom|top)$/.test(event.name)) return;
        var sequences = ctx.state.liftSequences;
        if (event.sequence <= (sequences[event.name] || 0)) return;
        sequences[event.name] = event.sequence;
        if (event.count === 0 || !ctx.state.elevatorCleared) return;
        var parts = event.name.split(":"), lift = parts[0], level = parts[1];
        if (ctx.state.phase === "elevator" && ctx.state.selectedLift === "" && level === "bottom") {
            ctx.state.selectedLift = lift;
            ctx.state.liftMode = "ascending";
            common.presentation(ctx, "lift-started");
            effect("lift");
        } else if (ctx.state.phase === "elevator" && ctx.state.selectedLift === lift &&
            ctx.state.liftMode === "ascending" && level === "top") {
            ctx.state.liftMode = "arrived";
            ctx.state.liftArrived = true;
            ctx.state.phase = "bridge";
            effect("lift");
            objective("bridge");
        }
    });
    ctx.on("strike.interaction", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "spire" ||
            ctx.state.phase !== "cache" || !ctx.state.bossDead || event.name !== "cache") return;
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        ctx.emit("activity.complete", {id:"cayde-stash"});
        ctx.emit("strike.quest.credit", {id:"cayde-stash.complete"});
    });
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
        ctx.state.scene = "";
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (ctx.state.completed || !ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
        resume();
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (common.isCheckpointWipe(event) && ctx.state.phase === "boss")
            MissionCommon.interruptCheckpoint(ctx.state, event);
    });
    ctx.on("player.respawned", function(event) {
        if (event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch || !ctx.state.interrupted) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        // A teammate revived before the shared reset committed. Keep current
        // populations, scanner challenges and earned attempt state intact.
        if (event.checkpointCancelled === true) return;
        common.restartObservations(ctx.state);
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"cayde-stash"});
    });
})
