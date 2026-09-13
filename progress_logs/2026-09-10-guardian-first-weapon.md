# 2026-09-10 — A Guardian Rises, first weapon

User scope: demonstrate the original introduction only through acquiring and
using the first gun. Spinmetal exploration is paused. Use remote headless
RPCS3 and Luna fast/low for the first in-world approach, then measured poses
for repeat runs. Menus and cutscenes remain deterministic controller inputs.

## Reference and starting state

The complete useful capture is
`captures/ps3/traffic/20260528-235922/decrypted/decrypted_bap.jsonl`.
Its `LOG` records Titan selection at 00:57, first movement at 02:15, Ghost
speech near 03:04, Khvostov pickup at 04:05, and a shot at 04:17. The packet
clock is UTC, approximately seven hours ahead of those action notes.

- Main connection 0; intro activity connection 1.
- Main roster frame 366; unarmed selected inventory frame 403.
- Automatic Director selection frame 456:
  `0889ddb6f00610f4b3a6a406`, response 459.
- Intro activity join frame 497, initial sensor snapshot frame 554 (151
  records), ownership handoff 566 and member/authority completion 592.
- Initial client world reference: hash `eaec2335`, ordinal/index 113.
- The original single activity socket sends no more server responses after
  frame 592 during the approach to the gun. Client world/incident traffic
  continues. This supports local mission authority for this segment, but does
  not establish that investment or all later missions are client-only.
- Frame 1199: C12 event 2665 with a 49-byte event payload identifying
  character `200000000ef35ec8` and sensor `992bb471:29:35`.
- Immediately following: main p0 frame 1201, p4 grant 1202, p4 equip 1204.
  Runtime item `60000019d4579372`, raw kind `8e0e`, public hash `1cba8a98`.
- Frame 1211: separate C12 event 2280 includes the already-granted weapon.
  No generated 0193 equip request accompanies acquisition. Do not confuse
  this subsequent notification with the event that caused the server grant.

The default seed contains only a stored level-two Titan, even though its
captured roster displays a Warlock too. Selecting an unknown roster key falls
back to the stored selected character. Thus the visible Warlock card alone
is not evidence of a usable fresh intro character. The isolated
`guardian-intro` seed uses the original level-one Titan and the matching
pre-weapon capture resources; no weapon is granted at seeding.

## Initial implementation and loading trials (not yet a completed demo)

Added a capture-backed intro bootstrap, bounded C12/2665 sensor-identifier
extraction, and an atomic/idempotent mission weapon grant operation. The
weapon handler is intended to send the three original investment deltas on
the main socket in response to the live pickup cue. These changes require
live verification; compiling or decoding the reference is not proof of play.

Runs are local ignored evidence under `.d1/runlogs/guardian-intro-{a,b,c,d}`.
The emulator is the existing custom `/run/bin/rpcs3` in Docker container
`d1-bubble-20260910b` on `a7950x`, display `:99`, with
`D1_RPCS3_EAGER_DESCRIPTOR_UPDATES=1`, stack/nofile limits 65536. It uses
`EBOOT.1.24.signon8443.signedmanifest.elf`, UUID
`PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a`; patch provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No gameplay binary modification was introduced for these trials.

A reached the Mars opening movie and automatic intro selection, then stalled
before a playable actor. B corrected an initial combined authority report,
but also stalled. C corrected main generated completion versions to match
the resource versions they acknowledge. It exposed another combined C15:
`b00204727715fffffffd42026008e5d5d8466b00000000`, which contains other-flags=1
with a current-reference update and a goal-member tail. Treating that signal
as only a standalone three-byte packet misses it. The next implementation
decodes the authority prefix independently of the still-opaque tail.

C's world-controller state manager, read through PINE at `*0x01abc89c`, was
`0x3073e580`: current/queued stage `0x22` (physics join), numeric errors zero.
No local-player transform existed. This narrows the stall beyond generic
"loading"; it is not evidence of a rendering crash.

Circle skipped the opening movie in the live trials. Triangle holds did not
advance it in the initial trial. `tools/rpcs3_guardian_intro.py` automates the
known first-card selection and Circle skips and stops on a playable camera
plus actor; `tools/input_examples/routes/guardian_first_weapon.md` is the
bounded Luna movement task. A title-screen precondition correctly rejected
an invocation made while RPCS3 was still showing its startup logo.

### Join gate investigation (run D/E)

Run D reached the complete captured admission sequence but stayed black with
world-controller stage 34. The manager pointer is at `0x01abc89c`; handlers
start at manager `+0x80` (not `+0x84`). Stage 34's eleven-condition state had
expected mask `0x7ff`, started `0x3ff`, completed `0x1ff`: condition 9 was
pending. Its callback is `0x003603e0`. The explicit spaceflight hold byte at
`0x01ac0060` was zero, and `0x0033dc88`'s busy predicate was also false.

The remaining gate calls `0x00c07ef0`, which looks up activity resource family
16 through `0x00155cb4` and reads its signed byte at resource `+0x108`. That
byte was -1, the initialization sentinel. The resource resolves to sensor
`4786c0e0:16:3`, auth schema `808008a3`. Its wire record in retail frame 554 is
341 bits. After the two sensor wrapper bits, the schema decoder consumes 339
bits exactly. This establishes schema framing, not the field semantics.

The large initial S05 snapshot retained the recorded service-token reference
inside `4786c0e0:15:0`; small startup snapshots rewrote it correctly. The
existing rewrite recognized a shifted byte sequence, which missed the same
reference at another bit alignment. Added a bit-aligned rewrite and a fixture
regression test. Run E tests whether this fixes the join; success is not yet
established. No game code or join-condition memory was patched. GDB breakpoint
insertion returned E03 and was removed/detached; no observations are attributed
to that failed breakpoint attempt.

Run E still did not reach playable state. Its traffic later stopped; a bounded
GDB register snapshot found a job thread waiting at `0x00616654` on the word
pointed to by `0x01add068` retaining `0xeeeeeeee`. This is a wait-loop observation,
not a diagnosed emulator bug. The debug stub rejects software breakpoints under
LLVM; inspection of `PPUThread.cpp` explains E03. Also its `qfThreadInfo` result
appends `l` to the last thread ID, rather than providing a separate conventional
terminator. An initial enumeration loop was terminated and the debugger detached.
A subsequent bounded register read also detached cleanly.

Run F tried one diagnostic re-send of the initial records after final membership,
with a fresh sensor sequence and the ownership map omitted. The common state
then decoded into the live auth buffer and resource; stage 34 still waited. The
diagnostic remains gated by `D1_GUARDIAN_RETRY_INITIAL_STATE=1` pending resolution.

A full bit-level scan of outgoing messages then found two remaining captured
service references in S12, retail frame 525 (body bit offsets 78 and 212).
The generic byte rewrite missed both. Extended the same bit-aligned correction
to this response and added a fixture regression test. Run G tests that correction
without the diagnostic re-send. Do not yet claim a working intro.

Run G had both service-reference corrections but still no playable actor. A
single diagnostic byte write set the resolved common activity resource's
`+0x108` from `0xff` to `1`; after three seconds stage 34 remained. The byte was
restored to `0xff` immediately. This was not a gameplay verification run and
no executable bytes were changed. Run H combined the reference corrections
with the diagnostic snapshot resend; the state applied, but the join remained.

The hardware pcap has no sustained external UDP gameplay stream during intro
admission through first weapon; a later short external peer exchange belongs
after this segment. Missing gameplay updates are not explained by a second
uncaptured UDP transport in this mission segment.

A complete setup-field scan then exposed an existing ordering bug in
`ResponsesForLiveRequest`: `rewriteSelectedAccountJoinResultMirror` ran after
partial token/identity rewrites. Its exact captured-prefix guard therefore
failed, leaving captured peer fields in S04. Retail intro S04 begins with an
exact 238-byte echo of the client's join schema. Moved the complete echo rewrite
before the partial rewrites, with a test changing identity, opaque peer data,
and the trailer. Focused BAP/DB tests pass. Run I tests this with diagnostic
snapshot retry disabled. The full `go test ./...` passed before this latest
small correction; rerun after final edits.

## Corrected reference: TCP overlap truncation (Sept 11 UTC)

Run J combined the join echo correction and snapshot retry. Its player resource
became ready, but common state remained 0. One explicitly diagnostic byte write
at resolved resource `0x607bde68` changed 0 to 1 and released stage 34's checks;
the world moved to stage 36 but stayed black. This run is not demo evidence.
The emulator was then stopped, discarding the diagnostic memory change.

**Correction to the earlier local-authority claim:** the old decrypted JSONL
is incomplete. The hardware TCP conversation contains roughly 245 KB of server
payload, yet only 35 server frames were decoded. At stream offset 30349 the
reassembler had duplicated overlapping bytes, so parsing silently stopped.
Both `reassemble` and `reassemble_with_spans` trimmed a partial overlap but
failed to advance `seq` by the trimmed length. Their next expected sequence
therefore moved backwards. Added focused overlap/timing-span regression tests.

Re-decoding recovers 655 S09 messages on intro connection 1, instead of 32,
with no decryption errors. The new bounded, durable extract is
`captures/ps3/analysis/guardian-intro/reassembled-through-first-weapon.jsonl`.
It includes connections 0 and 1 through original zero-based pcap frame 1240;
old capture JSONL is preserved as historical evidence. Generated using
`tools/ps3_decrypt_capture.py` from the original pcap and HTTPS flow log, then
filtered by connection and frame order. No key material is copied into it.

Recovered admission: S05 frame 576 re-sends the 151-record scene after ownership
handoff; frame 600 changes common activity state 0→1 following player-ready C06;
frame 606 changes it to 4 and sends mission sensor state following started C06.
The two single-player sense messages use schema `80802c30`; the changing flag
is root.0.3 at full C06 schema bit 132. Added bounded matching of that admission
shape, with independent live record sequence. Removed the speculative snapshot
retry flag. Run K uses the recovered messages and no data/code diagnostics.

Run K reached the original Cosmodrome cinematic with the corrected reference
and no live memory changes. The previous missing-start-state issue was caused
by missing server messages, not proof that the client needs an authority patch.
Added event handlers for the two cinematic sensors (`992bb471:6:1`, `:6:2`),
53-byte incident payloads, event 1393 (end) and 734 (retirement). A skipped
cinematic can send 734 without 1393. The visible client prompt is Circle to
skip; Triangle did not skip it in run L.

Run L played both opening sequences, then asserted at native `0x008d32f8`
(write of 0x2a to address 1) during transition to gameplay. Two response groups
had overlapped: the requested-state group and C1a transfer acknowledgment both
sent the same completion. The requested-state gate now records progress only;
C1a owns that response. This is a correction, not yet proof of the assertion's
cause.

The capture sorter also used the first-byte packet timestamp for each TCP
frame. Out-of-order arrival made contexts 32/33 appear before 29/30/31. It now
uses the receive time of the entire TCP prefix through the end of the frame,
with wire offsets as the tie-breaker. Original `frame_order` anchors remain.
Tests cover overlapping retransmissions, preserved spans, out-of-order delivery,
and explicit reporting of undecodable trailing bytes. Regenerated the bounded
extract with this correction.

Run M had correct membership-before-snapshot ordering, but its first family-12
sense report had readiness enum 0 and health 0 (versus 1/1 in the reference).
The ready flag at bit 131 was true. Bounded admission parsing now accepts the
observed loading enum/health alternatives and still checks the sensor, complete
empty-array shape, ready/started flags, and trailing framing. Run N tests this
along with event-triggered objective projections and the wall handoff. These
later paths remain unverified until traversed live.

Run N passed the cinematic-to-gameplay content handoff without the run L
content-reading assertion. It reached current bubble 112 and the outside
encounter's live `ecf574b5:29:31` incident, but remained in camera mode 5.
The later goal-only C15 prefix was `8c`, rather than the reference's `89`;
the opaque-prefix spawn matcher therefore did not fire. Run O instead emits
the captured common-activity state 3 update at frame 739/context 84 in response
to that encounter-loaded incident. This is still awaiting live verification.
The mode-5 position sampled in N is a cinematic camera, not a recorded player
waypoint. No runtime memory writes were made in runs K through N.

Run O switched to camera mode 4 and emitted outside mission sensor 29:42, but
remained black and eventually reported `pumpkin` at 23:46:06. Luna fast/low
thread `01a08f36-341b-7f62-b3db-bc9b6be9b024` observed this and sent waits only.
Resume that conversation for subsequent navigation. The first actor discovery
found three copies: the live row and two adjacent/stale arena matches. Requiring
the row's owner handle to identify its own table slot isolates the actual actor
at 0x602c4110. This is the same invariant already required by physics discovery.
No movement or memory writes were made. The spawn effect had sent only common
sensor state 3 and omitted the captured S0b host load/status updates (732/733,
739). Those now accompany the same encounter-loaded cue in run P; sensor state
alone is insufficient evidence that the load handshake is complete.

Run P emitted the complete spawn group and the client advanced to C15 `a120`
(final loaded state), absent in O. The screen still stayed black. The captured
response at frame 759 includes S0b/S01/S02 before the objective updates; only
the objective S05 had been included previously. Run Q adds that response to
the live final-loaded cue, moving the initial waypoint messages from the
outside event into the ready transition. This is a causal handshake correction;
it has not yet yielded a visible playable scene.

Further reference review: frame 1194/context 191 activates mission sensor 29:35
before the client's 1199 incident and investment grant. The grant handler alone
therefore may not be sufficient to cause pickup: the preceding interaction or
mission condition still needs live correlation. Do not describe the incident
as proven direct button input. Family 29's schema `80800463` contains a bool
and a signed 32-bit field; the latter in these examples is 388 greater than
the adjacent common field-5 counter (454 vs 66; 1732 vs 1344), consistent with
a time-origin offset, but its exact semantics are not established.

The first-record-only C06 survey cannot exclude a weapon interaction hidden
later in a mixed batch. A full decode attempt against the static ELF currently
fails the schema-root validator for families 1 and 2: their float/range metadata
is interpreted as an oversized bit span. No claim that those batches contain
only enemy traffic is justified by the prefix decoder.

Run Q sent the final-loaded response but still did not render the world or
accept camera input. Luna resumed the same thread, made one 0.1-second
right-stick diagnostic turn, and reported blocked; angles and actor position
were unchanged. A bounded debug-API probe sent ten captured counter-only S05
updates (772 through 850), with fresh live sensor sequences. It did not clear
loading. Q timed out at 00:04:16 with native world-manager error 0x4d. These
injected messages make Q a diagnostic run, not baseline demo proof. No game
memory writes were made.

### September 11, 00:20 Pacific continuation

R used the Q server and a native hardware watch on world-manager +0x12c.
The watch did not fire before it was intentionally interrupted and detached;
native GDB timing is unsuitable as proof that the prior four-minute timeout
was fixed. No guest code/data writes were used. R later received diagnostic
S0b goal-value/state messages through the debug API, so it is not a clean run.
Those messages did not immediately clear its loading screen.

A field-level mismatch was found: client authority `80800c56` field 3 is
`80800d9e`, carrying state3, reference (kind8/index10/hash32), and a 32-bit
per-run value. Captured gameplay requests and membership responses use biased
value 0x800003d8 (984); R uses 0x80000dee (3566). The captured value occurs in
S0b contexts 67/77/81 (frames 704/732/739), corresponding to goal states 2/3/0.
The server had retained it. Added a bounded decoder for separate/combined
client goal updates and projection of this value in those membership replies.
Its exact ID/time meaning is unresolved; it is echoed, not converted to a clock.
Tests cover captured and live forms, truncation and unchanged response framing.
Run S tests projection from the initial goal response with no debugger or
out-of-band messages. A visible playable scene is still unverified.

Stopped S during deterministic startup to correct a second sequencing issue
before using it as a trial. The captured encounter-loaded response publishes
goal state 3; gameplay release/state 0 follows only after the client's matching
state-0 goal acknowledgment. Combining both groups at the encounter incident
could collapse that intermediate state before a client update. T splits them:
C12 encounter-loaded -> frames 732/733, decoded C15 goal-state 0 -> frame 739,
then final C15 loaded-state 0 -> frames 759/765. The opaque `89` prefix matcher
has been removed in favor of the decoded goal. No native debugger is attached.

### 2026-09-11 00:32 PDT — first playable exterior

Run T completed the corrected goal-value echo and causal goal-state handshake.
The exterior is visible, and Luna resumed thread `01a08f36-341b-7f62-b3db-bc9b6be9b024`
in fast/low mode. Its first three-second forward input moved the measured actor
from the spawn toward `[371.8590, -952.8273, 8.2355]`; this is the first verified
controller movement in this intro investigation. No guest memory/code writes
were used. Gun acquisition and the wall handoff remain unverified.

### 2026-09-11 — run T exterior clock diagnostic

While Luna traversed the cars, sent the reference counter-only global-15 S05
updates (frames 772 through 885, omitting rows with other records) using the
existing debug event API with fresh wire context/sequence values. This was a
clock diagnostic, not a normal server-generated clock implementation; run T
after this point is not a clean baseline proof. No immediate visible objective
change was observed. Sensor incidents mission29:31 and encounter29:32 were
observed during the exterior approach. No guest memory writes were used.

### 2026-09-11 — run T wall approach

Luna crossed the exterior sensor31/32 volumes, completed the visible L3 sprint
tutorial, entered the broken wall, and reached the green doorway above the
first metal stairs. The client requested wall slice24, then reported its
prepared state; the server emitted the corresponding event-driven fixtures.
Measured poses remain in the run's per-step files until a reviewed route is
assembled. No weapon or enemy observation yet. Tightened the pending grant
guard to require both weapon-available and weapon-objective phases; focused
BAP/DB tests pass. The active T binary predates that guard tightening.

### 2026-09-11 00:47 PDT — host memory interruption and run U

Run T stopped at the maintenance doorway, before the wall loading-state-3
transition. The harness timed out on a PINE status SSH command. The host still
answered ping but repeatedly timed out during SSH banner exchange. Once SSH
recovered, `free` showed 61 GiB used, about 300 MiB available, and no swap;
RPCS3 RSS was about 22 GiB. The activity/main sessions had disconnected. This
was host memory pressure, not evidence of a mission protocol timeout. Stopped
only the owned emulator using rpcs3ctl and the owned local server; available
memory returned to 21 GiB. Other host workloads were left running.

Run U uses the latest guardian binary (including the tightened pickup guard),
a fresh DB, the same custom executable and deterministic setup. A six-hop
candidate assembled from T will shorten the already surveyed exterior route.
The first weapon and firing still require live verification.

### 2026-09-11 — U memory replay and interior stairs

The six exterior approach hops reproduced mission29:31/32, encounter29:32/33,
and wall requested/prepared. A post-sprint actor comparison briefly failed
while camera/actor reads straddled movement frames. Added the same 0.5-second
release settling delay used by the visual harness. The remaining three hops
then passed in 35 seconds. No diagnostic packet injection was used in U.

My initial right-turn guidance at the green doorway led Luna back outside.
After resetting to the measured doorway, Luna found the actual staircase on
the LEFT. It climbed to `[317.3036, -806.6033, 8.64335]`, yaw1.63784, before
another planned stop for host memory pressure (about 1.7 GiB available). Both
owned emulator and server were stopped; the first weapon remains unverified.
The measured approach file is now tracked as
`tools/input_examples/routes/guardian_first_weapon.json`, explicitly marked
as a partial route pending a complete replay.

Reference review found missing wall final acknowledgment (C15 state1/frame1061,
S0b/S01/S02 frame1062), encounter-entered responses (sensor29:122/frame1054),
and a causal split between mission29:37 -> frames1076 and mission29:34 ->
frames1083. These are implemented for the next server run, not applied to U.
The bounded capture's client current reference inside is slice24; the earlier
claim of current3 was not supported by this intro capture and is corrected.

Luna conversation latency investigation: each resumed request used
`body_after_prefix` compaction scope, so history grew past 100K input tokens.
Switched to documented `total` scope. A 32K threshold compacted every turn but
kept about 51K input tokens because the compactor retained 28 recent user image
messages. Set the default to 98,304 total tokens to amortize compaction while
preserving the same conversation. Source: official configuration reference,
https://learn.chatgpt.com/docs/config-file/config-reference .

### 2026-09-11 01:14 PDT — V reaches interior mission transition

The eight-hop approach returned `route_passed` in 95.7 seconds and triggered
mission29:30, encounter29:34, the inside objective effect, and wall loading
state3. It did not prove gun completion. The deterministic setup cleanup
overlapped the first hop by about four seconds (the player was already in
playable camera mode); this run is useful exploration evidence, but the final
clean replay must wait for setup process completion before starting hops.
Luna resumed the same thread from the upper staircase with the corrected
route and 98,304-total-token compaction threshold. Full Go tests and the 15
focused Python tests passed before this run. No debug packet injection in V.

### 2026-09-11 01:24 PDT — Breach handoff in V

V's eleven measured visual positions reach `[355.527374,-795.758301,13.083961]`
with camera mode 4. The client reports current bubble 24 and emits
`fc0e45a3:29:105`; the server sends the enemy-introduction effect. It then
stays on a black/particle loading screen with the sprint tutorial. Luna stops
after repeated waits. No enemies, pickup prompt, grant or shot were observed.
World-controller stage is 36 with error zero. The process was stopped before
further memory pressure (13 GiB RSS at the earlier measurement); only the
owned emulator/server were stopped. Added three measured corridor positions to
the partial route. Their replay remains pending.

A new wire invariant needs validation: every decoded post-spawn common
`4786c0e0:15:0` field-5 counter in the bounded capture equals its enclosing
S05 counter minus 389. For example 1050 has envelope 1410 and counter 1021;
1055 has 1421/1032. Guardian's effect sender currently turns 1050's envelope
into 1401 while retaining 1021, unlike its ordinary fixture sender, which
preserves the captured counter when it is ahead. Empty keepalives advance the
envelope but do not update common field 5. This is an observed inconsistency,
not yet proof of why the Breach screen stalls. Run W is an unchanged baseline
for a bounded server-clock diagnostic after the same measured approach.

Static decode of pickup-adjacent records: mission family 30 instance 36 uses
schema `8080040e`, a typed reference plus a two-bit state. It references
`992bb471:58:54`; state changes -1 in the wall snapshot, 1 at frame 1069,
and 0 at 1219. Encounter family 24 instance 101 uses auth schema `8080065c`:
its typed reference changes from invalid to `fc0e45a3:33:124` at 1069 and
back to invalid at 1125. Its final type-34 field remains undecoded by the
static Python decoder. The C06 family-24 record at 1127 uses `8080048a`
(signed integer zero, bool false, then the record sequence). These are wire
structure findings, not established sensor-class names or proof of the
initiating pickup button.

### 2026-09-11 01:32 PDT — W corrects the pause diagnosis

All eleven measured approach hops passed in 144 seconds, with deterministic
setup finished before replay began. Bubble 24 and enemy-introduction incident
are reproduced. The dark screen is **not** a simulation pause: a 0.2-second
right-stick input changed yaw, then one second forward moved the actor from
`[356.230133,-795.752502,13.085069]` to
`[359.218842,-795.669983,13.059206]`. Camera mode remains 4. No clock injection
has been sent. Luna resumes the same conversation with this correction and a
bounded instruction to continue along the known straight corridor, checking
whether entering deeper resolves the overlap/visibility state. The earlier
V "loading" diagnosis was visual inference only; no input had tested it.

W's first Luna forward burst triggered `fc0e45a3:29:122` at 01:33:30 and a
red radar contact became visible. The third burst reached
`[386.869476,-795.208130,13.397803]`; the client emitted C15 state 1 at
01:34:11, `guardian-wall-current` replied, and corridor geometry returned.
**No clock injection was necessary or sent.** Waiting in the overlap prevented
this movement-dependent cue. The new handler for captured frame 1062 is now
exercised live. V's black view was not evidence of a broken load handshake.
The clock-counter mismatch remains an independent observation, not the
identified cause of this visual boundary behavior. Two measured hops added
for entering the encounter and clearing the overlap, pending replay.

W navigation after the acknowledgment remained difficult: geometry was visible
only near the beam surfaces, and backing into the corridor restored the dark
view. Therefore the earlier assertion that the acknowledgment itself restored
rendering is stronger than the evidence; proximity/lighting may explain it.
Luna stopped at `[376.899963,-793.912842,13.153046]` after repeated obstruction.
No first weapon or model of an enemy was observed; red radar contact was.

The omitted reference frame 1065 updates `fc0e45a3:2:91`. The live client had
sent the same bounded family-2 form seen at 1064 repeatedly. One debug-API
injection of 1065, with fresh envelope sequence/context, did not immediately
restore visibility or emit another mission incident. The artifact is local
`guardian-intro-w/missing-1065-probe.json`; W after that probe is diagnostic,
not final clean demo evidence. No separate clock-only injection was sent.
RPCS3 was stopped when host available memory reached about 1.7 GiB. Saved the
last 2500 emulator log lines; they include repeated invalid fragment source /
precision errors and tens of thousands of compiled programs. Their relation
to darkness and memory growth is unresolved. Only owned processes were stopped.

The public mission walkthrough at https://www.destinypedia.com/A_Guardian_Rises
was consulted for navigation: the pre-weapon route passes stairs, a dark
chasm where Ghost activates lights, and then a gate opens on the right.
That supports inspecting the missing scripted object response, but does not
identify its protocol semantics or prove the beam is the intended gate.

### 2026-09-11 01:46 PDT — bounded encounter-object response

Added `guardian_object.go` to decode the single observed C06 family-2 report
for `fc0e45a3:2:91`, schema `808005d9`. It retains field 1's nine-bit quantized
code (222 in hardware 1064) and the per-object sequence (4 hardware, 3 in live
W's matching report); it rejects other keys, extended/mixed shapes, truncation
and nonzero padding. After encounter entry and final wall acknowledgment,
the handler now responds once with reference 1065. Its effect is not yet
verified; run X tests timely delivery rather than W's late diagnostic.
Focused tests and `go test ./...` pass before building X.

The 1065 response's family-2 field 6 is a change set containing a type-38
value. Native dispatcher `0xe45744` reads two selectors using runtime handles
`808040f7` and `8080424e`; selectors 1/0 choose key schema `8080047d` and value
schema `808007b3`, using `0x289f30` / `0x289ec4`. This decodes a 32-bit value
`f61e7211` with an empty value schema. Its semantic command/name is unresolved.
The decoder prototype is isolated under ignored `.d1/guardian-decoder/`; the
main static decoder files were not modified. No guest-memory write was used
for this inspection.

### 2026-09-11 02:01 PDT — run X approach and response consumption

Fresh X completed deterministic setup and all thirteen measured approach hops
in 168.57 seconds. The route reports bubble verification only, not mission
completion. Live encounter-object response was sent at 01:56:28.729 after
C06 object 91 reported its quantized code. Within 0.5 seconds the client sent
two different object-91 state reports (frames 992/993), consistent with the
response being consumed. No later mission incident or gun acquisition yet.
Luna resumed the same fast/low conversation, with reference images from the
public IGN beta walkthrough (https://www.youtube.com/watch?v=ARpvybE2DH8,
6:48–7:02), to locate the stairs. Those downloaded video/images remain local
ignored research material. Repeated beam navigation still had negligible
measured displacement; apparent visual progress is not sufficient evidence.

Timing correction: hardware frame 1122 (C06 family 4 instance 0) is at
00:03:49.725836, whereas the grant-triggering mission incident 1199 is at
00:04:03.039131. Thus the former precedes the grant by about 13 seconds;
its interaction-like shape alone does not identify the gun pickup button.

### 2026-09-11 02:08 PDT — X bounded diagnostics; Y rendering trial

After stopping Luna, X received twelve common-field-5 counter-only updates,
ending at envelope/counter 1675/1286. No visible change or new incident was
observed. This does not identify that counter as the darkness cause. X after
these debug injections is diagnostic evidence only.

An exploratory relocation used the captured objective marker plus 0.4 m in Z:
`[392.126343,-773.446838,17.744603]`, yaw 1.57. This was not a previously
measured player pose and was not added to the main route. It settled at
`[392.125458,-773.446045,17.250298]`, emitted mission `29:34` and encounter
`29:103`, but the room stayed black. Three seconds of backward stick moved
and settled at `[392.122070,-777.332886,17.394026]`. No gun or later grant
was observed. Actor auto-discovery found two positional candidates here;
explicit previously verified actor `0x602c4110` matched the camera/root and
was used for read-only pose collection. That ambiguity remains unresolved.
Stopped owned RPCS3 PID 152624 and server PID 7696 before further host memory
pressure. Saved local marker-probe write evidence and grounded pose.

Run Y changes only emulator accuracy settings: Accurate RSX reservation
access, Strict Rendering Mode, Read Depth Buffer, Write Depth Buffer -> true.
Server unchanged from X. Original config saved inside the owned container as
`/root/.config/rpcs3/config.guardian-x-baseline.yml`; restore before ending
work unless the trial establishes a necessary setting. This is an A/B
rendering diagnostic, not a demonstrated fix. A public RPCS3 Wiki Destiny
lookup was unavailable (403); no title-specific recommendation was obtained.

### 2026-09-11 02:15 PDT — Y boundary and stage-table correction

Y's eleven-hop replay stopped at the boundary (`destination bubble not reached`,
157.79 s) with actor x=353.77. Two additional seconds of forward controller
input reached `[358.860779,-795.670044,13.061137]` and crossed the handoff.
The four accuracy settings did not clear the dark image. An ignored bounded
walking-ray helper now returns to a measured anchor between short controller
probes, recording displacement/height and images, to search for a missed turn.

Corrected a stale enum table in `notes/client-world-architecture-static-re.md`:
the actual bootflow string-pointer table begins at `0x012f7f00`, with pregame
at index 0. `activity:in_world` is pointer `0x012f7f90` / stage 36;
`activity:watch_video` is `0x012f7f94` / stage 37. Earlier listed late-stage
numbers were off by one. Live manager `+0x118/+0x128 = 36`, error zero, is
therefore normal in-world state and does not prove a movie overlay is active.
Read-only Ghidra and static ELF pointer inspection agree.

### 2026-09-11 02:20 PDT — found the actual stairs

Walking rays at x358.86 and x368.34 find a narrow corridor bounded north/south.
At measured `[376.856385,-795.669983,13.041027]`, walking right/south reaches
a red barrel at `[378.224426,-800.485474,13.000072]`. That barrel matches the
reference video's landmark beside the stairs. Returning to that measured pose,
facing east (yaw0.058766), and walking four seconds reaches
`[390.688568,-799.601318,15.562563]`: a real 2.56 m stair rise. Earlier straight
beam/pipe routes missed this right turn; they were not evidence of a blocked
scripted gate. The room still renders dark, so this does not establish correct
lighting. No debug packet injection in Y. Removed the bad beam-end hop and
added the two measured barrel/stair hops, pending replay. Luna resumed the same
fast/low conversation at the rising stairs with corrected directions.

### 2026-09-11 02:24 PDT — Y upper walkway, liveness stop

Luna reached the stair landing, turned left and climbed north past the glowing
red barrel, triggering `fc0e45a3:29:120` at 02:21:17.020. The visible white
objective diamond is ahead. Last measured pose is
`[392.034119,-790.765869,17.467211]`; forward at yaw1.277 was obstructed by the
right wall, so the planned next action was a left strafe. It was not sent:
the harness stopped when activity traffic became stale. All client traffic
last appeared around02:21:48; PINE still reported running and the image stayed
at the same corridor. This is not an observed disconnect event. Saved emulator
log tail and final pose, stopped the owned emulator/server, and restored the
four accuracy settings from the saved baseline. Those settings did not improve
the dark view. Added two measured upper-stair/walkway hops; replay pending.

### 2026-09-11 02:45 PDT — Z Ghost and lighting, AA integration

Z passed the 16-hop route (204.40 seconds). Live encounter29:120/121 at
02:33:10/12 released1069. Luna resumed the same fast/low chat and reached
mission29:37 at02:38:08, then29:34 at02:38:22. Measured catwalk positions
are now appended to the route (19 hops; AA replay pending). No button was
pressed for the following probes. Injected1111 yielded combined2:87/4:0
report1374;1117 yielded standalone4:0 report1404 identical to hardware1122.
Injected1123/1125, then scene rows1090/1103/1133/1136/1138/1143/1145/1147/1149.
The scene image visibly changed from black to lit red pipes, catwalk and
Fallen. This establishes missing server scene state for that darkness.

Z disconnected with baboon shortly afterward. The subsequent weapon-enable
probe returned sessions=0 for every event, so none of1095/1152/1157/1162/
1167/1180/1184/1194 in that probe reached the client. No pickup or grant.
The debug path does not share the normal response allocator; that is a
possible contributor, not an established disconnect cause. Stopped owned
RPCS3 and server10717. Baseline renderer settings retained.

Added a bounded relative Ghost scene schedule after live mission29:34.
It waits for the decoded4:0 completion before lights/pickup activation;
actual inventory grant still requires separate live mission29:35. The
schedule is deliberately documented as a capture reconstruction, not a
fully decoded world simulation. AA will validate without debug injection.
Removed local copyrighted walkthrough image references from tracked route.

### 2026-09-11 02:56 PDT — AA clean scene and two ordering/liveness faults

AA reached Ghost and all scripted phases without debug injection. The
standalone family4:0 acknowledgment was live frame885. Lights became visible;
no weapon grant occurred. During the final dwell, the actor disappeared and
Baboon returned. Controller manager +0x11c/+0x12c held0x68. This was not actor
candidate ambiguity: subsequent camera position was zero and no actor existed.

Both Z and AA had about20 seconds of server silence immediately before close.
AA's final scene reply was02:53:10.148; then dense C06 reports continued, with
no idle keepalive requests until02:53:30.904, when its reply was too late.
Added a two-second empty S05 status during active C06 traffic. It does not
interpret/echo unknown reports. AB will verify this suspected watchdog fix.

A separate capture clock fault: family29 auth schema80800463 is bool plus
biased32-bit value after the two-bit record header. Hardware1194 activates
29:35 at1732 in S05 sequence1733. AA compressed that packet to sequence1464
while retaining activation1732. Guardian effect serialization now preserves
captured sequence gaps as a monotonic lower bound, as admission fixtures
already did. This retains the clock domain of embedded activation frames.
The exact family29 semantics beyond this timing relationship remain partial.

Read-only follow-up: main frame1215 is not established as a weapon-ready
message. Its20-byte eb4b8439 child updates80801755 (nested character summary
field9), values622,187 and timestamp0x6a193a64. Removed the unused speculative
`guardian-weapon-ready` fixture name. It does not change equipment fields.

### 2026-09-11 03:12 PDT — AB coalesced acknowledgment; AC decoder

AB passed19 route hops (269.95s), but the scene stopped after ghost-response.
Both1111 and1117 became due in one client tick and were sent together.
AB921 consequently contains family2:87 plus the completed family4:0 state
(sequence1); no standalone acknowledgment followed. Added a bounded decoder
for this exact combined prefix, with optional short family1:77 prefix seen in
AA883, followed by the normal family4 decoder and original message padding.
It validates the prefix at its framed offset; it does not scan opaque payloads.
Truncation/changed-prefix tests pass. Generic DecodeStorySense remains strict.

AB did not disconnect while waiting. Two late debug probes resent only the
family4 initial/final rows to try to elicit a standalone report; they generated
no new C06 and did not advance the scene. No weapon granted. Stopped the owned
emulator and server12706. AC will test the combined decoder without probes.

### 2026-09-11 03:24 PDT — AC clean lit room and pickup objective

AC passed19 approach hops (268.77s) without debug injection. Combined Ghost
acknowledgment advanced the scene, pickup activation was sent03:21:22.561,
and the HUD visibly showed GRAB THE RIFLE. The lit room remained connected
for more than two minutes beyond the previous20-second failure. Recent
activity reply gaps stayed around2 seconds (observed maximum3.28 seconds).
No weapon grant while stationary at Ghost. Luna resumed the same fast/low
chat to find the crate; farther right turns are required from the chasm view.
The route description now explicitly distinguishes looking across the pipes
from following the player's own right-side catwalk. First gun remains pending.

Added verify_guardian_weapon.py for captured/live pickup incident -> Khvostov
publication -> optional read-only DB equip checks. It deliberately does not
claim shot/usability proof. Hardware capture, missing-cue, preexisting-item,
and malformed-incident tests pass.


### 2026-09-11 03:28 PDT — AC acquired and fired: requested endpoint achieved

Luna continued the same fast/low chat and walked along the right catwalk to
the blue-gray crate with the orange circular emblem. From measured pose
`[409.086731,-791.004089,17.452669]`, yaw5.549234, forward1.5seconds entered
mission sensor `992bb471:29:35` at03:25:14.208. No pickup button was pressed.
The server published Khvostov at03:25:14.219 and persisted primary equip.
The weapon became visible with25/184 ammunition. Luna then used R1 for0.2s;
independently reviewed screenshots show24/184 afterward. Connection remained
live beyond the prior watchdog window. No debug packet injection in AC.

Saved small durable evidence under
`captures/rpcs3/analysis/20260911-guardian-first-weapon/`. The grant checker
reports grant_verified=true but deliberately leaves its own usability flag
false; `demo-evidence.json` records the separate real-input/visual firing proof.
Executable manifest remains
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Stopped owned RPCS3 and server13481. Appended five measured pickup/fire hops
(total24); AD starts a fresh deterministic replay. Full mission is not attempted.


### 2026-09-11 03:44 PDT — AD fresh deterministic replay passed

AD used a new guardian-intro DB, deterministic title/character/cinematic setup,
and the complete 24-hop measured route. No visual driving or debug packet
injection. All hops passed in 337.09 seconds, including OCR of loaded ammo 25
at pickup and 24 after R1. Parent independently reviewed both screenshots.
Reserve ammo was 293 rather than AC's184; the route deliberately checks the
loaded magazine, not an unproven reserve initializer. Live pickup frame1157
at03:43:32.424 preceded grant frame1159 at03:43:32.437; read-only SQLite checks
confirmed the equipped primary. No disconnect during the route. Saved compact
`replay-*` proof under `captures/rpcs3/analysis/20260911-guardian-first-weapon/`.

Final checks: go test ./... passed; 17 focused Python tests passed (story routes,
actor control, capture reassembly and weapon evidence). The 24-hop route validates;
git diff --check is clean. No additional code edits after the tested AC build.
Stopped owned RPCS3 and AD server15202; retained ignored run evidence. Existing
unrelated notes/client-world-debug-tripwires.md changes were preserved.

### 2026-09-11 — Completion audit

The preceding goal turn was progress: it completed the fresh AD replay and
saved independent pickup/equip and firing evidence. Reopened the current AD
artifacts rather than relying on the completion summary:

- Loading: setup pose resolves camera mode 4 and the expected executable UUID;
  independently reviewed the in-world screenshot showing the intro car yard.
- Navigation/objectives: all 24 route steps completed; live server records
  show outside, inside, enemy introduction, encounter entry, rifle approach,
  Ghost acknowledgment, lighting and pickup activation in order. Bubble-only
  route checks alone are not the objective evidence.
- Pickup: reran the read-only wire/SQLite verifier. Live incident1157 precedes
  item publication1159; Khvostov is persisted and equipped as primary.
- Usability: the route captured 25 loaded rounds before R1 and24 afterward;
  independently reopened the final screenshot and confirmed the rifle/HUD.
  The acquisition-only verifier correctly keeps its usability flag false;
  the separate input and visual evidence establish firing.
- Reuse: the checked-in route file validates with24 measured hops. The fresh
  AD run used deterministic setup/replay; prior AC exploration used the same
  resumed Luna fast/low conversation. Commands and limitations are documented.

The full requested endpoint (intro loading and early objectives through the
first usable Khvostov) is demonstrated. Full mission completion was explicitly
excluded by the user. No required work remains for this goal.
