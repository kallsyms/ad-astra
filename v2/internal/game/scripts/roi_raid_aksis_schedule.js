var ROIRaidAksisSchedule = (function() {
    function accepted(ctx, event, domain, key) {
        if (event.epoch !== ctx.state.sceneEpoch || typeof event.source !== "string") return false;
        var observations = ctx.state.observations || {};
        var record = observations[key(domain + "/" + event.source)];
        return record && record.generation === event.generation &&
            record.sequence === event.sequence && record.at === event.atUnixMilli;
    }
    function once(value, domain, event, key) {
        if (!value.scheduleObservations) value.scheduleObservations = {};
        var id = key(domain + "/" + event.source), old = value.scheduleObservations[id];
        if (old && old.generation === event.generation && old.sequence === event.sequence &&
            old.at === event.atUnixMilli) return false;
        value.scheduleObservations[id] = {generation:event.generation,
            sequence:event.sequence, at:event.atUnixMilli};
        return true;
    }
    function clearDamage(value) {
        if (!value) return;
        delete value.damageDeadline;
        delete value.damageWindow;
    }
    function targets(ctx, event, domain, helpers) {
        var value = ctx.state.containment;
        if (ctx.state.phase !== "guard" || !value || value.round >= 3 ||
            !accepted(ctx,event,domain,helpers.key) || !once(value,domain,event,helpers.key)) return;
        var mask = 0;
        (value.targets || []).forEach(function(node) {
            if (!value.nodes[helpers.key(node)]) mask |= 1 << node;
        });
        helpers.emit("aksis-containment-targets-" + value.round + "-" + mask);
    }
    function install(ctx, helpers) {
        // Install after the main handlers. Only their accepted observation
        // ledger can produce scheduling metadata or a target projection.
        ctx.on("roi.containment.targets", function(event) {
            targets(ctx,event,"containment-targets",helpers);
        });
        ctx.on("roi.containment.node", function(event) {
            targets(ctx,event,"containment-node",helpers);
        });
        ctx.on("roi.charge.impact", function(event) {
            var value = ctx.state.aksis;
            if (ctx.state.phase !== "guard-boss" || !value || value.stage !== "charges" ||
                !accepted(ctx,event,"charge-impact",helpers.key) ||
                !once(value,"charge-impact",event,helpers.key)) return;
            value.shieldChargeObservation = {actor:event.actor, actorGeneration:event.actorGeneration,
                impacts:value.impacts, epoch:ctx.state.sceneEpoch, cycle:value.cycle,
                source:event.source, generation:event.generation, sequence:event.sequence, at:event.atUnixMilli};
        });
        ctx.on("roi.aksis.stun", function(event) {
            var value = ctx.state.aksis;
            if (ctx.state.phase !== "guard-boss" || !value || value.stage !== "damage" ||
                !accepted(ctx,event,"aksis-stun",helpers.key) ||
                !once(value,"aksis-stun",event,helpers.key)) return;
            var duration = value.stun < 3 ? ROIRaidAksisSchedulePolicy.shortDamage : ROIRaidAksisSchedulePolicy.longDamage;
            value.damageDeadline = event.atUnixMilli + duration;
            value.damageWindow = {epoch:ctx.state.sceneEpoch, cycle:value.cycle, stun:value.stun,
                source:event.source, generation:event.generation, sequence:event.sequence, at:event.atUnixMilli};
        });
        ["teleport", "density"].forEach(function(kind) {
            ctx.on("roi.aksis." + kind, function(event) {
                if (accepted(ctx,event,"aksis-" + kind,helpers.key)) clearDamage(ctx.state.aksis);
            });
        });
        ctx.on("roi.boss.damage", function(event) {
            if (ctx.state.phase === "guard-boss" && ctx.state.aksis.stage !== "damage" &&
                accepted(ctx,event,"boss-damage",helpers.key)) clearDamage(ctx.state.aksis);
        });
        ctx.on("roi.elapsed", function(event) {
            if (accepted(ctx,event,"elapsed",helpers.key) && ctx.state.aksis &&
                (ctx.state.aksis.stage !== "damage" || ctx.state.interrupted || ctx.state.completed)) {
                clearDamage(ctx.state.aksis);
            }
        });
    }
    function beginMissedStunDensity(ctx, event, helpers) {
        var value = ctx.state.aksis;
        if (ctx.state.phase !== "guard-boss" || !ctx.state.started || ctx.state.interrupted ||
            ctx.state.completed || !value || value.stage !== "teleport" ||
            !(value.stunDeadline > 0) || event.atUnixMilli < value.stunDeadline ||
            !accepted(ctx,event,"elapsed",helpers.key)) return false;
        // Missing a back use earns no stun. Pillar recovery still requires
        // actual occupancy, and the original cutoff is never extended by a
        // late scheduler wakeup or a failed projection.
        value.missedStun = {cycle:value.cycle, stun:value.stun, position:value.position, at:value.stunDeadline};
        value.expiredEmpowermentRevision = value.empowermentRevision;
        Object.keys(ctx.state.players).forEach(function(id) {
            delete ctx.state.players[id].empoweredRevision;
        });
        value.stage = "density";
        value.densityDeadline = value.stunDeadline + ROIRaidAksisSchedulePolicy.density;
        delete value.stunDeadline;
        clearDamage(value);
        helpers.emit("aksis-density");
        return true;
    }
    return {install:install, beginMissedStunDensity:beginMissedStunDensity};
})();
