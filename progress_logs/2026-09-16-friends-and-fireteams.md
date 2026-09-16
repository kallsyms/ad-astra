# Friends and fireteams investigation — September 16, 2026

## Baseline and isolation

Starting server revision: `f580deb`. Two headless custom RPCS3 clients on
`a7950x`, accounts `RPCS3_7KCJ0UIUcU` and `D1TowerGuest`, self-hosted RPCN
protocol 30. No game logic patches added. Boot image provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Controls use `tools/rpcs3ctl.py`; source/build is the existing custom
`8c36f4a6` branch, including remote pad, PINE and earlier game-invitation UI.

A separate server/container, `d1-fireteam-20260916`, uses addresses
172.30.13.6/.7 and an isolated SQLite snapshot. Production is unaffected.
The alternate IP must be added inside its network namespace after startup.
Original client configs were saved under `/run/fireteam-backup/config.yml`.
Temporary traces/screenshots are under `.d1/runlogs/fireteam-20260916` and
`/dev/shm/d1-fireteam-20260916` on the remote host; these are working evidence,
not durable artifacts.

## Login prerequisite found

The host's first-login settings write (C0a token02bd, 1092 bytes) elicited
an unsolicited sparse character appearance P0 row and P4 selected-character
row before character selection. Only the account P4 row had been installed.
The client immediately reported Porcupine and closed main. This matches the
native record-identity check documented in `notes/client-errors-controller.md`:
a new sparse row omitted the identity field required to initialize it.
Preferences did persist and the retry reached orbit/Tower.

Fix: track emitted character rows per parent/account on each connection,
including full reset and empty-body invalidation. Persist preferences normally,
but emit appearance deltas only for installed character rows. A regression
covers first login, separately installed P0/P4 rows and character invalidation.

The old guest test fixture also predated complete DB inventory projection: it
contained only two items and no native completion history. Copying history alone
was insufficient for a sound baseline. Replaced the test binding with a fresh
`friend-guest` clone of the migrated host, containing 20 items and distinct keys.
This is explicitly isolated demo setup, not new-user account behavior.

## RPCN / RPCS3 static findings

RPCN supports AddFriend, RemoveFriend, pending requests, acceptance, online
status and game-specific presence. RPCS3 exposes username-based management in
its Qt RPCN dialog and request acceptance/removal in the in-game Home menu.
The latter initially showed an empty Friends page as expected.

Local source issues to verify against the live game:

- `sceNpBasicAddFriend` constructs ADD_FRIEND with size0 and no attachment,
  then `sceNpBasicSendMessageGui` rejects every size0 request. Consequently the
  wrapper cannot reach its dialog in this build.
- The RSX send-message overlay builds its recipient choices exclusively from
  online existing friends, ignoring preselected recipients supplied by the
  game. It later inserts the selected friend into the original recipient set.
- An ADD_FRIEND generic message goes through RPCN SendMessage, which forwards
  the message without adding a pending friend relationship. The dedicated
  AddFriend command is separate.
- RPCN's SendMessage handler rejects INVITE recipients that are not friends.
  Need establish whether Destiny Nearby uses that route or native P2P.
- The emulator has the earlier Game Invites Home page. Its acceptance uses
  `CELL_SYSUTIL_NP_INVITATION_SELECTED`; newer upstream work changes acceptance
  routing. Reference: https://github.com/RPCS3/rpcs3/pull/19128 .

To exercise the actual RPCN friend-request protocol independently of the game
wrapper, while both clients were stopped, a TLS connection pinned to the local
RPCN certificate logged in using the host's existing local config and issued
AddFriend8 for D1TowerGuest. RPCN returned success. Request acceptance remains
for the guest's native Home UI. Credentials were not printed or copied into
tracked files; no friend relationship was inserted directly into the RPCN DB.

The settings fix passed live on both clients after deleting only their isolated
account preferences and replaying normal screen-bounds, brightness and subtitle
setup. Both reached character selection without Porcupine. BAP now emits just
P4 account preferences and completion at that boundary; no premature appearance
rows. Focused BAP + DB suites passed. Test clone contains the host's full stored
inventory; RPCN names and runtime keys remain distinct.

Corpus pass: 26 `decrypted_bap.jsonl` files under tracked hardware traffic,
including reruns, contain Director request subtypes 1/2/3/4 only (counts
296/212/53/53). This count is not an audit of undecrypted September pcaps, nor
proof that a subtype cannot be used for fireteams. Earlier 22-file join-correlation
analysis remains in `notes/private-server.md`.

## Native friend / invitation trial

Guest Home -> Friends -> Pending Friend Requests showed the host's request;
Cross and Cross accepted it. The host received `RPCN: Friend added: D1TowerGuest`.
The guest subsequently froze with a Vulkan `VK_ERROR_DEVICE_LOST` assertion
in `vk::wait_for_event`, independent of the accepted RPCN relationship. Restarting
the emulator preserved friendship. Host Destiny roster subsequently showed
D1TowerGuest and its status `In Orbit`.

A concrete local-harness identity bug appeared on the restart: guest C17
context6 asked for the host's name, then context19 asked for its own name.
`handleLocalIdentityLookup` assigned the first queried name as the caller's
identity, breaking self/peer lookups and leaving guest orbit level/light at0.
Changed this to bind names from the authenticated or explicitly IP-bound account
at session creation. Requests never assign identity. Regression covers an initial
friend lookup with an uninitialized caller name. Harness account display names
must match their RPCN names; signed authentication already provided this binding.

Before the corrected-identity restart, the host's Roster -> Friend -> Invite to
Fireteam reached `sceNpBasicSendMessageGui` with mainType3 (INVITE), subtype1,
features0x780002 (bootable, expiry120min), recipient count1 and subject
`Play Destiny!`. Confirming the RPCS3 send dialog delivered the invite to the
guest's Home -> Friends -> Game Invitations page. Accepting it caused Destiny
to call `sceNpBasicRecvMessageAttachmentLoad(id=1, ...)`; the older Home-menu
implementation **does** reach this game's receive path. This establishes native
invitation delivery, not successful fireteam admission (identity was wrong).
The client then unsubscribed a public resource (C0e). A clean identity retest
is needed before attributing that behavior to the group protocol.

## Corrected-identity retest and admission boundary

After restarting both clients and assigning the bound host account its real RPCN
display name, both selected level2/Light8 Titans and reached orbit. Guest Roster
showed the host with the correct card. Direct Join Fireteam was enabled. Opening
friend details requested main C0c resource6, and clicking Join requested resource7.
Both received only S0d200; there was no resource7 publication. The client dropped
that subscription approximately12 seconds later and remained solo.

Guest Invite to Fireteam delivered a new invitation to the host's Home UI.
Accepting it again reached `sceNpBasicRecvMessageAttachmentLoad`; this time with
correct identities, the host requested resource7 for the guest, then unsubscribed
about14 seconds later without joining. This rules out the earlier bad identity
as the entire explanation for admission failure. Durable screenshots and a
bounded, security-material-free event extract are in
`captures/rpcs3/20260916-friends-fireteams/`.

Headless RE traced `investment_joinability_manager` from initialization
0048768c to state2 function00486b5c. It explicitly waits for resource7/class0
(account→target key), resource7/class1 (target→peer data), and compact resource2.
Live descriptor reads at `*(01ad5fa4)+49398+type*60+class*10` gave schemas
8080192c/80801899, decoded strides10/98. Resource6 uses808018dc/8080188a,
strides10/3e8. All offsets above are hexadecimal. See the current notes for the
receive/send callback addresses and limits. Generic static schema dumps alone
did not establish trustworthy wire encoders; none were guessed into the server.

## Nearby trial limit

Guest reached Tower as the world host. The other client's Tower launch failed
at07:35:08Z with `tower join has no peer reservation`; retry failed again
at07:40:40Z. Both advertised routable Docker endpoints (.11/.12:3074), and
runtime configs reported `Derive MAC from PSID: false`. Do not classify this
as a proven resource7 failure: the world admission path is separate.

The guest later stopped responding to pad/Home actions and its screenshot/FPS
froze. RPCS3 logged a fatal RSX segfault reading00000000000000f0 and explicitly
froze emulation at process elapsed12:09. This confounds the later admission
retry. The earlier failure's cause remains unresolved. Consequently Nearby
add/invite was not exercised, and this run is not evidence that either works.
The static NP/RPCN obstacles remain hypotheses for that particular game UI route.

## Verification and cleanup

Full `go test -p 1 ./...` passed with both server fixes. The final BAP suite
passed after adding coverage for full-parent reset as well as child invalidation.
Go edits were formatted and `git diff --check` passed. No production deployment,
game logic patches or RPCS3 source changes were made.

Stopped both tracked RPCS3 processes and the isolated `d1-fireteam-20260916`
server. Restored each client's `/run/fireteam-backup/config.yml`. With clients
stopped, sent dedicated RPCN RemoveFriend9 using the original host's local config;
it succeeded and removed the test friendship. That removal was protocol-tested,
not UI-tested, because the guest renderer had frozen. Original shared-world
server containers and their DBs were left untouched.

## September 16 continuation: resource7 and orbit formation

Implemented the live C02be path1.2 decoder and resource7 publisher. Tokens were
resolved from the running 1.24 registry (correct global01896d50, signed bank
selection), not inferred from external reference hashes. The complete78-byte
client envelope and64-bit stamp are retained, with sparse updates supported.

At08:49:42 UTC, D1TowerGuest selected Join Fireteam for RPCS3_7KCJ0UIUcU. Resource7
was published and the native clients formed a fireteam by08:49:44. Both orbit
views showed two ships and both account cards; guest displayed Waiting for
Fireteam Leader. Screenshots: `captures/rpcs3/20260916-friends-fireteams/formation/`.
Circle, then Proceed, removed the guest normally.

Leader then loaded Tower Plaza. At08:54:19 the guest joined from its friend list.
The leader sent a native world peer reservation (mask3), guest opened an activity
stream, but the server replayed a solo bootstrap because it had no Director
binding for this fireteam follower. Guest remained in the approach animation.
Implemented reservation-based Tower binding before C03 handling, requiring the
scoped account's selected character and the exact first32 reserved identity
bytes. Added rejection tests for absent reservations, other character keys,
occupied slots, retired rooms, and full instances.

Trials use the same certificate/manifest-only ELF and custom headless RPCS3
containers documented above; no further game or emulator patches. Local work
and raw connection envelopes remain ignored under `.d1/runlogs/fireteam-20260916/`.


### First reserved-world trial and delayed release

At09:01:48 UTC the guest was bound to the leader's reserved Tower slot1 and
received the shared world. Both players rendered; controller movement on the
guest appeared on the host. At09:03:38 the guest sent C0d (generation1, request18)
targeting the connected leader's identity. The server treated a non-world-host
release as a fatal protocol error, closing activity and main streams (Weasel).
Changed this stale follower cleanup into a no-op: followers still cannot revoke
host reservations, and connected members remain reserved. Added a regression
assertion that follower cleanup neither errors nor changes reservation state.

### Repeated join/leave: self public-page subscriptions

The final-build orbit retest formed successfully at09:12:39 UTC, then the guest
left through the UI. Its C0e invalidated pages0/2 for itself, followed by repeated
C0c requests for its own account (every~18 seconds). The existing public cache
handler skipped `peer == s`, so only status200 was returned. The guest's card
became blank/level0/Light0 although stored character state was unchanged.
Allowed those self re-subscriptions to receive the cached full snapshot plus
ordered deltas, using the same account-scoped cache as remote subscribers.
Extended the public-resource test to exercise both self and remote subscribers;
private inventory requests still cannot enter this path.

The self-cache regression also checks that a self cache hit advances the existing
initial-load acknowledgement once. Remote public subscriptions must not advance
that bootstrap. This preserves the old first-login side effect while adding
actual resource replies on re-subscription. Full Go tests and staticcheck pass.

### Renderer pause during extended dwell

The09:24:00 guest join reached Plaza and both clients rendered one another;
guest controller movement was visible on the host. At09:26:09 guest traffic
stopped, while the server connections initially remained open. PINE reported
paused and RPCS3 logged an RSX-thread segfault reading0xf0 in the NVIDIA module.
Do not count frozen screenshots or open TCP connections as continued play.

This matches the deferred `vkUpdateDescriptorSets` failure already documented
in `notes/rpcs3-world-driving.md`. The tested binary contains the existing
`D1_RPCS3_EAGER_DESCRIPTOR_UPDATES` probe, but these trials had omitted it.
Restored `D1_RPCS3_EAGER_DESCRIPTOR_UPDATES=1` for both clients, matching the
established September13 shared-Tower launch configuration. This is reuse of
an existing emulator workaround, not a new game/client patch or renderer fix.

### Late join after the leader finishes loading

The first eager-descriptor trial stalled the guest renderer in the roster while
PINE still reported running. Its screenshots were identical and the RSX thread
was spinning. The host continued playing in Plaza. Restarting only the guest
exposed a separate protocol issue: Join Fireteam was disabled with **Fireteam is
Matchmaking**, although the host had already loaded.

Headless decompilation of `0074bc84` checks the public peer's privacy byte at
`+0x22` and blocking flags at `+0x23`. C02be network field0 (`808018db`) is the
same schema as compact activity `80801810` field4. The host's live report had
leaf `(5,5,1,0)` (biased values decoded), but the public cache still contained a
launch tuple with blocking flags1. Added a sparse-merged live public joinability
view, appended to remote compact-page replies. Self loading resources remain on
the existing state machine; client participation is not echoed into that path.
The regression checks preservation of privacy/capacity/flags across sparse updates.

### Verification host fallback

A7950x stopped sending SSH banners during the last rebuild/restart. Moved the
final trial to the already installed custom RPCS3 pair on a3950x (build label
`0.0.42-19737`, remote pad/PINE and eager-descriptor probe present). Once a7950x
answered again, stopped both trial emulators and the isolated server, and
restored their original config backups.

A3950x uses its existing local RPCN container at172.30.13.4, restarted for this
trial; reciprocal AddFriend commands established the two test accounts there.
A new isolated database was seeded with `tower-solo-gold`, then cloned with
`tools/clone_local_account.py` into `friend-guest` (20 items, distinct IDs).
Both clients completed first-run settings. Saved their original configs in
`/run/fireteam-backup-20260916/config.yml`; enabled LLVM and the existing eager
Vulkan descriptor probe for the run. No new emulator/game source changes.

### Final protocol trial on a3950x

The updated server formed the orbit fireteam through Join Fireteam. Both ships
and both level2/Light8 cards appeared; the guest displayed Waiting for Fireteam
Leader. Normal Circle/Proceed departure returned it to a solo orbit without
losing the card.

Host activity joined at10:02:59 UTC and reported Plaza bubble24 at10:03:23.
The local menu helper had a hard-coded a7950x trace-download path despite its
`--host` option, so its completion wait was interrupted. Independent PINE and
the correct a3950x trace verified the host was in-world; this helper's interrupted
summary is not the result of the game trial.

After the host had finished loading, the guest's Join Fireteam button was enabled
(no stale matchmaking error). Host reservation mask3 arrived at10:05:13, guest
activity C03 at10:05:15, and it was admitted to slot1 of the existing world.
Guest reported Plaza at10:05:38. Both clients rendered the other avatar with
green names. Guest left-stick movement changed its position in the host view;
host movement was also exercised. No memory writes or new client patches.

Final pre-cleanup trace records419.06 seconds of host activity traffic and282.23
seconds of guest traffic after admission, both in bubble24, zero leave requests
and zero reservation-release requests in this successful trial. Both PINE states
were running. A further guest movement after220 seconds was visible on the host;
this excludes the frozen-renderer/open-TCP false positive from the earlier run.
Durable screenshots and redacted event summary are in
`captures/rpcs3/20260916-friends-fireteams/formation/`.

Validation: `go test -p 1 ./...`, `.d1/bin/staticcheck ./...`, gofmt and
`git diff --check` passed. Focused tests cover sparse live connection/joinability
reports, resource7 account scoping and revocation, self versus remote public
projection, reservation/character/capacity admission, and non-authoritative
release handling. Live coverage is direct friend joins in orbit and existing
Tower Plaza; other missions/strikes, resource6 and Nearby actions remain outside
this verified result.

Cleanup completed: stopped only the two trial emulators and isolated D1 server
on each host, restored both hosts' saved RPCS3 configs, and returned a3950x's
local RPCN container to its initially stopped state. Test friendships remain
in the local RPCN databases for reuse. Raw traces/DBs remain ignored; no
production deployment was changed.
