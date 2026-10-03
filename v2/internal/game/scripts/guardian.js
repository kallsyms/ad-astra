// Encounter reports are decoded and scoped to the owned intro instance in Go.
// All five ship-room spawn groups must become active and subsequently clear.
(function (ctx) {
    function group(index) {
        if (!ctx.state.groups) ctx.state.groups = {};
        var name = String(index);
        var value = ctx.state.groups[name];
        // Preserve missions persisted before groups retained lifecycle state.
        if (!value || typeof value === "string") {
            value = {active:value === "active" || value === "cleared",
                cleared:value === "cleared",
                state:value === "cleared" ? 2 : value === "active" ? 4 : 0};
            ctx.state.groups[name] = value;
        }
        return value;
    }
    ctx.on("combat.report", function (event) {
        if (ctx.state.phase === "postgame") return;
        if (!MissionCommon.accountCombat(ctx.state, event, MissionCommon.storyCombat)) return;
        if (event.kind === "death" &&
            (ctx.state.phase === "loading" || ctx.state.phase === "dock_combat")) {
            ctx.state.encounterInterrupted = true;
            for (var i = 8; i <= 12; i++) {
                MissionCommon.interruptSquad(group(i), "completedBeforeInterruption");
            }
        }
        MissionCommon.emitCombat(ctx, event, MissionCommon.storyCombat);
    });
    // Resume observation only; this does not implement a checkpoint rollback
    // or respawn enemies. Unfinished groups need a fresh active witness.
    ctx.on("player.respawned", function () {
        if (!ctx.state.encounterInterrupted) return;
        ctx.state.encounterInterrupted = false;
        for (var i = 8; i <= 12; i++) {
            MissionCommon.resumeSquad(group(i), "completedBeforeInterruption");
        }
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
        var squad = group(event.index);
        squad.state = event.state;
        // Native death cleanup also reports active groups as state2. Retain
        // observations without earning new clears until owned respawn.
        if (ctx.state.encounterInterrupted) return;
        MissionCommon.observeSimpleClear(squad, event, "completedBeforeInterruption");
        var cleared = ctx.state.phase === "dock_combat";
        for (var i = 8; i <= 12; i++) cleared = cleared && group(i).cleared;
        if (cleared) {
            ctx.state.phase = "ship";
            ctx.emit("guardian.effect", {id: "ship-ready"});
        }
    });
})
