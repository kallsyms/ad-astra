Runtime002 preserved the separately owned row1/row5 accounts, profiles, keys
and level 2/Light 8 gameplay fixture from the closed PublicSlots run. Fresh main
and activity connections passed the corrected self-identity preflight and
settled together in Current24 Tower. The observer had one fireteam member,
an empty Friends list and the correct Public host selected in Game details.

Two fixed recipient-only controls ran sequentially in the same open popup:

| Historical field | Values | B result | Restoration |
| --- | --- | --- | --- |
| `JoinPolicy.BlockingFlags` | 0→1→0 | Grey Join; “Fireteam is Matchmaking” | Refusal removed; Join re-enabled |
| `JoinPolicy.FriendSlots` | 5→0→5 | Grey Join; “Not Enough Space on Fireteam” | Refusal removed; Join re-enabled |

Each actual whole write changed only its one leaf in the final nine-byte Join
child. The account-link and original compact siblings, opaque companions and
complete host participation reports stayed byte-identical. All six native
target reads matched the intended policy bytes; both complete 48-byte A2 rows
equaled their A rows. Each screenshot followed its matching native read and
has a recorded time bracket and original hash. No Join action occurred.

Flags restoration and a fresh native 5/5/0/0 baseline were required before
FriendSlots capture. PublicSlots 5, Privacy 0 and all blocking flags 0 held during
the second contrast. The FriendSlots result establishes the contribution of
that exact alternate capacity in this shared-session context, without claiming
RPCN friendship semantics or a direct sample of the contact-pointer comparison.
The literal details label remained “In Orbit” despite the actual Tower guards;
native compact activity 1 held throughout.

Root 262 accepts the BlockingFlags field and existing encoded 0/1 cases, including
the historical constant symbol. Root 263 accepts the exact historical FriendSlots
field. Current source spelling corrections to `SessionMemberSlots` (legacy JSON
`FriendSlots`) and `JoinBlockedMatchmaking=1` are separate infrastructure work;
the frozen private binary, case IDs and source IDs are preserved here. Other
bits, values, forwarding aliases and admission-policy behavior remain unverified.

`wire-native-proof002.json` joins actual packets, independent native-schema
decoding, siblings, native rows and original views. `originals002.json` records
the six screenshot brackets. The independent review is
`infrastructure/public-join-fields-runtime002-independent-review001.json`.
`closure002.json` records both restorations and all three owned containers
exited with PID 0 before this evidence work. Bulk raw traces stay ignored because
they contain peer credentials.

The custom RPCS3 runtime was `fe2b034f…a12a`, with PPU/SPU LLVM and NVIDIA Vulkan.
The private server binary was `dffce503…d3ef`. The boot ELF uses
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`;
the matching source ELF uses
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No additional runtime, production behavior change, commit or push is needed.
