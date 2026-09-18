// Encounter reports are decoded and scoped to the owned intro instance in Go.
// All five ship-room spawn groups must become active and subsequently clear.
(function (ctx) {
    ctx.on("combat.report", function (event) {
        if (ctx.state.phase === "postgame") return;
        if (!ctx.state.stats) ctx.state.stats = {kills: 0, precision: 0, deaths: 0};
        if (event.kind === "kill") {
            ctx.state.stats.kills++;
            if (event.primary === true) ctx.state.stats.primary = (ctx.state.stats.primary || 0) + 1;
            if (event.precision) ctx.state.stats.precision++;
        } else if (event.kind === "death") ctx.state.stats.deaths++;
        else return;
        ctx.emit("activity.stats", {id: "current"});
        if (event.kind === "kill" && event.xp > 0) ctx.emit("activity.xp", {id: "combat", amount: event.xp});
    });
    ctx.on("guardian.boss.started", function () {
        if (ctx.state.phase === "loading") ctx.state.phase = "dock_combat";
    });
    ctx.on("guardian.cinematic.retired", function () {
        if (ctx.state.phase !== "ship") return;
        ctx.state.phase = "postgame";
        ctx.emit("guardian.effect", {id: "ship-results"});
    });
    ctx.on("guardian.encounter.state", function (event) {
        if (ctx.state.phase !== "loading" && ctx.state.phase !== "dock_combat") return;
        if (!ctx.state.groups) ctx.state.groups = {};
        var name = String(event.index);
        if (event.state === 4) ctx.state.groups[name] = "active";
        if (event.state === 2 && ctx.state.groups[name] === "active") ctx.state.groups[name] = "cleared";
        var cleared = ctx.state.phase === "dock_combat";
        for (var i = 8; i <= 12; i++) cleared = cleared && ctx.state.groups[String(i)] === "cleared";
        if (cleared) {
            ctx.state.phase = "ship";
            ctx.emit("guardian.effect", {id: "ship-ready"});
        }
    });
})
