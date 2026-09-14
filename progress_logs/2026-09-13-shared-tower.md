# Two-client Tower admission investigation

Work in progress; two visible players have **not yet been demonstrated**.

The requested scope is two independent RPCN clients on A7950X, sharing one
v2 server and one client-hosted Tower. Host departure must retire the instance
and close every participant's parallel BAP streams, with no seamless migration.
Prior A7950X multiplayer implementation was not used.

## Isolated runtime

The local ignored run is `.d1/runlogs/multiplayer-20260913`. On A7950X the
owned runtime is `/dev/shm/d1-tower-pair-20260913`, Docker network
`d1-tower-pair-20260913`, clients `d1-tower-pair-{1,2}-20260913` at
172.30.13.11/.12, and `d1-tower-server-20260913` at .2, with .3 added to the
server's network namespace for alternate-source NAT replies. Config overlays
preserve the original emulator configuration. Each client has separate PINE,
Xvfb, writable cache, MAC address, and RPCN username. The custom protocol-30
RPCN service supplies `RPCS3_7KCJ0UIUcU` and the local-only `D1TowerGuest`.
No passwords or session keys belong in this log.

The game executable is `EBOOT.1.24.signon8443.signedmanifest.elf`, provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
The current client binary is the established Sep12 custom `/run/rpcs3`, copied
from the existing bubble runtime's `bin/rpcs3`; it includes the required
GDB/PINE/remote-pad changes. Vulkan, WCB/RCB and disabled ZCull occlusion
queries are enabled. Launch uses `D1_RPCS3_EAGER_DESCRIPTOR_UPDATES=1`.
The initial SignOn-to-BAP delay is about 65 seconds with this cached install.
Menu automation uses `tools/rpcs3_tower_setup.py`, with client 2 parked in
orbit until client 1 reaches Tower. Controller and inspection commands use
`tools/rpcs3ctl.py` inside each container.

The newer preview-nooutputs binary/reused-DB combination sometimes rendered
Tower at normal FPS while game simulation stopped at GPU fence 0x33e58000
(value 0xeeeeeeee; PPU wait PC 0x00616654). An older custom binary plus a fresh
DB allowed responsive movement. This changed two variables and does not
establish the renderer as the cause. No RPCS3 source was changed for this task.

## Ground truth and implementation findings

Durable minimized rows and their source attribution are in
`captures/ps3/analysis/20260913-multiplayer/`. The Sept11 214510 capture has
occupied-Tower connection 1 and a later solo-Tower connection 4. The July28
122404 capture supplies the host's peer-reservation exchange.

- The SignOn NAT probe response previously advertised a fixed captured public
  IP/port for every client. It now encodes the observed remote IPv4 endpoint
  with the capture's XOR mask. Distinct advertised endpoints enabled real
  bidirectional client-to-client UDP.
- Director subtype 1 can return the current host's live 60-byte Demonware
  security/address record and name. The guest then obtains the host's nonzero
  activity token through P2P and joins the existing activity BAP service.
- SA request 0x0c is u32 request/version, 5-bit count, then 40-byte identities.
  Retail mirrors an identity into membership slot 1 and changes the second
  trailing 20-bit mask from 1 to 3. This is a reservation mask, not a count.
- Membership uses twenty group records, forty bubble records and three
  trailing 20-bit masks. Full codecs round-trip the captured rows, including
  remote world-reference fields and the small opaque goal/load tails.
- Each participant's authority delta must update its own membership slot and
  be published to all activity streams. Bubble membership counts are masks,
  with per-slot version bytes, not scalar player counts.
- Entity allocation response 0x00 contains three 4096-bit pools. Initial grants
  contain 100 pool-0 IDs; the first allocation request usually asks for another
  251. An empty grant made the guest repeatedly ask for 250 IDs. A shared pool
  now allocates disjoint IDs after observing the host's earlier grants.
- Main activity-prep resources previously broadcast to every main connection,
  disrupting a second client waiting in orbit. Shared-Tower mode scopes the
  publication to the corresponding main stream.

The current admission binding requires a distinct network address per client;
it explicitly rejects ambiguous main-stream matches. It is not authenticated
account/session routing for arbitrary clients behind one NAT. Both clients
currently receive the same seeded Destiny account/character data despite their
different RPCN identities; per-account persistence remains a known limitation.

## Dynamic checkpoints

`bootstrap-stable`: host moved in Tower and admitted guest through real P2P.
Guest received shared membership but repeated allocation requests because the
prototype returned an empty allocation.

`entity-pool`: guest's allocation loop stopped; it requested Tower bubble 24,
reported loading state 4 and then current bubble 24. It remained in ship descent
and timed out after roughly 100 seconds, showing weasel. No guest C06 sensor
updates appeared, whereas retail sends one immediately after its post-load
scene refresh. Both BAP streams were responsive before the timeout.

`refresh-scene` is testing the missing request-refresh response: retail sends
another full scene after C11/C15 reports the loaded bubble, and repeats global
activity/world state with membership updates. The initial prototype sent only
the early scene and suppressed C11.

Focused NAT, membership, reservation, allocation and generation-lifetime tests
pass, including race checks. Live mutual visibility and host-retirement/rejoin
remain required before calling the requested demonstration complete.

### Later admission trials

`refresh-scene` still timed out after current bubble 24, without guest C06.
`bubble-host-mask` stalled at character selection before exercising admission.
The stall again showed fence pointer 0x1add068 -> 0x33e58000 -> 0xeeeeeeee,
with the cursor unresponsive despite a 30 FPS overlay. For the next run,
Accurate RSX reservation access and Disable FIFO Reordering were enabled in
both isolated client configurations. `ordered-mask` reached both admissions
but also timed out before guest C06. Its reservation publishes the third mask
as 1, inferred from the captured relationship between bubble hosts and that
mask; this correction alone did not fix spawning.

A stronger sensor difference was then identified. In the occupied Tower's full
S05 frame1291, family12 (`40aebf90`) sensors4/5/9 contain the character keys of
membership slots0/1/5. The solo snapshot contains only sensor4's character;
sensor5 is empty. The full 520-bit record puts the character key at bit112,
following the two record wrapper bits and fixed auth fields. Its auth schema is
808022a5, sense schema80802c30. Both share fixed state fields. The family15
common-activity snapshot additionally has a character-keyed array (three
characters in retail, one in the solo fixture). That array still needs live
multi-character modeling.

`player-binding` is the next trial: project player-sensor assignments from live
membership, publish the joining slot to the host, and include it in the guest's
full snapshots. This uses the existing solo initial player record, not an
assertion that ongoing multiplayer sensor mediation is finished. Requests are
now serialized per room, and departed guest streams are removed from fanout.
The host's early allocation requests also use the shared pool instead of
falling through the ordinal-based solo fixture path.

A nil-server guard found by the full BAP test suite was fixed. BAP, STUN, app,
and command tests pass; focused Tower tests also pass under the race detector.

### Player readiness, identity isolation, and further probes

`player-sense` still timed out before guest C06. Retail frame1335's player auth
record matches frame1291 exactly after replacing its first110 schema bits with
frame1317's client sense core. That correspondence has a byte-exact unit test
and minimized `player-readiness.json` evidence. Only the known 43-byte,
empty-adjustment/condition-array C06 shape is currently decoded.

An opt-in local Tower S05 probe allowed guest-only character binding changes
and a captured player-state variant during `binding-probe`; neither released
the spawn. Those experiments do not prove that duplicate character IDs are
harmless, particularly because later host updates can overwrite probes.

The prototype now scopes default DB selection to explicitly configured local
client-IP/account bindings. This is local harness routing, not authentication.
`clone_local_account.py` creates a distinct test profile and preserves inventory
references in an offline test DB. Shared membership/sensors are excluded from
per-recipient legacy resource-key projection. Roster selection, generated01f7
profile-gate account identity, and C0c bootstrap subscription all previously
assumed the original account; each was corrected. `account-bootstrap` brought
both accounts to orbit, but the guest Director showed no destination icons.
Its inputs remained responsive. `account-small` tests distinct IDs with an
offset confined to the low32 bits, to distinguish ID-layout assumptions from
other initialization differences. No conclusion about valid ID bit ranges yet.

Common activity schema808008d0 has a character vector at recordbit3/count5,
then 837-bit initial entries (808006e0) starting at bit8. A three-character
projection reproduces the occupied Tower frame1291 vector exactly. This is
now initialized from live membership alongside family12 player bindings;
`common-players.json` contains the minimized comparison record.

The menu analyzer now accepts nonzero C15 selectors. Its former zero-selector
restriction hid guest bubble updates in test output (it did not cause the
actual camera9 stall).

A first offline use of the September11 P2P keys authenticated100/100 selected
bdDTLS packets using the existing Murmur HMAC variant. The old IV heuristic
usually returned incoherent first blocks; those outputs are not valid complete
plaintext. Later CBC blocks are coherent. IV reconstruction remains underway.

### Distinct inventory keys and verified peer decryption

The empty guest Director was caused by inventory references retaining fixture
item keys after the cloned profile received distinct item keys. The clone now
records item-key aliases in its character progression metadata, and the local
resource projection applies those aliases. `account-aliases` reached the real
peer reservation and activity join. That join was rejected because the legacy
membership fixture rewrite retained account/character identity fields. The
shared admission path now takes the complete 40-byte identity from live C03
schema bytes12..51, matching the C0c reservation except for its final nonce.

A separate omission was found in the earlier `binding-probe` run: host activity
C06 frame377 reports family12 player sensor5 (the guest), but the handler only
accepted sensor4 for that sender. The world host may now report active player
slots; ordinary clients remain restricted to their own slot. This correction
still needs live spawn verification.

Static RE of bdDTLSData::getIV (0x00b5a7a0), serialize (0x00b5a97c), and the
sequence-number constructor showed the IV is Tiger(sequenceLE32 || wire tag2),
truncated to16 bytes. AES-CBC padding consists of byte1. The new strict offline
`d1-p2p-decode` command authenticated and decrypted2850/2850 data packets in the
initial September11 Tower window, including their padding. The old heuristic
usually selected the wrong IV and must not be trusted for initial CBC blocks.
The decoder never emits cipher/HMAC keys. Sequence wrap reconstruction and
other framing variants are not implemented; the tested window needs neither.

### Both players spawned; remote appearance lookup

`account-live-identity` brought both distinct profiles to a following camera in
Tower Plaza. Guest C06 frame461 used player sensor5. Moving the guest forward
with a 2.5-second stick input moved its shimmering placeholder in the host's
view, while the host remained still. This proves peer movement reached the
other client, but is not yet a finished visible-character demonstration.

Main BAP identity lookup was still hardcoded to self: host frame331 asked for
D1TowerGuest, and frame332 incorrectly answered the host's account key. The
reverse lookup in338/339 had the same defect. Retail frame589/591 maps a batch
of two online names to two account IDs, then C0c subscribes to each peer's public
page0 and page2. Frames612/613/615/619 deliver full public snapshots with account
link and character-state rows. Private inventory is page4 and is not part of
that exchange.

The local harness now learns the initial self-lookup online name for each
IP-bound DB account, resolves subsequent peer batches, and serves projected
public pages0/2 on peer subscription. Sparse public child updates are retained
in wire order after the latest full snapshot; private pages are excluded. The
outbound path explicitly bypasses self-projection for another account's public
snapshot. `account-public-profile` tests this path.

### Reverse visibility remains unresolved

`account-public-profile` shows the guest as a fully rendered character with
D1TowerGuest label on the host, following guest movement. The guest's reverse
view still lacks the host and host NPCs. Both clients stayed connected for
several minutes. Do not treat one-way visible movement as mutual visibility.

The next diagnostic uses the existing reviewed local P2P key logger on the
guest, added atop the verified network-patched ELF. Provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.local-p2p-keylog-20260913.patches.json`.
The first attempt put the ELF outside USRDIR, losing game metadata; it was
corrected before testing. `account-keys-keylog` subsequently hit the existing
host RSX fence stall at0x01add068 ->0x33e58004 ->0xeeeeeeee during arrival.
A diagnostic write of0 to that fence word was attempted to release it. This is
not a server fix or a normal launch requirement, and a clean final demo must
be distinguished from this diagnostic run.

### Live replication inspection (account-keys2-keylog)

Both clients reached Tower without a fence-memory write. Guest uses the local
P2P key logger manifest recorded above; the host uses the original server ELF.
Strict authenticated decoding succeeded for all 2,512 packets in the sampled
live UDP window (the `any` interface capture duplicates bridge packets).
Both domain-0 replication views reached current/requested phase 5, ID 0,
ready/high-ready, failure 0, with matching signature hashes. Domains 1/2 had
no peer views. This rules out the previously hypothesized view rejection in
this run, but does not establish successful entity replication.

A precise guest yaw of 4.689 radians aimed at the host's observed position;
the host remained absent. Host actor position was approximately
(-0.439, -42.504, -1.365), guest (-0.240, -34.136, -0.933).
The global replication entity pool held 60 records on the host and only five
on the guest. Guest records use entity slots 352..356 (its own local actor).
The host additionally holds those guest slots. This narrows the remaining
failure to propagation/materialization of pre-existing host entities.

### Receive probe prepared; host resource stall

The entity owner object is domain base +0x13c. Its +0x5c table has 12,288
six-byte entity-slot entries; the allocation bitmap at owner+0x12c68 matches
the 60/5 record counts. Local entity lifecycle auxiliaries have peer bit0 set
on both clients, showing the host's old entities are selected for that peer.
This still does not prove their payloads are accepted on the guest.

Prepared `EBOOT.local-receive-probe.elf`, extending the existing key logger's
unused zero padding, with manifest
`progress_logs/patch_manifests/rpcs3/EBOOT.local-receive-probe-20260913.patches.json`.
It records native replication decoder header/body results, decoder object and
stage, stream header, and final return counts at 0xd00/0xd80/0xdc0/0xdf0.
Hooks at 0x8f2d74, 0x8f2dcc, 0x8f3204 preserve displaced instructions and
CR/XER/LR; trampolines were disassembled. **Not run yet.** This is a diagnostic
artifact, not a validated client fix or final-demo build.

A7950X became intermittently inaccessible over SSH. A brief successful probe
showed 61GiB of 61GiB RAM used, only 319MiB available, no swap, and /dev/shm
using 14GiB. Root had 13GiB available. Our two RPCS3 processes were the top
CPU consumers; attempts to stop them through rpcs3ctl then blocked during SSH
banner exchange. User was asked to check/recover the console. A3950X is
reachable but has no NVIDIA kernel module for its running 6.8.0-101 kernel;
its RTX2060 SUPER is present on PCI, and nvidia-smi cannot initialize.

Local server hardening in parallel: shared broadcasts now bound peer writer
acknowledgement to five seconds and retire the failed destination's streams,
without blaming the healthy event sender. Departed guest slots clear active
and reserved masks, sensor bindings, and bubble presence. The activity loop
publishes queued removals in order. Entity allocations remain reserved until
the world generation is retired; safe slot ownership recycling is not yet
implemented. Focused Tower/public-profile race tests pass (6.892s); BAP/DB/STUN
suite passed before this final lifecycle tightening.

A3950X fallback preparation: installed only the three missing packages
`linux-modules-nvidia-535-6.8.0-101-generic`,
`linux-objects-nvidia-535-6.8.0-101-generic`, and
`linux-signatures-nvidia-6.8.0-101-generic`, pinning existing
`nvidia-kernel-common-535` and `nvidia-kernel-source-535` to
535.288.01-0ubuntu0.24.04.1. No userspace driver upgrade or reboot was needed.
Loaded `nvidia` and `nvidia_uvm`; nvidia-smi now reports RTX2060 SUPER, 8192MiB,
driver535.288.01. No RPCS3 or server was started there yet.

### Dropped host identity revision before admission

The saved live BAP trace exposes an actual stale-state bug independently of
future runtime probes: host C15 frame339 sends identity field7=0x80000002,
following guest reservation frame338. Guest admission frame371 still contains
host field7=0x80000001. At that instant there is only one activity stream, so
the shared handler falls through to the solo bubble/fixture handlers, which
ignore this identity-only delta. The shared snapshot consequently advertises
an obsolete host revision.

Fixed by registering the host stream when the shared world is initialized and
mirroring identity-only updates from an already-loaded solo host, before any
guest has joined. Initial bootstrap remains on its existing path: its first
full C15 also triggers required sensor initialization rows. The focused
`TestTowerHostIdentityUpdateBeforeGuestAdmission` checks both the response and
the preserved shared snapshot/bubble. Whether this fixes the missing host
entities remains **unverified pending A7950X recovery**.

### A3950X isolated fallback

A7950X continued to answer ping but timed out during SSH banner exchange, so
prepared the complete fallback under `/home/nickgregory/d1-tower-pair-20260913`
on A3950X. This does not reuse its old multiplayer work. Copied the Mac custom
RPCS3 source snapshot at 8c36f4a6, built with GCC13 and the CI image's LLVM19.1.7.
Restored only NP handler/requests/rpcn_client and headless_application.cpp to
that HEAD in the isolated Linux snapshot: the former omit local fake NP/social
experiments and retain protocol30; the latter omits Mac-only headless window
code that does not compile against Xlib. GDB/PINE/controller and graphics
changes remain in the build. No Mac source files were changed.

Runtime image derives from local official RPCS3 CI image 04f6ff76fcc5, with
Xvfb, matchbox, Python/Pillow/YAML, OCR and capture tools. NVIDIA container
injection supplied driver libraries but no Vulkan ICD JSON; copied the host's
nvidia_icd.json into each container. Each emulator has a 14GiB hard memory
limit, 12 CPU limit, and 1GiB /dev/shm; persistent assets/cache are on disk.
The first launch inherited Mac interpreter settings; changed both CPU decoders
to LLVM and disabled verbose inherited log channel overrides before the live
join trial. Original network-only ELF on host, receive-marker ELF on guest.

Built official RipleyTom/rpcn at parent of 2743dd4 (protocol30) and ran it only
on the isolated bridge, with the diagnostic localhost port bound to127.0.0.1.
Email validation/sending is disabled. Created RPCS3_7KCJ0UIUcU and D1TowerGuest
via its native Create request, using existing locally stored credential data;
both authenticated. Credentials and local server databases remain ignored.
The D1 server and client bridge addresses match the earlier172.30.13.x layout.
Latest `go test ./...` passes, including the host revision change.

The first receive-probe artifact is invalid: its scratch addresses were written
as absolute low addresses rather than offsets within the established marker
buffer. PINE rejected reads at0xd00. Stopped that guest while still outside the
Tower, before it could execute the receive hook. **Do not run the first
receive-probe manifest.** Prepared corrected
`progress_logs/patch_manifests/rpcs3/EBOOT.local-receive-probe2-20260913.patches.json`:
base0x01a72f60, scratch0x01a73c60..0x01a73d58, with volatile r12 as address base.
Baseline PINE reads confirm the scratch buffer is mapped and initially zero.
The corrected probe has not been run yet. Both clients instead use the clean
network-only ELF for the first fallback visibility test.

Disabled global LLVM Precompilation in both isolated containers, which otherwise
precompiled every extra ELF variant in USRDIR. Main PPU/SPU decoders remain LLVM.
Copied the completed host's original-ELF code cache into the stopped guest's
matching cache folder before its clean launch. No code or game-state patch was
used for this cache reuse. Both clients reached character selection; the host
needed an extra ordinary stick pulse because the initial shader compilation
reduced the effective movement of the timed menu input.

### Clean fallback join and successful receive decoding

Both clean clients reached Tower on A3950X. Host C15 frame502 sends field7=2;
guest admission frame534 correctly contains host field7=2. The stale revision
fix is dynamically verified but **does not fix visibility**: host entity pool
has60 records, guest only5; guest screenshot still lacks the host. Moving the
host forward through ordinary stick input changed camera position from roughly
(0.10,-44.83,0.42) to(0.15,-42.36,0.43), without making it appear on the guest.

Stopped guest for the corrected receive probe. Host then showed Weasel about22s
later (23:37:23UTC), closing main and world streams. No peer writer timeout was
logged. Guest-only departure therefore still needs runtime investigation; do
not claim that reset/rejoin behavior is demonstrated. Restarted the original
host and joined it with the corrected diagnostic guest. Both reached Tower.

Corrected probe now records1384 successful native batch-decoder returns, no
nonzero returns, matching expected/received world headers, and no diagnostic
failure string. Domain0 only, same ready phase5/ID0 as before. Decoder manager
0x30691cb8 (decimal812196024); class2 entity decoder object0x306d9550 has
header method0x8ed79c, commit0x8ed864, body0x8ed8a0. The four body methods are
0x8f134c,0x8dd104,0x8ed8a0,0x8f1c38. This rules out batch rejection in the
observed window; next inspect what entity records the sender includes and
whether entity decoder silently filters them. Scratch probes remain diagnostic,
and a final demonstration must run the clean network-only ELF.

Correction: decimal812196024 is **0x306920b8**, not0x30691cb8.

Explicit host-stop test at23:47:19UTC: stopping container1 RPCS3 caused the
server to retire main-9's Tower and close3 parallel streams (the other host
stream and both guest streams). Saved a guest screenshot during the resulting
black/error transition; it was taken before the final error text rendered.
This confirms transport teardown, not yet full UI recovery/new-host success.
Now running the reusable `rpcs3_shared_tower_setup.py` with container2 first:
D1TowerGuest should create the next world, and container1 should join it.
Container2 uses the clean ELF; container1 uses receive-probe3, which adds the
four per-class decoded-record counts at marker offsets0xe00..0xe0c and total
records at0xe10. Manifest:
`progress_logs/patch_manifests/rpcs3/EBOOT.local-receive-probe3-20260913.patches.json`.
New instructions were disassembled; the probes preserve displaced operations.

### 2026-09-13 17:08 PDT: entity-recipient mask isolated

The reversed-role run succeeded in loading both players: container2
(D1TowerGuest) became a new authoritative world and container1 joined it. The
same one-way visibility followed the world/guest roles. Correction to the
previous screenshot description: `host-departure-reset.png` actually shows
Weasel; the explicit host-stop did reset the guest UI as well as its streams.

Receive-probe3 sampled 29,014 times through admission; class2 entity record
count stayed zero, while the other classes produced records and native batch
returns succeeded. Static RE found queued host entity records (55) but disabled
send gating at entity-codec+6. The constructor at8eb8b8 initializes the byte;
selector8ec460, has-work8ebe44, and priority-update8ec1a8 all require it.
The codec is embedded at view+0x60. Setter92ce90 enables view+0x66, called by
91ffa4 using predicate1dabd0. That predicate reads membership+0x5030's bit for
the destination peer. The third S0b mask is therefore an entity-recipient mask,
not a mask of clients hosting bubble simulation as the prototype assumed.
Clearing an enabled recipient causes91ffa4 to destroy the view.

Live values in both clients: membership0x33baa108, masks at+5028/+502c/+5030
were3,3,1. Host codec0x306d9550 had word+4=01010000; guest01010100. A direct
codec-byte poke was immediately overwritten as the view was recreated. At
approximately00:05UTC Sep14, writing the host's membership mask at0x33baf138
from1 to3 enabled the gate normally, drained the host's entity queue, produced
13 class2 records in a sampled guest batch, and made D1TowerGuest visible on
the guest's screenshot. The discarded diagnostic session was then stopped.
This is causal evidence, not the final clean-client demonstration.

Server fix latches entity recipients when an admitted member requests/has a
bubble, broadcasts the changed third mask, and clears it on departure. A mere
reservation is not sufficient. This matches solo hardware frames24462/24467
(first bubble request followed by mask0->1) in20260911-214510. The occupied
Tower excerpt does not establish the exact retail timing for every guest;
our timing remains a minimal local-server policy grounded in the native gate.
Focused tests verify a non-owner guest's requested bubble enables bit1 in the
actual emitted membership, preserves bit0, excludes reserved-only bit2, and
keeps the gate latched through transient empty authority until departure.

Clean-client restart uses the original network-only ELF on both clients and
server binary with the recipient-mask fix. Standalone Qt initially exited
because the launch helper omitted `/usr/plugins/platforms`; started both with
that environment while the harness was still waiting, then added
`--qt-plugin-path` plus early process-exit detection to the reusable helper.
No diagnostic ELF or memory writes in this clean run. Local RPCN source is
`dc851bf5c7d4007001023c210d595bbd5eace262` (protocol30), built from the official
RipleyTom/rpcn repo. Full `go test ./...` and focused Tower/Public race tests
pass after the mask fix.

### 2026-09-13 17:16 PDT: clean mutual visibility demonstrated

The clean pair reached Tower at00:13:53UTC. Container1/RPCS3_7KCJ0UIUcU was
world host (main-1/activity-3); container2/D1TowerGuest joined
(main-2/activity-4). Both used the normal network-only ELF, with no diagnostic
hooks or memory writes. The server enabled the host's entity-send gate normally.
Paired screenshots show named avatars in both directions, and ordinary stick
movement, waving, and dancing replicated to the other display. Small evidence
is tracked at `captures/rpcs3/20260913-shared-tower/`.

Recorded both displays concurrently for145.1 seconds, video only, using
`tools/rpcs3_recording.py`. Inputs after arrival: host left stick(.8,-.8)3s,
D-pad Up; guest left stick(0,-1)4s, D-pad Right; guest right stick(1,0)1.4s;
host D-pad Right; guest right stick(1,0)3.5s; host left stick(-1,0)2s,
D-pad Up. Both waves and dances were visible. No teleport or pose write.
Measured camera anchors before movement: host(0.0964,-44.8276,0.4158),
guest(5.2148,-46.5403,0.4158). These are following-camera positions, not
asserted player-actor coordinates. Pair runs around11–13FPS on the2060Super.

At00:16:12.521UTC, stopping host RPCS3 retired the room and closed all3
remaining streams at the same timestamp. Guest showed Weasel. Dismissed with
Circle; guest returned to title. Kept that emulator process alive and began
reconnecting it as the first client of the next generation. Restarted only
the stopped original host as the future guest. Server remains the same process
and database across this generation test.

### 2026-09-13 17:35 PDT: replacement host verified, demo finalized, cleanup

The original guest remained in its existing emulator process, dismissed Weasel,
and reconnected to the same server process and database. D1TowerGuest became
world host at 00:19:12.675 UTC (main-5/activity-7). The restarted original player
joined at 00:20:46.205 UTC (main-6/activity-8). Both reached the Tower and saw
each other's named avatars again, with roles reversed. This verifies retirement,
clean reconnect, new authority selection and subsequent admission without
seamless migration. Durable paired screenshots and the generation identities
are in `captures/rpcs3/20260913-shared-tower/verification.json`.

The successful first-generation recordings were combined into a labeled,
side-by-side demo, world host left and joining player right. Local viewing copy:
[shared-tower-demo.mp4](../.d1/runlogs/multiplayer-20260913/shared-tower-demo.mp4).
This ignored movie is a local deliverable, not a durable documentation
prerequisite; the tracked screenshots and verification record preserve the
essential result. It is 137.167 seconds, 2560x768, 30 FPS, 27,258,584 bytes,
video only. Actual game rendering was around 11–13 FPS on the RTX 2060 SUPER.
The first eight seconds of each synchronized source were trimmed. Both source
recordings were successful; failed composite attempts were overwritten. FFprobe
and a full FFmpeg decode passed, and a review frame shows both named players
and the shared dance notification.

An additional, separate guest-only departure test failed: stopping the guest
at 00:22:49.579 UTC removed its membership and closed its other stream, but the
surviving host showed Weasel at 00:23:12.238 UTC, 22.659 seconds later. The host
sent C0x12c at 00:22:55.328 UTC and received the legacy captured S0x12d fallback.
The departure path currently publishes membership removal without explicitly
clearing the common player sensor vector; that and the legacy activity-state
fallback are leads, not proven causes. No speculative fix was added. This
limitation is recorded separately from the successful requested host-loss and
replacement-world tests.

The clean final server log, traces and peer pcap were copied into the ignored
local run directory. Both owned RPCS3 processes, both client containers, the
server container, local RPCN container and tcpdump were stopped on A3950X.
The unrelated Palworld container was left running. A7950X still times out during
SSH banner exchange at 192.168.1.9, so stopping the earlier owned containers
there could not be verified. A3950X was the authorized fallback for the final
demonstration; no emulator ran on this Mac.

Validation after the recipient-mask fix: full `go test ./...`, focused
Tower/Public race tests, Python syntax checks for the launch and read-only
replication helpers, and `git diff --check` passed. No later Go changes were
made. The implementation and evidence remain in the working tree, uncommitted.
