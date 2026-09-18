// Combat reports are validated and scoped to the selected character in Go.
// Counts belong to this launch; retransmission deduplication and the outbox
// commit are handled by the shared activity runtime.
(function (ctx) {
    ctx.on("activity.ready", function () {
        if (ctx.state.phase === "loading") {
            ctx.state.phase = "reach_skywatch";
            ctx.emit("objective.activate", {id: "dark_reach_skywatch"});
        }
    });
    ctx.on("combat.report", function (event) {
        // Results are a snapshot. Late world/death reports after the results
        // transition must not change the completed mission totals.
        if (ctx.state.phase === "postgame") return;
        if (!ctx.state.stats) ctx.state.stats = {kills: 0, precision: 0, deaths: 0};
        var stats = ctx.state.stats;
        if (event.kind === "kill") {
            stats.kills++;
            if (event.primary === true) stats.primary = (stats.primary || 0) + 1;
            if (event.precision) stats.precision++;
        } else if (event.kind === "death") {
            stats.deaths++;
        } else return;
        ctx.emit("activity.stats", {id: "current"});
        if (event.kind === "kill" && event.xp > 0) ctx.emit("activity.xp", {id: "combat", amount: event.xp});
        if (ctx.state.phase === "combat" && event.kind === "kill" && event.encounter === "dark_wizard") {
            ctx.state.phase = "hive_cleared";
            ctx.emit("objective.complete", {id: "dark_hive"});
            ctx.emit("activity.complete", {id: "dark_within"});
        }
    });
    ctx.on("mission.countdown.elapsed", function () {
        if (ctx.state.phase !== "hive_cleared") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id: "dark_within"});
    });
    ctx.on("sensor.signal", function (event) {
        // Interior trigger signals have their own encounter responses. They do
        // not count as kills or automatically finish the objective.
        if ((ctx.state.phase === "enter_hive" || ctx.state.phase === "combat") && /^41d61614:29:(4[7-9]|5[0-5])$/.test(event.sensor)) {
            ctx.emit("encounter.activate", {id: "dark_lunar_" + event.sensor.split(":")[2]});
        }
        if (ctx.state.phase === "reach_skywatch" && event.sensor === "ff4a0c1a:29:13") {
            ctx.state.phase = "deploy_ghost";
            ctx.emit("objective.activate", {id: "dark_deploy_ghost"});
        }
        if (ctx.state.phase === "enter_hive" && event.sensor === "ff4a0c1a:29:14") {
            ctx.state.phase = "combat";
            ctx.emit("objective.activate", {id: "dark_clear_hive"});
        }
    });
    ctx.on("interaction.evidence", function (event) {
        if (ctx.state.phase !== "deploy_ghost") return;
        if (!ctx.state.ghost) ctx.state.ghost = {};
        if (event.incident) ctx.state.ghost[event.incident] = true;
        if (event.sensor) ctx.state.ghost.sensed = true;
        if (!ctx.state.ghost[2934] || !ctx.state.ghost[2805] || !ctx.state.ghost.sensed) return;
        ctx.state.phase = "enter_hive";
        ctx.emit("objective.activate", {id: "dark_enter_hive"});
    });
})
