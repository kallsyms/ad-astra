# Strike matchmaking

**Verified default:** native search, 60-second timeout and solo Devils' Lair
insertion. **Experimental:** cross-account offers form a native 2/3 search group.
The last live trial stalled at the host's C0c reservation; the subsequent
static RE pass implements that response and identity/revision handling, but
has not verified guest insertion. Peer offers
therefore require `-experimental-strike-peers`; ordinary launches offer self.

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

Cross-account publication is gated separately from the queue. The two-emulator
trial verified direct UDP traffic and native 2/3 UI on both clients. The host
then sends `SARequestPeerReservation` (C0c, 45-byte body) during private activity
bootstrap. The static RE follow-up implements a generation-checked reserved-slot
membership delta, retains the following 171-byte C15 identity update, and maps
extra live membership revisions back to the appropriate bootstrap ack phases.
See `notes/strike-admission.md` for native addresses, tests and remaining scope.
Enabling peer offers remains an admission experiment, not supported joint play.
The default self response prevents unrelated players' simultaneous launches
from entering that stalled path.

Next work: correlate guest C03 with the host's reserved shared instance and
supply shared entity allocation and sensor ownership for both
private strike and public Rocketyard streams. The Tower's admission adapter is
useful reference code but its Tower scene/player snapshots cannot simply be
substituted into a strike.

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
