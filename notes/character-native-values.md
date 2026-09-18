# Character scalar unlock source

Selected character schema80801714 field12 is a fixed1024-entry signed32 array,
with outer presence and no per-entry presence. Schema80805bc7 uses width32 and
bias0x80000000. Persist semantic signed values in character progression_json
under `native_values`; nil means no trusted baseline and omits field12.

`ApplyUnlockSourceToMergedState` case7 (`00c5b350..00c5b3c8`) reads source
integers from character+5800. The active80a5f24b row's second table maps121
entries (count at130, eight-byte records at140: public hash,u16 runtime,u16
reserved). The source getter is investment vtable+158. Merged scalar entries
have presence byte1 at+2000+8*runtime and the value at+2004+8*runtime.
Therefore omission of wire field12 is not itself evidence that merged presence
is zero: this path sets presence when the selected resource exists. The prior
client object initialization remains relevant.

Exact native demo baselines are embedded in
`v2/internal/investment/demo_native_values.json`, including capture provenance
and payload hashes. Fresh explicit demo DB creation initializes them; existing,
imported and real characters receive no inferred scalar baseline. Reopening
never restores cleared values. Trusted `UpdateCharacterProgression` validates
any persisted baseline as exactly1024 signed32 entries. No client request or
quest counter inference grants scalar updates.

| Source | Nonzero decoded slots |
| --- | --- |
| Tower June08 character-select frame152 |32=700,36=100|
| Guardian inventory frame403 |32=100|
| June16 Amanda1280 |32=-1,36=100,83=100|
| June16 Zavala1614 |32=-1,36=100,83=200|

All unlisted slots are zero. Slot32 joins publica97c7cb0/runtime01e1;36 joins
0e192786/01ff;83 joins1aa5b459/0365. The last changes100→200 between Amanda and
Zavala. None of these three runtime IDs occur as opcode10 operands in the
verified144 main Director compound expressions. No Director-fix claim follows
from these values alone.

Owned progression projection replaces field12 in full snapshots and existing
field12 deltas, even when the outgoing fixture contains different values.
It adds the stored array to full selected inventory snapshots whose field12
was absent, and omits it for characters with no baseline. Other sparse updates
remain sparse. Tests compare all1024 native demo entries and verify signed
extremes, account ownership, persistence, absence and idempotence.
