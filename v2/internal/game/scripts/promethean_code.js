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
    function music(mask) {
        if (ctx.state.musicMask === mask) return;
        ctx.state.musicMask = mask;
        effect("music");
    }
    function inbound(stage, restore) {
        effect((restore ? "restore/" : "") + stage);
    }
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
    function resume(restart) {
        var scene = ctx.state.scene, phase = ctx.state.phase;
        if (scene === "route-17" && phase === "approach" && ctx.state.vaultEntered === true) {
            inbound("vault", !restart);
            if (ctx.state.vaultThrall2 === true) inbound("vault-thrall-2", !restart);
            if (ctx.state.vaultThrall3 === true) inbound("vault-thrall-3", !restart);
        }
        if (scene === "bunker") {
            if (phase === "approach") ctx.state.phase = phase = "bunker";
            if (!ctx.state.bunkerCleared && phase === "bunker") {
                objective("bunker");
                inbound("bunker", !restart);
            } else if (ctx.state.bunkerCleared) objective("enter-mine");
            effect("doors");
        } else if (scene === "mine" && ctx.state.bunkerCleared) {
            if (phase === "enter-mine") ctx.state.phase = phase = "entry";
            if (quotas[phase]) {
                objective(phase);
                inbound(phase, !restart);
            } else if (phase === "codes" && ctx.state.depthsCleared) objective("codes");
            effect("doors");
            armScans();
        } else if (!ctx.state.bunkerCleared) objective("approach");
        else objective("enter-mine");
        effect("av-triggers");
        if (Number.isInteger(ctx.state.musicMask)) effect("music");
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
        ctx.state.avInitialized = true;
        ctx.state.shoreArrived = false;
        ctx.state.rasApproached = false;
        ctx.state.vaultEntered = false;
        ctx.state.vaultThrall2 = false;
        ctx.state.vaultThrall3 = false;
        ctx.state.bunkerExitReached = false;
        ctx.state.codesAnalysisStarted = false;
        ctx.state.musicMask = 0;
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
        if (ctx.state.avInitialized === true) {
            if (event.id === "route-11" && ctx.state.phase === "approach" && !ctx.state.shoreArrived) {
                ctx.state.shoreArrived = true;
                common.presentation(ctx, "shore-arrival");
            } else if (event.id === "route-18" && ctx.state.phase === "approach" && !ctx.state.rasApproached) {
                ctx.state.rasApproached = true;
                common.presentation(ctx, "ras-approach");
                music(6); // Native F58 predicates select entering-lair/pre-fight.
            } else if (event.id === "route-17" && ctx.state.phase === "approach" && !ctx.state.vaultEntered) {
                ctx.state.vaultEntered = true;
                common.presentation(ctx, "vault-arrival");
                music(8);
            } else if (event.id === "bunker" && ctx.state.phase === "approach") music(8);
            else if (["route-11", "route-18", "route-17", "bunker", "mine"].indexOf(event.id) < 0) music(0);
            // A committed departure releases ownership. Returning to earned
            // combat reacquires its arrangement without replaying arrival VO
            // or a historical finite defeated segment.
            if (event.id === "route-17" && ctx.state.phase === "approach" && ctx.state.vaultEntered === true ||
                event.id === "bunker" && ctx.state.phase === "bunker" ||
                event.id === "mine" && ctx.state.bunkerCleared === true && quotas[ctx.state.phase]) music(8);
        }
        resume();
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.avInitialized !== true) return;
        if (ctx.state.scene === "route-17" && ctx.state.phase === "approach" && ctx.state.vaultEntered === true) {
            var field = event.name === "thrall_squad02_trigger" ? "vaultThrall2" :
                event.name === "thrall_squad03_trigger" ? "vaultThrall3" : "";
            if (!field || ctx.state[field]) return;
            ctx.state[field] = true;
            inbound(field === "vaultThrall2" ? "vault-thrall-2" : "vault-thrall-3", false);
            effect("av-triggers");
        } else if (event.name === "end_music_trigger" && ctx.state.scene === "bunker" &&
                   ctx.state.bunkerCleared === true && !ctx.state.bunkerExitReached) {
            ctx.state.bunkerExitReached = true;
            common.presentation(ctx, "bunker-exit");
        }
    });
    ctx.on("strike.squad", function(event) {
        if (ctx.state.scene === "route-17" && ctx.state.phase === "approach" && ctx.state.vaultEntered === true &&
            ["sniper_front_squad", "sniper_mid_squad", "sniper_stairs_squad", "sniper_back_squad",
             "mid_anchor_squad", "back_anchor_squad", "thrall_squad01", "thrall_squad02", "thrall_squad03"].indexOf(event.name) >= 0) {
            if (event.name === "thrall_squad02" && !ctx.state.vaultThrall2 ||
                event.name === "thrall_squad03" && !ctx.state.vaultThrall3 || !common.observeSquad(ctx, event)) return;
            ctx.state.cleared["vault:" + event.name] = true;
            return; // Optional inbound combat never becomes a new door gate.
        }
        var stage = ctx.state.phase;
        if (!quotas[stage] || ctx.state.scene !== (stage === "bunker" ? "bunker" : "mine") ||
            quotas[stage].indexOf(event.name) < 0 || !common.observeSquad(ctx, event)) return;
        ctx.state.cleared[stage + ":" + event.name] = true;
        if (!clear(stage)) return;
        ctx.state[stage + "Cleared"] = true;
        if (stage === "depths") {
            common.presentation(ctx, "codes-ready");
            if (ctx.state.avInitialized === true) music(256);
        }
        var next = {bunker:"enter-mine", entry:"hall", hall:"depths", depths:"codes"}[stage];
        ctx.state.phase = next;
        objective(next);
        effect("doors");
        effect("av-triggers");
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
        if (codes && event.scanning && event.normalizedProgress < 1 && ctx.state.avInitialized === true &&
            !ctx.state.codesAnalysisStarted) {
            ctx.state.codesAnalysisStarted = true;
            common.presentation(ctx, "code-analysis");
        }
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
        music(0);
        common.retry(ctx.state);
        if (quotas[ctx.state.phase] && ctx.state.avInitialized === true) music(8);
        resume(true);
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
        music(0);
        common.restartObservations(ctx.state);
        if (quotas[ctx.state.phase] && ctx.state.avInitialized === true) music(8);
        resume(true);
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"promethean-code"});
    });
})
