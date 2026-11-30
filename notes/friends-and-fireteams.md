# Friends and fireteams

October 16, 2026: a fresh signed-RPCN two-client trial now passes native Tower
fireteam formation, group orbit, and normal Director launch of **The Dark
Within**. Both clients report their own starting bubble (Current 56), render
one another, and replicate ordinary controller movement. Their authenticated
participants share one encounter runtime. Candidate 13 additionally passed
staggered 56→48 and 48→64 crossings, reunions, actual Ghost deployment, normal
respawn, individual kills, and the final Wizard kill. Both received the mission
end countdown; durable private completion receipts and emitted scoreboards were
verified for both. The guest reached native Results, but the host client stalled
eight seconds before Results. A separately reviewed earned-state continuation
then displayed native Results on both clients and returned both to shared orbit
through normal Continue input. Each displayed its own reward items and the
correct personal statistics. The guest remained with the original leader, and
both clients responded to input in orbit. This establishes presentation and
group exit after a restart, not an uninterrupted two-client completion. The
native stall's cause is not established; successful continuation after isolating
one client's mutable caches does not prove that its cache caused the stall.

The prior October 15 launch failed with **honeydew** because generated mission
admission rejected the host's `SARequestPeerReservation` (`0x0c`) and created a
separate runtime per account. The repair also covers native guest primary and
auxiliary C03 requests that arrive without preceding service selection: each
claims the exact live host-issued manager token and reservation using its own
authenticated account. See
`progress_logs/2026-10-15-fireteam-bubble-validation.md` for the original failure
and `progress_logs/2026-10-16-fireteam-native-repair.md` for the current trial.

The October 15 repair now implements authenticated generated **campaign**
group admission. A live native host reservation identifies a pending
account/character projection; only that guest's own validated service lease and
C03 activate durable participation. One encounter runtime is shared, while each
account retains four replication roles, private investment and delivery receipts.
Primary player sensors use authenticated player slots independently of those
roles. Native managers have distinct membership/entity lifetimes; a catalog name
alone cannot merge concurrent old/target world managers. Shared membership wire
revisions follow successful writes, including when older owned loads and newer
peer snapshots interleave. Personal statistics, combat XP, completion rewards
and quest receipts retain their source recipient.

The ordinary live run establishes initial load, mutual visibility, staggered
crossings, shared objective progression, combat, and private rewards. The earned
continuation separately establishes both visual Results and post-mission group
orbit. Compact evidence and continuation provenance are retained under
`captures/rpcs3/analysis/20261016-fireteam-candidate13-native/`,
`captures/rpcs3/analysis/20261016-fireteam-earned-postgame-native/`, and
`captures/rpcs3/analysis/20261016-fireteam-earned-postgame-continuation/`.
This admission policy is
limited to generated story activities. Strikes/raids are not enabled by this
change. Cooperative wipe/reset and reconnect checkpoint parity remain outside
those native proofs. The October17 shared checkpoint implementation now
qualifies every exact admitted current life, coordinates per-player reset and
fresh readiness, and preserves live state on precommit revive. Focused
runtime/race checks alone do not establish native recovery. The subsequent
[Dark Within trial](../progress_logs/2026-10-17-darkness-implementation/earth-moon-story/pair21-first-reset-object-review/receipt.json)
accepted one same-room shared wipe, reset, rearm and restored Ghost interaction
with ordinary passage. Normal production24 then demonstrated an actual Revive
with ordinary control, and a 64/48 split with per-client restriction ON/OFF,
ordinary respawn and regroup; these are joined in the
[remaining-party receipt](../progress_logs/2026-10-17-darkness-implementation/shared-party/native-production24-remaining/receipt.json).
Production25 also passed the remaining guest's first new death and checkpoint
recovery after the original leader confirmed Change Character: native release
preserved guest slot 1, one retry restored its own fresh player, restriction
rearmed and ordinary movement worked. The
[independent promotion review](../progress_logs/2026-10-17-darkness-implementation/shared-runtime/native-diagnostics/promotion25-native-review/receipt.json)
qualifies the natural main-roster timing and first-cycle scope. Precommit
shared-countdown cancellation and the stronger all-dead incompatible-map
fallback retain offline coverage without a native acceptance claim; ordinary
Revive or split respawn does not establish those cases. See the current
[shared runtime contract](../progress_logs/2026-10-17-darkness-implementation/shared-runtime/README.md)
and
`progress_logs/2026-10-15-fireteam-mission-repair.md` for the implementation and
validation ledger.

September 16, 2026: RPCN friendship, Destiny friend presence, invitation delivery
and invitation acceptance callbacks are verified with two headless RPCS3 clients.
**Orbit formation, normal UI departure, and joining a leader already in Tower
Plaza are verified with mutual visibility and replicated controller movement.** The server
publishes live resource7 state from participation reports. **Roster → Game →
Join Fireteam is also verified between non-friends already in the same Tower.**
Nearby friend-request/invite actions have not been verified live.

Evidence and provenance: `captures/rpcs3/20260916-friends-fireteams/` and
`progress_logs/2026-09-16-friends-and-fireteams.md`. Emulator observations are
distinct from retail hardware ground truth.

## Responsibility split

| Layer | Role and current result |
| --- | --- |
| RPCN / NP | Friends, pending requests, acceptance/removal, game presence and invitation attachment transport. These exist already. |
| D1 main BAP | Resolve NP names to account keys (C17/S18), provide public character/activity pages, and provide join target information. Resource7 is synthesized from the live client participation report. |
| Native client / Demonware | Consume the join target, enforce joinability, negotiate the peer connection and fireteam. Delivery of an NP invitation does not establish membership. |
| D1 activity BAP | Reserve/admit players and maintain activity/world membership after negotiation. A Tower follower binds to a live host reservation without a separate Director request. |

There is no reason to introduce a separate website friends database as a fallback
for absent RPCN friendship. RPCN has dedicated `AddFriend` (8), `RemoveFriend`
(9), pending-request acceptance, login friend snapshots and presence updates.
RPCS3's Qt RPCN settings dialog supports username-based friend management; the
in-game Home Friends page in the tested custom build supports accepting/removing
friends and accepting game invitations. Both players must use the same RPCN
service. The trial used the local protocol30 service, not the public RPCN service.

An actual AddFriend command followed by acceptance through the guest's Home UI
established friendship. Restarting the guest preserved it; Destiny then displayed
the friend as `In Orbit`, with the correct character level and Light. RemoveFriend
was exercised through the protocol during cleanup and returned success.

Presence on accepting a new friend can lag until activity change/relogin:
`FriendNew` supplies online status but the inspected RPCN acceptance path does
not also publish the current game presence. Do not treat an initially empty
Destiny roster as proof that friendship failed.

## Initial trial: direct join and invitations

The corrected-identity trial produced these distinct main-stream requests:

1. Opening friend details subscribes (C0c) to resource6 keyed by the friend's
   account. The server sends S0d status200 but no corresponding state.
2. Pressing **Join Fireteam** subscribes to resource7 for that account, then
   unsubscribes resource6. Resource7 also gets only status200. About 12 seconds
   later the client unsubscribes resource7; fireteam membership stays at one.
3. **Invite to Fireteam** invokes `sceNpBasicSendMessageGui`: mainType3,
   subtype1, features `0x780002`, one recipient, subject `Play Destiny!`, empty
   body, 112-byte attachment. RPCN delivers it to the other client's Game
   Invitations page.
4. Accepting the invitation reaches Destiny's
   `sceNpBasicRecvMessageAttachmentLoad(id=1, ...)`, then subscribes to resource7
   for the inviter. Again there is only a status reply, then unsubscribe about
   14 seconds later. It does not form a fireteam.

These observations predate resource7 implementation. The tested Home invitation
implementation reaches Destiny's receive path;
its age alone is not an explanation for failed group formation. Upstream's
[Game Invites Home UI work](https://github.com/RPCS3/rpcs3/pull/19128) changes
callback timing/routing, but applying it would not supply missing BAP resources.

## Native resource7 consumer

Headless Ghidra on the unmodified 1.24 ELF, plus read-only PINE inspection:

- `0048768c` initializes `investment_joinability_manager` (string `0130589c`),
  singleton `01ad6150`, decoded state size `0x1f8`.
- `004877e8` starts an idle manager with a target NP identity; `00487200`
  advances the state machine. State1 resolves the identity to an account key;
  state2 calls `00486b5c` to obtain join resources.
- `00486b5c` looks up resource7/class0 by that account key. Its u64 at `+8`
  must be nonzero and becomes the key for resource7/class1. `0011ddf0` converts
  class1's payload at `+8` into a 60-byte peer record. That routine checks a
  leading value `0x4e`, then calls `0099e380` with output length `0x3c`; the full
  envelope is now recovered from C02be as described below.
- The manager also waits for the target's resource2 compact activity data.
  Once both are available, it advances to state3, tests joinability through
  `0074bc84`, then state4 invokes `0074a15c` with the target peer record.
- Resource lookup `0047e3cc` indexes
  `manager + 0x49398 + type*0x60 + class*0x10`. Each descriptor contains
  offset/count/stride/schema. The manager pointer is at `01ad5fa4`; the older
  default globals in `resolve_bap7b_descriptors.py` do not apply to this build.

The server encodes the following player-details and join-target resources.

| Resource/class | Schema | Decoded stride | Observed role |
| --- | --- | --- | --- |
| 6/0 | `808018dc` | `0x10` | Player-details link; target key at `+8` |
| 6/1 | `8080188a` | `0x3e8` | Player-details state; nested participation roster at `+8` |
| 7/0 | `8080192c` | `0x10` | Account key → join target key |
| 7/1 | `80801899` | `0x98` | Join target key → peer connection data |

The invite sender starts at `00118a64`, passes a `0x70`-byte attachment at
`00118be8`, and includes a 60-byte peer record. Receive paths `001189f0` and
`00118cc8` read into `01a16070`, check length112 and set the pending flag at
`01a160e3`. Consumer `00118c14` returns the first48 bytes separately from the
following60 bytes. The final four attachment bytes remain uncharacterized.
Do not commit live attachments: they include peer security material.

## Nearby friend requests and invitations: emulator issues, not yet live verified

Inspection of the tested RPCS3/RPCN source identifies additional obstacles:

- `sceNpBasicAddFriend` builds a zero-length ADD_FRIEND message, but the shared
  `sceNpBasicSendMessageGui` validation rejects zero-length messages. Dedicated
  RPCN AddFriend works; this NP wrapper does not reach it in this build.
- The RSX send-message UI populates recipients from online existing friends,
  ignoring the game's supplied target when building choices. Generic ADD_FRIEND
  would use SendMessage29, which does not create a pending friend relationship.
- RPCN SendMessage rejects INVITE recipients who are not friends. If Nearby
  uses the same NP invite route, this also requires emulator/RPCN work. A live
  Nearby action or hardware capture is needed to establish that route rather
  than assuming it.

Source anchors: RPCS3 `Emu/Cell/Modules/sceNp.cpp`,
`Emu/RSX/Overlays/overlay_sendmessage_dialog.cpp`, `Emu/NP/rpcn_client.cpp`,
and `rpcs3qt/rpcn_settings_dialog.cpp`; RPCN
`src/server/client/cmd_friend.rs` and `cmd_misc.rs` in
[RPCN upstream](https://github.com/RipleyTom/rpcn).
No emulator/game patches were made for these issues in this spike.

## Server fixes and next implementation

Two prerequisites were fixed and verified in game:

- Never infer the caller's NP identity from the first C17 lookup. Destiny can
  query a friend before self. Use the authenticated/bound account name; a friend
  lookup must not overwrite it. This restores distinct self/peer account keys.
- First-login settings must not emit sparse appearance deltas for character
  rows that have never been installed on that stream. Track installed rows and
  invalidations; preferences still persist. Both clients completed first-run
  settings without the former Porcupine disconnect.

For an authenticated or explicitly bound account, resource6 publishes the
subject's owned member key, emblem and display name to self and to admitted
peers in the same Tower. A remote subscriber that already received the subject's
compact character can resolve the same character link and read the aggregate
player count. Member identities and equipment require self or admission to the
same room. Key retention is bounded. Queued publications recheck their
subscription, character and applicable admission lifetime.
Departure clears only the old lifetime, including after Current clears or the
activity closes. C16's connection nonce may rotate; the stable first32 identity
bytes include hardware, opaque `Unknown08`, account and character. The parent6
request and link are account-keyed; the link target and details child use the
subject's selected character key, matching the compact resource2/1 lookup.
The leading neutral `Unknown00` assignments are explicit server policy, not
retail identity-name claims. Native layouts and the reviewed capability are in
`progress_logs/2026-10-26-visual-semantics/presentation/P27-kind6-provider031.json`
and `P27-resource6-source-diff050.json` in that directory. The paired trial
`P27-participation-display-name-result127.json` observes the subject-only literal
`P27 ALPHA` in the remote **Fireteam Members** row, with matching actual resource6
wire and native cache; the compact header retains its ordinary name. This is one
cold observational name witness. The initial account-keyed target missed the
compact character lookup and displayed **In Orbit** while both players were in
Tower. The corrected key path is source-qualified in
`P27-resource6-target-domain-source129.json`; the paired recheck
`P27-target-key-result185.json` joins the actual character-keyed page and native
cache to **Tower // Social**, with the same member literal and ordinary header.
The compact `80801810` activity field is a signed content selector: retained
index1 selects the installed Tower name and Social type, then the details model
passes both localized values through its formatter to that text. This bounded
observational role is recorded in `P28-compact-activity-result233.json`; the key
fix was not an isolated activity-index treatment. The optional body character
key and the outer compact child key are separate encoded locations; the retained
full record duplicates the selected character key, while its sparse companion
omits the body key (`P28-compact-body-key235.json`). Their mismatch precedence is
not established.
Subject disconnect withdraws the link and native details, but the open modal
retains a cached name row. The null-link CUI branch bypasses the collection
refresh, so that cache limit remains separate from the corrected key lookup.

Remaining work includes offline details, Nearby friend requests/invitations and
validation of cards for additional activities. Resource7 publication
and native orbit admission are now implemented as described below.
Do not manufacture a joined roster from an invitation or a matched reservation.
Keep session/address/security data ephemeral and account-authorized; never expose
private inventory pages through the public peer cache.

The 26 available decrypted hardware BAP files scanned here contain C0c types
0/2/4 only, no6/7. This excludes undecrypted September pcaps. A retail capture of
friend details → join in orbit → leave, plus Nearby add/invite, would directly
cover the missing exchanges. Existing public-world captures remain useful for
the later activity reservation layer, but cannot replace this discovery state.


## Live join-target implementation (September 16 continuation)

The retail registry at `01896d50` resolves resource7 class0 (`8080192c`) to
wire token `3ae14227`, and class1 (`80801899`) to `a7952170`. Resolve schema
banks using the signed-shift `schema_bucket_index` helper; masking ten bits
loses bank1024 for these handles. External field-reference hashes are not row
tokens.

C02be is wrapper `808016cf` around participation `8080193c`. Its path `1.2`
is `808018fe`, the same connection envelope as class1 field1: a presence-marked
counted byte array (capacity128; native peer envelope length78), then an opaque
64-bit stamp. The decoder walks schema fields, supports sparse reports, and
retains the entire live envelope. It does not assume a fixed byte offset or
persist/replay peer credentials.

Class0 links the requested account to class1. The implementation uses the
account as both row keys, publishes full resource7 snapshots with contiguous
per-subscriber revisions, handles C0e unsubscription, and revokes targets when
the authenticated main stream closes. Destination streams cannot revoke a
still-live main target. Foreign resource pages bypass self-account projection.

The first live implementation trial formed a two-player fireteam immediately
through the guest's **Join Fireteam** menu action. Both clients displayed two
ships in orbit; the host had the leader marker and the guest displayed
**Waiting for Fireteam Leader**. The guest then left via Circle / Proceed.
No game executable changes were needed.

Joining the leader after its solo Tower load additionally produces a native
host C0c peer reservation and guest activity C03, without guest Director
matchmaking. Such followers must bind to the live host's reserved slot before
normal shared-world admission. Replaying a separate solo bootstrap strands the
follower in the approach animation. The new binding verifies the request's
character against the authenticated account's selected character, matches the
first32 identity bytes against the live reservation (the final nonce changes),
and rejects occupied slots, retired worlds, and capacity overflow.

Leaving a fireteam invalidates the caller's own public pages0/2. Subsequent C0c
self-subscriptions must receive their full snapshot and ordered deltas too;
excluding self from the public cache handler left a blank level0/Light0 card.
The cache remains account-scoped and excludes private inventory.

After an in-progress join, a follower may send C0d to retire an old peer-cache
entry targeting the connected leader. It cannot revoke the world host's
reservations: treat that cleanup as a no-op, not a fatal disconnect. Connected
members remain reserved; actual releases still require the world host.
Self public-cache hits also retain the existing initial-load acknowledgement
side effect; remote-account subscriptions do not advance the caller's bootstrap.

Remote compact activity replies also project the latest C02be network field0
(`808018db`) into compact field4. Sparse reports merge by presence. The launch
fixture's stale blocking flag otherwise leaves an already loaded friend marked
**Fireteam is Matchmaking**. Native `0074bc84` checks privacy at public state
`+0x22` and blocking flags at `+0x23`; the live Tower report clears the latter.
This public projection does not feed client reports back into self loading.

Final live proof: `captures/rpcs3/20260916-friends-fireteams/formation/`.
On a3950x, a guest joined after the leader had already reported Plaza, both
rendered one another, and controller movement remained replicated after more
than three minutes. Both emulators were running and both activity streams had
fresh traffic. That run recorded an incorrect **In Orbit** label.

### Friends card viewed from orbit

The card resolves the account's resource6 link, looks up the selected character
in resource2 and uses its signed activity index. The server publishes the index
of the joined primary activity service for the current character generation.
Returning to orbit publishes −1 even while the Director retains its previous
selection. The server refreshes an open subscription on participation reports
and samples the joined service again when the details page opens.

The card's player count is independent of that index. Native `007a6918` takes
the larger of the number of displayed member rows and the signed byte at roster
offset `+0x3d9`. In a paired run the host reported 0 in orbit, 1 alone in the
Tower and 2 after the guest joined. The remote card projects just this bounded
aggregate. The account-bound and same-room pages also include the subject's
owned member row. With both players in the Tower the separate **Fireteam
Members** list still showed only the selected subject (1/6), while **Player
Count** showed 2/16. The roster screen showed both fireteam members.
[Paired Friends-card screenshots](../captures/rpcs3/20261130-friends-card/orbit-tower.jpg).


## Joining from the Game roster (September 16)

The nearby list is labelled **Game**. Two independent Tower occupants, with empty
RPCN Friends lists, successfully formed a fireteam through Game → player →
Join Fireteam → Proceed. The target must permit joining: the default Friends
Only policy blocks non-friends; Public allows them. Both clients rendered green
fireteam nameplates and controller movement after the guest reloaded the Tower.
Evidence: `captures/rpcs3/20260916-friends-fireteams/nearby/`; investigation and
failed trials: `progress_logs/2026-09-16-nearby-fireteam-join.md`.

An October 30 recheck isolates `JoinPolicy.Privacy` in that retained open-menu
comparison: decoded `1→0` (three-bit value+1, encoded `010→001`) removes the
Friends Only refusal and enables Join for the same selected non-friend host.
Complete host participation reports change only Privacy; capacities 5/5,
blocking flags and public-state companions stay fixed in the guest's compact
records. Native `0074bc84`, called in mode1 at `0088a898`, supplies the matching
friendship-dependent denial predicate. This is a bounded one-way result; native
friendship flags and the exact enabled-picture clock were not sampled. Other
values, friend bypass and forwarding aliases remain unverified. See the
[accepted Privacy review](../progress_logs/2026-10-26-visual-semantics/equipment/privacy-root-review001.json)
and its hashed original capture references.

Three server lifecycle details matter:

- Remote compact-page subscriptions need live privacy/joinability deltas, with
  ordered revisions and unsubscription. A snapshot alone leaves the Join button
  disabled after the target changes Friends Only to Public.
- Activity C0e is a graceful departure, not main-account transport failure. Keep
  the main stream alive and prevent late old-stream cleanup from deleting the
  replacement admission. C16 publishes the departing identity's new nonce while
  retaining its original account/character binding.
- Membership slot field2 is a **disconnect reason**, not a role. Native group
  +0x248 stores the signed reason; the four-bit wire value is reason+1. Retail
  June9 frame2819 uses reason6 (wire7) to terminate a peer. Sending it on membership
  departure lets the surviving host release its reservation with C0d even though
  the fireteam P2P transport is still connected. Clear the reason to0 on release,
  reservation and admission, or the reused slot immediately leaves again. The
  specific official name of subtype6 remains unknown.

The host then issues a new C0c reservation and the guest C03 rejoins the existing
world. Clearing authority/masks alone left the old native reservation cached and
stranded the guest on black. This path uses normal native negotiation; no roster
or gameplay patches and no memory writes were used in the successful clean run.
The final trial retained fresh activity traffic for 225.54 seconds after rejoining,
then closed the guest roster and responded to further controller movement. An
earlier roster freeze after 145 seconds did not recur; its cause is unestablished
and is recorded in the progress log.

An abrupt guest stop after the final trial also produced host C0d reservation
release while the host remained active. The explicit termination therefore
applies to transport loss as well as graceful C0e departure.
