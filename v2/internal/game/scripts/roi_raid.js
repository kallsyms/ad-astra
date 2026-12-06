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
    var foundryBeaconPolicy = ctx.require("roi_raid_foundry_beacon_policy");
    // The original mission's refill clock is unrecovered. This bounded server
    // cooldown is reconstruction for every party size, not personal voltage.
    var foundryBeaconCooldown = 15000;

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
    function playerSlotAvailable(old) {
        return old && old.connected || Object.keys(ctx.state.players).filter(function(id) {
            return ctx.state.players[id].connected;
        }).length < 6;
    }
    function soloRoster() {
        return Object.keys(ctx.state.players).filter(function(id) {
            return ctx.state.players[id].connected;
        }).length === 1;
    }
    function vosikChargeLayout(batch) {
        return soloRoster() ? 0 : (batch-1)%3;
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
    function emit(name, deadline) {
        var command = {id:name};
        if (positive(deadline)) command.deadlineUnixMilli = deadline;
        ctx.emit("encounter.activate", command);
    }
    function nextFoundryBeaconDeadline(now) {
        var deadline = Math.max(now,(ctx.state.foundryBeaconLastDeadline || 0)+1);
        ctx.state.foundryBeaconLastDeadline = deadline;
        return deadline;
    }
    function sameFoundryBeaconPublisher(a,b) {
        return b && a.admission === b.admission && a.join === b.join &&
            typeof a.receiver === "string" && a.receiver !== "" && a.receiver === b.receiver &&
            Number.isInteger(a.loadEpoch) && a.loadEpoch === b.loadEpoch;
    }
    function prepareFoundryBeacons(now) {
        var value = ctx.state.foundry;
        if (ctx.state.phase !== "foundry" || value.stage !== "voltage" ||
            value.beaconOfferEpoch !== ctx.state.sceneEpoch || !positive(now)) return;
        Object.keys(value.beaconRetired).sort(function(a,b) {
            return value.beaconRetired[a].dueAt - value.beaconRetired[b].dueAt || Number(a) - Number(b);
        }).forEach(function(id) {
            var retired = value.beaconRetired[id];
            if (!retired || retired.replacement || now < retired.dueAt || now < (retired.nextCheck || 0)) return;
            var origin = Number(id);
            // Retail permits returning to a lit pad. Recreate this authored
            // site after the disclosed cooldown; its old native contact can
            // never witness the new published allocation.
            if (!Number.isInteger(origin) || origin < 3 || origin > 42 ||
                !positive(retired.generation) || !positive(retired.sequence) ||
                value.beaconOffers[id]) throw new Error("invalid foundry beacon rearm");
            value.beaconRevision++;
            var deadline = nextFoundryBeaconDeadline(now);
            value.beaconOffers[id] = {epoch:ctx.state.sceneEpoch, rev:value.beaconRevision,
                origin:origin, anchor:retired.anchor, deadline:deadline,
                originGeneration:retired.generation, originSequence:retired.sequence};
            if (retired.publisher) value.beaconOffers[id].originPublisher = retired.publisher;
            // Keep the real prior witness for the transport's proof checks.
            delete value.beaconRetired[id];
            emit(foundryBeaconPolicy.objective(origin),deadline);
        });
        Object.keys(value.beaconOffers).forEach(function(id) {
            var offer = value.beaconOffers[id];
            if (!positive(offer.recoveryDueAt) || now < offer.recoveryDueAt) return;
            delete offer.recoveryDueAt;
            var witness = value.nativeBeacons["9248431d:4:" + id];
            if (!witness || !witness.cold || witness.seenEntity || offer.recovery ||
                witness.epoch !== ctx.state.sceneEpoch || witness.generation !== offer.originGeneration+1 ||
                !sameFoundryBeaconPublisher(witness,offer.originPublisher)) return;
            var deadline = nextFoundryBeaconDeadline(now);
            // This spends the retry budget even if a later scope change cancels
            // delivery. A fresh bound life must retire to earn a new offer.
            offer.recovery = {deadline:deadline, generation:witness.generation,
                sequence:witness.sequence, admission:witness.admission,
                join:witness.join, receiver:witness.receiver, loadEpoch:witness.loadEpoch};
            emit(foundryBeaconPolicy.objective(Number(id)),deadline);
        });
    }
    function foundryStationPosition(station) {
        emit("foundry-station-" + station + "-" + ctx.state.foundry.stations[station]);
    }
    function chargeFoundryStation(station, nativeUse) {
        var value = ctx.state.foundry, previous = value.stations[station];
        value.stations[station] = Math.min(4,previous + 1);
        if (value.stations[station] !== previous) {
            if (nativeUse && !value.bossStart) {
                value.bossStart = {use:nativeUse, station:station, quarter:value.stations[station]};
            }
            foundryStationPosition(station);
        }
        if (value.stations.every(function(quarter) { return quarter === 4; })) {
            value.stage = "charges";
            value.refillCycle = (value.refillCycle || 0) + 1;
            value.refillLeg = "full";
            emit("foundry-charge-gate");
            emit("foundry-charges");
        }
    }
    function prepareEmpowerment() {
        var value = ctx.state.aksis;
        if (!ctx.state.started || ctx.state.interrupted || ctx.state.completed || ctx.state.phase !== "guard-boss" ||
            !(value.stage === "charges" && value.empowermentReady || value.stage === "damage" && value.stun < 3) ||
            value.empowermentRevision > Math.max(value.stunnedRevision || 0,value.expiredEmpowermentRevision || 0)) return;
        if (!value.empowermentAssignments) value.empowermentAssignments = {};
        var revision = value.empowermentRevision + 1;
        // Four spent refuges leave a fifth damage cycle, with no further safe
        // density survival. Its three stuns still require real empowerment.
        if (!positive(revision) || revision > 15 || value.empowermentAssignments[String(revision)]) return;
        var eligible = Object.keys(ctx.state.players).filter(function(id) {
            var person = ctx.state.players[id];
            return person.connected && person.alive && positive(person.life) && identity(person.participant) &&
                typeof person.admission === "string" && /^[a-f0-9]{64}$/.test(person.admission) && identity(person.nativeSource);
        }).sort();
        if (!eligible.length) return;
        // Retail solo Aksis retains genuine empowerment. Select up to three
        // distinct current lives; sorted-roster rotation is reconstruction.
        // This does not replace the native permission or accepted back use.
        var people = [];
        for (var offset = 0; offset < Math.min(3,eligible.length); offset++) {
            var id = eligible[(revision - 1 + offset) % eligible.length], person = ctx.state.players[id];
            people.push({id:id.slice(3), life:person.life, admission:person.admission, participant:person.participant});
        }
        value.empowermentAssignments[String(revision)] = {revision:revision, epoch:ctx.state.sceneEpoch,
            cycle:value.cycle, stun:value.stun, status:"prepared", players:people};
        emit("aksis-empowerment-" + revision);
    }
    function cancelPreparedEmpowerment(id, person) {
        var value = ctx.state.aksis;
        if (ctx.state.phase !== "guard-boss" || !value || !value.empowermentAssignments) return;
        Object.keys(value.empowermentAssignments).forEach(function(revision) {
            var assignment = value.empowermentAssignments[revision];
            if (assignment.status !== "prepared" || assignment.epoch !== ctx.state.sceneEpoch || !assignment.players.some(function(target) {
                return target.id === id && target.life === person.life && target.admission === person.admission;
            })) return;
            assignment.status = "cancelled";
            fail("aksis-empowerment-target-lost");
        });
    }
    function fail(reason) {
        if (ctx.state.interrupted || ctx.state.completed) return;
        ctx.state.interrupted = true;
        ctx.state.checkpointRequired = true;
        ctx.state.failure = reason;
        emit("raid-wipe");
    }
    function clearHands(id, value) {
        cancelPreparedEmpowerment(id,value);
        var foundry = ctx.state.phase === "foundry" && ctx.state.foundry;
        [foundry && foundry.nativeStationUses,foundry && foundry.nativeSivaReceipts].forEach(function(uses) {
            if (uses) Object.keys(uses).forEach(function(useID) {
                var use = uses[useID];
                if (use.status === "pending" && use.player === id && use.life === value.life) {
                    use.status = "expired";
                    use.reason = "target-lost";
                }
            });
        });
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
        delete value.nativePillarSample;
    }
    function consume(event, item) {
        item.consumed = true;
        item.owner = null;
        delete ctx.state.players[key(event.player)].held;
    }
    function applyPendingVosikImpacts(event,value,boss,previous) {
        if (!event.nativeShield || !value.batchImpacts || !index(event.shieldCode,16)) return;
        var priorCode = previous && sameNativeBossShieldSource(previous,event) &&
            previous.round === value.round && index(previous.code,16) ? previous.code : 15;
        var budget = priorCode - event.shieldCode;
        if (budget <= 0) return;
        Object.keys(ctx.state.pickups).map(function(id) {
            return {id:id,item:ctx.state.pickups[id]};
        }).filter(function(entry) {
            var item = entry.item, pending = item && item.pendingImpact;
            var owner = pending && ctx.state.players[key(pending.player)];
            return item.kind === "charge" && !item.consumed && item.owner === pending.player &&
                pending.nativeThrow === true && pending.batch === value.batch &&
                index(pending.lane,3) && !value.batchImpacts[key(pending.lane)] &&
                positive(pending.at) && pending.at <= event.atUnixMilli &&
                event.atUnixMilli-pending.at <= 4000 && owner && owner.connected && owner.alive &&
                owner.life === pending.playerLife && owner.held === entry.id.slice(3);
        }).sort(function(a,b) {
            return a.item.pendingImpact.at-b.item.pendingImpact.at ||
                a.item.pendingImpact.sequence-b.item.pendingImpact.sequence;
        }).slice(0,budget).forEach(function(entry) {
            var pending = entry.item.pendingImpact;
            value.batchImpacts[key(pending.lane)] = event.atUnixMilli;
            value.impacts++;
            consume({player:pending.player},entry.item);
            delete entry.item.pendingImpact;
        });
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
            delete value.nativePillarSample;
        });
        if (ctx.state.phase === "foundry") {
            var opening = foundryBeaconPolicy.opening(ctx.seed,ctx.state.sceneEpoch);
            ctx.state.foundry = {stations:[0,0,0], stage:"voltage", impacts:0,
                beaconOfferEpoch:ctx.state.sceneEpoch, beaconOpening:opening.slice(),
                beaconOffers:{}, beaconRetired:{}, beaconRevision:1};
            opening.forEach(function(index) {
                ctx.state.foundry.beaconOffers[String(index)] = {epoch:ctx.state.sceneEpoch,
                    rev:1, origin:0, anchor:index, deadline:0};
            });
            emit("foundry-opening");
        } else if (ctx.state.phase === "nest-boss") {
            ctx.state.vosik = {stage:"charges", impacts:0, batch:0, usedRooms:[], activeRooms:[], round:0};
            emit("vosik-opening");
        } else if (ctx.state.phase === "horizon-cinematic") {
            ctx.emit("cinematic.activate", {id:"siege-intro"});
        } else if (ctx.state.phase === "horizon") {
            ctx.state.siege = {stage:"turrets", turrets:[false,false], installed:[false,false,false]};
            emit("siege-opening");
        } else if (ctx.state.phase === "guard") {
            ctx.state.containment = {round:0, nodes:{}, stage:"cannons"};
            emit("aksis-containment");
        } else if (ctx.state.phase === "guard-boss") {
            ctx.state.aksis = {stage:"charges", impacts:0, stun:0, cycle:0, empowermentRevision:0,
                empowermentAssignments:{}, usedPillars:[]};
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
    function nativeTerminalAttack(event, value) {
        var raw = event.nativeAttack;
        if (!raw || raw.version !== 1 || raw.build !== 56578 || raw.dictionary !== "80aacb82" ||
            typeof raw.compactAppliedHitTags !== "string" || !/^[a-f0-9]{14}$/.test(raw.compactAppliedHitTags) ||
            typeof raw.compactValid !== "boolean" || !Number.isInteger(raw.context40) || raw.context40 < -1 || raw.context40 > 6 ||
            raw.source !== event.source || raw.serial !== event.sequence || raw.serial > 4294967295 ||
            raw.actorGeneration !== event.actorGeneration || raw.epoch !== event.epoch || raw.atUnixMilli !== event.atUnixMilli ||
            !/^[a-f0-9]{64}$/.test(raw.sourceAdmission) || !/^[a-f0-9]{16}$/.test(raw.sourceJoin) ||
            raw.sourceJoin === "0000000000000000") return null;
        if (ctx.state.phase === "guard") {
            if (!index(raw.containmentRound,3) || raw.containmentRound !== value.containmentRound) return null;
        } else if (raw.containmentRound !== undefined) return null;
        var result = {version:1, build:56578, dictionary:raw.dictionary,
            compactAppliedHitTags:raw.compactAppliedHitTags, compactValid:raw.compactValid, context40:raw.context40,
            source:raw.source, serial:raw.serial, actorGeneration:raw.actorGeneration, epoch:raw.epoch,
            sourceAdmission:raw.sourceAdmission, sourceJoin:raw.sourceJoin, atUnixMilli:raw.atUnixMilli};
        if (ctx.state.phase === "guard") result.containmentRound = raw.containmentRound;
        if (typeof raw.attackerCharacter === "string" && /^[a-f0-9]{16}$/.test(raw.attackerCharacter) &&
            raw.attackerCharacter !== "0000000000000000") {
            result.attackerCharacter = raw.attackerCharacter;
            var current = raw.attackerCurrent, person = ctx.state.players[key(raw.attackerCharacter)];
            if (current && person && person.alive && person.connected && current.player === raw.attackerCharacter &&
                positive(current.life) && current.life === person.life && current.admission === person.admission &&
                current.participant === person.participant && identity(current.participant) &&
                /^[a-f0-9]{64}$/.test(current.admission)) {
                result.attackerCurrent = {player:current.player, life:current.life,
                    admission:current.admission, participant:current.participant};
            }
        }
        // Raw attack transport is historical evidence. It neither classifies
        // an element nor supplies the missing native cannon/charge ownership.
        return result;
    }
    function sourceEligible(event) {
        if (!current(event)) return false;
        var phase = ctx.state.phase;
        if (event.kind === "cannon") {
            var captain = actor(event, "cannon-captain");
            return (phase === "guard" || phase === "guard-boss") && captain && captain.terminal && !captain.pickupCreated &&
                (phase !== "guard" || captain.containmentRound === ctx.state.containment.round) &&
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
            (phase !== "guard" || servitor.containmentRound === ctx.state.containment.round) &&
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
        if (!playerSlotAvailable(old) || old &&
            (event.playerLife < old.life || !old.alive && event.playerLife === old.life)) return;
        if (!fresh(event,"player-present")) return;
        if (old && event.playerLife !== old.life) clearHands(event.player,old);
        ctx.state.players[key(event.player)] = old || {};
        var value = ctx.state.players[key(event.player)];
        value.life = event.playerLife;
        value.connected = true;
        value.alive = true;
    });
    ctx.on("roi.player.observed", function(event) {
        if (!identity(event.player) || !identity(event.participant) || !identity(event.admission) ||
            !fresh(event,"player-observed")) return;
        var old = ctx.state.players[key(event.player)];
        if (!playerSlotAvailable(old) ||
            old && old.participant && old.participant !== event.participant) return;
        var changed = old && (old.admission !== event.admission || !old.alive || !old.connected);
        if (changed) clearHands(event.player,old);
        var value = old || {life:1};
        if (changed) value.life++;
        value.participant = event.participant;
        value.admission = event.admission;
        value.nativeSource = event.source;
        value.nativeSequence = event.sequence;
        value.alive = value.connected = true;
        ctx.state.players[key(event.player)] = value;
        prepareEmpowerment();
    });
    ctx.on("roi.player.departed", function(event) {
        var value = identity(event.player) && ctx.state.players[key(event.player)];
        if (!value || value.participant !== event.participant || value.admission !== event.admission ||
            value.life !== event.playerLife) return;
        clearHands(event.player,value);
        value.alive = value.connected = false;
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
        if (ctx.state.phase === "guard") ctx.state.actors[key(event.actor)].containmentRound = ctx.state.containment.round;
        if (ctx.state.phase === "guard-boss" && event.kind === "cannon-captain" && ctx.state.aksis.stage === "charges") {
            ctx.state.aksis.empowermentReady = true;
            prepareEmpowerment();
        }
    });
    ctx.on("roi.actor.vitality", function(event) {
        var value = actor(event);
        if (!value || value.terminal) return;
        if (event.nativeSiegeMeksisVitals === true) {
            if (ctx.state.phase !== "horizon" || ctx.state.siege.stage !== "repair" || value.kind !== "meksis" ||
                event.source !== "89ee93a7:2:68" || event.source !== event.actor || event.generation !== event.actorGeneration ||
                !identity(event.meksisScope) || !index(event.bodyCode,16) ||
                event.shieldCode !== undefined && !index(event.shieldCode,16)) return;
            var sameMeksisScope = value.meksisVitalityScope === event.meksisScope;
            if (!sameMeksisScope && (event.retired !== false || event.bodyCode === 0) ||
                typeof event.retired !== "boolean" && (event.retired !== undefined || value.retired !== false) ||
                !fresh(event,"meksis-vitality/" + event.meksisScope)) return;
            if (!sameMeksisScope) {
                delete value.shieldCode;
                delete value.boundWitness;
                delete value.terminalWitness;
                value.meksisVitalityScope = event.meksisScope;
            }
        } else if (typeof event.retired !== "boolean") return;
        else if (event.nativeVosikVitals === true) {
            var scope = nativeBossShieldScope(event,"vosik-vitality");
            if (ctx.state.phase !== "nest-boss" || value.kind !== "vosik" || !scope || event.source !== event.actor ||
                event.generation !== event.actorGeneration || event.bodyCode !== undefined && !index(event.bodyCode,16) ||
                event.shieldCode !== undefined && !index(event.shieldCode,16) || !fresh(event,scope)) return;
            if (value.vosikVitalityScope !== scope) {
                delete value.bodyCode;
                delete value.shieldCode;
                delete value.boundWitness;
                delete value.terminalWitness;
                value.vosikVitalityScope = scope;
            }
        } else if (!index(event.bodyCode,16) || !index(event.shieldCode,16) || !fresh(event,"actor-vitality")) return;
        if (event.bodyCode !== undefined) value.bodyCode = event.bodyCode;
        if (event.shieldCode !== undefined) value.shieldCode = event.shieldCode;
        if (event.retired !== undefined) value.retired = event.retired;
        value.sensedSequence = event.sequence;
        if (value.retired === false && (event.bodyCode > 0 && event.bodyCode < 15 || event.shieldCode > 0 && event.shieldCode < 15))
            value.boundWitness = true;
    });
    ctx.on("roi.actor.terminal.reported", function(event) {
        var value = actor(event);
        var scope = value && value.kind === "meksis" ? event.meksisScope : undefined;
        if (!value || value.terminal || value.retired !== false || value.boundWitness !== true ||
            !(value.bodyCode > 0 || value.shieldCode > 0) || !positive(value.sensedSequence) ||
            value.kind === "meksis" && (!identity(scope) || value.meksisVitalityScope !== scope) ||
            !fresh(event,scope ? "meksis-terminal-reported/" + scope : "actor-terminal-reported")) return;
        value.terminalWitness = {sequence:value.sensedSequence, serial:event.sequence};
        var attack = nativeTerminalAttack(event,value);
        if (attack) value.terminalWitness.nativeAttack = attack;
    });
    ctx.on("roi.actor.terminal", function(event) {
        var value = actor(event);
        var scopedMeksis = value && value.kind === "meksis" && event.nativeCorroboration === true;
        if (!value || value.terminal || event.nativeTerminal !== true ||
            ctx.state.phase === "guard" && ["servitor","cannon-captain"].indexOf(value.kind) >= 0 &&
                value.containmentRound !== ctx.state.containment.round ||
            scopedMeksis && (!identity(event.meksisScope) || value.meksisVitalityScope !== event.meksisScope) ||
            !scopedMeksis && event.sequence <= value.liveSequence ||
            !fresh(event,scopedMeksis ? "meksis-terminal/" + event.meksisScope : "actor-terminal")) return;
        if (event.nativeCorroboration === true && (!value.terminalWitness || value.retired !== true ||
            value.bodyCode !== 0 || value.sensedSequence !== event.sequence ||
            event.sequence <= value.terminalWitness.sequence)) return;
        if (ctx.state.phase === "nest-boss" && value.kind === "vosik" && ctx.state.vosik.nativeCadence === true &&
            (ctx.state.vosik.stage !== "damage" || positive(ctx.state.vosik.damageDeadline) &&
             event.atUnixMilli >= ctx.state.vosik.damageDeadline)) {
            if (event.nativeCorroboration === true) fail("vosik-unqualified-retirement");
            return;
        }
        if (ctx.state.phase === "guard-boss" && value.kind === "aksis") {
            var aksis = ctx.state.aksis;
            if (aksis.stage !== "final-stand" || !positive(aksis.finalDeadline) || event.atUnixMilli >= aksis.finalDeadline) {
                // A sparse stream can skip the last positive health bin. A
                // corroborated retirement then owns a retry, since a dead
                // actor cannot enter a distinct final stand or take more hits.
                if (event.nativeCorroboration === true) fail("aksis-unqualified-retirement");
                return;
            }
        }
        value.terminal = true;
        value.cannonTerminal = cannonTerminal(event,value);
        if (ctx.state.phase === "horizon" && value.kind === "parts-captain" && ctx.state.siege.stage === "repair")
            emit("siege-parts");
        if (ctx.state.phase === "horizon" && value.kind === "meksis" && ctx.state.siege.stage === "repair") {
            ctx.state.siege.meksisDead = true;
            emit("siege-ramp");
        }
        if (ctx.state.phase === "nest-boss" && value.kind === "vosik" && ctx.state.vosik.stage === "damage") completePhase();
        if (ctx.state.phase === "guard-boss" && value.kind === "aksis") {
            completePhase();
            ctx.state.completed = true;
            ctx.emit("activity.complete", {id:"wrath-of-the-machine"});
        }
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"wrath-of-the-machine"});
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
            element:event.element, part:event.part, batch:event.batch, lane:event.lane, round:event.round,
            producer:event.actor || event.source, owner:null, consumed:false};
        if (ctx.state.phase === "guard") ctx.state.pickups[key(event.pickup)].containmentRound = ctx.state.containment.round;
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
            // The adapter bounds carry by its original receipt plus the
            // source countdown. This is not a transmitted native expiry.
            // Missing or elapsed bounds cannot create indefinite ownership.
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
    ctx.on("roi.charge.thrown", function(event) {
        var item = held(event,"charge");
        if (!item || event.nativeThrow !== true || !index(event.lane,3) ||
            event.batch !== item.batch || event.lane !== item.lane || !fresh(event,"charge-thrown")) return;
        item.pendingImpact = {at:event.atUnixMilli, sequence:event.sequence, player:event.player,
            playerLife:event.playerLife, batch:event.batch, lane:event.lane, nativeThrow:true};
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
        if (event.kind === "death") Object.keys(ctx.state.players).forEach(function(id) {
            var value = ctx.state.players[id];
            if (value.participant !== event.participant) return;
            clearHands(id.slice(3),value);
            value.alive = false;
        });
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

    ctx.on("roi.foundry.beacon.observed", function(event) {
        var foundry = ctx.state.foundry;
        if (ctx.state.phase !== "foundry" || ["voltage","charges","damage"].indexOf(foundry.stage) < 0 || !current(event) ||
            event.nativeObservation !== true || !Number.isInteger(event.beacon) || event.beacon < 3 || event.beacon > 42 ||
            event.source !== "9248431d:4:" + event.beacon || !positive(event.generation) || !positive(event.sequence) ||
            !/^[a-f0-9]{64}$/.test(event.admission) || !/^[a-f0-9]{16}$/.test(event.join) ||
            typeof event.hasLiveEntity !== "boolean" || typeof event.boundEntityPresent !== "boolean" ||
            typeof event.hasParent !== "boolean") return;
        var offer = foundry.beaconOffers && foundry.beaconOffers[String(event.beacon)];
        if (foundry.beaconOfferEpoch !== ctx.state.sceneEpoch || !offer || offer.epoch !== event.epoch) return;
        if (offer.originGeneration !== undefined &&
            (!positive(offer.originGeneration) || event.generation <= offer.originGeneration)) return;
        var beacons = foundry.nativeBeacons || (foundry.nativeBeacons = {});
        var previous = beacons[event.source];
        var loadEpoch = Number.isInteger(event.loadEpoch) ? event.loadEpoch : null;
        if (!previous || previous.epoch !== event.epoch || previous.generation !== event.generation ||
            previous.admission !== event.admission || previous.join !== event.join ||
            typeof previous.receiver === "string" && previous.receiver !== event.receiver ||
            Number.isInteger(previous.loadEpoch) && previous.loadEpoch !== loadEpoch) {
            previous = {epoch:event.epoch, generation:event.generation, admission:event.admission,
                join:event.join, sequence:0, hadBoundLive:false};
        }
        if (event.sequence <= previous.sequence || event.atUnixMilli < (previous.at || 0)) return;
        if (loadEpoch !== null) previous.loadEpoch = loadEpoch;
        if (typeof event.receiver === "string") previous.receiver = event.receiver;
        previous.seenEntity = previous.seenEntity === true || previous.hadBoundLive ||
            previous.hasLiveEntity === true || event.hasLiveEntity || event.boundEntityPresent;
        previous.cold = event.coldUnbound === true && !event.hasLiveEntity && !event.boundEntityPresent;
        if (offer.origin !== event.beacon || !offer.originPublisher ||
            !sameFoundryBeaconPublisher(event,offer.originPublisher) ||
            event.generation !== offer.originGeneration+1 || previous.seenEntity || !previous.cold) {
            delete offer.recoveryDueAt;
        } else if (!offer.recoveryDueAt && !offer.recovery && !previous.sequence) {
            offer.recoveryDueAt = event.atUnixMilli + foundryBeaconCooldown;
        }
        previous.hadBoundLive = previous.hadBoundLive ||
            event.hasLiveEntity && event.boundEntityPresent && !event.hasParent;
        if (previous.hadBoundLive && !event.hasLiveEntity && !previous.retiredSequence) {
            previous.retiredSequence = event.sequence;
            previous.retiredAt = event.atUnixMilli;
            delete foundry.beaconOffers[String(event.beacon)];
            var retired = {epoch:event.epoch,
                generation:event.generation, sequence:event.sequence, at:event.atUnixMilli,
                anchor:offer.anchor, dueAt:event.atUnixMilli + foundryBeaconCooldown};
            if (loadEpoch !== null && previous.receiver) retired.publisher = {admission:event.admission,
                join:event.join, receiver:previous.receiver, loadEpoch:loadEpoch};
            foundry.beaconRetired[String(event.beacon)] = retired;
        }
        previous.sequence = event.sequence;
        previous.at = event.atUnixMilli;
        previous.hasLiveEntity = event.hasLiveEntity;
        beacons[event.source] = previous;
        prepareFoundryBeacons(event.atUnixMilli);
    });
    ctx.on("roi.foundry.voltage", function(event) {
        var owner = player(event), foundry = ctx.state.foundry;
        if (ctx.state.phase !== "foundry" || !owner || foundry.stage !== "voltage" ||
            owner.voltageDeadline && event.atUnixMilli >= owner.voltageDeadline || !fresh(event,"voltage")) return;
        owner.voltage = Math.min(4,(owner.voltage || 0)+1);
        owner.voltageDeadline = event.atUnixMilli + 15000;
    });
    ctx.on("roi.foundry.use.reported", function(event) {
        var owner = player(event), value = ctx.state.foundry;
        if (ctx.state.phase !== "foundry" || value.stage !== "voltage" || !owner ||
            event.nativeAcceptedUse !== true || owner.admission !== event.admission ||
            owner.participant !== event.participant || owner.nativeSource !== event.nativeSource ||
            !/^[a-f0-9]{64}$/.test(event.sourceAdmission) || !/^[a-f0-9]{16}$/.test(event.sourceJoin) ||
            !Number.isSafeInteger(event.serial) || event.serial < 0 || event.serial > 4294967295 ||
            event.sequence !== event.serial + 1 ||
            event.source !== "f-use/" + event.sourceAdmission + "/" + event.sourceJoin ||
            event.use !== event.sourceAdmission + "/" + event.sourceJoin + "/" + ("00000000" + event.serial.toString(16)).slice(-8) ||
            !fresh(event,"foundry-use-reported")) return;
        var uses = value.nativeStationUses || (value.nativeStationUses = {});
        if (uses[key(event.use)]) return;
        var pending = false;
        Object.keys(uses).forEach(function(id) {
            var old = uses[id];
            if (old.status === "pending" && event.atUnixMilli >= old.deadline) {
                old.status = "expired";
                old.reason = "timeout";
            }
            if (old.status === "pending" && old.player === event.player) pending = true;
        });
        if (pending) return; // A second receipt cannot replace the original query/life.
        // This short receipt-time attribution window is reconstruction, not a
        // native interaction timestamp or a voltage/expiry report.
        uses[key(event.use)] = {use:event.use, epoch:event.epoch, player:event.player,
            life:event.playerLife, admission:event.admission, participant:event.participant,
            nativeSource:event.nativeSource, serial:event.serial, sourceAdmission:event.sourceAdmission,
            sourceJoin:event.sourceJoin, atUnixMilli:event.atUnixMilli,
            deadline:event.atUnixMilli + 1200, status:"pending"};
        if (event.nativeChargeCriterion === "22ea417b")
            uses[key(event.use)].nativeChargeCriterion = event.nativeChargeCriterion;
        var history = Object.keys(uses).filter(function(id) { return uses[id].status !== "pending"; });
        history.sort(function(a,b) { return uses[a].atUnixMilli - uses[b].atUnixMilli; });
        while (Object.keys(uses).length > 64 && history.length) delete uses[history.shift()];
    });
    ctx.on("roi.foundry.station.attributed", function(event) {
        var value = ctx.state.foundry, owner = player(event);
        var uses = value && value.nativeStationUses, use = uses && identity(event.use) && uses[key(event.use)];
        if (ctx.state.phase !== "foundry" || value.stage !== "voltage" || !owner || !use || use.status !== "pending" ||
            event.nativeStation !== true || event.nativeNotExpired !== true || !index(event.station,3) || event.atUnixMilli < use.atUnixMilli ||
            event.atUnixMilli >= use.deadline || use.epoch !== event.epoch ||
            use.player !== event.player || use.life !== event.playerLife || use.admission !== event.admission ||
            use.participant !== event.participant || use.nativeSource !== event.nativeSource ||
            owner.admission !== use.admission || owner.participant !== use.participant || owner.nativeSource !== use.nativeSource ||
            event.sourceAdmission !== use.sourceAdmission || event.sourceJoin !== use.sourceJoin ||
            !/^[a-f0-9]{64}$/.test(event.querySourceAdmission) || !/^[a-f0-9]{16}$/.test(event.querySourceJoin) ||
            !fresh(event,"foundry-station-attributed")) return;
        use.status = "attributed";
        use.station = event.station;
        use.attributedAtUnixMilli = event.atUnixMilli;
        use.nativeNotExpired = true;
        use.query = {source:event.source, generation:event.generation, sequence:event.sequence,
            sourceAdmission:event.querySourceAdmission, sourceJoin:event.querySourceJoin};
        // Only the source-qualified ordinary Guardian use path supplies this
        // criterion. It requires native charge_buff, created by four contacts.
        // The native timer and cleanup own expiry; no server voltage counter
        // or per-beacon ownership inference substitutes for that proof.
        if (use.nativeChargeCriterion === "22ea417b") {
            delete owner.voltage;
            delete owner.voltageDeadline;
            chargeFoundryStation(event.station, use.use);
            use.quarter = value.stations[event.station];
            use.depositedAtUnixMilli = event.atUnixMilli;
        }
    });
    ctx.on("roi.foundry.station.use-expired", function(event) {
        var value = ctx.state.foundry, uses = value && value.nativeStationUses;
        var use = uses && identity(event.use) && uses[key(event.use)];
        if (!current(event) || ctx.state.phase !== "foundry" || !use || use.status !== "pending" ||
            event.nativeCancelled !== true || ["timeout","target-lost","source-lost","ambiguous","outside","not-matching"].indexOf(event.reason) < 0) return;
        use.status = "expired";
        use.reason = event.reason;
    });
    // The held-child callback identifies a player, not the original charge.
    // A restored singleton query adds only a bounded attachment observation;
    // it never creates a pickup, assigns an allocation or credits an impact.
    ctx.on("roi.foundry.siva.reported", function(event) {
        var owner = player(event), value = ctx.state.foundry;
        if (ctx.state.phase !== "foundry" || ["voltage","charges"].indexOf(value.stage) < 0 ||
            event.stage !== value.stage || !owner || event.nativeHeldCallback !== true ||
            owner.admission !== event.admission || owner.participant !== event.participant ||
            owner.nativeSource !== event.nativeSource ||
            !/^[a-f0-9]{64}$/.test(event.sourceAdmission) || !/^[a-f0-9]{16}$/.test(event.sourceJoin) ||
            !Number.isSafeInteger(event.serial) || event.serial < 0 || event.serial > 4294967295 ||
            event.sequence !== event.serial + 1 ||
            event.source !== "f-sh/" + event.sourceAdmission + "/" + event.sourceJoin ||
            event.use !== event.sourceAdmission + "/" + event.sourceJoin + "/" + ("00000000" + event.serial.toString(16)).slice(-8) ||
            !fresh(event,"foundry-siva-reported")) return;
        var receipts = value.nativeSivaReceipts || (value.nativeSivaReceipts = {});
        if (receipts[key(event.use)]) return;
        var pending = false;
        Object.keys(receipts).forEach(function(id) {
            var old = receipts[id];
            if (old.status === "pending" && event.atUnixMilli >= old.deadline) {
                old.status = "expired";
                old.reason = "timeout";
            }
            if (old.status === "pending" && old.player === event.player) pending = true;
        });
        if (pending) return;
        receipts[key(event.use)] = {use:event.use, epoch:event.epoch, player:event.player,
            life:event.playerLife, admission:event.admission, participant:event.participant,
            nativeSource:event.nativeSource, sourceAdmission:event.sourceAdmission, sourceJoin:event.sourceJoin,
            serial:event.serial, stage:event.stage, atUnixMilli:event.atUnixMilli,
            deadline:event.atUnixMilli + 1200, status:"pending"};
        var history = Object.keys(receipts).filter(function(id) { return receipts[id].status !== "pending"; });
        history.sort(function(a,b) { return receipts[a].atUnixMilli - receipts[b].atUnixMilli; });
        while (Object.keys(receipts).length > 64 && history.length) delete receipts[history.shift()];
    });
    function sivaReceipt(event) {
        var value = ctx.state.foundry, receipts = value && value.nativeSivaReceipts;
        var receipt = receipts && identity(event.use) && receipts[key(event.use)];
        return current(event) && ctx.state.phase === "foundry" && receipt && receipt.status === "pending" &&
            receipt.epoch === event.epoch && receipt.player === event.player && receipt.life === event.playerLife &&
            receipt.admission === event.admission && receipt.participant === event.participant &&
            receipt.nativeSource === event.nativeSource && receipt.sourceAdmission === event.sourceAdmission &&
            receipt.sourceJoin === event.sourceJoin && receipt.serial === event.serial && receipt.stage === event.stage &&
            event.source === "f-sh/" + receipt.use && event.atUnixMilli >= receipt.atUnixMilli ? receipt : null;
    }
    ctx.on("roi.foundry.siva.observed", function(event) {
        var receipt = sivaReceipt(event), owner = player(event), value = ctx.state.foundry;
        if (!receipt || !owner || value.stage !== receipt.stage || event.atUnixMilli >= receipt.deadline ||
            owner.admission !== receipt.admission || owner.participant !== receipt.participant ||
            owner.nativeSource !== receipt.nativeSource || event.nativeAttachment !== true ||
            event.effectID !== "244e6500" || !index(event.station,3) ||
            !/^[a-f0-9]{64}$/.test(event.querySourceAdmission) || !/^[a-f0-9]{16}$/.test(event.querySourceJoin) ||
            !Array.isArray(event.sequences) || event.sequences.length !== 3 ||
            !event.sequences.every(function(sequence) { return positive(sequence) && sequence <= 4294967295; }) ||
            event.sequence !== event.sequences[event.station] || !positive(event.sampledAtUnixMilli) ||
            event.sampledAtUnixMilli < receipt.atUnixMilli || event.sampledAtUnixMilli > event.atUnixMilli ||
            !fresh(event,"foundry-siva-observed")) return;
        receipt.status = "observed";
        receipt.nativeAttachment = true;
        receipt.effectID = event.effectID;
        receipt.station = event.station;
        receipt.observedAtUnixMilli = event.atUnixMilli;
        receipt.sampledAtUnixMilli = event.sampledAtUnixMilli;
        receipt.query = {source:event.source, generation:event.generation, sequence:event.sequence,
            sequences:event.sequences.slice(), sourceAdmission:event.querySourceAdmission, sourceJoin:event.querySourceJoin};
    });
    ctx.on("roi.foundry.siva.cancelled", function(event) {
        var receipt = sivaReceipt(event);
        if (!receipt || event.nativeCancelled !== true ||
            ["timeout","target-lost","source-lost","ambiguous","outside","not-matching","station-use-priority"].indexOf(event.reason) < 0 ||
            !fresh(event,"foundry-siva-cancelled")) return;
        receipt.status = "cancelled";
        receipt.reason = event.reason;
    });
    ctx.on("roi.foundry.deposit", function(event) {
        var owner = player(event), foundry = ctx.state.foundry;
        if (ctx.state.phase !== "foundry" || !owner || foundry.stage !== "voltage" ||
            owner.voltage !== 4 || event.atUnixMilli >= owner.voltageDeadline || !index(event.station,3) ||
            !fresh(event,"deposit")) return;
        delete owner.voltage;
        delete owner.voltageDeadline;
        chargeFoundryStation(event.station);
    });
    ctx.on("roi.foundry.eater", function(event) {
        var eater = actor(event,"voltage-eater"), foundry = ctx.state.foundry;
        if (ctx.state.phase !== "foundry" || foundry.stage !== "voltage" || !eater || eater.terminal ||
            !index(event.station,3) || !fresh(event,"voltage-eater")) return;
        var previous = foundry.stations[event.station];
        foundry.stations[event.station] = Math.max(0,previous-1);
        if (foundry.stations[event.station] !== previous) foundryStationPosition(event.station);
    });
    ctx.on("roi.foundry.eaters.observed", function(event) {
        var value = ctx.state.foundry;
        if (ctx.state.phase !== "foundry" || value.stage !== "voltage" ||
            !index(event.station,3) || !index(event.count,4) || !fresh(event,"foundry-eaters")) return;
        var monitors = value.nativeEaters || (value.nativeEaters = []);
        var previous = monitors[event.station];
        if (!previous || previous.source !== event.source) {
            // A new simulator/admission must first report an empty station.
            // Rejoining an occupied station cannot steal its voltage twice.
            previous = {source:event.source, count:event.count, armed:event.count === 0};
        } else {
            // Reconstruction: one stored charge per new filtered arrival.
            // Native counts prove the arrival; no retail drain cadence has
            // been recovered, so repeated stationary reports add no drain.
            var before = value.stations[event.station];
            if (previous.armed && event.count > previous.count) {
                value.stations[event.station] = Math.max(0,value.stations[event.station] - (event.count-previous.count));
                if (value.stations[event.station] !== before) foundryStationPosition(event.station);
            }
            if (event.count === 0) previous.armed = true;
            previous.count = event.count;
        }
        previous.sequence = event.sequence;
        monitors[event.station] = previous;
    });
    function sameNativeBossShieldSource(proof, event) {
        return proof && proof.epoch === event.epoch && proof.source === event.source &&
            proof.generation === event.generation && proof.sourceAdmission === event.sourceAdmission &&
            proof.sourceJoin === event.sourceJoin && proof.loadEpoch === event.loadEpoch &&
            event.sequence > proof.sequence && event.atUnixMilli >= proof.at;
    }
    function nativeBossShieldScope(event, domain) {
        if (!/^[a-f0-9]{64}$/.test(event.sourceAdmission) || !/^[a-f0-9]{16}$/.test(event.sourceJoin) ||
            event.sourceJoin === "0000000000000000" || !index(event.loadEpoch,256)) return null;
        return domain + "/" + event.sourceAdmission + "/" + event.sourceJoin + "/" + event.loadEpoch;
    }
    ctx.on("roi.foundry.shield.retired", function(event) {
        var boss = actor(event,"vosik"), scope = nativeBossShieldScope(event,"foundry-shield");
        if (ctx.state.phase !== "foundry" || !boss || boss.terminal || !scope ||
            event.nativeRetirement !== true || event.retired !== true || event.source !== event.actor ||
            event.generation !== event.actorGeneration || !fresh(event,scope)) return;
        if (sameNativeBossShieldSource(boss.foundryShieldPositive,event)) delete boss.foundryShieldPositive;
        if (sameNativeBossShieldSource(boss.foundryShieldDepleted,event)) delete boss.foundryShieldDepleted;
    });
    ctx.on("roi.foundry.shield", function(event) {
        var boss = actor(event,"vosik"), foundry = ctx.state.foundry, scope = nativeBossShieldScope(event,"foundry-shield");
        if (ctx.state.phase !== "foundry" || !boss || boss.terminal || event.nativeShield !== true ||
            event.retired !== false || event.source !== event.actor || event.generation !== event.actorGeneration ||
            !index(event.shieldCode,16) || event.depleted !== (event.shieldCode === 0) ||
            !scope || !fresh(event,scope)) return;
        var interior = event.shieldCode > 0 && event.shieldCode < 15;
        var proof = {epoch:event.epoch, source:event.source, generation:event.generation,
            sourceAdmission:event.sourceAdmission, sourceJoin:event.sourceJoin, loadEpoch:event.loadEpoch,
            sequence:event.sequence, at:event.atUnixMilli};
        if (foundry.stage === "charges" && event.selectiveOnlyPublished === true) {
            if (interior) {
                boss.foundryShieldPositive = proof;
                boss.boundWitness = true;
                boss.retired = false;
            } else if (event.depleted && sameNativeBossShieldSource(boss.foundryShieldPositive,event)) {
                // Native selective-shield damage is independently reported by
                // this exact bound boss. Per-charge identity remains separate;
                // waiting for an invented impact receipt would be circular.
                boss.foundryShieldDepleted = proof;
                delete boss.foundryShieldPositive;
                foundry.stage = "damage";
                delete foundry.refillAt;
                delete foundry.refillLeg;
                emit("foundry-damage");
            }
        } else if (foundry.stage === "damage" && event.shieldCode > 0 &&
            (interior || Number.isInteger(event.bodyCode) && event.bodyCode > 0 && event.bodyCode < 15) &&
            sameNativeBossShieldSource(boss.foundryShieldDepleted,event)) {
            // Enabled-but-unbound F2 falls back to full vitality. Require a
            // current interior getter instead of treating full/default as regen.
            delete boss.foundryShieldDepleted;
            foundry.stage = "voltage";
            foundry.stations = [0,0,0];
            foundry.impacts = 0;
            for (var station = 0; station < 3; station++) foundryStationPosition(station);
            emit("foundry-shield");
            prepareFoundryBeacons(event.atUnixMilli);
        }
    });
    ctx.on("roi.foundry.refill.feedback", function(event) {
        var foundry = ctx.state.foundry;
        if (ctx.state.phase !== "foundry" || foundry.stage !== "charges" || ctx.state.phaseCleared ||
            foundry.refillAt || event.source !== "foundry-spinner-motion" ||
            !foundry.stations.every(function(quarter) { return quarter === 4; }) ||
            event.round !== (foundry.refillCycle || 0) || event.leg !== (foundry.refillLeg || "full") ||
            !fresh(event,"foundry-spinner-motion")) return;
        if (event.leg === "lower") {
            foundry.refillLeg = "raise";
            emit("foundry-refill-raise");
        } else {
            // The installed 8-drop graph and its separate retirement timers
            // run on native simulation time. This wall-clock interval is a
            // recovery policy and conveys no retirement or impact evidence.
            foundry.refillAt = event.atUnixMilli + 90000;
        }
    });
    ctx.on("roi.vosik.charges", function(event) {
        var value = ctx.state.vosik;
        if (ctx.state.phase !== "nest-boss" || value.stage !== "charges" || !positive(event.batch) ||
            event.batch !== value.batch + 1) return;
        if (event.nativePlan === true && (event.round !== value.round || value.chargePlan ||
            !positive(event.deadline) || event.deadline <= event.atUnixMilli ||
            event.layout !== vosikChargeLayout(event.batch))) return;
        if (!fresh(event,"vosik-charges")) return;
        value.batch = event.batch;
        value.batchImpacts = {};
        if (event.nativePlan === true) {
            value.nativeCadence = true;
            value.chargePlan = {epoch:event.epoch, round:event.round, batch:event.batch,
                layout:event.layout, deadline:event.deadline};
        }
        emit("vosik-charges",event.nativePlan === true ? event.deadline : undefined);
    });
    ctx.on("roi.vosik.dispenser.active", function(event) {
        var value = ctx.state.vosik, plan = value && value.chargePlan;
        if (ctx.state.phase !== "nest-boss" || value.stage !== "charges" || !plan || plan.activatedAt ||
            event.source !== "vosik-dispenser" || event.epoch !== plan.epoch || event.round !== plan.round ||
            event.batch !== plan.batch || event.layout !== plan.layout || !fresh(event,"vosik-dispenser-active")) return;
        plan.activatedAt = event.atUnixMilli;
        // The native dispenser owns its authored three-second spawn action.
        // Retail's short collection cadence assumes several simultaneous
        // carriers. Preserve that cadence for a fireteam, but give the same
        // explicit one-player compatibility path as the detached outer shield
        // enough time to collect and throw a real charge.
        value.dispenserDeadline = event.atUnixMilli + (soloRoster() ? 45000 : 23000);
    });
    ctx.on("roi.vosik.monitor", function(event) {
        var value = ctx.state.vosik;
        if (ctx.state.phase !== "nest-boss" || value.stage !== "charges" ||
            !index(event.monitor,15) || !positive(event.deadline) || event.deadline <= event.atUnixMilli ||
            !fresh(event,"vosik-monitor")) return;
        value.monitor = event.monitor;
        value.monitorDeadline = event.deadline;
        emit("vosik-monitor-" + event.monitor);
    });
    ctx.on("roi.vosik.monitor.destroyed", function(event) {
        var value = ctx.state.vosik;
        if (ctx.state.phase !== "nest-boss" || value.monitor !== event.monitor ||
            event.atUnixMilli >= value.monitorDeadline || event.nativeTerminal !== true ||
            !fresh(event,"vosik-monitor-destroyed")) return;
        delete value.monitor;
        delete value.monitorDeadline;
        if (value.chargePlan && value.chargePlan.activatedAt) {
            delete value.chargePlan;
            emit("vosik-monitor-cleared");
        }
    });
    ctx.on("roi.vosik.shield", function(event) {
        var value = ctx.state.vosik, boss = actor(event,"vosik");
        if (ctx.state.phase !== "nest-boss" || !boss || boss.terminal || value.stage !== "charges") return;
        if (event.nativeShield === true) {
            var scope = nativeBossShieldScope(event,"vosik-shield");
            if (!scope || event.source !== event.actor || event.generation !== event.actorGeneration ||
                !value.chargePlan || value.chargePlan.round !== value.round ||
                event.retired !== false || event.selectiveOnlyPublished !== true ||
                !index(event.shieldCode,16) || event.depleted !== (event.shieldCode === 0) ||
                !fresh(event,scope)) return;
            var previous = boss.vosikShieldPositive;
            if (event.shieldCode > 0 && event.shieldCode < 15) {
                applyPendingVosikImpacts(event,value,boss,previous);
                boss.vosikShieldPositive = {epoch:event.epoch, source:event.source,
                    generation:event.generation, sourceAdmission:event.sourceAdmission, sourceJoin:event.sourceJoin,
                    loadEpoch:event.loadEpoch, sequence:event.sequence, at:event.atUnixMilli, round:value.round,
                    code:event.shieldCode};
                boss.boundWitness = true;
                boss.retired = false;
                return;
            }
            if (!event.depleted || !sameNativeBossShieldSource(previous,event) ||
                previous.round !== value.round) return;
            applyPendingVosikImpacts(event,value,boss,previous);
            // The installed shield's aggregate has physically depleted. An
            // individual projectile count still requires an attributed hit.
            delete boss.vosikShieldPositive;
        } else if (value.impacts < 9 || event.depleted !== true || !fresh(event,"vosik-shield")) return;
        value.stage = "damage";
        delete value.chargePlan;
        delete value.dispenserDeadline;
        delete value.monitor;
        delete value.monitorDeadline;
        if (event.nativeShield === true) value.damageDeadline = event.atUnixMilli + 20000;
        emit("vosik-damage");
    });
    ctx.on("roi.vosik.shield.retired", function(event) {
        var boss = actor(event,"vosik"), scope = nativeBossShieldScope(event,"vosik-shield");
        if (ctx.state.phase !== "nest-boss" || !boss || !scope || event.source !== event.actor ||
            event.generation !== event.actorGeneration || event.nativeRetirement !== true ||
            event.retired !== true || !fresh(event,scope)) return;
        if (sameNativeBossShieldSource(boss.vosikShieldPositive,event)) delete boss.vosikShieldPositive;
    });
    function offerNativeVosikRooms(value, boundary, now) {
        if (value.nativeFightStarted !== true || value.nativeCadence !== true || now >= boundary + 14000) return;
        var rooms = [];
        for (var offset = 0; offset < 4 && rooms.length < 2; offset++) {
            var room = (value.round + offset) % 4;
            if (value.usedRooms.indexOf(room) < 0) rooms.push(room);
        }
        if (!rooms.length) return;
        value.stage = "density";
        value.activeRooms = rooms;
        value.closedRooms = [];
        // The source countdown supplies the duration. This is only an
        // offer clock until the authored protection/cutoff path is bound.
        value.densityDeadline = boundary + 14000;
        value.nativeDensityOffer = {round:value.round, deadline:value.densityDeadline};
        emit("vosik-density-offer",value.densityDeadline);
    }
    ctx.on("roi.vosik.density", function(event) {
        var value = ctx.state.vosik;
        if (ctx.state.phase !== "nest-boss" || value.nativeDensityOffer ||
            value.stage === "density" || ctx.state.phaseCleared ||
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

    ctx.on("roi.siege.intro.retired", function(event) {
        if (ctx.state.phase !== "horizon-cinematic" || event.nativeRetired !== true ||
            !fresh(event,"siege-intro-retired")) return;
        completePhase();
        nextPhase();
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
    ctx.on("roi.siege.parts-captain.terminal", function(event) {
        var value = ctx.state.siege, source = "89ee93a7:1:54", old = ctx.state.actors[key(source)];
        if (ctx.state.phase !== "horizon" || value.stage !== "repair" || event.source !== source ||
            event.nativeTerminal !== true || event.atUnixMilli >= value.deadline || old ||
            !fresh(event,"siege-parts-captain-terminal")) return;
        ctx.state.actors[key(source)] = {generation:event.generation, kind:"parts-captain", terminal:true};
        emit("siege-parts");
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
    ctx.on("roi.siege.part-lost", function(event) {
        var item = pickup(event);
        if (ctx.state.phase !== "horizon" || ctx.state.siege.stage !== "repair" ||
            !item || item.kind !== "part" || event.nativeBoundDeath !== true || !fresh(event,"siege-part-lost")) return;
        fail("siege-part-lost");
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
    ctx.on("roi.containment.vent.observed", function(event) {
        var value = ctx.state.containment;
        if (!current(event) || ctx.state.phase !== "guard" || ctx.state.phaseCleared ||
            !index(event.node,7) || event.round !== value.round || !value.targets ||
            value.targets.indexOf(event.node) < 0 || value.nodes[key(event.node)] ||
            event.source !== "c51f1499:4:" + (41 + 2*event.node) ||
            !positive(event.generation) || event.generation > 2147483647 ||
            !positive(event.sequence) || event.sequence > 4294967295 ||
            typeof event.hasLiveEntity !== "boolean" || !index(event.loadEpoch,256) ||
            !/^[a-f0-9]{64}$/.test(event.sourceAdmission) || !/^[a-f0-9]{16}$/.test(event.sourceJoin) ||
            event.sourceJoin === "0000000000000000") return;
        if (!value.nativeVents) value.nativeVents = {};
        var id = key(event.node), previous = value.nativeVents[id];
        if (previous && event.generation < previous.generation) return;
        var same = previous && event.generation === previous.generation &&
            event.sourceAdmission === previous.sourceAdmission && event.sourceJoin === previous.sourceJoin &&
            event.loadEpoch === previous.loadEpoch;
        if (same && (previous.dead || event.sequence <= previous.sequence || event.atUnixMilli < previous.at)) return;
        if (!event.hasLiveEntity && !same) return;
        // A getter on an explicitly bound dead vent is target evidence. The
        // original charge and applied-damage cause require separate receipts.
        value.nativeVents[id] = {source:event.source, generation:event.generation,
            sequence:event.sequence, at:event.atUnixMilli, dead:!event.hasLiveEntity,
            liveSequence:event.hasLiveEntity ? event.sequence : previous.liveSequence,
            sourceAdmission:event.sourceAdmission, sourceJoin:event.sourceJoin, loadEpoch:event.loadEpoch};
    });
    ctx.on("roi.containment.node", function(event) {
        var value = ctx.state.containment, item = held(event,"charge");
        // Native vent identities are seven distinct authored targets. The
        // source adapter selects this round's actual 2/3/7 target set.
        if (ctx.state.phase !== "guard" || !item || item.containmentRound !== value.round || !value.targets || value.targets.indexOf(event.node) < 0 ||
            value.nodes[key(event.node)] ||
            event.round !== value.round || event.nativeImpact !== true || !fresh(event,"containment-node")) return;
        value.nodes[key(event.node)] = true;
        consume(event,item);
        if (value.round === 2 && Object.keys(value.nodes).length === 3) emit("aksis-containment-refill-3");
        if (value.round === 2 && Object.keys(value.nodes).length === 6) emit("aksis-containment-refill-1");
        if (Object.keys(value.nodes).length === [2,3,7][value.round]) {
            value.round++;
            value.nodes = {};
            delete value.targets;
            delete value.nativeVents;
            if (value.round === 3) {
                value.stage = "cleared";
                emit("aksis-containment-clear");
                completePhase();
            } else emit("aksis-containment-round-" + value.round);
        }
    });
    ctx.on("roi.containment.object.observed", function(event) {
        var value = ctx.state.containment;
        if (!current(event) || ctx.state.phase !== "guard" || !ctx.state.phaseCleared || value.stage !== "cleared" ||
            event.source !== "c51f1499:4:1" || !positive(event.generation) || !positive(event.sequence) ||
            typeof event.admission !== "string" || !/^[a-f0-9]{64}$/.test(event.admission) ||
            typeof event.join !== "string" || !/^[a-f0-9]{16}$/.test(event.join) ||
            typeof event.hasLiveEntity !== "boolean" || typeof event.boundEntityPresent !== "boolean") return;
        var previous = value.nativeBossObject;
        if (!previous || previous.epoch !== event.epoch || previous.generation !== event.generation ||
            previous.admission !== event.admission || previous.join !== event.join) {
            previous = {source:event.source, epoch:event.epoch, generation:event.generation,
                admission:event.admission, join:event.join, sequence:0, hadLiveEntity:false};
        }
        if (event.sequence <= previous.sequence || event.atUnixMilli < (previous.atUnixMilli || 0)) return;
        previous.hadLiveEntity = previous.hadLiveEntity || event.hasLiveEntity && event.boundEntityPresent;
        previous.boundDead = previous.hadLiveEntity && !event.hasLiveEntity && event.boundEntityPresent;
        previous.sequence = event.sequence;
        previous.atUnixMilli = event.atUnixMilli;
        value.nativeBossObject = previous;
    });
    ctx.on("roi.containment.boss-shot", function(event) {
        var value = ctx.state.containment, witness = value && value.nativeBossObject;
        if (ctx.state.phase !== "guard" || !ctx.state.phaseCleared || value.stage !== "cleared" ||
            !witness || !witness.boundDead || event.nativeBoundDeath !== true ||
            event.source !== witness.source || event.generation !== witness.generation || event.sequence !== witness.sequence ||
            event.admission !== witness.admission || event.join !== witness.join || event.epoch !== witness.epoch ||
            event.atUnixMilli !== witness.atUnixMilli || !fresh(event,"containment-boss-shot")) return;
        nextPhase();
    });
    ctx.on("roi.aksis.empowered", function(event) {
        var value = ctx.state.aksis, assignment = value && value.empowermentAssignments && value.empowermentAssignments[String(event.revision)];
        if (ctx.state.phase !== "guard-boss" || !assignment || assignment.status !== "prepared" ||
            assignment.epoch !== ctx.state.sceneEpoch || event.nativePublished !== true || !positive(event.revision) ||
            event.revision !== value.empowermentRevision + 1 || !Array.isArray(assignment.players) ||
            assignment.players.length < 1 || assignment.players.length > 3 || !Array.isArray(event.players) ||
            event.players.length !== assignment.players.length ||
            !event.players.every(function(target,position) {
                var expected = assignment.players[position], person = target && identity(target.id) && ctx.state.players[key(target.id)];
                return person && person.connected && person.alive && target.id === expected.id && target.life === expected.life &&
                    target.admission === expected.admission && target.participant === expected.participant &&
                    person.life === target.life && person.admission === target.admission && person.participant === target.participant;
            }) || !fresh(event,"aksis-empowered")) return;
        assignment.status = "published";
        value.empowermentRevision = event.revision;
        Object.keys(ctx.state.players).forEach(function(id) { delete ctx.state.players[id].empoweredRevision; });
        event.players.forEach(function(target) { ctx.state.players[key(target.id)].empoweredRevision = event.revision; });
    });
    ctx.on("roi.aksis.teleport", function(event) {
        var value = ctx.state.aksis;
        if (ctx.state.phase !== "guard-boss" || ["charges","damage"].indexOf(value.stage) < 0 ||
            value.stun >= 3 ||
            value.stage === "charges" && value.impacts < 3 || !index(event.position,4) ||
            !positive(event.deadline) || event.deadline <= event.atUnixMilli ||
            value.empowermentRevision <= Math.max(value.stunnedRevision || 0,value.expiredEmpowermentRevision || 0) ||
            !fresh(event,"aksis-teleport")) return;
        value.stage = "teleport";
        value.position = event.position;
        value.stunDeadline = event.deadline;
        emit("aksis-teleport-" + event.position);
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
        prepareEmpowerment();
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
            event.nativeOccupancy !== true || event.cycle !== value.cycle || event.source !== "native-aksis-pillar" ||
            !identity(event.participant) || !identity(owner.nativeSource) || !/^[a-f0-9]{64}$/.test(event.admission) ||
            owner.admission !== event.admission || owner.participant !== event.participant ||
            !/^[a-f0-9]{64}$/.test(event.sourceAdmission) || !/^[a-f0-9]{16}$/.test(event.sourceJoin) ||
            !positive(event.challenge) || event.challenge > 2147483647 || event.generation !== event.challenge ||
            typeof event.inside !== "boolean" || !positive(event.expiresAtUnixMilli) ||
            event.expiresAtUnixMilli <= event.atUnixMilli || event.expiresAtUnixMilli > value.densityDeadline ||
            event.expiresAtUnixMilli - event.atUnixMilli > 1750 ||
            !fresh(event,"aksis-pillar")) return;
        owner.safePillar = event.inside === true ? event.pillar : null;
        owner.nativePillarSample = {epoch:event.epoch, cycle:event.cycle, life:event.playerLife,
            admission:event.admission, participant:event.participant, pillar:event.pillar, inside:event.inside,
            challenge:event.challenge, sequence:event.sequence, sourceAdmission:event.sourceAdmission,
            sourceJoin:event.sourceJoin, at:event.atUnixMilli, expires:event.expiresAtUnixMilli};
    });
    ctx.on("roi.boss.damage", function(event) {
        var boss = actor(event), phase = ctx.state.phase;
        var aksis = ctx.state.aksis;
        var vulnerable = phase === "foundry" && ctx.state.foundry.stage === "damage" ||
            phase === "nest-boss" && ctx.state.vosik.stage === "damage" &&
                (!positive(ctx.state.vosik.damageDeadline) || event.atUnixMilli < ctx.state.vosik.damageDeadline) ||
            phase === "guard-boss" &&
                (aksis.stage === "damage" && (!positive(aksis.damageDeadline) || event.atUnixMilli < aksis.damageDeadline) ||
                 aksis.stage === "final-stand" && event.atUnixMilli < aksis.finalDeadline);
        var expectedKind = phase === "guard-boss" ? "aksis" : "vosik";
        if (!boss || boss.kind !== expectedKind || boss.terminal || !vulnerable || event.nativeDamage !== true ||
            typeof event.health !== "number" || event.health < 0 || phase === "guard-boss" && event.health === 0 ||
            event.health >= boss.health ||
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
        prepareEmpowerment();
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
        if (phase === "foundry") {
            prepareFoundryBeacons(event.atUnixMilli);
            var foundry = ctx.state.foundry;
            if (foundry.stage === "charges" && foundry.refillAt && event.atUnixMilli >= foundry.refillAt &&
                foundry.stations.every(function(quarter) { return quarter === 4; })) {
                delete foundry.refillAt;
                foundry.refillCycle = (foundry.refillCycle || 0) + 1;
                foundry.refillLeg = "lower";
                emit("foundry-refill-lower");
            }
            [ctx.state.foundry.nativeStationUses,ctx.state.foundry.nativeSivaReceipts].forEach(function(uses) {
                if (uses) Object.keys(uses).forEach(function(id) {
                    var use = uses[id];
                    if (use.status === "pending" && event.atUnixMilli >= use.deadline) {
                        use.status = "expired";
                        use.reason = "timeout";
                    }
                });
            });
        }
        if (phase === "horizon" && ctx.state.siege.stage === "repair" && event.atUnixMilli >= ctx.state.siege.deadline) {
            fail("siege-self-destruct");
        } else if (phase === "nest-boss") {
            var vosik = ctx.state.vosik;
            if (ctx.state.phaseCleared) return;
            if (vosik.stage === "charges" && vosik.dispenserDeadline && event.atUnixMilli >= vosik.dispenserDeadline) {
                // One ordinary monitor per actual active dispenser batch.
                // Keep retail's eight-second panel for a fireteam. A solo
                // player has to finish the charge carry before turning and
                // damaging the panel, so the compatibility path gets a
                // bounded twenty-second window; the native panel must still
                // be destroyed with ordinary damage.
                vosik.monitor = (vosik.batch - 1) % 15;
                vosik.monitorDeadline = vosik.dispenserDeadline + (soloRoster() ? 20000 : 8000);
                delete vosik.dispenserDeadline;
                emit("vosik-monitor-" + vosik.monitor);
            }
            if (vosik.monitorDeadline && event.atUnixMilli >= vosik.monitorDeadline) {
                // A missed monitor forces density rather than a synthetic kill.
                var monitorBoundary = vosik.monitorDeadline;
                vosik.monitorFailed = true;
                vosik.stage = "await-density";
                delete vosik.monitor;
                delete vosik.monitorDeadline;
                if (vosik.chargePlan) emit("vosik-await-density");
                delete vosik.chargePlan;
                offerNativeVosikRooms(vosik,monitorBoundary,event.atUnixMilli);
                return;
            }
            if (vosik.stage === "damage" && vosik.damageDeadline && event.atUnixMilli >= vosik.damageDeadline) {
                var damageBoundary = vosik.damageDeadline;
                vosik.stage = "await-density";
                delete vosik.damageDeadline;
                emit("vosik-await-density");
                offerNativeVosikRooms(vosik,damageBoundary,event.atUnixMilli);
                return;
            }
            if (vosik.stage !== "density" || event.atUnixMilli < vosik.densityDeadline) return;
            if (vosik.nativeDensityOffer) {
                // A deadline alone cannot grant survival, a death, or rearm.
                // Keep the offer identity for reconciling actual room evidence.
                vosik.stage = "await-density-outcome";
                delete vosik.densityDeadline;
                delete vosik.nativeRoomQueryDeadline;
                emit("vosik-density-withdraw");
                return;
            }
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
            if (aksis.stage === "teleport" && event.atUnixMilli >= aksis.stunDeadline) {
                ROIRaidAksisSchedule.beginMissedStunDensity(ctx,event,{key:key,emit:emit});
            }
            if (aksis.stage === "final-stand" && event.atUnixMilli >= aksis.finalDeadline) { fail("aksis-final-stand"); return; }
            if (aksis.stage !== "density") return;
            // One source simulator samples the party serially. Protection is
            // bounded by each original receipt's frozen expiry, not by entry
            // alone or a later roster's longer sampling allowance.
            var cutoff = Math.min(event.atUnixMilli,aksis.densityDeadline);
            Object.keys(ctx.state.players).forEach(function(id) {
                var owner = ctx.state.players[id], sample = owner.nativePillarSample;
                if (!sample || sample.epoch !== ctx.state.sceneEpoch || sample.cycle !== aksis.cycle ||
                    sample.life !== owner.life || sample.admission !== owner.admission ||
                    sample.participant !== owner.participant || sample.inside !== true ||
                    sample.pillar !== owner.safePillar || sample.expires < cutoff) owner.safePillar = null;
            });
            if (event.atUnixMilli < aksis.densityDeadline) return;
            var used = [], safe = 0;
            Object.keys(ctx.state.players).forEach(function(id) {
                var owner = ctx.state.players[id];
                if (!owner.alive || !owner.connected) return;
                if (index(owner.safePillar,4) && aksis.usedPillars.indexOf(owner.safePillar) < 0) {
                    safe++;
                    if (used.indexOf(owner.safePillar) < 0) used.push(owner.safePillar);
                } else { clearHands(id.slice(3),owner); owner.alive = false; }
                delete owner.safePillar;
                delete owner.nativePillarSample;
            });
            aksis.usedPillars = aksis.usedPillars.concat(used);
            if (!safe) { fail("aksis-density"); return; }
            used.forEach(function(pillar) { emit("aksis-pillar-used-" + pillar); });
            aksis.stage = "charges";
            aksis.impacts = 0;
            aksis.empowermentReady = false;
            aksis.stun = 0;
            aksis.cycle++;
            delete aksis.densityDeadline;
            emit("aksis-rearm-" + (aksis.cycle % 3));
        }
    });
    ROIRaidAksisSchedule.install(ctx,{key:key,emit:emit});
})
