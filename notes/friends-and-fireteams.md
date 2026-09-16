# Friends and fireteams

September 16, 2026: RPCN friendship, Destiny friend presence, invitation delivery
and invitation acceptance callbacks are verified with two headless RPCS3 clients.
**Orbit fireteam formation is not implemented/verified.** The server acknowledges
the required resource7 subscription without publishing its contents. Nearby
friend/invite actions have not been verified live.

Evidence and provenance: `captures/rpcs3/20260916-friends-fireteams/` and
`progress_logs/2026-09-16-friends-and-fireteams.md`. Emulator observations are
distinct from retail hardware ground truth.

## Responsibility split

| Layer | Role and current result |
| --- | --- |
| RPCN / NP | Friends, pending requests, acceptance/removal, game presence and invitation attachment transport. These exist already. |
| D1 main BAP | Resolve NP names to account keys (C17/S18), provide public character/activity pages, and provide join target information. Resource7 is missing. |
| Native client / Demonware | Consume the join target, enforce joinability, negotiate the peer connection and fireteam. Delivery of an NP invitation does not establish membership. |
| D1 activity BAP | Reserve/admit players and maintain activity/world membership after negotiation. Existing Tower/strike admission is not yet proof of generic orbit fireteams. |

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

## Direct join and invitations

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

Thus the tested Home invitation implementation reaches Destiny's receive path;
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
  wire encoding of this envelope still needs recovery.
- The manager also waits for the target's resource2 compact activity data.
  Once both are available, it advances to state3, tests joinability through
  `0074bc84`, then state4 invokes `0074a15c` with the target peer record.
- Resource lookup `0047e3cc` indexes
  `manager + 0x49398 + type*0x60 + class*0x10`. Each descriptor contains
  offset/count/stride/schema. The manager pointer is at `01ad5fa4`; the older
  default globals in `resolve_bap7b_descriptors.py` do not apply to this build.

The live descriptors establish the following decoded layouts, **not yet wire
encoders**:

| Resource/class | Schema | Decoded stride | Observed role |
| --- | --- | --- | --- |
| 6/0 | `808018dc` | `0x10` | Link for player-details resource; full semantics pending |
| 6/1 | `8080188a` | `0x3e8` | Player-details state; full semantics pending |
| 7/0 | `8080192c` | `0x10` | Account key → join target key |
| 7/1 | `80801899` | `0x98` | Join target key → peer connection data |

The invite sender starts at `00118a64`, passes a `0x70`-byte attachment at
`00118be8`, and includes a 60-byte peer record. Receive paths `001189f0` and
`00118cc8` read into `01a16070`, check length112 and set the pending flag at
`01a160e3`. Consumer `00118c14` returns the first48 bytes separately from the
following60 bytes. The final four attachment bytes remain uncharacterized.
Do not commit live attachments: they include peer security material.

## Nearby actions: emulator issues, not yet live verified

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

Next work is resource6/7 codecs, live session publication (including the
02be participation updates), authorization/privacy checks, subscription updates
and invalidation, then native orbit P2P admission and activity launch as a group.
Do not manufacture a joined roster from an invitation or a matched reservation.
Keep session/address/security data ephemeral and account-authorized; never expose
private inventory pages through the public peer cache.

The 26 available decrypted hardware BAP files scanned here contain C0c types
0/2/4 only, no6/7. This excludes undecrypted September pcaps. A retail capture of
friend details → join in orbit → leave, plus Nearby add/invite, would directly
cover the missing exchanges. Existing public-world captures remain useful for
the later activity reservation layer, but cannot replace this discovery state.
