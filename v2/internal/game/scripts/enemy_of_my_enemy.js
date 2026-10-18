(function(ctx) {
    var common = AuthoredStrikeCommon;
    function objective(id) { ctx.emit("objective.activate", {id:id}); }
    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
    function armScans() {
        var revision = ctx.state.scanRevision || 0;
        if (!Number.isInteger(revision) || revision < 0 || revision >= 2147483647)
            throw new Error("Enemy of My Enemy scan revision exhausted");
        ctx.state.scanRevision = revision + 1;
        ctx.state.scanSequences = {};
        effect("scans");
    }
    var quotas = {
        hull:["sq_cabal_initial_center", "sq_cabal_initial_left", "sq_cabal_initial_right", "sq_cabal_miniboss"],
        hold:["_sq_front_room_floor_fodder", "_sq_final_room_terminal_core"],
        contain:["_sq_hive_portal_thrall_bot", "_sq_hive_portal_thrall_mid", "_sq_hive_portal_thrall_top"]
    };
    var echoAdds = ["_sq_hive_boss_fodder_taken_thrall_1", "_sq_hive_boss_fodder_taken_thrall_2"];
    function clear(stage) {
        return quotas[stage].every(function(name) { return ctx.state.cleared[stage + ":" + name] === true; });
    }
    function resume() {
        var scene = ctx.state.scene, phase = ctx.state.phase;
        if (scene === "hull") {
            if (phase === "weaken") { objective("weaken"); effect("doors"); effect("hull"); }
            else if (ctx.state.hullCleared) { objective("enter-hold"); effect("doors"); }
        } else if (scene === "hold" && ctx.state.hullCleared) {
            if (phase === "enter-hold") ctx.state.phase = phase = "hold";
            if (phase === "hold") { objective("hold"); effect("hold"); }
            else if (phase === "terminal") { objective("terminal"); armScans(); }
            else if (ctx.state.terminalScanned) { objective("wall"); effect("doors"); }
        } else if (scene === "mausoleum" && ctx.state.terminalScanned) {
            effect("doors");
            if (phase === "wall") objective("wall");
            else if (["rupture", "first-statue", "other-statues", "approach", "contain", "echo"].indexOf(phase) >= 0) {
                objective(phase);
                armScans();
                if (phase === "contain") effect("contain");
                if (phase === "echo" && !ctx.state.echoDead) {
                    effect("echo");
                    effect("echo-adds");
                }
            }
        }
    }
    function echoDeath() {
        if (ctx.state.scene !== "mausoleum" || ctx.state.phase !== "echo" ||
            !ctx.state.containmentCleared || !common.actorDead(ctx.state, "echo")) return;
        ctx.state.echoDead = true;
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        effect("echo-finished");
        common.presentation(ctx, "echo-defeated");
        ctx.emit("activity.complete", {id:"enemy-of-my-enemy"});
        ctx.emit("strike.quest.credit", {id:"enemy-of-my-enemy.complete"});
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.cleared = {};
        ctx.state.clearedOptional = {};
        ctx.state.hullCleared = false;
        ctx.state.holdCleared = false;
        ctx.state.terminalScanned = false;
        ctx.state.firstStatueScanned = false;
        ctx.state.otherStatuesScanned = {};
        ctx.state.containmentCleared = false;
        ctx.state.echoDead = false;
        ctx.state.scanRevision = 0;
        ctx.state.scanSequences = {};
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "weaken";
        objective("weaken");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch || event.id === ctx.state.scene) return;
        common.enterScene(ctx.state, event.id);
        resume();
    });
    ctx.on("strike.squad", function(event) {
        if (ctx.state.phase === "echo" && ctx.state.scene === "mausoleum" &&
            ctx.state.containmentCleared && typeof event.name === "string" &&
            echoAdds.indexOf(event.name.replace(/^optional:/, "")) >= 0 &&
            event.name.indexOf("optional:") === 0) {
            if (common.observeSquad(ctx, event)) {
                var optional = ctx.state.clearedOptional || (ctx.state.clearedOptional = {});
                optional[event.name] = true;
            }
            return;
        }
        var stage = ctx.state.phase === "weaken" ? "hull" : ctx.state.phase;
        if (!quotas[stage] || ctx.state.scene !== (stage === "contain" ? "mausoleum" : stage) ||
            quotas[stage].indexOf(event.name) < 0 || !common.observeSquad(ctx, event)) return;
        ctx.state.cleared[stage + ":" + event.name] = true;
        if (!clear(stage)) return;
        if (stage === "hull") {
            ctx.state.hullCleared = true;
            ctx.state.phase = "enter-hold";
            objective("enter-hold");
            effect("doors");
        } else if (stage === "hold") {
            ctx.state.holdCleared = true;
            ctx.state.phase = "terminal";
            objective("terminal");
            armScans();
        } else {
            ctx.state.containmentCleared = true;
            ctx.state.phase = "echo";
            objective("echo");
            effect("echo");
            effect("echo-adds");
            common.presentation(ctx, "echo-arrived");
        }
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "mausoleum" || !ctx.state.terminalScanned) return;
        if (ctx.state.phase === "wall" && event.name === "wall") {
            ctx.state.phase = "rupture";
            objective("rupture");
        } else if (ctx.state.phase === "rupture" && event.name === "gate") {
            ctx.state.phase = "first-statue";
            objective("first-statue");
            armScans();
        } else if (ctx.state.phase === "approach" && event.name === "enter-gate" &&
            ctx.state.firstStatueScanned && Object.keys(ctx.state.otherStatuesScanned).length >= 2) {
            ctx.state.phase = "contain";
            objective("contain");
            effect("contain");
        }
    });
    ctx.on("strike.ghost-link", function(event) {
        if (!common.accept(ctx.state, event) || !Number.isInteger(event.sequence) || event.sequence <= 0 ||
            event.authorityRevision !== ctx.state.scanRevision || event.restartRevision !== event.authorityRevision ||
            !Number.isInteger(event.authorityRevision) || event.authorityRevision <= 0 ||
            typeof event.scanning !== "boolean" || !Number.isFinite(event.normalizedProgress) || event.normalizedProgress < 0 ||
            event.sequence <= (ctx.state.scanSequences[event.name] || 0)) return;
        var terminal = ctx.state.scene === "hold" && ctx.state.phase === "terminal" && event.name === "terminal" && ctx.state.holdCleared;
        var first = ctx.state.scene === "mausoleum" && ctx.state.phase === "first-statue" && event.name === "statue:first";
        var other = ctx.state.scene === "mausoleum" && ctx.state.phase === "other-statues" &&
            /^statue:[0-8]$/.test(event.name) && ctx.state.firstStatueScanned && !ctx.state.otherStatuesScanned[event.name];
        if (!terminal && !first && !other) return;
        ctx.state.scanSequences[event.name] = event.sequence;
        if (event.normalizedProgress < 1) return;
        if (terminal) {
            ctx.state.terminalScanned = true;
            ctx.state.phase = "wall";
            common.presentation(ctx, "terminal-scanned");
            effect("scans");
            effect("doors");
            objective("wall");
        } else if (first) {
            ctx.state.firstStatueScanned = true;
            ctx.state.phase = "other-statues";
            common.presentation(ctx, "statue-1");
            objective("other-statues");
            armScans();
        } else {
            ctx.state.otherStatuesScanned[event.name] = true;
            common.presentation(ctx, Object.keys(ctx.state.otherStatuesScanned).length === 1 ? "statue-2" : "statue-3");
            // Retail requires three scans total. Selecting any two distinct
            // authored remaining statues is reconstruction, not recovered RNG.
            if (Object.keys(ctx.state.otherStatuesScanned).length >= 2) {
                ctx.state.phase = "approach";
                objective("approach");
            }
            effect("scans");
        }
    });
    ctx.on("strike.actor", function(event) {
        if (ctx.state.scene !== "mausoleum" || ctx.state.phase !== "echo" || event.name !== "echo") return;
        common.observeActor(ctx.state, event);
        echoDeath();
    });
    ctx.on("strike.actor.killed", function(event) {
        if (ctx.state.scene !== "mausoleum" || ctx.state.phase !== "echo" || event.name !== "echo") return;
        common.observeKill(ctx.state, event);
        echoDeath();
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
        // Preserve unstamped historical journal behavior in the original
        // four phases. Newly recovered travel/scanning intervals require the
        // actual current restriction/checkpoint classifier's explicit proof.
        var original = ["weaken", "hold", "contain", "echo"].indexOf(ctx.state.phase) >= 0;
        var added = ["enter-hold", "terminal", "wall", "rupture", "first-statue", "other-statues", "approach"].indexOf(ctx.state.phase) >= 0;
        if (common.isCheckpointWipe(event) && (original || (added && event.checkpointWipe === true)))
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
        ctx.emit("activity.results", {id:"enemy-of-my-enemy"});
    });
})
