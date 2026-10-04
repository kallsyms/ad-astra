// Go validates wire inputs; the script correlates the three observed pieces of
// the Ghost interaction, regardless of their order or retransmission.
(function (ctx) {
    ctx.on("activity.ready", function () {
        if (ctx.state.phase === "loading") ctx.state.phase = "crash_site";
    });
    ctx.on("interaction.evidence", function (event) {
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
            ctx.emit("objective.complete", {id: "restoration_network"});
            ctx.emit("objective.activate", {id: "restoration_warp_drive"});
        }
        ctx.state.ghost = {};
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
        if (ctx.state.phase !== "find_warp_drive" || event.sensor !== "dock_entry") return;
        ctx.state.phase = "dock_combat";
        ctx.emit("encounter.activate", {id: "restoration_dock_entry"});
    });
    ctx.on("encounter.state", function (event) {
        if (ctx.state.phase !== "dock_combat" && ctx.state.phase !== "archon_combat") return;
        if (ctx.state.phase === "dock_combat" && event.group.indexOf("dock_") !== 0 || ctx.state.phase === "archon_combat" && event.group.indexOf("archon_") !== 0) return;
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
        var cleared = function (name) {
            var current = ctx.state.groups[name];
            return current && current.active && current.state === 2;
        };
        if (ctx.state.phase === "dock_combat" && cleared("dock_5") && cleared("dock_6")) {
            ctx.state.phase = "archon_combat";
            ctx.emit("encounter.activate", {id: "restoration_archon"});
            ctx.emit("encounter.activate", {id: "restoration_archon_wave"});
            ctx.emit("objective.activate", {id: "restoration_archon"});
        }
        if (ctx.state.phase === "archon_combat" && cleared("archon_2") && cleared("archon_4") && cleared("archon_6") && cleared("archon_8")) {
            ctx.state.phase = "fallen_cleared";
            ctx.emit("objective.complete", {id: "restoration_fallen"});
            ctx.emit("activity.complete", {id: "restoration"});
        }
    });
    ctx.on("combat.report", function (event) {
        if (ctx.state.phase === "postgame") return;
        if (!MissionCommon.accountCombat(ctx.state, event, MissionCommon.storyCombat)) return;
        if (event.kind === "death") {
            if (ctx.state.phase === "dock_combat" || ctx.state.phase === "archon_combat") {
                ctx.state.encounterInterrupted = true;
                Object.keys(ctx.state.groups || {}).forEach(function (name) {
                    var group = ctx.state.groups[name];
                    // Persisted pre-shared-helper groups have no cleared field.
                    if (group.cleared === undefined) group.cleared = group.active && group.state === 2;
                    MissionCommon.interruptSquad(group, "completedBeforeInterruption");
                });
            }
        }
        MissionCommon.emitCombat(ctx, event, MissionCommon.storyCombat);
    });
    ctx.on("player.respawned", function () {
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
    });
    ctx.on("mission.countdown.elapsed", function () {
        if (ctx.state.phase !== "fallen_cleared") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id: "restoration"});
    });
})
