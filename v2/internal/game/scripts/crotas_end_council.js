(function(ctx, policy, raid) {
    // The original encounter ends after a post-boss cleanup interval. Its exact
    // server cadence is unrecovered; allow at most two minutes for remaining
    // guards, and finish sooner when every requested group has been defeated.
    var cleanupMillis = 120000;
    // Original normal/hard preparation is 180/120 seconds including the final
    // 30-second Liturgy. The authored enrage temper owns the native countdown
    // and lethal spell; the unassisted failure path is verified in RPCS3.
    var songDelayMillis = policy.hard ? 90000 : 150000;
    var openingGuards = [11, 12, 13, 14, 15, 16, 17, 18, 21, 22, 23, 24, 25, 26, 29, 30, 49, 50, 51, 52];
    var hallGuards = [[31, 32, 33, 34, 35], [38, 39, 40, 41, 42]];

    function requestGuards(indices) {
        indices.forEach(function(index) {
            ctx.state.council.guards[index] = {observation: {}, defeated: false};
        });
    }
    function prepare() {
        ctx.state.council = {
            started: false, halls: [false, false], guards: {},
            wizards: [{}, {}], shriekers: [{}, {}], boss: {}, unlocked: false
        };
        ctx.emit("encounter.activate", {id: "council-prepare"});
        ctx.emit("encounter.activate", {id: "council-boss-retire"});
        ctx.emit("encounter.activate", {id: "council-barriers-close"});
    }
    function input(event) {
        return ctx.state.phase === "council" && !ctx.state.interrupted &&
            event.epoch === ctx.state.sceneEpoch && ctx.state.council;
    }
    function timedInput(event) {
        return input(event) && Number.isSafeInteger(event.atUnixMilli) && event.atUnixMilli > 0;
    }
    function clear(squad, event) {
        return !squad.defeated && raid.clearedPopulation(squad, event);
    }
    function finish() {
        var council = ctx.state.council;
        delete council.deadline;
        delete council.deadlineStage;
        council.completed = true;
        // Clear retained demands as well as live actors before the next phase.
        // A replacement observer must not recreate the previous encounter.
        ctx.emit("encounter.activate", {id: "council-cleared"});
        ctx.state.phase = "finale";
        ctx.state.scene = "finale";
        ctx.state.sceneEpoch++;
        ctx.emit("objective.complete", {id: "council"});
        ctx.emit("objective.activate", {id: "finale"});
    }
    function finishIfClear() {
        var council = ctx.state.council;
        if (council.boss.defeated && Object.keys(council.guards).every(function(index) {
            return council.guards[index].defeated;
        })) finish();
    }

    // Registered after the Hall binder: only its accepted exit can create the
    // Council. A duplicate or rejected contact cannot reset a running fight.
    ctx.on("activity.ready", function() {
        if (ctx.state.phase === "council" && !ctx.state.council) prepare();
    });
    ctx.on("raid.hall.exit", function() {
        if (ctx.state.phase === "council" && !ctx.state.council) prepare();
    });
    ctx.on("raid.checkpoint.retry", function(event) {
        if (ctx.state.phase !== "council" || !ctx.state.interrupted || event.scene !== "council" ||
            !Number.isSafeInteger(event.epoch) || event.epoch !== ctx.state.sceneEpoch + 1) return;
        ctx.state.sceneEpoch = event.epoch;
        ctx.state.interrupted = false;
        ctx.state.checkpointRequired = false;
        ctx.emit("encounter.activate", {id: "bridge-passage-open"});
        ctx.emit("encounter.activate", {id: "hall-barrier-open-0"});
        ctx.emit("encounter.activate", {id: "hall-barrier-open-1"});
        ctx.emit("encounter.activate", {id: ctx.state.hall && ctx.state.hall.chestSaved ? "hall-chest-open" : "hall-chest-close"});
        prepare();
        ctx.emit("objective.activate", {id: "council"});
    });
    ctx.on("raid.observation.restarted", function(event) {
        if (!Number.isSafeInteger(event.atUnixMilli) || event.atUnixMilli <= 0) return;
        var council = ctx.state.council;
        if (!council) return;
        // Keep independently earned sides and defeats, but never carry a
        // positive witness or sequence number across native manager lifetimes.
        [council.wizards, council.shriekers].forEach(function(groups) {
            groups.forEach(function(squad, index) { groups[index] = {defeated: !!squad.defeated}; });
        });
        council.boss = {defeated: !!council.boss.defeated};
        Object.keys(council.guards).forEach(function(index) {
            council.guards[index].observation = {};
        });
        if (ctx.state.phase === "council" && !ctx.state.interrupted && council.songActive && !council.boss.defeated)
            ctx.emit("encounter.activate", {id: "council-song-start"});
    });
    ctx.on("raid.council.start", function(event) {
        if (!timedInput(event) || ctx.state.council.started) return;
        ctx.state.council.started = true;
        ctx.state.council.startedAt = event.atUnixMilli;
        ctx.state.council.deadline = event.atUnixMilli + songDelayMillis;
        ctx.state.council.deadlineStage = "song";
        requestGuards(openingGuards);
        ctx.emit("encounter.activate", {id: "council-opening"});
    });
    ctx.on("raid.council.hall", function(event) {
        if (!input(event) || !ctx.state.council.started || ctx.state.council.boss.defeated ||
            !Number.isInteger(event.side) || event.side < 0 || event.side > 1 || ctx.state.council.halls[event.side]) return;
        ctx.state.council.halls[event.side] = true;
        requestGuards(hallGuards[event.side]);
        ctx.emit("encounter.activate", {id: "council-hall-" + event.side});
    });
    ctx.on("raid.council.wizard", function(event) {
        if (!input(event) || !ctx.state.council.started ||
            !Number.isInteger(event.side) || event.side < 0 || event.side > 1) return;
        var squad = ctx.state.council.wizards[event.side];
        if (!clear(squad, event)) return;
        squad.defeated = true;
        ctx.emit("encounter.activate", {id: "council-wizard-cleared-" + event.side});
        ctx.emit("encounter.activate", {id: "council-shrieker-" + event.side});
    });
    ctx.on("raid.council.shrieker", function(event) {
        if (!input(event) || !ctx.state.council.started ||
            !Number.isInteger(event.side) || event.side < 0 || event.side > 1 ||
            !ctx.state.council.wizards[event.side].defeated) return;
        var council = ctx.state.council, squad = council.shriekers[event.side];
        if (!clear(squad, event)) return;
        squad.defeated = true;
        ctx.emit("encounter.activate", {id: "council-shrieker-cleared-" + event.side});
        if (council.shriekers.every(function(group) { return group.defeated; })) {
            council.unlocked = true;
            ctx.emit("encounter.activate", {id: "council-vulnerable"});
            ctx.emit("encounter.activate", {id: "council-barriers-open"});
        }
    });
    ctx.on("raid.council.boss", function(event) {
        if (!timedInput(event) || !ctx.state.council.started) return;
        var council = ctx.state.council;
        // The adapter validates the authored boss's terminal combat report.
        // Fixed-actor retirement and routing-squad exhaustion also occur on
        // cleanup, so neither can earn this defeat.
        if (event.killed !== true || council.boss.defeated || !council.unlocked) return;
        council.boss.defeated = true;
        council.songActive = false;
        council.deadline = event.atUnixMilli + cleanupMillis;
        council.deadlineStage = "cleanup";
        ctx.emit("encounter.activate", {id: "council-boss-retire"});
        ctx.emit("encounter.activate", {id: "council-boss-cleared"});
        finishIfClear();
    });
    ctx.on("raid.council.guard", function(event) {
        if (!input(event) || !ctx.state.council.started || !Number.isInteger(event.index)) return;
        var squad = ctx.state.council.guards[event.index];
        if (!squad || squad.defeated || !raid.clearedPopulation(squad.observation, event)) return;
        squad.defeated = true;
        ctx.emit("encounter.activate", {id: "council-guard-cleared-" + event.index});
        finishIfClear();
    });
    ctx.on("raid.council.elapsed", function(event) {
        if (!timedInput(event) || event.stage !== ctx.state.council.deadlineStage ||
            event.deadline !== ctx.state.council.deadline || event.atUnixMilli < ctx.state.council.deadline) return;
        var council = ctx.state.council;
        if (council.boss.defeated && event.stage === "cleanup") {
            finish();
        } else if (council.started && !council.boss.defeated && !council.songActive && event.stage === "song") {
            council.songActive = true;
            council.songStartedAt = event.atUnixMilli;
            delete council.deadline;
            delete council.deadlineStage;
            ctx.emit("encounter.activate", {id: "council-song-start"});
        }
    });
})
