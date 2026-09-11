// Go validates wire inputs; the script correlates the three observed pieces of
// the Ghost interaction, regardless of their order or retransmission.
(function (ctx) {
    ctx.on("activity.ready", function () {
        if (ctx.state.phase === "loading") ctx.state.phase = "crash_site";
    });
    ctx.on("interaction.evidence", function (event) {
        if (ctx.state.phase !== "crash_site") return;
        if (!ctx.state.ghost) ctx.state.ghost = {};
        if (event.incident) ctx.state.ghost[event.incident] = true;
        if (event.sensor) ctx.state.ghost.sensed = true;
        if (!ctx.state.ghost[2934] || !ctx.state.ghost[2805] || !ctx.state.ghost.sensed) return;
        ctx.state.phase = "access_cosmodrome_network";
        ctx.state.crashSiteInteracted = true;
        ctx.emit("objective.complete", {id: "crash_site"});
        ctx.emit("objective.activate", {id: "access_cosmodrome_network"});
    });
})
