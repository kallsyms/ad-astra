(function(ctx) {
    // Original normal mode only. Package identities live in the BAP contract;
    // the adapter must establish native ownership, generation and event class.
    // The 15s voltage and 30s cannon lockout are guide-derived policy. The
    // bounded 10s final-stand deadline is reconstruction pending a recovered
    // retail timer. Health thresholds (15% retreat,5% final stand) belong to
    // server policy, never to invented client phase-completion reports. Repair,
    // monitor, damage and carry deadlines come from separately qualified native
    // producers; inconsistent guide timings are not invented here.
    var phases = ["foundry", "nest", "nest-boss", "nest-exit", "horizon-cinematic",
        "horizon", "horizon-trench", "guard-caves", "guard", "guard-boss"];

    function identity(value) {
        return typeof value === "string" && /^[A-Za-z0-9:_./-]{1,96}$/.test(value);
    }
    function positive(value) { return Number.isSafeInteger(value) && value > 0; }
    function index(value, limit) { return Number.isInteger(value) && value >= 0 && value < limit; }
    function key(value) { return "id:" + value; }
    function current(event) {
        return ctx.state.started && !ctx.state.interrupted && !ctx.state.completed &&
            event.epoch === ctx.state.sceneEpoch && positive(event.atUnixMilli);
    }
    function fresh(event, domain) {
        if (!current(event) || !identity(event.source) || !positive(event.generation) || !positive(event.sequence)) return false;
        var name = key(domain + "/" + event.source);
        var previous = ctx.state.observations[name];
        if (previous && (event.generation < previous.generation ||
            event.generation === previous.generation && event.sequence <= previous.sequence ||
            event.atUnixMilli < previous.at)) return false;
        ctx.state.observations[name] = {generation:event.generation, sequence:event.sequence, at:event.atUnixMilli};
        return true;
    }
    function player(event) {
        var value = identity(event.player) && ctx.state.players[key(event.player)];
        return value && value.connected && value.alive && value.life === event.playerLife ? value : null;
    }
    function actor(event, kind) {
        var value = identity(event.actor) && ctx.state.actors[key(event.actor)];
        return value && value.generation === event.actorGeneration && (!kind || value.kind === kind) ? value : null;
    }
    function pickup(event) {
        var value = identity(event.pickup) && ctx.state.pickups[key(event.pickup)];
        return value && value.generation === event.pickupGeneration && !value.consumed ? value : null;
    }
    function held(event, kind) {
        var owner = player(event), item = pickup(event);
        return owner && item && owner.held === event.pickup && item.owner === event.player &&
            (!kind || item.kind === kind) ? item : null;
    }
    function emit(name) { ctx.emit("encounter.activate", {id:name}); }
    function fail(reason) {
        if (ctx.state.interrupted || ctx.state.completed) return;
        ctx.state.interrupted = true;
        ctx.state.checkpointRequired = true;
        ctx.state.failure = reason;
        emit("raid-wipe");
    }
    function clearHands(id, value) {
        if (value.held) {
            var item = ctx.state.pickups[key(value.held)];
            if (item && !item.consumed && item.owner === id) {
                item.owner = null;
                // Losing an owner is not a native drop acknowledgement.
                item.awaitingRelease = true;
            }
        }
        delete value.held;
        delete value.voltage;
        delete value.voltageDeadline;
        delete value.empoweredRevision;
        delete value.safeRoom;
        delete value.safePillar;
    }
    function consume(event, item) {
        item.consumed = true;
        item.owner = null;
        delete ctx.state.players[key(event.player)].held;
    }
    function initializePhase() {
        ctx.state.observations = {};
        ctx.state.actors = {};
        ctx.state.pickups = {};
        Object.keys(ctx.state.players).forEach(function(id) {
            var value = ctx.state.players[id];
            delete value.held;
            delete value.voltage;
            delete value.voltageDeadline;
            delete value.empoweredRevision;
            delete value.safeRoom;
            delete value.safePillar;
        });
        if (ctx.state.phase === "foundry") {
            ctx.state.foundry = {stations:[0,0,0], stage:"voltage", impacts:0};
            emit("foundry-opening");
        } else if (ctx.state.phase === "nest-boss") {
            ctx.state.vosik = {stage:"charges", impacts:0, batch:0, usedRooms:[], activeRooms:[], round:0};
            emit("vosik-opening");
        } else if (ctx.state.phase === "horizon") {
            ctx.state.siege = {stage:"turrets", turrets:[false,false], installed:[false,false,false]};
            emit("siege-opening");
        } else if (ctx.state.phase === "guard") {
            ctx.state.containment = {round:0, nodes:{}, stage:"cannons"};
            emit("aksis-containment");
        } else if (ctx.state.phase === "guard-boss") {
            ctx.state.aksis = {stage:"charges", impacts:0, stun:0, cycle:0, empowermentRevision:0, usedPillars:[]};
            emit("aksis-opening");
        }
    }
    function completePhase() {
        if (ctx.state.phaseCleared) return;
        ctx.state.phaseCleared = true;
        ctx.emit("objective.complete", {id:ctx.state.phase});
        var credit = {"nest-boss":"roi-raid.vosik", "horizon":"roi-raid.siege", "guard-boss":"roi-raid.aksis"}[ctx.state.phase];
        if (credit) ctx.emit("strike.quest.credit", {id:credit});
    }
    function nextPhase() {
        var ordinal = phases.indexOf(ctx.state.phase) + 1;
        if (ordinal >= phases.length) return;
        ctx.state.phase = ctx.state.scene = phases[ordinal];
        ctx.state.sceneEpoch++;
        ctx.state.phaseCleared = false;
        ctx.emit("objective.activate", {id:ctx.state.phase});
        initializePhase();
    }
    function cannonTerminal(event, value) {
        var owner = player(event), item = held(event, "cannon");
        return owner && item && value.kind === "servitor" && value.element === item.element &&
            event.weaponPickup === event.pickup && event.weaponElement === item.element;
    }
    function sourceEligible(event) {
        if (!current(event)) return false;
        var phase = ctx.state.phase;
        if (event.kind === "cannon") {
            var captain = actor(event, "cannon-captain");
            return (phase === "guard" || phase === "guard-boss") && captain && captain.terminal && !captain.pickupCreated &&
                captain.element === event.element;
        }
        if (event.kind === "part") {
            var carrier = actor(event, "parts-captain");
            return phase === "horizon" && ctx.state.siege.stage === "repair" &&
                carrier && carrier.terminal && index(event.part,3) &&
                (!carrier.partsCreated || !carrier.partsCreated[key(event.part)]);
        }
        if (event.kind !== "charge") return false;
        if (phase === "foundry") return ctx.state.foundry.stage === "charges" || ctx.state.foundry.stage === "damage";
        if (phase === "nest-boss") return ctx.state.vosik.stage === "charges" || ctx.state.vosik.stage === "damage";
        var servitor = actor(event, "servitor");
        return (phase === "guard" || phase === "guard-boss") && servitor && servitor.terminal &&
            servitor.cannonTerminal && !servitor.pickupCreated;
    }

    ctx.on("activity.created", function() {
        if (ctx.state.roiInitialized) return;
        ctx.state.roiInitialized = true;
        ctx.state.phase = ctx.state.scene = "foundry";
        ctx.state.sceneEpoch = 1;
        ctx.state.players = {};
        ctx.state.observations = {};
        ctx.state.actors = {};
        ctx.state.pickups = {};
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.started) return;
        ctx.state.started = true;
        ctx.emit("objective.activate", {id:ctx.state.phase});
        initializePhase();
    });
    ctx.on("activity.checkpoint.admitted", function(event) {
        if (ctx.state.started || ctx.state.checkpointAdmitted || phases.indexOf(event.phase) < 0) return;
        ctx.state.checkpointAdmitted = true;
        ctx.state.phase = ctx.state.scene = event.phase;
    });
    ctx.on("roi.player.present", function(event) {
        if (!current(event) || !identity(event.player) || !positive(event.playerLife)) return;
        var old = ctx.state.players[key(event.player)];
        if (!old && Object.keys(ctx.state.players).length >= 6 || old &&
            (event.playerLife < old.life || !old.alive && event.playerLife === old.life)) return;
        if (!fresh(event,"player-present")) return;
        if (old && event.playerLife !== old.life) clearHands(event.player,old);
        ctx.state.players[key(event.player)] = old || {};
        var value = ctx.state.players[key(event.player)];
        value.life = event.playerLife;
        value.connected = true;
        value.alive = true;
    });
    ctx.on("roi.player.lost", function(event) {
        var value = player(event);
        if (!value || !fresh(event,"player-lost")) return;
        clearHands(event.player,value);
        value.alive = false;
        value.connected = event.disconnected !== true;
        emit("raid-player-lost");
    });
    ctx.on("roi.actor.spawned", function(event) {
        if (!identity(event.actor) || !identity(event.kind) || !positive(event.actorGeneration) ||
            ["cannon-captain","servitor"].indexOf(event.kind) >= 0 && ["arc","solar","void"].indexOf(event.element) < 0 ||
            !fresh(event,"actor-spawned")) return;
        var old = ctx.state.actors[key(event.actor)];
        if (old && event.actorGeneration <= old.generation) return;
        ctx.state.actors[key(event.actor)] = {generation:event.actorGeneration, kind:event.kind,
            element:event.element, liveSequence:event.sequence, health:1, terminal:false};
    });
    ctx.on("roi.actor.vitality", function(event) {
        var value = actor(event);
        if (!value || value.terminal || !index(event.bodyCode,16) || !index(event.shieldCode,16) ||
            typeof event.retired !== "boolean" || !fresh(event,"actor-vitality")) return;
        value.bodyCode = event.bodyCode;
        value.shieldCode = event.shieldCode;
        value.retired = event.retired;
        value.sensedSequence = event.sequence;
        if (!event.retired && (event.bodyCode > 0 && event.bodyCode < 15 || event.shieldCode > 0 && event.shieldCode < 15))
            value.boundWitness = true;
    });
    ctx.on("roi.actor.terminal.reported", function(event) {
        var value = actor(event);
        if (!value || value.terminal || value.retired !== false || value.boundWitness !== true ||
            !(value.bodyCode > 0 || value.shieldCode > 0) || !positive(value.sensedSequence) ||
            !fresh(event,"actor-terminal-reported")) return;
        value.terminalWitness = {sequence:value.sensedSequence, serial:event.sequence};
    });
    ctx.on("roi.actor.terminal", function(event) {
        var value = actor(event);
        if (!value || value.terminal || event.nativeTerminal !== true ||
            event.sequence <= value.liveSequence || !fresh(event,"actor-terminal")) return;
        if (event.nativeCorroboration === true && (!value.terminalWitness || value.retired !== true ||
            value.bodyCode !== 0 || value.sensedSequence !== event.sequence ||
            event.sequence <= value.terminalWitness.sequence)) return;
        value.terminal = true;
        value.cannonTerminal = cannonTerminal(event,value);
        if (ctx.state.phase === "horizon" && value.kind === "meksis" && ctx.state.siege.stage === "repair") {
            ctx.state.siege.meksisDead = true;
            emit("siege-ramp");
        }
        if (ctx.state.phase === "nest-boss" && value.kind === "vosik" && ctx.state.vosik.stage === "damage") completePhase();
        if (ctx.state.phase === "guard-boss" && value.kind === "aksis" && ctx.state.aksis.stage === "final-stand" &&
            event.atUnixMilli < ctx.state.aksis.finalDeadline) {
            completePhase();
            ctx.state.completed = true;
            ctx.emit("activity.complete", {id:"wrath-of-the-machine"});
            ctx.emit("activity.results", {id:"wrath-of-the-machine"});
        }
    });
    ctx.on("roi.pickup.created", function(event) {
        if (!identity(event.pickup) || !positive(event.pickupGeneration) || !sourceEligible(event) ||
            !fresh(event,"pickup-created")) return;
        var old = ctx.state.pickups[key(event.pickup)];
        if (old && event.pickupGeneration <= old.generation) return;
        var producer = actor(event);
        if (producer && event.kind === "part") {
            if (!producer.partsCreated) producer.partsCreated = {};
            producer.partsCreated[key(event.part)] = true;
        } else if (producer) producer.pickupCreated = true;
        ctx.state.pickups[key(event.pickup)] = {generation:event.pickupGeneration, kind:event.kind,
            element:event.element, part:event.part, producer:event.actor || event.source, owner:null, consumed:false};
    });
    ctx.on("roi.pickup.taken", function(event) {
        var owner = player(event), item = pickup(event);
        if (!owner || !item || owner.held || item.owner || item.awaitingRelease ||
            owner.exhaustedUntil && event.atUnixMilli < owner.exhaustedUntil ||
            item.kind === "charge" && owner.chargeLockoutUntil && event.atUnixMilli < owner.chargeLockoutUntil ||
            !fresh(event,"pickup-taken")) return;
        owner.held = event.pickup;
        item.owner = event.player;
        if (item.kind === "part") {
            // Native carry effects supply their actual expiry. A missing or
            // already expired observation cannot create an indefinite carry.
            if (!positive(event.carryDeadline) || event.carryDeadline <= event.atUnixMilli) {
                delete owner.held;
                item.owner = null;
                return;
            }
            item.carryDeadline = event.carryDeadline;
        }
    });
    ctx.on("roi.pickup.released", function(event) {
        var item = pickup(event);
        if (!item || item.kind === "part" && (!positive(event.exhaustedUntil) || event.exhaustedUntil < event.atUnixMilli)) return;
        if (item.owner && item.owner !== event.player) return;
        if (!fresh(event,"pickup-released")) return;
        var owner = identity(event.player) && ctx.state.players[key(event.player)];
        if (owner && owner.held === event.pickup) delete owner.held;
        if (owner && item.kind === "cannon") owner.chargeLockoutUntil = event.atUnixMilli + 30000;
        if (owner && item.kind === "part") {
            owner.exhaustedUntil = event.exhaustedUntil;
        }
        item.owner = null;
        item.awaitingRelease = false;
        delete item.carryDeadline;
        emit("raid-native-release");
    });
    ctx.on("roi.phase.exited", function(event) {
        if (!ctx.state.phaseCleared || event.phase !== ctx.state.phase || !fresh(event,"phase-exited")) return;
        nextPhase();
    });
    ctx.on("roi.travel.completed", function(event) {
        if (["nest","nest-exit","horizon-cinematic","horizon-trench","guard-caves"].indexOf(ctx.state.phase) < 0 ||
            event.phase !== ctx.state.phase || event.nativeCrossing !== true || !fresh(event,"travel-completed")) return;
        completePhase();
    });
    ctx.on("roi.wipe", function(event) {
        // The adapter must establish all admitted living players or a genuine
        // authored failure. Empty monitors and a lone disconnect are not wipes.
        if (!current(event) || event.qualifiedPartyWipe !== true || !fresh(event,"wipe")) return;
        fail("party-wipe");
    });
    ctx.on("combat.report", function(event) {
        if (!ctx.state.started || ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state,event,MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx,event,MissionCommon.strikeCombat);
        // Only the shared server's explicit admitted-party qualification can
        // enter recovery. One death, a departed member or an empty monitor
        // cannot be promoted to an all-player wipe by a semantic fixture.
        if (event.kind !== "death" || event.checkpointWipe !== true ||
            ["nest-boss","horizon","guard","guard-boss"].indexOf(ctx.state.phase) < 0 ||
            !MissionCommon.interruptCheckpoint(ctx.state,event)) return;
        ctx.state.failure = "party-wipe";
        emit("raid-wipe");
    });
    function resetAttempt(epoch) {
        ctx.state.sceneEpoch = epoch;
        ctx.state.interrupted = false;
        ctx.state.checkpointRequired = false;
        ctx.state.phaseCleared = false;
        delete ctx.state.failure;
        Object.keys(ctx.state.players).forEach(function(id) {
            clearHands(id.slice(3),ctx.state.players[id]);
            ctx.state.players[id].alive = false;
            ctx.state.players[id].connected = false;
        });
        ctx.emit("objective.activate", {id:ctx.state.phase});
        initializePhase();
        emit("raid-reset");
    }
    ctx.on("roi.checkpoint.reloaded", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed ||
            event.scene !== MissionCommon.checkpointScene(ctx.state) || event.scene !== ctx.state.phase ||
            event.epoch !== ctx.state.sceneEpoch + 1 || !MissionCommon.beginCheckpointRetry(ctx.state,event)) return;
        resetAttempt(event.epoch);
    });
    ctx.on("player.respawned", function(event) {
        if (!ctx.state.interrupted || ctx.state.checkpointRequired || ctx.state.completed ||
            event.checkpointCancelled !== true || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state,event);
        ctx.state.interrupted = false;
        delete ctx.state.failure;
    });
    ctx.on("roi.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || !ctx.state.checkpointRequired || event.phase !== ctx.state.phase ||
            event.epoch !== ctx.state.sceneEpoch + 1 || event.nativeReloadReady !== true) return;
        resetAttempt(event.epoch);
    });

    ctx.on("roi.foundry.voltage", function(event) {
        var owner = player(event), foundry = ctx.state.foundry;
        if (ctx.state.phase !== "foundry" || !owner || foundry.stage !== "voltage" ||
            owner.voltageDeadline && event.atUnixMilli >= owner.voltageDeadline || !fresh(event,"voltage")) return;
        owner.voltage = Math.min(4,(owner.voltage || 0)+1);
        owner.voltageDeadline = event.atUnixMilli + 15000;
    });
    ctx.on("roi.foundry.deposit", function(event) {
        var owner = player(event), foundry = ctx.state.foundry;
        if (ctx.state.phase !== "foundry" || !owner || foundry.stage !== "voltage" ||
            owner.voltage !== 4 || event.atUnixMilli >= owner.voltageDeadline || !index(event.station,3) ||
            !fresh(event,"deposit")) return;
        delete owner.voltage;
        delete owner.voltageDeadline;
        foundry.stations[event.station] = Math.min(4,foundry.stations[event.station]+1);
        if (foundry.stations.every(function(value) { return value === 4; })) {
            foundry.stage = "charges";
            emit("foundry-charges");
        }
    });
    ctx.on("roi.foundry.eater", function(event) {
        var eater = actor(event,"voltage-eater"), foundry = ctx.state.foundry;
        if (ctx.state.phase !== "foundry" || foundry.stage !== "voltage" || !eater || eater.terminal ||
            !index(event.station,3) || !fresh(event,"voltage-eater")) return;
        foundry.stations[event.station] = Math.max(0,foundry.stations[event.station]-1);
    });
    ctx.on("roi.foundry.shield", function(event) {
        var boss = actor(event,"vosik"), foundry = ctx.state.foundry;
        if (ctx.state.phase !== "foundry" || !boss || boss.terminal || !fresh(event,"foundry-shield")) return;
        if (event.depleted === true && foundry.stage === "charges" && foundry.impacts > 0) {
            foundry.stage = "damage";
            emit("foundry-damage");
        } else if (event.depleted === false && foundry.stage === "damage") {
            foundry.stage = "voltage";
            foundry.stations = [0,0,0];
            foundry.impacts = 0;
            emit("foundry-shield");
        }
    });
    ctx.on("roi.vosik.charges", function(event) {
        var value = ctx.state.vosik;
        if (ctx.state.phase !== "nest-boss" || value.stage !== "charges" || !positive(event.batch) ||
            event.batch !== value.batch + 1 || !fresh(event,"vosik-charges")) return;
        value.batch = event.batch;
        value.batchImpacts = {};
        emit("vosik-charges");
    });
    ctx.on("roi.vosik.monitor", function(event) {
        var value = ctx.state.vosik;
        if (ctx.state.phase !== "nest-boss" || value.stage !== "charges" ||
            !index(event.monitor,15) || !positive(event.deadline) || event.deadline <= event.atUnixMilli ||
            !fresh(event,"vosik-monitor")) return;
        value.monitor = event.monitor;
        value.monitorDeadline = event.deadline;
        emit("vosik-monitor");
    });
    ctx.on("roi.vosik.monitor.destroyed", function(event) {
        var value = ctx.state.vosik;
        if (ctx.state.phase !== "nest-boss" || value.monitor !== event.monitor ||
            event.atUnixMilli >= value.monitorDeadline || event.nativeTerminal !== true ||
            !fresh(event,"vosik-monitor-destroyed")) return;
        delete value.monitor;
        delete value.monitorDeadline;
    });
    ctx.on("roi.vosik.shield", function(event) {
        var value = ctx.state.vosik, boss = actor(event,"vosik");
        if (ctx.state.phase !== "nest-boss" || !boss || boss.terminal || value.stage !== "charges" ||
            value.impacts < 9 || event.depleted !== true || !fresh(event,"vosik-shield")) return;
        value.stage = "damage";
        delete value.monitor;
        delete value.monitorDeadline;
        emit("vosik-damage");
    });
    ctx.on("roi.vosik.density", function(event) {
        var value = ctx.state.vosik;
        if (ctx.state.phase !== "nest-boss" || value.stage === "density" || ctx.state.phaseCleared ||
            !Array.isArray(event.rooms) || !event.rooms.length || event.rooms.length > 2 ||
            !event.rooms.every(function(room,position) { return index(room,4) &&
                value.usedRooms.indexOf(room) < 0 && event.rooms.indexOf(room) === position; }) ||
            !positive(event.deadline) || event.deadline <= event.atUnixMilli || !fresh(event,"vosik-density")) return;
        value.stage = "density";
        value.activeRooms = event.rooms.slice();
        value.closedRooms = [];
        value.densityDeadline = event.deadline;
        delete value.monitor;
        delete value.monitorDeadline;
        emit("vosik-density");
    });
    ctx.on("roi.vosik.room", function(event) {
        var owner = player(event), value = ctx.state.vosik;
        if (ctx.state.phase !== "nest-boss" || !owner || value.stage !== "density" ||
            value.activeRooms.indexOf(event.room) < 0 || value.closedRooms.indexOf(event.room) >= 0 ||
            event.atUnixMilli >= value.densityDeadline || !fresh(event,"vosik-room")) return;
        owner.safeRoom = event.inside === true ? event.room : null;
    });
    ctx.on("roi.vosik.room.closed", function(event) {
        var value = ctx.state.vosik;
        if (ctx.state.phase !== "nest-boss" || value.stage !== "density" ||
            value.activeRooms.indexOf(event.room) < 0 || value.closedRooms.indexOf(event.room) >= 0 ||
            event.nativeClosed !== true || event.atUnixMilli >= value.densityDeadline || !fresh(event,"vosik-room-closed")) return;
        value.closedRooms.push(event.room);
        value.usedRooms.push(event.room);
    });

    ctx.on("roi.siege.turret", function(event) {
        var value = ctx.state.siege;
        if (ctx.state.phase !== "horizon" || value.stage !== "turrets" || !index(event.turret,2) ||
            event.nativeTerminal !== true || !fresh(event,"siege-turret")) return;
        value.turrets[event.turret] = true;
        if (value.turrets.every(Boolean)) { value.stage = "core"; emit("siege-core"); }
    });
    ctx.on("roi.siege.breach", function(event) {
        var value = ctx.state.siege;
        if (ctx.state.phase !== "horizon" || value.stage !== "core" || event.nativeBreach !== true ||
            !fresh(event,"siege-breach")) return;
        value.stage = "breach";
        emit("siege-breach");
    });
    ctx.on("roi.siege.repair", function(event) {
        var value = ctx.state.siege;
        if (ctx.state.phase !== "horizon" || value.stage !== "breach" || event.nativeWallCrossing !== true ||
            !positive(event.deadline) || event.deadline <= event.atUnixMilli || !fresh(event,"siege-repair")) return;
        value.stage = "repair";
        value.deadline = event.deadline;
        emit("siege-repair");
    });
    ctx.on("roi.siege.install", function(event) {
        var value = ctx.state.siege, item = held(event,"part");
        if (ctx.state.phase !== "horizon" || value.stage !== "repair" || !item ||
            item.part !== event.socket || !index(event.socket,3) || value.installed[event.socket] ||
            !value.meksisDead || event.atUnixMilli >= value.deadline || event.atUnixMilli >= item.carryDeadline ||
            event.nativeInstalled !== true || !fresh(event,"siege-install")) return;
        value.installed[event.socket] = true;
        consume(event,item);
        if (value.installed.every(Boolean)) {
            value.stage = "operational";
            delete value.deadline;
            emit("siege-operational");
        }
    });
    ctx.on("roi.siege.departed", function(event) {
        if (ctx.state.phase !== "horizon" || ctx.state.siege.stage !== "operational" ||
            event.nativeFinalWallCrossing !== true || !fresh(event,"siege-departed")) return;
        completePhase();
    });

    ctx.on("roi.containment.targets", function(event) {
        var value = ctx.state.containment;
        if (ctx.state.phase !== "guard" || value.round >= 3 || value.targets || event.round !== value.round ||
            !Array.isArray(event.nodes) || event.nodes.length !== [2,3,7][value.round] ||
            !event.nodes.every(function(node,position) { return index(node,7) && event.nodes.indexOf(node) === position; }) ||
            !fresh(event,"containment-targets")) return;
        value.targets = event.nodes.slice();
    });
    ctx.on("roi.containment.node", function(event) {
        var value = ctx.state.containment, item = held(event,"charge");
        // Native vent identities are seven distinct authored targets. The
        // source adapter selects this round's actual 2/3/7 target set.
        if (ctx.state.phase !== "guard" || !item || !value.targets || value.targets.indexOf(event.node) < 0 ||
            value.nodes[key(event.node)] ||
            event.round !== value.round || event.nativeImpact !== true || !fresh(event,"containment-node")) return;
        value.nodes[key(event.node)] = true;
        consume(event,item);
        if (Object.keys(value.nodes).length === [2,3,7][value.round]) {
            value.round++;
            value.nodes = {};
            delete value.targets;
            if (value.round === 3) {
                value.stage = "cleared";
                emit("aksis-containment-clear");
                completePhase();
            } else emit("aksis-containment-round");
        }
    });
    ctx.on("roi.aksis.empowered", function(event) {
        var value = ctx.state.aksis;
        if (ctx.state.phase !== "guard-boss" || !positive(event.revision) ||
            event.revision !== value.empowermentRevision + 1 || !Array.isArray(event.players) || event.players.length !== 3 ||
            !event.players.every(function(id,position) {
                var person = identity(id) && ctx.state.players[key(id)];
                return person && person.connected && person.alive && event.players.indexOf(id) === position;
            }) || !fresh(event,"aksis-empowered")) return;
        value.empowermentRevision = event.revision;
        Object.keys(ctx.state.players).forEach(function(id) { delete ctx.state.players[id].empoweredRevision; });
        event.players.forEach(function(id) { ctx.state.players[key(id)].empoweredRevision = event.revision; });
    });
    ctx.on("roi.aksis.teleport", function(event) {
        var value = ctx.state.aksis;
        if (ctx.state.phase !== "guard-boss" || ["charges","damage"].indexOf(value.stage) < 0 ||
            value.stun >= 3 ||
            value.stage === "charges" && value.impacts < 3 || !index(event.position,4) ||
            !positive(event.deadline) || event.deadline <= event.atUnixMilli ||
            value.empowermentRevision <= (value.stunnedRevision || 0) || !fresh(event,"aksis-teleport")) return;
        value.stage = "teleport";
        value.position = event.position;
        value.stunDeadline = event.deadline;
        emit("aksis-teleport");
    });
    ctx.on("roi.aksis.stun", function(event) {
        var owner = player(event), value = ctx.state.aksis;
        if (ctx.state.phase !== "guard-boss" || !owner || owner.held || value.stage !== "teleport" ||
            owner.empoweredRevision !== value.empowermentRevision || event.position !== value.position ||
            event.atUnixMilli >= value.stunDeadline || event.nativeInteraction !== true || !fresh(event,"aksis-stun")) return;
        value.stun++;
        value.stunnedRevision = value.empowermentRevision;
        value.stage = "damage";
        delete value.stunDeadline;
        emit("aksis-stun");
    });
    ctx.on("roi.aksis.density", function(event) {
        var value = ctx.state.aksis;
        if (ctx.state.phase !== "guard-boss" || value.stage !== "damage" || value.stun !== 3 ||
            !positive(event.deadline) || event.deadline <= event.atUnixMilli || !fresh(event,"aksis-density")) return;
        value.stage = "density";
        value.densityDeadline = event.deadline;
        emit("aksis-density");
    });
    ctx.on("roi.aksis.pillar", function(event) {
        var owner = player(event), value = ctx.state.aksis;
        if (ctx.state.phase !== "guard-boss" || !owner || value.stage !== "density" || !index(event.pillar,4) ||
            value.usedPillars.indexOf(event.pillar) >= 0 || event.atUnixMilli >= value.densityDeadline ||
            !fresh(event,"aksis-pillar")) return;
        owner.safePillar = event.inside === true ? event.pillar : null;
    });
    ctx.on("roi.boss.damage", function(event) {
        var boss = actor(event), phase = ctx.state.phase;
        var vulnerable = phase === "foundry" && ctx.state.foundry.stage === "damage" ||
            phase === "nest-boss" && ctx.state.vosik.stage === "damage" ||
            phase === "guard-boss" && ["damage","final-stand"].indexOf(ctx.state.aksis.stage) >= 0;
        var expectedKind = phase === "guard-boss" ? "aksis" : "vosik";
        if (!boss || boss.kind !== expectedKind || boss.terminal || !vulnerable || event.nativeDamage !== true ||
            typeof event.health !== "number" || event.health < 0 || event.health >= boss.health ||
            !fresh(event,"boss-damage")) return;
        boss.health = event.health;
        if (phase === "foundry") {
            ctx.state.foundry.damaged = true;
            if (boss.health <= 0.15) {
                ctx.state.foundry.stage = "retreat";
                emit("foundry-retreat");
                completePhase();
            }
        } else if (phase === "guard-boss" && ctx.state.aksis.stage === "damage" && boss.health <= 0.05) {
            ctx.state.aksis.stage = "final-stand";
            ctx.state.aksis.finalDeadline = event.atUnixMilli + 10000;
            emit("aksis-final-stand");
        }
    });
    ctx.on("roi.servitor.arrived", function(event) {
        var value = actor(event,"servitor");
        if (["guard","guard-boss"].indexOf(ctx.state.phase) < 0 || !value || value.terminal ||
            event.nativeDestination !== true || !fresh(event,"servitor-arrived")) return;
        fail("servitor-sacrifice");
    });
    ctx.on("roi.charge.impact", function(event) {
        var item = held(event,"charge"), phase = ctx.state.phase;
        var boss = actor(event,phase === "guard-boss" ? "aksis" : "vosik");
        if (!item || !boss || boss.terminal || event.nativeImpact !== true) return;
        if (phase === "foundry" && ["charges","damage"].indexOf(ctx.state.foundry.stage) >= 0) {
            if (!fresh(event,"charge-impact")) return;
            ctx.state.foundry.impacts++;
        } else if (phase === "nest-boss" && ctx.state.vosik.stage === "charges") {
            var value = ctx.state.vosik;
            if (event.batch !== value.batch || !index(event.lane,3) || !value.batchImpacts ||
                value.batchImpacts[key(event.lane)] || !fresh(event,"charge-impact")) return;
            value.batchImpacts[key(event.lane)] = event.atUnixMilli;
            value.impacts++;
        } else if (phase === "guard-boss" && ctx.state.aksis.stage === "charges") {
            if (!fresh(event,"charge-impact")) return;
            ctx.state.aksis.impacts++;
        } else return;
        consume(event,item);
    });
    ctx.on("roi.elapsed", function(event) {
        if (!current(event) || !fresh(event,"elapsed")) return;
        var phase = ctx.state.phase;
        Object.keys(ctx.state.players).forEach(function(id) {
            var owner = ctx.state.players[id];
            if (owner.voltageDeadline && event.atUnixMilli >= owner.voltageDeadline) {
                clearHands(id.slice(3),owner);
                owner.alive = false;
                emit("raid-player-expired");
            }
        });
        if (phase === "horizon" && ctx.state.siege.stage === "repair" && event.atUnixMilli >= ctx.state.siege.deadline) {
            fail("siege-self-destruct");
        } else if (phase === "nest-boss") {
            var vosik = ctx.state.vosik;
            if (vosik.monitorDeadline && event.atUnixMilli >= vosik.monitorDeadline) {
                // A missed monitor forces density rather than a synthetic kill.
                vosik.monitorFailed = true;
                vosik.stage = "await-density";
                delete vosik.monitor;
                delete vosik.monitorDeadline;
                return;
            }
            if (vosik.stage !== "density" || event.atUnixMilli < vosik.densityDeadline) return;
            var survivors = 0;
            Object.keys(ctx.state.players).forEach(function(id) {
                var owner = ctx.state.players[id];
                if (!owner.alive || !owner.connected) return;
                if (vosik.closedRooms.indexOf(owner.safeRoom) >= 0) survivors++;
                else { clearHands(id.slice(3),owner); owner.alive = false; }
                delete owner.safeRoom;
            });
            if (!survivors) { fail("vosik-density"); return; }
            vosik.stage = "charges";
            vosik.impacts = 0;
            vosik.round++;
            delete vosik.densityDeadline;
            delete vosik.monitor;
            delete vosik.monitorDeadline;
            emit("vosik-rearm");
        } else if (phase === "guard-boss") {
            var aksis = ctx.state.aksis;
            if (aksis.stage === "teleport" && event.atUnixMilli >= aksis.stunDeadline) { fail("aksis-missed-stun"); return; }
            if (aksis.stage === "final-stand" && event.atUnixMilli >= aksis.finalDeadline) { fail("aksis-final-stand"); return; }
            if (aksis.stage !== "density" || event.atUnixMilli < aksis.densityDeadline) return;
            var used = [], safe = 0;
            Object.keys(ctx.state.players).forEach(function(id) {
                var owner = ctx.state.players[id];
                if (!owner.alive || !owner.connected) return;
                if (index(owner.safePillar,4) && aksis.usedPillars.indexOf(owner.safePillar) < 0) {
                    safe++;
                    if (used.indexOf(owner.safePillar) < 0) used.push(owner.safePillar);
                } else { clearHands(id.slice(3),owner); owner.alive = false; }
                delete owner.safePillar;
            });
            aksis.usedPillars = aksis.usedPillars.concat(used);
            if (!safe) { fail("aksis-density"); return; }
            aksis.stage = "charges";
            aksis.impacts = 0;
            aksis.stun = 0;
            aksis.cycle++;
            delete aksis.densityDeadline;
            emit("aksis-rearm");
        }
    });
})
