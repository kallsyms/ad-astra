(function(ctx) {
    function present(id) { MissionCommon.presentation(ctx, id); }
    var common = AuthoredStrikeCommon;
    var guards = ["sq_charge_guard[0]", "sq_charge_guard[1]"];
    var initial = ["sq_initial_harpies[0]", "sq_initial_harpies[1]"];
    function startBossAddWave(kind, route) {
        if (ctx.state.phase !== "boss" || ctx.state.scene !== "tracker" ||
            !ctx.state.bossAdmitted || ctx.state.completed || ctx.state.interrupted) return;
        var name = kind === "initial" ? "sq_initial_pickup_adds" :
            kind === "pickup" ? "sq_pickup_adds[" + route + "]" : "sq_deliver_adds[" + route + "]";
        var effect = kind === "initial" ? "boss_initial_adds" :
            "boss_" + (kind === "pickup" ? "pickup" : "delivery") + "_adds_" + route;
        var token = ctx.state.bossAddAttempt + "/" + ctx.state.bossCycle + "/" + route;
        var previous = ctx.state.bossAddWaves[name];
        if (previous && previous.token === token) return;
        ctx.state.bossAddWaves[name] = {token:token, effect:effect, admitted:false, cleared:false};
        delete ctx.state.squads[name];
        encounter(effect);
    }
    function encounter(id) { ctx.emit("encounter.activate", {id: id}); }
    // F11 owns the music handle and native transitions. These refreshes derive
    // allowed choices from earned state, separately from once-only narration.
    function music() { encounter("music"); }
    // The guides place moving walls in repeated relic runs, but provide no
    // numeric health threshold or target schedule. This reconstruction starts
    // after one earned combat delivery and renews from native endpoint reports.
    function stopBossWallMotion() {
        ctx.state.bossWallMotionRequested = false;
        ctx.state.bossWallMotionActive = false;
        ctx.state.bossWallObservations = {};
        ctx.state.bossWallSequences = {};
    }
    function bossWallsHaveLiveWitnesses() {
        return [0, 1].every(function(index) {
            var object = ctx.state.objects["wall_" + index + "_object"];
            return object && object.generation === object.authorityGeneration && object.hasLiveEntity === true;
        });
    }
    function renewBossWallPairAtEndpoints() {
        if (!ctx.state.bossWallMotionActive) return false;
        var reached = [0, 1].map(function(index) {
            var view = ctx.state.bossWallObservations[index];
            return view && view.authorityTarget === ctx.state.bossWallTargets[index] &&
                view.appliedRevision === view.authorityRevision &&
                view.motionCurrent === view.authorityTarget;
        });
        if ([0, 1].some(function(index) {
            return reached[index] && ctx.state.bossWallObservations[index].authorityRevision === 32767;
        })) {
            // Exhausted wire revisions must not block charge delivery.
            retireBossWalls();
            return true;
        }
        if (!reached.every(function(value) { return value; })) return false;
        // The two native clips have opposite handedness. Complementary
        // cursors keep a common rotating sector; equal cursors pinch it.
        // Retail recordings support this paired phase, not an exact angle
        // or a globally decoded curve. Renew only after both native endpoints.
        [0, 1].forEach(function(index) {
            ctx.state.bossWallTargets[index] = 1 - ctx.state.bossWallTargets[index];
            delete ctx.state.bossWallObservations[index];
            encounter("boss_wall_" + index);
        });
        return true;
    }
    function startBossWallMotion() {
        if (ctx.state.phase !== "boss" || ctx.state.scene !== "tracker" ||
            !ctx.state.bossAdmitted || !ctx.state.bossWallsAllocated ||
            ctx.state.bossCycle <= 0 || ctx.state.bossWallMotionActive ||
            !ctx.state.bossWallMotionRequested || !bossWallsHaveLiveWitnesses()) return;
        ctx.state.bossWallMotionActive = true;
        if (!ctx.state.bossWallsStarted) {
            ctx.state.bossWallsStarted = true;
            ctx.state.bossWallTargets = [1, 0];
            ctx.state.bossWallObservations = {};
        }
        // Reentry can acknowledge a retained target before the next pickup.
        // Reuse that current-lifetime ACK: the native client need not repeat
        // its revision field or report an already settled endpoint again.
        if (ctx.state.bossWallTargets[0] + ctx.state.bossWallTargets[1] !== 1) {
            // An older equal-cursor episode cannot be resumed by snapping a
            // live wall. Retirement preserves the charge and completion path.
            retireBossWalls();
            return;
        }
        if (!renewBossWallPairAtEndpoints()) {
            encounter("boss_wall_0");
            encounter("boss_wall_1");
        }
    }
    function retireBossWalls() {
        stopBossWallMotion();
        if (!ctx.state.bossWallsAllocated) return;
        ctx.state.bossWallsAllocated = false;
        ctx.state.bossWallsRetired = true;
        encounter("boss_walls_retire");
    }
    function objective(phase, id) {
        ctx.state.phase = phase;
        common.refreshCarryAuthorization(ctx);
        ctx.emit("objective.activate", {id: id});
        music();
    }
    function startSouthernCharge() {
        if (ctx.state.southernGate === 0) present("arc-source");
        objective("southern_charge", "bring_charge");
        encounter("southern_charge");
    }
    function closeBossWindow() {
        ctx.state.bossWindowOpen = false;
        delete ctx.state.bossWindowDeadline;
    }
    function openBossWindow(event) {
        if (!Number.isSafeInteger(event.atUnixMilli) || event.atUnixMilli <= 0 ||
            event.atUnixMilli > Number.MAX_SAFE_INTEGER - EchoBossWindowDurationMillis) return false;
        // Retail guides establish short damage opportunities after delivery.
        // The bound definition supplies one shared reconstruction duration.
        ctx.state.bossWindowOpen = true;
        ctx.state.bossWindowRevision++;
        ctx.state.bossWindowDeadline = event.atUnixMilli + EchoBossWindowDurationMillis;
        encounter("boss_window");
        return true;
    }
    function enterArena() {
        if (ctx.state.bossAdmitted) {
            // Re-entry never borrows an old scene's open damage opportunity.
            closeBossWindow();
            stopBossWallMotion();
            ctx.state.bossWallsAllocated = !ctx.state.bossWallsRetired;
            objective("boss", "boss");
            encounter("boss");
            encounter("boss_adds_resume");
        } else if (ctx.state.arenaCleared) {
            present("capacitor");
            objective("initial_charge", "disrupt");
            encounter("initial_charge");
        } else {
            objective("arena", "arena");
            encounter("arena_initial");
        }
    }
    ctx.on("activity.ready", function() {
        if (ctx.state.ready) return;
        common.initialize(ctx.state);
        ctx.state.ready = true;
        ctx.state.southernGate = 0;
        ctx.state.northernGate = false;
        ctx.state.guardsCleared = false;
        ctx.state.arenaCleared = false;
        ctx.state.bossAdmitted = false;
        ctx.state.bossRoute = 0;
        ctx.state.bossCycle = 0;
        ctx.state.bossAddAttempt = 0;
        ctx.state.bossAddWaves = {};
        ctx.state.bossWallsAllocated = false;
        ctx.state.bossWallsRetired = false;
        ctx.state.bossWallsStarted = false;
        ctx.state.bossWallTargets = [0, 1];
        stopBossWallMotion();
        ctx.state.bossWindowRevision = 0;
        closeBossWindow();
        ctx.state.cleared = {};
        ctx.state.presentationArrivalPending = true;
        ctx.state.musicIntroPending = true;
        objective("approach", "campus");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (!ctx.state.ready || ctx.state.interrupted || ctx.state.scene === event.id ||
            event.epoch !== ctx.state.sceneEpoch || event.observationEpoch !== ctx.state.observationEpoch) return;
        if (ctx.state.completed) {
            // Keep the finite ending through Results. A fresh owned departure
            // can close it without mutating completed gameplay progression.
            if (["waking_ruins", "campus", "steps"].indexOf(event.id) >= 0) {
                ctx.state.musicDeparted = true;
                music();
            }
            return;
        }
        stopBossWallMotion();
        common.enterScene(ctx.state, event.id);
        if (ctx.state.musicIntroPending) {
            // Fresh playable admission is an inferred startup edge. Do not
            // add a historical intro to older ready snapshots.
            ctx.state.musicIntroStarted = true;
            delete ctx.state.musicIntroPending;
        }
        if (["waking_ruins", "campus", "steps"].indexOf(event.id) < 0 || ctx.state.northernGate)
            ctx.state.musicIntroRetired = true;
        if (event.id !== "tracker") closeBossWindow();
        if (event.id === "campus") {
            encounter("campus");
            if (ctx.state.southernGate === 3) {
                objective("travel", "steps");
                encounter("southern_open");
            } else if (ctx.state.guardsCleared) {
                if (ctx.state.southernGate > 0) encounter("southern_open");
                startSouthernCharge();
            } else {
                objective("guards", "find_charge");
                encounter("charge_guards");
            }
        } else if (event.id === "steps" && ctx.state.southernGate === 3) {
            encounter("steps");
            if (ctx.state.northernGate) {
                objective("travel", "tracker");
                encounter("north_open");
            } else {
                objective("north_charge", "tracker_door");
                encounter("north_charge");
            }
        } else if (event.id === "tracker" && ctx.state.northernGate) {
            // Both retained ordinary recordings place the bridge line on
            // entering this room, while the initial Harpies are still alive.
            // A finer native entrance-volume callback remains unrecovered.
            present("bridge");
            enterArena();
        }
        music();
        if (ctx.state.presentationArrivalPending) {
            present("arrival");
            delete ctx.state.presentationArrivalPending;
        }
    });
    ctx.on("strike.squad", function(event) {
        var wave = ctx.state.bossAddWaves && ctx.state.bossAddWaves[event.name];
        if (ctx.state.phase === "boss" && wave && !wave.cleared && common.accept(ctx.state, event)) {
            var cleared = common.observeSquad(ctx, event);
            var squad = ctx.state.squads[event.name];
            if (squad && squad.sequence === event.sequence &&
                Number.isInteger(squad.generation) && squad.generation === squad.authorityGeneration)
                wave.admitted = true;
            if (cleared) wave.cleared = true;
            return;
        }
        var required = ctx.state.phase === "guards" ? guards :
            ctx.state.phase === "arena" ? initial : null;
        if (!required || required.indexOf(event.name) < 0 || !common.observeSquad(ctx, event)) return;
        ctx.state.cleared[event.name] = true;
        if (!required.every(function(name) { return ctx.state.cleared[name]; })) return;
        if (ctx.state.phase === "guards") {
            ctx.state.guardsCleared = true;
            startSouthernCharge();
        } else {
            ctx.state.arenaCleared = true;
            objective("initial_charge", "disrupt");
            encounter("initial_charge");
            present("capacitor");
        }
    });
    ctx.on("strike.object", function(event) {
        var wallIndex = ["wall_0_object", "wall_1_object"].indexOf(event.name);
        if (wallIndex >= 0) {
            var wall = common.observeObject(ctx.state, event);
            if (!wall) return;
            if (!wall.hasLiveEntity && wall.hadLiveEntity) retireBossWalls();
            wall.hadLiveEntity = wall.hadLiveEntity || wall.hasLiveEntity;
            startBossWallMotion();
            return;
        }
        var carryNames = ["southern_deposit_0_carry", "southern_deposit_1_carry", "southern_deposit_2_carry",
            "north_deposit_carry", "initial_deposit_carry", "boss_deposit_0_carry",
            "boss_deposit_1_carry", "boss_deposit_2_carry"];
        if (carryNames.indexOf(event.name) >= 0) {
            var carry = common.observeCarry(ctx, event);
            if (ctx.state.phase === "boss" && event.name === "boss_deposit_" + ctx.state.bossRoute + "_carry" &&
                carry && carry.hasLiveEntity && carry.hasParent && carry.parentIsSelectedCharacter &&
                carry.parentPlayerSensor) {
                startBossAddWave("pickup", ctx.state.bossRoute);
                if (ctx.state.bossCycle > 0) {
                    ctx.state.bossWallMotionRequested = true;
                    startBossWallMotion();
                }
            }
            return;
        }
        var expected = ctx.state.phase === "southern_charge" ? "southern_deposit_" + ctx.state.southernGate :
            ctx.state.phase === "north_charge" ? "north_deposit" :
            ctx.state.phase === "initial_charge" ? "initial_deposit" :
            ctx.state.phase === "boss" ? "boss_deposit_" + ctx.state.bossRoute : "";
        if (!expected || event.name !== expected) return;
        if ((ctx.state.phase === "initial_charge" || ctx.state.phase === "boss") &&
            (!Number.isSafeInteger(event.atUnixMilli) || event.atUnixMilli <= 0 ||
                event.atUnixMilli > Number.MAX_SAFE_INTEGER - EchoBossWindowDurationMillis)) return;
        var object = common.observeObject(ctx.state, event);
        if (!object || !object.interactionAccepted) return;
        // The adapter must authorize this deposit with native carrier ownership.
        // Placement disappearance and a generic interaction incident do not
        // establish delivery; only the accepted, inactive-authority revision does.
        if (ctx.state.phase === "southern_charge") {
            ctx.state.southernGate++;
            // Reconstruct the mid-route exchange at the second earned
            // barrier, preserving its native alternatives and internal delay.
            if (ctx.state.southernGate === 2) present("organic-vex");
            encounter("southern_open");
            if (ctx.state.southernGate === 3) objective("travel", "steps");
            else startSouthernCharge();
        } else if (ctx.state.phase === "north_charge") {
            ctx.state.northernGate = true;
            // This exchange follows the last outdoor barrier in both
            // recordings; the nearby exit-volume callback is unresolved.
            present("ascent");
            objective("travel", "tracker");
            encounter("north_open");
        } else if (ctx.state.phase === "initial_charge") {
            present("first-deposit");
            ctx.state.bossAdmitted = true;
            ctx.state.bossWallsAllocated = true;
            ctx.state.bossRoute = 0;
            // Prima's 2015 guide distinguishes the summoning capacitor from
            // later combat deliveries. Other guides describe a brief initial
            // opening; shielded admission is our selected reconstruction.
            closeBossWindow();
            objective("boss", "boss");
            encounter("boss_summon");
            startBossAddWave("initial", 0);
        } else {
            ctx.state.bossPreviousRoute = ctx.state.bossRoute;
            startBossAddWave("delivery", ctx.state.bossRoute);
            ctx.state.bossCycle++;
            ctx.state.bossRoute = ctx.state.bossCycle % 3;
            common.refreshCarryAuthorization(ctx);
            encounter("boss_charge_delivered");
            openBossWindow(event);
        }
    });
    ctx.on("strike.device", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.phase !== "boss" ||
            ctx.state.scene !== "tracker" || !ctx.state.bossAdmitted ||
            !ctx.state.bossWallsAllocated ||
            !bossWallsHaveLiveWitnesses()) return;
        var index = ["wall_0", "wall_1"].indexOf(event.name);
        if (index < 0 || !Number.isInteger(event.sequence) || event.sequence <= 0 ||
            !Number.isInteger(event.authorityRevision) || event.authorityRevision <= 0 ||
            event.authorityRevision > 32767 ||
            event.authorityTarget !== ctx.state.bossWallTargets[index]) return;
        if (event.sequence <= (ctx.state.bossWallSequences[index] || 0)) return;
        var previous = ctx.state.bossWallObservations[index];
        var view = previous && previous.authorityRevision === event.authorityRevision &&
            previous.authorityTarget === event.authorityTarget ? Object.assign({}, previous) :
            {authorityRevision:event.authorityRevision, authorityTarget:event.authorityTarget};
        view.sequence = event.sequence;
        if (event.appliedRevision !== undefined) {
            if (!Number.isInteger(event.appliedRevision) ||
                event.appliedRevision !== event.authorityRevision) return;
            view.appliedRevision = event.appliedRevision;
        }
        if (view.appliedRevision !== event.authorityRevision) return;
        if (event.motionCurrent !== undefined) {
            if (typeof event.motionCurrent !== "number" || !Number.isFinite(event.motionCurrent) ||
                event.motionCurrent < 0 || event.motionCurrent > 1) return;
            view.motionCurrent = event.motionCurrent;
        }
        ctx.state.bossWallObservations[index] = view;
        ctx.state.bossWallSequences[index] = event.sequence;
        // Observations may accumulate while suspended, but only a fresh owned
        // pickup starts an episode and permits the next target publication.
        renewBossWallPairAtEndpoints();
    });
    ctx.on("strike.carry.batch-complete", function(event) {
        var required = ctx.state.phase === "southern_charge" ? "southern_deposit_" + ctx.state.southernGate + "_carry" :
            ctx.state.phase === "north_charge" ? "north_deposit_carry" :
            ctx.state.phase === "initial_charge" ? "initial_deposit_carry" :
            ctx.state.phase === "boss" ? "boss_deposit_" + ctx.state.bossRoute + "_carry" : "";
        common.recoverRequiredCarry(ctx, event, required);
    });
    ctx.on("strike.boss.window.elapsed", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.phase !== "boss" ||
            ctx.state.bossWindowOpen !== true || event.revision !== ctx.state.bossWindowRevision ||
            event.deadline !== ctx.state.bossWindowDeadline ||
            !Number.isSafeInteger(event.atUnixMilli) || event.atUnixMilli < event.deadline) return;
        closeBossWindow();
        // The current charge stays enabled while the shield closes.
        encounter("boss_window");
    });
    function finish() {
        if (ctx.state.phase !== "boss" || !common.actorDead(ctx.state, "restorative_mind")) return;
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        retireBossWalls();
        closeBossWindow();
        common.refreshCarryAuthorization(ctx);
        music();
        encounter("finished");
        present("complete");
        ctx.emit("activity.complete", {id: "echo-chamber"});
    }
    ctx.on("strike.actor", function(event) {
        if (ctx.state.phase !== "boss" || event.name !== "restorative_mind") return;
        common.observeActor(ctx.state, event);
        finish();
    });
    ctx.on("strike.actor.killed", function(event) {
        if (ctx.state.phase !== "boss" || event.name !== "restorative_mind") return;
        common.observeKill(ctx.state, event);
        finish();
    });
    ctx.on("strike.observation.restarted", function() {
        if (ctx.state.ready && !ctx.state.completed) {
            stopBossWallMotion();
            common.restartObservations(ctx.state);
            common.refreshCarryAuthorization(ctx);
            closeBossWindow();
            if (ctx.state.phase === "boss") encounter("boss_window");
            if (ctx.state.phase === "boss") encounter("boss_adds_resume");
            music();
        }
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.ready || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1 ||
            ["campus", "steps", "tracker"].indexOf(event.scene) < 0) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        // The committed native reset owns the cold music close. A proposed
        // checkpoint must not consume a finite intro that may still continue.
        ctx.state.musicIntroRetired = true;
        common.retry(ctx.state);
        common.refreshCarryAuthorization(ctx);
        if (ctx.state.scene === "campus") {
            if (ctx.state.southernGate === 3) {
                objective("travel", "steps");
                encounter("southern_open");
            } else if (ctx.state.guardsCleared) {
                if (ctx.state.southernGate > 0) encounter("southern_open");
                startSouthernCharge();
            } else encounter("charge_guards");
        } else if (ctx.state.scene === "steps") {
            if (ctx.state.northernGate) {
                objective("travel", "tracker");
                encounter("north_open");
            } else {
                objective("north_charge", "tracker_door");
                encounter("north_charge");
            }
        } else if (ctx.state.scene === "tracker" && ctx.state.northernGate) {
            ctx.state.arenaCleared = false;
            ctx.state.bossAdmitted = false;
            ctx.state.bossRoute = 0;
            ctx.state.bossCycle = 0;
            ctx.state.bossAddAttempt++;
            ctx.state.bossAddWaves = {};
            ctx.state.bossWallsAllocated = false;
            ctx.state.bossWallsRetired = false;
            ctx.state.bossWallsStarted = false;
            ctx.state.bossWallTargets = [0, 1];
            stopBossWallMotion();
            closeBossWindow();
            initial.forEach(function(name) { delete ctx.state.cleared[name]; });
            enterArena();
        }
        music();
    });
    ctx.on("combat.report", function(event) {
        if (!ctx.state.ready || ctx.state.completed) return;
        if (MissionCommon.isCheckpointWipe(event) &&
            ["campus", "steps", "tracker"].indexOf(MissionCommon.checkpointScene(ctx.state, event)) >= 0) {
            if (event.checkpointWipe !== true && !ctx.state.interrupted) retireBossWalls();
            if (MissionCommon.interruptCheckpoint(ctx.state, event)) {
                // Targetless historical interruptions retain immediate stop.
                // Classified cancellable targets keep their existing handle
                // and finite intro history until cancellation or true retry.
                if (event.checkpointWipe !== true || !ctx.state.checkpointTarget || ctx.state.checkpointRequired === true) {
                    ctx.state.musicIntroRetired = true;
                    music();
                }
                if (event.checkpointWipe !== true) closeBossWindow();
            }
        }
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
    });
    ctx.on("player.respawned", function(event) {
        if (event.checkpointCancelled === true) {
            if (event.scene === MissionCommon.checkpointScene(ctx.state) && event.epoch === ctx.state.sceneEpoch) {
                MissionCommon.finishCheckpointCancellation(ctx.state, event);
                ctx.state.interrupted = false;
                music();
            }
            return;
        }
        if (event.scene === MissionCommon.checkpointScene(ctx.state) && event.epoch === ctx.state.sceneEpoch && ctx.state.interrupted) {
            MissionCommon.finishCheckpointCancellation(ctx.state, event);
            ctx.state.interrupted = false;
            common.restartObservations(ctx.state);
            common.refreshCarryAuthorization(ctx);
            music();
        }
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id: "echo-chamber"});
    });
})
