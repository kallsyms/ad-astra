# Tower guest teardown and seamless world migration

Continuation of the shared Tower demonstration. Work in progress; no live
continuity claim yet.

## Capture discovery

The keyed public-zone capture `captures/ps3/traffic/20260911-214510/` contains
both a peer loss and a world-host change. Its full P2P stream authenticated and
decrypted 13,659/13,659 data packets with `v2/cmd/d1-p2p-decode`; four directional
streams (two peers). No additional `d1-p2p-keys.bin` was found in the tracked
capture tree. Older BAP captures remain useful for control-plane comparisons.

Tower connection 1: C23 connectivity failure frame 1797, followed by S2a epoch
advances 2054/2084, S0b clearing slot 1 authority at 2084, reservation removal
2086, S1b reset (query 26), C1c ack, S1d query, C1e per-bubble/C1f aggregate
reports, S17 claims at 2159/2161 and C1a/S18 purge. All claim bits are outside
that survivor's C1f owned mask. This is peer/bubble authority loss; the world
owner remains slot 5.

Tower connection 2: world host slot 5 disappears at frame 15865, with S2a and
S1b query 30. S0b frame 15889 changes Owner from `280dfc8a4cbe0000` to the local
PS3 `00248d7586d40000`, membership Groups from 2 to 3, and local slot 0 identity
role from 2 to 3. The same activity TCP stream continues. S17 frames 15910/15912
claim 54 and 304 slots outside the local C1f ownership mask; the client requests
purging only 5 of the first 54, retaining the rest. That is a concrete world-host
migration reference rather than a new activity launch. Successful control-plane
migration does not by itself prove every later bubble loads correctly.

Headless Ghidra/native codec: S2a uses schema 80800adc, an 8-bit epoch followed
by a boolean failure flag. e2f390 forwards it through 12f368 -> interface slot
1a8 -> 2fcdb4 -> 92bf40, which queues activity event 0x16. S1b/S1d carry biased
signed32 query IDs (schemas 80800d31/80800b09). Live reads identify these schemas;
no memory writes or diagnostic ELF used for the new trials.

## Teardown investigation

The earlier reversed-role guest-departure trace contains selector 2 keepalive
requests after guest removal. Shared dispatch used `len(streams)>1`, so it fell
back to the solo handler; that rejects every nonzero selector. No S05 keepalive
responses followed, matching the 22.66-second timeout. Added a persistent managed
flag after peer admission so the final survivor continues shared dispatch, with
a regression test using selector 2. Added epoch advancement before membership
withdrawal as a separate capture-backed teardown step; live necessity still
under test.

A cold trial on A3950X uncovered two setup issues: stale Xvfb locks after
container restart, and timed controller input missing the Launch button at the
current frame rate. Removed only dead display locks and restarted Xvfb; added a
controller cursor correction to the Tower menu script. No local Mac emulator.
A slow solo load also delivered captured sensor sequence 100 after keepalive
sequence 130. The shared-Tower response projection now keeps these non-map
sensor sequences monotonic; this is under live verification.

Current local evidence/work directory: `.d1/runlogs/tower-continuity-20260913/`.
Bulk traces and transport plaintext stay ignored. Durable minimal capture
extracts and final validation results will be added after live tests.

### 2026-09-13 19:18 PDT: bootstrap and admission corrections

The first migration-pair trial failed before any guest joined. Solo C15 state4
was followed by a21-second gap with no S05 after the finite C0f fixture rows
ran out. The existing live Tower handler was gated on `active`, which becomes
true only after the following-camera current-bubble report. Added a fallback
keepalive after fixture resolution for a bound shared-Tower bootstrap; this
preserves fixture side effects and answers otherwise suppressed requests.
The next attempt reached camera0 in Tower; guest launch is underway.

An earlier guest admission failed because C03 arrived after Director approval
without a C0c reservation. The server now admits that already-approved main
into a free non-host slot using its live identity; reserved joins still match
by identity. Slot0 is reusable after migration, rather than assuming host0.

Added `tower_retail_recovery_test.go` against the minimal hardware extracts:
reset/query correlation, claim masks disjoint from survivor ownership, purge
subset of claimed entities, and decoded new world owner/role/generation.
Full Go tests and focused Tower/Public race tests passed. Live teardown and
migration remain pending at this point.

### 2026-09-13 19:22 PDT: duplicate emulator identity found

The accepted guest stayed in fly-in; the host had no native peer view, while
the guest created several unready views. C03 from both clients used the same
platform/MAC identity `ee8d494098e50000`. Both overlaid configs had reverted to
`Derive MAC from PSID: true` with the same copied PSID, unlike the successful
prior run's distinct random MACs. This explains the missing C0c reservation;
the inference that public joins require an unreserved fallback was invalid.
Removed that fallback and restored `network --derive-mac-from-psid false`
through rpcs3ctl in both containers after stopping them. Kept slot0 reservation
reuse for migration. Restarted the pair and same configured server binary.
Failed trial video explicitly discarded. No console-private identifiers were
written to tracked evidence.

### 2026-09-13 19:32 PDT: guest-only departure verified

With distinct emulator identities, native C0c reservation and C03 admission
worked normally. Both players reached Tower with named avatars. Stopped only
container2 at02:30:02UTC; surviving container1/main-2/activity-3 completed
S2a -> S0b/player-clear -> S1b/C1c/S1d/C1e/C1f -> S17/C1a/S18. It remained
in camera0, accepted movement and emote inputs, and kept the same activity
connection beyond140 seconds. The captured check counted55 client keepalives
and58 S05 updates after departure. No diagnostic ELF or memory writes.

Durable evidence: `captures/rpcs3/20260913-continuity/guest-departure.json`,
before/after screenshots in that directory. Local video:
`.d1/runlogs/tower-continuity-20260913/guest-departure.mp4` (successful trial;
failed duplicate-MAC trial video was deleted). Guest rejoin underway, leaving
host/server processes untouched. Added `--join-existing` to the pair harness
for one-client deterministic rejoin tests.

### 2026-09-13 19:40 PDT: rejoin requires complete authority teardown

Guest-only loss remained stable, but two attempts to rejoin that surviving
host produced Cloudberry before C0c/C03. A bounded bridge capture saw412 UDP
packets exchanged in both directions during the retry, so this was beyond
basic UDP reachability. The host's native peer revision rose while negotiating
then fell after rejection; its activity TCP and following camera stayed alive.

Compared departure S0b to hardware frame15865: our delta only cleared role0
and the40-byte identity. Retail additionally clears the debug identity, peer
owner, current/requested bubble refs and flags/state, and sets revision words
to biased invalid0x7fffffff and identity5 toUINT64_MAX. Added the exact typed
`clearedTowerAuthority()` delta, with a regression comparing the decoded retail
record using DeepEqual. Restarted a clean pair with that change. Rejoin/migration
validation pending; no claim that Cloudberry is fixed yet.

### 2026-09-13 19:52 PDT: live world-host promotion

Fresh full-clear pair arrived with mutual named-avatar visibility. Stopped
original host container1 at02:49:17UTC. Only its main/activity streams closed.
The server promoted container2/main-1/activity-4 in slot1, generation1->2, on
its next activity request at02:49:18.603. The survivor acknowledged role3 and
its own platform owner at02:49:27.394 (C15), completed query/claim/purge, and
started emitting the authoritative sensor updates. Its original activity TCP
connection remained alive with camera0 and responsive controller movement.

C1f reported351 owned IDs. S17 claimed352 abandoned IDs; C1a purged302,
retaining50 old-host entities. A146-second check saw53 client keepalives.
Durable evidence: `captures/rpcs3/20260913-continuity/host-migration.json` and
before/after screenshots. No diagnostic ELF or memory writes. The original
player is now relaunching to verify joining the promoted host; that admission
check remains pending. Migration video is still recording on the survivor.

### 2026-09-13 20:04 PDT: joining an advanced epoch

The promoted host accepted a reservation and admitted the returning client to
slot0; the guest reached camera0. However, neither peer rendered the other.
Native replication views cycled phase4/IDs6..7 with high_ready=false and queued
entities, instead of stable phase5. The promoted host had entity epoch3, while
our join result still initialized every guest with the solo fixture's epoch0.

Resolved runtime descriptor18dedd8 ->1aabd80 ->80800a58 and decoded the retail
398-byte S04. Root field7 is8 bits at bit0xbf2. September11 frame658 initializes
0x6b, followed by S2a0x6c; frame13167 initializes0x7b, followed by S2a0x7c.
New Tower guests now inherit the world host's current epoch in S04 and server
session state. The unchanged server-only tails and expected epochs are in
`captures/ps3/analysis/20260913-continuity/join-result-epochs.json`; the regression
checks the offset and that all unrelated bits are preserved. Failed migration
video was discarded; screenshots/trace summaries still preserve the successful
host-role promotion separately from the failed post-migration replication.
A fresh pair is running with the epoch fix for the clean end-to-end retest.

### 2026-09-13 20:29 PDT: epoch fix restores post-migration replication

The clean epoch-fix pair reproduced host loss at03:12:23UTC and promoted
container2/activity-4 in slot1, generation2. The survivor remained in-world
on its original activity connection3. The original player relaunched and
joined as slot0 at03:16:13, receiving S04 epoch3. Both native views reached
stable phase5/high_ready with entity sending enabled; both named avatars were
visible with controller movement. The previous epoch-zero replication loop
is resolved. Screenshots and native view snapshots are in
`captures/rpcs3/20260913-continuity/` (`promoted-sees-returned.png`,
`returned-sees-promoted.png`, `after-migration-client*-views.json`).

The successful survivor-view recording is local:
`.d1/runlogs/tower-continuity-20260913/host-migration-and-rejoin.mp4`.
Its original host stop is about51 seconds from the beginning. The survivor
never returns to orbit/title; the returning player appears later in the same
world. The recording is video-only and reflects the A3950X two-client frame
rate. Earlier failed-trial videos were deleted.

Stopped the returned guest again at03:26:14UTC, leaving the promoted host and
server untouched. The survivor has already passed100 seconds/45 keepalives;
repeat guest rejoin is underway. No diagnostic ELF or memory writes; baseline
patch provenance remains
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

### 2026-09-13 20:39 PDT: second reservation-release delta

Repeat guest rejoin timed out before C0c despite native peer negotiation
raising/lowering the host's identity field7. Host activity remained healthy.
Thus full invalidation alone did not resolve guest departure/rejoin; the first
post-migration join remains a separate successful result.

Expanded the retail departure comparison beyond the minimized reset/query
window. S0b frame2086 follows invalidation2084 and S1b, clearing reserved bit1
and its40-byte identity, but also changing identity5 UINT64_MAX->0,
identity6/7 biased-invalid0x7fffffff->biased-zero0x80000000, restoring zero
bubble references and default goal state. Our single clear left invalid
sentinels in a supposedly reusable empty slot. Implemented separate
invalidation and release deltas, with reservation retained through the first.
Added `reservation-release.json` and exact decoded-authority comparison plus
an emitted-order regression. Fresh pair started for live validation; not yet
claiming this fixes repeated admission.

### 2026-09-13 20:57 PDT: native reservation cache requires C0d

The two immediate deltas still timed out before a new C0c. Traced native
sender273f5c to caller33b844. It suppresses reservations already found by
275690 in the selected-account MAC cache at+644c/+6450 (10-byte entries).
271174 inserts entries with both flags zero. 2758a8 removes an entry only if
its release-sent flag(+9) is set AND its reserved membership bit is absent.
The caller sends C0d through274154 for a reserved identity whose native peer
is gone, then marks that release-sent flag through27570c.

Our eager reservation clear skipped that entire release request. Read-only
PINE confirmed both self and departed guest still present with flags[0,0]
after failed rejoin (`stale-native-reservations.json` under the local run).
No memory writes. Thus the delayed Weasel and failed rejoin have separate
causes: keepalive dispatch and prematurely clearing the reservation mask.

Changed teardown to retain the departed identity/reserved bit until the
world host sends C0d. That request's native schema is16 bytes: sequence,
timestamp, MAC8 (retail frame15953). Only then emit the empty-slot delta.
Added release-request capture, duplicate-release/connected-mask tests, and
adjusted departure expectations to distinguish connected from reserved.
Restarted the final validation pair after correcting the request's
Body+Trailer schema framing in the focused test.

### 2026-09-13 21:06 PDT: native release/cache removal verified

Final C0d-driven pair reached Tower. Stopped guest container2 at04:05:05.392UTC.
Host container1/activity-3 retained activity connection2 and camera0. Native
C0d arrived at04:05:37.125 (31.73 seconds later), identifying guest MAC
1ac6fca434af0000. The server released its reservation, and read-only PINE
showed the native cache count fall2->1, retaining only self. This directly
confirms the mechanism that failed in both eager-clear variants. Before/after
cache snapshots are tracked in `captures/rpcs3/20260913-continuity/`.
Guest rejoin is now underway without restarting the host or server.

### 2026-09-13 21:14 PDT: guest rejoin and final host promotion

Guest rejoin succeeded: native C0c at04:08:13.084UTC, S04 at04:08:15.054 with
epoch3, reused slot1 and new activity connection5. Both native views reached
phase5/high_ready; named avatars were visible in both directions after
controller movement. Host had remained on activity connection2 since initial
load. `guest-rejoin.json`, `ack-host-sees-rejoin.png` and
`ack-guest-sees-host.png` are tracked under the continuity evidence directory.

Stopped original host at04:12:17.479UTC on the same server build/process.
Promoted the returned guest (activity-6, connection5) in slot1/generation2.
Its camera remained0 and movement/emote inputs worked. It reported351 owned
IDs, was offered703 abandoned allocated IDs, purged653 and retained50. It
sent C0d for the departed original host at04:12:27.916, and its native cache
retained only self. Original player is now relaunching to join the promoted
host. A final survivor-view video is recording; no memory writes or diagnostic
ELF throughout this run.

### 2026-09-13 21:18 PDT: final continuity demonstration complete

The original player joined the promoted host at04:15:28.513UTC, reusing slot0
and receiving S04 epoch6. Both native views settled at phase5/high_ready with
entity sending enabled. Paired screenshots show both named avatars again,
with controller movement and emote visible. The promoted host retained its
original connection5 beyond263 seconds/105 keepalives after original-host
termination. Final durable proof is
`captures/rpcs3/20260913-continuity/verification.json`, paired
`final-guest-sees-promoted.png` / `final-promoted-sees-guest.png`, plus
`ack-after-migration.png`. This same server process/build covered initial
pairing, guest loss, guest rejoin, host loss and post-migration rejoin.

Final video (442.166 seconds, ~21MB, video-only):
`.d1/runlogs/tower-continuity-20260913/tower-continuity-final.mp4`.
The original host stops about2:09 into the recording; the survivor stays in
Tower, moves/waves, and the original player returns near the end. Earlier
successful videos remain local; failed-trial movies were discarded. The
baseline ELF manifest is unchanged from the earlier entries. No diagnostic
ELF, force-host patches, or memory writes were used.

Validation: full `go test ./...`, focused Tower/Public race checks, Python
compilation checks and `git diff --check` passed. Final cleanup stopped both
owned RPCS3 processes and the owned server/RPCN containers; both RPCS3 status
checks report no process. Client Xvfb containers remain available for reuse.
No local Mac emulator was started; A7950X remained unavailable and all gameplay
ran on the user-authorized A3950X fallback. Existing unrelated work is preserved;
no files were staged or committed during this task.
