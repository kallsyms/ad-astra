(function(ctx) {
    var common = AuthoredStrikeCommon;
    var policy = DreadPatrolPolicy;
    var beaconScenes = ["hull", "mausoleum", "souls"];
    var scoutSquads = ["scout:sp_enc_ca_plateau_e._squad[0]", "scout:sp_enc_hi_harass_a._squad[0]"];

    function project(retry) {
        ctx.emit("objective.activate", {id:"current"});
        ctx.emit("encounter.activate", {id:retry ? "retry" : "current"});
    }
    function validTime(at) { return Number.isSafeInteger(at) && at > 0 && at < 9007199254740000; }
    function resetTimedWork() {
        ctx.state.scoutDeadline = 0;
        ctx.state.scoutInside = false;
        ctx.state.monitorSequence = 0;
        ctx.state.raceArmed = false;
        ctx.state.raceUpdatedAt = 0;
        ctx.state.raceDeadline = 0;
        if (!ctx.state.raceComplete) {
            ctx.state.raceCharge = 0;
            ctx.state.raceCheckpoints = {};
        }
        ctx.state.timerRevision++;
        ctx.state.scoutRevision++;
    }
    function restore(retry) {
        if (!ctx.state.ready || ctx.state.completed) return;
        if (!ctx.state.beacons[0]) ctx.state.phase = "plant0";
        else if (!ctx.state.scoutComplete) ctx.state.phase = "scout";
        else if (!ctx.state.raceComplete) ctx.state.phase = ctx.state.raceArmed ? "race" : "plant1";
        else if (!ctx.state.beacons[2]) ctx.state.phase = "plant2";
        else ctx.state.phase = "hunt";
        project(retry === true);
    }
    function groupPrefix(group, blight) {
        return group < 2 ? "taken_hunt_shroud._blight_group[" + group + "]._blight[" + blight + "]" :
            "taken_hunt_shroud_ultra_group._blight[" + blight + "]";
    }
    function groupSquads(group) {
        var result = [];
        for (var blight = 0; blight < 3; blight++) {
            var prefix = groupPrefix(group, blight);
            result.push(prefix + "._sq_taken[0]");
            if (group < 2 || blight > 0) result.push(prefix + "._sq_taken[1]");
        }
        return result;
    }
    function finishHunt() {
        var group = ctx.state.huntGroup;
        if (ctx.state.phase !== "hunt" || ctx.state.scene !== "trench" || group > 2) return;
        var blights = [0,1,2].every(function(index) {
            return ctx.state.destroyedBlights[groupPrefix(group, index) + "._blight"] === true;
        });
        if (!blights || !groupSquads(group).every(function(name) {
            return ctx.state.squads[name] && ctx.state.squads[name].cleared === true;
        })) return;
        if (group === 2) {
            var boss = ctx.state.squads["taken_hunt_shroud_ultra_group._blight[0]._sq_taken[0]"];
            if (!ctx.state.bossKill || ctx.state.bossKill.authorityGeneration !== boss.completedGeneration) return;
        }
        ctx.state.huntGroup++;
        if (ctx.state.huntGroup < 3) { project(false); return; }
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        project(false);
        common.presentation(ctx, "hunt-complete");
        ctx.emit("activity.complete", {id:"dread-patrol"});
    }
    function decayRace(at) {
        if (!validTime(at) || at < ctx.state.raceUpdatedAt) return false;
        if (ctx.state.raceUpdatedAt > 0) {
            ctx.state.raceCharge = Math.max(0, ctx.state.raceCharge -
                (at - ctx.state.raceUpdatedAt) * policy.decayPerSecond / 1000);
        }
        ctx.state.raceUpdatedAt = at;
        if (ctx.state.raceDeadline > 0 && ctx.state.raceCharge <= 0) {
            resetTimedWork();
            ctx.state.phase = "plant1";
            project(true);
            return false;
        }
        return true;
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.ready = false;
        ctx.state.phase = "loading";
        ctx.state.beacons = [false, false, false];
        ctx.state.scoutComplete = false;
        ctx.state.scoutClears = {};
        ctx.state.raceComplete = false;
        ctx.state.huntGroup = 0;
        ctx.state.destroyedBlights = {};
        ctx.state.bossKill = null;
        ctx.state.timerRevision = 0;
        ctx.state.scoutRevision = 0;
        resetTimedWork();
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.ready || ctx.state.completed) return;
        ctx.state.ready = true;
        restore();
    });
    ctx.on("strike.scene.ready", function(event) {
        if (!ctx.state.ready || ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch ||
            event.id === ctx.state.scene && !ctx.state.needsRestore) return;
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else common.enterScene(ctx.state, event.id);
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        restart();
        restore(true);
    });
    ctx.on("strike.object", function(event) {
        if (!common.accept(ctx.state, event)) return;
        var beacon = ["beacon0", "beacon1", "beacon2"].indexOf(event.name);
        if (beacon >= 0) {
            if (ctx.state.phase !== "plant" + beacon || ctx.state.scene !== beaconScenes[beacon]) return;
            var object = common.observeObject(ctx.state, event);
            if (!object || !object.hasLiveEntity || !object.interactionAccepted) return;
            ctx.state.beacons[beacon] = true;
            if (beacon === 1) ctx.state.raceArmed = true;
            common.presentation(ctx, "beacon-" + beacon);
            restore();
            return;
        }
        if (ctx.state.phase !== "hunt" || ctx.state.scene !== "trench") return;
        var group = ctx.state.huntGroup;
        var expected = [0,1,2].some(function(index) { return event.name === groupPrefix(group, index) + "._blight"; });
        if (!expected) return;
        var blight = common.observeObject(ctx.state, event);
        if (!blight || !blight.boundDead || blight.hasLiveEntity) return;
        ctx.state.destroyedBlights[event.name] = true;
        finishHunt();
    });
    ctx.on("dread-patrol.scout", function(event) {
        if (ctx.state.phase !== "scout" || ctx.state.scene !== "hull" || event.name !== "scout" ||
            !common.accept(ctx.state, event) || !Number.isInteger(event.sequence) ||
            event.sequence <= ctx.state.monitorSequence || event.revision !== ctx.state.scoutRevision ||
            !Number.isInteger(event.count) || event.count < 0 ||
            !validTime(event.atUnixMilli)) return;
        ctx.state.monitorSequence = event.sequence;
        ctx.state.scoutInside = event.count > 0;
        if (!ctx.state.scoutInside) {
            ctx.state.scoutDeadline = 0;
            ctx.state.timerRevision++;
        } else if (!ctx.state.scoutDeadline) {
            ctx.state.scoutDeadline = event.atUnixMilli + policy.scoutDuration;
            ctx.state.timerRevision++;
        }
        project(false);
    });
    ctx.on("strike.trigger", function(event) {
        if (ctx.state.phase !== "race" || ctx.state.scene !== "mausoleum" || !common.accept(ctx.state, event) ||
            !validTime(event.atUnixMilli) || !/^race-(normal-(?:[0-9]|1[0-6])|gold-[0-2])$/.test(event.name) ||
            ctx.state.raceCheckpoints[event.name] || !decayRace(event.atUnixMilli)) return;
        ctx.state.raceCheckpoints[event.name] = true;
        ctx.state.raceCharge = Math.min(policy.raceTarget, ctx.state.raceCharge +
            (event.name.indexOf("race-gold-") === 0 ? policy.goldCharge : policy.normalCharge));
        if (ctx.state.raceCharge >= policy.raceTarget) {
            ctx.state.raceComplete = true;
            common.presentation(ctx, "race-complete");
            ctx.state.raceDeadline = 0;
            ctx.state.timerRevision++;
            restore();
        } else {
            ctx.state.raceDeadline = event.atUnixMilli + 1000;
            ctx.state.timerRevision++;
            project(false);
        }
    });
    ctx.on("dread-patrol.timer.elapsed", function(event) {
        if (!common.accept(ctx.state, event) || !validTime(event.atUnixMilli) ||
            event.revision !== ctx.state.timerRevision) return;
        if (ctx.state.phase === "scout" && ctx.state.scene === "hull" && ctx.state.scoutInside &&
            event.deadline === ctx.state.scoutDeadline && ctx.state.scoutDeadline > 0 &&
            event.atUnixMilli >= ctx.state.scoutDeadline) {
            ctx.state.scoutComplete = true;
            common.presentation(ctx, "scout-complete");
            ctx.state.scoutDeadline = 0;
            ctx.state.timerRevision++;
            restore();
        } else if (ctx.state.phase === "race" && ctx.state.scene === "mausoleum" &&
            event.deadline === ctx.state.raceDeadline && ctx.state.raceDeadline > 0 &&
            event.atUnixMilli >= ctx.state.raceDeadline && decayRace(event.atUnixMilli)) {
            ctx.state.raceDeadline = event.atUnixMilli + 1000;
            ctx.state.timerRevision++;
            project(false);
        }
    });
    ctx.on("strike.squad", function(event) {
        if (ctx.state.scene === "hull" && ctx.state.beacons[0] &&
            (ctx.state.phase === "scout" || ctx.state.scoutComplete) &&
            scoutSquads.indexOf(event.name) >= 0) {
            if (common.observeSquad(ctx, event)) {
                var clears = ctx.state.scoutClears || (ctx.state.scoutClears = {});
                clears[event.name] = true;
            }
            return;
        }
        if (ctx.state.phase !== "hunt" || ctx.state.scene !== "trench" ||
            groupSquads(ctx.state.huntGroup).indexOf(event.name) < 0 ||
            !common.accept(ctx.state, event)) return;
        if (event.name === "taken_hunt_shroud_ultra_group._blight[0]._sq_taken[0]") {
            // Retain positive demand until the independent terminal report
            // arrives. Exhaustion alone includes failed native placements.
            if (!ctx.state.bossQuota) ctx.state.bossQuota = {};
            if (!MissionCommon.observeQuotaClear(ctx.state.bossQuota, event)) return;
            reconcileBoss();
        } else if (!common.observeSquad(ctx, event)) return;
        finishHunt();
    });
    function reconcileBoss() {
        if (!ctx.state.bossQuota || !ctx.state.bossKill ||
            ctx.state.bossQuota.completedGeneration !== ctx.state.bossKill.authorityGeneration) return;
        ctx.state.bossQuota.cleared = true;
        ctx.state.squads["taken_hunt_shroud_ultra_group._blight[0]._sq_taken[0]"] = ctx.state.bossQuota;
        ctx.emit("encounter.activate", {id:"strike.retire-cleared"});
    }
    ctx.on("strike.quest.kill", function(event) {
        if (ctx.state.phase !== "hunt" || ctx.state.scene !== "trench" || ctx.state.huntGroup !== 2 ||
            event.name !== "taken_hunt_shroud_ultra_group._blight[0]._sq_taken[0]" ||
            event.requiresDeathWitness === true || !common.accept(ctx.state, event) ||
            !Number.isInteger(event.authorityGeneration) || event.authorityGeneration <= 0 ||
            !validTime(event.atUnixMilli)) return;
        ctx.state.bossKill = {authorityGeneration:event.authorityGeneration};
        reconcileBoss();
        finishHunt();
    });
    function restart() {
        resetTimedWork();
        ctx.state.bossKill = null;
        ctx.state.bossQuota = null;
        groupSquads(ctx.state.huntGroup).forEach(function(name) { delete ctx.state.squads[name]; });
        Object.keys(ctx.state.destroyedBlights).forEach(function(name) {
            for (var index = 0; index < 3; index++) {
                if (name === groupPrefix(ctx.state.huntGroup, index) + "._blight")
                    delete ctx.state.destroyedBlights[name];
            }
        });
    }
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
        restart();
        ctx.state.needsRestore = true;
        ctx.state.sceneToRestore = ctx.state.scene;
        ctx.state.scene = "";
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (common.isCheckpointWipe(event)) {
            MissionCommon.interruptCheckpoint(ctx.state, event);
            // A production wipe is reversible until the reset commits.
            // Preserve the original unstamped journal behavior separately.
            if (event.checkpointWipe === undefined) restart();
        }
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
        restart();
        restore(true);
    });
    ctx.on("player.respawned", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        // A teammate revived before the shared reset committed. Keep current
        // populations, scanner challenges and earned attempt state intact.
        if (event.checkpointCancelled === true) return;
        common.restartObservations(ctx.state);
        restart();
        restore(true);
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"dread-patrol"});
    });
})
