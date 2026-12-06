(function(ctx) {
    ctx.on("roi.vosik.fight.started", function(event) {
        var value = ctx.state.vosik;
        if (!ctx.state.started || ctx.state.interrupted || ctx.state.completed ||
            ctx.state.phase !== "nest-boss" || ctx.state.phaseCleared || !value || value.stage !== "charges" ||
            value.nativeFightStarted || event.epoch !== ctx.state.sceneEpoch || event.source !== "9d51e118:28:148" ||
            !Number.isInteger(event.sequence) || event.sequence <= 0 ||
            !Number.isSafeInteger(event.atUnixMilli) || event.atUnixMilli <= 0) return;
        value.nativeFightStarted = true;
        // The opening projection can precede player admission on checkpoint
        // entry. Re-publish the shield now that the live roster is known so
        // solo sessions receive their one-player adaptation and fireteams keep
        // the retail two-layer shield before the first charge batch starts.
        ctx.emit("encounter.activate", {id:"vosik-rearm"});
    });
    ctx.on("roi.vosik.room.excluded", function(event) {
        var value = ctx.state.vosik;
        var person = ctx.state.players && ctx.state.players["id:" + event.player];
        if (!ctx.state.started || ctx.state.interrupted || ctx.state.completed ||
            ctx.state.phase !== "nest-boss" || !value || value.stage !== "density" ||
            event.epoch !== ctx.state.sceneEpoch || event.round !== value.round ||
            !person || !person.alive || !person.connected || person.life !== event.playerLife ||
            person.admission !== event.admission || person.safeRoom !== event.room ||
            !Number.isInteger(event.room) || event.room < 0 || event.room >= 4 ||
            !Number.isInteger(event.challenge) || event.challenge <= 0 || !Number.isInteger(event.sequence) || event.sequence <= 0 ||
            !Number.isSafeInteger(event.atUnixMilli) || event.atUnixMilli <= 0 || event.atUnixMilli >= value.densityDeadline ||
            !/^[a-f0-9]{64}$/.test(event.sourceAdmission) || !/^[a-f0-9]{16}$/.test(event.sourceJoin)) return;
        var previous = value.nativeRoomSamples && value.nativeRoomSamples[event.player];
        if (previous && previous.sourceAdmission === event.sourceAdmission && previous.sourceJoin === event.sourceJoin &&
            event.challenge < previous.challenge) return;
        person.safeRoom = null;
        if (value.nativeRoomSamples) delete value.nativeRoomSamples[event.player];
    });
    ctx.on("roi.vosik.room.query.published", function(event) {
        var value = ctx.state.vosik;
        if (!ctx.state.started || ctx.state.interrupted || ctx.state.completed ||
            ctx.state.phase !== "nest-boss" || !value || value.stage !== "density" ||
            event.epoch !== ctx.state.sceneEpoch || event.round !== value.round ||
            !Number.isInteger(event.challenge) || event.challenge <= 0 ||
            !Number.isSafeInteger(event.atUnixMilli) || !Number.isSafeInteger(event.deadline) ||
            event.deadline <= event.atUnixMilli || event.deadline > value.densityDeadline ||
            event.deadline - event.atUnixMilli > 1200) return;
        value.nativeRoomQueryDeadline = event.deadline;
    });
    // These samples originate only from the source simulator's requested
    // singleton-F12 query. A complete four-room result cannot choose between
    // overlapping positives. The short expiry is protocol sampling policy,
    // not a source timer or evidence that a physical door closed.
    ctx.on("roi.vosik.room.sampled", function(event) {
        var value = ctx.state.vosik;
        var person = ctx.state.players && ctx.state.players["id:" + event.player];
        if (!ctx.state.started || ctx.state.interrupted || ctx.state.completed ||
            ctx.state.phase !== "nest-boss" || !value || value.stage !== "density" ||
            event.epoch !== ctx.state.sceneEpoch || event.round !== value.round ||
            !person || !person.alive || !person.connected || person.life !== event.playerLife ||
            person.admission !== event.admission || typeof event.player !== "string" || !/^[a-f0-9]{1,16}$/.test(event.player) ||
            !/^[a-f0-9]{64}$/.test(event.sourceAdmission) || !/^[a-f0-9]{16}$/.test(event.sourceJoin) ||
            !Number.isInteger(event.challenge) || event.challenge <= 0 || event.challenge > 2147483647 ||
            !Number.isInteger(event.sequence) || event.sequence <= 0 ||
            !Number.isSafeInteger(event.atUnixMilli) || event.atUnixMilli <= 0 ||
            !Number.isSafeInteger(event.expiresAtUnixMilli) || event.expiresAtUnixMilli <= event.atUnixMilli ||
            event.expiresAtUnixMilli - event.atUnixMilli > 1200 || event.expiresAtUnixMilli > value.densityDeadline ||
            !Number.isInteger(event.room) || event.room < -1 || event.room >= 4) return;
        var samples = value.nativeRoomSamples || (value.nativeRoomSamples = {});
        var previous = samples[event.player];
        if (previous && previous.epoch === event.epoch && previous.round === event.round &&
            previous.sourceAdmission === event.sourceAdmission && previous.sourceJoin === event.sourceJoin &&
            (event.challenge <= previous.challenge || event.atUnixMilli < previous.at)) return;
        var room = value.activeRooms.indexOf(event.room) >= 0 ? event.room : null;
        samples[event.player] = {epoch:event.epoch, round:event.round, life:event.playerLife,
            admission:event.admission, sourceAdmission:event.sourceAdmission, sourceJoin:event.sourceJoin,
            challenge:event.challenge, sequence:event.sequence, at:event.atUnixMilli,
            expires:event.expiresAtUnixMilli, room:room};
        person.safeRoom = room;
        value.nativeRoomQueryDeadline = Math.min(value.densityDeadline,event.atUnixMilli + 100);
    });
    // Registered before the policy deadline handler. Old safety cannot survive
    // a lost query, source/target reentry or a player leaving the room.
    ctx.on("roi.elapsed", function(event) {
        var value = ctx.state.vosik;
        if (ctx.state.phase !== "nest-boss" || !value || value.stage !== "density" ||
            event.epoch !== ctx.state.sceneEpoch || !Number.isSafeInteger(event.atUnixMilli)) return;
        if (value.nativeRoomQueryDeadline && event.atUnixMilli >= value.nativeRoomQueryDeadline)
            delete value.nativeRoomQueryDeadline;
        Object.keys(ctx.state.players || {}).forEach(function(key) {
            var person = ctx.state.players[key];
            var sample = value.nativeRoomSamples && value.nativeRoomSamples[key.slice(3)];
            if (!sample || sample.epoch !== event.epoch || sample.round !== value.round ||
                sample.life !== person.life || sample.admission !== person.admission ||
                sample.expires < Math.min(event.atUnixMilli,value.densityDeadline) || sample.room !== person.safeRoom) person.safeRoom = null;
        });
    });
    // The adapter supplies an actual requested F4 bound-entity getter after
    // native admission. These witnesses are separate from the monitor deadline
    // and never accept a missing/removed entity as a destruction event.
    ctx.on("roi.vosik.object.observed", function(event) {
        var value = ctx.state.vosik;
        if (!ctx.state.started || ctx.state.interrupted || ctx.state.completed ||
            ctx.state.phase !== "nest-boss" || !value || value.stage !== "charges" ||
            event.epoch !== ctx.state.sceneEpoch || !Number.isSafeInteger(event.atUnixMilli) || event.atUnixMilli <= 0 ||
            !Number.isInteger(event.monitor) || event.monitor < 0 || event.monitor >= 15 || value.monitor !== event.monitor ||
            !Number.isInteger(event.generation) || event.generation <= 0 ||
            !Number.isInteger(event.sequence) || event.sequence <= 0 ||
            event.source !== "9d51e118:4:" + (72 + 4 * event.monitor) ||
            typeof event.admission !== "string" || !/^[a-f0-9]{64}$/.test(event.admission) ||
            typeof event.join !== "string" || !/^[a-f0-9]{16}$/.test(event.join) ||
            !Number.isInteger(event.loadEpoch) || event.loadEpoch < 0 || event.loadEpoch > 255 ||
            typeof event.hasLiveEntity !== "boolean" || event.boundEntityPresent !== true) return;
        var objects = value.nativeObjects || (value.nativeObjects = {});
        var previous = objects[event.source];
        if (!previous || previous.epoch !== event.epoch || previous.round !== value.round ||
            previous.generation !== event.generation || previous.admission !== event.admission ||
            previous.join !== event.join || previous.loadEpoch !== event.loadEpoch) {
            previous = {epoch:event.epoch, round:value.round, generation:event.generation,
                admission:event.admission, join:event.join, loadEpoch:event.loadEpoch, sequence:0, hadLiveEntity:false};
        }
        if (event.sequence <= previous.sequence || event.atUnixMilli < (previous.atUnixMilli || 0)) return;
        previous.hadLiveEntity = previous.hadLiveEntity || event.hasLiveEntity;
        previous.sequence = event.sequence;
        previous.atUnixMilli = event.atUnixMilli;
        previous.monitor = event.monitor;
        previous.boundDead = previous.hadLiveEntity && !event.hasLiveEntity && event.boundEntityPresent;
        objects[event.source] = previous;
    });
})(ctx);
