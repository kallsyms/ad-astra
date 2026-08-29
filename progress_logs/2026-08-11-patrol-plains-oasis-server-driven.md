# Server-Driven `patrol_plains_com01` / `oasis` Load Attempt

Date: 2026-08-11

## Goal And Constraints

Blind-fire the release activity `patrol_plains_com01` with the intended slice
set `oasis`, accepting any error-free UI or world rendering as success. The
destination selection had to be server-driven. The EBOOT used for the final
control contains only local SignOn compatibility and the raw content-manifest
signature bypass; it contains no activity-key, slice-set, or resource-selection
patch. Its provenance is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.rawmanifest-20260811.patches.json`.

## Static Destination Evidence

- `FNV1("patrol_plains_com01") = 0x07c2bdb2`.
- `FNV1("oasis") = 0x299009a8`.
- Extracted root resource `0x80d00008` begins with activity key
  `0x07c2bdb2` and points to scenario resource `0x80d00042`.
- The scenario contains the `oasis` record near offset `0x700`; its
  activity-local slice index is `46` (`0x2e`) at offset `0x73c`.
- The raw manifest was augmented only to register the installed `0280_4` and
  `0280_5` package revisions. This made the package rows discoverable; it did
  not select the activity or slice.

The local extracted resources and manifest are under
`.d1/runlogs/patrol-plains-oasis-20260811/`. They remain ignored working
evidence rather than durable capture artifacts.

## Server Implementation

v2 now accepts `-activity-key <uint32>`. During the experimental Venus
peer-reservation sequence, it scans outbound selected-account membership
bitstreams and replaces every occurrence of the captured Ishtar activity key
`0x0385bdb2` with the requested key. The rewrite is bit-aligned rather than a
five-byte byte-window substitution because the same 32-bit key appears both at
bit offset 1 and on byte boundaries in the replay families. Unit tests cover
both alignments, nonmatching data, and non-membership rows.

This is a final outbound projection and therefore applies to both ordinary and
direct selected-account sends after the live peer/token rewrites. A value
larger than 32 bits is rejected at startup. With no `-activity-key`, existing
behavior is unchanged.

## Runs

### `server-driven-03`

This was the first live attempt with `-activity-key 0x07c2bdb2`. The client
advanced through launch, and the user observed an unidentified render for a
short period before the session failed. Trace review later confirmed that the
target key had reached late selected-account membership rows. The run was
useful as the first positive but did not preserve a reliable view of the short
world interval.

### `server-driven-04`

This run polled PINE screenshots repeatedly during launch and appeared frozen
in the flight tunnel. RPCS3 remained alive at high CPU, but the protocol flow
reordered and stopped at world kind-`0x06` ordinal 16, before the later
peer-prep/membership phase where the activity key is emitted. The target key
therefore never appeared. This is a timing-disturbed automation result, not a
negative verdict on the server projection. The runtime sample and screenshots
remain under the run directory.

### `server-driven-05`

The clean control avoided PINE screenshot polling during the launch and used
an external macOS screen recording. The server emitted the requested activity
key five times in selected-account membership rows:

- connection 1, context 48;
- connection 1, context 51;
- connection 2, context 25; and
- connection 2, context 28 twice.

The packed bit-offset-1 window is `83e15ed940`, which decodes to
`0x07c2bdb2` beginning at bit 1. Relevant trace lines are connection 1 lines
170 and 178 and connection 2 lines 162, 167, and 172 under
`.d1/runlogs/patrol-plains-oasis-20260811/server-driven-05/traces/`.

The client then rendered a first-person gameplay world for roughly 15-18
seconds. Radar, reticle, ammo (`30/196`), ability, and super HUD elements were
visible. World shaders were severely overexposed and horizontally smeared, so
the geography could not be identified visually. The screen then went black and
the client returned `baboon`, matching the still-incomplete encrypted
`bdConnection` replication stream already known from the Ishtar load.

The durable positive screenshot is
`captures/rpcs3/venus/20260811-patrol-plains-com01-server-driven-world-hud.png`
(SHA-256
`9019465bc16366c5dcb36651cfdf42326695a997973f5817d9aaec9e7b640ba0`).
The ignored source recording is
`.d1/runlogs/patrol-plains-oasis-20260811/server-driven-05/launch-screen.mov`
(SHA-256
`a488fabe35643952e0fac85f067fff27ad5823e74d0e13b0798b49adaa80a73f`).

RPCS3 also opened the target Venus activity packages
`ps3_venus_activities_activity_03f5_{0,1,2,3}.pkg` and related
`ps3_arch_fallen_com01_0753`, `ps3_arch_vex_com01_0767`, and
`ps3_race_set_all_com01_0771/0773` packages while constructing the world.

## Result And Remaining Boundary

This is a positive server-driven arbitrary-activity result: the requested
`patrol_plains_com01` key was on the wire and the client rendered a gameplay
world without an activity-selection client patch. It is not yet independent
proof that the selected slice was `oasis`. Static package data connects the
activity root to scenario `0x80d00042` and identifies `oasis` as local slice
index 46, but no live server-side slice-selector field has been isolated or
projected. Exact arbitrary `activity + slice_set` control therefore remains
one step short: activity is directly controllable; slice choice is still
inferred from the target activity's package graph/default behavior.

The session lifetime remains bounded by the same missing peer sequence-3
56-byte plaintext and later encrypted replication stream documented for the
Ishtar load. Repeated PINE screenshots should also be avoided during this
timing-sensitive launch until their perturbation is understood; record
externally and extract frames afterward.

Verification after implementation: `go test ./...` passed.

## 2026-08-18 Addendum: Named Descriptor, Mars Carrier, And Terminal-State Probe

Work resumed from the server-driven activity result to replace the earlier
activity-key-only projection with an explicit named activity descriptor and an
Oasis-shaped activity-state carrier. The target remains:

- activity identifier `patrol_plains_com01`;
- activity FNV1 `0x07c2bdb2`;
- slice-set identifier `oasis`;
- slice-set FNV1 `0x299009a8`;
- activity-local slice/insertion index `46`;
- spawn-set hash `0x198b9b1f`.

The experimental builders in
`internal/bap/activity_authority_rewrite.go` and
`v2/internal/bap/selected_account_rewrite.go` now emit the raw three-bit named
descriptor control value `2`, short descriptor index `92`, the full
`patrol_plains_com01` name and hash, active index `92`, and the Oasis geometry
state (29 bubbles, insertion 46, spawn hash, and slice hash). The v2 selected
account rewrite also projects the complete known target-variable map instead
of only changing the activity key. Focused tests passed with:

```text
go test ./internal/bap ./v2/internal/bap
```

The local binaries used for this series are
`.d1/bin/d1-server-oasis-activity-v41` and
`.d1/bin/d1-v2-server-oasis-v26`. They are ignored working artifacts, not
durable binaries.

### Runs 151 And 152

Run directories:

- `.d1/runlogs/patrol-plains-oasis-named-descriptor-clean-v26-v41-20260818-151/`
- `.d1/runlogs/patrol-plains-oasis-mars-state-keys-probe-v26-v41-20260818-152/`

Both runs used Exclusion Zone as the sacrificial launch trigger and reached
ship/loading presentation before the client deliberately sent terminal
activity message `0x0e` roughly ten seconds later. Run 151 carried the full
named target descriptor and Oasis state. Run 152 additionally retained the
Mars-shaped carrier and rewrote 26 candidate state keys. The identical
terminal behavior rules out the earlier theory that the failure was merely an
insufficiently broad activity-state key substitution.

### Client State-Machine Finding

Static analysis of the 1.24 client isolated the teardown decision in the
activity-slot state machine at `0x0033a808`. The continuation at
`0x0036d084` sees slot state `0x20` and takes the terminal teardown path.

The relevant state-machine sequence is:

```text
0x0033a934  read activity-manager mode at manager + 0x8468
0x0033a968  modes 8 and 10 unconditionally set slot + 0x4e0 to 0x20
0x0033a99c  modes 4 through 9 enter the conditional identity path
0x0033aa24  compare the manager-record identity with slot + 0x51c
0x0033aa34  a nonzero comparison result skips the terminal branch
0x0033aa38  selected object present with selected + 0x128 bit 3 skips it
0x0033aa50  otherwise set slot state to 0x20
```

Live PINE sampling caught manager mode `6`, ruling out the unconditional
mode-8/mode-10 branch. The remaining boundary is therefore the conditional
identity/authority test: either the compared 36-byte identities are equal and
the selected object cannot be resolved, or it resolves without authority bit
`0x8` at that instant.

The manager global at `0x01abca14` pointed to `0x30650150` in the sampled run.
The current-half getter at `0x00349634` selects from the manager's double
buffer; representative derived bases were `0x30650160`, `0x30659260`,
`0x30662368`, `0x3066b468`, `0x30674570`, and `0x3067d670`. Post-failure
sampling found manager mode `6` and zero authority flags at manager `+0x128`,
but this does not prove that the manager itself is the object resolved from the
slot's `+0x550` handle.

### Exact Terminal-State Probe

`tools/rpcs3_rsp_probe.py` now has an `activity-slot-terminal-v124` probe with
breakpoints covering `0x0033a934` through `0x0033aa50`. On a tracked stop it
dumps the activity slot state, descriptor, 36-byte identity, selected-object
handle, manager mode, selected pointer, flags, and index. The primary stop for
the next run is `0x0033aa24`, immediately before the identity comparison.

Run directory:

`.d1/runlogs/patrol-plains-oasis-slot-terminal-gdb-v26-v41-20260818-154/`

This run also established two automation constraints:

1. RPCS3's GDB endpoint needs a clean emulator process for each attach in this
   workflow; after a timed-out stop/detach it commonly accepts TCP but does not
   answer `qSupported` on a second session.
2. The Director's green `LAUNCH` control requires a sustained Cross hold in
   this setup. Short `0.30`-second presses did not emit main-BAP `0x2a`; a
   `1.5`-second hold did. The successful launch emitted `0x2a` at
   `12:46:25`, connected activity BAP by `12:46:28`, and received the first
   rewritten state carriers at `12:46:29`.

The deterministic UI flow should be used instead of manual cursor steering:
`tools/input_examples/from_charselect_titan_launch_venus_ishtar_nogate.yml`.
The selected Venus node is only a sacrificial trigger because the v2 main
server runs with `-activity-launch-override mars-exclusion`; the activity
server then projects `patrol_plains_com01` / Oasis state.

The next live probe must attach about one second after the held Launch
completes, not tens of seconds later. The exact unresolved question is whether
`0x0033aa24` sees a null selected pointer, a selected object missing flag
`0x8`, or an unexpected equality result for the two identities.

## 2026-08-18 Addendum: Deterministic Run 156/157 And Activity-Listener Classification

The resumed loop now uses only deterministic RPCS3 input scripts/flows. The
reusable split route is:

- `tools/input_examples/title_to_charselect_headless.d1script`;
- `tools/input_examples/from_charselect_titan_orbit_venus_nogate.yml`;
- `tools/input_examples/orbit_dismiss_popup_headless.d1script` when the
  one-time Crucible modal appears;
- `tools/input_examples/orbit_open_venus_ishtar_card_nogate.yml`; and
- `tools/input_examples/ishtar_card_launch_probe.d1script` for the calibrated
  final Launch hold.

This keeps all UI navigation outside the debugger window. A one-shot software
breakpoint attempt at `0x0033aa24` in run 156 still exposed a custom-RPCS3 GDB
run-control defect: attaching paused the emulator, `vCont;c` did not actually
resume it, and the scripted Launch was therefore delivered while emulation was
stopped. That attempt is invalid protocol evidence. The probe dumper was
extended to include the manager-record identity at `r29+0x30`, its stack copy
at `r1+0x70`, and the slot identity at `r31+0x3c` when a future working stop is
available.

The no-debugger run 156 did launch correctly and opened activity TCP, but it
failed with `lime`. Its activity log revealed a server orchestration mistake:
the split v1 activity process listened on `127.0.0.1:30001` but was not passed
`-bap-replay-activity-endpoint 127.0.0.1:30001`. It therefore classified its
only listener as an ordinary replay connection, ignored
`-bap-replay-activity-connection 20`, selected captured connection 1 by port,
and used selected-account probe mode `minimal` instead of the requested
activity mode `defer`.

Run 157 corrected that argument. The acceptance log now proves the intended
configuration:

```text
activity_replay=true
selected_connection_index=20
selected_connection_policy=activity-connection-index
selected_account_probe_mode=defer
```

The server then projected `patrol_plains_com01` and slice hash `0x299009a8`
twice in the initial authority exchange. The client advanced through the
native Mars connection-20 poll sequence but deliberately sent terminal
selected-account kind `0x0e` at about +10.6 seconds and rendered `urchin`
(`You do not have access to this activity`). Correct activity-listener
classification therefore changes the failure from transport/network `lime`
to a specific access/admission rejection, but is not itself Oasis success.

Run evidence is under:

- `.d1/runlogs/patrol-plains-oasis-slot-terminal-trace-v26-v41-20260818-156/`;
- `.d1/runlogs/patrol-plains-oasis-activity-classified-v26-v41-20260818-157/`.

RPCN also moved from protocol 30 to 31 during this work. The ignored custom
RPCS3 source was updated and rebuilt; the reproducible tracked change is
`patches/rpcs3/d1-rpcn-protocol-31.patch`.

## 2026-08-18 Addendum: Deterministic Carrier Replay And Run 155

After the user reminded the session to use the repository's deterministic
input tooling, the live loop was moved entirely onto `tools/rpcs3ctl.py`
scripts/flows. The earlier 18-second warm-cache shortcut was too short for a
cold headless run: character-state rows arrived roughly ten seconds after the
Tower flow had already begun. The maintained 60-second orbit wait eliminated
that race.

Two reusable probe paths were added:

- `tools/input_examples/from_charselect_titan_launch_venus_ishtar_probe_nogate.yml`
  is the known-good Venus/Ishtar carrier without the 65-second review tail. It
  keeps the server-side Venus projection, calibrated edge-relative cursor
  path, and a 1.5-second final Cross hold.
- `tools/input_examples/orbit_launch_tower_headless_probe.d1script` and
  `tools/input_examples/title_titan_tower_headless_probe.d1script` preserve the
  reliable long-vector Tower path as negative controls. They replaced the old
  short orbit movement that left the cursor near the ship instead of over Set
  Destination.

The Tower control reliably emitted main-BAP launch traffic, but it was not an
equivalent carrier. The server logged `carrier=tower target=mars-exclusion`,
then the client emitted a multi-stage `0x2a` sequence and never connected to
activity TCP. This held across the long-lived run 154 and a fresh run 155 DB
and server pair. The two earlier successful run-154 launches instead used the
Venus/Ishtar family: one `0x2a`, then kind `0x10`, activity TCP, and the Mars
capture's activity-state exchange. Do not use Tower as the trigger for the
current Oasis probe.

Fresh run directory:

`.d1/runlogs/patrol-plains-oasis-slot-terminal-gdb-v26-v41-20260818-155/`

The Venus probe flow completed with status `ok` and opened activity TCP at
`13:52:09`. The decrypted server trace explicitly logged
`projected activity authority` with target `patrol-plains-oasis`, identifier
`patrol_plains_com01`, and slice hash `0x299009a8`. This confirms the full
named descriptor and Oasis geometry reached the activity wire; it is still
not a render success.

The first exact GDB handoff armed `0x0033aa24` when the first activity socket
was accepted. That socket stopped at the replay's deliberately deferred
pre-`0x30` short kind-`0x15` branch, and the breakpoint did not execute during
the 45-second wait. A second deterministic run left GDB detached and waited for
two new `bap client connected` events. Its first activity session advanced
farther, through context 14, but disconnected after about eleven seconds; no
automatic second connection appeared within the 70-second window. Therefore
the exact live selected pointer/flag remains unresolved. The next probe should
arm the complete `activity-slot-terminal-v124` breakpoint set on the activity
session that actually carries the terminal state, rather than assuming the
first accepted socket or a fixed post-Launch delay is that session.

## 2026-08-18 Addendum: Connection-10 Mutation Boundary And Main-Carrier Experiments

All runs in this addendum used the deterministic title, character-select,
orbit, and Venus/Ishtar launch scripts through `tools/rpcs3ctl.py`. The known
roster state was restored with roster level 10 after a fresh level-2 DB changed
the Director layout and caused the same cursor script to open the Taken King
offer instead of Venus. No activity-selection ELF patch was used.

The Mars capture's locally authoritative connection 10 is a viable baseline.
Run 163, with no authority projection, survived the old ten-second boundary,
entered the normal ship-flight sequence, opened a second activity connection,
and eventually exhausted the finite replay with `baboon`. This distinguishes
capture exhaustion from the immediate `urchin`, `lime`, or `weasel` failures
caused by incoherent projected state.

Runs 158-170 isolated a sharp pre-membership mutation boundary in the
connection-10 selected-account/global-activity exchange:

- keeping the first four global-state rows native and replacing the complete
  target on row 5 was accepted and reached sustained ship flight, but it was
  too late to redirect the visible package/content selection;
- changing the scenario alone, or the resolved descriptor plus scenario,
  before that boundary produced the terminal kind-`0x0e` path;
- replacing the complete target on row 4 failed earlier; and
- a staged row-4 descriptor/scenario followed by a row-5 full projection also
  failed before the row-5 transition.

The implementation variants used for those controls are
`patrol-plains-oasis-scenario-only`,
`patrol-plains-oasis-descriptor-scenario`,
`patrol-plains-oasis-switch-row-4`,
`patrol-plains-oasis-staged-row-4`, and
`patrol-plains-oasis-late-switch`. The result is that activity-authority state
cannot safely choose arbitrary content before membership/admission validation;
after validation, it can carry the target state but no longer changes which
package family the client has already selected.

The next experiments moved the redirect upstream to main BAP. The ordinary
Venus launch request selects raw IDs `0xcbfc95d50c` and `0xf4b3a6a406`.
`cosmodrome-patrol-venus-carrier` makes that request a sacrificial trigger for
the captured locally hosted Cosmodrome patrol flow. A direct whole-family
substitution in run 172 logged the intended Venus-to-Cosmodrome override but
the client closed the activity socket immediately after kind `0x03` and
rendered `porpoise`. The Venus client emits an extra generated `0x02bd` request
that the native Cosmodrome choreography does not, so the two families are not
interchangeable wholesale.

Run 173 kept the Venus carrier active for the early post-Director phase and
switched only the later activity-preparation fixtures to Cosmodrome. This
advanced the activity session through kinds
`03 11 25 15 25 15 30 25 0e`, materially farther than the direct substitution,
but main BAP still closed and the client rendered `porpoise`. The run also did
not emit the expected Venus post-Director resource rows before the Cosmodrome
preparation rows, which is now the first server-state bug to resolve.

Representative local run evidence:

- `.d1/runlogs/patrol-plains-oasis-deltas-late-switch-v26-v42-20260818-165/`;
- `.d1/runlogs/patrol-plains-oasis-deltas-scenario-v26-v43-20260818-166/`;
- `.d1/runlogs/patrol-plains-oasis-deltas-descriptor-scenario-v26-v44-20260818-167/`;
- `.d1/runlogs/patrol-plains-oasis-switch-row4-v26-v45-20260818-169/`;
- `.d1/runlogs/patrol-plains-oasis-staged-row4-v26-v46-20260818-170/`;
- `.d1/runlogs/patrol-plains-oasis-cosmo-venus-carrier-known-profile-v27-v46-20260818-172/`;
- `.d1/runlogs/patrol-plains-oasis-staged-main-carrier-baseline-v28-v46-20260818-173/`.

The current model is a two-phase redirect: preserve the source launch
choreography while projecting only the destination-bearing fields in the
correct main-BAP resource shape, then provide coherent target authority state
after the activity membership boundary. The next analysis should compare the
Venus and Cosmodrome post-Director/activity-preparation child payloads field by
field, rather than replaying either complete capture family.

## 2026-08-18 Addendum: Admission Fixture, Level 17, And Runs 174-181

All valid runs in this addendum used deterministic RPCS3 input through
`tools/rpcs3ctl.py`; no manual cursor timing was used. The reusable sequence
was:

- `tools/input_examples/title_to_charselect_headless.d1script`;
- `tools/input_examples/from_charselect_titan_orbit_fast.d1script`; and
- `tools/input_examples/orbit_launch_venus_ishtar_probe.d1script`.

Run 173's absent Venus post-Director rows were not a generic scheduler bug.
That run took the deliberately reconstructed no-peer carrier branch, which
does not publish the same peerful Venus resource sequence. Runs 174 and 175
then tested full and staged portable Oasis authority against the integrated v2
activity server. Both reached the activity session but rendered `urchin` and
never opened world UDP. This made client-side admission state the next
controlled variable.

The active retail Activity-node short ID for `patrol_plains_com01` is 92. Its
node uses initializer `0x80a585b8`, has `node+0x28 = 0`, `node+0x38 = 92`, and
`node+0x48 = 17`. The `+0x48` value is strong differential evidence for a
level/admission threshold, but the exact evaluator has not been recovered.
Earlier notes that attributed the evaluator to `0x00c38970`, `0x00c36d4c`,
`0x00c39ecc`, `0x00c34478`, `0x00c3467c`, or `0x00c50910` were wrong: those
addresses are CRI movie/audio middleware in the real EBOOT. The live derived
array observed at `0x600a1b98 + 0x4004` is real, but it must not be tied to
that invalid static call chain.

The v2 server gained `-character-inventory-fixture`, independent of the
destination profile. Supported aliases include `tower`, `moon`, `venus`,
`mars`, `reef`, and `reef-preunlock`. This made it possible to pair the closest
coherent shipped progression snapshot (the 2026-07-31 Reef selected-character
inventory) with `-roster-level-override 17`. The capture progression sequence
for the same Titan is level 2 at Tower, 6 at Moon, 10 at Venus, 11 at Mars,
and 16 at Reef; no complete hardware level-17 snapshot is available.

Run 176 was invalid before BAP because `EBOOT.BIN` had unintentionally been
left as the raw-manifest signature-bypass variant and the ordinary signed
manifest pairing rendered `nightingale`. Restoring
`EBOOT.1.24.signon8443.signedmanifest.elf` (SHA-256
`81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`)
restored login. Run 177 proved that sending only the Reef fixture was not
enough: without persisting the Venus destination profile before login, the UI
still rendered level 2 and locally rejected the Ishtar card as too high-level.

Run 178 persisted `last_destination=venus` before login, used roster level 17
plus the Reef fixture, and projected staged Oasis authority. Character select
and orbit both rendered Titan level 17/light 42. The same deterministic launch
was accepted, entered ship flight, and changed the terminal result from
`urchin` to `lime`. Run 179 repeated with full Oasis authority. It also passed
the local activity gate and reached the later loading state, but the activity
client sent selected-account kind `0x0e` (peer leave), reset the activity TCP
session, and never opened the world socket. Staged versus full projection is
therefore not the remaining distinction.

The important protocol boundary is now explicit. The known-good locally
hosted Mars baseline emits selected-account kind `0x24` membership
acknowledgements and continues into a second activity connection. The Oasis
attempts instead emit kind `0x0e`. Level 17 plus the Reef snapshot crosses the
access/admission rejection boundary, but it does not make the source
launch/package identity coherent with the projected Oasis authority identity.

Runs 180 and 181 retested that boundary with a split legacy Mars capture
activity listener and the current v2 main server. These runs needed the
already tracked manifest-signature bypass because they served the augmented
raw content manifest; the provenance record is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.rawmanifest-20260811.patches.json`
and its output SHA-256 is
`0fc5445e090c0ff5f82b69b1dd5ea4da3448e3072e79482ea032709b60bb95fc`.
No activity-selection ELF patch was used.

- Run 180 used captured Mars activity connection 20. It projected Oasis,
  published the coordinated activity-prep marker, advanced through the native
  pre-`0x30` polls, then sent kind `0x0e` and rendered `lime`.
- Run 181 used captured connection 10, the exact family whose unmodified run
  163 reached kind `0x24`, ship flight, and a second activity connection. Full
  early Oasis projection still changed it to kind `0x0e` and `lime` before
  membership.

Durable local evidence for the last two runs is under:

- `.d1/runlogs/patrol-plains-oasis-mars-hosted-reef17-v30-v46-20260818-180/`;
- `.d1/runlogs/patrol-plains-oasis-mars-conn10-reef17-v30-v46-20260818-181/`.

The next implementation question is not another level bypass. It is which
main-BAP service-6/post-Director/activity-prep fields establish the package,
scenario, bubble, and slice identity before membership. The current setup
routes the sacrificial Venus request through the captured Mars family while
early activity authority says `patrol_plains_com01`/`0x299009a8`; that
cross-family disagreement is the best-supported cause of the `0x0e` cleanup.

## 2026-08-18 Addendum: Membership Continuation And Cosmodrome Prep Runs 182-195

All valid UI runs in this addendum used the deterministic RPCS3 control
surface. The repeated route was
`tools/input_examples/title_to_charselect_headless.d1script`,
`tools/input_examples/from_charselect_titan_orbit_fast.d1script`, and
`tools/input_examples/orbit_launch_venus_ishtar_probe.d1script`. No manual
cursor timing and no activity-selection EBOOT patch were used. The installed
client remained the raw-content-manifest signature-bypass build recorded by
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.rawmanifest-20260811.patches.json`.

Runs 182-189 concentrated on the Mars connection-10 selected-account
continuation. Runs 182 and 187 did not open a usable activity session and are
not protocol evidence. The valid runs preserved the characteristic live
sequence through `03 11 25 15 25 15 0f 0f 0f 0f 25 0e 15` but still returned
`lime`; representative screenshots are the run-183 and run-188
`post-launch.png` files. The replay now handles the hardware continuation in
which a ready `0x25` skips response-less `0x24` and optional response-less
`0x13` requests before reaching the response-bearing `0x15`. Requiring the
`0x13` was incorrect: only the `0x24` membership acknowledgement is invariant
in the captured continuation. This repaired a replay mismatch, but did not
make the early full Oasis authority projection acceptable.

The next runs moved the main carrier from Mars preparation to the native
Cosmodrome patrol preparation family while retaining Venus/Ishtar as the
sacrificial Director trigger. A valid run requires persisting
`last_destination=venus` before the client boots so the deterministic Ishtar
route and level-17 admission state are present. Runs 190 and 191 did that;
run 192 omitted the pre-seed, rendered level 2, and is invalid destination
evidence.

Run 190 replayed the captured Cosmodrome prep rows unchanged. Run 191 rewrote
both copies of the captured Deltas Activity-node short ID from `90` to the
retail `patrol_plains_com01` short ID `92`: the compact `e274e8af` three-byte
row at bit 2 and broad `eb4b8439` 71-byte row at bit 7. Both runs advanced into
the activity session but main BAP immediately received client `0x00ab` with
literal `NO CONNECTION`; both rendered `porpoise`. Correcting the short ID is
necessary for target coherence but is not sufficient.

Run 193 added a cross-process setup sidecar. The legacy activity listener now
publishes the live selected-account kind-`0x03` setup payload beside its ready
marker; v2 validates that payload and projects its service token, nine-byte D1
connection handle, and live clocks into the Cosmodrome prep resources. This
changed the captured setup handle `57da9836cb2c983fb0` to the live handle
`70282101b6297ac030` in that run while retaining the node-92 rewrite. The
client still immediately reported `NO CONNECTION` and rendered `porpoise`, so
a stale setup identity is not the sole cause.

Runs 194 and 195 tested the remaining scheduling hypothesis. The ready marker
is now published at the compact pre-`0x30` kind-`0x15`, not at the later poll,
and v2 sends the first compact/broad prep pair together followed by the setup
and closing account rows with independently controllable gaps. Run 194 proved
the semantic gate but also showed that the activity replayer released the
complete six-row compact-`0x15` response burst earlier than retail.

Run 195 enabled activity-capture pacing, a 250 ms post-gate delay, and 100 ms
prep-row gaps. Its live chronology closely matches the native Cosmodrome
capture:

- live compact `0x15` at `1787109286.912`, first `01/02` responses at `.916`,
  prep contexts 56/57 at `1787109287.168/.169`, context 58 at `.275`, delayed
  activity `0b/01/02` at `.335`, and context 59 at `.387`;
- native compact `0x15` at `1785478404.762`, first `01/02` at `.827`, prep
  contexts 56/57 at `1785478405.035`, context 58 at `.127`, delayed activity
  `0b/01/02` at `.234`, and context 59 at `.236`.

Despite that match, the live client sent `0x00ab NO CONNECTION` at `.410` and
rendered `porpoise`; native continued normally. Simple activity/main ordering,
the response pacing, node short ID, live service token, live D1 setup handle,
and timestamp projection are therefore ruled out as individual explanations.
The remaining target-specific semantics are inside the prep rows themselves
or an earlier package/activity descriptor consumed by the same validator. In
particular, the broad context-57 prep row still carries the captured
Cosmodrome value `root.0.6.3 = 4`; corresponding known destination values are
Venus `11` and Mars Exclusion `15`, but its meaning and the correct Oasis value
are not yet proven. Do not blindly substitute slice index `46` without first
correlating this field across more native activities.

Representative local evidence:

- `.d1/runlogs/patrol-plains-oasis-mars-conn10-reef17-v30-v50-optional13-clean-20260818-189/`;
- `.d1/runlogs/patrol-plains-oasis-venus-cosmo-prep92-reef17-v32-v50-clean-20260818-191/`;
- `.d1/runlogs/patrol-plains-oasis-venus-cosmo-prep92-liveid-reef17-v33-v51-clean-20260818-193/`;
- `.d1/runlogs/patrol-plains-oasis-venus-cosmo-prep-gated-liveid-reef17-v34-v52-clean-20260818-194/`;
- `.d1/runlogs/patrol-plains-oasis-venus-cosmo-prep-nativepaced-liveid-reef17-v34-v52-clean-20260818-195/`.

## 2026-08-18 Addendum: Activity-Root Ordinal And Run 196

Schema decoding of the native broad `0xeb4b8439` activity-preparation row
identified `root.0.6` as a six-field record. Its first field is the biased
Activity-node short ID and field 3 is a biased 32-bit package-local activity
root ordinal. The cross-capture values are:

| Activity context | Active node | `root.0.6.3` |
| --- | ---: | ---: |
| Tower | 1 | 0 |
| Moon | 171 | 7 |
| Cosmodrome Deltas patrol | 90 | 4 |
| Venus Ishtar | 184 | 11 |
| Mars Exclusion Zone | 193 | 15 |

This corrects the preceding addendum's weaker destination-enum hypothesis.
The value tracks the low package-local ordinal of the selected activity root,
not the slice index. The residual Plains package root is `0x80d00008`, so the
narrow target value is 8; the Oasis slice index 46 does not belong in this
field. The remaining nested `root.0.6.5.0.0` value is `0x29400300` in native
Cosmodrome, Venus, and Mars rows and therefore is not a per-destination root
selector.

v2 now projects both copies of the Deltas node `90` to Plains node `92` and,
only in the exact 71-byte broad prep row, rewrites the biased root ordinal
`4` to `8`. The projector requires the expected token, selected-character
key, row size, source node, and source ordinal; unrelated rows remain
unchanged. Focused tests cover the compact and broad projections plus a
byte-identical Venus control.

Run 196 tested that change with the same live setup identity, semantic gate,
capture pacing, 250 ms release delay, 100 ms prep-row gaps, Reef inventory,
and level-17 roster as run 195. The UI route was entirely deterministic:

- `tools/input_examples/title_to_charselect_headless.d1script`;
- `tools/input_examples/from_charselect_titan_orbit_fast.d1script`;
- `tools/input_examples/orbit_launch_venus_ishtar_probe.d1script`.

The main trace proves context 56 carried node 92 and context 57 carried node
92 plus root ordinal 8. Contexts 58/59 carried the live activity setup handle,
token, and clocks. The client nevertheless sent main `0x00ab` about 33 ms
after context 59, closed main BAP, and rendered `porpoise`; it never opened the
world socket. Root ordinal 8 is therefore coherent package metadata but is not
the lone missing transition value.

Local evidence is under
`.d1/runlogs/patrol-plains-oasis-venus-cosmo-prep-root8-nativepaced-liveid-reef17-v35-v52-clean-20260818-196/`.
The next control should preserve the Venus sacrificial Director action and
current replay improvements while disabling every Oasis authority projection,
thereby testing an exact node-90/root-4 Cosmodrome transition. If that exact
captured target still fails at the same boundary, the remaining mismatch is
upstream client-local activity/package state established by the sacrificial
selection rather than another unknown Oasis value in this prep row.

## 2026-08-18 Addendum: Exact Cosmodrome Control And Service-6 Boundary

Run 197 performed the proposed exact-target control. It retained Venus/Ishtar
as the sacrificial Director action and all of the validated replay scheduling,
live setup-identity projection, level-17 roster, and Reef inventory changes,
but disabled the Oasis authority projection. The main server consequently sent
the captured Cosmodrome preparation identity unchanged: node 90 and package
root ordinal 4. The run used the same deterministic input scripts as run 196:

- `tools/input_examples/title_to_charselect_headless.d1script`;
- `tools/input_examples/from_charselect_titan_orbit_fast.d1script`;
- `tools/input_examples/orbit_launch_venus_ishtar_probe.d1script`.

The exact Cosmodrome control failed at the same boundary as the projected
Plains attempt. Preparation contexts 56/57 were sent at `20:43:06.857`,
context 58 at `20:43:06.969`, and context 59 at `20:43:07.073`. The client sent
main `0x00ab` at `20:43:07.089`, about 16 ms after the final row, then closed
main BAP without opening the world socket. The UI rendered `porpoise`. This
rules out the synthesized Oasis node/root values as the cause of the immediate
failure: an exact captured Cosmodrome transition also cannot be redirected
from a Venus local selection merely by replacing later server state.

Local evidence is under
`.d1/runlogs/cosmodrome-control-venus-carrier-nativepaced-liveid-reef17-v36-v52-clean-20260818-197/`.

Raw decoding of native subtype-4 main-BAP `0x2b` responses from Cosmodrome,
Venus, and Mars then exposed the earlier mistaken assumption behind that
redirect strategy. After the two-byte `00c8` framing prefix, all three response
payloads are semantically identical except for the echoed outer request token.
The response contains no destination, activity, scenario, package, bubble, or
slice identity. It acknowledges/configures the activity-selection request but
does not substitute another target in the manner described for Destiny 2
Sunrise.

The target-bearing state instead originates in the client's subtype-4 `0x2a`
request. Its nested selection tuple is already fixed by the local Director
action before the server replies; the live Venus-carrier request used
`08cbfc95d50c10f4b3a6a406`. Returning a captured Cosmodrome `0x2b` response
cannot turn that into Cosmodrome, and later Cosmodrome or Plains preparation
resources disagree with the package/activity state the client selected
locally. The immediate `0x00ab` is useful rejection telemetry, although the
literal `NO CONNECTION` text also appears in native status packets and should
not be interpreted as a missing direct response by itself.

The next server-only route to investigate is therefore a server-owned
fireteam/current-group/target-group transition that establishes another
member's activity before this client chooses a local Director destination.
The relevant selected-account objects are `join_result` (`0x04`), which imports
a host/session snapshot and updates fireteam/current/target-group connection
state, and `replicate_membership` (`0x0b`), which applies the persistent group
and member snapshot. Capture comparison must determine whether a joining client
still emits subtype-4 with a target selector derived from the remote group, or
whether the join path bypasses the local selection exchange entirely. Another
blind rewrite of the target-free `0x2b` response is not warranted.

## 2026-08-18 Addendum: Native Selector, Full Companion State, And Runs 198-207

All valid UI work in this addendum used deterministic input scripts through
`tools/rpcs3ctl.py`. No cursor movement or launch timing was performed
manually. Run 198 is invalid destination evidence: it omitted the required
pre-login destination seed and remained on the level-2/light-8 Tower state.

Runs 199-204 replaced the Venus sacrificial action with the client's native
Cosmodrome patrol selector, whose subtype-4 request contains the target tuple
`08f4baea4f10d7e5ee830d`. This removed the known local-selector mismatch, but
also exposed a separate initialization dependency. With the default or
implicitly Venus-projected selected inventory, main resource request `0x0068`
released only one 333-byte Director row. The activity client rejected the
first join burst with `porpoise`, even when activity authority was left exact.
Increasing the orbit wait from 18 to 30 seconds did not repair it.

The timing control produced a new reusable script:

- `tools/input_examples/from_charselect_titan_cosmo_patrol_settled.d1script`.

It waits 55 seconds after character selection before opening the Director.
That margin lets the initial acknowledgement-gated resource rows settle on
both cold and warm headless boots. `tools/README.md` now prefers this script
for protocol runs; the fast script remains useful only when the gate is known
to be mature.

The missing Director state was not merely a timing race. Persisting
`last_destination=mars` selects projection mode
`mars_exclusion_zone_full_companions`, whose `0x0068` mapping releases the
complete 526-row progression/Director catch-up as resource contexts 3 through
531. Run 205 combined that state with the direct native Cosmodrome selector,
exact node-90/root-4 preparation, exact captured connection-10 authority, and
the settled deterministic script. It passed the first activity join,
membership, ship flight, and the second activity connection before the finite
replay ended with `baboon`. This reproduces the older exact Cosmodrome control:
the required carrier state is the Mars full-companion catch-up, not a changed
selector response.

Run 206 was the strongest Oasis authority result so far. It retained the
native Cosmodrome selector and full 526-row companion state, but projected
main preparation to Activity node 92/root ordinal 8 and used
`patrol-plains-oasis-late-switch` on captured activity connection 10. The
first membership exchange was accepted; the target-bearing projected rows
were sent; main preparation contexts 56-59 completed; and a second activity
TCP connection opened. The activity trace differs materially from the exact
run-205 control, proving that the Oasis descriptor/scenario/geometry state was
actually sent rather than merely configured. The client eventually returned
`baboon` in orbit. No world or location text rendered, so this is not Oasis
load proof, but the remaining boundary moved past selection, admission,
preparation, and the first activity membership phase.

Representative local evidence:

- `.d1/runlogs/cosmodrome-patrol-direct-marsprojection-exact-control-settled55-level17-v36-v52-clean-20260818-205/`;
- `.d1/runlogs/patrol-plains-oasis-direct-cosmo-marsprojection-lateswitch-root8-settled55-level17-v36-v52-clean-20260818-206/`.

Run 207 tested captured activity connection 20, the authority family used by
the proven Mars terrain load, while keeping the run-206 native selector,
full-companion state, node-92/root-8 preparation, and late Oasis switch. It
used exactly:

- `tools/input_examples/title_to_charselect_headless.d1script`;
- `tools/input_examples/from_charselect_titan_cosmo_patrol_settled.d1script`.

The connection advanced through the Mars-like selected-account sequence,
including `0x24` membership and the later `0x11/0x20` state cluster, but it
returned `baboon` before terrain. The activity stream was materially longer
than the connection-10 first phase and did not regress to the old immediate
`urchin`, `lime`, or `porpoise` rejection. Its local evidence is
`.d1/runlogs/patrol-plains-oasis-direct-cosmo-marsprojection-conn20-lateswitch-root8-settled55-level17-v36-v52-20260818-207/`.

The next required A/B is connection 20 with all Oasis projection disabled.
If that exact Cosmodrome control also fails before terrain, the current
failure is the Cosmodrome-main/Mars-activity carrier pairing rather than the
projected Plains/Oasis state. If the exact control renders while Oasis does
not, compare the post-membership descriptor transition where run 207 begins
to diverge from the proven Mars trace.

## 2026-08-18 Addendum: Deterministic Mars Carrier, Cold-Cache Timing, And Runs 208-216

All UI navigation in these runs used deterministic input scripts through
`tools/rpcs3ctl.py`. The reusable full path is
`tools/input_examples/from_charselect_titan_mars_exclusion_settled.d1script`:
it selects the Titan, waits 55 seconds for acknowledgement-gated initialization,
opens the Director, selects Mars, selects Exclusion Zone, and launches the
activity. Its component scripts are:

- `tools/input_examples/orbit_open_director_destinations_headless.d1script`;
- `tools/input_examples/director_select_mars_headless.d1script`;
- `tools/input_examples/mars_open_exclusion_zone_headless.d1script`;
- `tools/input_examples/activity_card_launch_headless.d1script`.

The full path was validated from character select to the Mars launch request.
Headless Vulkan screenshots were requested through PINE and copied from the
per-run `live.png` before each later request could overwrite them.

Run 208 attempted the proposed connection-20 exact control, but it was not a
valid A/B. An empty authority override disabled three non-payload replay
matcher adaptations as well as payload projection. It therefore compared a
different request matcher, not merely exact versus projected payloads. Run 209
added `patrol-native-control`: captured payloads remain byte-identical while
the same connection-20 matcher adaptations used by the projection modes stay
enabled. The activity-side response kind/length sequence then matched the
proven Mars replay, but the upstream main preparation remained Cosmodrome.
The client ended with `baboon`. This proves activity TCP alone cannot override
an incoherent main-BAP carrier.

Run 210 switched to the client's native Mars/Exclusion Zone selector and exact
Mars main preparation, but exposed a cold-first-launch timing defect. The
semantic preparation gate scheduled the five Mars preparation resources for
three seconds after selection, yet loaded their raw fixture rows only after
the delay expired. Cold fixture I/O added about 2.7 seconds, so the rows were
published around selection +5.77 seconds and the client returned `baboon`.
Run 211 reproduced the same issue with the ordinary captured-delay scheduler:
the cold preparation burst arrived at +5.529 seconds. A same-process warm
second launch could not be completed because the post-error UI was not the
expected orbit state.

This timing matched the durable Mars history. The first attempt in
`captures/rpcs3/mars/20260815-exclusion-zone-local-authority/main-bap.jsonl`
published at +5.551 seconds and failed; its cached repeat published at +3.051
seconds and rendered Mars. v2 now preloads immutable raw projected fixture
rows inside the scheduling goroutine, while measuring the three-second target
from the selector time. Only live sequence projection happens at publication.
`TestPreloadMarsActivityPrepFixturesUsesDestinationProjection` covers the
preload path. This removes filesystem/cache latency without sending the
resources early.

Run 212 was the cold-start positive control after that fix. It used the native
Mars selector, exact Mars main state, and `patrol-native-control` on captured
activity connection 20. Selection occurred at `1787117572.464501`; preparation
contexts 534-538 were published at `1787117575.494` through `.498`, about
+3.03 seconds. The first launch rendered the recognizable Mars terrain/ship
fly-in before the finite replay ended. The screenshots
`mars-native-control-12s.png` and `mars-native-control-late.png` are retained
under the local run directory. This establishes the native Mars flow as a
first-launch server-driven carrier and timing control.

Run 213 used `patrol-plains-oasis-late-switch` with the same native Mars
carrier and also rendered the exact Mars fly-in. Inspection showed that this
was a useful no-op control, not an Oasis result: the mode counts the
Cosmodrome-specific full-global row shape, so its threshold can never fire on
the Mars connection-20 rows.

Runs 214-216 then tested Mars-aware projections:

- Run 214, `patrol-plains-oasis`, replaced the Mars response family with the
  patrol ordering and projected the descriptor immediately. Preparation was
  on time at +3.012 seconds, but the client rejected it immediately with
  `lime`.
- Run 215, `patrol-plains-oasis-mars-order`, preserved the captured Mars
  response kinds/order while projecting all 26 large-state activity keys and
  every exact Mars global row to the complete 351-byte Oasis row. It reached a
  black loading frame, then returned `lime` without geometry.
- Run 216, `patrol-plains-oasis-mars-switch-row-2`, kept the first 359-byte
  Mars global row and first 8585-byte large state native, then projected the
  second and third globals to the 368-byte framed Oasis form. Preparation was
  at +3.011 seconds. The client again reached the black loading spinner before
  terminating with `lime`; `oasis-marsswitch2-early.png` and
  `oasis-marsswitch2-final.png` preserve those states.

Representative local run evidence is under:

- `.d1/runlogs/mars-exclusion-nativecontrol-prewarmed3s-settled55-level17-v37-v53-20260818-212/`;
- `.d1/runlogs/mars-exclusion-oasis-lateswitch-prewarmed3s-settled55-level17-v37-v53-20260818-213/`;
- `.d1/runlogs/mars-exclusion-oasis-immediate-prewarmed3s-settled55-level17-v37-v53-20260818-214/`;
- `.d1/runlogs/mars-exclusion-oasis-marsorder-prewarmed3s-settled55-level17-v37-v53-20260818-215/`;
- `.d1/runlogs/mars-exclusion-oasis-marsswitch2-prewarmed3s-settled55-level17-v37-v54-20260818-216/`.

The current boundary is narrower. A native selector, exact main preparation,
and exact connection-20 activity state render Mars reliably on the first cold
launch. Immediate full Oasis projection violates admission. Preserving Mars
ordering and the first native global advances to the loader, but the run-216
state is split: its first large activity-key state remains Mars while later
globals name Plains/Oasis. The next controlled variant should leave only the
first Mars global native, project the following first large activity-key state
to Oasis, and project global rows starting with row 2. If that still fails,
the likely missing selector is earlier target-specific main preparation or a
server-owned join/fireteam target, not another late authority-row threshold.

## 2026-08-18 Addendum: Mars Preparation, Spatial Validation, And Runs 217-224

All valid UI navigation in this addendum used the deterministic scripts
`tools/input_examples/title_to_charselect_headless.d1script` and
`tools/input_examples/from_charselect_titan_mars_exclusion_settled.d1script`.
Runs 217 and 218 were invalid controls. Run 217 omitted the pre-login Mars
progression seed and left the character at level 2/light 8, so Exclusion Zone
was locked. Run 218 added the Reef inventory override but accidentally omitted
the exact connection-20 replay flags; the client reauthenticated instead of
performing the intended launch. The exact run-212 configuration was recovered
before any later comparison.

Run 219 implemented `patrol-plains-oasis-mars-after-first-global`. It kept the
first exact 342-byte Mars global row native, then projected the immediately
following 8568-byte activity state and every later global to Plains/Oasis. The
client still sent peer leave `0x0e` and rendered `lime`. This closes the staged
row hypothesis: preserving the first native admission global is insufficient
when the next target-bearing activity state changes.

Run 220 moved the experiment upstream into main-BAP activity preparation. v2
now has `patrol-plains-oasis-mars-prep`, backed by a generic preparation-row
rewriter and tests. The exact Mars preparation family uses the same bit fields
as the Cosmodrome family but different body sizes (8 and 76 bytes rather than
3 and 71). The narrow rewrite changes the captured Mars Activity-node index
193/root ordinal 15 to Plains index 92/root ordinal 8 while preserving the
native Mars selector and captured +3-second release schedule. Combining that
with the run-219 authority projection still ended in `lime` and peer leave.
Changing post-selection preparation identity therefore does not replace the
client's already-resolved local target.

Runs 221 and 222 tested the possibility that Oasis is only a Mars-local slice.
Both kept the native Mars selector, exact main preparation, Mars activity
descriptor/index/scenario, native large kind-`0x05` state, and connection-20
packet choreography:

- Run 221 changed only the complete spatial prefix (bubble selectors,
  insertion point, spawn, and Oasis slice hash). It reached ordinary ship
  flight, then sent `0x0e` where the native run sends membership acknowledgement
  `0x24`, and rendered `lime`.
- Run 222 changed only the slice-set hash from native Mars `0xfaed265c` to
  Oasis `0x299009a8`. It reached the same boundary and also replaced `0x24`
  with `0x0e` before `lime`.

This is a useful protocol result: the slice hash is actively validated against
the resolved activity/session identity. It is not an independent late loader
argument that can be changed in one global row.

Run 223 exercised the Sunrise-like representation on the now-working Mars
carrier through `patrol-plains-oasis-forced-destination`: both resolved and
active Activity-node indices were set to `-1`, while the descriptor and
scenario used `patrol_plains_com01`/`0x07c2bdb2` and the spatial state used
Oasis. This changed the terminal result from `lime` to the explicit activity
access error `urchin`. That proves the client resolved the named target as a
distinct activity, but local progression/admission rejected it before world
membership.

Run 224 attempted the known Reef inventory plus roster-level-17 admission
projection with that forced target. It is incomplete and not destination
evidence. The Reef inventory fixture caused the expected reauthentication
cycle; the first launch script consequently ran against the re-login screen.
After the second session settled at character select, a clean deterministic
Mars launch was started, but the user paused the experiment before it
completed. No activity connection was opened for this run.

Representative local evidence:

- `.d1/runlogs/mars-exclusion-oasis-afterfirstglobal-exactcontrol-settled55-level17-v37-v55-20260818-219/`;
- `.d1/runlogs/mars-exclusion-oasis-mars-prep-afterfirstglobal-exact-settled55-level17-v38-v55-20260818-220/`;
- `.d1/runlogs/mars-exclusion-oasis-geometry-only-exactprep-settled55-level17-v38-v55-20260818-221/`;
- `.d1/runlogs/mars-exclusion-oasis-slice-only-exactprep-settled55-level17-v38-v55-20260818-222/`;
- `.d1/runlogs/mars-exclusion-oasis-forced-destination-exactprep-settled55-level17-v38-v55-20260818-223/`;
- `.d1/runlogs/mars-exclusion-oasis-forced-destination-reef17-exactprep-v38-v55-20260818-224/`.

The honest pause boundary is: arbitrary geometry has not rendered. The native
Mars load is deterministic and proven, the target-bearing activity authority
and main-preparation structures are substantially decoded, and the client can
be made to resolve the named unindexed Plains target. The remaining blocker is
coherent pre-membership admission/session establishment for that target, not
another packet-order or slice-hash guess. The next experiment, if resumed,
should first complete a clean post-reauth forced-target+Reef control. If that
crosses `urchin` but still sends peer leave, further work should move to the
server-owned join/current-group path rather than adding more late global-row
variants.

## 2026-08-19 Addendum: Historical Re-Audit And Primary Deltas Control, Runs 225-238

Before creating another Oasis projection, this pass reread the current notes
and the older run history and reconstructed the strongest positive and negative
controls. That changed the interpretation of several earlier results:

- the extra activity connection in runs 205 and 206 was a replay retry, not
  proof that the client had entered the hardware capture's concurrent world
  phase;
- the tracked capture corpus contains no genuine current-group/target-group
  remote-join request suitable for a fireteam-join selector experiment;
- Deltas capture connection 10 is the primary activity phase, with repeated
  full 351-byte globals and a 33,942-byte activity state;
- Deltas connection 12 is a later auxiliary/world phase, with compact
  195-byte globals and a 6,176-byte state; and
- Mars connection 20 remains the proven locally hosted phase that renders
  terrain.

This phase/topology distinction invalidated the previous assumption that the
compact connection-12 Deltas pair was the right control payload for a Mars
connection-20 transplant. It also explains why direct connection-10 replay is
not by itself a local-host proof.

Run 225 attempted to finish the post-reauth Mars forced-target plus Reef/level
17 control, but no activity connection opened, so it is not destination
evidence. Run 226 repeated the forced named target cleanly through the Venus
carrier. It completed ship flight and two activity attempts, but both ended in
peer leave `0x0e` and the explicit `urchin` activity-access error. The known
Reef/level-17 projection therefore does not cross the named unindexed target's
admission gate. Its evidence is
`.d1/runlogs/venus-oasis-forced-destination-reef17-v39-v56-20260819-226/`.

The GDB diagnostic path was also closed as a practical next step. A breakpoint
armed on the first accepted activity socket did not execute before that socket
stalled on a deliberately deferred short-`0x15` branch. A second deterministic
run waited for a later activity session, but no automatic successor opened in
the observation window. A useful future client probe must arm the complete
activity-slot terminal breakpoint set on the session that actually carries the
terminal transition; a fixed socket ordinal or post-Launch delay is not
reliable.

Runs 227-238 then built a shipped-target control before touching Oasis again.
All valid UI paths used
`tools/input_examples/title_to_charselect_headless.d1script` and
`tools/input_examples/from_charselect_titan_cosmo_patrol_settled.d1script`.
The client used its native Cosmodrome selector and exact Cosmodrome
preparation, while the server retained Mars connection-20 local-host
choreography and progressively transplanted captured Deltas state. No activity
selection ELF patch or raw-manifest patch was active; the installed EBOOT was
the signed-manifest baseline, SHA-256
`81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`.

- Run 227 substituted only the compact connection-12 `01/195 + 05/6176`
  pair. Other Mars globals remained, producing a mixed stream. It reached warp
  and ended in `baboon` before terrain.
- Run 228 replaced every Mars global with the compact Deltas row. The client
  still sent Mars/carrier identity in its own kind-`0x25` requests and rejected
  the disagreement earlier with `lime`. Server response substitution cannot
  independently overwrite request-side activity identity.
- Run 229 used the primary connection-10 Deltas `01/351 + 05/33942` family in
  Mars response order. It reached warp and `baboon`, but the first small
  kind-`0x05` bootstrap remained Mars-shaped.
- Run 230 also replaced Mars's 339-byte bootstrap with Deltas's exact 285-byte
  bootstrap. This changed the client opening to the native Deltas request-kind
  sequence `03 11 25 15 25 15 30`, proving that the bootstrap determines the
  following client branch. The 33,942-byte state still arrived one request too
  early and the run ended in `baboon`.
- Run 231 attempted to delay that state burst, but the first hook was bypassed
  by the existing compact-163-to-captured-171 authority compatibility path. It
  was stopped after the trace proved that no delay occurred.
- Run 232 moved the delay into that path. The primary exchange became
  `25 -> [01/351,02/5,05/285]`, `15 -> []`,
  `25 -> [05/33942,01/351,02/5]`. It still ended in `baboon`, but established
  the first exact response-phase alignment.
- Runs 233-235 developed the next post-`0x30` status bridge. The first two
  attempts used incorrect internal gates and either did nothing or injected
  the rows after membership; their traces are negative implementation
  diagnostics, not protocol results.
- Run 236 is invalid protocol evidence. RPCS3 entered a high-CPU emulator hang
  before opening the activity connection. The process sample is preserved at
  `.d1/runlogs/cosmodrome-deltas-primary-nativephase-post30-causal-local-authority-control-conn20-settled55-level17-v40-v66-20260819-236/rpcs3-sample.txt`.
- Run 237 cleanly emitted the two exact Deltas 22-byte post-`0x30` status rows,
  but the preceding `0b/global/12` continuation was still parked on Mars's
  later heartbeat boundary.
- Run 238 added the one-shot continuation bridge. Its target-bearing startup
  now matches native Deltas through bootstrap, the no-response first
  authoritative request, the 33,942-byte primary state/global pair, the
  `0b/26 + 01/351 + 02/5 + 12/62` continuation, the no-response `0x30`, and
  Deltas's two 22-byte status rows. The client emitted two additional silent
  polls before its next heartbeat, completed ship flight/warp, and still ended
  in `baboon` before terrain. Evidence is under
  `.d1/runlogs/cosmodrome-deltas-primary-nativephase-continuation-post30-local-authority-conn20-settled55-level17-v40-v67-20260819-238/`.

Run 238 is the new shipped-target control, not a Deltas render success. It
proves that the initial package/global/activity-state family and its request
boundaries can be transplanted coherently enough to drive the native Deltas
client branch. Because terrain still does not render, the next comparison must
start after that aligned primary startup: align the membership and later
large-state transition against native connection 10 and proven Mars connection
20, and identify the local-host/world-transport fields that cannot be copied
from a remote-authority Deltas capture. Oasis projection should wait until this
shipped Deltas control renders or the exact missing host field is isolated.

Process rule for future variants: before deciding what to try, reread the
current `notes/` model and the relevant older addenda, reconstruct the strongest
positive and negative A/B pair, and verify that the proposed source and target
rows belong to equivalent protocol phases and authority topology. Record what
new observation would distinguish the hypotheses. Do not choose the next
mutation only from the most recent run or from equal-looking body lengths.

## 2026-08-19 Addendum: Membership Equivalence And Kind-`0x20` Source, Runs 239-265

This continuation followed the process rule above before each new variant. It
re-read the current notes and the Tower/Venus, Moon, Mars, and Oasis histories,
then used native connection-20 Mars as the positive local-authority control and
the primary-Deltas-on-connection-20 hybrid as the negative. The comparison kept
the same capture phase, local-host topology, deterministic UI scripts, clean
per-run databases, and pre-login Mars projection unless a run is explicitly
called invalid below.

Runs 239-241 completed the hybrid's local-host membership choreography. Run
239 aligned the continuation immediately before membership. Run 240 released
the first Mars local-host membership carrier when the live client emitted its
13-byte member row. Run 241 released the second captured membership/global
burst at the live ordinal-five acknowledgement, about the same causal boundary
as native Mars. These changes preserved the primary Deltas bootstrap/state
branch but did not render terrain; the client still ended in `baboon`.

Runs 242-244 were debugger/probe-development attempts and are not clean A/B
evidence. Runs 245 and 246 were the clean pre-armed comparison. Each path hit
the membership materializer four times. The materialized native and hybrid
objects differ in only 24 bytes, all belonging to per-run session identifiers.
This rules out missing membership or a structurally different membership
object as the cause of the post-membership divergence.

Runs 247 and 248 traced the common selected-account transport send at
`0x0048e7f0`. Native Mars emitted the late request kinds `0x11,0x20,0x11`;
the hybrid emitted none of that cluster. The transport ABI is `r5=kind`,
`r6=body`, `r7=length`, and `r8=trailer`. Static caller analysis then located
the kind-`0x20` generator at `0x00275e88`, reached from the activity transport
slot through `0x0091fa40`.

Runs 249-254 were diagnostic timing/attach attempts made while the exact trace
window and RPCS3 GDB behavior were being corrected. They are not protocol
evidence. Attaching without `RPCS3_D1_GDB_NO_PAUSE_ON_ATTACH=1` freezes the
client; all later traces launch RPCS3 with that environment variable. Run 255
used the selected-account semantic prep marker and recovered the early and
membership flow but still did not execute the kind-`0x20` generator. Run 256
published prep at +10 seconds and was conclusively too late. Run 257 restored
the exact native Mars +3-second control and restored kind `0x20`. Runs 258 and
259 established the initial gate A/B—hybrid absent, native present—but run 259
reused a database already projected to Mars, so the clean comparison was
repeated.

Run 260 is invalid setup evidence. The first start hit the headless RPCS3
startup race; a later debugger attach paused the game because the no-pause
environment variable was missing; and its fresh DB had not been projected to
Mars before login. Run 261 fixed all three issues and cleanly reproduced native
Mars. Its current-slice callback was invoked with runtime index `0x91`, from
the indirect wrapper at `0x0012f5cc`/vtable slot `+0x1d8`, and the generator
executed once.

Runs 262 and 263 used the focused slice-source trace. The exact results were:

- Hybrid run 262: event-`0x11` completion notification ran with current slice
  `-1`; the client then requested, stored, and successfully instantiated slice
  `0x18`. The success wrapper ran, but there was no current-slice callback,
  transport dispatcher, or kind `0x20`.
- Native run 263: the client requested, stored, and successfully instantiated
  slice `0x91` first. The later completion notifier observed `0x91`, invoked
  the current-slice callback, reached the live activity transport slot, and
  generated kind `0x20`. A later Mars context independently installed `0x48`.

This corrects the earlier description of a missing generic `0x91` event:
`0x91`, `0x18`, and `0x48` are runtime slice-set indices. Both native and
hybrid slice instantiations succeed. The failure is their order relative to
world-controller completion and transport readiness.

Runs 264 and 265 tested the only timing variant justified by that A/B. Their
falsifiable prediction was that earlier prep would install `0x18` before the
completion notifier; success additionally required the transport slot to be
live so kind `0x20` could be built.

- Run 264 changed only prep publication from +3 to +1 second. The notifier did
  observe `0x18`; the callback and dispatcher ran. All three activity transport
  slots had a null live state pointer at `manager+0x0c`, however, so the
  generator did not run and the client reported `porpoise`.
- Run 265 tested the +2-second midpoint with expanded world-controller
  tracepoints. It was identical: event `0x11` ran with current `0x18`, the
  callback reached three null transport slots, event `0x12`/slice installation
  had already occurred before the Launch trace window, no kind `0x20` was
  generated, and the client reported `porpoise`.

The +1/+2 results close blind delay tuning. At +3 the hybrid notifier is too
early relative to slice installation; at +1/+2 slice installation is too early
relative to activity transport registration. Older history also shows that
replaying otherwise correct resource rows at an incorrect transition causes
intentional teardown, so the next step is not to duplicate the complete prep
batch. Trace the row/task boundary that schedules world-controller events
`0x11` and `0x12` and the writer that installs the activity transport object's
`manager+0x0c` pointer, then change the narrow server-side ordering that makes
all three conditions overlap.

Durable compact trace evidence is under
`captures/rpcs3/mars/20260819-slice-order/`. Local full run directories are:

- `.d1/runlogs/kind20-slice-source-deltas-primary-hybrid-clean-v40-v70-20260819-262/`;
- `.d1/runlogs/kind20-slice-source-mars-native-clean-v40-v70-20260819-263/`;
- `.d1/runlogs/kind20-slice-order-deltas-primary-prep1s-clean-v40-v70-20260819-264/`;
- `.d1/runlogs/kind20-slice-order-deltas-primary-prep2s-clean-v40-v70-20260819-265/`.

## 2026-08-19 Addendum: Transport Registration, Reset Origin, And Response Boundaries, Runs 266-307

This continuation again re-audited the older run history before choosing each
new variant. The positive control remained native, locally hosted Mars
connection 20. The negative control remained the primary Deltas state family
on the same Mars connection and deterministic Exclusion Zone launch. Capture
phases and authority topology were not treated as interchangeable merely
because their selected-account bodies had similar shapes.

Runs 266-269 traced activity transport-slot registration. The clean native
run 268 bound activity client `0x33ba9300` to world state `0x6023e780`, validated
the Mars bubble state, retained the live pair, and rendered. Hybrid run 269
bound and validated the same client/world pair with Deltas state, but later
selected no role and cleared the transport slot before `baboon`. This ruled out
failure to construct or initially bind the transport object.

Runs 270-274 traced lifecycle ordering and teardown. Run 274 showed the slot
clear occurs after the world-controller error path, not before it: the client
had already entered stage 25 with error 104 and state bit 32. Runs 275-277
confirmed the hybrid's final selector path changes role state 6 to 36 and maps
the raw error to `0x68`; the later watchdog is downstream of that transition.
Run 278 broadly paced selected-account rows and was invalid as a fix: the
opening response triplet must remain atomic.

Runs 279-282 established the clean response/lifecycle A/B. Run 281 is the
native positive under
`.d1/runlogs/activity-response-lifecycle-native-mars-exact-v41-v70-20260819-281/`:
bind/validate, final kind `0x05`, event `0x12`, runtime slice `0x91`, event
`0x11`, callback, and kind `0x20` all occur and Mars renders. Run 282 uses the
same main preparation with the Deltas-primary hybrid. It binds and validates
the Deltas pair and receives the same final selected-account family, but
resets before the useful completion path; event `0x12`, slice installation,
callback, and kind `0x20` are absent. A later event `0x11` observes no current
slice.

Runs 283-289 localized the reset. The targeted transport clear is a consequence
of the per-role state-apply failure, not its cause. The failing sibling handler
at `0x00335784` sees the role-state object beginning with `0x00000024` (state
36), produces local reset event `0x1f`, and then stores state 8. Static analysis
of the handler at `0x00335620` shows that only state 6 with a live client,
client flag `+0x128`, and the `0x002727dc` predicate can transition to state 7;
states other than 7/8 take the reset path.

Runs 290-292 tested the remaining membership-readiness candidate. The valid
native run 292 generated kind `0x20` without membership-derived state 35/36 at
client offset `+0x12c`, falsifying that field as the root of the native/hybrid
split.

Runs 293-304 built `patrol-deltas-primary-local-status-control`. It preserves
the primary Deltas bootstrap/global/activity-state family while retaining the
Mars post-`0x30` `6/29` status cadence, local membership, and the native
post-membership response boundary. Invalid setup and matcher attempts were
discarded along the way. Run 303 proved that immediate Mars status cadence
does not restore kind `0x20`. Run 304 additionally moved the local
post-membership burst to the native two-byte `0xa1a0` request boundary; it
still polled and terminated without event `0x11`, kind `0x20`, or terrain.
Run 305 added the full response-lifecycle trace. It bound and validated the
Deltas client/world pair but scheduled neither event `0x12` nor a slice before
the state-36 sibling failure and reset.

The older run-229/230 audit prevented another blind response-order retry. Those
runs had already put the primary Deltas state in Mars response order and then
added the exact 285-byte Deltas bootstrap; run 230 changed the client's request
branch but still ended in warp/`baboon`. What remained unknown was whether
that historical response boundary ever scheduled client slice events.

Runs 306 and 307 added the explicit diagnostic mode
`patrol-deltas-primary-mars-boundary-control`. It emits the exact primary
Deltas bootstrap/global/activity bodies on the native Mars response boundary
without the delayed-state, status, membership, or post-membership bridges.
Run 306 was invalid destination evidence because the fresh database omitted
the pre-login Mars projection, reproducing the already documented run-217
Earth/Tower-only state. Run 307 corrected only that setup and verified the
Exclusion Zone activity card before arming the tracer. It reached the same
warp/ship state as historical run 230. At the 15-second lifecycle dump it had
bound and validated the Deltas pair, but recorded zero event `0x12`, zero
slice transition/instantiation, zero event `0x11`, zero callback, and zero kind
`0x20`. There was not yet a state-apply reset. This falsifies the prediction
that native Mars response placement alone restores timely world-init event
scheduling. The Deltas state/bootstrap semantics select a different client
schedule; the later bridges alter when it fails but do not create the native
Mars event sequence.

Run 307 evidence is under
`.d1/runlogs/activity-primary-deltas-mars-boundary-lifecycle-v49-v41-20260819-307/`.
The next diagnostic is a non-mutating write trace on the role-state word under
the same native/hybrid A/B. Its falsifiable target is the first instruction
that changes the hybrid state from 6 to 36: a hybrid-only writer identifies the
divergent state-machine branch, while the same writer in native shifts the
comparison to its input object and predicate values.

## 2026-08-19 Addendum: Role-State Timeout Writer, Runs 308-317

This pass again started from native Mars run 281/263 as the positive control
and primary-Deltas local-status run 305 as the phase/topology-matched negative.
The initial instrumentation attempts did not all produce protocol evidence:

- Run 308 armed the custom RPCS3 `memtrace-only` mode on the prior
  `0x3073e020` state address and dumped too early. It reported no writes.
- Run 309 tried deriving the address from a stopping software breakpoint at
  `0x00335fac`; that breakpoint crashed the custom RPCS3 SPU workers and is a
  closed path.
- Run 310 is invalid UI evidence because the 120-second title script was still
  running when later input scripts were started. The delayed inputs overlapped
  and left the client at character select.
- Runs 311 and 312 corrected the deterministic-input serialization, but their
  bind dumps used run-307's 15-second timing. Re-reading run 305 showed the
  matched local-status control had not dumped until roughly 46 seconds after
  its prep gate. The early dumps therefore missed the one-shot bind.

Run 313 used one uninterrupted non-stopping trace through 45 seconds after the
prep marker. It reproduced the run-305 bind exactly: role object
`0x3073db40`, state word `0x3073e020`, activity client `0x33ba9300`, and world
state `0x6023e780`. The SIGUSR1 dump returned this evidence before the known
custom-RPCS3 SPU crash.

Run 314 repeated the fixed-address non-stopping memory trace through the full
window and still reported zero changes. Source inspection then corrected the
tooling model: `check_d1_mem_traces()` runs only when one of the configured D1
tracepoints fires. The `memtrace-only` preset contains no tracepoints, so runs
308 and 314 could never observe a change. They do not show that the address was
stale or unwritten.

`tools/rpcs3_rsp_probe.py` now supports `--watch-abs ADDR:LEN[:NAME]`, which
uses RPCS3's actual RSP `Z2` write watchpoint. Runs 315 and 316 proved the true
watchpoint works and captured the first visible write at post-store PC
`0x00334fb8`, changing the word from `0xffffffff` to state 1. The optional
single-step-over and then direct-continue paths could not resume RPCS3 after a
watchpoint stop, so one watchpoint hit per boot is the reliable current limit.

Run 317 avoided that limitation by leaving GDB detached, polling the known
state word through PINE, and attaching the real write watchpoint only when PINE
observed state 6. The next write changed the word to state 36 and stopped at
reported PC/LR `0x0033ab54`. Live v1.24 instruction reads and an independent
Capstone decode identify the explicit writer at `0x0033ab5c/0x0033ab60`:

```text
0x0033ab34  mr      r3,r31
0x0033ab38  bl      0x00275a5c
0x0033ab3c  cmpd    r3,r30
0x0033ab40  blt     0x0033ab68
...
0x0033ab50  bl      0x001da970
0x0033ab54  cmpwi   r3,0
0x0033ab58  beq     0x0033ab68
0x0033ab5c  li      r3,36
0x0033ab60  stw     r3,0x4e0(r28)
```

The surrounding state-6 branch begins at `0x0033aaa4`; it builds a deadline,
checks the activity client/vtable and readiness predicates, and stores state
36 only after the client-side deadline branch fires. State 36 is therefore a
downstream local timeout, not a server-transmitted state or the root cause of
the missing slice/current-slice callback. Bypassing it would only hide the
failure.

The phase-matched next diagnostic is a native/hybrid trace of the earlier
state-6 acceptance path at `0x00335704..0x00335764`: compare the live client
pointer, the client `+0x128` readiness bit, and the return from
`0x002727dc`. The falsifiable prediction is that native Mars reaches the state
7 writer at `0x0033575c`, while the hybrid fails one of those prerequisites and
remains in state 6 until `0x0033ab60` times it out.

Local evidence directories are:

- `.d1/runlogs/activity-role-state-memtrace-hybrid-local-status-v49-v41-20260819-308/`;
- `.d1/runlogs/activity-role-state-two-stage-hybrid-v49-v41-20260819-313/`;
- `.d1/runlogs/activity-role-state-fixed-memtrace-hybrid-v49-v41-20260819-314/`;
- `.d1/runlogs/activity-role-state-watchpoint-hybrid-v49-v41-20260819-315/`;
- `.d1/runlogs/activity-role-state-watchpoint-no-step-hybrid-v49-v41-20260819-316/`;
- `.d1/runlogs/activity-role-state-pine-arm-watch-hybrid-v49-v41-20260819-317/`.
