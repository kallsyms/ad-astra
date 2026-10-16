# October 16, 2026 — paired generated-mission repair validation

Continuation of [the original two-player attempt](2026-10-15-fireteam-bubble-validation.md).
The original Honeydew failure, database, profiles and full private traces remain
preserved. No gameplay success is inferred from the setup below.

## Recovery and isolated preflight

- Starting repository revision: `ae5c2f02eb4267908515720231b60f22477f746c`;
  generated mission admission and per-character results/rewards implementation
  are separate worker-owned changes. The coordinator builds the exact candidate.
- Reused the two existing a7950x profiles, caches and signed RPCN accounts.
  Both use the same custom emulator SHA256
  `be149eae651d4452aded249d8ae6616685a533536fd37be1ffb90e134b6e733a`
  and patched client ELF SHA256
  `81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`.
  Client patch provenance remains
  `progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
  LLVM PPU/SPU, RPCN, distinct profiles and MACs, and disabled PSID-derived MACs
  were checked. Private credentials were neither printed nor copied into logs.
- An unrelated active Sleeper client shared the old trial network. Moved only
  the two owned stopped clients to a new private network and changed only their
  Destiny/STUN redirection. The old network, server and unrelated clients remain
  untouched. The new client containers run Xvfb only; no emulator or candidate
  server was started during preflight.
- Created a disposable database with SQLite backup from the original stopped
  database. It preserves the unlocked level-40/Light-300 starting fixtures and
  signed identity bindings. Removed only the pair's two unearned revision-1
  mission instances and eight retired activity sessions from the new copy.
  Both characters had zero awards, checkpoints and native-results rows before
  preparation. Foreign-key and integrity checks pass. Original database SHA256:
  `e3906b66b54ee97003ab1473b04dcf5eca700cfbd6cdeee67b9c0e5ea278bb94`;
  prepared copy SHA256:
  `46246410ab085040f93974f64f2db86c33a6a49238715819605c45538df23e17`.
  This is fresh unearned state preparation, not an earned checkpoint restart.
- Existing guarded memory, vitality, Super, ammunition and ownership-helper
  hashes match the current repository. Their command-line help was checked
  before live work. The established eight-hop Dark Within Wizard route validates;
  private single-step copies allow staggered boundary checks. No relocation,
  vitality, ammunition, Super or mission-state write occurred in preflight.
- Bulk media and the complete original trace remain ignored on the trial host.
  A private screenshot wrapper retains full PNGs there and copies small JPEG
  previews with original hashes. A private per-client guard trace filter was
  checked against the previous trace: it preserves original selection,
  admission/reservation, authority, entity-mask, incident and departure packets
  plus client heartbeats, while retaining the full sensor stream remotely for
  acceptance analysis. These lightweight traces are control guards, not complete
  sensor-publication evidence.

## Prior launch ordering clarified

The original failed trace uses the unmodified published server revision
`8e42d0795f3ad8587dd7fece3acfba6b67a3f96d`. All times below are October 15 UTC.

| Time | Frame | Actual request or response |
| --- | --- | --- |
| 12:42:02.608782 | 2177 | Leader main connection4 Director selection |
| 12:42:02.624172 | 2180 | Leader selection status |
| 12:42:02.680454 | 2181 | Follower main connection3 Director selection |
| 12:42:02.690240 | 2184 | Follower selection status |
| 12:42:05.113601 | 2197 | Leader activity connection7 challenge |
| 12:42:05.208878 | 2198 | Leader application authentication |
| 12:42:05.664479 | 2200 | Leader native C03 join |
| 12:42:05.671475–05.671571 | 2201–2204 | S04, S05, S00, S0b |
| 12:42:05.777858–05.779915 | 2205–2206 | Leader C11, C25 |
| 12:42:05.782895–05.782954 | 2207–2210 | S01, S02, S05, S05 |
| 12:42:05.825865 | 2214 | Leader C0c reserves the follower |

The C0c schema has `Groups=1`, one 40-byte identity and three zero padding bits.
The account/character fields name the prepared follower; the first 32 identity
bytes match that participant's earlier Tower identity. The leader's C03 names
the distinct leader account/character. No security envelope or identity nonce is
published here.

There is no follower mission C03 and no mission C15 in this failed attempt:
the unsupported C0c closes the host first. This trace supports the observed
reservation-first order only. It cannot validate either follower-before-
reservation admission or the proposed shared runtime.

A compact regression artifact is now retained at
`captures/rpcs3/analysis/20261016-fireteam-launch-order/native-request-order.json`.
It preserves native request framing, lengths and optional-field presence with
consistently synthetic identities, tokens, client tag and opaque profile fields.
The surrounding order retains original timestamps and payload hashes only.
Independent framing checks preserve C03/C0c lengths, variant/header/kind, and
agreement of the synthetic C03 envelope and body service tokens. This is a
redacted request fixture, not a new native gameplay result.

## Planned native acceptance boundary

The pending ordinary Director trial requires both own current/playable endpoint
states, one common mission runtime, staggered Steppes56 → Mothyards48 → Lunar
Complex64 crossings with the other participant remaining behind, catch-up and
mutual movement/visibility. A reverse crossing will be checked where the
qualified resident floor permits it. Real controller interaction must open the
Ghost gate; each player should earn at least one actual kill. Shared objectives,
own statistics, both Results, once-only per-character awards/progression and
settled paired Orbit remain required. No candidate launch or mission gameplay
has occurred yet.

## Candidate 5 staging, 05:18–05:34 UTC

The first qualified native binary has SHA256
`af5fd6d948308874fc65e8e17dc5106e6f378f48c9a1cdc2a4cd004ee50f5857`;
the coordinator's exact selected-source manifest is
`54e843ce01ac7a005d64cb1db327069f56372e67ebad12a73c0faf3413c97468`.
The coordinator reported passing full SQLite and PostgreSQL BAP suites,
focused race tests, pinned staticcheck and formatting/diff checks. Native work
used that unchanged binary throughout this staging attempt.

Both restarted containers retained stale X99 locks without a live display
process. The first RPCS3 starts exited before game authentication. Preserved
those logs, verified no Xvfb/Xorg/RPCS3 process remained in each owned container,
removed only its stale display lock/socket, and started Xvfb on the same isolated
display. Both custom games then reported NPUB31202, 01.24, the expected UUID,
and running state. Signed SignOn and content requests succeeded for both.
Actual controller inputs selected both intended level-40/Light-300 characters,
dismissed Venus/Mars unlock cards, and reached normal Orbit.

Simultaneous independent Tower launches exposed a guest-first arrival race:

| October 16 UTC | Frame | Observed event |
| --- | --- | --- |
| 05:27:48.498366 | 298 | Leader Director selection |
| 05:27:48.524798 | 302 | Follower Director selection |
| 05:28:05.809750 | 344 | Follower activity C03, connection3 |
| 05:28:05.812 | server log | Follower rejected: `shared Tower has no admitted room scoreboard` |
| 05:28:05.881633 | 345 | Leader activity C03, connection2 |
| 05:28:05.889347 | 346 | Leader S04 |
| 05:28:22.165069 | 399 | Leader native Current24 |

The follower displayed Weasel and returned to title through normal Dismiss.
The leader loaded the Tower. The original private trace and a compact original
frames298–348 slice are preserved remotely; the slice SHA256 is
`522317290038c0be57f38ef092535eb54470cb17b4f6528951b5e7ffe0ce1edd`.
The implementation worker independently identified this as a preexisting
Tower admission race; a bounded notification-based correction is being checked
separately. This is not the original generated-mission Honeydew failure.

Follower reauthentication, character selection and Orbit recovery succeeded
without restarting that emulator. While preparing privacy in the leader's
roster, the leader stopped responding to bounded ordinary stick and Circle
inputs. Three original screenshots remained byte-identical, SHA256
`3b6cdeda66ca4890746c835a01b5f6752cb0b4bdef28a2eaa63d98f4a1f098b7`;
the main heartbeat also stopped, although PINE still reported running and the
process consumed CPU. An owned cursor helper had been terminated and input
cleared before the final bounded Circle check, so it was not a competing
controller during that check. The full runtime log and 90-thread state snapshot
remain private on the host. No cause is assigned. The coordinator authorized a
normal leader restart; the frozen owned emulator was stopped through rpcs3ctl.

No fireteam, mission launch, mission objective, kill, award or checkpoint was
earned in this staging attempt. Trial1's database, trace, media and candidate5
binary are retained. A separate trial2 target is prepared for the qualified
Tower-order correction; no candidate6 startup has occurred yet.

## Candidate 7 public Tower discriminator, 05:39–05:54 UTC

Candidate6 was never deployed. Trial2 uses candidate7 SHA256
`286c99b1524f7f478aaaafeeeb48be6f2b1035ad855b7cba42023fd84c81f457`
and selected-source manifest
`2851f534c0f538da46356846414d8a38f794c28a2f88fae18f766b163a07c22d`.
The coordinator confirmed full BAP, focused race and pinned staticcheck passes.
Trial1 is stopped and preserved; trial2 begins from its immutable unearned
starting-state backup with 37 items per account. Both games restarted normally
using the same custom LLVM emulator, profiles and patched ELF.

Both again passed signed authentication, selected the intended characters,
dismissed actual unlock cards, and reached Orbit. The bounded menu sequence
launched both ordinary Tower selections together. This time the follower
account became the public Tower world host; account labels are not native
authority-role labels.

| October 16 UTC | Frame | Actual event |
| --- | --- | --- |
| 05:45:26.950013 | 256 | Host account `pair-follower` C03, connection2 |
| 05:45:26.956914 | 257 | Host S04 |
| 05:45:27.048360 | 261 | Guest account `pair-leader` C03, connection3 |
| 05:45:42.052 | server log | Guest rejected: `waiting for Tower host admission: context deadline exceeded` |
| 05:45:44.033584 | 315 | Host native Current24 |

Unlike trial1, the host's typed admission preceded the guest C03. No C0c
reservation exists in this ordinary public Director attempt. The implementation
worker identified that the new wait conflated public Director authorization
with the separate explicit fireteam C0c path. The guest displayed Weasel.
The healthy host remained in-world, with real controller movement, Current24
and owned player/physics/camera0 readback. Its roster stayed closed while the
guest reauthenticated normally in the same emulator and returned to Orbit.

The proposed native direct join from guest Orbit was checked once. The settled
guest roster had an empty Friends list and only the guest's own row under Game,
so there was no visible target for a native Join action. Original screenshot
SHA256: `6ea836322851ae5a119b1f84932f03072010e20948aa3565721bb2706c154b29`.
The guest roster was closed promptly. The coordinator instructed us to preserve
both healthy clients and avoid repeating the known public admission failure
while the distinct authorization correction is qualified.

No fireteam or mission was launched in trial2 yet. No mission-state or enemy
write, travel/vitality/ammunition/Super assist, mission award or checkpoint is
claimed. The complete original trace, database and media remain private on the
trial host. The lightweight control trace now retains every original client C08
packet, including heartbeats and senses, so activity freshness does not depend
on only authority/incident reports; full server sensor publication remains in
the original trace.

## Candidate 8 public admission and native group departure, 06:00–06:21 UTC

Trial3 uses candidate8 binary SHA256
`31fb91c0451379aef2177258bce2a99383f66342d9e426ddea65a4533d3c4704`
and selected-source manifest
`e7d2c43b624bcc9c3ffb0cc309c265c2e98d81cba61194847354c20c03e18056`.
The coordinator confirmed the focused public/direct admission race tests,
staticcheck and full BAP suite passed. Trial2 is preserved. Both games restarted
normally with their original distinct signed RPCN identities, custom LLVM
emulator and unchanged patched ELF. Trial3 starts from the same immutable
unearned baseline with 37 items per account.

The host launched Tower first, then the guest. Both ordinary public Director
admissions succeeded. The leader reported own Current24 at frame345,
06:08:06.324031 UTC; the follower at frame643, 06:09:20.785205. Both had qualified
owned player, physics and camera0 readback and fresh traffic. The guest rendered
the leader's avatar and nameplate. Native host C0c reserved mask3 at 06:09:03.677;
the guest joined existing world slot1 at 06:09:05.116.

The leader changed Fireteam Privacy to Public through the native roster. The
follower selected the leader's second Game row, opened Join Fireteam and
confirmed the actual joining prompt. The follower left its public activity,
reloaded the leader's Tower and reported own Current24 again at frame1920,
06:16:23.335088, on a new activity connection. The follower rendered the leader's
green fireteam nameplate. Both players accepted ordinary stick movement; the
leader remained healthy outside roster menus. No memory write formed the party.

Native group Go To Orbit exposed the next failure. With the leader in Ghost
Nav Mode, shorter Triangle holds did not advance the action at the paired
emulators' current speed. One bounded eight-second Triangle hold did leave the
Tower. The leader settled in Orbit with Set Destination available, but the
follower displayed Weasel. The exact departure sequence was:

| October 16 UTC | Frame or log | Actual event |
| --- | --- | --- |
| 06:19:10.201190 | 2396 | Leader authority Current=-1, Requested=-1 |
| 06:19:10.231449 | 2418 | Follower authority Current=-1, Requested=-1 |
| 06:19:10.235 | server log | Host departure tears down shared Tower, `closed_streams=2` |
| 06:19:10.237 | server log | Follower **main** connection is closed as well as activity |

The implementation worker received the exact original timestamp/frame slice
and identified the Tower teardown path for diagnosis. The original trace and
99,372-byte private slice remain on the host; slice SHA256 is
`332ab1346118ffdc669b07c25ac23db74ac091a27665c5f8c954b7e530ea9b91`.
These contain private native identities and are not tracked. The original
follower Weasel screenshot SHA256 is
`68cb674aa1c54d3c03d6c7e4253b48ce115de11244bc315676e132bf207b1e24`.
The leader's healthy Orbit was retained while the follower began one normal
reauthentication to check whether the native party survives reconnection.

No campaign selection/launch, mission objective, kill, award, checkpoint or
travel/combat assist is claimed for candidate8 at this point.

The single normal recovery check did not regain Orbit: the follower's new
449-byte SignOn requests returned HTTP401 starting 06:20:53.117 UTC, followed
by the native servers-unavailable attention screen. No authentication bypass
was attempted. The coordinator instructed us to stop retrying, preserve the
401 evidence and use a clean owned game/server restart only after the departure
fix is qualified. The leader remains healthy in Orbit; party retention after
this disconnect is unproven. The original log is preserved before the next run.

## Candidate 9 native group Orbit and first campaign divergence, 06:29–06:49 UTC

Trial4 uses candidate9 binary SHA256
`7b818b14b97143a2c28fca1aa716ed7d15002a82b71e7d943990d3c99a105880`
and selected-source manifest
`18d8a3314dd21a91ffa22ca14d2e01e87aaefe63a8beb6bfd5f0a1b313823bce`.
The coordinator confirmed all SharedTower race tests, staticcheck and full BAP
suite passed. Both clients and the owned trial3 server stopped normally. Trial3
remains preserved. Trial4 starts from the exact immutable prepared baseline
SHA256 `473b96d7c447181a8208027fefc9e7e573eec5fa92630b0ecd70fc012f536bcc`.
A disposable initial container invocation inherited the runtime image's inert
`/bin/true` entrypoint and immediately exited without game traffic; it was
retained stopped. The corrected server uses explicit `/bin/bash` entrypoint and
listens on the same isolated trial network. The clients' original profiles,
savedata, configuration and caches were retained throughout; none were restored
or reset. Fresh signed authentication returned HTTP200 for both.

Both public Tower admissions succeeded again. Account `pair-leader` reported
Current24 at frame272, 06:34:28.916875 UTC; `pair-follower` at frame504,
06:35:06.723516. Opening the former account's privacy overlay exposed another
native roster stall. The original image stayed byte-identical after bounded
stick and Circle input, SHA256
`d0819d371b58cd5917a48b99a54ff2a616f118addf43541dbb7d3b373fd8f412`.
Its final client frame735 was 06:36:24.496684; main and activity traffic then
stopped while PINE still reported running and RPCS3 consumed CPU. The private
RPCS3 log and 90 operating-system thread states were preserved. Read-only
server triage found all expected main replies, including the final heartbeat,
so an unanswered server UI request was not established as the cause.

The coordinator authorized restarting only the stalled emulator on the same
server. At 06:39:06.279 its old Tower host departed; the already-loaded healthy
`pair-follower` continued in-world as the Tower successor. Its Public privacy
setting was changed and confirmed natively. The restarted `pair-leader`
reauthenticated normally, joined that promoted world as slot0 and reported
Current24 at frame1601, 06:43:28.991408. Thus account names no longer describe
native authority: `pair-follower` is now the native fireteam leader, and
`pair-leader` is its guest.

The guest used the native Game row, Join Fireteam action and actual confirmation
prompt. It reloaded the leader's Tower and reported Current24 at frame2012,
06:45:01.183665, then accepted ordinary movement. The native leader used Ghost
Nav Mode and one eight-second Triangle hold. Both clients settled in Orbit;
the guest displayed `Waiting for Fireteam Leader` and the leader received the
native joined notification. No main connection was lost during this group exit.
Original Orbit screenshot SHA256 values are
`825ee0c04a63ec2cf7fd2419e3756dffa1818f2cb48c11d471d3a3cedd783c29`
(guest) and
`0b17a44d203cc17e59c63eba2f6161af324c9d81bc54c5e4221f1bd3f748bbb8`
(leader).

The native leader selected The Dark Within, Level 3 Easy, through the normal
Director. Both accounts sent selector `08c295f3cf0b10f4b3a6a406` at
06:47:58.073642 (leader) and 06:47:58.187115 (guest). Both rendered the mission
fly-in and narration. The former unsupported C0c/Honeydew point was passed,
but initial mission setup still failed:

| October 16 UTC | Frame | Actual native event |
| --- | --- | --- |
| 06:48:00.899943 | 2342 | Leader primary C03, connection7 |
| 06:48:01.044646 | 2356 | Leader primary C0c |
| 06:48:05.551034 | 2375 | Guest primary C03, connection8 |
| 06:48:28.083380 | 2508 | Leader auxiliary C03, connection9 |
| 06:48:28.823683 | 2542 | Leader auxiliary native Current56 |
| 06:48:28.993093 | 2557 | Leader primary native Current56 |
| 06:48:29.325337 | 2574 | Leader primary C06 rejected: `unsupported sensor sense word 00000002` |
| 06:48:29.326 | server log | Departure persistence failed: `no such table: game_participants` |
| 06:48:30.184380 | 2591 | Guest auxiliary C03 rejected with retired-primary ownership mismatch |
| 06:48:40.201260 | 2666 | Guest primary C0c rejected as not from current world host |

The guest never reported Current56. It displayed Anteater; the native leader
displayed Rabbit and both returned to Orbit error dialogs. Original screenshots
SHA256: guest
`721bad9fb51582c8012fbce1de6f5f6679cb48446fb36073240b2db82fcaffe7`,
leader `4c2f57f564977a58c1856ee50215c9d452fa99bb0d1b9cc7e72bff8b406170dd`.
The first failing generated envelope has 64 bytes, SHA256
`8080c76ede3346139e797f99f9cc469c465c9e4d0fef0dd61a73ed768f83d751`.
The complete private launch slice retains connection headers and 397 original
frames, 614,660 bytes, SHA256
`5c9b858c8e28e026b16f26318d3439f8e57318969c0f09c331bdabec65139d9a`.
A read-only post-failure DB backup and complete server log were also retained
on the host. The decoder, admission and persistence workers received mapped
session/connection/frame IDs and private artifact paths. Both main connections,
Orbit dialogs and server remain available for read-only diagnosis.

This is a campaign launch failure, not a gameplay pass. No travel hop, boundary
crossing, combat/vitality/ammunition/Super assist, Ghost interaction, actual kill,
objective completion, Results, reward or checkpoint is claimed.

A second compact durable ordering fixture now lives at
`captures/rpcs3/analysis/20261016-fireteam-launch-order/candidate9-bare-guest-request-order.json`.
It retains four consistently synthetic C03/C0c requests and 25 original-order
metadata events. In particular, guest primary connection 8 sends C03 frame 2375
with no preceding outer C06/AppAuth; guest auxiliary connection 10 sends
AppAuth frame 2582 and C03 frame 2591. AppAuth bodies are excluded entirely.
Python verification checked envelope lengths/kinds, identity agreement,
profile presence, padding, bare-primary ordering and auxiliary AppAuth ordering.
The decoder and persistence defects, plus bare-primary reservation admission,
were assigned to independent implementation owners. No additional live input
was sent during diagnosis.

## Candidate 10 startup upgrade and guest auxiliary admission, 07:06–07:19 UTC

Trial5 uses candidate10 binary SHA256
`b9061548fbf9995c30c39053879792abd89ccd77107239a0e3d5c032a449b4d2`
and selected-source manifest
`8a553bb020260bd80f2fca5bf5dae9f760f2ee1fa71e1438b70a7a21c02ee9ce`.
The coordinator qualified the focused race checks and staticcheck, then cleared
native campaign testing after the broader suites and bounded ambient-pickup
fixture investigation. The prior clients and trial4 server stopped normally;
trial4 evidence is retained.

The fresh DB was copied from the immutable prepared baseline, SHA256
`473b96d7c447181a8208027fefc9e7e573eec5fa92630b0ecd70fc012f536bcc`.
Before startup it had migrations through 19 and no `game_participants`. Ordinary
server startup applied migration 20 `durable-game-participants` at
07:06:08.608201997 UTC. A read-only query verified the migration name, table
existence and zero initial participant rows **before either game booted**.
No manual schema creation or baseline mutation was used.

Both original LLVM clients authenticated normally. Intended native leader
`pair-follower` changed privacy to Public while still alone in Orbit, confirmed
at 07:10:19, then closed its roster. This avoided changing privacy while public
Tower peer traffic was active. The leader launched Tower first and reported
Current24 at frame 313, 07:11:40.326855. The guest `pair-leader` reported Current24
at frame 576, 07:12:32.023696, rendered the host nameplate and accepted native
Game-row Join Fireteam plus its confirmation prompt. Guest Tower re-entry
reported Current24 at frame 999, 07:14:04.844578; ordinary movement followed.
Leader Ghost Nav Mode and one eight-second Triangle hold brought both to
Orbit at 07:14:46. The guest displayed `Waiting for Fireteam Leader`; the leader
received the joined notification. No roster stall occurred in this staging.

Both selected the normal Dark Within selector `08c295f3cf0b10f4b3a6a406` at
07:15:51.656253 (leader) and 07:15:51.754223 (guest). This time the host's initial
mission setup remained live. It reported native Current56 on primary frame 1490
at 07:16:23.943374 and auxiliary frame 1508 at 07:16:23.982908, rendered the
Steppes and Find Skywatch objective, accepted ordinary controller movement and
had qualified owned actor/physics readback. The prior word 2 and missing-table
failures did not recur.

The guest's bare primary C03 was admitted, but its auxiliary C03 was still
rejected. It never reported Current56. The first exact ordering was:

| October 16 UTC | Frame | Native event |
| --- | --- | --- |
| 07:15:55.389433 | 1269 | Leader primary C03, connection 5 |
| 07:15:55.546678 | 1283 | Leader primary C0c |
| 07:16:00.177571 | 1305 | Guest bare primary C03, connection 6 |
| 07:16:23.175594 | 1451 | Leader auxiliary C03, connection 7 |
| 07:16:24.534144 | 1534 | Leader auxiliary C0c |
| 07:16:25.785578 | 1555 | Guest auxiliary C03, connection 8 |
| 07:16:25.788 | server log | Rejected: `direct mission join does not claim its live authenticated host reservation` |

The guest remained in fly-in while natively retrying auxiliary admission about
every 2.5 seconds. The first private launch slice preserves 441 frames and
1,117,610 bytes, SHA256
`2665eaaa2f9b6ca55f28f90ba93033af69366737b8eb027edd8133e69be58883`.
It includes original room C0c, C03 identities, security/service role provenance
and connection headers; no private payload is tracked. The implementation
worker received mapped sessions/frames and the exact slice. The server log and
read-only post-rejection DB backup are retained privately as well.

After a bounded observation, the guest's RPCS3 log was preserved and only that
emulator stopped normally at about 07:18:26 to end repeated automatic joins.
The host and server remained live. The host still rendered the Steppes, accepted
purposeful stick input and sent fresh primary/auxiliary traffic. No mission
travel, boundary crossing, combat/assists, Ghost interaction, actual kill,
objective completion, Results or reward is claimed. Co-op mission admission
remains incomplete pending the auxiliary lease correction.

The independent auxiliary regression fixture is
`captures/rpcs3/analysis/20261016-fireteam-launch-order/candidate10-bare-auxiliary-request-order.json`.
It contains only three synthetic C03/C0c payloads and six native metadata events.
Independent parsing verified exact full40 reservation/guest identity equality,
consistent shared outer token, framing/padding/profile shapes and the absence
of preceding guest auxiliary AppAuth. Its original private slice and candidate
hashes are recorded in the fixture. A read-only live DB count after stopping
the guest found two Dark Within instance rows, one participant row and zero
pair awards/Results. Row count alone does not establish two active runtimes;
the admission worker owns correlation of revisions, events and participant
instance identity. No success is inferred from those rows.

## Candidate 11 admitted pair, staggered travel and native idle recovery, 07:34–08:09 UTC

Trial6 uses candidate11 binary SHA256
`5144187d44a988b0c0a8abaac5889e325a03c05123516217987e52061a1ac1c7`
and selected-source manifest
`10b7021f8d9354f0cbe83943bfbc1f40d9911b7466933286172d765a52efe66a`.
The coordinator qualified full Go, PostgreSQL BAP, focused race and staticcheck
checks before deployment. A fresh copy of the same immutable version19 baseline
upgraded normally to migration20 at 07:34:23.531668496 UTC; a read-only table
check preceded game startup. Original client profiles, savedata, LLVM emulator
and game executable were retained. The native leader remains `pair-follower`;
`pair-leader` is the guest, regardless of the older container labels.

Solo Orbit Public, sequential public Tower admissions, native Game Join and an
eight-second Triangle group departure succeeded. Both selected Dark Within
through the normal Director. The leader's primary reported Current56 at frame
1426, 07:44:08.533892 UTC; the guest's primary reported Current56 at frame1514,
07:44:11.525363. Both auxiliary streams also reported56. Both owned actors had
distinct supported physics; real movement from each changed the avatar visible
on the other client. The formerly rejected bare auxiliary admission succeeded.

Known guarded player travel and ordinary boundary movement established this
staggered order:

| UTC | Player | Own primary Current | Frame |
| --- | --- | --- | --- |
| 07:48:37.519442 | Leader | 48 | 2998 |
| 07:51:15.939744 | Guest catches up | 48 | 4230 |
| 07:53:55.788952 | Guest leads | 64 | 5299 |
| 07:57:08.713869 | Leader catches up | 64 | 6396 |

The other player remained in the previous bubble at each initial crossing.
Native screenshots, owned actor/physics readback, each endpoint's C15 and
auxiliary membership support the forward crossings. Two bounded ordinary
backward attempts at each boundary changed supported player positions but did
not cross back; **reverse crossing is not claimed**. The last leader catch-up
occurred after the guest had already voluntarily left, so this first run does
not prove both clients simultaneously healthy in64. The guest participant row
pointed to the host-owned shared runtime; a separate unused prepared instance
row was not treated as another active runtime.

Both clients subsequently displayed the native `STILL THERE?` inactivity card.
The guest auxiliary sent C0e frame6245 at 07:56:43.315794, then an inert empty
C20 frame6253; its primary sent C0e frame6265 followed by empty terminal C15
frame6266. The server rejected these post-departure cleanup tails. The first
private slice preserves1,398 frames/1,070,781 bytes, SHA256
`67f3f0ff16c3d53ba6f1d5c9ecb08bd600fbcd23c23490b0ab9ce2617240a5ed`.
The lifecycle and world workers confirmed the tail bodies require no new live
world authority. **Native inactivity caused the return to Orbit; it is not
claimed as a network desynchronization or travel failure.** Camera/stick travel
and memory hops alone did not reset the native gameplay watchdog. Subsequent
work maintains purposeful digital gameplay input and stick input on both
clients, including while operating the other client.

No Ghost interaction, kill, combat assist, objective completion, Results or
award occurred in that first run. Both games and the same server/main sessions
remained running. Normal card dismissal revealed the party had dissolved. A
bounded Orbit roster check was followed by ordinary Tower launches and native
Game Join. The leader's Current24 frame7062 at 08:04:55.076647 and guest's
Current24 frame7359 at 08:06:07.367126 preceded the guest's confirmed native
rejoin/Current24 frame7754 at 08:07:32.519410. Group Orbit at08:08:25 again showed
`Waiting for Fireteam Leader`. No snapshot restore, auth bypass, server restart,
new build, manually injected selection or progression write was used.

## Same-build second launch and host stall, 08:09–08:18 UTC

The normal paired Director relaunch admitted both again: leader primary14
Current56 frame8273 at08:09:48.444007 and guest primary15 Current56 frame8365
at08:09:51.373131, with their new auxiliary streams also56. Both received actual
fire/melee/reload and stick input. Leader56→48 at frame9611,
08:13:27.663568 preceded guest catch-up48 at frame10032,08:13:49.228801.
The guest's guarded measured exterior/interior approach hops passed.

The leader's next helper stopped **before any write** because its game traffic
had ceased. Last leader main FA was frame10146 at08:13:54.739514; primary14 C0f
frame10171 at08:13:58.956570, auxiliary16 C0f frame10167 at08:13:58.477040 and
auxiliary18 C06 frame10173 at08:13:59.115770. Two screenshots37 seconds apart
were byte-identical, original SHA256
`0948492b57d3ec2e27546bc78f62836ca7258a9468932c23883fbfb5611d93e4`.
The owned player and physics position remained unchanged after normal melee,
backward movement, jump and strafe inputs. There was no inactivity/error card.
PINE still reported running, RPCS3 consumed approximately700% CPU with all six
SPUs busy, and the guest continued sending fresh game traffic. These observations
establish a native stall; they do not identify its cause.

The private stall slice contains1,392 rows/2,317,933 bytes, SHA256
`c902adb24e3079f93f631f9e54fb7e4729e4967b705a5a58b7a49fe486bfb933`.
Matching server logs, SQLite backup, exact prior inputs, image/actor receipts,
RPCS3 log and thread snapshot were preserved. Only the stalled leader emulator
stopped, then restarted normally; the guest and server were retained. The
implementation/world workers received the precise orders for bounded read-only
review and normal rejoin guidance. No failed guard was bypassed. No mission
objective, kill or completion had yet been earned in this second run.

### Bounded pre-stall world publication audit

Read-only review of the preserved second-launch slice above inspected selected
account membership, sensor-stream framing/ownership headers, and entity epoch
rows for primary14/15, source auxiliary16/17 and target auxiliary18/19 through
08:13:59 UTC. A separate MSB-first parser used the understood fixed schemas and
checked complete extents and zero padding; it did not reinterpret unknown sensor
payloads or peer records. No malformed frame or concrete ownership/epoch ordering
fault was found in this bounded review. No production change followed.

The source room's first observed crossing sent S17 epoch1 fragments on16 and an
S2a epoch1 barrier on17, then S18 epochs2 and3 on both. At08:13:48.938457,16
received S2a epoch4 while17 received two S17 epoch4 fragments. Both then received
S18 epoch5 (frames10019/10020) and epoch6 (frames10023/10024), ending
08:13:49.020734. These transitions meet the understood current-or-next S17 and
exact-next S2a/S18 rules; the initial S04 baseline was outside this final-second
audit. No further entity barrier preceded the stall.

Final host membership writes advanced each stream's independent revision:

| Stream | Final revision order | Last snapshot UTC/frame |
| --- | --- | --- |
| Primary14 |64,65|08:13:50.515303 /10118|
| Source auxiliary16 |55,56,57|08:13:50.053979 /10099|
| Target auxiliary18 |26,27|08:13:50.518407 /10120|

The source's own control update retained its requested56. Peer snapshots
retained the other participant's Current48/Requested56, connected/reserved/entity
recipient masks3/3/3, and omitted the receiving participant's own slot. The
advertised48/56 bubble rows retained both group states. No membership revision
regression or unexpected own-slot replacement appeared in these final writes.
The latest target ownership publication was frame10052 at08:13:49.288811; its
existing host owner and generation1 were unchanged. There was no ownership map,
new membership snapshot or entity epoch change during the final approximately
8.6 seconds before the leader's last input frame.

The remaining host S05 rows parsed with sensor epoch0, increasing per-stream
sequence numbers and no stream-start or ownership update. Auxiliary16/18 rows
were empty status streams; primary14 carried only the41-bit F15 status record.
Last pre-stall rows were16 frame10161 at08:13:57.669570,14 frame10162
at08:13:57.681843 and18 frame10166 at08:13:58.290919. The guest continued sending
fresh traffic after all leader inputs ceased. The server continued periodic
outputs to the leader after the stall.

This is a negative result for the specific framing, revision and epoch faults
checked. It does not prove native receipt/application, validate all opaque sensor
semantics or UDP peer traffic, or establish an emulator cause. The native stall
remains unexplained; rendering/PINE liveness was not used to dismiss it. Raw
private provenance remains the1,392-row slice SHA256 recorded immediately above;
this redacted sequence is the standalone durable review record.

## Candidate 13 clean recovery trial, starting 08:24 UTC

The surviving guest's normal return to Orbit displayed cockatiel after its
orderly departure on candidate11. Normal dismissal kept the main session alive.
The restarted host's Orbit roster had only itself in Game, so no native
in-progress Join was available. The coordinator chose this unearned recovery
boundary for candidate13, which includes the qualified reservation-release and
inert departure-tail corrections. Both owned clients and the trial6 server
stopped normally; trial6's complete evidence and DB remain preserved.

Trial7 binary SHA256 is
`3be562879559a8e44d06500d552fa14b00e12f35439ee4427ea3719a3cf1d3fb`,
selected-source manifest
`02ab7d968d239944af0382e43d38bae07e4341342ca41e048e63a371b67b5fef`.
The coordinator reported full Go, focused race, PostgreSQL BAP and pinned
staticcheck passing against that exact source. A fresh copy of the immutable
version19 baseline retained SHA256
`473b96d7c447181a8208027fefc9e7e573eec5fa92630b0ecd70fc012f536bcc`.
Normal startup applied migration20 `durable-game-participants` at
08:24:43.225257945 UTC. A read-only query verified the table and zero participant
rows before game boot. Both original signed identities/profiles and LLVM
clients were retained, with no selection or progression injected.

## Candidate 13 native campaign completion and remaining host stall, 08:30–08:50 UTC

Host `pair-follower` loaded public Tower Current24 at frame301,
08:30:21.559516 UTC. Guest `pair-leader` loaded Current24 at frame550,
08:31:09.154975, then accepted native Game Join and the joining confirmation.
Its new Tower connection reported Current24 at frame909,08:32:20.160883.
Group departure produced Orbit with `Waiting for Fireteam Leader` at08:33:00.
The old public guest Tower stream rejected one post-leave identity-only profile
delta at08:32:10.390; the worker classified this separately from an empty world
withdrawal. It did not prevent native Join or group Orbit.

Both selected normal Director The Dark Within, Level3 Easy. Their primary and
auxiliary streams admitted normally. Forward travel then established:

| UTC | Native role/account | Primary Current | Frame |
| --- | --- | --- | --- |
| 08:34:22.912807 | Host / pair-follower | 56 | 1391 |
| 08:34:25.907116 | Guest / pair-leader | 56 | 1482 |
| 08:35:04.423740 | Host leads | 48 | 1921 |
| 08:35:40.229769 | Guest catches up | 48 | 2411 |
| 08:36:48.770674 | Guest leads | 64 | 3038 |
| 08:37:07.674216 | Host catches up | 64 | 3195 |

The other endpoint remained in its prior bubble during each initial crossing.
Both primary streams remained fresh and responsive together in64. The guest's
measured approach screenshot clearly renders the host's native avatar/nameplate,
original SHA256
`a540d9acc1263b28e95918a9086b54c5a27d6b68d487fc462a41a0d9895fdd46`.
Real melee, reload/fire and bounded stick inputs maintained both clients during
all in-world waits. Reverse crossing was not repeated or newly claimed.

Host Square deployment at the measured Lunar door supplied real interaction
evidence; the shared runtime reached revision10, phase `enter_hive`. Both then
entered the actual first-wave room and died to visible Thrall melee. The route
helpers stopped when the playable camera ended. Normal native respawn recovered
both without a server/client restart or state restore. Fresh player owners were
qualified independently, then the existing bounded600-second vitality helpers
provided fixed100x player limits plus damage refresh. Their private journals
retain each observation and write. Replaying the already-fired room trigger did
not produce a second signal; the helpers reported that limitation. No sensor
or objective state was changed to satisfy it.

Actual melee earned one kill for each player. The shared runtime's individual
stats at revision36 were host kills1/deaths1 and guest kills1/deaths1, aggregate
kills2/deaths2. The guest crossed the real west-stair objective and the runtime
entered `combat`. A host attempt to use the stair hop stopped before writing
because the physics reader found no unique live body; it was not bypassed or
blindly retried. The host remained playable in the first-wave room. The healthy
guest used the qualified Gotra player-floor approach and a real Striker Super.
Super inspection found energy already1.0, so the requested refill made no energy
write. No enemy health, completion counter or mission sensor was edited.

The actual Wizard kill advanced the shared runtime to revision41 `hive_cleared`:
host kills1/deaths1, guest kills2/deaths1, aggregate kills3/deaths2. Both native
clients displayed Mission End with8 seconds remaining around08:45:08. Private
completion logs applied the two recipient rewards at08:44:47.705/.760.
The read-only earned DB subsequently showed both accounts' distinct award and
item receipts,3500 receipt XP and two unique items each, with no pending outbox.
At level40, receipt XP is not claimed as a level increase.

The guest reached native `ACTIVITY REWARDS` with the two score rows. The host
instead stopped sending game traffic during the countdown. Its last main FA
was frame8263 at08:45:05.173292; primary5 last C06 was frame8303 at
08:45:09.404691. Its Mission End8 screenshot remained byte-identical across
normal reload, jump, strafe and backward inputs, original SHA256
`aa57dc476cccf1130a0b4684e5f652231682e447fdb1c6e70400c502d89ef1fb`.
Owned actor position/camera remained unchanged. Guest primary6 stayed fresh on
Results. Both owned vitality helpers were stopped first, then a final bounded
input test left the host unchanged. No server warning/error accompanied this
stall. It is not an inactivity return or proven server/emulator cause.

The earned DB was backed up without adding progress or rewards, SHA256
`d6aeaedbf90cbbe614ba208a70422da1cb810ef72f8eb85d8f2259b5e279dff0`.
A private two-direction slice covering08:44:30–08:46:30 preserves1,057 rows and
544,582 bytes, SHA256
`8a0f37ff3ffbfe90eac1ffe58203db91e61ce752f083b38ab8be94f9c52e5db9`.
Server logs, assist journals, native RPCS3 log, input/image/actor receipts and
thread snapshots were retained. A bounded native GDB capture detached cleanly,
but its missing executable/sysroot initially limited symbol resolution; a second
explicit-file/sysroot capture was requested. Independent packet and reward
workers received exact provenance for read-only comparison.

**Accepted so far:** native paired launch, staggered forward56→48→64 with both
healthy together, actual Ghost interaction, normal individual respawn, separate
real kills, shared Wizard completion and two private durable rewards. **Still
pending:** the host's native Results screen, settled group Orbit after completion,
and the cause/recovery of the repeated host stall. A full uninterrupted paired
completion pass is not claimed.

The second bounded native GDB capture verified host PID3149004 / container
PID100642 and exact emulator SHA256, then set `/proc/PID/root` as sysroot and
explicitly loaded `/proc/PID/exe` before attaching. It suppressed frame arguments,
used no breakpoints, calls or register writes, and detached cleanly. The private
79,360-byte result has SHA256
`aa6d93eb69435e8d92f316746625695efd86b555a53585eaf7a6b95d0e0a889c`.
The coordinator found SPU threads in `rsx_iomap_table::lock` and VM writer-lock
paths while PPU threads waited. This describes the sampled native wait; neither
its cause nor a safe repair is established. Both owned vitality helpers were
already stopped and a further normal input test left the host unchanged.

Six compact native previews and standalone provenance are retained in
`captures/rpcs3/analysis/20261016-fireteam-candidate13-native/`. Their README and
manifest explicitly preserve the remaining host Results/final Orbit gaps.

A final bounded owner-run lock/register capture selected the exact native LWPs
and verified the executable load bias. It detached cleanly in less than one
second. Its7,887-byte private output has SHA256
`e4fca7d66af07b5aa573db9b2b5b61ce25725fe7c7a6e4619946cf526aef4923`.
SPU PCs had moved among lock, MFC-command and JIT paths; the sampled VM read bits
were0x3f, exclusive bits0 and all64 sampled range entries0. The worker found no
persistent exclusive holder. These observations do not justify a configuration
flip or lock write. The coordinator stopped live RE and retained the original
emulator binary/configuration.

During the prolonged diagnostic hold, the healthy guest subsequently showed the
normal `STILL THERE?` return-to-Orbit card, original image SHA256
`23ec68463e124e26ee74817bcb167137d772b1de6b16903504fce92901d0442a`.
Its main heartbeat remained fresh. This is inactivity after the guest's already
observed Results, not another native stall. No new card input, combat replay or
reward mutation followed. The coordinator is preparing and independently
reviewing an earned-postgame recovery path; native restart awaits its exact
qualified build and explicit GO.

## Reviewed earned-postgame continuation, starting 09:22 UTC

The coordinator qualified a separate diagnostic continuation launcher, SHA256
`3cf5f6f8ca74f9680acc33ff14726700c1b3789252fcb54bfffca44c8625ef92`,
source manifest SHA256
`f3563c8a0d0172a7c47efceda3d882fceda5fa05c80a406eef961f470e01bcf4`.
Its focused, race and pinned staticcheck checks passed. Independent review
compared all59 preboot tables and the schema against the immutable earned
snapshot. Ordinary candidate13's binary/configuration and all trial7 evidence
remain preserved; this launcher is explicitly an earned-state diagnostic, not
a new unassisted completion run.

Trial8 copied the earned DB byte-for-byte, SHA256
`d6aeaedbf90cbbe614ba208a70422da1cb810ef72f8eb85d8f2259b5e279dff0`.
Before startup it retained the same shared runtime revision43/postgame, host
kills1/deaths1, guest kills2/deaths1 and39 items per account. Full-row
fingerprints were recorded for change detection. Review allows normal delivery
to move the four existing mission items into backpacks, consume pending delivery
references and set discovery flags; that is not new loot. Item identities/counts,
awards, XP, quests and earned mission progress remain semantic invariants.

After explicit coordinator GO, both owned clients and the trial7 server stopped
normally. Trial8 started at09:22:05 UTC with the same strict signed authentication,
seednone, certificates, network and original custom LLVM emulator/profiles.
The only continuation setting was
`D1_EARNED_FIRETEAM_POSTGAME=dark-within-cbb4dee7a58793ccee6a9f75c21d9298`.
Both clients cold-booted and authenticated normally, selecting their original
Titans at09:25:35. No combat, player assist, mission sensor or reward was replayed.
The launcher requires a normal native party/Director selection and each fresh
source56 Current/Ready/Started gate before presenting the stored earned Results.
Its presentation clock is freshly based; it is not claimed as the original run's
elapsed time. Results and final group Orbit still require actual native evidence.

## Continuation staging stalls before earned mission selection, 09:33–09:57 UTC

The first continuation setup reached host Tower Current24 frame577 at
09:33:40.065219 and guest Current24 frame838 at09:34:33.632590. Native Game Join
and guest re-entry Current24 frame1263 at09:36:05.370856 succeeded, followed by
paired Orbit at09:36:49 (`Waiting for Fireteam Leader`). Before any Dark Within
selection, the host stopped responding in Orbit. Its main1 last FA was frame1474
at09:37:05.361478. Repeated normal menu inputs left the exact same screenshot,
SHA256 `b231cbaca508523ed57a43b6406540ff9c4a126a06425a76690a5cb22ad99c46`.
A native Silver tutorial happened to be visible; initial tutorial suspicion was
superseded by unchanged images plus stopped game traffic. No Silver purchase was
performed. This was another native stall, not proof that the Silver card blocks
the Director. No earned Results hook or mission replay had occurred.

The private Orbit slice contains151 rows/128,020 bytes, SHA256
`f8dff4c9d9595a75b68b8371faf41dfe87cfa07a9f32b4c3af3522e7c41b1192`.
Server/native logs and a consistent post-stall DB were preserved. On coordinator
instruction only the stalled host emulator restarted; the guest and server
remained live. The original host reauthenticated normally, with no401, and
selected its Titan at09:45:27. The healthy guest had already reloaded Tower
Current24 frame1718 at09:44:09.144616. Original host identity/leader role remained
required for the earned continuation.

The host's normal subclass-details view was opened and closed to advance the
native tutorial. No subclass trait was purchased, equipped or reset. Its roster
cursor carried across menus, so screenshot-confirmed pointer positioning was
used for Public and the Director. The guest received bounded real jump/strafe
upkeep throughout. The host then launched Tower as a public guest of the healthy
client, independently of fireteam leader role. Its C03 frame2613 at
09:51:48.625023 received S04 frame2617 at09:51:48.629577 (about4.55ms). It sent
further state/heartbeat traffic through frame2720 at09:52:04.498795, then stopped
without reporting Current24. Two fly-in screenshots111 seconds apart were
identical, original SHA256
`06646d459b2d97ac368786c273af55cede6a4d4559c7a4bb9f1ba968eb38b73a`.
No server warning/error or unanswered admission was observed.

The private Tower slice preserves281 rows/159,014 bytes, SHA256
`64866d175c677a525f49d8b65a2d71bd5dfb2f0d0a1d52c5ec753b0e709e70aa`.
Matching server/native logs and a consistent `post-tower-stall.sqlite` backup
were retained. The coordinator ended identical restart attempts and assigned a
bounded read-only comparison of the two containers' configuration, markers and
resources. Only stalled `.22` stopped; healthy `.21`, the server and earned DB
remain preserved. No emulator configuration or graphics marker was changed.
No combat/assist, Dark Within selection or earned Results presentation happened
in this continuation staging. Actual paired recovered Results/final Orbit are
still pending a concrete setup correction or isolated migration.

## Targeted stopped-client cache isolation, 10:08 UTC

The read-only comparison found matching emulator/ELF/configuration, launch script,
container resources, markers and network. Both had free disk/inodes and no OOM
counter. The concrete difference was cache contents: the repeatedly stalled
`.22` had an additional unused nested cache, and common shader/pipeline files
were different. This did not establish cache corruption or a causal fix.

With coordinator authorization, only stopped `.22` cache contents were moved to
a dated sibling backup. Its mounted cache root inode stayed unchanged, avoiding
Docker bind-mount replacement ambiguity. The old emulator PID still existed as
a one-thread zombie, confirmed before mutation; it was not a live cache writer.
Healthy `.21` stayed running in Tower with bounded digital and stick input.

At10:08:33,435 immutable published `.obj.gz` CPU objects (100,221,255 bytes) from
the healthy cache were copied using the two exact active game PPU prefixes and
SDK SPRX prefixes. Source inode/size/mtime and SHA256 were checked before and
after reading, and destination hashes matched. No shader/pipeline cache, mutable
SPU `.dat`, temporary file, log or cache database was copied. The failed cache
backup remains private on the host; the private manifest SHA256 is
`366c7e212a814d96e393d7d9a3b174a622ec5e258fa472f5dbbb95cf80e813b9`.
The original binary, ELF, configuration, RPCN/MAC/savedata, network, healthy
profile, server and earned database were unchanged. One normal `.22` recovery
attempt started with fresh shader/SPU state and visible advancing compilation.
This is an isolation experiment; native recovery remains to be demonstrated.

## Earned native Results and settled group Orbit accepted, 10:13–10:20 UTC

After the cache isolation, original `.22` host reached actual Tower Current24
frame4732 at10:13:40.723838. Healthy `.21` was visible in the world. Native Game
Join produced a two-account fireteam with `.22` explicitly marked Fireteam
Leader. Both were sending fresh Current24 traffic. The same public room allowed
this party join without another world socket. The host's normal8-second Triangle
hold took both to Orbit at10:16:35–37; the guest showed Waiting for Fireteam
Leader. The host remained responsive through the Dark Within Director selection,
passing the earlier Orbit failure point. Successful staging follows the cache
experiment but does not prove a cache defect or a causal fix.

The reviewed diagnostic earned launcher was unchanged. New host primary10
reported source56 Current at frame5653,10:17:57.423323; guest primary11 reported
Current56 frame5756 at10:18:00.385229. Auxiliary12/13 also reported56. Each own
fresh Current/Ready/Started gate was required by the launcher. At10:18:36 both
actual native ACTIVITY REWARDS screens were independently viewed: host
pair-follower own1 kill/0 precision/1 death with two own item icons and guest
peer2/0/1 with private placeholders; guest pair-leader own2/0/1 with two own icons
and host peer1/0/1 with private placeholders. No combat, gameplay sensor,
assistance or award was replayed in this continuation. The freshly based Results
presentation clock is not the original elapsed time.

At10:19:00.667221 the host pressed actual Triangle for8 seconds to Continue.
Primary host Current=-1 frame6155 arrived at10:19:08.486326; guest frame6172 at
10:19:08.507294. Native host Orbit at10:19:18 and guest Orbit at10:19:20 both
showed two ships and account cards; the guest showed Waiting for Fireteam Leader.
Both accepted normal cursor input at10:19:40–41. At the bounded settled check
both mains remained fresh (guest conn0 within5.4s, host conn8 within4.4s), with
no close error. Thus native paired recovered Results/private display and normal
final group Orbit were observed, separate from the interrupted ordinary13
combat run. This does not convert the two runs into an uninterrupted pass.

Consistent normal SQLite-backup-API snapshots after first Orbit at10:19:32 and
after settling at10:20:09 were byte-identical,48,590,848 bytes, SHA256
`f30f46c2a4e5ef39bdfa0ee992ee8ada6337004e5b6b8b7a8607ea200fcf3443`.
There was no separate pre-Continue backup; native Results images and wire traffic
preserve that earlier milestone. The original trial7 earned snapshot remains
unchanged. Independent semantic59-table comparison is recorded separately below.
The stable private full trace is4,651,544 bytes, SHA256
`bb9dc17ae253e63aa445678082bc17b32547a696fcd6acad81536282e3ffcef7`;
its10:17:20–10:20:30 Results/Orbit slice is908 rows/1,591,496 bytes, SHA256
`21f6c2078e07a7aa134e09c789289a1b623364987adb4a27c1800dbbe5b011cd`.

Durable small previews and nonsecret timing/build/cache metadata are in
[captures/rpcs3/analysis/20261016-fireteam-earned-postgame-native/README.md](../captures/rpcs3/analysis/20261016-fireteam-earned-postgame-native/README.md),
separate from the ordinary candidate13 native evidence and the diagnostic
continuation helper provenance. Private raw traces/DBs/original images stay on
the host. The final accepted path was actual ordinary13 travel/combat/completion
plus reviewed earned Results/Orbit continuation; reverse crossings and a shared
cooperative checkpoint wipe remain unvalidated.

On coordinator instruction, at10:20:33 the two owned emulator processes stopped
through `rpcs3ctl`; final status reported no emulator processes/PINE. The owned
trial8 server exited, and bounded upkeep/mirror/helpers stopped. The unrelated
sleeper and strikes containers remained running. No configuration/marker/binary
change was made; regenerated disposable `.22` cache remains, with its original
full contents preserved separately. The earned launcher remains isolated in
trial8 and is not the default production server.

### Final durable continuation provenance and independent audit

The world/publication lane finalized the reviewed diagnostic continuation record
at [captures/rpcs3/analysis/20261016-fireteam-earned-postgame-continuation/README.md](../captures/rpcs3/analysis/20261016-fireteam-earned-postgame-continuation/README.md).
Its 39,129-byte patch applies to the exact candidate13 parent, changes only three
call sites and adds two isolated helper/test leaves. Patch SHA256 remains
`4a601e873eef4d740fe8acf620de494dbfd69ff676447bc6863932e1e10b47df`.
Source/build hashes, exact snapshot guards, focused/race/staticcheck validation,
fresh admission/whole-write semantics and the native Results/Continue/Orbit
links are retained without the private DB, raw traffic or binary.

The [independent read-only database audit](../captures/rpcs3/analysis/20261016-fireteam-earned-postgame-continuation/independent-db-audit.json),
SHA256 `b2833615c93a4b4106ebf48b8ce4b9f0ed5258de874b97508451fbdce815591b`,
passes all 59 tables, complete schema, integrity and foreign-key checks. Forty-nine
tables are exact. Ten deltas are fully accounted authentication/session/resource,
captured preference flags and delivery bookkeeping. Original runtime43 bytes,
43 events/23 receipts, all 33 database awards/seven shared award receipts, XP,
quests, history, profiles, equipment and currencies remain unchanged. The four
existing mission items retain identities, ownership and counts. Their ordinary
recovery delivery was already present before final Results; this audit does not
attribute delivery specifically to Continue. The final settled backup precedes
teardown and retains the original guest participant active1 row exactly.

Independent visual review matched all four durable Results/Orbit previews to
the native owner's original/preview hashes. The final accepted evidence remains
ordinary candidate13 travel/combat/completion plus a separate exact-earned native
Results and responsive group Orbit continuation. No uninterrupted mission pass,
reverse travel, cooperative checkpoint wipe or causal cache repair is claimed.
No production source changed while finalizing this provenance.
