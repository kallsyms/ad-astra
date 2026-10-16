# Native earned Results and group Orbit, 2026-10-16

Both authenticated clients displayed their own earned Results, separate stats
and two private item icons, then returned together to native Orbit through the
host's real Continue action. This completes the targeted **diagnostic earned
postgame continuation** check. Actual mission travel/combat/completion belongs
to the earlier [ordinary candidate13 run](../20261016-fireteam-candidate13-native/),
which was interrupted by a host emulator stall at Mission End. These two runs
are not an uninterrupted paired gameplay pass.

The isolated [continuation harness provenance](../20261016-fireteam-earned-postgame-continuation/)
records the reviewed launcher. The original earned revision43 snapshot was
cloned exactly; both fresh native connections selected Dark Within and reported
their own source56 Current/Ready/Started before receiving stored Results. No
combat, mission sensor, player assist or award was replayed. The presentation
clock was freshly based and is not claimed as the original elapsed time.

| Native observation (UTC) | Preview |
| --- | --- |
| 10:18:36 host: own1 kill/0 precision/1 death, two own icons; peer2/0/1, private placeholders | [Host Results](earned-host-results.jpg) |
| 10:18:36 guest: own2/0/1, two own icons; peer1/0/1, private placeholders | [Guest Results](earned-guest-results.jpg) |
| 10:19:18 host: two ships/account cards and Set Destination | [Host group Orbit](earned-host-group-orbit.jpg) |
| 10:19:20 guest: same group and Waiting for Fireteam Leader | [Guest group Orbit](earned-guest-group-orbit.jpg) |

The host held Triangle for8 seconds starting10:19:00.667221. Both clients then
accepted normal cursor input at10:19:40–41. At the bounded settled check, main
traffic was fresh within5.4 seconds on both clients. A consistent SQLite backup
at10:20:09 was identical to the first post-Orbit backup at10:19:32. The independent
semantic database audit is recorded in the dated progress log and continuation
provenance; these previews alone do not establish item/award idempotency.

Before this attempt, the repeatedly stalled client's complete cache contents
were preserved. Only435 pinned immutable CPU object files were copied from the
healthy client; shader/pipeline cache and mutable SPU data regenerated normally.
The original binary, configuration, identity, savedata, network and earned DB
were unchanged. Successful staging after this isolation is an association,
not proof of corrupt cache or a causal fix.

[provenance.json](provenance.json) contains build/ELF/patch-manifest hashes,
original-image hashes, redacted authority timing, private evidence hashes,
cache-manifest hash and cleanup receipt. Original images, raw traces, database
backups and the full preserved cache remain private on the trial host. Only
small previews and nonsecret metadata are retained here. At10:20:33 both owned
emulators and the isolated trial8 server stopped; bounded helpers stopped, and
unrelated containers were left running. The regenerated disposable cache remains
in place, with the old cache preserved separately. The diagnostic launcher is
isolated from the ordinary production candidate.
