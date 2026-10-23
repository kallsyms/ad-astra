(function(ctx) {
    var common = AuthoredStrikeCommon;
    var requiredGroups = {
        gate: ["scp_vexcloud_gate._squad[0]", "scp_vexcloud_gate._squad[1]", "scp_vexcloud_gate._squad[2]",
            "scp_vexcloud_gate._squad[3]", "scp_vexcloud_gate._squad[4]", "scp_vexcloud_gate._squad[5]"],
        worshippers: ["sq_minions_init_goblin_a", "sq_minions_init_goblin_b", "sq_minions_init_goblin_c",
            "sq_minions_init_goblin_d", "sq_minions_init_goblin_e", "sq_minions_init_goblin_f",
            "sq_minions_init_goblin_g", "sq_minions_init_goblin_h", "sq_minions_init_goblin_i",
            "sq_minions_init_hobgoblin_a", "sq_minions_init_hobgoblin_b", "sq_minions_init_hobgoblin_c"]
    };
    var groups = {
    "gate": [
        "scp_vexcloud_gate._squad[0]",
        "scp_vexcloud_gate._squad[1]",
        "scp_vexcloud_gate._squad[2]",
        "scp_vexcloud_gate._squad[3]",
        "scp_vexcloud_gate._squad[4]",
        "scp_vexcloud_gate._squad[5]"
    ],
    "catacombs": [
        "sq_hall_goblin_a",
        "sq_hall_goblin_b",
        "sq_hall_goblin_c",
        "sq_hall_anchor_minotaur",
        "sq_hall_anchor_harpy",
        "sq_pit_minotaur_a",
        "sq_pit_harpy_a",
        "sq_pit_harpy_b",
        "sq_pit_harpy_c",
        "sq_foyer_hobgoblin",
        "sq_foyer_minotaur_a",
        "sq_foyer_goblin_a",
        "sq_foyer_goblin_b"
    ],
    "upper": [
        "sq_overlook_hobgoblin",
        "sq_overlook_goblin",
        "sq_landing_harpy_a",
        "sq_landing_harpy_b",
        "sq_landing_harpy_c",
        "sq_gulch_minotaur",
        "sq_gulch_goblin_a_a",
        "sq_gulch_goblin_a_b",
        "sq_gulch_goblin_b_a",
        "sq_pit_hobgoblin_a",
        "sq_pit_hobgoblin_b",
        "sq_pit_goblin_a",
        "sq_pit_goblin_b",
        "sq_pit_goblin_c",
        "sq_stair_goblin",
        "sq_stair_hobgoblin_a",
        "sq_stair_hobgoblin_b",
        "sq_bottom_minotaur",
        "sq_bottom_harpy_a",
        "sq_bottom_harpy_b"
    ],
    "clusters": [
        "sq_foyer_goblin_a",
        "sq_foyer_goblin_b",
        "sq_foyer_hobgoblin",
        "sq_center_hydra",
        "sq_glyph_a_hobgoblin",
        "sq_glyph_a_goblin_a",
        "sq_glyph_a_goblin_b",
        "sq_glyph_a_anchor",
        "sq_glyph_b_harpy_a",
        "sq_glyph_b_harpy_b",
        "sq_glyph_b_harpy_c",
        "sq_glyph_b_harpy_d",
        "sq_glyph_b_anchor",
        "sq_nexus_a",
        "sq_nexus_b"
    ],
    "worshippers": [
        "sq_minions_init_goblin_a",
        "sq_minions_init_goblin_b",
        "sq_minions_init_goblin_c",
        "sq_minions_init_goblin_d",
        "sq_minions_init_goblin_e",
        "sq_minions_init_goblin_f",
        "sq_minions_init_goblin_g",
        "sq_minions_init_goblin_h",
        "sq_minions_init_goblin_i",
        "sq_minions_init_hobgoblin_a",
        "sq_minions_init_hobgoblin_b",
        "sq_minions_init_hobgoblin_c"
    ],
    "progeny-a": [
        "sq_minions_a_harpy_a",
        "sq_minions_a_harpy_b",
        "sq_minions_a_harpy_c",
        "sq_minions_a_harpy_d",
        "sq_minions_a_harpy_e",
        "sq_minions_a_harpy_f"
    ],
    "progeny-b": [
        "sq_minions_b_hobgoblin_a",
        "sq_minions_b_hobgoblin_b",
        "sq_minions_b_goblin_a",
        "sq_minions_b_goblin_b"
    ],
    "progeny-c": [
        "sq_minions_c_minotaur_a",
        "sq_minions_c_minotaur_b",
        "sq_minions_c_goblin_a",
        "sq_minions_c_goblin_b"
    ]
};
    function effect(id) { ctx.emit("encounter.activate", {id: id}); }
    function objective(id) { ctx.emit("objective.activate", {id: id}); }
    function speech(name) {
        if (ctx.state.presentationFresh === true) common.presentation(ctx, name);
    }
    function music(owner, mask, refresh) {
        if (!refresh && ctx.state.musicOwner === owner && ctx.state.musicMask === mask) return;
        ctx.state.musicOwner = owner;
        ctx.state.musicMask = mask;
        effect("music/" + owner + (owner === "lower" ? "/" + mask : ""));
    }
    function refreshMusic() {
        if (ctx.state.interrupted || !ctx.state.scene || ctx.state.completed) return;
        if (ctx.state.movieRequested && !ctx.state.movieRetired) music("stop", 0);
        else if (ctx.state.scene === "lower" && ctx.state.movieRetired) {
            var mask = !ctx.state.bossReached ? 1 : !ctx.state.clearedActors["progeny-a"] ? 2 :
                !ctx.state.clearedActors["progeny-b"] ? 4 : 8;
            music("lower", mask, true);
        } else if (["valley", "catacombs", "upper", "lower"].indexOf(ctx.state.scene) >= 0) {
            // The native allowed-choice predicates cover Valley, the whole
            // Garden and its overlapping Upper regions. They choose the
            // highest eligible bit; these are not an ordinal wave counter.
            music("garden", 15, true);
        } else if (ctx.state.musicOwner !== "intro" || ctx.state.scene !== "barrens") music("stop", 0);
        // Only fresh landing emits the finite intro. A constructor refresh
        // without retained authority must not manufacture a new intro age.
    }
    function cleared(stage) {
        return requiredGroups[stage].every(function(name) { return ctx.state.clearedGroups[name] === true; });
    }
    function rememberRetiredRequiredActor() {
        var name = ctx.state.phase;
        if (["cyclops", "hydra", "progeny-a", "progeny-b", "progeny-c"].indexOf(name) < 0 ||
            ctx.state.clearedActors[name] === true) return;
        var actor = ctx.state.actors[name];
        if (!actor || !Number.isInteger(actor.generation) || actor.generation <= 0 ||
            actor.generation !== actor.authorityGeneration || actor.retired !== true || actor.bodyVitality !== 0) return;
        // A retired getter without the independent terminal earns no death.
        // Once its proof is invalidated, retaining that unavailable lifetime
        // cannot recover completion. Refight only this explicitly retired actor.
        if (!ctx.state.actorRecoveryPending) ctx.state.actorRecoveryPending = {};
        ctx.state.actorRecoveryPending[name] = true;
    }
    function choose(phase, encounter, target, force, restart) {
        if (!force && ctx.state.phase === phase) {
            effect("refresh");
            return;
        }
        ctx.state.phase = phase;
        effect((restart ? "restart/" : "resume/") + encounter);
        if (ctx.state.actorRecoveryPending && ctx.state.actorRecoveryPending[encounter]) {
            if (!restart) effect("recover-actor/" + encounter);
            // The durable emitted command owns delivery/frozen retries after
            // this scheduling point; a duplicate scene refresh cannot restart it.
            delete ctx.state.actorRecoveryPending[encounter];
        }
        objective(target);
    }
    function restore(force, restart) {
        function project(phase, encounter, target) { choose(phase, encounter, target, force, restart); }
        if (ctx.state.movieRequested && !ctx.state.movieRetired) {
            // The existing movie lifecycle owns load, Ready/Started, retirement
            // and actual return. A scene notification cannot substitute for it.
            ctx.state.phase = "heart-cinematic";
            effect("refresh");
            refreshMusic();
            return;
        }
        if (ctx.state.scene === "valley" && !ctx.state.gateEntered) {
            if (!ctx.state.valleyReached) project("valley", "travel", "valley");
            else if (!ctx.state.gateGuardsCleared) project("gate-guards", "gate", "gate-guards");
            else project("gate", "travel", "gate");
        } else if (ctx.state.scene === "catacombs" && ctx.state.gateEntered) {
            project("catacombs", force ? "catacombs" : "refresh", "catacombs");
        } else if (ctx.state.scene === "upper" && ctx.state.catacombsReached) {
            if (!ctx.state.upperReached) project("upper", force ? "upper" : "refresh", "upper");
            else if (!ctx.state.cyclopsDefeated) project("cyclops", "cyclops", "upper");
            else if (!ctx.state.pitReached) project("reach-pit", "travel", "upper");
            else if (!ctx.state.hydraDefeated) project("hydra", "hydra", "hydra");
            else project("reach-lower", "travel", "lower");
        } else if (ctx.state.scene === "lower" && ctx.state.hydraDefeated) {
            if (!ctx.state.lowerReached) project("reach-lower", "travel", "lower");
            else if (!ctx.state.westScanned || !ctx.state.eastScanned) project("clusters", "clusters", "clusters");
            else if (!ctx.state.confluxScanned) project("conflux", "conflux", "conflux");
            else if (!ctx.state.movieRetired) project("heart", "heart", "heart");
            else if (!ctx.state.worshippersCleared) project("worshippers", "worshippers", "worshippers");
            else if (!ctx.state.bossReached) project("reach-boss", "travel", "progeny-a");
            else if (!ctx.state.clearedActors["progeny-a"]) project("progeny-a", "progeny-a", "progeny-a");
            else if (!ctx.state.clearedActors["progeny-b"]) project("progeny-b", "progeny-b", "progeny-b");
            else if (!ctx.state.clearedActors["progeny-c"]) project("progeny-c", "progeny-c", "progeny-b");
        } else {
            var target = !ctx.state.gateEntered ? "valley" : !ctx.state.catacombsReached ? "catacombs" :
                !ctx.state.hydraDefeated ? "upper" : "lower";
            project("travel", "travel", target);
        }
        refreshMusic();
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ["valleyReached", "gateGuardsCleared", "gateEntered", "catacombsReached", "upperReached", "cyclopsDefeated",
            "pitReached", "hydraDefeated", "lowerReached", "westScanned", "eastScanned", "confluxScanned",
            "movieRequested", "movieRetired", "worshippersCleared", "bossReached"].forEach(function(name) { ctx.state[name] = false; });
        ctx.state.clearedGroups = {};
        ctx.state.clearedActors = {};
        ctx.state.presentationFresh = true;
        ctx.state.presentationArrivalPending = true;
        ctx.state.musicOwner = "stop";
        ctx.state.musicMask = 0;
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase === "loading") choose("valley", "travel", "valley");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch || event.observationEpoch !== ctx.state.observationEpoch) return;
        if (event.id === ctx.state.scene && !ctx.state.needsRestore) return;
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else {
            rememberRetiredRequiredActor();
            common.enterScene(ctx.state, event.id);
        }
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        if (ctx.state.presentationArrivalPending === true) {
            ctx.state.presentationArrivalPending = false;
            if (event.id === "barrens") {
                speech("seq_dialog_plains_intro");
                music("intro", 0);
            }
        }
        if (event.id === "valley" && !ctx.state.valleyReached && !ctx.state.gateEntered) {
            speech("seq_dialog_checkpoint_valley_transition");
        }
        restore(true);
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event)) return;
        if (ctx.state.scene === "lower" && event.name === "narrative-spire" && ctx.state.lowerReached &&
            (ctx.state.westScanned || ctx.state.eastScanned) && !ctx.state.confluxScanned && !ctx.state.interrupted) {
            speech("seq_dialog_lowergarden_spire");
            effect("refresh");
            return;
        }
        var field = "";
        if (ctx.state.scene === "valley") {
            if (event.name === "valley" && !ctx.state.gateEntered) field = "valleyReached";
            else if (event.name === "gate" && ctx.state.gateGuardsCleared) field = "gateEntered";
        } else if (ctx.state.scene === "catacombs" && event.name === "catacombs" && ctx.state.gateEntered) {
            field = "catacombsReached";
        } else if (ctx.state.scene === "upper" && ctx.state.catacombsReached) {
            if (event.name === "upper") field = "upperReached";
            else if (event.name === "pit" && ctx.state.cyclopsDefeated) field = "pitReached";
        } else if (ctx.state.scene === "lower" && ctx.state.hydraDefeated) {
            if (event.name === "lower") field = "lowerReached";
            else if (event.name === "heart" && ctx.state.confluxScanned && !ctx.state.movieRequested) {
                ctx.state.movieRequested = true;
                ctx.state.phase = "heart-cinematic";
                speech("seq_dialog_lowergarden_door_open");
                music("stop", 0);
                effect("refresh");
                ctx.emit("cinematic.activate", {id: "heart"});
                return;
            } else if (event.name === "boss" && ctx.state.movieRetired && ctx.state.worshippersCleared) {
                field = "bossReached";
            }
        }
        if (field && !ctx.state[field]) {
            ctx.state[field] = true;
            if (field === "gateEntered") speech("seq_dialog_catacombs_wander");
            else if (field === "upperReached") speech("seq_dialog_uppergarden_ledge");
            else if (field === "pitReached") speech("seq_dialog_uppergarden_kill");
            else if (field === "lowerReached") speech("seq_dialog_lowergarden_arena");
            else if (field === "bossReached") speech("seq_dialog_lowergarden_kill");
            restore();
        }
    });
    ctx.on("strike.interaction", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "lower" || !ctx.state.lowerReached || ctx.state.confluxScanned) return;
        if (ctx.state.phase === "clusters" && ["west", "east"].indexOf(event.name) >= 0 && !ctx.state[event.name+"Scanned"]) {
            ctx.state[event.name+"Scanned"] = true;
            restore();
        } else if (ctx.state.phase === "conflux" && event.name === "conflux" && ctx.state.westScanned && ctx.state.eastScanned) {
            ctx.state.confluxScanned = true;
            AuthoredStrikeCommon.presentation(ctx, "seq_dialog_lowergarden_kiosk_complete");
            restore();
        }
    });
    ctx.on("black-garden.heart.retired", function(event) {
        if (ctx.state.completed || !ctx.state.movieRequested || ctx.state.movieRetired ||
            ctx.state.phase !== "heart-cinematic" || event.id !== "heart") return;
        ctx.state.movieRetired = true;
        restore();
    });
    ctx.on("strike.squad", function(event) {
        var stage = ctx.state.phase === "gate-guards" ? "gate" : ctx.state.phase === "worshippers" ? "worshippers" :
            ctx.state.scene === "catacombs" && ctx.state.gateEntered ? "catacombs" :
            ctx.state.scene === "upper" && ctx.state.catacombsReached ? "upper" :
            ctx.state.scene === "lower" && ctx.state.phase === "clusters" ? "clusters" :
            ["progeny-a", "progeny-b", "progeny-c"].indexOf(ctx.state.phase) >= 0 ? ctx.state.phase : "";
        if (!stage || groups[stage].indexOf(event.name) < 0 || !common.observeSquad(ctx, event)) return;
        ctx.state.clearedGroups[event.name] = true;
        if (!requiredGroups[stage] || !cleared(stage)) return;
        if (stage === "gate") {
            ctx.state.gateGuardsCleared = true;
            speech("seq_dialog_valley_teleport");
        }
        else ctx.state.worshippersCleared = true;
        restore();
    });
    function actor(event, terminal) {
        if (!common.accept(ctx.state, event) || event.name !== ctx.state.phase ||
            ["cyclops", "hydra", "progeny-a", "progeny-b", "progeny-c"].indexOf(event.name) < 0) return;
        if (terminal) common.observeKill(ctx.state, event);
        else common.observeActor(ctx.state, event);
        if (!common.actorDead(ctx.state, event.name) || ctx.state.clearedActors[event.name]) return;
        ctx.state.clearedActors[event.name] = true;
        if (ctx.state.actorRecoveryPending) delete ctx.state.actorRecoveryPending[event.name];
        if (event.name === "progeny-a") speech("seq_dialog_lowergarden_kill_progress");
        if (event.name === "cyclops") ctx.state.cyclopsDefeated = true;
        else if (event.name === "hydra") {
            ctx.state.hydraDefeated = true;
            AuthoredStrikeCommon.presentation(ctx, "seq_dialog_uppergarden_kill_complete");
        }
        else if (event.name === "progeny-c") {
            ctx.state.completed = true;
            ctx.state.phase = "mission_complete";
            // The authored finite victory branch is a source-backed inferred
            // trigger; no recording fingerprint proves its exact activation.
            music("lower", 16);
            effect("finished");
            ctx.emit("activity.complete", {id: "black-garden"});
            ctx.emit("strike.quest.credit", {id: "black-garden.complete"});
            return;
        }
        restore();
    }
    ctx.on("strike.actor", function(event) { actor(event, false); });
    ctx.on("strike.actor.killed", function(event) { actor(event, true); });
    ctx.on("strike.observation.restarted", function() {
        rememberRetiredRequiredActor();
        common.restartObservations(ctx.state);
        ctx.state.needsRestore = true;
        ctx.state.sceneToRestore = ctx.state.scene;
        ctx.state.scene = "";
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat)) MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        if (MissionCommon.isCheckpointWipe(event) && ["upper", "lower"].indexOf(MissionCommon.checkpointScene(ctx.state, event)) >= 0 &&
            MissionCommon.interruptCheckpoint(ctx.state, event) && event.checkpointWipe === undefined) effect("music/stop");
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        effect("music/stop");
        common.retry(ctx.state);
        restore(true, true);
    });
    ctx.on("player.respawned", function(event) {
        if (!ctx.state.interrupted || event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (event.checkpointCancelled === true) { refreshMusic(); return; }
        rememberRetiredRequiredActor();
        common.restartObservations(ctx.state);
        if (ctx.state.actorRecoveryPending && ctx.state.actorRecoveryPending[ctx.state.phase]) restore(true);
        else refreshMusic();
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id: "black-garden"});
    });
})
