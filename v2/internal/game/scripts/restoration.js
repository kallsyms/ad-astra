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
        var old = ctx.state.groups[event.group];
        if (old && old.sequence >= event.sequence) return;
        ctx.state.groups[event.group] = {state: event.state, sequence: event.sequence,
            active: !ctx.state.encounterInterrupted && (event.state === 4 || !!(old && old.active)),
            // A genuinely cleared support remains earned across ordinary
            // respawn. A new live active report reopens that group instead.
            completedBeforeInterruption: !!(old && old.completedBeforeInterruption) &&
                (ctx.state.encounterInterrupted || event.state !== 4)};
        // A dead solo player's cleanup also reports active squads as clear.
        // Keep sequence observations, but do not treat teardown as victory.
        if (ctx.state.encounterInterrupted) return;
        var cleared = function (name) {
            var g = ctx.state.groups[name];
            return g && g.active && g.state === 2;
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
        if (!ctx.state.stats) ctx.state.stats = {kills: 0, precision: 0, deaths: 0};
        if (event.kind === "kill") {
            ctx.state.stats.kills++;
            if (event.primary === true) ctx.state.stats.primary = (ctx.state.stats.primary || 0) + 1;
            if (event.precision) ctx.state.stats.precision++;
        } else if (event.kind === "death") {
            ctx.state.stats.deaths++;
            if (ctx.state.phase === "dock_combat" || ctx.state.phase === "archon_combat") {
                ctx.state.encounterInterrupted = true;
                Object.keys(ctx.state.groups || {}).forEach(function (name) {
                    var group = ctx.state.groups[name];
                    group.completedBeforeInterruption = !!group.completedBeforeInterruption ||
                        (group.active && group.state === 2);
                    group.active = false;
                });
            }
        } else return;
        ctx.emit("activity.stats", {id: "current"});
        if (event.kind === "kill" && event.xp > 0) ctx.emit("activity.xp", {id: "combat", amount: event.xp});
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
            group.active = !!group.completedBeforeInterruption;
        });
    });
    ctx.on("mission.countdown.elapsed", function () {
        if (ctx.state.phase !== "fallen_cleared") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id: "restoration"});
    });
})
