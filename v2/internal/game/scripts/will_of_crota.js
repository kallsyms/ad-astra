(function(ctx) {
    function refreshMusic() { ctx.emit("encounter.activate", {id:"music-state"}); }
    function present(id) { MissionCommon.presentation(ctx, id); }
    function recoverUnavailableFinalActor() {
        if (ctx.state.completed || ctx.state.scene !== "jovian" || ctx.state.phase !== "omnigul") return;
        var proof = AuthoredStrikeCommon.unavailableActorRecovery(ctx.state, "omnigul_final", ctx.state.finalRecovery,
            ctx.state.finalRetiredProof);
        if (!proof) return;
        // A newer published life can retire while active gameplay is held.
        ctx.state.finalRecovery = {generation:proof.generation, epoch:proof.epoch, issued:true};
        ctx.emit("encounter.activate", {id:"recover-final"});
    }
    // Original Dark Below route: entering the first defense starts it. The
    // authored but unused Terrestrial Ghost is not an extra interaction gate.
    // Counts and subwave boundaries are reconstruction policy. Native AI and
    // shields remain responsible for combat, not server damage simulation.
    var defense = {
        indoor_initial: {groups:["sq_fallen_initial01", "sq_fallen_initial02", "sq_fallen_initial03", "sq_fallen_shanks"], next:"indoor_hive"},
        indoor_hive: {groups:["sq_hive_trash00", "sq_hive_trash01", "sq_hive_trash04", "sq_hive_trash05"], next:"indoor_final"},
        indoor_final: {groups:["sq_fallen_captain02", "sq_fallen_stealth", "sq_hive_trash06"]},
        outdoor_initial: {groups:["sq_phase02_initial01", "sq_phase02_initial02", "sq_fallen_sniper01", "sq_fallen_sniper02"], next:"outdoor_reinforcements"},
        outdoor_reinforcements: {groups:["sq_phase02_reinforce01", "sq_phase02_reinforce01_1", "sq_phase02_reinforce02", "sq_phase02_reinforce02_1"], next:"outdoor_baron"},
        outdoor_baron: {groups:["sq_objective_endsquad"]}
    };
    function objective(phase, name) {
        ctx.state.phase = phase;
        ctx.emit("objective.activate", {id:name});
    }
    function beginDefense(name) {
        ctx.state.stage = name;
        ctx.state.stageCleared = {};
        defense[name].groups.forEach(function(group) { delete ctx.state.squads[group]; });
        ctx.emit("encounter.activate", {id:name});
    }
    function restoreCompletedTerrestrial() {
        // Fresh source controllers must retain both earned door/laser effects.
        // No defense cohort is admitted after the final outdoor clear.
        ctx.state.stage = null;
        ctx.emit("objective.complete", {id:"terrestrial"});
        ctx.emit("objective.complete", {id:"fallen"});
        objective("reach_jovian", "jovian");
    }
    function finishBoss() {
        if (ctx.state.phase !== "omnigul" || !AuthoredStrikeCommon.actorDead(ctx.state, "omnigul_final")) return;
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        ctx.emit("objective.complete", {id:"omnigul"});
        present("complete");
        ctx.emit("activity.complete", {id:"will-of-crota"});
    }
    ctx.on("activity.created", function() {
        AuthoredStrikeCommon.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.bossReinforcements = 0;
        ctx.state.terrestrialComplete = false;
        ctx.state.hillsideThrallsStarted = false;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase === "loading") {
            ctx.state.presentationArrivalPending = true;
            objective("reach_terrestrial", "track");
        }
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || ctx.state.interrupted || event.id === ctx.state.scene ||
            event.epoch !== ctx.state.sceneEpoch || event.observationEpoch !== ctx.state.observationEpoch) return;
        // Ordinary re-entry restores retained controller authority. It must
        // neither respawn earned cohorts nor forget clears already observed.
        AuthoredStrikeCommon.enterScene(ctx.state, event.id);
        if (event.id === "terrestrial" && ctx.state.phase === "reach_terrestrial") {
            objective("indoor", "terrestrial");
            beginDefense("indoor_initial");
        } else if (event.id === "terrestrial" && ctx.state.terrestrialComplete && ctx.state.phase === "reach_jovian") {
            restoreCompletedTerrestrial();
        } else if (event.id === "jovian" && ctx.state.phase === "reach_jovian") {
            objective("jovian_door", "jovian");
        }
        if (ctx.state.presentationArrivalPending) {
            present("arrival");
            delete ctx.state.presentationArrivalPending;
        }
        refreshMusic();
    });
    ctx.on("strike.squad", function(event) {
        var stage = defense[ctx.state.stage];
        if (!stage || (ctx.state.phase !== "indoor" && ctx.state.phase !== "outdoor") ||
            stage.groups.indexOf(event.name) < 0 || !AuthoredStrikeCommon.observeSquad(ctx, event)) return;
        ctx.state.stageCleared[event.name] = true;
        if (!stage.groups.every(function(name) { return ctx.state.stageCleared[name]; })) return;
        if (stage.next) {
            beginDefense(stage.next);
        } else if (ctx.state.phase === "indoor") {
            ctx.emit("objective.complete", {id:"terrestrial"});
            objective("outdoor", "fallen");
            beginDefense("outdoor_initial");
            // Source md_010_60 is dome_c-gated; dense recordings place it at
            // outdoor Eliminate Fallen. The earned boundary is best effort.
            present("fallen-warning");
        } else {
            ctx.state.stage = null;
            ctx.state.terrestrialComplete = true;
            ctx.emit("objective.complete", {id:"fallen"});
            objective("reach_jovian", "jovian");
        }
    });
    ctx.on("strike.interaction", function(event) {
        if (!AuthoredStrikeCommon.accept(ctx.state, event) || event.name !== "jovian_ghost" || ctx.state.phase !== "jovian_door") return;
        ctx.emit("objective.complete", {id:"jovian"});
        objective("pursuit", "pursuit");
        ctx.emit("encounter.activate", {id:"pursuit"});
    });
    ctx.on("strike.trigger", function(event) {
        if (!AuthoredStrikeCommon.accept(ctx.state, event) || ctx.state.phase !== "pursuit") return;
        // The source recordings place this instruction at the first Omnigul
        // appearance. Use its authored entry volume after the Ghost door;
        // the final chamber remains a separate combat admission boundary.
        if (ctx.state.scene === "jovian" && event.name === "omnigul_reveal") present("boss");
        if (event.name === "hillside" && !ctx.state.hillsideStarted) {
            ctx.state.hillsideStarted = true;
            ctx.emit("encounter.activate", {id:"pursuit_hillside"});
        }
        // The authored final-hillside volume is beyond the Ogre/Knights and
        // before the final chamber. Six fixed Cursed Thralls are optional and
        // once per attempt, matching the other pursuit cohorts. Reconnect and
        // true scene re-entry do not issue another allocation. Self-explosion
        // is native behavior, not a server-inferred personal kill or clear.
        if (ctx.state.scene === "jovian" && event.name === "final_hillside" &&
            ctx.state.hillsideStarted && !ctx.state.hillsideThrallsStarted) {
            ctx.state.hillsideThrallsStarted = true;
            ctx.emit("encounter.activate", {id:"pursuit_thralls"});
        }
        // Pursuit can be traversed without exterminating every add. The final
        // chamber's own trigger, after the Ghost door, starts the final actor.
        if (event.name === "final_chamber") {
            ctx.emit("objective.complete", {id:"pursuit"});
            objective("omnigul", "omnigul");
            ctx.state.bossReinforcements = 0;
            delete ctx.state.finalRecovery;
            delete ctx.state.finalRetiredProof;
            ctx.emit("encounter.activate", {id:"omnigul"});
        }
    });
    ctx.on("strike.actor", function(event) {
        var health = AuthoredStrikeCommon.observeActor(ctx.state, event);
        if (event.name !== "omnigul_final" || ctx.state.phase !== "omnigul") return;
        finishBoss();
        if (ctx.state.completed || health === null || health <= 0) return;
        // Approximately quarter-health reinforcements are explicit policy,
        // not an inferred native threshold or a prerequisite for boss death.
        var thresholds = [11, 7, 3];
        while (ctx.state.bossReinforcements < thresholds.length && health <= thresholds[ctx.state.bossReinforcements]) {
            ctx.state.bossReinforcements++;
            ctx.emit("encounter.activate", {id:"omnigul_adds_" + ctx.state.bossReinforcements});
        }
    });
    ctx.on("strike.actor.killed", function(event) {
        if (event.name !== "omnigul_final" || ctx.state.phase !== "omnigul") return;
        AuthoredStrikeCommon.observeKill(ctx.state, event);
        finishBoss();
    });
    ctx.on("strike.observation.restarted", function() {
        recoverUnavailableFinalActor();
        delete ctx.state.finalRetiredProof;
        AuthoredStrikeCommon.restartObservations(ctx.state);
        refreshMusic();
    });
    ctx.on("strike.will-final.recovery.acknowledged", function(event) {
        if (!AuthoredStrikeCommon.accept(ctx.state, event)) return;
        var pending = ctx.state.finalRecovery;
        var actor = ctx.state.actors.omnigul_final;
        if (pending && pending.epoch === ctx.state.sceneEpoch && actor &&
            Number.isInteger(event.generation) && event.generation > 0 && event.generation !== pending.generation &&
            actor.generation === event.generation && actor.authorityGeneration === event.generation && actor.sequence === event.sequence)
            delete ctx.state.finalRecovery;
    });
    ctx.on("strike.will-final.retirement-qualified", function(event) {
        if (!AuthoredStrikeCommon.accept(ctx.state, event) || ctx.state.phase !== "omnigul") return;
        var actor = ctx.state.actors.omnigul_final;
        if (actor && actor.generation === event.generation && actor.authorityGeneration === event.generation &&
            actor.sequence === event.sequence && actor.retired === true && actor.bodyVitality === 0)
            ctx.state.finalRetiredProof = {generation:event.generation, sequence:event.sequence,
                epoch:ctx.state.sceneEpoch, observationEpoch:ctx.state.observationEpoch};
    });
    ctx.on("combat.report", function(event) {
        var wasInterrupted = ctx.state.interrupted;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (MissionCommon.isCheckpointWipe(event) && !ctx.state.completed) MissionCommon.interruptCheckpoint(ctx.state, event);
        if (!wasInterrupted && ctx.state.interrupted) refreshMusic();
    });
    ctx.on("player.respawned", function(event) {
        if (event.checkpointCancelled === true) {
            if (event.scene === MissionCommon.checkpointScene(ctx.state) && event.epoch === ctx.state.sceneEpoch) {
                MissionCommon.finishCheckpointCancellation(ctx.state, event);
                ctx.state.interrupted = false;
                refreshMusic();
            }
            return;
        }
        if (event.scene === MissionCommon.checkpointScene(ctx.state) && event.epoch === ctx.state.sceneEpoch) {
            MissionCommon.finishCheckpointCancellation(ctx.state, event);
            ctx.state.interrupted = false;
            refreshMusic();
        }
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        // Retry has committed its native reload. Retire the old occurrence
        // before a reconstructed same-cue encounter can start a new one.
        ctx.emit("encounter.activate", {id:"music-stop"});
        delete ctx.state.finalRecovery;
        delete ctx.state.finalRetiredProof;
        AuthoredStrikeCommon.retry(ctx.state);
        ctx.state.sceneEpoch = event.epoch;
        if (event.scene === "terrestrial") {
            if (ctx.state.terrestrialComplete) restoreCompletedTerrestrial();
            else {
                objective("indoor", "terrestrial");
                beginDefense("indoor_initial");
            }
        } else if (event.scene === "jovian") {
            ctx.state.hillsideStarted = false;
            ctx.state.hillsideThrallsStarted = false;
            ctx.state.bossReinforcements = 0;
            ctx.emit("objective.complete", {id:"pursuit_thralls"});
            objective("jovian_door", "jovian");
        }
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (ctx.state.phase !== "mission_complete") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"will-of-crota"});
    });
})
