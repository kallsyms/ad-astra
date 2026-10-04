(function(ctx) {
    var defenseWaves = {defend_wave_1:[30,31,32], defend_wave_2:[33,35,37,38,39], defend_wave_3:[40,42]};
    function objective(phase, name) {
        ctx.state.phase = phase;
        ctx.state.interaction = {};
        ctx.emit("objective.activate", {id:name});
    }
    ctx.on("activity.ready", function() {
        if (ctx.state.phase === "loading") objective("link_sparrow", "warmind_link_sparrow");
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.phase === "postgame") return;
        if (!MissionCommon.accountCombat(ctx.state, event, MissionCommon.storyCombat)) return;
        if (event.kind === "death") {
            if (ctx.state.phase === "infiltrate_skywatch") {
                ctx.state.infiltrationInterrupted = true;
                if (ctx.state.pipeRoom) ctx.state.pipeRoom.active = false;
                var pipes = ctx.state.pipeEncounters;
                if (pipes) Object.keys(pipes.squads).forEach(function(name) {
                    var squad = pipes.squads[name];
                    squad.active = !!squad.active || !!squad.present;
                    MissionCommon.interruptSquad(squad, "completedBeforeInterruption");
                    delete squad.present;
                });
            }
            var wave = defenseWaves[ctx.state.phase];
            if (wave) {
                ctx.state.defenseInterrupted = true;
                wave.forEach(function(index) {
                    var squad = ctx.state.squads && ctx.state.squads[index];
                    if (!squad) return;
                    // Older persisted squads have cleared but no numeric state.
                    MissionCommon.interruptSquad(squad, "completedBeforeInterruption");
                });
            }
        }
        MissionCommon.emitCombat(ctx, event, MissionCommon.storyCombat);
    });
    // Go admits only the owned primary respawn incident. This resumes observation,
    // not NPC spawning or a retail checkpoint rollback.
    ctx.on("player.respawned", function() {
        if (ctx.state.infiltrationInterrupted) {
            ctx.state.infiltrationInterrupted = false;
            var pipes = ctx.state.pipeEncounters;
            if (pipes) Object.keys(pipes.squads).forEach(function(name) {
                MissionCommon.resumeSquad(pipes.squads[name], "completedBeforeInterruption");
            });
        }
        var wave = defenseWaves[ctx.state.phase];
        if (!wave || !ctx.state.defenseInterrupted) return;
        ctx.state.defenseInterrupted = false;
        wave.forEach(function(index) {
            var squad = ctx.state.squads && ctx.state.squads[index];
            if (!squad) return;
            MissionCommon.resumeSquad(squad, "completedBeforeInterruption");
        });
    });
    ctx.on("sensor.signal", function(event) {
        if (ctx.state.phase === "reach_shore" && event.sensor === "shore_arrival") {
            objective("scan_amplifiers", "warmind_scan_amplifiers");
        }
        if (ctx.state.phase === "infiltrate_skywatch" && event.sensor === "guards_entrance") {
            ctx.emit("encounter.activate", {id:"warmind_guards_entrance"});
        }
        if (ctx.state.phase === "infiltrate_skywatch" && event.sensor === "guards_room") {
            ctx.emit("encounter.activate", {id:"warmind_guards_room"});
        }
    });
    ctx.on("interaction.evidence", function(event) {
        var phase = ctx.state.phase;
        if (["link_sparrow", "scan_amplifiers", "infiltrate_skywatch"].indexOf(phase) < 0) return;
        // Later true reports from a completed endpoint cannot consume the next
        // endpoint's incident evidence (native ship sequences 2 then 3).
        if (phase === "scan_amplifiers" && event.sensor && ctx.state.amplifiers && ctx.state.amplifiers[event.sensor]) return;
        if (!ctx.state.interaction) ctx.state.interaction = {};
        var evidence = ctx.state.interaction;
        if (event.incident) evidence[event.incident] = true;
        if (event.sensor) evidence.sensor = event.sensor;
        if (!evidence[2934] || !evidence[2805] || !evidence.sensor) return;
        if (phase === "link_sparrow" && evidence.sensor === "sparrow_link") {
            objective("reach_shore", "warmind_reach_shore");
        } else if (phase === "scan_amplifiers" && (evidence.sensor === "amplifier_ship" || evidence.sensor === "amplifier_coast")) {
            if (!ctx.state.amplifiers) ctx.state.amplifiers = {};
            if (!ctx.state.amplifiers[evidence.sensor]) {
                ctx.state.amplifiers[evidence.sensor] = true;
                if (!ctx.state.amplifierScans) ctx.state.amplifierScans = {};
                var started = event.atUnixMilli || 0;
                ctx.state.amplifierScans[evidence.sensor] = {startedAt:started, stage:9, deadline:started + 9000};
                ctx.emit("objective.activate", {id:"warmind_" + evidence.sensor});
            }
            ctx.state.interaction = {};
            if (ctx.state.amplifiers.amplifier_ship && ctx.state.amplifiers.amplifier_coast) {
                objective("infiltrate_skywatch", "warmind_infiltrate_skywatch");
            }
        } else if (phase === "infiltrate_skywatch" && evidence.sensor === "skywatch_terminal") {
            objective("defend_wave_1", "warmind_defend_ghost");
            ctx.state.squads = {};
            ctx.emit("encounter.activate", {id:"warmind_wave_1"});
        }
    });
    // An accepted scan owns its endpoint's release sequence, even after the
    // second scan activates the next objective. Deadlines persist with state.
    ctx.on("warmind.scan.elapsed", function(event) {
        if (["amplifier_ship", "amplifier_coast"].indexOf(event.endpoint) < 0) return;
        var scan = ctx.state.amplifierScans && ctx.state.amplifierScans[event.endpoint];
        if (!scan || !scan.stage || event.stage !== scan.stage || event.atUnixMilli < scan.deadline) return;
        ctx.emit("objective.activate", {id:"warmind_" + event.endpoint + "_release_" + scan.stage});
        if (scan.stage === 11) { scan.stage = null; scan.deadline = null; }
        else { scan.stage++; scan.deadline = scan.startedAt + scan.stage * 1000; }
    });
    // Capture-supported mission policy, not a recovered retail predicate:
    // native squad11 reports 4 then2 immediately before door58520. Squad12
    // clears later and is deliberately not an additional prerequisite.
    ctx.on("warmind.piperoom.state", function(event) {
        if (ctx.state.phase !== "infiltrate_skywatch" || event.squad !== "pipe_room" ||
            !Number.isInteger(event.sequence) || event.sequence <= 0 ||
            !Number.isInteger(event.state) || event.state < 0 || event.state > 7) return;
        var room = ctx.state.pipeRoom || {sequence:0, active:false, opened:false};
        if (room.opened || event.sequence <= room.sequence) return;
        room.sequence = event.sequence;
        ctx.state.pipeRoom = room;
        if (ctx.state.infiltrationInterrupted) { room.active = false; return; }
        if (event.state === 4) room.active = true;
        if (event.state === 2 && room.active) {
            room.opened = true;
            ctx.emit("encounter.activate", {id:"warmind_pipe_room_door"});
        }
        ctx.state.pipeRoom = room;
    });
    // Capture-supported route policy: monitor49's positive report precedes
    // native58536. Reinforcement58597 follows both room02 clear reports58581.
    // This is not a recovered retail script predicate; monitor50 enters later.
    ctx.on("warmind.pipe.monitor", function(event) {
        if (ctx.state.phase !== "infiltrate_skywatch" || event.sensor !== "pipe_spawn02" ||
            !Number.isInteger(event.sequence) || event.sequence <= 0) return;
        var room = ctx.state.pipeEncounters || {monitorSequence:0, activated:false, reinforced:false, squads:{}};
        if (event.sequence <= room.monitorSequence) return;
        room.monitorSequence = event.sequence;
        ctx.state.pipeEncounters = room;
        if (ctx.state.infiltrationInterrupted) return;
        if (event.present === true && !room.activated) {
            room.activated = true;
            ctx.emit("encounter.activate", {id:"warmind_pipe_room02"});
        }
        ctx.state.pipeEncounters = room;
    });
    ctx.on("warmind.pipe.squad", function(event) {
        if (ctx.state.phase !== "infiltrate_skywatch" ||
            ["pipe_room02a", "pipe_room02b"].indexOf(event.sensor) < 0 ||
            !Number.isInteger(event.sequence) || event.sequence <= 0 ||
            !Number.isInteger(event.state) || event.state < 0 || event.state > 7) return;
        var room = ctx.state.pipeEncounters;
        if (!room || !room.activated || room.reinforced) return;
        var squad = room.squads[event.sensor] || {sequence:0, active:false, cleared:false};
        if (!MissionCommon.observeState(squad, event)) return;
        room.squads[event.sensor] = squad;
        if (ctx.state.infiltrationInterrupted) { squad.active = false; squad.cleared = false; return; }
        if (squad.present) { squad.active = true; delete squad.present; }
        // Native room02b reaches3 then2 without a4 report in this encounter.
        if (event.state === 3 || event.state === 4) {
            squad.active = true;
            squad.completedBeforeInterruption = false;
        }
        // Clear must describe the latest observation, not a historical latch.
        squad.cleared = event.state === 2 && squad.active;
        room.squads[event.sensor] = squad;
        if (["pipe_room02a", "pipe_room02b"].every(function(name) { return room.squads[name] && room.squads[name].cleared; })) {
            room.reinforced = true;
            ctx.emit("encounter.activate", {id:"warmind_pipe_reinforcement"});
        }
    });
    ctx.on("warmind.squad.state", function(event) {
        var active = defenseWaves[ctx.state.phase];
        if (!active || active.indexOf(event.index) < 0 ||
            !Number.isInteger(event.sequence) || event.sequence <= 0 ||
            !Number.isInteger(event.state) || event.state < 0 || event.state > 7) return;
        if (!ctx.state.squads) ctx.state.squads = {};
        var squad = ctx.state.squads[event.index] || {sequence:0, active:false, cleared:false};
        if (!MissionCommon.observeState(squad, event)) return;
        if (ctx.state.defenseInterrupted) {
            // Teardown can report both active and clear after death. Preserve
            // watermarks and already earned clears, but no fresh witnesses.
            squad.active = false;
            squad.cleared = false;
            ctx.state.squads[event.index] = squad;
            return;
        }
        MissionCommon.observeSimpleClear(squad, event, "completedBeforeInterruption");
        ctx.state.squads[event.index] = squad;
        if (!active.every(function(index) { return ctx.state.squads[index] && ctx.state.squads[index].cleared; })) return;
        if (ctx.state.phase === "defend_wave_1") {
            ctx.state.phase = "defend_wave_2";
            ctx.emit("encounter.activate", {id:"warmind_wave_2"});
        } else if (ctx.state.phase === "defend_wave_2") {
            ctx.state.phase = "defend_wave_3";
            ctx.emit("encounter.activate", {id:"warmind_wave_3"});
        } else objective("destroy_array", "warmind_destroy_array");
    });
    ctx.on("warmind.array.destroyed", function() {
        if (ctx.state.phase !== "destroy_array") return;
        ctx.state.phase = "mission_complete";
        ctx.emit("objective.complete", {id:"warmind_array"});
        ctx.emit("activity.complete", {id:"warmind"});
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (ctx.state.phase !== "mission_complete") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"warmind"});
    });
})
