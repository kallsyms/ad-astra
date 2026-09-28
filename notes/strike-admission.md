# Strike host reservation and admission

Two-player Devils' Lair admission is verified live under
`-experimental-strike-peers`: native 2/3 search, shared private/public worlds,
mutual named avatars, movement and firing. The September 14 trial used two
headless custom RPCS3 clients on A7950X with separate RPCN accounts. Evidence is
under `captures/rpcs3/20260914-strike-pair/`; run history is in
`progress_logs/2026-09-14-strike-pair-live.md`.

## Native evidence (PS3 1.24)

Headless Ghidra examined the unmodified 1.24 ELF. The decompiler incorrectly
treats several GCC register-save trampolines as non-returning calls; critical
claims below were checked against original PPC instructions, not solely the
truncated decompilations. Bounded instruction extracts and the binary hash are
in `captures/ps3/analysis/20260914-strike-admission/`.

| Address | Behavior | Server implication |
| --- | --- | --- |
| `273f5c`, especially `273ff8..274054` | Builds C0c with a word copied from membership, a count, and 40-byte identities. `2740ec` selects message kind 12. | Use the existing reservation codec; the 45-byte live request is one peer. |
| `13db80` | Copies the word at membership `+4`. | C0c's first word is **Groups/generation**, not S0b revision or an independent request sequence. The live request is generation 1 while the last S0b is revision 2. |
| `1dac78` | Searches the reserved mask at `+502c`, comparing eight identity bytes at slot stride `250`. | Match the peer network identity and publish its reserved bit. Colliding network identities cannot represent two different accounts safely. |
| `33b844`, especially `33bc44..33bcc0` | Checks the reserved-slot lookup while reconciling established P2P participants. It sends C0c only when absent from both replicated reservations and the local cache; a reserved result marks the participant in the mask passed to `913cd0`. | An S0b reservation delta releases this check. Repeated empty search results or a generic heartbeat do not. |
| `275690`, `271174`, `2758a8` | Cache pending reservations by eight-byte network identity; remove after the release path and disappearance of the reservation. | Preserve reservations through bootstrap updates, then handle C0d explicitly. Do not erase them opportunistically on a heartbeat. |
| `337b38`, `1dab84` | Another admission predicate requires the peer to be reserved **and connected** (`+5028`), and the word at peer-identity pointer `+188` to equal -1. The latter field's semantic name was not established here. | Reserved and connected are distinct stages. Do not fabricate a connected peer when only C0c has arrived. |

The previous two-emulator trace has host activity S0b at frame 1400 with
revision 2, generation 1 and masks `[1,1,0]`; C0c at frame 1406 requests one peer.
C15 frame 1407 contains 171 bytes, identity scalar fields 0/2/3/5/6/7, and
identity arrays 1 (128 bytes) and 8 (8 bytes). It has no world delta, extra
state, or goal state. The existing authority decoder already decodes this
shape. The missing part was applying it to the host's membership and retaining
it across later capture-derived deltas. The opaque peer array remains opaque;
there is no new claim that every byte of it is understood.

## Implemented state rules

Each strike's private and public activity stream has a separate membership
state, protected by the activity mutex. Reservation batches are atomic, limited
to three slots including the host, idempotent for a repeated peer, and checked
against the current generation. The reserved bit does not set connected or
entity-recipient bits. C0d clears only an unconnected reservation and restores
the empty-slot authority fields used by the existing retail Tower codec.

The host's identity-only C15 updates produce live S0b deltas. Generated
membership preserves identity, reservations and connected guests across world
changes. Revisions increase monotonically. C24 acknowledges only sent live
revisions; duplicate/reordered acknowledgements cannot regress the retained
value. Startup follows decoded peer/load/readiness state, not the old captured
revision mapping. Extra reservation or identity updates therefore cannot skip a
peer-publication step.

September 26 replaces the captured admission path with generated service/core
state. The earlier two-client trial is historical acceptance of the behavior;
the rewritten implementation still awaits the scheduled remote trials.

## Shared guest admission and limits

Guest C03 binds to a matching reserved identity in the authenticated account's
matchmaking cohort. The shared launch retains separate private strike and
public Rocketyard memberships. Each guest receives the host's global/world
state and sensor topology, its own disjoint entity allocation and transport
sequence state, and player sensors projected from connected character keys.
C15 updates merge the guest's requested/current world references. Host commands
reach guests; C11 regenerates a full scene from current retained host authority
with a fresh transport sequence. Repeated C03 does not allocate again. Guests
reuse the host's ambient world lifetime rather than constructing another
population controller.

The private player sensor layout is key `4786c0e0`, family 12, first slot 5;
the public layout is `eaaf16e2`, family 12, first slot 0. These reuse the common
player codec with activity-specific layouts, not a Tower scene. The initial
ownership topology contains 22 entries. The host remains authoritative; the
guest does not receive fabricated sensor ownership.

The live result establishes initial two-player admission and replication in
level-8/Normal Devils' Lair. Three-player insertion, shared strike bubble
crossings, strike host migration/rejoining, and completing the strike are not
verified. The experimental flag remains opt-in.

## Reproduction

```sh
/opt/homebrew/opt/ghidra/libexec/support/analyzeHeadless . destiny \
  -readOnly -noanalysis -process EBOOT.1.24.elf -scriptPath tools \
  -postScript GhidraForceDisasmDump.java \
    0x273ffc 0x80 0x13db80 0xc 0x1dac78 0xe0 0x33bc44 0xa0 \
  -log /dev/null -scriptlog /dev/null

go test ./v2/internal/bap -run 'TestStrike.*(Reservation|Membership|Admission|Ack)'
```

The script forces analysis instructions in the read-only project and Ghidra
discards those analysis changes. It does not patch an ELF or a running client.

## Shared-world trial findings (September 14)

The guest C03 now binds to a reservation in the same matchmaking cohort. Each
private/public world retains its host membership, disjoint entity allocation,
22-entry sensor topology and activity-specific player layout. Guest transport
sequences remain separate from the host's, and C11 refresh requests receive a
full scene. These changes remain under the experimental flag; the two-player live
insertion and mutual-visibility trial passed.

Two additional admission failures have concrete native/wire explanations:

- Membership contains bit-packed references to the other activity service.
  Byte-only token rewriting and caching before that rewrite preserved the
  captured public service ID in private `Current.Peer.Owner`. Native `350cd8`
  compared that with the live target service, set phase 16 at `351014`, and
  failed with cockatoo through predicate 36 in `35eadc`. The old repair rewrote complete 64-bit references before caching. The generated
  path now serializes admitted service references directly.
  The reduced comparison is in
  `progress_logs/evidence/20260914-strike-pair-live/identity-mismatch.json`.
- Peer identity/public-resource helpers were enabled only by `SharedTower`.
  A strike lookup of the other online name consequently returned the caller's
  own account key. The subsequent olive predicate 21 calls `35cdec`, whose
  continuation checks failed character/data loads through `4885c8`. Enabling
  these helpers for experimental strikes resolves names to the correct account
  and serves public pages 0/2, preserving the existing exclusion of private
  inventory page 4. Public snapshots must also be cached by (page type, account key): later
  fixture rows for unrelated captured accounts otherwise evict the live
  profile. Run 16 verifies the corrected lookup and snapshot path through
  fly-in and mutual in-world visibility.

Live-trial stability limit: after over three minutes in-world the guest RPCS3
frame and BAP traffic stalled, with concurrent RSX illegal-fragment-opcode
errors; the host continued. The cause remains unresolved. The recorded mutual
visibility/movement precedes that stall; see the evidence README and progress
log for the exact boundary.

The generated guest peer exception is bounded by the admitted Strike cohort.
The host ambient service must be exactly `strikeAdmission[1].host` and
`mission.sockets[1]`, with a current lease and mission binding. Private primary
streams derive the ambient lifetime from that host; they do not normally own
one themselves. Named peer owners must be admitted auxiliary participants in
that same lifetime. Another account in the admitted experimental pair is
allowed; an unrelated same-destination service is not. Ordinary solo
same-account/character validation remains unchanged.
