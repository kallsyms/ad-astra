(function(ctx) {
    function present(id) { MissionCommon.presentation(ctx, id); }
    function music(name, active, restore) {
        if (!ctx.state.pitsMusic) ctx.state.pitsMusic = {};
        if (ctx.state.pitsMusic[name] === active && !restore) return;
        ctx.state.pitsMusic[name] = active;
        ctx.emit("encounter.activate", {id:"pits_music_" + name + (active ? "" : "_stop")});
    }
    function restoreMusic() {
        if (ctx.state.interrupted || ctx.state.completed) return;
        if (ctx.state.scene === "gatehouse" && ctx.state.phase === "gate-defense")
            music("gate", true, true);
        if (ctx.state.scene === "pits" && ctx.state.phase === "phogoth" && ctx.state.bossReleased)
            music("boss", true, true);
    }
    function stopMusic() {
        if (!ctx.state.pitsMusic) return;
        ["gate", "boss"].forEach(function(name) {
            if (ctx.state.pitsMusic[name]) music(name, false);
        });
    }
    // Package categories/routes are authored. The three-wave grouping and
    // finite four reinforcement rounds reconstruct the retail walkthrough;
    // exact population counts and overlap are explicit server policy.
    var gateWaves = [
        ["sq_wave_left01", "sq_wave_left_sustain01"],
        ["sq_wave_right01", "sq_wave_right_sustain01"],
        ["sq_wave_left03", "sq_wave_right03", "sq_wave_rear03", "sq_wave_boss"]
    ];
    var suffixes = ["1st", "2nd", "3rd", "4th"];
    var antiCampDefinitions = {
        sq_anti_camp: {monitor:"pm_anti_camp", effect:"phogoth-anti-camp"},
        sq_anti_camp_2: {monitor:"pm_anti_camp", effect:"phogoth-anti-camp-2"},
        sq_anti_camp_upper: {monitor:"pm_anti_camp_upper", effect:"phogoth-anti-camp-upper"}
    };
    // Retail repeatedly pressures campers. Its original timer is unrecovered;
    // use the same explicit 30-second recurrence policy as the Nexus enforcer.
    var antiCampRespawnMilliseconds = 30000;
    function effect(name) {
        ctx.emit("encounter.activate", {id:name});
        var cue = {"gate-wave-2":"wave-2", "gate-wave-3":"wave-3"}[name];
        if (cue) present(cue);
    }
    function objective(name) { ctx.emit("objective.activate", {id:name}); }
    function arenaActive() {
        ensureOptionalPopulations();
        return ctx.state.scene === "pits" && ctx.state.gateComplete && !ctx.state.completed &&
            !ctx.state.interrupted && (ctx.state.phase === "phogoth-chained" || ctx.state.phase === "phogoth");
    }
    function resetAntiCamp() {
        ctx.state.campMonitors = {};
        ctx.state.antiCamp = {};
        Object.keys(antiCampDefinitions).forEach(function(name) {
            ctx.state.antiCamp[name] = {active:false, revision:0};
        });
    }
    function forgetCampingObservations() {
        ensureOptionalPopulations();
        ctx.state.campMonitors = {};
        Object.keys(ctx.state.antiCamp).forEach(function(name) {
            delete ctx.state.antiCamp[name].deadline;
        });
    }
    // Older saved strike snapshots predate optional population bookkeeping.
    // Add empty observations only; never infer occupancy, clears or new demand.
    function ensureOptionalPopulations() {
        if (!ctx.state.campMonitors) ctx.state.campMonitors = {};
        if (!ctx.state.antiCamp) ctx.state.antiCamp = {};
        if (!ctx.state.travelCleared) ctx.state.travelCleared = {};
        Object.keys(antiCampDefinitions).forEach(function(name) {
            if (!ctx.state.antiCamp[name]) ctx.state.antiCamp[name] = {active:false, revision:0};
        });
    }
    function spawnAntiCamp(name) {
        ensureOptionalPopulations();
        var group = ctx.state.antiCamp[name];
        var monitor = ctx.state.campMonitors[antiCampDefinitions[name].monitor];
        if (!arenaActive() || !monitor || !monitor.occupied || group.active || group.deadline) return;
        group.active = true;
        group.revision++;
        delete ctx.state.squads[name];
        effect(antiCampDefinitions[name].effect);
    }
    function activeGroups() {
        if (ctx.state.phase === "gate-defense") return gateWaves[ctx.state.gateWave - 1];
        if (ctx.state.phase !== "phogoth" || !ctx.state.reinforcementRound) return [];
        var suffix = suffixes[ctx.state.reinforcementRound - 1];
        return ["sq_bossbattle_reinf01_" + suffix, "sq_bossbattle_reinf02_" + suffix, "sq_bossbattle_reinf03_" + suffix];
    }
    function gateWave(number) {
        ctx.state.phase = "gate-defense";
        ctx.state.gateWave = number;
        ctx.state.clearedGroups = {};
        gateWaves[number - 1].forEach(function(name) { delete ctx.state.squads[name]; });
        effect("gate-wave-" + number);
        // The authored music volume is the Upper Citadel gate room. Use
        // earned defense, with one allowed branch rather than wave ordinals.
        music("gate", true);
    }
    function reinforcement(number) {
        ctx.state.reinforcementRound = number;
        ctx.state.clearedGroups = {};
        effect("phogoth-reinforcements-" + number);
    }
    function completeBoss() {
        if (ctx.state.completed || ctx.state.scene !== "pits" || !ctx.state.gateComplete ||
            (ctx.state.phase !== "phogoth" && ctx.state.phase !== "phogoth-chained") ||
            !AuthoredStrikeCommon.actorDead(ctx.state, "phogoth")) return;
        ctx.state.completed = true;
        forgetCampingObservations();
        ctx.state.phase = "mission_complete";
        effect("phogoth-cleanup");
        music("boss", false);
        present("complete");
        ctx.emit("activity.complete", {id:"summoning-pits"});
    }
    function enterEncounter() {
        if (ctx.state.scene === "gatehouse") {
            if (ctx.state.gateComplete) {
                ctx.state.phase = "reach-phogoth";
                effect("gate-open");
                objective("reach-phogoth");
            } else if (ctx.state.gateWave > 0) {
                ctx.state.phase = "gate-defense";
                effect("gate-restore-" + ctx.state.gateWave);
                objective("defend-gate");
                music("gate", true);
            } else {
                ctx.state.phase = "deploy-ghost";
                ctx.state.gateWave = 0;
                effect("gate-approach");
                objective("deploy-ghost");
            }
        } else if (ctx.state.scene === "route-5" && ctx.state.gateComplete) {
            ctx.state.phase = "reach-phogoth";
            objective("reach-pits");
        } else if (ctx.state.scene === "pits" && ctx.state.gateComplete) {
            // A scene unload ends the arena attempt. Its new actor and
            // reinforcement cohorts must have fresh death/clear witnesses.
            if (!ctx.state.bossStarted && ctx.state.phase === "reach-phogoth") present("chained");
            ctx.state.bossStarted = true;
            ctx.state.bossReleased = false;
            ctx.state.phase = "phogoth-chained";
            ctx.state.reinforcementRound = 0;
            resetAntiCamp();
            effect("phogoth-chained");
            objective("phogoth");
        }
    }
    ctx.on("activity.created", function() {
        AuthoredStrikeCommon.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.gateComplete = false;
        ctx.state.gateWave = 0;
        ctx.state.reinforcementRound = 0;
        ctx.state.clearedGroups = {};
        ctx.state.bossStarted = false;
        ctx.state.travelCleared = {};
        ctx.state.pitsMusic = {gate:false, boss:false};
        resetAntiCamp();
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "reach-gate";
        objective("reach-gate");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch || event.id === ctx.state.scene) return;
        // Only committed authored destinations retire music. Observation
        // replacement and transient empty scene data keep retained audio.
        if (["gatehouse", "pits", "route-1", "route-2", "route-3", "route-5", "route-6",
            "route-7", "route-8", "route-9", "route-10", "route-11", "route-13"].indexOf(event.id) >= 0)
            stopMusic();
        if (ctx.state.scene === "pits") {
            resetAntiCamp();
            effect("phogoth-anti-camp-retire");
        }
        AuthoredStrikeCommon.enterScene(ctx.state, event.id);
        enterEncounter();
        // Legacy pending arrivals belonged to scene-entry reconstruction.
        // The installed narrative volumes now own those individual lines.
        delete ctx.state.presentationArrivalPending;
    });
    ctx.on("strike.trigger", function(event) {
        if (!AuthoredStrikeCommon.accept(ctx.state, event) || !ctx.state.scene) return;
        var approachingGate = !ctx.state.gateComplete &&
            (ctx.state.phase === "reach-gate" || ctx.state.phase === "deploy-ghost");
        // Each controller has its own installed F29 -> F58 volume source.
        // Scene admission alone does not show that a player reached that area.
        if (approachingGate) {
            var cue = {"narrative-landing":"landing", "narrative-descent":"arrival",
                "narrative-gate":"gate"}[event.name];
            if (cue) present(cue);
        } else if (event.name === "narrative-closer" && ctx.state.gateComplete &&
            ctx.state.phase === "reach-phogoth") {
            present("closer");
        }
    });
    ctx.on("strike.interaction", function(event) {
        if (!AuthoredStrikeCommon.accept(ctx.state, event) || event.name !== "gate-ghost" ||
            ctx.state.scene !== "gatehouse" || ctx.state.phase !== "deploy-ghost") return;
        present("deploy");
        objective("defend-gate");
        gateWave(1);
    });
    ctx.on("strike.squad", function(event) {
        if (event.name === "sq_lowerhall_bouncer01" || event.name === "sq_lowerhall_hive01") {
            ensureOptionalPopulations();
            if (ctx.state.gateComplete && AuthoredStrikeCommon.observeSquad(ctx, event))
                ctx.state.travelCleared[event.name] = true;
            return;
        }
        if (Object.prototype.hasOwnProperty.call(antiCampDefinitions, event.name)) {
            var group = ctx.state.antiCamp[event.name];
            if (!arenaActive() || !group.active || !AuthoredStrikeCommon.observeSquad(ctx, event)) return;
            group.active = false;
            var monitor = ctx.state.campMonitors[antiCampDefinitions[event.name].monitor];
            if (monitor && monitor.occupied && Number.isFinite(event.atUnixMilli))
                group.deadline = event.atUnixMilli + antiCampRespawnMilliseconds;
            return;
        }
        if (activeGroups().indexOf(event.name) < 0 || !AuthoredStrikeCommon.observeSquad(ctx, event)) return;
        ctx.state.clearedGroups[event.name] = true;
        if (!activeGroups().every(function(name) { return ctx.state.clearedGroups[name]; })) return;
        if (ctx.state.phase === "gate-defense") {
            if (ctx.state.gateWave < gateWaves.length) gateWave(ctx.state.gateWave + 1);
            else {
                ctx.state.gateComplete = true;
                music("gate", false);
                present("gate-open");
                ctx.state.phase = "reach-phogoth";
                effect("gate-open");
                objective("reach-phogoth");
            }
        } else if (ctx.state.reinforcementRound < suffixes.length) {
            reinforcement(ctx.state.reinforcementRound + 1);
        }
    });
    ctx.on("strike.monitor", function(event) {
        if (!arenaActive() || !AuthoredStrikeCommon.accept(ctx.state, event) ||
            (event.name !== "pm_anti_camp" && event.name !== "pm_anti_camp_upper") ||
            !Number.isInteger(event.count) || event.count < 0 || !Number.isInteger(event.sequence) || event.sequence <= 0) return;
        var monitor = ctx.state.campMonitors[event.name] || (ctx.state.campMonitors[event.name] = {});
        if (!MissionCommon.newerSequence(monitor, event.sequence)) return;
        monitor.sequence = event.sequence;
        monitor.occupied = event.count > 0;
        Object.keys(antiCampDefinitions).forEach(function(name) {
            if (antiCampDefinitions[name].monitor !== event.name) return;
            // Leaving cancels future recurrence. Already live enemies can
            // pursue; occupancy is not a request to despawn an active threat.
            if (!monitor.occupied) delete ctx.state.antiCamp[name].deadline;
            else spawnAntiCamp(name);
        });
    });
    ctx.on("strike.anti-camp.elapsed", function(event) {
        if (!arenaActive() || !AuthoredStrikeCommon.accept(ctx.state, event) ||
            !Object.prototype.hasOwnProperty.call(antiCampDefinitions, event.name)) return;
        var group = ctx.state.antiCamp[event.name];
        if (event.revision !== group.revision || event.deadline !== group.deadline ||
            !Number.isFinite(event.atUnixMilli) || event.atUnixMilli < group.deadline) return;
        delete group.deadline;
        spawnAntiCamp(event.name);
    });
    ctx.on("strike.actor", function(event) {
        if (event.name !== "phogoth") return;
        var health = AuthoredStrikeCommon.observeActor(ctx.state, event);
        if (ctx.state.phase === "phogoth-chained" && health !== null && health > 0 && health < 15) {
            ctx.state.phase = "phogoth";
            ctx.state.bossReleased = true;
            effect("phogoth-release");
            reinforcement(1);
            // F55:41 is wormway, the installed map14 boss region. First
            // qualified damage is the reconstructed combat activation event.
            music("boss", true);
        }
        completeBoss();
    });
    ctx.on("strike.actor.killed", function(event) {
        if (event.name !== "phogoth") return;
        AuthoredStrikeCommon.observeKill(ctx.state, event);
        completeBoss();
    });
    ctx.on("strike.observation.restarted", function() {
        AuthoredStrikeCommon.restartObservations(ctx.state);
        forgetCampingObservations();
        restoreMusic();
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (ctx.state.completed || !ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        // A proposed wipe can still be cancelled. Retire the playing native
        // occurrence only after the owned checkpoint reload commits.
        stopMusic();
        AuthoredStrikeCommon.retry(ctx.state);
        if (ctx.state.scene === "gatehouse" && !ctx.state.gateComplete) {
            ctx.state.gateWave = 0;
            ctx.state.travelCleared = {};
        }
        if (ctx.state.scene === "pits") ctx.state.bossStarted = false;
        ctx.state.clearedGroups = {};
        enterEncounter();
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (MissionCommon.isCheckpointWipe(event) && (ctx.state.phase === "gate-defense" ||
            ctx.state.phase === "phogoth-chained" || ctx.state.phase === "phogoth" ||
            event.checkpointWipe === true && (MissionCommon.checkpointScene(ctx.state, event) === "gatehouse" && ctx.state.phase === "deploy-ghost" ||
                ctx.state.gateComplete && ctx.state.phase === "reach-phogoth" &&
                    (MissionCommon.checkpointScene(ctx.state, event) === "gatehouse" || MissionCommon.checkpointScene(ctx.state, event) === "route-5")))) {
            var wasInterrupted = ctx.state.interrupted;
            MissionCommon.interruptCheckpoint(ctx.state, event);
            if (!wasInterrupted && ctx.state.interrupted && event.checkpointWipe !== true) stopMusic();
            if (event.checkpointWipe !== true) forgetCampingObservations();
        }
    });
    ctx.on("player.respawned", function(event) {
        if (event.checkpointCancelled === true) {
            if (event.scene === MissionCommon.checkpointScene(ctx.state) && event.epoch === ctx.state.sceneEpoch) {
                MissionCommon.finishCheckpointCancellation(ctx.state, event);
                ctx.state.interrupted = false;
                restoreMusic();
            }
            return;
        }
        if (event.scene === MissionCommon.checkpointScene(ctx.state) && event.epoch === ctx.state.sceneEpoch && ctx.state.interrupted) {
            MissionCommon.finishCheckpointCancellation(ctx.state, event);
            ctx.state.interrupted = false;
            AuthoredStrikeCommon.restartObservations(ctx.state);
            forgetCampingObservations();
            restoreMusic();
        }
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"summoning-pits"});
    });
})
