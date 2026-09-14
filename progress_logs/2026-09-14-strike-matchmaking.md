# 2026-09-14 strike matchmaking

Requested: basic FIFO strike matchmaking, retail initiation/progress handling,
bounded partial-fireteam launch, and a two-account trial if possible.

Read current server/protocol, shared Tower, client patch, network and RPCS3
notes. Used the `rpcs3-control` skill and custom headless Linux emulator on
a7950x. No client binary or emulator source changes were made.

## Capture search

Existing decrypted public-zone captures did not contain a strike selection.
Decrypted additional July27/29 pcaps with their HTTPS logs. Both show level8
Devils' Lair, activity4227723344/type4110605575, then solo handoff60.562 seconds
later. July27 starts polling at0.435 seconds; July29 starts at15.449 seconds.
Both poll approximately every5.1 seconds. Neither proves a joined peer.

Durable extract and timing summary:
`captures/ps3/analysis/20260914-strike-matchmaking/`.
`tools/analyze_strike_matchmaking.py` reproduces the timing analysis without
printing peer keys. World/init claims use the July29 hardware capture, not
synthetic session timing or the unrelated later activities in that run.

## Implementation

Added a synchronized server-registry queue with three reservations per exact
activity selection, FIFO host choice, account deduplication, cancellation and
disconnect cleanup, launch exclusion and expiry fallback. Peer publication and
search responses use live client advertisements. Public bubble discovery is
kept separate. Native configuration retains the captured60-second window;
unresolved search status values are not treated as player counts.

The Devils' Lair bootstrap uses the existing live identity/service-token and
sequence projection, with its own Director, resource and selected-account
fixtures. Account-scoped activity binding also fixes a pre-existing risk where
one account's story selection could claim another account's activity socket.
Unsupported strike profiles now fail explicitly instead of silently loading
the Tower. This is a bounded strike startup adapter, not a complete strike
mission script or cross-process matchmaking service.

## Live runs and corrections

Ignored working directory: `.d1/runlogs/strike-matchmaking-20260914/`.
Own server container `d1-strike-server-20260914`, address172.30.13.4, alternate
STUN address172.30.13.5, isolated SQLite database. Existing Tower server/container
was left alone. Client containers `d1-tower-pair-1-20260913` and
`d1-tower-pair-2-20260913` retain their separate RPCN profiles. The harness uses
explicit insecure local account bindings; production signed-ticket auth is
unchanged. Original client network configurations were backed up before testing.

Custom RPCS3 `/run/bin/rpcs3` is SHA256
`1414baa4cc8188fc6c9f226f0cc9d32f72045b41c8a2ab9c379e22ed98b7ba34`;
the container's `/run/rpcs3` is byte-identical. DISPLAY=:99 uses Xvfb.
EBOOT provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

Initial server-container content copies used host-absolute symlinks, causing a
manifest failure. Materializing those files fixed that setup error. The minimal
two-item Tower clone then showed an empty Earth Director despite Mars catch-up
progression and a raised level. A copy of the saved Dark Within demo profile
exposed the expected Earth nodes, including Devils' Lair. This fixture change
was isolated; no user save was overwritten. Setting a level is not enough to
establish coherent Director eligibility.

One run stopped rendering/responding to pad input at the strike confirmation
screen while PINE and network keepalives continued. Restarted the same custom
emulator. Another source of failed timing-only inputs was the first Director
fetch publishing many progression notices and unlock popups. Added an OCR
checkpoint driver rather than treating a successful pad command as proof that
the menu advanced. Grey destination subtitles can be missed by OCR; Earth
validation now also checks named map landmarks.

Run7 displayed1/3 “Searching for Guardians”. C10 handoff followed the native
selection after60.533 seconds and opened both strike activity sockets. Fly-in
stalled. Wire comparison found the missing role2 public-peer confirmation:
primary C1903 is followed by S1904 membership/account/world. Added that distinct
phase. The client can acknowledge revisions9/10 together, so the final startup
membership gate accepts the combined acknowledgement.

Run8 again handed off at about60.6 seconds. Role2 confirmation and final
membership now emitted correctly, but insertion still waited. Exhaustive
response coverage identified primary S1963 (a101-byte sensor body) after an
intervening keepalive; the default burst loader had omitted it. Anchored this
delayed response explicitly. Added the captured initial Rocketyard96 authority
request/clear exchanges on both streams, with typed reference guards.

Tests cover FIFO capacity, compatibility, retry deadlines, duplicate accounts,
disconnect cleanup, concurrent queue use, account-scoped parallel streams,
native Director configuration/token correlation, peer confirmation, combined
membership acknowledgements, delayed activation and Rocketyard startup phases.


### Run9: solo insertion verified

Native search handoff occurred60.549 seconds after selection. The private
sensor activation and both initial Rocketyard authority waves were emitted;
the client reached first-person gameplay with HUD and weapon. The extended
extract also preserves the post-player-ready sensor responses, which were
beyond the earlier cutoff. A pad-driven look and test fire verify active game
control rather than merely a static fly-in image.

The ready report arrived100.988 seconds after selection; activity/main traffic
continued another164.882 seconds before intentional shutdown. No disconnect
was observed. Primary fire reduced ammo30 to27. Durable screenshots and summary:
`captures/rpcs3/analysis/20260914-strike-matchmaking/solo-summary.json`.

### Two-account discovery and admission boundary

An offline clone of the working save provided distinct account/character/item
keys for the second RPCN client. Both reached the same level8 confirmation via
the new OCR driver. Their selections arrived43 milliseconds apart, reserving
two slots in one FIFO search group. Both native UIs showed2/3 players and
direct peer UDP traffic was observed. No server code synthesized that count.
The host initiated C10 after63.034 seconds.

Joint insertion did not complete: the host activity socket sent C0c with a
45-byte peer reservation, followed by a171-byte authority update. The bounded
strike adapter treated that reservation as unhandled. Only the host opened
the initial activity socket, and both clients remained in fly-in. This is a
shared mission admission gap, not failure to discover/contact the other user.
Existing Tower reservation codecs provide the next implementation foothold;
private/public strike membership, guest admission, entity pools and player
sensor projection still need a shared activity implementation.

Cross-account offers are now explicitly gated by
`-experimental-strike-peers`. Default concurrent searches return each client's
own advertisement and retain the verified bounded solo launch. This avoids
shipping the observed indefinite joint fly-in as normal behavior. The FIFO
allocator and experimental discovery path remain checked in for continued
work. This does not claim completed multiplayer strike gameplay.

The input driver initially misclassified valid Earth/search screenshots because
grey subtitles and white text over the sun defeated full-screen OCR. It now
checks Earth landmarks, supports resuming reviewed checkpoints, and reports
`launch_requested` rather than claiming success or retrying Launch when the
final search text is inconclusive. The images themselves showed the native
2/3 state; the independent wire trace confirmed the request and peer exchange.

### Default concurrent launch and second-account identity correction

With peer offers disabled, simultaneous searches both handed off after about
60.6 seconds. The original character spawned, but the cloned account remained
in fly-in and never sent the primary sensor ready report. The scene still
contained the captured character's key. Added the same membership self-identity
and sensor character-key projection used by the Tower bootstrap, taking the
live identity from C03 and preserving the server-generated membership nonce.
Regression tests use a different account and character key and verify that
shared fixture buffers remain unchanged.

Restarted only the second emulator against the corrected binary. Its native
1/3 search handed off after 60.566 seconds; the player-ready report arrived at
100.103 seconds. First-person Rocketyard insertion succeeded. Dismissed the
super tutorial, sent short look/movement inputs, and fired R1: ammo fell from
30 to 27. Traffic continued at least 75.374 seconds after the ready report with
no disconnect. This verifies two distinct characters' separate solo launches;
it does not upgrade the experimental pair trial to a successful joint launch.
Durable result: `captures/rpcs3/analysis/20260914-strike-matchmaking/second-account-summary.json`.

The input driver also now accepts the activity name plus level 8/Normal as a
confirmation checkpoint when OCR misses the green Launch button, and writes
its diagnostic summary before the final controller cleanup.

Validation: full `GOTOOLCHAIN=go1.26.3 go test ./...`, staticcheck 2026.2.1
(v0.8.1), focused strike/metrics race tests, gofmt and diff whitespace checks,
Python compilation, and the Linux server cross-build passed. After retaining
the main C10/S11 handoffs in the bounded extract, reran the BAP suite and
reproduced the hardware 60.562-second timing directly from that extract.

Cleanup: stopped both test emulators, restored and byte-compared both original
global RPCS3 configurations, and stopped the isolated strike server container.
The existing Tower server remained running. No client patch or diagnostic
marker was introduced during these trials.
