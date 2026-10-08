(function(ctx) {
    ctx.on("raid.chests.prepare", function(event) {
        if (ctx.state.phase !== "abyss" || ctx.state.interrupted || event.epoch !== ctx.state.sceneEpoch ||
            !Number.isInteger(event.candidate) || event.candidate < 0 || event.candidate >= 7) return;
        if (!ctx.state.abyssChest || ctx.state.abyssChest.epoch !== event.epoch) {
            ctx.state.abyssChest = {epoch: event.epoch, candidate: event.candidate};
        }
        // Reconnection reconstructs the same placement. A checkpoint retry
        // advances the scene epoch and chooses a fresh authored candidate.
        ctx.emit("encounter.activate", {id: "abyss-chest-" + ctx.state.abyssChest.candidate});
    });
    ctx.on("raid.chest.collected", function(event) {
        if (ctx.state.interrupted || event.epoch !== ctx.state.sceneEpoch) return;
        if (event.chest === "abyss-chest") {
            if (ctx.state.phase !== "abyss" || !ctx.state.abyssChest ||
                ctx.state.abyssChest.epoch !== event.epoch ||
                event.candidate !== ctx.state.abyssChest.candidate) return;
        } else if (event.chest === "hall-chest") {
            if (["hall", "council", "finale"].indexOf(ctx.state.phase) < 0) return;
        } else {
            return;
        }
        if (!ctx.state.chestClaims) ctx.state.chestClaims = {};
        if (ctx.state.chestClaims[event.chest]) return;
        ctx.state.chestClaims[event.chest] = true;
        // Only the adapter's owned, authored collectible-use report reaches
        // this event. Door triggers and occupancy never dispatch it.
        ctx.emit("objective.complete", {id: event.chest});
    });
})
