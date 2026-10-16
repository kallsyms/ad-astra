# Exact-earned paired postgame continuation

This is a diagnostic patch against the immutable candidate13 source manifest
named in `provenance.json`. It restores the original earned Dark Within runtime
and its two original authenticated participants into fresh native managers, then
presents the already-earned private statistics, original reward items and Results.
It does not change production admission policy or establish another complete
mission replay. Whole databases, raw captures, client state and binaries remain
ignored.

`candidate13-earned-postgame.patch` contains three small parent call-site changes
and the two isolated helper/test additions. It applies cleanly to the pinned
candidate13 source (`git apply --check` passed). Apply it only to a disposable copy
of that exact parent. The normal production source has no restoration option.
The helper is enabled only by the exact instance value
`D1_EARNED_FIRETEAM_POSTGAME=dark-within-cbb4dee7a58793ccee6a9f75c21d9298`.

Before boot, the complete consistent earned SQLite backup and trial8 copy matched
byte-for-byte. An independent comparison covered all 59 tables, including
`sqlite_sequence`, plus columns, schema SQL, indexes and triggers; integrity and
foreign-key checks passed. The saved runtime remains revision43/postgame, with
43 events, 23 event receipts, no pending commands and all seven original award
receipts. The raw state, script, capabilities, source and binary hashes are in
`provenance.json`.

The patch keeps normal authentication, selected-character ownership, leased C03,
native C0c reservation, per-stream clocks/epochs and whole-write receipts. Only
the existing active saved guest membership is accepted by the isolated completed
presentation path; the normal completed-launch refusal remains intact. Each
account has its own facade and inventory projection over the one saved runtime.
Both fresh clients must report their own Current56, Ready and Started before
paired Results can be presented. No old transport, core, token or native epoch is
copied. Gameplay, collectible and quest input consumers are bypassed only for
this exact diagnostic cohort. The helper dispatches no mission, countdown,
completion or reward event and calls no award/quest-reconciliation API.

Results use ordinary typed projectors, the existing terminal clock publisher,
receipt-tagged completed-status/character refresh, original own item projections
and an expired countdown in each fresh manager's clock. Original gameplay elapsed
time is not restored. Actual normal login/Continue can deliver the four already
pending items once, using their original item keys; those bounded delivery and
session/resource bookkeeping changes must be reported separately from immutable
earned combat, XP, quest and award history.

Offline validation passed:

- Exact-pair and refusal guards, native C03/C0c/bare guest handlers and real
  Current/Ready/Started/Results writers: 5.302 seconds.
- The new tests plus related mission-group, participant, completion and gameplay
  clock guards under the race detector: 99.034 seconds.
- Pinned staticcheck v0.8.1 on the materialized parent plus exact patch: exit0.
  Its virtual-new-file Go-overlay loader failed separately; that failed attempt
  was retained and is not counted as validation.
- Isolated server build and independent five-file source/binary hash review.

The paired writer regression verifies local-first personal statistics, two own
rewards with no peer rewards, expired timer/Results and receipt-only Activated.
A failed main-stream status write cannot commit Activated or either Results
latch. Its full 59-table comparison permits only normal session/resource clock
changes; original state, events, receipts, awards, XP and quest rows remain exact.

Both actual native Results and responsive group Orbit passed in the separate
[earned presentation trial](../20261016-fireteam-earned-postgame-native/README.md).
Fresh host Current56 at 10:17:57.423323 UTC and guest Current56 at
10:18:00.385229 preceded each account's own Ready/Started gate. At 10:18:36,
[host Results](../20261016-fireteam-earned-postgame-native/earned-host-results.jpg)
showed earned 1 kill/0 precision/1 death and two own icons;
[guest Results](../20261016-fireteam-earned-postgame-native/earned-guest-results.jpg)
showed 2/0/1 and two own icons. Each peer's private reward icons remained empty.

The host held Triangle for eight seconds starting 10:19:00.667221. Both primary
streams withdrew Current at 10:19:08.486326/08.507294. The
[host Orbit](../20261016-fireteam-earned-postgame-native/earned-host-group-orbit.jpg)
and [guest Orbit](../20261016-fireteam-earned-postgame-native/earned-guest-group-orbit.jpg)
previews show the shared two-player roster and ships; the guest waits for its
leader. Normal cursor input changed both clients at 10:19:40–41 and main traffic
remained fresh. Both owned emulators and the trial server stopped at 10:20:33.

This continues the earned state from the [ordinary candidate13 gameplay
run](../20261016-fireteam-candidate13-native/README.md), which had real travel,
Ghost interaction, respawn, individual kills and the guest's actual boss kill,
then a host stall at Mission End. The diagnostic trial repeated no combat or
credit. These are separate runs, not an uninterrupted paired mission pass.
Two earlier continuation-staging stalls occurred before earned mission selection.
Stopped-client cache isolation preceded the successful attempt; it does not
establish cache corruption or a causal fix. Reverse travel and cooperative
checkpoint wiping remain unvalidated.

The [independent final database audit](independent-db-audit.json) passed all
59 tables, complete schema, integrity and foreign-key checks. Forty-nine tables
remain exact; ten tables contain only accounted authentication, session,
resource, preferences and delivery changes. Original runtime43 bytes, all
gameplay events/receipts, all 33 database awards/seven shared award receipts,
XP, quests, characters, history, equipment and currencies remain exact. The four
existing reward items retain their original identities, owners and counts.
Their ordinary delivery was already present in the earlier post-Tower backup,
before final Results; no Continue-specific delivery timing is inferred. The
final settled backup precedes teardown and preserves guest participation active1
exactly, so no departure-flag change is claimed.
