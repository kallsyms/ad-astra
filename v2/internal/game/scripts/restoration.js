// Go validates wire inputs; the script correlates the three observed pieces of
// the Ghost interaction, regardless of their order or retransmission.
(function (ctx) {
    var supportNames = ["archon_4", "archon_6", "archon_8"];
    function supports() {
        if (!ctx.state.archonSupports && ctx.state.phase === "archon_combat") {
            // Old encounters observed neither refill health nor optional clear
            // history. Preserve their original required groups without adding
            // unobserved troops to an earned encounter after an upgrade.
            ctx.state.archonSupports = {legacyUnobserved:true, earned:2, released:2, cancelled:true};
        }
        return ctx.state.archonSupports;
    }
    function newSupports() {
        var observation = {};
        AuthoredStrikeCommon.initialize(observation);
        observation.scene = "dock13";
        observation.sceneEpoch = 1;
        return {earned:0, released:0, cancelled:false, initialConstructors:{}, generations:{}, minimumGenerations:{},
            current:{}, observation:observation};
    }
    function cleared(group) {
        return group && group.active && group.state === 2;
    }
    function releaseReinforcements() {
        var population = supports();
        if (ctx.state.phase !== "archon_combat" || ctx.state.interrupted || ctx.state.encounterInterrupted ||
            !population || population.legacyUnobserved || population.cancelled ||
            population.released >= population.earned || cleared((ctx.state.groups || {}).archon_2)) return;
        var groups = population.released === 0 ? ctx.state.groups || {} : population.current;
        if (!supportNames.every(function(name) {
            return cleared(groups[name]) && (population.released === 0 ?
                (population.initialConstructors || {})[name] === true : Number.isInteger(population.generations[name]));
        })) return;
        // The source run clears all three supports before either refill.
        // Queuing an earned threshold until their fixed slots are free is a
        // conservative reconstruction, not a recovered retail scheduler.
        supportNames.forEach(function(name) {
            population.minimumGenerations[name] = population.released === 0 ? 1 : population.generations[name] + 1;
        });
        population.current = {};
        population.released++;
        ctx.emit("encounter.activate", {id:"restoration_archon_reinforcements_" + population.released});
    }
    function observeRefill(population, event) {
        if (!Number.isInteger(event.authorityGeneration) || event.generation !== event.authorityGeneration ||
            event.authorityGeneration !== population.minimumGenerations[event.group]) return;
        var group = population.current[event.group] || {sequence:0, active:false, cleared:false};
        if (group.retirementRequested) return;
        if (!MissionCommon.observeState(group, event)) return;
        population.current[event.group] = group;
        population.generations[event.group] = event.authorityGeneration;
        if (ctx.state.encounterInterrupted) {
            group.active = false;
            group.cleared = false;
            return;
        }
        MissionCommon.observeSimpleClear(group, event, "completedBeforeInterruption");
        if (group.cleared) {
            group.retirementRequested = true;
            ctx.emit("encounter.activate", {id:"restoration_archon_support_retire_" + event.group.slice(7)});
        }
        releaseReinforcements();
    }
    ctx.on("restoration.observation.entered", function(event) {
        var population = supports();
        if (ctx.state.phase !== "archon_combat" || !population) return;
        var previousScope = population.legacyUnobserved ? population.legacyScope : population.observation.scope;
        if (previousScope === event.scope) return;
        function restartGroupObservation(group) {
            if (!group) return;
            group.sequence = 0;
            var earned = group.cleared || group.active && group.state === 2 ||
                group.completedBeforeInterruption && group.state === 2;
            if (!earned) {
                group.active = false;
                group.cleared = false;
            }
        }
        ["archon_2", "archon_4", "archon_6", "archon_8"].forEach(function(name) {
            restartGroupObservation((ctx.state.groups || {})[name]);
        });
        if (population.legacyUnobserved) {
            population.legacyScope = event.scope;
            return;
        }
        AuthoredStrikeCommon.restartObservations(population.observation);
        population.observation.scope = event.scope;
        population.observation.interrupted = !!ctx.state.encounterInterrupted;
        Object.keys(population.current).forEach(function(name) {
            restartGroupObservation(population.current[name]);
        });
    });
    ctx.on("restoration.riksis", function(event) {
        var population = supports();
        if (ctx.state.phase !== "archon_combat" || ctx.state.interrupted || ctx.state.encounterInterrupted || !population ||
            population.legacyUnobserved || population.cancelled || event.name !== "riksis") return;
        var body = AuthoredStrikeCommon.observeActor(population.observation, event);
        if (body === null || body <= 0) return;
        // Interior code k decodes to (k-.5)/14. Codes10/6 are the first
        // representable samples below the guide's70%/40%, about67.86%/39.29%.
        if (body <= 10) population.earned = Math.max(population.earned, 1);
        if (body <= 6) population.earned = 2;
        releaseReinforcements();
    });
    // Scene observation belongs to the admitted manager, while a true wipe
    // starts a new attempt. Ordinary reconnect only replaces observations.
    ctx.on("activity.created", function() {
        ctx.state.scene = "";
        ctx.state.sceneEpoch = 0;
        ctx.state.observationEpoch = 0;
        ctx.state.interrupted = false;
    });
    ctx.on("strike.scene.ready", function(event) {
        if (event.epoch !== (ctx.state.sceneEpoch || 0) ||
            event.observationEpoch !== (ctx.state.observationEpoch || 0) ||
            event.id === ctx.state.scene) return;
        delete ctx.state.checkpointTarget;
        ctx.state.scene = event.id;
        ctx.state.sceneEpoch = (ctx.state.sceneEpoch || 0) + 1;
        ctx.state.interrupted = false;
    });
    ctx.on("legacy.observation.restarted", function() {
        MissionCommon.retireCheckpointTarget(ctx.state);
        ctx.state.sceneEpoch = ctx.state.sceneEpoch || 0;
        ctx.state.observationEpoch = (ctx.state.observationEpoch || 0) + 1;
        ctx.state.scene = "";
        Object.keys(ctx.state.groups || {}).forEach(function(name) {
            var group = ctx.state.groups[name];
            group.sequence = 0;
            if (!(group.cleared || group.active && group.state === 2 || group.completedBeforeInterruption)) {
                group.active = false;
                group.cleared = false;
            }
        });
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        ctx.state.sceneEpoch = event.epoch;
        ctx.state.observationEpoch = (ctx.state.observationEpoch || 0) + 1;
        ctx.state.interrupted = false;
        // Restart the Hangar entry, retaining the earlier ship/network scans.
        ctx.state.groups = {};
        ctx.state.archonSupports = null;
        ctx.state.archonMusicStopped = false;
        ctx.state.encounterInterrupted = false;
        ctx.state.ghost = {};
        ctx.state.phase = "dock_combat";
        ctx.emit("encounter.activate", {id:"restoration_checkpoint_entry"});
    });
    ctx.on("activity.ready", function () {
        if (ctx.state.phase === "loading") ctx.state.phase = "crash_site";
    });
    ctx.on("interaction.evidence", function (event) {
        if (ctx.state.interrupted) return;
        if (ctx.state.phase !== "crash_site" && ctx.state.phase !== "access_cosmodrome_network") return;
        if (!ctx.state.ghost) ctx.state.ghost = {};
        if (event.incident) ctx.state.ghost[event.incident] = true;
        if (event.sensor) ctx.state.ghost.sensed = true;
        if (!ctx.state.ghost[2934] || !ctx.state.ghost[2805] || !ctx.state.ghost.sensed) return;
        if (ctx.state.phase === "crash_site") {
            ctx.state.phase = "ship_scan";
            ctx.state.shipScanStartedAt = event.atUnixMilli || 0;
            ctx.state.shipScanStage = "return";
            // The 28/30/36-second stages below are empirical mission wall-time
            // policy. Neither authored durations nor client completion gates
            // have been recovered; performance argument updates are server
            // outputs, not evidence of those gates. See notes/combat-checkpoint-protocol.md.
            ctx.state.shipScanDeadline = ctx.state.shipScanStartedAt + 28000;
            ctx.state.crashSiteInteracted = true;
            ctx.emit("objective.complete", {id: "crash_site"});
        } else {
            ctx.state.phase = "find_warp_drive";
            ctx.state.shipScanStage = null;
            ctx.state.shipScanDeadline = null;
            ctx.state.networkPresentationPending = true;
            ctx.emit("objective.complete", {id: "restoration_network"});
            ctx.emit("objective.activate", {id: "restoration_warp_drive"});
        }
        ctx.state.ghost = {};
    });
    ctx.on("restoration.network.target-acknowledged", function () {
        if (ctx.state.phase !== "find_warp_drive" || ctx.state.interrupted ||
            ctx.state.networkPresentationPending !== true) return;
        // Native80802a74 echoes the accepted target/revision, not physical
        // interpolation completion. Original3313 precedes the F5 triple3317.
        ctx.state.networkPresentationPending = false;
        ctx.state.networkPresentationEarned = true;
        ctx.emit("encounter.activate", {id:"restoration_network_target_acknowledged"});
    });
    // Deadlines are owned by this accepted scan and survive VM reopening. The
    // adapter supplies elapsed events; no capture row or elapsed timer can
    // fabricate the subsequent network interaction.
    ctx.on("restoration.scan.elapsed", function (event) {
        if (event.stage !== ctx.state.shipScanStage || event.atUnixMilli < ctx.state.shipScanDeadline) return;
        if (ctx.state.phase !== "ship_scan" && ctx.state.phase !== "access_cosmodrome_network") return;
        if (event.stage === "return") {
            ctx.emit("objective.activate", {id: "restoration_ship_scan_return"});
            ctx.state.shipScanStage = "network";
            ctx.state.shipScanDeadline = ctx.state.shipScanStartedAt + 30000;
        } else if (event.stage === "network") {
            ctx.state.phase = "access_cosmodrome_network";
            ctx.emit("objective.activate", {id: "access_cosmodrome_network"});
            ctx.state.shipScanStage = "finish";
            ctx.state.shipScanDeadline = ctx.state.shipScanStartedAt + 36000;
        } else if (event.stage === "finish") {
            ctx.emit("objective.complete", {id: "restoration_ship_scan"});
            ctx.state.shipScanStage = null;
            ctx.state.shipScanDeadline = null;
        }
    });
    ctx.on("sensor.signal", function (event) {
        if (ctx.state.interrupted) return;
        if (ctx.state.phase !== "find_warp_drive" || event.sensor !== "dock_entry") return;
        ctx.state.phase = "dock_combat";
        ctx.emit("encounter.activate", {id: "restoration_dock_entry"});
    });
    ctx.on("encounter.state", function (event) {
        if (ctx.state.interrupted) return;
        if (ctx.state.phase !== "dock_combat" && ctx.state.phase !== "archon_combat") return;
        if (ctx.state.phase === "dock_combat" && event.group.indexOf("dock_") !== 0 || ctx.state.phase === "archon_combat" && event.group.indexOf("archon_") !== 0) return;
        var population = ctx.state.phase === "archon_combat" ? supports() : null;
        if (population && !population.legacyUnobserved && population.released > 0 && supportNames.indexOf(event.group) !== -1) {
            // The initial required clears stay in groups. Optional refill
            // observations have their own current-generation clear history.
            observeRefill(population, event);
            return;
        }
        if (!ctx.state.groups) ctx.state.groups = {};
        var group = ctx.state.groups[event.group] || {sequence:0, active:false, cleared:false};
        if (!MissionCommon.observeState(group, event)) return;
        ctx.state.groups[event.group] = group;
        // Keep watermarks during teardown, without turning cleanup into victory.
        if (ctx.state.encounterInterrupted) {
            group.active = false;
            group.cleared = false;
            return;
        }
        MissionCommon.observeSimpleClear(group, event, "completedBeforeInterruption");
        if (population && !population.legacyUnobserved && supportNames.indexOf(event.group) !== -1 && event.initialConstructor === true) {
            if (!population.initialConstructors) population.initialConstructors = {};
            population.initialConstructors[event.group] = true;
        }
        var groupCleared = function (name) {
            var current = ctx.state.groups[name];
            return cleared(current);
        };
        if (ctx.state.phase === "dock_combat" && groupCleared("dock_5") && groupCleared("dock_6")) {
            ctx.state.phase = "archon_combat";
            ctx.state.archonSupports = newSupports();
            ctx.emit("encounter.activate", {id: "restoration_archon"});
            ctx.emit("encounter.activate", {id: "restoration_archon_wave"});
            ctx.emit("objective.activate", {id: "restoration_archon"});
        }
        // Original5133 finishes Riksis, then5141 releases cue1 while a
        // supporting cohort remains until5315. Keep the full mission gate.
        if (ctx.state.phase === "archon_combat" && groupCleared("archon_2") && !ctx.state.archonMusicStopped) {
            ctx.state.archonMusicStopped = true;
            ctx.emit("encounter.activate", {id:"restoration_archon_music_stop"});
        }
        if (ctx.state.phase === "archon_combat" && population && !population.legacyUnobserved && groupCleared("archon_2")) {
            population.cancelled = true;
            if (population.released > 0) ctx.emit("encounter.activate", {id:"restoration_archon_reinforcements_retire"});
        }
        if (ctx.state.phase === "archon_combat" && groupCleared("archon_2") && groupCleared("archon_4") && groupCleared("archon_6") && groupCleared("archon_8")) {
            ctx.state.phase = "fallen_cleared";
            ctx.emit("objective.complete", {id: "restoration_fallen"});
            ctx.emit("activity.complete", {id: "restoration"});
        }
        releaseReinforcements();
    });
    ctx.on("combat.report", function (event) {
        if (ctx.state.phase === "postgame") return;
        if (!MissionCommon.accountCombat(ctx.state, event, MissionCommon.storyCombat)) return;
        // A surviving peer still owns the live encounter. A qualified wipe
        // freezes its witnesses until either cancellation or a real reset.
        // Retain the old personal-respawn hold for historical/solo deaths.
        if (event.kind === "death" && event.checkpointWipe !== true &&
            !(event.checkpointWipe === false && event.solo === false)) {
            if (ctx.state.phase === "dock_combat" || ctx.state.phase === "archon_combat") {
                ctx.state.encounterInterrupted = true;
                Object.keys(ctx.state.groups || {}).forEach(function (name) {
                    var group = ctx.state.groups[name];
                    // Persisted pre-shared-helper groups have no cleared field.
                    if (group.cleared === undefined) group.cleared = group.active && group.state === 2;
                    MissionCommon.interruptSquad(group, "completedBeforeInterruption");
                });
                var population = supports();
                if (population && !population.legacyUnobserved) {
                    population.observation.interrupted = true;
                    Object.keys(population.current).forEach(function(name) {
                        MissionCommon.interruptSquad(population.current[name], "completedBeforeInterruption");
                    });
                }
            }
        }
        MissionCommon.emitCombat(ctx, event, MissionCommon.storyCombat);
        if (event.checkpointWipe === true && MissionCommon.isCheckpointWipe(event) && MissionCommon.checkpointScene(ctx.state, event) === "dock13" &&
            ["find_warp_drive", "dock_combat", "archon_combat"].indexOf(ctx.state.phase) >= 0) MissionCommon.interruptCheckpoint(ctx.state, event);
    });
    ctx.on("player.respawned", function (event) {
        event = event || {};
        if (event.checkpointCancelled === true) {
            if (event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
            MissionCommon.finishCheckpointCancellation(ctx.state, event);
            ctx.state.interrupted = false;
            return;
        }
        if (ctx.state.interrupted) {
            if (event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
            MissionCommon.finishCheckpointCancellation(ctx.state, event);
            ctx.state.interrupted = false;
        }
        if (!ctx.state.encounterInterrupted) return;
        ctx.state.encounterInterrupted = false;
        // Unfinished groups need a new active observation. Groups proven
        // clear before death retain that witness; their enemies can stay dead.
        // The latest state must still be clear, and a fresh active report
        // reopens them. Respawn alone neither completes nor restarts squads.
        Object.keys(ctx.state.groups || {}).forEach(function (name) {
            var group = ctx.state.groups[name];
            MissionCommon.resumeSquad(group, "completedBeforeInterruption");
        });
        var population = supports();
        if (population && !population.legacyUnobserved) {
            if (event.checkpointCancelled !== true) AuthoredStrikeCommon.restartObservations(population.observation);
            population.observation.interrupted = false;
            Object.keys(population.current).forEach(function(name) {
                MissionCommon.resumeSquad(population.current[name], "completedBeforeInterruption");
            });
            if (event.checkpointCancelled !== true) releaseReinforcements();
        }
    });
    ctx.on("mission.countdown.elapsed", function () {
        if (ctx.state.phase !== "fallen_cleared") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id: "restoration"});
    });
})
