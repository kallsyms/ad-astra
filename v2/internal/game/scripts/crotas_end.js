(function(ctx, policy) {
    // Reconstructed defense cadence, not a recovered retail server script.
    // The package gives seven bridge devices with three-second travel. Keep
    // the cadence here, separate from their authored bindings and AI routes.
    var bridgeStepMillis = 20000;
    var bridgeTravelMillis = 3000;
    // Lens construction/retraction cadence is reconstructed policy. Its seven
    // devices are authored; retail occupancy rules are known, exact rates are not.
    var lensSegmentMillis = 4000;
    // Original-raid guides describe roughly ten seconds of unopposed charge.
    // This is reconstructed server policy, not the unrelated five-second
    // lifetime in the generic placed-entity template.
    var lensTotemChargeMillis = 10000;
    // Bounded reconstruction until retail spawn cadence is recovered. This
    // deadline belongs to replacement enemies, not the native relic lifetime.
    var swordbearerRespawnMillis = 60000;
    // Guides establish periodic hard-mode far-totem checks, with either far
    // plate sufficient. The thirty-second cadence is reconstructed policy.
    var defenseTotemPeriodMillis = 30000;

    function lensTotems() {
        var bridge = lensBridge();
        if (!bridge.totems) bridge.totems = [{}, {}, {}, {}];
        return bridge.totems;
    }
    function updateLensTotems(at) {
        var bridge = lensBridge();
        var totems = lensTotems();
        var farProtected = totems[2].occupied || totems[3].occupied;
        if (farProtected) bridge.defenseTotemCharging = false;
        totems.forEach(function(totem, index) {
            var plate = bridge.plates[index < 2 ? "near" : "far"];
            var charging = bridge.defenseWave === undefined ?
                ctx.state.bridgeStarted && plate && plate.occupied && !totem.occupied :
                policy.hard && index >= 2 && bridge.defenseTotemCharging && !farProtected;
            if (charging && totem.deadline === undefined) {
                totem.deadline = at + lensTotemChargeMillis;
                ctx.emit("encounter.activate", {id: "bridge-totem-charge-" + index});
            } else if (!charging && totem.deadline !== undefined) {
                delete totem.deadline;
                ctx.emit("encounter.activate", {id: "bridge-totem-idle-" + index});
            }
        });
    }
    function advanceLensTotems(at) {
        var bridge = lensBridge();
        if (bridge.wipeIssued) return;
        lensTotems().some(function(totem, index) {
            if (totem.deadline === undefined || at < totem.deadline) return false;
            bridge.wipeIssued = true;
            ctx.state.checkpointRequired = true;
            bridge.direction = 0;
            ctx.emit("encounter.activate", {id: "bridge-totem-wipe-" + index});
            return true;
        });
    }

    function lensBridge() {
        if (!ctx.state.lensBridge) ctx.state.lensBridge = {
            progressMillis: 0, segments: 0, direction: 0, plates: {}, revision: 0
        };
        return ctx.state.lensBridge;
    }
    function advanceLensBridge(at) {
        var bridge = lensBridge();
        if (bridge.updatedAt !== undefined && at < bridge.updatedAt) return false;
        // A delayed callback may discover an earlier wipe deadline. Do not
        // build extra segments during time after the encounter was lost.
        var progressAt = at;
        lensTotems().forEach(function(totem) {
            if (totem.deadline !== undefined) progressAt = Math.min(progressAt, totem.deadline);
        });
        if (bridge.updatedAt !== undefined && !bridge.wipeIssued) {
            bridge.progressMillis = Math.max(0, Math.min(7 * lensSegmentMillis,
                bridge.progressMillis + bridge.direction * Math.max(0, progressAt - bridge.updatedAt)));
        }
        bridge.updatedAt = at;
        advanceLensTotems(at);
        var segments = Math.floor(bridge.progressMillis / lensSegmentMillis);
        while (bridge.segments < segments) {
            ctx.emit("encounter.activate", {id: "bridge-raise-" + bridge.segments});
            bridge.segments++;
        }
        while (bridge.segments > segments) {
            bridge.segments--;
            ctx.emit("encounter.activate", {id: "bridge-lower-" + bridge.segments});
        }
        return true;
    }
    function scheduleLensBridge() {
        var bridge = lensBridge();
        delete bridge.deadline;
        if (bridge.wipeIssued) {
            bridge.revision++;
            return;
        }
        if (bridge.direction > 0 && bridge.progressMillis < 7 * lensSegmentMillis) {
            bridge.deadline = bridge.updatedAt + (bridge.segments + 1) * lensSegmentMillis - bridge.progressMillis;
        } else if (bridge.direction < 0 && bridge.progressMillis > 0) {
            // Removing a segment immediately at an exact boundary would give
            // a zero-delay timer loop. Keep the just-built segment until the
            // next millisecond of actual retraction, then retain partial work.
            bridge.deadline = bridge.updatedAt + bridge.progressMillis - bridge.segments * lensSegmentMillis + 1;
        }
        lensTotems().forEach(function(totem) {
            if (totem.deadline !== undefined &&
                (bridge.deadline === undefined || totem.deadline < bridge.deadline)) {
                bridge.deadline = totem.deadline;
            }
        });
        if (bridge.swordbearerDeadline !== undefined &&
            (bridge.deadline === undefined || bridge.swordbearerDeadline < bridge.deadline)) {
            bridge.deadline = bridge.swordbearerDeadline;
        }
        if (bridge.defenseTotemAt !== undefined &&
            (bridge.deadline === undefined || bridge.defenseTotemAt < bridge.deadline)) {
            bridge.deadline = bridge.defenseTotemAt;
        }
        bridge.revision++;
    }

    function abyssFinale() {
        // Older instances predate the exit-defense state.
        if (!ctx.state.abyssFinale) ctx.state.abyssFinale = {stage: -1};
        return ctx.state.abyssFinale;
    }
    function clearedPopulation(squad, event) {
        return MissionCommon.observeQuotaClear(squad, event);
    }
    function buildEntrance() {
        if (!ctx.state.started || !ctx.state.entranceActivated || ctx.state.entranceBuildPublished) return;
        ctx.state.entranceBuildPublished = true;
        ctx.emit("encounter.activate", {id: "hellmouth-bridge"});
    }
    ctx.on("activity.created", function() {
        ctx.state.phase = "hellmouth-descent";
        ctx.state.scene = "hellmouth-descent";
        ctx.state.sceneEpoch = 1;
        ctx.state.observationEpoch = 0;
        ctx.state.interrupted = false;
        ctx.state.checkpointRequired = false;
        ctx.state.started = false;
        ctx.state.entranceActivated = false;
        ctx.state.entranceBuildPublished = false;
        ctx.state.abyssStarted = false;
        ctx.state.abyssRegion = "lower";
        ctx.state.abyssSquads = [{}, {}, {}, {}];
        ctx.state.abyssFinale = {stage: -1};
        ctx.state.bridgeStarted = false;
        ctx.state.lensBridge = {progressMillis: 0, segments: 0, direction: 0, plates: {}, revision: 0};
        ctx.state.stats = {kills: 0, primary: 0, precision: 0, deaths: 0};
    });
    ctx.on("raid.observation.restarted", function(event) {
        if (!Number.isSafeInteger(event.atUnixMilli) || event.atUnixMilli <= 0) return;
        ctx.state.observationEpoch = (ctx.state.observationEpoch || 0) + 1;
        // Reconstructed sensors start empty. Neither their initial empty
        // reports nor the retired manager's population may earn a defeat.
        ctx.state.abyssSquads = [{}, {}, {}, {}];
        var finale = abyssFinale();
        if (finale.squads) finale.squads = {thrall: {}, knights: {}};
        if (ctx.state.hall) ctx.state.hall.shriekers = ctx.state.hall.shriekers.map(function(squad) {
            return {defeated: !!squad.defeated};
        });
        var bridge = lensBridge();
        bridge.swordbearer = {};
        bridge.gatekeeper = {};
        if (bridge.gatekeepers) bridge.gatekeepers.forEach(function(squad) { squad.observation = {}; });
        if (bridge.defenseSquads) Object.keys(bridge.defenseSquads).forEach(function(index) {
            bridge.defenseSquads[index].observation = {};
        });
        delete bridge.crossing;
        bridge.plates = {};
        lensTotems().forEach(function(totem, index) {
            if (!bridge.wipeIssued && totem.deadline !== undefined)
                ctx.emit("encounter.activate", {id: "bridge-totem-idle-" + index});
        });
        bridge.totems = [{}, {}, {}, {}];
        // Empty is the new manager's occupancy baseline; it may send no
        // monitor report until a player enters. Retain earned progress but
        // retract an unheld bridge rather than suspending it indefinitely.
        bridge.direction = bridge.defenseWave === undefined && bridge.progressMillis > 0 ? -1 : 0;
        bridge.updatedAt = event.atUnixMilli;
        scheduleLensBridge();
    });
    ctx.on("combat.report", function(event) {
        // Reuse the encounter statistics policy. Per-kill raid XP has not
        // been recovered; no story mission's award table is substituted.
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat)) {
            if (event.kind === "death" && event.solo === true &&
                (["abyss", "bridge", "hall", "council", "finale"].indexOf(ctx.state.phase) >= 0)) {
                ctx.state.interrupted = true;
            }
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        }
    });
    ctx.on("player.respawned", function(event) {
        if (!ctx.state.checkpointRequired && event.scene === ctx.state.scene && event.epoch === ctx.state.sceneEpoch) {
            ctx.state.interrupted = false;
        }
    });
    ctx.on("raid.checkpoint.retry", function(event) {
        if (ctx.state.phase === "hall" && ctx.state.interrupted && event.scene === "hall" &&
            Number.isSafeInteger(event.epoch) && event.epoch === ctx.state.sceneEpoch + 1) {
            ctx.state.sceneEpoch = event.epoch;
            ctx.state.interrupted = false;
            ctx.state.checkpointRequired = false;
            // Hall and Bridge share Current32. Checkpoint reconstruction
            // resets their native devices even though the completed Bridge
            // remains earned in script state. Republish the whole passage;
            // the retained segment count cannot tell us what survived reload.
            ctx.emit("encounter.activate", {id: "bridge-passage-open"});
            prepareHall();
            ctx.emit("objective.activate", {id: "hall"});
            return;
        }
        if (ctx.state.phase === "bridge" && ctx.state.interrupted && event.scene === "bridge" &&
            Number.isSafeInteger(event.epoch) && event.epoch === ctx.state.sceneEpoch + 1) {
            ctx.state.sceneEpoch = event.epoch;
            ctx.state.interrupted = false;
            ctx.state.checkpointRequired = false;
            ctx.state.bridgeStarted = false;
            ctx.state.lensBridge = {progressMillis: 0, segments: 0, direction: 0, plates: {}, revision: 0};
            ctx.emit("objective.activate", {id: "bridge"});
            return;
        }
        if (ctx.state.phase !== "abyss" || !ctx.state.interrupted || event.scene !== "abyss" ||
            !Number.isSafeInteger(event.epoch) || event.epoch !== ctx.state.sceneEpoch + 1) return;
        ctx.state.sceneEpoch = event.epoch;
        ctx.state.interrupted = false;
        ctx.state.abyssRegion = "lower";
        ctx.state.abyssSquads = [{}, {}, {}, {}];
        ctx.state.abyssFinale = {stage: -1};
        ctx.state.abyssStarted = true;
        ctx.emit("objective.activate", {id: "abyss"});
        ctx.state.abyssSquads.forEach(function(squad, index) {
            ctx.emit("encounter.activate", {id: "abyss-thrall-" + index});
        });
    });
    ctx.on("activity.checkpoint.admitted", function(event) {
        if (ctx.state.started || ctx.state.checkpointAdmitted) return;
        if (event.phase && ["hellmouth-descent", "abyss", "bridge", "hall", "council", "finale"].indexOf(event.phase) < 0) return;
        ctx.state.checkpointAdmitted = true;
        if (event.phase) ctx.state.phase = ctx.state.scene = event.phase;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.started) return;
        ctx.state.started = true;
        ctx.emit("objective.activate", {id: ctx.state.phase});
        if (ctx.state.phase === "hellmouth-descent") buildEntrance();
        if (ctx.state.phase === "abyss") {
            ctx.state.abyssStarted = true;
            ctx.state.abyssSquads.forEach(function(squad, index) {
                ctx.emit("encounter.activate", {id: "abyss-thrall-" + index});
            });
        }
        if (["hall", "council", "finale"].indexOf(ctx.state.phase) >= 0) {
            ctx.emit("encounter.activate", {id: "bridge-passage-open"});
        }
        if (ctx.state.phase === "hall") prepareHall();
        if (["council", "finale"].indexOf(ctx.state.phase) >= 0) {
            ctx.emit("encounter.activate", {id: "hall-barrier-open-0"});
            ctx.emit("encounter.activate", {id: "hall-barrier-open-1"});
            ctx.emit("encounter.activate", {id: "hall-chest-close"});
        }
    });
    ctx.on("raid.entrance.activated", function() {
        if (ctx.state.phase !== "hellmouth-descent" || ctx.state.entranceActivated) return;
        ctx.state.entranceActivated = true;
        buildEntrance();
    });
    ctx.on("raid.entrance.descended", function() {
        if (ctx.state.phase !== "hellmouth-descent" || !ctx.state.entranceActivated) return;
        ctx.state.phase = "abyss";
        ctx.state.scene = "abyss";
        ctx.state.sceneEpoch++;
        ctx.emit("objective.complete", {id: "hellmouth-descent"});
        ctx.emit("objective.activate", {id: "abyss"});
    });
    ctx.on("raid.abyss.entered", function() {
        if (ctx.state.phase !== "abyss" || ctx.state.interrupted || ctx.state.abyssStarted) return;
        ctx.state.abyssStarted = true;
        ctx.state.abyssSquads.forEach(function(squad, index) {
            ctx.emit("encounter.activate", {id: "abyss-thrall-" + index});
        });
    });
    ctx.on("raid.abyss.region", function(event) {
        if (ctx.state.phase !== "abyss" || ctx.state.interrupted || !ctx.state.abyssStarted || abyssFinale().stage >= 0) return;
        var regions = ["lower", "middle", "upper"];
        var next = regions.indexOf(event.region);
        if (next <= regions.indexOf(ctx.state.abyssRegion)) return;
        // Roaming pressure follows forward maze progress. Repeated contacts
        // and a trailing player's lower-region contact must not reset it.
        if (ctx.state.abyssRegion === "lower") {
            ctx.emit("encounter.activate", {id: "abyss-maze-knights"});
        }
        ctx.state.abyssRegion = event.region;
        ctx.emit("encounter.activate", {id: "abyss-grid-" + event.region});
    });
    ctx.on("raid.abyss.squad", function(event) {
        if (ctx.state.phase !== "abyss" || ctx.state.interrupted || !ctx.state.abyssStarted || abyssFinale().stage >= 0 ||
            !Number.isInteger(event.group) || event.group < 0 || event.group >= 4) return;
        var squad = ctx.state.abyssSquads[event.group];
        if (!clearedPopulation(squad, event)) return;
        ctx.emit("encounter.activate", {id: "abyss-thrall-" + event.group});
    });
    ctx.on("raid.abyss.plate", function(event) {
        var finale = abyssFinale();
        if (ctx.state.phase !== "abyss" || ctx.state.interrupted || !ctx.state.abyssStarted || finale.stage >= 0 ||
            !Number.isSafeInteger(event.atUnixMilli) || event.atUnixMilli <= 0) return;
        finale.startedAt = event.atUnixMilli;
        finale.stage = 0;
        finale.squads = {thrall: {}, knights: {}};
        finale.deadline = finale.startedAt + bridgeStepMillis;
        ctx.emit("encounter.activate", {id: "abyss-defense"});
        ctx.emit("encounter.activate", {id: "abyss-bridge-segment-0"});
    });
    ctx.on("raid.abyss.defense-squad", function(event) {
        var finale = abyssFinale();
        if (ctx.state.phase !== "abyss" || ctx.state.interrupted || finale.stage < 0 || finale.stage >= 7 ||
            (event.group !== "thrall" && event.group !== "knights")) return;
        if (!clearedPopulation(finale.squads[event.group], event)) return;
        ctx.emit("encounter.activate", {id: "abyss-defense-" + event.group});
    });
    ctx.on("raid.abyss.elapsed", function(event) {
        var finale = abyssFinale();
        if (ctx.state.phase !== "abyss" || ctx.state.interrupted || finale.stage < 0 || finale.stage >= 7 ||
            event.epoch !== ctx.state.sceneEpoch || event.stage !== finale.stage || !Number.isSafeInteger(event.atUnixMilli) ||
            event.atUnixMilli < finale.deadline) return;
        finale.stage++;
        if (finale.stage === 7) {
            delete finale.deadline;
            ctx.emit("encounter.activate", {id: "abyss-path-clear"});
            return;
        }
        ctx.emit("encounter.activate", {id: "abyss-bridge-segment-" + finale.stage});
        if (finale.stage === 3) ctx.emit("encounter.activate", {id: "abyss-ogres"});
        // Do not let a delayed callback move the defense's original deadline.
        // The last device still needs its native animation to finish after
        // publication, so its travel interval starts at this callback.
        finale.deadline = finale.stage === 6 ? event.atUnixMilli + bridgeTravelMillis :
            finale.startedAt + (finale.stage + 1) * bridgeStepMillis;
    });
    ctx.on("raid.abyss.exited", function() {
        if (ctx.state.phase !== "abyss" || ctx.state.interrupted || abyssFinale().stage !== 7) return;
        ctx.state.phase = "bridge";
        ctx.state.scene = "bridge";
        ctx.state.sceneEpoch++;
        ctx.emit("objective.complete", {id: "abyss"});
        ctx.emit("objective.activate", {id: "bridge"});
        ctx.emit("encounter.activate", {id: "bridge-travel"});
    });
    ctx.on("raid.bridge.plate", function(event) {
        if (ctx.state.phase !== "bridge" || ctx.state.interrupted || event.epoch !== ctx.state.sceneEpoch ||
            (event.side !== "near" && event.side !== "far") || typeof event.occupied !== "boolean" ||
            !Number.isInteger(event.sequence) || event.sequence <= 0 || event.sequence > 4294967295 ||
            !Number.isSafeInteger(event.atUnixMilli) || event.atUnixMilli <= 0) return;
        var bridge = lensBridge();
        if (bridge.wipeIssued || !MissionCommon.newerSequence(bridge.plates[event.side], event.sequence) ||
            !advanceLensBridge(event.atUnixMilli)) return;
        if (bridge.wipeIssued) {
            scheduleLensBridge();
            return;
        }
        bridge.plates[event.side] = {sequence: event.sequence, occupied: event.occupied};
        if (!ctx.state.bridgeStarted && event.side === "near" && event.occupied) {
            ctx.state.bridgeStarted = true;
            ctx.emit("encounter.activate", {id: "bridge-opening"});
        }
        bridge.direction = bridge.defenseWave !== undefined ? 0 : ctx.state.bridgeStarted &&
            ((bridge.plates.near && bridge.plates.near.occupied) ||
             (bridge.plates.far && bridge.plates.far.occupied)) ? 1 : -1;
        updateLensTotems(event.atUnixMilli);
        scheduleLensBridge();
    });
    ctx.on("raid.bridge.totem", function(event) {
        if (ctx.state.phase !== "bridge" || ctx.state.interrupted || event.epoch !== ctx.state.sceneEpoch ||
            !Number.isInteger(event.index) || event.index < 0 || event.index >= 4 ||
            typeof event.occupied !== "boolean" || !Number.isInteger(event.sequence) ||
            event.sequence <= 0 || event.sequence > 4294967295 ||
            !Number.isSafeInteger(event.atUnixMilli) || event.atUnixMilli <= 0) return;
        var bridge = lensBridge(), totem = lensTotems()[event.index];
        if (bridge.wipeIssued || !MissionCommon.newerSequence(totem, event.sequence) ||
            !advanceLensBridge(event.atUnixMilli)) return;
        if (bridge.wipeIssued) {
            scheduleLensBridge();
            return;
        }
        totem.sequence = event.sequence;
        totem.occupied = event.occupied;
        updateLensTotems(event.atUnixMilli);
        scheduleLensBridge();
    });
    ctx.on("raid.bridge.elapsed", function(event) {
        var bridge = lensBridge();
        if (ctx.state.phase !== "bridge" || ctx.state.interrupted || event.epoch !== ctx.state.sceneEpoch ||
            event.revision !== bridge.revision || bridge.deadline === undefined ||
            !Number.isSafeInteger(event.atUnixMilli) || event.atUnixMilli < bridge.deadline) return;
        if (!advanceLensBridge(event.atUnixMilli)) return;
        if (!bridge.wipeIssued && bridge.defenseTotemAt !== undefined && event.atUnixMilli >= bridge.defenseTotemAt) {
            bridge.defenseTotemAt = event.atUnixMilli + defenseTotemPeriodMillis;
            bridge.defenseTotemCharging = true;
            updateLensTotems(event.atUnixMilli);
        }
        if (!bridge.wipeIssued && bridge.defenseWave === undefined &&
            bridge.swordbearerDeadline !== undefined && event.atUnixMilli >= bridge.swordbearerDeadline) {
            delete bridge.swordbearerDeadline;
            bridge.swordbearerDefeated = false;
            // Keep the sequence watermark. A late empty report from the old
            // population must not count as another death before a new witness.
            ctx.emit("encounter.activate", {id: "bridge-swordbearer"});
        }
        scheduleLensBridge();
    });
    function defeatedLensSquad(event, name) {
        if (ctx.state.phase !== "bridge" || ctx.state.interrupted || !ctx.state.bridgeStarted ||
            event.epoch !== ctx.state.sceneEpoch) return false;
        var bridge = lensBridge();
        if (bridge.wipeIssued || bridge[name + "Defeated"]) return false;
        if (!bridge[name]) bridge[name] = {};
        if (!clearedPopulation(bridge[name], event)) return false;
        bridge[name + "Defeated"] = true;
        return true;
    }
    function gatekeepers() {
        var bridge = lensBridge();
        if (!bridge.gatekeepers) bridge.gatekeepers = [
            {spawned: !!bridge.swordbearerDefeated, defeated: !!bridge.gatekeeperDefeated,
                observation: bridge.gatekeeper || {}}, {}, {}
        ];
        return bridge.gatekeepers;
    }
    ctx.on("raid.bridge.swordbearer", function(event) {
        var bridge = lensBridge();
        if (bridge.defenseWave !== undefined) return;
        var groups = gatekeepers();
        if (!defeatedLensSquad(event, "swordbearer")) return;
        var slot = groups.findIndex(function(squad) { return !squad.spawned || squad.defeated; });
        if (slot >= 0) {
            var first = !bridge.swordCycles;
            groups[slot].spawned = true;
            groups[slot].defeated = false;
            groups[slot].observation = groups[slot].observation || {};
            bridge.swordCycles = (bridge.swordCycles || 0) + 1;
            ctx.emit("encounter.activate", {id: first ? "bridge-gatekeeper" : "bridge-gatekeeper-" + slot});
            if (!first) ctx.emit("encounter.activate", {id: "bridge-swordbearer-cleared"});
        } else {
            // Keep the authored three concurrent Gatekeeper groups bounded.
            // Replacement swords remain available even if earlier ones expire.
            ctx.emit("encounter.activate", {id: "bridge-swordbearer-cleared"});
        }
        var at = Number.isSafeInteger(event.atUnixMilli) && event.atUnixMilli > 0 ?
            event.atUnixMilli : bridge.updatedAt;
        bridge.swordbearerDeadline = at + swordbearerRespawnMillis;
        scheduleLensBridge();
    });
    ctx.on("raid.bridge.gatekeeper", function(event) {
        var bridge = lensBridge();
        var index = event.group == null ? 0 : event.group;
        if (ctx.state.phase !== "bridge" || ctx.state.interrupted || bridge.wipeIssued ||
            event.epoch !== ctx.state.sceneEpoch || !Number.isInteger(index) || index < 0 || index >= 3) return;
        var squad = gatekeepers()[index];
        if (!squad.spawned || squad.defeated) return;
        if (!squad.observation) squad.observation = {};
        if (!clearedPopulation(squad.observation, event)) return;
        squad.defeated = true;
        if (index === 0) bridge.gatekeeperDefeated = true;
        ctx.emit("encounter.activate", {id: index === 0 ? "bridge-gatekeeper-cleared" : "bridge-gatekeeper-cleared-" + index});
    });

    var defenseWaves = [
        [{index:31, name:"sq_far_left_aco[0]"}, {index:33, name:"sq_far_left_thrall[0]"},
         {index:35, name:"sq_far_left_knight[0]"}, {index:38, name:"sq_far_right_aco[0]"},
         {index:40, name:"sq_far_right_thrall[0]"}, {index:42, name:"sq_far_right_knight[0]"}],
        [{index:37, name:"sq_far_left_wizard"}, {index:44, name:"sq_far_right_wizard"}],
        [{index:51, name:"sq_boss_left"}, {index:53, name:"sq_boss_right"}]
    ];
    function startBridgeDefense(wave) {
        var bridge = lensBridge();
        bridge.defenseWave = wave;
        bridge.defenseSquads = {};
        defenseWaves[wave].forEach(function(group) {
            bridge.defenseSquads[group.index] = {name: group.name, observation: {}};
        });
        ctx.emit("encounter.activate", {id: "bridge-defense-" + wave});
    }
    ctx.on("raid.bridge.crossing", function(event) {
        var bridge = lensBridge();
        if (ctx.state.phase !== "bridge" || !ctx.state.bridgeStarted || ctx.state.interrupted || bridge.wipeIssued ||
            bridge.defenseWave !== undefined || event.epoch !== ctx.state.sceneEpoch ||
            !Number.isInteger(event.sequence) || event.sequence <= 0 || event.sequence > 4294967295 ||
            !Number.isInteger(event.count) || event.count < 0 || event.count > 16 || typeof event.all !== "boolean" ||
            !Number.isSafeInteger(event.atUnixMilli) || event.atUnixMilli <= 0 ||
            !MissionCommon.newerSequence(bridge.crossing, event.sequence)) return;
        if (!advanceLensBridge(event.atUnixMilli) || bridge.wipeIssued) return;
        bridge.crossing = {sequence: event.sequence};
        // Native AllMatched is true for an empty selection. Require actual
        // participants and preserve the native scoped participant predicate.
        if (!event.all || event.count === 0) { scheduleLensBridge(); return; }
        bridge.direction = 0;
        delete bridge.swordbearerDeadline;
        startBridgeDefense(0);
        if (policy.hard) bridge.defenseTotemAt = event.atUnixMilli + defenseTotemPeriodMillis;
        updateLensTotems(event.atUnixMilli);
        scheduleLensBridge();
    });
    ctx.on("raid.bridge.squad", function(event) {
        var bridge = lensBridge();
        if (ctx.state.phase !== "bridge" || ctx.state.interrupted || bridge.wipeIssued ||
            event.epoch !== ctx.state.sceneEpoch || !bridge.defenseSquads) return;
        var squad = bridge.defenseSquads[event.index];
        if (!squad || squad.defeated || !clearedPopulation(squad.observation, event)) return;
        squad.defeated = true;
        ctx.emit("encounter.activate", {id: "bridge-cleared-" + event.index});
        if (!Object.keys(bridge.defenseSquads).every(function(index) { return bridge.defenseSquads[index].defeated; })) return;
        if (bridge.defenseWave < defenseWaves.length - 1) {
            startBridgeDefense(bridge.defenseWave + 1);
            return;
        }
        // Both Ogre deaths complete the encounter. Restore a permanent bridge
        // for players still returning from a revive, then advance the objective.
        bridge.segments = 7;
        ctx.emit("encounter.activate", {id: "bridge-passage-open"});
        bridge.progressMillis = 7 * lensSegmentMillis;
        bridge.completed = true;
        delete bridge.defenseTotemAt;
        delete bridge.deadline;
        bridge.defenseTotemCharging = false;
        updateLensTotems(bridge.updatedAt);
        ctx.state.phase = "hall";
        ctx.state.scene = "hall";
        ctx.state.sceneEpoch++;
        ctx.emit("objective.complete", {id: "bridge"});
        ctx.emit("objective.activate", {id: "hall"});
        prepareHall();
    });
    function prepareHall() {
        ctx.state.hall = {started: false, shriekers: [{}, {}], chestSaved: false};
        ctx.emit("encounter.activate", {id: "hall-prepare"});
        ctx.emit("encounter.activate", {id: "hall-barrier-close-0"});
        ctx.emit("encounter.activate", {id: "hall-barrier-close-1"});
        ctx.emit("encounter.activate", {id: "hall-chest-open"});
    }
    function hallInput(event) {
        return ctx.state.phase === "hall" && !ctx.state.interrupted &&
            event.epoch === ctx.state.sceneEpoch && ctx.state.hall &&
            Number.isSafeInteger(event.atUnixMilli) && event.atUnixMilli > 0;
    }
    function expireHallChest(at) {
        var hall = ctx.state.hall;
        if (hall.deadline !== undefined && at >= hall.deadline) {
            delete hall.deadline;
            hall.chestExpired = true;
            ctx.emit("encounter.activate", {id: "hall-chest-close"});
        }
    }
    ctx.on("raid.hall.start", function(event) {
        if (!hallInput(event) || ctx.state.hall.started) return;
        ctx.state.hall.started = true;
        // Original raid access window. This is independent of progression.
        ctx.state.hall.deadline = event.atUnixMilli + 60000;
        ctx.emit("encounter.activate", {id: "hall-opening"});
    });
    ctx.on("raid.hall.shrieker", function(event) {
        if (!hallInput(event) || !ctx.state.hall.started || !Number.isInteger(event.side) || event.side < 0 || event.side > 1) return;
        var squad = ctx.state.hall.shriekers[event.side];
        if (squad.defeated || !clearedPopulation(squad, event)) return;
        squad.defeated = true;
        ctx.emit("encounter.activate", {id: "hall-shrieker-cleared-" + event.side});
        ctx.emit("encounter.activate", {id: "hall-barrier-open-" + event.side});
    });
    ctx.on("raid.hall.chest", function(event) {
        if (!hallInput(event) || !ctx.state.hall.started) return;
        expireHallChest(event.atUnixMilli);
        if (ctx.state.hall.chestExpired || ctx.state.hall.chestSaved) return;
        ctx.state.hall.chestSaved = true;
        delete ctx.state.hall.deadline;
        ctx.emit("encounter.activate", {id: "hall-chest-open"});
    });
    ctx.on("raid.hall.elapsed", function(event) {
        if (!hallInput(event) || event.deadline !== ctx.state.hall.deadline) return;
        expireHallChest(event.atUnixMilli);
    });
    ctx.on("raid.hall.exit", function(event) {
        if (!hallInput(event) || !ctx.state.hall.started ||
            !ctx.state.hall.shriekers.every(function(squad) { return squad.defeated; })) return;
        expireHallChest(event.atUnixMilli);
        delete ctx.state.hall.deadline;
        ctx.emit("encounter.activate", {id: ctx.state.hall.chestSaved ? "hall-chest-open" : "hall-chest-close"});
        ctx.state.phase = "council";
        ctx.state.scene = "council";
        ctx.state.sceneEpoch++;
        ctx.emit("objective.complete", {id: "hall"});
        ctx.emit("objective.activate", {id: "council"});
    });

    return {clearedPopulation: clearedPopulation};
})
