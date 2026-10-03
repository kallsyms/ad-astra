# September 28, 2026 — final review validation and native acceptance

Exact 1186-file housekeeping source manifest:
`243fa032132480bf5692337d14faa3de5d94d03494de9e4ca0b41ed7db16a7d6`.
Copied remote checkout: a3950x
`/home/nickgregory/d1-generated-acceptance-20260926/check-final-acceptance`.
Every local delivery-source hash matches. No private Git directory was copied.

Full SQLite Go, PostgreSQL 17 Go, pinned staticcheck v0.8.1, portable Python
unittest discovery (283 tests, six expected private-ELF skips), inventory model
and Playwright 1.63.0 browser integration passed. Commands follow current CI;
browser uses `--offline-icons` and the existing isolated pinned environment.
Owned PostgreSQL container: `d1-final-acceptance-pg-20260928`, loopback port 55439.
Final log/hash and cleanup receipts will follow native acceptance.

Built candidate SHA256:
`be5158016fc15eaff7da4066a1a76616cb61fa330ed7490ce38b47dcc91febb4`.
Existing owned a3950x server/client1 are reused. Before replacement, baseline
binary/start script/config/tools were saved under remote
`final-review-20260928/baseline`; original binary `8d2aeb5c…`, startup `18dd8ffa…`.
The runtime has explicit binary/cert/state mounts, an empty cwd, embedded content
and no capture mount or content-file argument. Client tools match the current
checkout, including removed-file cleanup. SharedTower=false and both peer
diagnostics=false for Tower/Moon. An inherited shared flag was removed before
any emulator boot; only the empty server setup was restarted.

Starting DB is an unchanged SQLite backup of the prior **provisioned/imported**
`destination.sqlite`, not naturally earned progression. Account
`generated-destination`, Titan `2000000011f35ec8`, level 40, XP 346000, light 8,
existing history/quest/unlock fixture state. No new progression grants are made.
Starting copy SHA256:
`3b36b5dd008736b065584aa53c7b00def2f2d3f4633c0f6818c64920b53faa86`.
It is `server/final-review.sqlite`; new trace directory `server/final-review-traces`.

Persisted client1 PPU/SPU are LLVM, Vulkan renderer, public RPCN endpoint,
172.29.26.10 game / .11 STUN redirects. PINE discovery confirms no stale game
before launch. Custom RPCS3 SHA256
`be149eae651d4452aded249d8ae6616685a533536fd37be1ffb90e134b6e733a`;
canonical ELF `81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`.
Patch provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No new patch, physical console access, enemy/completion write or combat assist.

Native plan: solo Tower Plaza→Hangar→Plaza with guarded measured travel,
ordinary boundary input, Amanda/Rahool screenshots and connected destination
dwells, plus native release/claim/purge/membership/reacquisition evidence. Then
normal UI Moon initial load through empty abdication/source retirement to stable
in-world state. Login evidence covers SignOn observed IPv4 and current lease.
Separate explicit transport diagnostics may exercise both bdDTLS initiation paths;
reliable peer application/world replication remains unsupported and is not an
acceptance target. No full mission/spawn rerun.

Native SignOn reached character selection and orbit. The guarded singleton
readback at network object +0x184 is 0xac1d1a15 (172.29.26.21), with family 4;
request-derived login expiration equals the response clock plus four hours.
Remote receipt: `final-review-20260928/signon-native.json`.

The initial Tower menu helper failed its Launch highlight guard while still in
orbit. Normal tutorial navigation reached Striker / Activate New Ability, but a
Cross press on Flashbang generated no upgrade request (only periodic 0x02be
status reports and keepalives). Source and trial progression JSON are identical
(SHA256 `634a95ace0f0566d2c75b7ffa788901945546422bf536f0cd988fd87331564ca`);
both have no persisted subclass talent rows. Inventory projection, item codec
and talent catalog match the earlier mission-stages checkout; InitialTalentState
is unchanged. The earlier bootstrap log already records this profile's Level Up
tutorial during successful Mars gameplay. No talent/progression edit was made.
After exiting normally, measured cursor positioning visibly highlighted Set
Destination despite the tutorial. This is a menu calibration limitation, not a
newly demonstrated server regression.

### Native solo lifecycle results and verifier correction

Both Tower crossings completed on one activity connection: Current 24 frame 477,
Current 16 frame 636, Current 24 frame 813. Amanda and Rahool actual models and
nameplates rendered; each destination remained connected beyond 60 seconds.
The original verifier's strict increment-per-response assertion rejected epochs
[1,1,2,3,4,5]. Independent C20/C19 source 3 masks contain 41 and 6 disjoint bits;
both S17 fragments correctly use epoch 1. Matching C1a/S18 exchanges advance to 2
and 3. Return source 2 mask 38 uses claim 4/purge 5. Native 008e674c accepts current
or current+1 for claims. The corrected verifier checks masks/source lifetimes,
selectors, exact purge request/enum correspondence and native epoch bounds;
coalescing remains supported. Ambiguous overlapping sources fail closed. C19's
unknown enum is preserved without invented equality to S17's authority kind.
The independent June 16 hardware roundtrip and focused behavioral cases pass.

Final 1187-file tools-overlay manifest:
`739c9c47f8a9677fce2d4e9f7a69c110fc323098d083837ef1d4e1f4c4899131`.
Only `tools/verify_bubble_roundtrip.py` and new
`tools/tests/test_entity_exchange.py` differ from the fully checked housekeeping
source. Remote checkout hashes match; final Python discovery 289 tests passes,
six expected private-ELF skips. All Go/modules/embedded inputs are unchanged.

Moon The Dark Beyond launched normally in the same client. Empty C20 frame 1388
(source 1) produces only server S05 map withdrawal 1389; client C15 explicitly
clears Current 1392 and recommits 9 at 1407, then server map reacquisition 1409.
Natural cinematic retirement later includes nonempty C20/C19 and claim/purge
before playable Current 8 frame 1515. Native resolved sensors 151, initial/update
pending 0; camera 4 and ordinary 1.2-second forward input changed player position.
Stable in-world observation exceeded 60 seconds. Initial overhead green/purple
ship geometry is also visible in the older 5192 Moon screenshot; after retirement
the current settled screenshot is clear of it. No graphics-clean or mission
completion claim. Native evidence is under
`captures/rpcs3/analysis/20260928-remaining-review/`.

Solo client/server stopped; remote post-Moon SQLite backup and raw trace retained.
The transport diagnostic uses a separate DB and trace with the same binary and
retained `-venus-peer-reservation-sequence` option. One empty startup missed the
owned STUN alias assignment window and exited before login; assigning aliases
immediately after container start corrected this environment precondition.

### Final transport boundary and teardown (September 28; UTC September 29)

Server-initiated diagnostic (`-venus-peer-reservation-sequence`) accepted native
InitAck and returned CookieEcho at 04:05:36.886Z. At 04:05:36.937Z, strict decoding
accepted native data with current transaction-matched ConnectRefuse 2 and
JoinRefuse 21. One automatic registration repeated this result with fresh IDs.
Reason 21 remains numeric; its cause is not assigned to the unsupported reliable
plane. Normal initiator CookieAck was not individually logged; the established
key/control-request path and authenticated correlated response establish the
transport boundary. The 300-second pcap expired during menu positioning before
this exchange; raw server evidence is retained, with no repeat just for pcap.

Client-initiated diagnostic (`-remote-host-join-sequence`) waited for native Init.
The capture was armed at the ready card before launch. Its 180-second window
contains 24 packets, zero capture drops and no Init: PeerIntro 0x0d/0x0c, QoS
0x28/0x29 and STUN keepalives. Four automatic registration entries were logged
before shutdown. This is an unresolved pre-initiation/admission boundary, not a
native responder pass or evidence of its cause. Direct UDP behavior tests cover
the responder separately. No Init injection, new launch or follow-on RE was used.

All owned runtime work is stopped: emulator, server/client1 containers, capture,
local mirrors, menu/route helpers and browser. The owned PostgreSQL container and
volume were removed. Controls were cleared; no assists were used. Original
runner binary/start script and client configuration hashes match the saved
baseline; the baseline runtime tools overlay is restored. Unrelated services and
client2 were untouched. Exact receipt and evidence hashes are in
`captures/rpcs3/analysis/20260928-remaining-review/cleanup-receipt.json` and
`manifest.json`; that directory's README states each acceptance boundary.

Final source checkout on a3950x:
`/home/nickgregory/d1-generated-acceptance-20260926/check-final-acceptance`.
Source manifest SHA256:
`739c9c47f8a9677fce2d4e9f7a69c110fc323098d083837ef1d4e1f4c4899131`.
Sibling `source-final-acceptance.tar.gz` SHA256:
`d9f27eb0142cb3435991f71c147c1137e0569d16b60fc03d5aa11914c6fe176c`.
The candidate remains preserved as `d1-v2-server-final-acceptance`, SHA256
`be5158016fc15eaff7da4066a1a76616cb61fa330ed7490ce38b47dcc91febb4`.
All original Go/PG/staticcheck/inventory checks remain applicable: only the two
listed verifier Python files changed, followed by the passing full 289-test
Python run. Final documentation/JSON/link/diff review does not repeat those tests.
No commit, push or deployment was performed.
