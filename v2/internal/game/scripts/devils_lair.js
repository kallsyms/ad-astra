(function(ctx) {
    function present(id) { MissionCommon.presentation(ctx, id); }
    // Capture-supported composition/order, conservative server policy for
    // subwave boundaries. Retail overlap/timers are not recovered. No elapsed
    // time, cumulative kill count or initial clear state completes an encounter.
    var stages = {
        "1a": {wave:1, groups:["sq_objective_fallen01a", "sq_objective_fallen01b"], next:"1b"},
        "1b": {wave:1, groups:["sq_objective_fallen01c"], next:"1c"},
        "1c": {wave:1, groups:["sq_objective_fallen01d", "sq_objective_fallen01e"], next:"2a"},
        "2a": {wave:2, groups:["sq_objective_fallen02b", "sq_objective_fallen02c"], next:"2b"},
        "2b": {wave:2, groups:["sq_objective_fallen02d", "sq_objective_fallen02e"], next:"3a"},
        "3a": {wave:3, groups:["sq_objective_hive01", "sq_objective_hive02", "sq_objective_fallen03a", "sq_objective_fallen03b"], next:"3b"},
        "3b": {wave:3, groups:["sq_objective_hive03", "sq_objective_hive04"], next:"3c"},
        "3c": {wave:3, groups:["sq_objective_fallen01d", "sq_objective_fallen01e"], next:"3d"},
        "3d": {wave:3, groups:["sq_objective_fallen02d", "sq_objective_fallen02e"], next:"3e"},
        "3e": {wave:3, groups:["sq_objective_fallen03a", "sq_objective_fallen03b", "sq_objective_fallen03c"], gate:["sq_objective_fallen03c"]}
    };
    var sepiksGuards = ["sq_bossbattle_fallen01", "sq_bossbattle_fallen02", "sq_bossbattle_fallen03", "sq_bossbattle_fallen04"];
    var sepiksAdds = ["sq_bossbattle_reinf01", "sq_bossbattle_reinf02"];
    // Supported server combat policy, not thresholds recovered from the client.
    var sepiksReinforcementHealthThresholds = [10, 6];
    function integer(n) { return Number.isSafeInteger(n) && n > 0; }
    function finished() { return ctx.state.phase === "mission_complete" || ctx.state.phase === "postgame"; }
    function activeGroups() {
        if (ctx.state.scene === "refinery" && /^refinery_wave_/.test(ctx.state.phase)) {
            var s = stages[ctx.state.stage]; return s ? s.groups : [];
        }
        if (ctx.state.phase === "walker") return ["sq_tank"];
        if (ctx.state.phase === "sepiks_guards") return sepiksGuards;
        if (ctx.state.phase === "sepiks") return ["sq_bossbattle_boss01"].concat(ctx.state.sepiksReinforcements && ctx.state.sepiksReinforcements.round > 0 ? sepiksAdds : []);
        return [];
    }
    function knownGroup(scene, name) {
        if (scene === "blast") return name === "sq_tank";
        if (scene === "lair") return name === "sq_bossbattle_boss01" || sepiksGuards.indexOf(name) >= 0 || sepiksAdds.indexOf(name) >= 0;
        return scene === "refinery" && Object.keys(stages).some(function(key) {
            return stages[key].groups.indexOf(name) >= 0;
        });
    }
    function objective(phase, name) {
        ctx.state.phase = phase;
        ctx.emit("objective.activate", {id:name});
    }
    function combatMusic(id) {
        if (ctx.state.combatMusic === id) return;
        // Both controller pairs update the shared Wwise music activity State.
        // Reset the preceding controller before arming the next one.
        if (ctx.state.combatMusic)
            ctx.emit("encounter.activate", {id:"devils_lair_music_" + ctx.state.combatMusic + "_stop"});
        ctx.state.combatMusic = id;
        if (id) ctx.emit("encounter.activate", {id:"devils_lair_music_" + id + "_start"});
    }
    function resetWitnesses(names) {
        names.forEach(function(name) {
            var old = ctx.state.squads[name];
            ctx.state.squads[name] = {sequence:old ? old.sequence : 0, active:false, cleared:false};
        });
    }
    function interruptObservations() {
        if (ctx.state.sepiksReinforcements) delete ctx.state.sepiksReinforcements.healthRaw;
        activeGroups().forEach(function(name) {
            var squad = ctx.state.squads[name];
            if (!squad) return;
            MissionCommon.interruptSquad(squad, "savedClear");
            delete squad.memberCount;
            delete squad.populationWitness;
        });
    }
    // Reconstruction: two four-add rounds at quantized body-vitality raw10
    // and raw6. These are policy choices, not recovered retail thresholds.
    function maybeSepiksReinforcements() {
        var r = ctx.state.sepiksReinforcements;
        if (ctx.state.phase !== "sepiks" || ctx.state.interrupted || !r ||
            r.round >= sepiksReinforcementHealthThresholds.length || !integer(r.healthRaw) ||
            r.healthRaw > sepiksReinforcementHealthThresholds[r.round]) return;
        var boss = ctx.state.squads.sq_bossbattle_boss01;
        if (boss && boss.cleared) return;
        if (r.round > 0 && !sepiksAdds.every(function(name) {
            var squad = ctx.state.squads[name]; return squad && squad.active && squad.cleared;
        })) return;
        r.round++;
        resetWitnesses(sepiksAdds); // retain sequence watermarks; discard old clear evidence
        ctx.emit("encounter.activate", {id:"devils_lair_sepiks_reinforcements_" + r.round});
    }
    ctx.on("strike.sepiks.vitality", function(event) {
        if (ctx.state.checkpointPending) return;
        if (!ctx.state.ready || ctx.state.scene !== "lair" || event.scene !== "lair" ||
            event.epoch !== ctx.state.sceneEpoch || !integer(event.sequence) ||
            event.sequence > 4294967295 || !Number.isInteger(event.raw) || event.raw < 0 || event.raw > 15 ||
            event.sequence <= (ctx.state.sepiksHealthSequence || 0) || finished()) return;
        ctx.state.sepiksHealthSequence = event.sequence;
        var r = ctx.state.sepiksReinforcements;
        if (ctx.state.phase !== "sepiks" || !r) return;
        if (ctx.state.interrupted) { delete r.healthRaw; return; }
        r.healthRaw = event.raw;
        maybeSepiksReinforcements();
    });
    function stage(id) {
        ctx.state.stage = id;
        ctx.state.phase = "refinery_wave_" + stages[id].wave;
        resetWitnesses(stages[id].groups);
        ctx.emit("encounter.activate", {id:"devils_lair_refinery_" + id});
    }
    ctx.on("strike.refinery.cage.retired", function(event) {
        if (ctx.state.scene !== "refinery" || ctx.state.phase !== "reach_blast" ||
            ctx.state.interrupted || event.epoch !== ctx.state.sceneEpoch ||
            !integer(event.generation) || !integer(event.sequence) ||
            ["orb", "cylinder"].indexOf(event.name) < 0 || ctx.state.refineryAlarmStopped) return;
        if (!ctx.state.refineryCageRetirements) ctx.state.refineryCageRetirements = {};
        var previous = ctx.state.refineryCageRetirements[event.name];
        if (previous && event.sequence <= previous.sequence) return;
        ctx.state.refineryCageRetirements[event.name] = {
            generation:event.generation, sequence:event.sequence
        };
        if (!ctx.state.refineryCageRetirements.orb || !ctx.state.refineryCageRetirements.cylinder) return;
        ctx.state.refineryAlarmStopped = true;
        ctx.emit("encounter.activate", {id:"devils_lair_refinery_alarm_stop"});
    });
    ctx.on("strike.refinery.mesh.retired", function(event) {
        var names = {1:["laser", "behavior1", "behavior2"], 2:["laser", "behavior1", "behavior2", "behavior3"]};
        var cohort = names[event.wave];
        if (!cohort || ctx.state.scene !== "refinery" || ctx.state.interrupted ||
            ctx.state.phase !== "refinery_wave_" + (event.wave + 1) ||
            event.epoch !== ctx.state.sceneEpoch || !integer(event.generation) || !integer(event.sequence) ||
            cohort.indexOf(event.name) < 0 || ctx.state.refineryAlarmStopped) return;
        if (!ctx.state.refineryMeshRetirements) ctx.state.refineryMeshRetirements = {};
        var key = "wave" + event.wave;
        var retired = ctx.state.refineryMeshRetirements[key] || {};
        if (retired.applied || (retired[event.name] && event.sequence <= retired[event.name].sequence)) return;
        retired[event.name] = {generation:event.generation, sequence:event.sequence};
        ctx.state.refineryMeshRetirements[key] = retired;
        if (!cohort.every(function(name) { return retired[name]; })) return;
        retired.applied = true;
        // Native5187/6187 select2/4 after the matching retired-object reports.
        // Their additional delays and exact producers are unresolved. This is
        // an earned phase anchor, without changing the existing activation age.
        ctx.emit("encounter.activate", {id:"devils_lair_refinery_music_" + (event.wave === 1 ? 2 : 4)});
    });
    function startScene(scene, epoch) {
        combatMusic(null);
        var firstLairArrival = scene === "lair" && ctx.state.phase === "reach_lair";
        delete ctx.state.checkpointTarget;
        delete ctx.state.checkpointPending;
        var walkerPresented = scene === "blast" && ctx.state.walkerApproachEpoch === ctx.state.sceneEpoch;
        delete ctx.state.walkerApproachEpoch;
        // A player may leave before optional cage feedback arrives. Retire the
        // global Refinery controllers at committed Blast admission, never at
        // the earlier travel objective or by holding gameplay for audio.
        if (scene === "blast" && ctx.state.scene === "refinery" && !ctx.state.refineryAlarmStopped) {
            ctx.state.refineryAlarmStopped = true;
            ctx.emit("encounter.activate", {id:"devils_lair_refinery_alarm_stop"});
        }
        ctx.state.scene = scene;
        ctx.state.sceneEpoch = epoch;
        ctx.state.squads = {};
        ctx.state.sepiksHealthSequence = 0;
        ctx.state.sepiksReinforcements = null;
        ctx.state.routeEncounters = {};
        ctx.state.interrupted = false;
        ctx.state.stage = null;
        if (scene === "refinery") {
            ctx.state.refineryCageRetirements = {};
            ctx.state.refineryMeshRetirements = {};
            ctx.state.refineryAlarmStopped = false;
            objective("barrier", "devils_lair_barrier");
        }
        if (scene === "blast") {
            ctx.state.walker = {stage:0, sequences:{}};
            if (walkerPresented) ctx.state.phase = "walker";
            else objective("walker", "devils_lair_walker");
            ctx.emit("encounter.activate", {id:"devils_lair_walker"});
        }
        if (scene === "lair") {
            if (firstLairArrival) present("lair");
            objective("sepiks_guards", "devils_lair_sepiks_guards");
            ctx.emit("encounter.activate", {id:"devils_lair_sepiks_guards"});
        }
    }
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.sceneEpoch = 0;
        ctx.state.ready = true;
        objective("reach_refinery", "devils_lair_reach_refinery");
    });
    ctx.on("strike.route.arrived", function(event) {
        if (!ctx.state.ready || !integer(event.epoch) || event.epoch <= ctx.state.sceneEpoch) return;
        var expected = {reach_refinery:"refinery", reach_blast:"blast", reach_lair:"lair"}[ctx.state.phase];
        if (!expected || event.id !== expected) return;
        startScene(expected, event.epoch);
    });
    ctx.on("strike.sensor.signal", function(event) {
        // Native8731 trigger47 precedes phase4/controller-map2 at8735 and
        // Blast scene8770. Publish routing now, but retain the current scene
        // and phase until the adapter proves the new scene is gameplay-ready.
        if (event.name === "blast_approach") {
            if (!ctx.state.ready || ctx.state.scene !== "refinery" ||
                ctx.state.phase !== "reach_blast" || ctx.state.interrupted ||
                !integer(event.epoch) || event.epoch !== ctx.state.sceneEpoch ||
                ctx.state.walkerApproachEpoch === event.epoch) return;
            ctx.state.walkerApproachEpoch = event.epoch;
            ctx.emit("objective.activate", {id:"devils_lair_walker"});
            return;
        }
        if (ctx.state.scene !== "refinery" || event.epoch !== ctx.state.sceneEpoch ||
            ctx.state.interrupted || finished() ||
            ["refinery_trash", "refinery_playfight"].indexOf(event.name) < 0) return;
        if (!ctx.state.routeEncounters) ctx.state.routeEncounters = {};
        if (ctx.state.routeEncounters[event.name]) return;
        ctx.state.routeEncounters[event.name] = true;
        ctx.emit("encounter.activate", {id:"devils_lair_" + event.name});
    });
    ctx.on("strike.interaction.completed", function(event) {
        if (ctx.state.phase !== "barrier" || ctx.state.interrupted ||
            event.id !== "barrier" || event.epoch !== ctx.state.sceneEpoch) return;
        objective("refinery_wave_1", "devils_lair_defend_barrier");
        stage("1a");
    });
    // Observed July27 ordering, not recovered retail script predicates. Each
    // command retains its own authoritative route/script delta; no timer replay.
    ctx.on("strike.walker.report", function(event) {
        if (ctx.state.checkpointPending) return;
        if (ctx.state.phase !== "walker" || ctx.state.scene !== "blast" ||
            event.scene !== "blast" || event.epoch !== ctx.state.sceneEpoch ||
            !integer(event.sequence) || event.sequence > 4294967295 ||
            !Number.isInteger(event.value) || event.value < 0 || event.value > 4294967295 ||
            ["skiff_passenger", "walker_dropship", "walker_tank"].indexOf(event.name) < 0) return;
        var w = ctx.state.walker;
        if (!w || event.sequence <= (w.sequences[event.name] || 0)) return;
        w.sequences[event.name] = event.sequence;
        if (ctx.state.interrupted) return;
        var steps = [
            ["skiff_passenger", 1, "route_0"],
            ["walker_dropship", 2, "route_1"],
            ["walker_dropship", 3, "release"],
            ["skiff_passenger", 2, "depart"],
            ["walker_dropship", 5, "depart_0"],
            ["walker_dropship", 6, "depart_1"],
            ["walker_tank", 9, "support"]
        ];
        var step = steps[w.stage];
        if (!step || event.name !== step[0] || event.value !== step[1]) return;
        w.stage++;
        ctx.emit("encounter.activate", {id:"devils_lair_walker_" + step[2]});
    });
    ctx.on("strike.squad.state", function(event) {
        if (ctx.state.checkpointPending) return;
        if (finished() || !ctx.state.ready || event.scene !== ctx.state.scene ||
            event.epoch !== ctx.state.sceneEpoch || !knownGroup(event.scene, event.name) ||
            !integer(event.sequence) || event.sequence > 4294967295 || !Number.isInteger(event.state) || event.state < 0 || event.state > 7 ||
            (event.memberCount !== undefined && (!Number.isInteger(event.memberCount) || event.memberCount < 0 || event.memberCount > 63))) return;
        var squad = ctx.state.squads[event.name] || {sequence:0, active:false, cleared:false};
        if (!MissionCommon.observeState(squad, event)) return;
        ctx.state.squads[event.name] = squad;
        // Track every admitted named group's watermark, even outside its stage.
        // Reuse resets witnesses, not sequence history within this lifetime.
        var groups = activeGroups();
        if (groups.indexOf(event.name) < 0) return;
        if (ctx.state.interrupted) {
            squad.active = false; squad.cleared = false; delete squad.memberCount; delete squad.populationWitness; return;
        }
        if (event.scene === "refinery") {
            // G disproved sparse3->2, but X reached4->2 without field3.
            // Field3 counts AI-reference matches, not all actors. Native4 has
            // an independent actor-activity threshold witness.
            MissionCommon.observePopulationClear(squad, event, {
                reopenOnPresence:true, trackEveryCount:true, positiveState3:true
            });
        } else {
            var lairGuard = event.scene === "lair" && (sepiksGuards.indexOf(event.name) >= 0 || sepiksAdds.indexOf(event.name) >= 0);
            // Z lair guards and W walker report positive state3 before clear.
            // W checkpoint seq22 is followed by sparse3 during visible combat.
            // Unlike native4, this witness needs a same-report positive count
            // and an observed zero population before a later state2 clears.
            MissionCommon.observePopulationClear(squad, event, {
                reopenOnPresence:lairGuard, trackEveryCount:false,
                positiveState3:(event.scene === "blast" && event.name === "sq_tank") || lairGuard
            });
        }
        // Reconstruction: the first fresh active report in the earned fight
        // phase arms its source-linked music controller. A boss observed while
        // defenders still own the objective cannot start combat music. Native
        // music playlists, loops and fades remain client-owned.
        if (squad.active && !squad.cleared) {
            if (ctx.state.phase === "walker" && event.name === "sq_tank") combatMusic("walker");
            if (ctx.state.phase === "sepiks" && event.name === "sq_bossbattle_boss01") combatMusic("sepiks");
        }
        maybeSepiksReinforcements();
        var definition = ctx.state.scene === "refinery" ? stages[ctx.state.stage] : null;
        var gate = ctx.state.phase === "sepiks" ? ["sq_bossbattle_boss01"] : (definition && definition.gate ? definition.gate : groups);
        if (!gate.every(function(name) { return ctx.state.squads[name] && ctx.state.squads[name].cleared; })) return;
        if (definition) {
            if (!definition.next || stages[definition.next].wave !== definition.wave)
                ctx.emit("objective.complete", {id:"devils_lair_refinery_wave_" + definition.wave});
            if (definition.next) stage(definition.next);
            else { ctx.state.stage = null; objective("reach_blast", "devils_lair_reach_blast"); }
        } else if (ctx.state.phase === "walker") {
            combatMusic(null);
            ctx.emit("objective.complete", {id:"devils_lair_walker"});
            objective("reach_lair", "devils_lair_reach_lair");
        } else if (ctx.state.phase === "sepiks_guards") {
            objective("sepiks", "devils_lair_sepiks");
            resetWitnesses(["sq_bossbattle_boss01"]);
            ctx.state.sepiksReinforcements = {round:0};
            ctx.emit("encounter.activate", {id:"devils_lair_sepiks"});
        } else if (ctx.state.phase === "sepiks") {
            combatMusic(null);
            // The projector derives the reconstructed end phase index from the
            // authored phase list. This marker is persisted with completion.
            ctx.state.postgameControllerPhase = "complete";
            ctx.state.phase = "mission_complete";
            ctx.state.sepiksReinforcements = null;
            ctx.emit("objective.complete", {id:"devils_lair_sepiks"});
            present("complete");
            ctx.emit("activity.complete", {id:"devils-lair"});
        }
    });
    ctx.on("combat.report", function(event) {
        if (!ctx.state.ready || finished() || ["kill", "death"].indexOf(event.kind) < 0) return;
        if (!MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat)) return;
        if (MissionCommon.isCheckpointWipe(event)) {
            if (activeGroups().length || ctx.state.phase === "barrier") {
                // A proposed modern checkpoint may still be cancelled. Keep
                // its current music until the new scene lifetime commits;
                // legacy confirmed interruption retires it immediately.
                if (event.checkpointWipe !== true) combatMusic(null);
                MissionCommon.interruptCheckpoint(ctx.state, event);
                if (event.checkpointWipe === true) ctx.state.checkpointPending = true;
                else interruptObservations();
            }
        }
        MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
    });
    // Owned respawn resumes observation only. It does not respawn NPCs or infer
    // a retail checkpoint rollback. A fresh active report reopens saved clears.
    ctx.on("player.respawned", function(event) {
        if (event.checkpointCancelled === true) {
            if (event.scene === MissionCommon.checkpointScene(ctx.state) && event.epoch === ctx.state.sceneEpoch) {
                MissionCommon.finishCheckpointCancellation(ctx.state, event);
                ctx.state.interrupted = false;
                delete ctx.state.checkpointPending;
            }
            return;
        }
        if (!ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        if (ctx.state.checkpointPending) interruptObservations();
        delete ctx.state.checkpointPending;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        activeGroups().forEach(function(name) {
            var squad = ctx.state.squads[name];
            if (!squad) return;
            MissionCommon.resumeSquad(squad, "savedClear");
            if (squad.cleared) squad.memberCount = 0; else delete squad.memberCount;
        });
    });
    // Ordinary reconnect retires only the obsolete modern wipe metadata.
    ctx.on("strike.observation.restarted", function() {
        if (!ctx.state.checkpointTarget) return;
        MissionCommon.retireCheckpointTarget(ctx.state);
        delete ctx.state.checkpointPending;
    });
    // BAP supplies this only after a real checkpoint/new-scene lifetime, never
    // from a raw sensed clear. Restart refinery at its console, bosses at entry.
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.ready || finished() || !integer(event.epoch) ||
            event.epoch <= ctx.state.sceneEpoch || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            ["refinery", "blast", "lair"].indexOf(event.scene) < 0) return;
        if (!ctx.state.interrupted && !activeGroups().length && ctx.state.phase !== "barrier") return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        startScene(event.scene, event.epoch);
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (ctx.state.phase !== "mission_complete") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"devils-lair"});
    });
})
