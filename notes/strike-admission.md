# Strike host reservation and admission

The first multiplayer strike stall has three server-side causes: ignored C0c
reservations, ignored identity-only C15 updates, and a solo bootstrap that would
overwrite live membership state and misinterpret its changed revision numbers.
`v2/internal/bap/strike_admission.go` handles those host-side exchanges under
`-experimental-strike-peers`. This is statically tested; joint guest insertion
has not been verified with this change.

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

The host's identity-only C15 updates produce live S0b deltas. Later bootstrap
rows preserve that identity and reserved peers while retaining their own world
changes. Membership revisions increase monotonically. A live-to-captured
revision mapping keeps cumulative C24 acknowledgements attached to the correct
bootstrap phase: for example, live revision 9 can acknowledge captured phase 7
after two inserted membership updates. Treating that as the old phase 9 would
skip the peer-publication step. Acknowledgements of unsent revisions cannot
advance startup.

## Remaining admission work

The guest must bind its C03 to the host's reserved world. The current generic
story binder associates each account with its own launch; it must gain an
explicit shared-strike admission path, validated against the guest's account,
reservation identity and launch generation. The guest then needs the host's
membership/global/world state, its own disjoint entity allocation, and correctly
projected player sensors. Private strike and public Rocketyard streams must
stay distinct throughout. The Tower implementation is a useful model for these
steps, but its player scene cannot be reused as a strike scene.

The new code deliberately leaves the experimental flag disabled by default.
The next live trial should first establish that C0c receives S0b with mask 3,
the host identity update is echoed, and the guest proceeds to C03. Only then
can that trial establish the next actual client-side wait; the static tests
are not evidence of a completed multiplayer mission load.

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
