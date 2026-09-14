# Strike matchmaking

**Verified:** native search, a 60-second fill deadline, solo insertion, and
experimental two-player Devils' Lair insertion after native 2/3 matchmaking.
The September 14 live pair saw each other's named avatars in the Rocketyard,
with controller movement and firing, and stayed connected for several minutes.
Screenshots and a bounded verification record are in
`captures/rpcs3/20260914-strike-pair/`.
Cross-account offers still require `-experimental-strike-peers`; ordinary
launches offer self.

## Wire evidence

Hardware runs `20260727-105633` and `20260729-221514` both select level 8,
Normal **The Devils' Lair** (activity hash `4227723344`, activity type
`4110605575`). Both start activity handoff 60.562 seconds after the Director
selection with no other fireteam member. Extracts, timing summaries and exact
frame anchors are under
`captures/ps3/analysis/20260914-strike-matchmaking/`.

Main C2a/S2b is a protobuf exchange:

- Subtype 4 selects the activity. Request field 11 contains its hash and type.
  Response field 4 contains configuration: field 1.field 3 is the observed
  60-second search window. Other tuning values remain capture-backed.
- Subtype 2 publishes the client's peer record, name and setup state.
- Subtype 1 polls for a peer, roughly every five seconds. Retail can return the
  searching player's own record; that does not mean another player joined.
- Subtype 3 is the launch gate. Main C10 subsequently starts activity handoff.
- Request field 4 distinguishes activity/fireteam matchmaking (0) from public
  bubble discovery (1). Never mix those advertisements.

Search response field 3.field 2 varies between 100, 200, 300 and 400 in these
captures. Its exact meaning is unresolved. It is **not a decoded player count**.

## Server behavior and scope

`v2/internal/bap/matchmaking.go` owns a process-local, mutex-protected FIFO
queue. Each group reserves up to three distinct accounts with identical launch
options. The activity hash includes the selected difficulty variant. There is
no latency or geographical ranking. Repeated selections retain the original
deadline; cancellation, a new activity selection and disconnect release the
reservation. Launched hosts do not accept new reservations. A failed negotiation
falls back to self at the search deadline rather than retrying an old peer
indefinitely. Reservations do not fabricate joined membership or UI counts.

The server does not hold launch until that deadline: subtype 3 receives its
success response immediately, and C10 starts handoff without consulting the
queue timer. A native full-fireteam launch request can therefore proceed early.
Do not expire the queue when three slots are reserved; this would replace host
offers with self offers before P2P membership is necessarily established.
`TestStrikeFullGroupAllowsLaunchBeforeDeadline` covers the server response and
continued discovery with three reservations. Native 3/3 early departure has
not yet been verified in a live three-client trial.

Cross-account publication is gated separately from the queue. The two-emulator
trial verified direct UDP traffic and native 2/3 UI on both clients. The host
then sends `SARequestPeerReservation` (C0c, 45-byte body) during private activity
bootstrap. The admission adapter implements a generation-checked reserved-slot
membership delta, retains the following 171-byte C15 identity update, and maps
extra live membership revisions back to the appropriate bootstrap ack phases.
See `notes/strike-admission.md` for native addresses, tests and scope.
The guest now binds C03 to the host's reserved shared instance and receives
shared entity/sensor state for both private strike and public Rocketyard
streams. Live fixes also cover bit-packed cross-stream service references,
C11 full-scene refresh, cross-account identity lookup, and public profile caches
keyed by account as well as page type. See `notes/strike-admission.md` for the
native error predicates and `progress_logs/2026-09-14-strike-pair-live.md` for
the failed comparisons and passing trial.

The reusable peer queue is separate from world admission. The currently
implemented strike admission profile is level 8/Normal Devils' Lair. Other
strike selections fail explicitly instead of accidentally using the Tower
fallback. Additional strikes need their own activity/bootstrap definitions;
this is not a generic strike mission scripting implementation.

`strike.go` selects the correct private/public Rocketyard bootstrap, handles
role-2 peer confirmation, combined membership acknowledgements, delayed primary
sensor activation, and initial public-area authority updates. Its scene rows
come from hardware; combat progression and rewards are not replayed. The
startup adapter uses the live service token, identity and sequence handling.
Parallel activity streams are bound to their authenticated account, so one
player's story/strike selection cannot capture another player's stream.
Membership self identity and sensor character keys are projected from the live
C03 join. This is necessary for characters whose keys differ from the capture;
a cloned second account otherwise remained in fly-in. Both accounts have now
been verified entering separately, with pad movement and firing after insertion.

Metrics: `ad_astra_matchmaking_searches` and `ad_astra_matchmaking_groups` count
unexpired searches/reservations, not admitted fireteams. Activity metrics include
`devils-lair`. Queue state is not shared between independent server processes.

## Reproduction

Use an isolated eligible character save, the custom RPCS3 build and
`tools/rpcs3ctl.py`. From stable orbit, `tools/rpcs3_strike_setup.py` drives the
Director with screenshots/OCR checks. `--stop-before-launch` stages clients for
an overlapping search. Its output directory records each checkpoint. The lower
level timing-only equivalent is
`tools/input_examples/orbit_launch_devils_lair.d1script`.

The minimal two-item Tower test clone did not expose Earth activity nodes.
The saved Dark Within demo profile did. Treat that as a test-fixture limitation;
setting a character level alone is not a substitute for coherent eligibility
and inventory references.

Live validation details belong in
`progress_logs/2026-09-14-strike-matchmaking.md`.
Screenshots and bounded result summaries are under
`captures/rpcs3/analysis/20260914-strike-matchmaking/`.

Live-trial stability limit: after over three minutes in-world the guest RPCS3
frame and BAP traffic stalled, with concurrent RSX illegal-fragment-opcode
errors; the host continued. The cause remains unresolved. The recorded mutual
visibility/movement precedes that stall; see the evidence README and progress
log for the exact boundary.
