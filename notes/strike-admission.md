# Strike host reservation and admission

Shared strike admission is not available in the production server. The
experimental adapter and its flag were removed on October 3 because reliable
peer application replication and shared wipe semantics remain incomplete.
Solo Devils' Lair uses generated mission state; shared Tower remains separate.

The September 14 two-client trial verified initial insertion, named avatars,
movement and firing, but did not establish complete strike replication.
Historical evidence: `captures/rpcs3/20260914-strike-pair/` and
`progress_logs/2026-09-14-strike-pair-live.md`. The native findings below remain
useful for a future complete implementation.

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
