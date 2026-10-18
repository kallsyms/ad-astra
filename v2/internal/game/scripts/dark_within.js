// Combat reports are validated and scoped to the selected character in Go.
// Counts belong to this launch; retransmission deduplication and the outbox
// commit are handled by the shared activity runtime.
(function (ctx) {
    // Scene observation belongs to the admitted manager, while a true wipe
    // starts a new attempt. Ordinary reconnect only replaces observations.
    ctx.on("activity.created", function() {
        ctx.state.scene = "";
        ctx.state.sceneEpoch = 0;
        ctx.state.observationEpoch = 0;
        ctx.state.interrupted = false;
    });
    ctx.on("strike.scene.ready", function(event) {
        if (event.epoch !== (ctx.state.sceneEpoch || 0) ||
            event.observationEpoch !== (ctx.state.observationEpoch || 0) ||
            event.id === ctx.state.scene) return;
        delete ctx.state.checkpointTarget;
        ctx.state.scene = event.id;
        ctx.state.sceneEpoch = (ctx.state.sceneEpoch || 0) + 1;
        ctx.state.interrupted = false;
    });
    ctx.on("legacy.observation.restarted", function() {
        MissionCommon.retireCheckpointTarget(ctx.state);
        ctx.state.sceneEpoch = ctx.state.sceneEpoch || 0;
        ctx.state.observationEpoch = (ctx.state.observationEpoch || 0) + 1;
        ctx.state.scene = "";
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        ctx.state.sceneEpoch = event.epoch;
        ctx.state.observationEpoch = (ctx.state.observationEpoch || 0) + 1;
        ctx.state.interrupted = false;
        ctx.state.ghost = {};
        ctx.state.phase = "deploy_ghost";
        ctx.emit("encounter.activate", {id:"dark_checkpoint_entry"});
    });
    ctx.on("activity.ready", function () {
        if (ctx.state.phase === "loading") {
            ctx.state.phase = "reach_skywatch";
            ctx.emit("objective.activate", {id: "dark_reach_skywatch"});
        }
    });
    ctx.on("combat.report", function (event) {
        // Results are a snapshot. Late world/death reports after the results
        // transition must not change the completed mission totals.
        if (ctx.state.phase === "postgame") return;
        if (!MissionCommon.accountCombat(ctx.state, event, MissionCommon.storyCombat)) return;
        MissionCommon.emitCombat(ctx, event, MissionCommon.storyCombat);
        if (event.checkpointWipe === true && MissionCommon.isCheckpointWipe(event) && MissionCommon.checkpointScene(ctx.state, event) === "lunar" &&
            ["reach_skywatch", "deploy_ghost", "enter_hive", "combat"].indexOf(ctx.state.phase) >= 0) MissionCommon.interruptCheckpoint(ctx.state, event);
        if (!ctx.state.interrupted && ctx.state.phase === "combat" && event.kind === "kill" && event.encounter === "dark_wizard") {
            ctx.state.phase = "hive_cleared";
            ctx.emit("objective.complete", {id: "dark_hive"});
            ctx.emit("activity.complete", {id: "dark_within"});
        }
    });
    ctx.on("mission.countdown.elapsed", function () {
        if (ctx.state.phase !== "hive_cleared") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id: "dark_within"});
    });
    // A qualified same-attempt revive cancels the pending wipe. It does not
    // reconstruct the door, Ghost evidence or surviving Hive allocations.
    ctx.on("player.respawned", function(event) {
        event = event || {};
        if (!ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
    });
    ctx.on("sensor.signal", function (event) {
        if (ctx.state.interrupted) return;
        // Retail47321 reports the exact installed pt_d_o3_s016_start volume;
        //47324 starts its warning. Travel time and Wizard health are not gates.
        if (ctx.state.phase === "combat" && event.sensor === "8bd80dbe:29:15") {
            MissionCommon.presentation(ctx, "wizard-warning");
        }
        // Interior trigger signals have their own encounter responses. They do
        // not count as kills or automatically finish the objective.
        if ((ctx.state.phase === "enter_hive" || ctx.state.phase === "combat") && /^41d61614:29:(4[7-9]|5[0-5])$/.test(event.sensor)) {
            ctx.emit("encounter.activate", {id: "dark_lunar_" + event.sensor.split(":")[2]});
        }
        if (ctx.state.phase === "reach_skywatch" && event.sensor === "ff4a0c1a:29:13") {
            ctx.state.phase = "deploy_ghost";
            ctx.emit("objective.activate", {id: "dark_deploy_ghost"});
        }
        if (ctx.state.phase === "enter_hive" && event.sensor === "ff4a0c1a:29:14") {
            ctx.state.phase = "combat";
            ctx.emit("objective.activate", {id: "dark_clear_hive"});
        }
    });
    ctx.on("interaction.evidence", function (event) {
        if (ctx.state.interrupted) return;
        if (ctx.state.phase !== "deploy_ghost") return;
        if (!ctx.state.ghost) ctx.state.ghost = {};
        if (event.incident) ctx.state.ghost[event.incident] = true;
        if (event.sensor) ctx.state.ghost.sensed = true;
        if (!ctx.state.ghost[2934] || !ctx.state.ghost[2805] || !ctx.state.ghost.sensed) return;
        ctx.state.phase = "enter_hive";
        ctx.emit("objective.activate", {id: "dark_enter_hive"});
    });
})
