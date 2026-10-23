(function(ctx, variant) {
    function present(id) { if (!shotgunQuest) MissionCommon.presentation(ctx, id); }
    var common = AuthoredStrikeCommon;
    var shotgunQuest = !!(variant && variant.shotgunQuest);
    var musicEnabled = !shotgunQuest && typeof ShieldBrothersDirectorMusic === "boolean" && ShieldBrothersDirectorMusic;
    function music(stage, restore) {
        if (!musicEnabled || !restore && ctx.state.musicStage === stage) return;
        ctx.state.musicStage = stage;
        encounter("music/" + (restore ? "restore-" : "") + stage);
    }
    function sceneMusic(restore) {
        var stage = "silent";
        if (ctx.state.completed) {
            // Retain only an ending earned by this version. An old completed
            // checkpoint must not gain a new historical completion passage.
            if (ctx.state.musicStage === "complete") stage = "complete";
        } else if (ctx.state.scene === "hold") {
            if (!ctx.state.tankComplete) stage = ctx.state.tankMusicArmed ? "tank" : "hold";
            else if (ctx.state.musicStage === "tank-defeated") stage = "tank-defeated";
        } else if (ctx.state.scene === "deck" && ctx.state.tankComplete) {
            // The authored finite tank ending may finish while travelling.
            if (ctx.state.musicStage === "tank-defeated") stage = "tank-defeated";
        } else if (ctx.state.scene === "narthex" && ctx.state.tankComplete) {
            if (ctx.state.phase === "arena" || ctx.state.phase === "scan") stage = "arena";
            else if (ctx.state.phase === "melee" || ctx.state.phase === "intermission_1") stage = "melee";
            else if (ctx.state.phase === "mortar" || ctx.state.phase === "intermission_2") stage = "mortar";
            else if (ctx.state.phase === "joint") stage = "joint";
        } else if (ctx.state.scene === "mausoleum" && ctx.state.phase === "approach" &&
            (ctx.state.presentationArrivalPending || ctx.state.musicStage === "intro")) {
            // The existing first-admission guard prevents a region loop or an
            // old already-arrived checkpoint from gaining a fresh intro.
            stage = "intro";
        }
        music(stage, restore);
    }
    var cohorts = {
        arena: ["sq_psions01", "sq_phalanx01", "sq_legionary01"],
        intermission_1: ["sq_enforcers_lite01", "sq_legionary02"],
        intermission_2: ["sq_enforcers_heavy01", "sq_centurion01"]
    };
    function encounter(id) { ctx.emit("encounter.activate", {id: id}); }
    function objective(phase, id) {
        ctx.state.phase = phase;
        if (ctx.state.scene === "narthex") ctx.state.arenaPhase = phase;
        ctx.emit("objective.activate", {id: id});
    }
    function tankObjective() {
        // Legacy snapshots already published Destroy the Tank. Fresh ordinary
        // arrivals retain Find the Siege Team until the authored reveal volume.
        objective("tank", !shotgunQuest && ctx.state.tankRevealed === false ? "hold" : "tank");
    }
    function restoreCompletedHold() {
        objective("travel", "deck");
        encounter("hold_open");
        sceneMusic(false);
    }
    function startArena() {
        ctx.state.arenaStarted = true;
        ctx.state.empowered = "";
        ctx.state.brotherDeaths = {};
        ctx.state.arenaSquads = {};
        ctx.state.questKills = {};
        ctx.state.questCredits = {};
        encounter("arena_reset");
        objective("arena", "arena");
        encounter("arena_initial");
        sceneMusic(false);
    }
    function finish() {
        if (ctx.state.phase !== "joint" || !ctx.state.brotherDeaths.melee ||
            !ctx.state.brotherDeaths.mortar) return;
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        music("complete", false);
        encounter("finished");
        ctx.emit("strike.quest.credit", {id:"shield.complete"});
        present("complete");
        ctx.emit("activity.complete", {id: "shield-brothers"});
    }
    function startJoint() {
        objective("joint", "brothers");
        sceneMusic(false);
        // Retain actors and their native damage components across both
        // retreats. Joint admission changes their AI and safeguard holders.
        encounter("joint");
        updateDeaths();
    }
    function updateDeaths() {
        if (ctx.state.scene !== "narthex") return;
        ["melee", "mortar"].forEach(function(name) {
            if (!common.actorDead(ctx.state, name)) return;
            ctx.state.brotherDeaths[name] = true;
            var kill = ctx.state.questKills && ctx.state.questKills[name];
            var actor = ctx.state.actors[name];
            if (!shotgunQuest || !kill || kill.shotgun !== true ||
                kill.authorityGeneration !== actor.authorityGeneration || ctx.state.questCredits[name]) return;
            ctx.state.questCredits[name] = true;
            ctx.emit("strike.quest.credit", {id:name === "melee" ? "shield.valus-mauual" : "shield.valus-tluurn"});
        });
        finish();
        if (ctx.state.completed || ctx.state.phase !== "joint" || ctx.state.empowered) return;
        var meleeDead = ctx.state.brotherDeaths.melee === true;
        var mortarDead = ctx.state.brotherDeaths.mortar === true;
        if (meleeDead === mortarDead) return;
        ctx.state.empowered = meleeDead ? "mortar" : "melee";
        encounter(ctx.state.empowered + "_empowered");
    }
    function resumeArena() {
        var phase = ctx.state.arenaPhase;
        objective(phase, phase === "arena" ? "arena" : phase === "scan" ? "scan" : "brothers");
        if (phase === "arena") {
            encounter("arena_initial");
        } else if (phase === "scan") {
            encounter("scan_arm");
        } else if (phase === "melee" || phase === "mortar") {
            encounter(phase + "_resume");
        } else if (phase === "intermission_1" || phase === "intermission_2") {
            encounter("melee_retreat");
            if (phase === "intermission_2") encounter("mortar_retreat");
            encounter(phase);
        } else if (phase === "joint") {
            encounter("joint");
            if (ctx.state.empowered) encounter(ctx.state.empowered + "_empowered");
        }
    }
    function retreat(name) {
        if (ctx.state.phase !== name) return;
        encounter(name + "_retreat");
        var next = name === "melee" ? "intermission_1" : "intermission_2";
        objective(next, "brothers");
        encounter(next);
    }
    ctx.on("activity.ready", function() {
        if (ctx.state.ready) return;
        common.initialize(ctx.state);
        ctx.state.ready = true;
        ctx.state.tankComplete = false;
        if (!shotgunQuest) ctx.state.tankRevealed = false;
        if (musicEnabled) ctx.state.tankMusicArmed = false;
        ctx.state.brotherDeaths = {};
        ctx.state.presentationArrivalPending = true;
        objective("approach", "approach");
    });
    ctx.on("strike.quest.kill", function(event) {
        if (!shotgunQuest || ctx.state.scene !== "narthex" || !common.accept(ctx.state, event) ||
            (event.name !== "melee" && event.name !== "mortar") ||
            !Number.isInteger(event.authorityGeneration) || event.authorityGeneration < 0) return;
        var previous = ctx.state.questKills[event.name];
        if (previous && previous.authorityGeneration === event.authorityGeneration) return;
        ctx.state.questKills[event.name] = {
            authorityGeneration:event.authorityGeneration, shotgun:event.shotgun === true
        };
        updateDeaths();
    });
    ctx.on("strike.scene.ready", function(event) {
        if (!ctx.state.ready || ctx.state.completed || ctx.state.interrupted ||
            event.epoch !== ctx.state.sceneEpoch || event.observationEpoch !== ctx.state.observationEpoch ||
            ctx.state.scene === event.id) return;
        common.enterScene(ctx.state, event.id);
        if (event.id === "hold") {
            if (ctx.state.tankComplete) {
                restoreCompletedHold();
            } else {
                tankObjective();
                encounter("hold_approach");
                encounter("tank");
                encounter("tank_adds");
            }
        } else if (event.id === "deck" && ctx.state.tankComplete) {
            objective("travel", "arena");
            encounter("deck");
        } else if (event.id === "narthex" && ctx.state.tankComplete) {
            if (ctx.state.arenaStarted) resumeArena();
            else startArena();
        }
        sceneMusic(false);
        if (ctx.state.presentationArrivalPending) {
            present("arrival");
            delete ctx.state.presentationArrivalPending;
        }
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event)) return;
        if (ctx.state.scene === "hold" && ctx.state.phase === "tank" && !ctx.state.tankComplete) {
            if (event.name === "hold-entry") present("tracking");
            else if (event.name === "tank-reveal") {
                if (!shotgunQuest && ctx.state.tankRevealed === false) {
                    ctx.state.tankRevealed = true;
                    tankObjective();
                }
                if (musicEnabled) ctx.state.tankMusicArmed = true;
                sceneMusic(false);
                present("tank");
            }
        } else if (ctx.state.scene === "deck" && ctx.state.phase === "travel" && ctx.state.tankComplete) {
            if (event.name === "bridge-entry") present("bridge");
            else if (event.name === "core-approach") present("core-approach");
        } else if (ctx.state.scene === "narthex" && ctx.state.tankComplete &&
            (ctx.state.phase === "arena" || ctx.state.phase === "scan") && event.name === "core-entry") {
            present("munitions");
        }
    });
    ctx.on("strike.object", function(event) {
        if (ctx.state.phase !== "scan" || event.name !== "scan") return;
        var object = common.observeObject(ctx.state, event);
        if (!object || !object.interactionAccepted) return;
        present("scan");
        objective("melee", "brothers");
        encounter("melee");
        sceneMusic(false);
    });
    ctx.on("strike.squad", function(event) {
        var required = cohorts[ctx.state.phase];
        if (!required || required.indexOf(event.name) < 0 || !common.observeSquad(ctx, event)) return;
        ctx.state.arenaSquads[event.name] = true;
        if (!required.every(function(name) { return ctx.state.arenaSquads[name]; })) return;
        if (ctx.state.phase === "arena") {
            objective("scan", "scan");
            encounter("scan_arm");
        } else if (ctx.state.phase === "intermission_1") {
            objective("mortar", "brothers");
            sceneMusic(false);
            encounter("mortar");
        } else {
            startJoint();
        }
    });
    ctx.on("strike.actor", function(event) {
        if (event.name === "tank") {
            if (ctx.state.phase !== "tank") return;
            common.observeActor(ctx.state, event);
            if (common.actorDead(ctx.state, "tank")) {
                ctx.state.tankComplete = true;
                music("tank-defeated", false);
                present("tank-clear");
                restoreCompletedHold();
            }
            return;
        }
        if (ctx.state.scene !== "narthex" || (event.name !== "melee" && event.name !== "mortar")) return;
        var vitality = common.observeActor(ctx.state, event);
        updateDeaths();
        // The authored body response crosses decreasing50%. Four-bit
        // vitality exposes its first sample below that point as7/15.
        if (ctx.state.phase === event.name && (common.actorDead(ctx.state, event.name) ||
            (vitality !== null && vitality > 0 && vitality <= 7))) retreat(event.name);
    });
    ctx.on("strike.actor.killed", function(event) {
        if (event.name === "tank") {
            if (ctx.state.phase !== "tank") return;
            common.observeKill(ctx.state, event);
            if (common.actorDead(ctx.state, "tank")) {
                ctx.state.tankComplete = true;
                music("tank-defeated", false);
                present("tank-clear");
                restoreCompletedHold();
            }
            return;
        }
        if (ctx.state.scene !== "narthex" || (event.name !== "melee" && event.name !== "mortar")) return;
        common.observeKill(ctx.state, event);
        updateDeaths();
        // A real burst kill can precede the half-health observation. Keep
        // that terminal fact and admit the surviving brother's encounter.
        if (ctx.state.phase === event.name && common.actorDead(ctx.state, event.name)) retreat(event.name);
    });
    ctx.on("strike.observation.restarted", function() {
        if (ctx.state.ready) {
            common.restartObservations(ctx.state);
            sceneMusic(true);
        }
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        // The shared owned-death/reload handshake carries scene and next scene
        // epoch. It does not publish an observation epoch on retry.
        if (!ctx.state.ready || ctx.state.completed || !ctx.state.interrupted ||
            event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        common.retry(ctx.state);
        ctx.state.sceneEpoch = event.epoch;
        // A committed retry retires this attempt's music. The authored tank
        // checkpoint restores its earned phase; arena retry requires a new
        // resident clearance and scan. Cancellation retains current selection.
        if (musicEnabled) {
            ctx.state.tankMusicArmed = false;
            music("silent", false);
        }
        if (ctx.state.scene === "hold") {
            if (ctx.state.tankComplete) restoreCompletedHold();
            else {
                // Hold retry inserts at the authored tank phase. The player
                // need not cross a reveal volume behind that checkpoint again.
                if (!shotgunQuest) ctx.state.tankRevealed = true;
                tankObjective();
                encounter("tank");
                encounter("tank_adds");
                if (musicEnabled) {
                    // The committed checkpoint inserts at the earned tank
                    // phase, so it also restores that encounter selection.
                    ctx.state.tankMusicArmed = true;
                    sceneMusic(false);
                }
            }
        } else if (ctx.state.scene === "deck" && ctx.state.tankComplete) {
            objective("travel", "arena");
            encounter("deck");
        } else if (ctx.state.scene === "narthex" && ctx.state.tankComplete) {
            startArena();
        }
    });
    ctx.on("combat.report", function(event) {
        if (!ctx.state.ready || ctx.state.completed) return;
        if (MissionCommon.isCheckpointWipe(event) &&
            (MissionCommon.checkpointScene(ctx.state, event) === "hold" || MissionCommon.checkpointScene(ctx.state, event) === "narthex" ||
                event.checkpointWipe === true && MissionCommon.checkpointScene(ctx.state, event) === "deck" && ctx.state.tankComplete && ctx.state.phase === "travel")) MissionCommon.interruptCheckpoint(ctx.state, event);
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
    });
    ctx.on("player.respawned", function(event) {
        if (event.checkpointCancelled === true) {
            if (event.scene === MissionCommon.checkpointScene(ctx.state) && event.epoch === ctx.state.sceneEpoch) {
                MissionCommon.finishCheckpointCancellation(ctx.state, event);
                ctx.state.interrupted = false;
            }
            return;
        }
        if (event.scene === MissionCommon.checkpointScene(ctx.state) && event.epoch === ctx.state.sceneEpoch && ctx.state.interrupted) {
            MissionCommon.finishCheckpointCancellation(ctx.state, event);
            ctx.state.interrupted = false;
            common.restartObservations(ctx.state);
        }
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id: "shield-brothers"});
    });
})
