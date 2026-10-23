(function(ctx, variant) {
    function present(id) { if (!swordQuest) MissionCommon.presentation(ctx, id); }
    var common = AuthoredStrikeCommon;
    var swordQuest = !!(variant && variant.swordQuest);
    // The opening Wizard-clear door is described by the retail guide. These
    // three normal Wizard squads and their AI routes are authored; requiring
    // all admitted Wizard cohorts is explicit finite reconstruction policy.
    var fountsWizards = ["sq_wizard1", "sq_wizard2", "sq_anchor_wizard"];
    var asylumGuards = ["sq_left_wizard", "sq_right_wizard"];
    // Unique authored choices identify Cleaver/Arc, Boomer/Void and the
    // Taken/Solar Warden. The identity join is preserved with its guide limits.
    var wardens = [
        {name:"sq_blademaster0", credit:"sunless.arc"},
        {name:"sq_blademaster1", credit:"sunless.void"},
        {name:"sq_blademaster2", credit:"sunless.solar"}
    ];
    var waves = [
        ["sq_terrace_left", "sq_terrace_right"],
        ["sq_suppress_left", "sq_suppress_right"],
        ["sq_stormers_weak", "sq_stormers_strong"],
        ["sq_door_bouncer", "sq_door_enforcer", "sq_door_guardian"]
    ];
    function objective(phase, id) {
        ctx.state.phase = phase;
        ctx.emit("objective.activate", {id:id});
    }
    function encounter(id) { ctx.emit("encounter.activate", {id:id}); }
    function recoverUnavailableDarkblade() {
        if (swordQuest || ctx.state.completed || ctx.state.scene !== "crypts" || ctx.state.phase !== "darkblade") return;
        // A missing independent terminal must not strand this required life.
        // Consume passive published proof before observation reset clears it;
        // held feedback deliberately need not have updated the active actor.
        // The old qualified receipt remains a persisted-journal fallback.
        var proof = common.unavailableActorRecovery(ctx.state, "darkblade", ctx.state.darkbladeRecovery,
            ctx.state.darkbladeRetiredProof);
        if (proof) {
            ctx.state.darkbladeRecovery = {generation:proof.generation, scene:proof.scene, epoch:proof.epoch, issued:true};
            encounter("recover_darkblade");
        }
    }
    function stopMusic() {
        if (swordQuest) return;
        ctx.state.musicMode = "stop";
        encounter("music/stop");
    }
    function updateMusic(restore) {
        if (swordQuest) return;
        // A classified proposal may still be cancelled by resurrection. Keep
        // the descriptor selected until the checkpoint retry is committed.
        if (common.pendingCohortCheckpoint(ctx.state)) return;
        var mode = "stop";
        // The mission's F11 descriptor owns these playlist transitions. The
        // gameplay anchors are reconstructed from source and both recordings.
        if (ctx.state.completed) {
            if (ctx.state.musicVictoryEarned) mode = "victory";
        }
        else if (!ctx.state.interrupted) {
            if (ctx.state.scene === "crypts" && ctx.state.phase === "darkblade") mode = "boss";
            else if (ctx.state.scene === "crypts" && ctx.state.phase === "cell_intro") mode = "combat";
            else if (ctx.state.scene === "asylum" && ctx.state.phase === "defense") {
                mode = ctx.state.wave === waves.length ? "defense-final" : "combat";
            } else if (!ctx.state.fountsComplete &&
                (ctx.state.scene === "mausoleum" || ctx.state.scene === "founts") &&
                (ctx.state.presentationArrivalPending || ctx.state.musicMode === "arrival")) mode = "arrival";
        }
        if (ctx.state.musicMode === mode && !restore) return;
        // Every row uses the same descriptor. Reassert its complete F11 vector;
        // do not close/restart it when changing a Switch or restoring authority.
        ctx.state.musicMode = mode;
        encounter("music/" + mode);
    }
    function startFounts() {
        encounter("founts_reset");
        encounter("founts");
        objective("founts", "approach");
    }
    function restoreCompletedFounts() {
        encounter("founts_open");
        objective("approach", "asylum");
    }
    function startAsylum() {
        ctx.state.runes = {};
        ctx.state.wave = 0;
        objective("runes", "runes");
        updateMusic();
        encounter("runes_arm");
        encounter("asylum_guards");
        if (!ctx.state.asylumVisited) {
            present("runes");
            ctx.state.asylumVisited = true;
            encounter("asylum_initial");
        }
    }
    function restoreCompletedAsylum() {
        // Scene reconstruction closes the exit and forgets local authority.
        // Keep the earned runes/waves while restoring travel through this
        // Current, until actual Crypts admission takes checkpoint ownership.
        objective("travel", "crypts");
        encounter("runes_complete");
        encounter("asylum_open");
        encounter("after_door");
        encounter("asylum_guards");
    }
    function startCell() {
        delete ctx.state.darkbladeRecovery;
        delete ctx.state.darkbladeRetiredProof;
        ctx.state.bossAdds = 0;
        ctx.state.enraged = false;
        ctx.state.descended = false;
        ctx.state.wardens = {};
        ctx.state.questKills = {};
        ctx.state.questCredits = {};
        ctx.state.questReconciliation = null;
        encounter("cell_reset");
        if (swordQuest) encounter("wardens_reset");
        objective("cell_intro", "cell_intro");
        updateMusic();
    }
    function reconcileWarden(index) {
        var name = wardens[index].name;
        var warden = ctx.state.wardens[name];
        var kill = ctx.state.questKills[name];
        // Quota exhaustion also includes failed placements. It corroborates
        // the generation but never substitutes for the terminal combat event.
        if (!warden || !kill || warden.completedGeneration !== kill.authorityGeneration ||
            warden.retired || kill.requiresDeathWitness) return;
        warden.retired = true;
        // A sealed eligible terminal kill keeps its existing demand until
        // quota corroboration arrives. Retirement never admits a new actor.
        encounter("warden_retire_" + index);
    }
    function creditSwordQuest() {
        if (!swordQuest || !common.actorDead(ctx.state, "darkblade")) return;
        var boss = ctx.state.actors.darkblade;
        var bossKill = ctx.state.questKills.darkblade;
        if (!bossKill || bossKill.authorityGeneration !== boss.authorityGeneration) return;
        wardens.forEach(function(definition) {
            var warden = ctx.state.wardens[definition.name];
            var kill = ctx.state.questKills[definition.name];
            if (!warden || !warden.retired || !kill || ctx.state.questCredits[definition.credit]) return;
            var elapsed = bossKill.atUnixMilli - kill.atUnixMilli;
            if (elapsed < 0 || elapsed > 30000) return;
            ctx.state.questCredits[definition.credit] = true;
            ctx.emit("strike.quest.credit", {id:definition.credit});
        });
    }
    function sealSwordReconciliation() {
        if (!swordQuest) return;
        var boss = ctx.state.actors.darkblade;
        var bossKill = ctx.state.questKills.darkblade;
        var eligible = {};
        if (bossKill && bossKill.authorityGeneration === boss.authorityGeneration) {
            wardens.forEach(function(definition) {
                var kill = ctx.state.questKills[definition.name];
                var warden = ctx.state.wardens[definition.name];
                if (!warden || !kill || kill.requiresDeathWitness ||
                    (warden.authorityGeneration !== undefined && warden.authorityGeneration !== kill.authorityGeneration)) return;
                var elapsed = bossKill.atUnixMilli - kill.atUnixMilli;
                if (elapsed >= 0 && elapsed <= 30000) eligible[definition.name] = kill.authorityGeneration;
            });
        }
        // Only facts admitted before the proven boss death can be reconciled.
        // Completion continues immediately; later kills cannot enlarge this set.
        ctx.state.questReconciliation = {
            scene:ctx.state.scene, epoch:ctx.state.sceneEpoch,
            observationEpoch:ctx.state.observationEpoch, eligible:eligible
        };
    }
    function acceptSealedWardenQuota(event) {
        var sealed = ctx.state.questReconciliation;
        return ctx.state.completed && sealed && !ctx.state.interrupted &&
            event.scene === sealed.scene && event.scene === ctx.state.scene &&
            event.epoch === sealed.epoch && event.epoch === ctx.state.sceneEpoch &&
            event.observationEpoch === sealed.observationEpoch &&
            event.observationEpoch === ctx.state.observationEpoch &&
            Object.prototype.hasOwnProperty.call(sealed.eligible, event.name) &&
            event.authorityGeneration === sealed.eligible[event.name] &&
            event.generation === event.authorityGeneration;
    }
    function finish() {
        if (ctx.state.phase !== "darkblade" || !common.actorDead(ctx.state, "darkblade")) return;
        sealSwordReconciliation();
        creditSwordQuest();
        ctx.state.completed = true;
        ctx.state.phase = "mission_complete";
        if (!swordQuest) ctx.state.musicVictoryEarned = true;
        updateMusic();
        encounter("finished");
        ctx.emit("strike.quest.credit", {id:"sunless.complete"});
        present("complete");
        ctx.emit("activity.complete", {id:"sunless-cell"});
    }
    ctx.on("activity.ready", function() {
        if (ctx.state.ready) return;
        common.initialize(ctx.state);
        ctx.state.ready = true;
        ctx.state.fountsComplete = false;
        ctx.state.asylumComplete = false;
        ctx.state.asylumGuardClears = {};
        ctx.state.presentationArrivalPending = true;
        if (!swordQuest) ctx.state.musicMode = "stop";
        objective("approach", "approach");
    });
    ctx.on("strike.scene.ready", function(event) {
        if (!ctx.state.ready || ctx.state.completed || ctx.state.interrupted ||
            event.epoch !== ctx.state.sceneEpoch || event.observationEpoch !== ctx.state.observationEpoch ||
            ctx.state.scene === event.id) return;
        common.enterScene(ctx.state, event.id);
        if (event.id === "founts") {
            if (!ctx.state.fountsComplete) startFounts();
            else restoreCompletedFounts();
        } else if (event.id === "asylum" && ctx.state.fountsComplete) {
            if (!ctx.state.asylumComplete) startAsylum();
            else restoreCompletedAsylum();
        } else if (event.id === "crypts" && ctx.state.asylumComplete) {
            startCell();
            if (!ctx.state.cryptsVisited) {
                ctx.state.cryptsVisited = true;
                encounter("shriekers");
            }
        }
        updateMusic();
        if (ctx.state.presentationArrivalPending) {
            present("arrival");
            delete ctx.state.presentationArrivalPending;
        }
    });
    ctx.on("strike.object", function(event) {
        if (ctx.state.phase !== "runes" || ctx.state.scene !== "asylum" ||
            (event.name !== "rune_left" && event.name !== "rune_right")) return;
        var object = common.observeObject(ctx.state, event);
        if (!object || !object.interactionAccepted || ctx.state.runes[event.name]) return;
        ctx.state.runes[event.name] = true;
        encounter(event.name);
        if (!ctx.state.runes.rune_left || !ctx.state.runes.rune_right) {
            present("first-battery");
            ctx.emit("objective.activate", {id:"runes"});
            return;
        }
        ctx.state.wave = 1;
        encounter("runes_complete");
        objective("defense", "defense");
        encounter("wave_1");
        updateMusic();
    });
    ctx.on("strike.squad", function(event) {
        if (asylumGuards.indexOf(event.name) >= 0) {
            // Optional battery guards never gate Runes or defense waves.
            // Preserve a qualified finite clear across ordinary backtracking.
            if (ctx.state.scene !== "asylum" || !ctx.state.fountsComplete ||
                ["runes", "defense", "travel"].indexOf(ctx.state.phase) < 0 ||
                !common.observeSquad(ctx, event)) return;
            ctx.state.asylumGuardClears = ctx.state.asylumGuardClears || {};
            ctx.state.asylumGuardClears[event.name] = true;
            return;
        }
        if (ctx.state.phase === "founts") {
            if (ctx.state.scene !== "founts" || fountsWizards.indexOf(event.name) < 0 ||
                !common.observeSquad(ctx, event)) return;
            if (!fountsWizards.every(function(name) {
                return ctx.state.squads[name] && ctx.state.squads[name].cleared;
            })) return;
            ctx.state.fountsComplete = true;
            encounter("founts_open");
            objective("approach", "asylum");
            return;
        }
        var wardenIndex = wardens.findIndex(function(definition) { return definition.name === event.name; });
        if (wardenIndex >= 0) {
            if (!swordQuest) return;
            var late = acceptSealedWardenQuota(event);
            if (!late && (ctx.state.phase !== "darkblade" || !common.accept(ctx.state, event))) return;
            var warden = ctx.state.wardens[event.name];
            if (!warden || warden.retired) return;
            MissionCommon.observeQuotaClear(warden, event);
            // Keep positive authority demand until the terminal incident has
            // also arrived; retiring on quota first would discard that proof.
            reconcileWarden(wardenIndex);
            if (late) creditSwordQuest();
            return;
        }
        if (ctx.state.phase !== "defense") {
            if (waves.some(function(names) { return names.indexOf(event.name) >= 0; })) return;
            common.observeSquad(ctx, event);
            return;
        }
        var required = waves[ctx.state.wave - 1];
        if (required.indexOf(event.name) < 0 || !common.observeSquad(ctx, event)) return;
        if (!required.every(function(name) { return ctx.state.squads[name] && ctx.state.squads[name].cleared; })) return;
        if (ctx.state.wave < waves.length) {
            ctx.state.wave++;
            encounter("wave_" + ctx.state.wave);
            updateMusic();
        } else {
            ctx.state.asylumComplete = true;
            objective("travel", "crypts");
            encounter("asylum_open");
            encounter("after_door");
            updateMusic();
        }
    });
    ctx.on("strike.trigger", function(event) {
        if (!common.accept(ctx.state, event) || ctx.state.scene !== "crypts" || !ctx.state.asylumComplete) return;
        if (event.name === "crypts-entry" && ctx.state.phase === "cell_intro") {
            present("crypts-entry");
        } else if (event.name === "bridge" && !ctx.state.bridgeVisited) {
            ctx.state.bridgeVisited = true;
            encounter("bridge");
            // The authored client sequence owns its dialogue alternatives.
            // This route boundary is reconstructed, not a speech timer.
            if (ctx.state.phase === "cell_intro") present("crypts-banter");
        } else if (event.name === "descended" && ctx.state.phase === "cell_intro") {
            ctx.state.descended = true;
            present("cell");
            objective("darkblade", "darkblade");
            encounter("darkblade");
            updateMusic();
        }
    });
    ctx.on("strike.actor", function(event) {
        if (ctx.state.phase !== "darkblade" || event.name !== "darkblade") return;
        var health = common.observeActor(ctx.state, event);
        finish();
        if (ctx.state.completed || health === null || health <= 0) return;
        // Quarter-health support waves, rounded to the native four-bit
        // vitality samples. They never create an artificial immunity gate.
        [11, 7, 3].forEach(function(threshold, index) {
            if (health <= threshold && ctx.state.bossAdds <= index) {
                ctx.state.bossAdds = index + 1;
                encounter("boss_adds_" + (index + 1));
                if (swordQuest) {
                    ctx.state.wardens[wardens[index].name] = {};
                    // The authored named Wardens and their order are known;
                    // these quarter-health admission points are reconstructed.
                    encounter("warden_" + index);
                }
            }
        });
        // Guides place the helmet break near15%. The package independently
        // establishes boss_phase2 as its trigger, not this exact threshold.
        if (health <= 2 && !ctx.state.enraged) {
            ctx.state.enraged = true;
            encounter("enrage");
        }
    });
    ctx.on("strike.quest.kill", function(event) {
        if (!swordQuest || ctx.state.phase !== "darkblade" || !common.accept(ctx.state, event) ||
            !Number.isSafeInteger(event.atUnixMilli) || event.atUnixMilli < 0 ||
            !Number.isInteger(event.authorityGeneration) || event.authorityGeneration < 0) return;
        var index = wardens.findIndex(function(definition) { return definition.name === event.name; });
        if (event.name !== "darkblade" && (index < 0 || !ctx.state.wardens[event.name])) return;
        var previous = ctx.state.questKills[event.name];
        if (previous && previous.authorityGeneration === event.authorityGeneration) return;
        ctx.state.questKills[event.name] = {
            atUnixMilli:event.atUnixMilli, authorityGeneration:event.authorityGeneration,
            requiresDeathWitness:event.requiresDeathWitness === true
        };
        if (index >= 0) reconcileWarden(index);
    });
    ctx.on("strike.actor.killed", function(event) {
        if (ctx.state.phase !== "darkblade" || event.name !== "darkblade") return;
        common.observeKill(ctx.state, event);
        finish();
    });
    ctx.on("strike.darkblade.recovery.acknowledged", function(event) {
        if (swordQuest || !common.accept(ctx.state, event)) return;
        var request = ctx.state.darkbladeRecovery;
        var actor = ctx.state.actors.darkblade;
        if (request && request.epoch === ctx.state.sceneEpoch && actor &&
            Number.isInteger(event.generation) && event.generation > 0 && event.generation !== request.generation &&
            actor.generation === event.generation && actor.authorityGeneration === event.generation &&
            actor.sequence === event.sequence) delete ctx.state.darkbladeRecovery;
    });
    ctx.on("strike.darkblade.retirement-qualified", function(event) {
        if (swordQuest || !common.accept(ctx.state, event) || ctx.state.phase !== "darkblade") return;
        var actor = ctx.state.actors.darkblade;
        if (actor && actor.generation === event.generation && actor.authorityGeneration === event.generation &&
            actor.sequence === event.sequence && actor.retired === true && actor.bodyVitality === 0)
            ctx.state.darkbladeRetiredProof = {generation:event.generation, sequence:event.sequence,
                epoch:ctx.state.sceneEpoch, observationEpoch:ctx.state.observationEpoch};
    });
    ctx.on("strike.observation.restarted", function() {
        if (ctx.state.ready) {
            recoverUnavailableDarkblade();
            delete ctx.state.darkbladeRetiredProof;
            common.restartObservations(ctx.state);
            updateMusic(true);
        }
    });
    ctx.on("strike.checkpoint.retry", function(event) {
        // The shared checkpoint handshake publishes only scene and the next
        // scene epoch after verified owned death/reload; no observation epoch.
        if (!ctx.state.ready || ctx.state.completed || !ctx.state.interrupted ||
            event.scene !== MissionCommon.checkpointScene(ctx.state) || event.epoch !== ctx.state.sceneEpoch + 1) return;
        if (!MissionCommon.beginCheckpointRetry(ctx.state, event)) return;
        // Release the old attempt before reconstruction. In particular, an
        // already-consumed finite arrival bed cannot become a fresh intro.
        stopMusic();
        common.retry(ctx.state);
        ctx.state.sceneEpoch = event.epoch;
        if (ctx.state.scene === "founts") {
            if (!ctx.state.fountsComplete) startFounts();
            else restoreCompletedFounts();
        } else if (ctx.state.scene === "asylum" && ctx.state.fountsComplete) {
            if (!ctx.state.asylumComplete) {
                ctx.state.asylumGuardClears = {};
                startAsylum();
            }
            else restoreCompletedAsylum();
        } else if (ctx.state.scene === "crypts" && ctx.state.asylumComplete) startCell();
        updateMusic();
    });
    ctx.on("combat.report", function(event) {
        if (!ctx.state.ready || ctx.state.completed) return;
        if (MissionCommon.isCheckpointWipe(event) &&
            (MissionCommon.checkpointScene(ctx.state, event) === "founts" || MissionCommon.checkpointScene(ctx.state, event) === "asylum" ||
             MissionCommon.checkpointScene(ctx.state, event) === "crypts")) {
            if (MissionCommon.interruptCheckpoint(ctx.state, event) &&
                (event.checkpointWipe !== true || !ctx.state.checkpointTarget)) stopMusic();
        }
        if (MissionCommon.accountCombat(ctx.state, event, MissionCommon.strikeCombat))
            MissionCommon.emitCombat(ctx, event, MissionCommon.strikeCombat);
    });
    ctx.on("player.respawned", function(event) {
        if (event.checkpointCancelled === true) {
            if (event.scene === MissionCommon.checkpointScene(ctx.state) && event.epoch === ctx.state.sceneEpoch) {
                MissionCommon.finishCheckpointCancellation(ctx.state, event);
                ctx.state.interrupted = false;
                updateMusic();
            }
            return;
        }
        if (event.scene === MissionCommon.checkpointScene(ctx.state) && event.epoch === ctx.state.sceneEpoch && ctx.state.interrupted) {
            MissionCommon.finishCheckpointCancellation(ctx.state, event);
            ctx.state.interrupted = false;
            recoverUnavailableDarkblade();
            common.restartObservations(ctx.state);
            updateMusic();
        }
    });
    ctx.on("mission.countdown.elapsed", function() {
        if (!ctx.state.completed || ctx.state.phase === "postgame") return;
        ctx.state.phase = "postgame";
        ctx.emit("activity.results", {id:"sunless-cell"});
    });
})
