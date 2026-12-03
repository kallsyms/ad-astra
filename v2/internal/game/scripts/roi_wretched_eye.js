(function(ctx) {
    var common = AuthoredStrikeCommon;
    var outside = ["sq_oath_outside", "sq_oath_outside_2", "sq_oath_outside_b_3"];
    var guards = ["sq_oath_room5", "sq_oath_room5_1", "sq_oath_room5_2"];
    var nodeGroups = {a:"bunker", b:"bunker", c:"bunker", d:"silos", e:"silos", f:"silos"};

    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
    function objective(phase, id) {
        ctx.state.phase = phase;
        ctx.emit("objective.activate", {id:id});
    }
    function nodeComplete(letter) { return ctx.state.nodes[letter] === true; }
    function allNodes(letters) { return letters.every(nodeComplete); }
    function nodeEligible(name) {
        var match = /^node-([a-f])$/.exec(name);
        if (!match || nodeGroups[match[1]] !== ctx.state.scene || ctx.state.nodes[match[1]]) return null;
        if (ctx.state.scene === "bunker" && ctx.state.phase !== "bunker-nodes" ||
            ctx.state.scene === "silos" && ctx.state.phase !== "silo-nodes") return null;
        if (ctx.state.scene === "bunker" && match[1] !== "a" && !ctx.state.outerOpen) return null;
        return match[1];
    }
    function earnNode(letter) {
        ctx.state.nodes[letter] = true;
        if (ctx.state.scene === "bunker") {
            effect("restore-bunker");
            updateBunker();
        } else {
            ctx.emit("objective.activate", {id:"silo-nodes"});
            updateSilos();
        }
    }
    function outsideClear() { return outside.every(function(name) { return ctx.state.cleared[name] === true; }); }
    function guardsClear() { return guards.every(function(name) { return ctx.state.cleared[name] === true; }); }

    function refreshBunker() {
        effect("restore-bunker");
        if (!ctx.state.bunkerComplete && !outsideClear()) effect("bunker-outside");
        if (ctx.state.outerOpen && !ctx.state.bunkerComplete && !allNodes(["a", "b", "c"])) effect("bunker-inside");
        if (ctx.state.bunkerComplete) objective("travel-silos", "silos");
        else if (allNodes(["a", "b", "c"])) {
            objective("midboss", "midboss");
            effect("midboss");
        } else objective("bunker-nodes", "bunker-nodes");
    }
    function refreshSilos() {
        effect("restore-silos");
        effect("silo-main");
        effect("silo-side");
        if (!guardsClear()) effect("boss-guards");
        if (!allNodes(["d", "e", "f"])) objective("silo-nodes", "silo-nodes");
        else if (!ctx.state.bossRoom || !guardsClear()) objective("boss-room", "boss-room");
        else armScan();
    }
    function armScan() {
        if (ctx.state.phase === "scan" || ctx.state.phase === "kovik") return;
        objective("scan", "scan");
        effect("arm-scan");
    }
    function enterCurrentScene() {
        if (ctx.state.scene === "bridge") {
            objective("approach", "approach");
            effect("bridge");
        } else if (ctx.state.scene === "bunker") refreshBunker();
        else if (ctx.state.scene === "silos" && ctx.state.bunkerComplete) refreshSilos();
    }
    function updateBunker() {
        if (ctx.state.scene !== "bunker" || ctx.state.phase !== "bunker-nodes") return;
        if (nodeComplete("a") && outsideClear() && !ctx.state.outerOpen) {
            ctx.state.outerOpen = true;
            effect("bunker-inside");
        }
        if (ctx.state.outerOpen && allNodes(["a", "b", "c"])) {
            objective("midboss", "midboss");
            effect("midboss");
        } else ctx.emit("objective.activate", {id:"bunker-nodes"});
    }
    function updateSilos() {
        if (ctx.state.scene !== "silos" || !ctx.state.bunkerComplete) return;
        if (ctx.state.phase === "silo-nodes" && allNodes(["d", "e", "f"])) {
            objective("boss-room", "boss-room");
            effect("restore-silos");
        }
        if (ctx.state.phase === "boss-room" && ctx.state.bossRoom && guardsClear()) armScan();
    }
    function finishBoss() {
        if (ctx.state.phase !== "kovik" || !common.actorDead(ctx.state, "kovik")) return;
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        effect("finished");
        ctx.emit("activity.complete", {id:"wretched-eye"});
        // The final award commits before this object becomes collectible.
        effect("hoard");
    }
    function bossHealth(health) {
        if (ctx.state.phase !== "kovik" || health === null || health <= 0) return;
        // Three finite cohorts and quarter-health relocations are reconstruction
        // policy. Source routes point to four authored Kovik firing areas.
        [11, 7, 3].forEach(function(threshold, index) {
            if (health <= threshold && ctx.state.bossRoute < index + 2) {
                ctx.state.bossRoute = index + 2;
                effect("boss-route-" + (index + 2));
            }
        });
        [10, 5].forEach(function(threshold, index) {
            if (health <= threshold && ctx.state.bossWave < index + 2) {
                ctx.state.bossWave = index + 2;
                effect("boss-wave-" + (index + 2));
            }
        });
        if (health <= 3 && !ctx.state.ogreEnraged) {
            ctx.state.ogreEnraged = true;
            effect("ogre-enrage");
        }
    }

    ctx.on("activity.ready", function() {
        if (ctx.state.ready) return;
        common.initialize(ctx.state);
        ctx.state.ready = true;
        ctx.state.nodes = {};
        ctx.state.nodeLives = {};
        ctx.state.cleared = {};
        ctx.state.outerOpen = false;
        ctx.state.bunkerComplete = false;
        ctx.state.bossRoom = false;
        objective("approach", "approach");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (!ctx.state.ready || ctx.state.completed || ctx.state.interrupted ||
            event.epoch !== ctx.state.sceneEpoch || event.observationEpoch !== ctx.state.observationEpoch ||
            event.id === ctx.state.scene) return;
        common.enterScene(ctx.state, event.id);
        ctx.state.nodeLives = {};
        enterCurrentScene();
    });
    ctx.on("strike.squad", function(event) {
        if (!common.observeSquad(ctx, event)) return;
        ctx.state.cleared[event.name] = true;
        updateBunker();
        updateSilos();
    });
    ctx.on("roi.node.scope", function(event) {
        if (typeof event.scope !== "string" || event.scope === ctx.state.nativeNodeScope) return;
        ctx.state.nativeNodeScope = event.scope;
        ctx.state.nativeNodeScopeRevision = (ctx.state.nativeNodeScopeRevision || 0) + 1;
        ctx.state.nativeNodeLives = {};
    });
    ctx.on("roi.node.sample", function(event) {
        if (!common.accept(ctx.state, event) || !event.scope || event.scope !== ctx.state.nativeNodeScope ||
            event.scopeRevision !== ctx.state.nativeNodeScopeRevision ||
            !Number.isInteger(event.generation) || event.generation <= 0 ||
            !Number.isInteger(event.sequence) || event.sequence <= 0 ||
            typeof event.hasLiveEntity !== "boolean" || typeof event.boundEntityPresent !== "boolean") return;
        var letter = nodeEligible(event.name);
        if (!letter) return;
        var lives = ctx.state.nativeNodeLives || (ctx.state.nativeNodeLives = {});
        var previous = lives[event.name];
        if (previous && previous.generation === event.generation && event.sequence <= previous.sequence) return;
        if (event.hasLiveEntity && event.boundEntityPresent) {
            lives[event.name] = {generation:event.generation, sequence:event.sequence};
            return;
        }
        // This narrow producer describes installed817c2435 retiring after its
        // zero-vitality death request. It requires a fresh, requested positive
        // in the same authenticated map/player life and published generation.
        // Generic missing F4 getters retain their existing nonterminal meaning.
        if (event.hasLiveEntity || event.boundEntityPresent || !previous || previous.generation !== event.generation) return;
        ctx.state.nativeNodeRetirements = ctx.state.nativeNodeRetirements || {};
        ctx.state.nativeNodeRetirements[letter] = {scope:event.scope, generation:event.generation,
            liveSequence:previous.sequence, retiredSequence:event.sequence};
        earnNode(letter);
    });
    ctx.on("strike.object", function(event) {
        var object = common.observeObject(ctx.state, event);
        if (!object) return;
        if (event.name === "ogre-scan") {
            if (ctx.state.scene !== "silos" || ctx.state.phase !== "scan" || !object.interactionAccepted) return;
            ctx.state.bossRoute = 1;
            ctx.state.bossWave = 1;
            ctx.state.ogreEnraged = false;
            objective("kovik", "kovik");
            effect("boss");
            effect("boss-wave-1");
            return;
        }
        var letter = nodeEligible(event.name);
        if (!letter) return;
        var live = ctx.state.nodeLives[event.name];
        if (object.hasLiveEntity && !object.boundDead) {
            ctx.state.nodeLives[event.name] = {generation:object.authorityGeneration, sequence:object.sequence};
            return;
        }
        // An unbound getter, failed allocation, stale life or first zero is
        // insufficient. Each selected node must have existed in this attempt.
        if (!live || live.generation !== object.authorityGeneration ||
            live.sequence >= object.sequence || object.hasLiveEntity || !object.boundDead) return;
        earnNode(letter);
    });
    ctx.on("strike.monitor", function(event) {
        if (!common.accept(ctx.state, event) || event.name !== "boss-room" ||
            ctx.state.scene !== "silos" || !Number.isInteger(event.sequence) || event.sequence <= 0 ||
            !Number.isInteger(event.count) || event.count <= 0 || !allNodes(["d", "e", "f"])) return;
        ctx.state.bossRoom = true;
        updateSilos();
    });
    ctx.on("strike.actor", function(event) {
        var health = common.observeActor(ctx.state, event);
        if (event.name === "midboss" && ctx.state.phase === "midboss" && common.actorDead(ctx.state, "midboss")) {
            ctx.state.bunkerComplete = true;
            objective("travel-silos", "silos");
            effect("restore-bunker");
        } else if (event.name === "kovik") {
            finishBoss();
            bossHealth(health);
        }
    });
    ctx.on("strike.actor.killed", function(event) {
        if (event.name === "midboss" && ctx.state.phase === "midboss") {
            common.observeKill(ctx.state, event);
            if (common.actorDead(ctx.state, "midboss")) {
                ctx.state.bunkerComplete = true;
                objective("travel-silos", "silos");
                effect("restore-bunker");
            }
        } else if (event.name === "kovik" && ctx.state.phase === "kovik") {
            common.observeKill(ctx.state, event);
            finishBoss();
        }
    });
    ctx.on("strike.observation.restarted", function() {
        if (!ctx.state.ready) return;
        common.restartObservations(ctx.state);
        ctx.state.nodeLives = {};
    });
    ctx.on("combat.report", function(event) {
        if (!ctx.state.ready || ctx.state.completed) return;
        if (MissionCommon.isCheckpointWipe(event)) MissionCommon.interruptCheckpoint(ctx.state, event);
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.ready || ctx.state.completed || !ctx.state.interrupted ||
            event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch + 1 ||
            !MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
        ctx.state.sceneEpoch = event.epoch;
        ctx.state.nodeLives = {};
        if (ctx.state.scene === "silos") {
            ctx.state.bossRoom = false;
            guards.forEach(function(name) { delete ctx.state.cleared[name]; });
        }
        enterCurrentScene();
    });
    ctx.on("player.respawned", function(event) {
        if (event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        if (ctx.state.interrupted) {
            MissionCommon.finishCheckpointCancellation(ctx.state, event);
            ctx.state.interrupted = false;
            common.restartObservations(ctx.state);
            ctx.state.nodeLives = {};
        }
        // An unchanged native F4 does not report another live getter when only
        // the player respawns. Re-arm uncredited placements after the qualified
        // lifecycle event; earned nodes and outside combat stay retained.
        if (ctx.state.scene === "bunker" && ctx.state.phase === "bunker-nodes" && !allNodes(["a", "b", "c"])) {
            effect("rearm-bunker-nodes");
        } else if (ctx.state.scene === "silos" && ctx.state.phase === "silo-nodes" && !allNodes(["d", "e", "f"])) {
            effect("rearm-silo-nodes");
        }
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"wretched-eye"});
    });
    ctx.on("strike.hoard.collected", function(event) {
        if (!ctx.state.completed || ctx.state.phase !== "mission_complete" || ctx.state.hoardCollected ||
            event.scene !== ctx.state.scene || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch || event.receiptCommitted !== true) return;
        ctx.state.hoardCollected = true;
        effect("hoard-publish");
        effect("hoard");
    });
})
