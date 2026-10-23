(function(ctx) {
    var common = AuthoredStrikeCommon;
    // Explicit reconstruction from the normal stay-alive sequence, not a
    // recovered retail timer. Neither elapsed time nor kills complete a run.
    var survivalMillis = 180000;
    function music(mask) {
        if (ctx.state.musicMask === mask) return;
        ctx.state.musicMask = mask;
        ctx.emit("encounter.activate", {id:"music/" + mask});
    }
    function restoreMusic() {
        if (ctx.state.avInitialized !== true || ctx.state.scene !== "lens") return;
        if (ctx.state.coffinScanned) music(16);
        else if (ctx.state.lensEntered) music(4);
    }
    function restore(reset) {
        var phase = ctx.state.phase;
        var objective = phase === "key" ? "husk" : phase === "funeral" ? "coffin" : phase;
        if (objective === "loading") return;
        ctx.state.populationRetry = reset === true;
        ctx.emit("objective.activate", {id:objective});
        if (ctx.state.scene) ctx.emit("encounter.activate", {id:"restore"});
    }
    function revision(key) {
        var value = ctx.state[key] || 0;
        if (!Number.isInteger(value) || value < 0 || value >= 2147483647)
            throw new Error("Last Rites revision exhausted: " + key);
        ctx.state[key] = value + 1;
    }
    function beginSurvival(at) {
        if (!Number.isSafeInteger(at) || at <= 0) return;
        revision("survivalRevision");
        ctx.state.survivalDeadline = at + survivalMillis;
    }
    function extractedEssence(at) {
        ctx.state.coffinScanned = true;
        common.presentation(ctx, "exposed");
        ctx.state.phase = "survive";
        beginSurvival(at);
        if (ctx.state.avInitialized === true) music(16);
        restore();
    }
    function resume(at, reset) {
        if (ctx.state.scene === "lens" && ctx.state.phase === "abyss") {
            // Actual admitted Lens is a real travel boundary, independent of
            // whether its preceding exit incident arrived in the same packet.
            ctx.state.lensEntered = true;
            ctx.state.phase = "key";
        }
        if (ctx.state.phase === "funeral" && !ctx.state.coffinScanned) {
            revision("scanRevision");
            ctx.state.scanSequence = 0;
        }
        if (ctx.state.phase === "survive" && !ctx.state.survivalDeadline) beginSurvival(at);
        if (ctx.state.phase === "extract") {
            revision("extractionRevision");
            ctx.state.extractionSequence = 0;
        }
        restore(reset);
        var priorMusic = ctx.state.musicMask;
        restoreMusic();
        // F11 has no sequence clock. Reassert the retained complete word on
        // scene reconstruction, including when the chosen word is unchanged.
        if (ctx.state.scene === "lens" && ctx.state.avInitialized === true &&
            Number.isInteger(ctx.state.musicMask) && priorMusic === ctx.state.musicMask)
            ctx.emit("encounter.activate", {id:"music/" + ctx.state.musicMask});
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.lensEntered = false;
        ctx.state.huskDelivered = false;
        ctx.state.coffinScanned = false;
        ctx.state.survivalElapsed = false;
        ctx.state.extracted = false;
        ctx.state.scanRevision = 0;
        ctx.state.scanSequence = 0;
        ctx.state.extractionRevision = 0;
        ctx.state.extractionSequence = 0;
        ctx.state.survivalRevision = 0;
        ctx.state.cleared = {};
        ctx.state.avInitialized = true;
        ctx.state.musicMask = 0;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "abyss";
        restore();
    });
    ctx.on("strike.scene.ready", function(event) {
        if (event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch || event.id === ctx.state.scene) return;
        if (ctx.state.completed) {
            // Results in the resident Lens preserve its earned finite tail.
            // A separately admitted departure releases this controller only.
            if (ctx.state.avInitialized === true && ctx.state.musicMask === 32 &&
                (event.id === "abyss" || event.id === "descent")) {
                common.enterScene(ctx.state, event.id);
                music(0);
            }
            return;
        }
        var firstStills = ctx.state.avInitialized === true && event.id === "abyss" &&
            ctx.state.phase === "abyss" && !ctx.state.abyssExited && !ctx.state.stillsIntroduced;
        var firstLens = ctx.state.avInitialized === true && event.id === "lens" &&
            ctx.state.phase === "abyss" && !ctx.state.lensEntered;
        common.enterScene(ctx.state, event.id);
        if (firstStills) {
            ctx.state.stillsIntroduced = true;
            common.presentation(ctx, "stills-arrival");
            music(1);
        } else if (event.id !== "lens" && ctx.state.musicMask !== undefined) music(0);
        resume(event.atUnixMilli);
        if (firstLens) {
            ctx.state.cloakIntroduced = true;
            common.presentation(ctx, "cloaking");
        }
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event)) return;
        if (event.name === "abyss-exit" && ctx.state.scene === "abyss" && ctx.state.phase === "abyss") {
            if (ctx.state.abyssExited) return;
            ctx.state.abyssExited = true;
            ctx.emit("encounter.activate", {id:"restore"});
            return;
        }
        if (ctx.state.scene !== "lens" || !ctx.state.huskDelivered) return;
        if (event.name === "door-approach" && ctx.state.phase === "bridge" &&
            ctx.state.avInitialized === true && !ctx.state.bridgeDoorReached) {
            ctx.state.bridgeDoorReached = true;
            common.presentation(ctx, "bridge-door");
        } else if (event.name === "bridge-end" && ctx.state.phase === "bridge") {
            ctx.state.bridgePassed = true;
            ctx.state.phase = "hallway";
            if (ctx.state.avInitialized === true) common.presentation(ctx, "deathsingers");
            restore();
        } else if (event.name === "hallway-end" && ctx.state.phase === "hallway") {
            ctx.state.funeralEntered = true;
            ctx.state.phase = "funeral";
            if (ctx.state.avInitialized === true) common.presentation(ctx, "tombs");
            revision("scanRevision");
            ctx.state.scanSequence = 0;
            restore();
        }
    });
    ctx.on("strike.object", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "lens") return;
        if (event.name === "husk") {
            var carry = common.observeCarry(ctx, event);
            if (ctx.state.phase === "key" && carry && carry.hasLiveEntity && carry.hasParent &&
                carry.parentIsSelectedCharacter && carry.parentPlayerSensor) {
                ctx.state.huskPickedUp = true;
                ctx.state.phase = "deposit";
                if (ctx.state.avInitialized === true) common.presentation(ctx, "husk-found");
                restore();
            }
            return;
        }
        var object = common.observeObject(ctx.state, event);
        if (event.name === "coffin-extract") {
            // F4:34 is the single source sarcophagus placement, paired by
            // GUID with the F63 objective. Use the normal native interaction
            // acknowledgement; a live entity or a prompt alone earns nothing.
            if (ctx.state.phase !== "funeral" || !ctx.state.huskDelivered || ctx.state.coffinScanned ||
                !object || !object.hasLiveEntity || event.counter !== 0 || !object.interactionAccepted) return;
            extractedEssence(event.atUnixMilli);
            return;
        }
        if (event.name !== "deposit" || ctx.state.phase !== "deposit" ||
            !object || !object.interactionAccepted || ctx.state.huskDelivered) return;
        ctx.state.huskDelivered = true;
        ctx.state.phase = "bridge";
        if (ctx.state.avInitialized === true) common.presentation(ctx, "husk-delivered");
        common.refreshCarryAuthorization(ctx);
        restore();
    });
    ctx.on("strike.carry.batch-complete", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "lens" || ctx.state.huskDelivered) return;
        common.recoverRequiredCarry(ctx, event, "husk");
    });
    ctx.on("strike.ghost-link", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "lens" || ctx.state.phase !== "funeral" ||
            !ctx.state.huskDelivered || ctx.state.coffinScanned || event.name !== "coffin" ||
            !Number.isInteger(event.sequence) || event.sequence <= ctx.state.scanSequence ||
            event.authorityRevision !== ctx.state.scanRevision || event.restartRevision !== ctx.state.scanRevision ||
            ctx.state.scanRevision <= 0 || typeof event.scanning !== "boolean" ||
            !Number.isFinite(event.normalizedProgress) || event.normalizedProgress < 0) return;
        ctx.state.scanSequence = event.sequence;
        if (event.normalizedProgress < 1) {
            if (ctx.state.avInitialized === true && event.scanning && event.normalizedProgress > 0 &&
                !ctx.state.coffinAnalysisStarted) {
                ctx.state.coffinAnalysisStarted = true;
                common.presentation(ctx, "essence-scanning");
            }
            return;
        }
        extractedEssence(event.atUnixMilli);
    });
    ctx.on("last-rites.clock", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "lens" || ctx.state.phase !== "survive" ||
            !ctx.state.coffinScanned || ctx.state.survivalDeadline) return;
        beginSurvival(event.atUnixMilli);
    });
    ctx.on("last-rites.survival.elapsed", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "lens" || ctx.state.phase !== "survive" ||
            !ctx.state.coffinScanned || event.revision !== ctx.state.survivalRevision ||
            !Number.isSafeInteger(event.atUnixMilli) || !ctx.state.survivalDeadline ||
            event.atUnixMilli < ctx.state.survivalDeadline) return;
        ctx.state.survivalElapsed = true;
        ctx.state.phase = "extract";
        delete ctx.state.survivalDeadline;
        revision("extractionRevision");
        ctx.state.extractionSequence = 0;
        restore();
    });
    ctx.on("last-rites.extraction", function(event) {
        if (event.eligible !== true || !common.accept(ctx.state, event) || ctx.state.scene !== "lens" || ctx.state.phase !== "extract" ||
            !ctx.state.coffinScanned || !ctx.state.survivalElapsed || event.revision !== ctx.state.extractionRevision ||
            !Number.isInteger(event.sequence) || event.sequence <= ctx.state.extractionSequence ||
            !Number.isInteger(event.count) || event.count < 0) return;
        ctx.state.extractionSequence = event.sequence;
        if (event.count === 0) return;
        ctx.state.extracted = true;
        common.presentation(ctx, "extracted");
        if (ctx.state.avInitialized === true) music(32);
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        ctx.emit("encounter.activate", {id:"finished"});
        ctx.emit("activity.complete", {id:"last-rites"});
        ctx.emit("strike.quest.credit", {id:"last-rites.complete"});
    });
    ctx.on("strike.squad", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "lens" ||
            !common.observeSquad(ctx, event) || ctx.state.cleared[event.name]) return;
        ctx.state.cleared[event.name] = true;
        ctx.emit("encounter.activate", {id:"restore"});
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (common.isCheckpointWipe(event)) {
            MissionCommon.interruptCheckpoint(ctx.state, event);
            // Production deaths may still be cancelled by a teammate revive.
            // Historical unstamped deaths retain their original journal path.
            if (event.checkpointWipe === undefined) {
                delete ctx.state.survivalDeadline;
                if (ctx.state.avInitialized === true) music(0);
            }
        }
    });
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
        ctx.state.sceneToRestore = ctx.state.scene;
        ctx.state.scene = "";
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        // The reviewed early Lens fall/reentry repeats the short cloak cue.
        // This committed retry follows the owned reload/Started barrier; an
        // observer return, cancelled wipe or later checkpoint earns no replay.
        var replayCloak = ctx.state.avInitialized === true && ctx.state.scene === "lens" &&
            ctx.state.phase === "key" && ctx.state.cloakIntroduced === true &&
            ctx.state.presentationCues && ctx.state.presentationCues["presentation/cloaking"];
        common.retry(ctx.state);
        delete ctx.state.survivalDeadline;
        if (ctx.state.avInitialized === true) music(0);
        resume(event.atUnixMilli, true);
        if (replayCloak) {
            ctx.state.cloakRetryEpoch = ctx.state.sceneEpoch;
            delete ctx.state.presentationCues["presentation/cloaking"];
            common.presentation(ctx, "cloaking");
        }
    });
    ctx.on("player.respawned", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        // A teammate revived before the shared reset committed. Keep current
        // populations, scanner challenges and earned attempt state intact.
        if (event.checkpointCancelled === true) return;
        delete ctx.state.survivalDeadline;
        common.restartObservations(ctx.state);
        resume(event.atUnixMilli);
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"last-rites"});
    });
})
