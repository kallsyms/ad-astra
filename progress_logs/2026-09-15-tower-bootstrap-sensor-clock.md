# Tower bootstrap sensor clock — 2026-09-15

Investigated the Baboon during the reward integration trial at `7487de0`.
The first comparison was against the successful state-audit Tower trace, then
against a fresh live build of pre-reward `3d463b0` using an independent copy of
the same initialized character database.

## Finding

Solo Tower still uses independent bootstrap fixture triggers: membership ACK
number 3 emits sensor sequence 100, while keepalive number 6 emits sequence
130. In the successful earlier trace, these arrived in that order. In the
failed reward trial, polling overtook the membership ACK: sequence 130 at
+13.990 seconds, then sequence 100 at +20.327. The client never published its
loaded current reference, and failed around +40 seconds despite continued
client polling and a responsive main stream.

An existing monotonic sensor-clock projection was hidden inside
`projectSoloTowerIdentity`, after the shared-Tower room check. Consequently it
never protected a standalone Tower. Moved that projection into the common
outbound selected-account response path, restricted to an identified Tower
activity stream and mapless sensor updates. It preserves the payload, epoch,
map-bearing rows and equal-sequence chunks. An older clock is copied and
advanced beyond the session's last clock; cached fixtures remain immutable.

## Tests

A new test loads the real Tower bootstrap fixtures through the complete
outbound response builder, without a shared room. Both normal and inverted
request ordering are covered. Removing only the new projection call makes the
slow-order test fail with sequence 100 instead of 131; restoring it passes.
Scope tests cover other activities, the main stream and ownership maps. The
existing shared-Tower regression remains covered. Full `go test ./...` and
staticcheck passed.

## Live comparison

Headless custom RPCS3 `/run/state-audit-bin/rpcs3` on a3950x, owned client
container `d1-tower-pair-1-20260913`, controlled through `tools/rpcs3ctl.py`.
No game or emulator source edits. ELF provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Isolated server and copied SQLite databases; the local RPCN and explicit
captured content manifest were used. Main, activity and STUN endpoints were
kept identical between builds. Screenshots ran at roughly 10–25 FPS.

The first pre-reward Tower launch succeeded. It omitted the early tiny
client-authoritative update, took a different ACK count and never emitted the
late sequence-100 row. Returning to orbit and launching Tower again reproduced
the problematic ordering: sequence 130 at +14.317 seconds, sequence 100 at
+19.638, no loaded current reference, failure at +40.333. The final screen was
Weasel (the earlier reward trial showed Baboon); this establishes the same
bootstrap failure before the reward changes without claiming identical final
error presentation.

The first candidate changed only the sensor clock. Its live stream delivered
130 at +14.138 seconds and correctly rewrote the late update to 131 at +20.525,
but still failed at +41.186. Thus the sensor clock alone is not sufficient to
explain or fix this failure. The envelope contexts also regress: keepalive
context 25 is followed by membership contexts 18 and 21, then sensor context
24. The existing story bootstrap normalizes both contexts and sensor clocks;
the next Tower candidate applies both monotonicity rules.

Added a full late-bootstrap envelope test, including entity allocation,
membership and global-state rows. Without the common projection it fails on
context 17 following 25. The revised candidate normalizes all Tower response
contexts, not just sensor-row contexts. It passed full Go tests, staticcheck
and the focused race suite. The first live launch succeeded via the alternate
bootstrap path (without the late sequence-100 fixture); a second orbit-to-Tower
launch is needed to exercise the original failure path.

The second launch also failed with normalized contexts (27/30/33) and sensor
clock 131. Neither normalization candidate fixes admission. Their code changes
were removed; the pre-existing shared-Tower guard was restored unchanged.

Record decoding then exposed payload state that the header-only experiments
never changed. Poll fixture 4's family-15 record `40aebf90:15:0` is a 41-bit
common-activity delta, prefix `41`, biased field-5 value 131, trailing zero.
ACK fixture 3 contains the same record with value 101, plus family-4 record
`8cc31436:4:0`. This agrees with the family-15 schema interpretation in
`notes/story-mission-survey.md`; the counter's full native meaning is still
unresolved. Reordering these packets rewinds actual sensor state, not merely
packet bookkeeping.

The third candidate gates the final polling fixture on acknowledgement of the
live full membership revision. In this bootstrap that is revision 5. This ACK
can be the client's second or third ACK; its ordinal is not a protocol phase.
A pending poll is emitted after the ACK's sensor snapshot in the same response
batch. Earlier polling snapshots are suppressed if a fast client has already
acknowledged the final membership. Duplicate, stale, future and malformed ACKs
cannot replay the final snapshot. Both polling orders and ACK ordinals have
capture-fixture tests that verify sensor and envelope ordering without changing
opaque record bodies.

The gated-payload candidate also failed: sequences 100 and 130 were now emitted
in captured order at +19.825, but the client failed at +40.516. Removed this
candidate and its tests too. Ordering was a misleading correlation, not a
sufficient explanation of admission failure.

## Transport liveness finding

Comparing the final client frame with the last server activity reply gives:

| Trial | Silence before failure |
| --- | ---: |
| Original reward trial | 20.732 s |
| Pre-reward retry | 20.695 s |
| Sensor-header-only candidate | 20.661 s |
| Both-header candidate retry | 20.744 s |
| Payload-order candidate | 20.690 s |

Main-stream heartbeats continued, and the client continued activity polling.
`handleSelectedAccount` suppressed polls beyond the six initial captured polls.
Its existing empty sensor liveness response was conditional on `towerRoom()`
being non-nil. Thus shared Towers had bootstrap liveness, standalone Towers did
not. `handleTowerBubble` answered polls only after `active` became true, leaving
this exact gap while world content was loading.

The successful slow cold launch accidentally received an extra membership
reply near +29 s because an optional identity message changed the fixture
ordinal. It finished loading near +45 s, with neither silent interval exceeding
20 s. The warm path completed membership near +20 s, then timed out before the
same slow content load could finish. This explains why timing and ordinals
correlated with failure without any packet renumbering being sufficient.

The new candidate removes only the shared-room condition from this existing
Tower liveness branch. It retains activity-role and identified-Tower checks and
uses the same empty sensor response with advancing session context/clock.
The new test invokes the real request handler without a server/shared room or
loaded current reference and checks four consecutive late polls. Restoring the
old condition makes it fail immediately: `bootstrap poll was left unanswered`.
Scope tests ensure no Tower response is sent for a main or unknown activity
stream. No client state, timeout, scene payload or mission behavior is changed.

## Final liveness candidate: live results

The minimal shared-room guard removal loaded the Tower on the formerly failing
warm bootstrap path. The client included the optional tiny identity update,
received the late sequence-100 fixture after sequence 130, then continued to
receive empty liveness responses every approximately two seconds. It published
current reference 24 at +46.801 s and remained in-world for several minutes.
This is beyond the old approximately +41 s failure. No fixture reordering or
clock normalization from the earlier experiments remains in the implementation.

The existing two-second Plaza-to-Hangar input did not carry the character far
enough at 8–10 FPS: it moved from y=14.905 to y=18.015 and requested Hangar,
but had not crossed to its current reference. This was a route timing failure,
not a disconnect. An ignored copy of the same route uses six seconds forward
outbound and eight seconds on return for this slower host. It reached Hangar
and reported load completion with the original server scene handling.

Validation of the final code: full `go test ./...`, `staticcheck ./...`, and
focused race tests covering bootstrap liveness and Tower bubble handling all
passed. The regression test fails with only the original room guard restored.

The Hangar dwell completed with Amanda Holliday and her label visible. The
route's old OCR crop missed part of the label at this resolution/pose, so its
strict automated NPC assertion stopped; the screenshot was reviewed directly.
Continued the return leg with the standard memory/pad tools. The relocation
helper wrote the Rahool inspection pose but its immediate readback rejected
transient disagreement between player entity references during the load.
Stopped further writes. The next screenshot showed the intended pose, Rahool
and his label; the client reported Plaza state 2 and continued activity traffic.
These automation limitations are retained in ignored run evidence and are not
reported as a completely unattended route-script pass.

Final round-trip protocol validation passed every check: Hangar dwell 127.245 s,
Plaza dwell 63.169 s, authority replies, fresh epochs, both destination snapshots,
sensor reacquisition, and no leave during the round trip. Sanitized result:
`captures/rpcs3/analysis/20260915-tower-bootstrap-roundtrip.json`.

Returned to orbit normally and launched Tower again on the same fixed server.
It followed the formerly failing warm path again and published current reference
24 at +47.781 s. This independently repeats the bootstrap fix in the same process
without rebooting RPCS3, clearing caches, or modifying character state.

The repeated launch remained in Plaza for a further 65.31 s with fresh traffic
and no disconnect. Sanitized comparison timelines (including failed candidates,
pre-reward reproduction and both successful final loads):
`captures/rpcs3/analysis/20260915-tower-bootstrap-liveness.json`.
Raw local traces, screenshots, candidate binaries and test logs remain ignored
under `.d1/runlogs/tower-baboon-20260915/`; remote test state remains isolated
under `/home/nickgregory/d1-tower-check-20260915`.

Cleanup: stopped only the tracked test RPCS3 process (237902), stopped the owned
server container and the RPCN container that was originally off, restored the
client config from its pre-test backup and byte-compared it successfully, and
stopped the local trace sync. Unrelated concurrent research edits were left
untouched and excluded from this commit.
