(function(ctx) {
    var common = AuthoredStrikeCommon;
    var groups = {
        deck: ["deck_servitor_major_squads[0]", "deck_shank_shock_turret_squads[0]", "deck_shank_shock_turret_squads[1]"],
        pursuit: ["cliff_shank_sniper_squads[0]", "cliff_dreg_squads[0]", "cliff_servitor_squads[0]"],
        "summit-clear": ["summit_vandal_squads[0]", "summit_captain_major_squads[0]"],
        "den-captains": ["mesa_captain_spear_squad", "mesa_dreg_squads[0]"],
        "defense-1": ["pit_shank_sniper_squads[0]", "pit_dreg_squads[0]"],
        "defense-2": ["pit_shank_exploder_squads[0]", "pit_vandal_stealth_squads[0]"],
        "defense-3": ["pit_captain_spear_squads[0]", "pit_servitor_major_squads[0]", "pit_vandal_major_squads[0]"]
    };
    var optionalGroups = {
        "coves-tunnel": ["tunnel_dreg_squads[0]", "tunnel_dreg_squads[1]"],
        "pool-support": ["pool_wave1_dreg_squads[0]", "pool_wave1_dreg_squads[1]", "pool_wave1_dreg_squads[2]", "pool_wave1_dreg_squads[3]"],
        "pool-after-walker": ["pool_wave3_vandal_squads[0]", "pool_wave3_vandal_squads[1]", "pool_wave3_vandal_squads[2]", "pool_wave3_captain_squads[0]", "pool_wave3_captain_squads[1]"]
    };
    function effect(id) { ctx.emit("encounter.activate", {id:id}); }
    function objective(id) { ctx.emit("objective.activate", {id:id}); }
    function activate(id, goal, retain) {
        ctx.state.phase = id;
        effect(retain && groups[id] ? id + "-restore" : id);
        objective(goal);
    }
    function allCleared(id) {
        return groups[id].every(function(name) { return ctx.state.clearedGroups[name] === true; });
    }
    function music(mode, force) {
        var previous = ctx.state.musicMode || "";
        if (previous === mode && !force) return;
        var previousOwner = previous === "den-defense" ? "den" : previous;
        var nextOwner = mode === "den-defense" ? "den" : mode;
        // Separate effects make old-State release precede the next owner in
        // actual writer publications, including backward travel.
        if (previousOwner && previousOwner !== nextOwner) effect("music/" + previousOwner + "-stop");
        ctx.state.musicMode = mode;
        if (mode) effect("music/" + mode);
    }
    function restoreMusic(force) {
        if (!ctx.state.scene || ctx.state.completed || ctx.state.interrupted) return;
        var mode = "";
        if (ctx.state.scene === "coves" && ctx.state.musicCovesEarned === true)
            mode = ctx.state.walkerDestroyed ? "deck" : "coves";
        else if (ctx.state.scene === "dock" && ctx.state.deckCleared) mode = "deck";
        else if (ctx.state.scene === "den" && ctx.state.summitCleared)
            mode = ctx.state.captainsCleared ? "den-defense" : "den";
        music(mode, force);
    }
    function restore(retain) {
        restoreMusic(false);
        if (ctx.state.scene === "coves" && ctx.state.covesOptionalAdmitted === true) {
            effect("coves-tunnel-restore");
            if (ctx.state.poolReached) effect("pool-support-restore");
            if (ctx.state.walkerDestroyed) effect("pool-after-walker-restore");
        }
        if (ctx.state.scene === "coves") {
            if (!ctx.state.poolReached) {
                ctx.state.phase = "reach-walker";
                effect("coves-approach");
                objective(ctx.state.pikesReached ? "pool" : "pikes");
            } else if (!ctx.state.walkerDestroyed) {
                activate("walker", "walker", retain);
            } else if (!ctx.state.deckCleared) {
                effect("walker-retired");
                activate("deck", "skolas", retain);
            } else {
                ctx.state.phase = "reach-skolas";
                effect("walker-retired");
                objective("skolas");
            }
            return;
        }
        if (!ctx.state.deckCleared) {
            ctx.state.phase = "return-coves";
            objective("walker");
            return;
        }
        if (ctx.state.scene === "dock") {
            if (!ctx.state.skolasApproached) {
                activate("dock-approach", "skolas", retain);
            } else if (!ctx.state.skolasDamaged) {
                ctx.state.phase = "damage-skolas";
                effect("skolas");
                objective("damage");
            } else if (!ctx.state.dockSkolasRemoved) {
                ctx.state.phase = "awaiting-escape";
                effect("dock-flee");
                objective("damage");
            } else if (!ctx.state.pursuitCleared) {
                activate("pursuit", "summit", retain);
            } else if (!ctx.state.summitReached) {
                ctx.state.phase = "reach-summit";
                effect("dock-flee");
                objective("summit");
            } else if (!ctx.state.summitCleared) {
                activate("summit-clear", "summit-clear", retain);
            } else {
                activate("den-approach", "ledge", retain);
            }
            return;
        }
        if (!ctx.state.dockSkolasRemoved) {
            ctx.state.phase = "return-dock";
            objective("damage");
        } else if (!ctx.state.summitCleared || ctx.state.scene !== "den") {
            ctx.state.phase = "pursue-skolas";
            objective("summit");
        } else if (!ctx.state.ledgeReached) {
            activate("den-approach", "ledge", retain);
        } else if (!ctx.state.denFleeTriggered) {
            activate("den-intro", "ledge", retain);
        } else if (!ctx.state.captainsCleared) {
            activate("den-captains", "pit", retain);
        } else {
            activate("defense-" + (ctx.state.defenseCompleted + 1), "mesa", retain);
        }
    }
    ctx.on("activity.created", function() {
        common.initialize(ctx.state);
        ctx.state.phase = "loading";
        ctx.state.pikesReached = false;
        ctx.state.poolReached = false;
        ctx.state.walkerDestroyed = false;
        ctx.state.deckCleared = false;
        ctx.state.skolasApproached = false;
        ctx.state.skolasDamaged = false;
        ctx.state.dockSkolasRemoved = false;
        ctx.state.pursuitCleared = false;
        ctx.state.summitReached = false;
        ctx.state.summitCleared = false;
        ctx.state.ledgeReached = false;
        ctx.state.denFleeTriggered = false;
        ctx.state.captainsCleared = false;
        ctx.state.defenseCompleted = 0;
        ctx.state.clearedGroups = {};
        ctx.state.covesOptionalAdmitted = false;
        ctx.state.musicCovesEarned = false;
        ctx.state.musicMode = "";
    });
    ctx.on("activity.ready", function() {
        if (ctx.state.phase !== "loading") return;
        ctx.state.phase = "reach-walker";
        objective("pikes");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (ctx.state.completed || event.epoch !== ctx.state.sceneEpoch ||
            event.observationEpoch !== ctx.state.observationEpoch ||
            (event.id === ctx.state.scene && !ctx.state.needsRestore)) return;
        // A restored/advanced instance without an old cue journal has not
        // performed a new landing. Only the first ordinary admission owns it.
        var restoring = ctx.state.needsRestore === true;
        var initialAdmission = ctx.state.scene === "" && ctx.state.sceneEpoch === 0 &&
            ctx.state.observationEpoch === 0 && ctx.state.needsRestore !== true;
        if (ctx.state.needsRestore && event.id === ctx.state.sceneToRestore) ctx.state.scene = event.id;
        else common.enterScene(ctx.state, event.id);
        ctx.state.needsRestore = false;
        ctx.state.sceneToRestore = "";
        if (initialAdmission && event.id === "coves" && !ctx.state.poolReached && !ctx.state.walkerDestroyed) {
            ctx.state.covesOptionalAdmitted = true;
            ctx.state.musicCovesEarned = true;
            common.presentation(ctx, "landing_dialog");
        }
        if (!restoring && event.id === "den" && ctx.state.summitCleared && ctx.state.dockSkolasRemoved)
            common.presentation(ctx, "dock_exit_dialog");
        if (ctx.state.scene === "dock" && ctx.state.skolasDamaged && !ctx.state.dockSkolasRemoved)
            effect("skolas");
        restore(restoring);
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event)) return;
        if (ctx.state.scene === "coves" && !ctx.state.poolReached) {
            if (event.name === "pikes") ctx.state.pikesReached = true;
            else if (event.name === "pool") {
                ctx.state.poolReached = true;
                AuthoredStrikeCommon.presentation(ctx, "tank_dialog");
            }
            else return;
        } else if (ctx.state.scene === "dock" && ctx.state.deckCleared) {
            if (event.name === "skolas-approach" && !ctx.state.skolasApproached) {
                ctx.state.skolasApproached = true;
                AuthoredStrikeCommon.presentation(ctx, "skolas_intro_dialog");
            }
            else if (event.name === "summit" && ctx.state.dockSkolasRemoved && !ctx.state.summitReached)
                ctx.state.summitReached = true;
            else return;
        } else if (ctx.state.scene === "den" && ctx.state.summitCleared) {
            if (event.name === "ledge" && !ctx.state.ledgeReached) {
                ctx.state.ledgeReached = true;
                common.presentation(ctx, "skolas_ambush_dialog");
            }
            else if (event.name === "den-flee" && ctx.state.ledgeReached && !ctx.state.denFleeTriggered) {
                ctx.state.denFleeTriggered = true;
                common.presentation(ctx, "skolas_flee_dialog");
                effect("den-flee");
            } else return;
        } else return;
        restore();
    });
    function actor(event, kind) {
        if (!common.accept(ctx.state, event)) return;
        if (ctx.state.scene === "coves" && ctx.state.phase === "walker" && event.name === "walker") {
            if (kind === "sense") common.observeActor(ctx.state, event);
            else if (kind === "kill") common.observeKill(ctx.state, event);
            else common.observeDestruction(ctx.state, event);
            if (!common.actorDead(ctx.state, "walker")) return;
            ctx.state.walkerDestroyed = true;
            AuthoredStrikeCommon.presentation(ctx, "tank_done_dialog");
            restore();
        } else if (ctx.state.scene === "dock" && ctx.state.skolasApproached && event.name === "skolas" && kind === "sense") {
            var previous = ctx.state.actors.skolas;
            var previousSequence = previous && previous.sequence;
            var vitality = common.observeActor(ctx.state, event);
            var skolas = ctx.state.actors.skolas;
            if (ctx.state.skolasDamaged) {
                // Retirement corroborates a fresh allocated damage witness in
                // this observation lifetime; unbound defaults and old births
                // retained before Resume cannot acknowledge the escape. Native
                // retirement may omit generation; observeActor retains only
                // this current-authority actor generation across sparse updates.
                if (!ctx.state.dockSkolasRemoved && skolas && skolas.boundWitness === true &&
                    skolas.retired === true &&
                    skolas.generation === event.authorityGeneration && skolas.sequence === event.sequence &&
                    Number.isInteger(previousSequence) && event.sequence > previousSequence) {
                    ctx.state.dockSkolasRemoved = true;
                    restore();
                }
                return;
            }
            // This nonlethal quantized-damage gate is reconstruction. The
            // source event's named channels are retained independently; no
            // unknown getter hash is relabeled as a health fraction here.
            if (ctx.state.phase !== "damage-skolas" || vitality === null || vitality <= 0 || vitality >= 15) return;
            ctx.state.skolasDamaged = true;
            restore();
        }
    }
    ctx.on("strike.actor", function(event) { actor(event, "sense"); });
    ctx.on("strike.actor.killed", function(event) { actor(event, "kill"); });
    ctx.on("strike.actor.destroyed", function(event) { actor(event, "destruction"); });
    ctx.on("strike.squad", function(event) {
        var phase = ctx.state.phase;
        if (common.accept(ctx.state, event) && ctx.state.scene === "coves" && ctx.state.covesOptionalAdmitted === true) {
            var optional = Object.keys(optionalGroups).some(function(id) {
                var earned = id === "coves-tunnel" || id === "pool-support" && ctx.state.poolReached ||
                    id === "pool-after-walker" && ctx.state.walkerDestroyed;
                return earned && optionalGroups[id].indexOf(event.name) >= 0;
            });
            if (optional) {
                if (common.observeSquad(ctx, event)) ctx.state.clearedGroups[event.name] = true;
                return;
            }
        }
        if (!common.accept(ctx.state, event) || !groups[phase] || groups[phase].indexOf(event.name) < 0) return;
        if (common.observeSquad(ctx, event)) ctx.state.clearedGroups[event.name] = true;
        if (!allCleared(phase)) return;
        if (phase === "deck") {
            ctx.state.deckCleared = true;
            common.presentation(ctx, "baby_exit_dialog");
        }
        else if (phase === "pursuit") ctx.state.pursuitCleared = true;
        else if (phase === "summit-clear") ctx.state.summitCleared = true;
        else if (phase === "den-captains") {
            ctx.state.captainsCleared = true;
            // Availability follows removal of the authored Scorch Captain
            // encounter. This does not assert a pickup or weapon-use event.
            common.presentation(ctx, "cannon_dialog");
        }
        else {
            ctx.state.defenseCompleted++;
            if (ctx.state.defenseCompleted === 3) {
                music("", false);
                ctx.state.completed = true;
                ctx.state.phase = "complete";
                AuthoredStrikeCommon.presentation(ctx, "mission_complete_dialog");
                ctx.emit("activity.complete", {id:"a-kell-rising"});
                ctx.emit("strike.quest.credit", {id:"a-kell-rising.complete"});
                return;
            }
        }
        restore();
    });
    ctx.on("strike.observation.restarted", function() {
        common.restartObservations(ctx.state);
        if (ctx.state.completed) return;
        restoreMusic(true);
        ctx.state.needsRestore = true;
        ctx.state.sceneToRestore = ctx.state.scene;
        ctx.state.scene = "";
    });
    ctx.on("combat.report", function(event) {
        if (ctx.state.completed) return;
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
        // Historical journals predate this recovery capability. Only a new
        // runtime-qualified death may introduce checkpoint interruption.
        if (event.checkpointWipe !== undefined && MissionCommon.isCheckpointWipe(event) &&
            MissionCommon.checkpointScene(ctx.state, event) === "den" && ctx.state.summitCleared &&
            ["den-approach", "den-intro", "den-captains", "defense-1", "defense-2", "defense-3"].indexOf(ctx.state.phase) >= 0) {
            if (MissionCommon.interruptCheckpoint(ctx.state, event) && event.checkpointTarget === undefined)
                music("", false);
        }
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        music("", false);
        common.retry(ctx.state);
        restore();
    });
    ctx.on("player.respawned", function(event) {
        if (!ctx.state.interrupted || ctx.state.completed || event.scene !== MissionCommon.checkpointScene(ctx.state) ||
            event.epoch !== ctx.state.sceneEpoch) return;
        MissionCommon.finishCheckpointCancellation(ctx.state, event);
        ctx.state.interrupted = false;
        if (event.checkpointCancelled === true) {
            restoreMusic(false);
            return;
        }
        common.restartObservations(ctx.state);
        restore(true);
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"a-kell-rising"});
    });
})
