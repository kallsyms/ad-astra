(function(ctx) {
    var common = AuthoredStrikeCommon;
    var quotas = {
        bunker: ["centurion_squad", "psion_squad"],
        entry: ["entry_upper_sniper_squad", "entry_lower_sniper_squad", "entry_lower_squad01",
                "entry_lower_squad02", "entry_anchor_adds_squad", "entry_anchor_squad", "entry_front_anchor_squad"],
        hall: ["hall_thrall_squad", "hall_sniper_squad"],
        depths: ["depths_sniper_mid_squad", "depths_sniper_rear_squad", "depths_anchor_btm_squad",
                 "depths_btm_squad", "depths_top_squad", "depths_top_right_squad", "depths_top_left_squad"]
    };
    function objective(id) { ctx.emit("objective.activate", {id:id}); }
    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
    function armScans() {
        var revision = ctx.state.scanRevision || 0;
        if (!Number.isInteger(revision) || revision < 0 || revision >= 2147483647)
            throw new Error("Promethean Code scan revision exhausted");
        ctx.state.scanRevision = revision + 1;
        ctx.state.scanSequences = {};
        effect("scans");
    }
    function clear(stage) {
        return quotas[stage].every(function(name) { return ctx.state.cleared[stage + ":" + name] === true; });
    }
    function resume() {
        var scene = ctx.state.scene, phase = ctx.state.phase;
        if (scene === "bunker") {
            if (phase === "approach") ctx.state.phase = phase = "bunker";
            if (!ctx.state.bunkerCleared && phase === "bunker") {
                objective("bunker");
                effect("bunker");
            } else if (ctx.state.bunkerCleared) objective("enter-mine");
            effect("doors");
        } else if (scene === "mine" && ctx.state.bunkerCleared) {
            if (phase === "enter-mine") ctx.state.phase = phase = "entry";
            if (quotas[phase]) {
                objective(phase);
                effect(phase);
            } else if (phase === "codes" && ctx.state.depthsCleared) objective("codes");
            effect("doors");
            armScans();
        } else if (!ctx.state.bunkerCleared) objective("approach");
        else objective("enter-mine");
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.cleared = {};
        ctx.state.bunkerCleared = false;
        ctx.state.entryCleared = false;
        ctx.state.hallCleared = false;
        ctx.state.depthsCleared = false;
        ctx.state.monitorScanned = false;
        ctx.state.codesScanned = false;
        ctx.state.scanRevision = 0;
        ctx.state.scanSequences = {};
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "approach";
        objective("approach");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch || event.id === ctx.state.scene) return;
        common.enterScene(ctx.state, event.id);
        resume();
    });
    ctx.on("strike.squad", function(event) {
        var stage = ctx.state.phase;
        if (!quotas[stage] || ctx.state.scene !== (stage === "bunker" ? "bunker" : "mine") ||
            quotas[stage].indexOf(event.name) < 0 || !common.observeSquad(ctx, event)) return;
        ctx.state.cleared[stage + ":" + event.name] = true;
        if (!clear(stage)) return;
        ctx.state[stage + "Cleared"] = true;
        if (stage === "depths") common.presentation(ctx, "codes-ready");
        var next = {bunker:"enter-mine", entry:"hall", hall:"depths", depths:"codes"}[stage];
        ctx.state.phase = next;
        objective(next);
        effect("doors");
        if (quotas[next]) effect(next);
        if (ctx.state.scene === "mine") armScans();
    });
    ctx.on("strike.ghost-link", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "mine" || !ctx.state.bunkerCleared ||
            !Number.isInteger(event.sequence) || event.sequence <= 0 ||
            !Number.isInteger(event.authorityRevision) || event.authorityRevision <= 0 ||
            event.authorityRevision !== ctx.state.scanRevision || event.restartRevision !== event.authorityRevision ||
            typeof event.scanning !== "boolean" || !Number.isFinite(event.normalizedProgress) || event.normalizedProgress < 0 ||
            event.sequence <= (ctx.state.scanSequences[event.name] || 0)) return;
        var monitor = event.name === "monitor" && !ctx.state.monitorScanned;
        var codes = event.name === "codes" && ctx.state.phase === "codes" && ctx.state.depthsCleared;
        if (!monitor && !codes) return;
        ctx.state.scanSequences[event.name] = event.sequence;
        if (event.normalizedProgress < 1) return;
        if (monitor) {
            // The retained guide treats the intermediate terminal as optional.
            // This observation neither opens a future encounter nor grants codes.
            ctx.state.monitorScanned = true;
            effect("scans");
            return;
        }
        ctx.state.codesScanned = true;
        common.presentation(ctx, "codes-downloaded");
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        effect("scans");
        ctx.emit("activity.complete", {id:"promethean-code"});
        ctx.emit("strike.quest.credit", {id:"promethean-code.complete"});
    });
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
        ctx.state.scene = "";
        ctx.state.scanSequences = {};
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (ctx.state.completed || !ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
        resume();
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        // The final scan is newly eligible; undefined-field historical deaths
        // retain the original encounter-only replay behavior.
        if (common.isCheckpointWipe(event) &&
            (quotas[ctx.state.phase] || (ctx.state.phase === "codes" && event.checkpointWipe === true)))
            MissionCommon.interruptCheckpoint(ctx.state, event);
    });
    ctx.on("player.respawned", function(event) {
        if (event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch || !ctx.state.interrupted) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        // A teammate revived before the shared reset committed. Keep current
        // populations, scanner challenges and earned attempt state intact.
        if (event.checkpointCancelled === true) return;
        common.restartObservations(ctx.state);
        resume();
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"promethean-code"});
    });
})
