# Combat, checkpoint, door and timing follow-up — 2026-10-03

Requested follow-up research after the section2/section3 workaround spike.
Starting server revision: `826f797`. Prior uncommitted research notes and
evidence were preserved. No emulator was started, no game state was modified,
and no production Go/JavaScript behavior changed. This pass changes offline
inspection tooling and documentation only.

## Method and provenance

Read current protocol, Guardian, Lair, interaction and clock notes before using
historical logs. Used all22 standard
`captures/ps3/traffic/*/decrypted/decrypted_bap.jsonl` files, not the alternate
merged decryption files. Every input hash is retained in the audit report.
The corpus contains four runs with combat606 and seventeen with C15.

Static analysis used the local analysis ELF
`.d1/ps3-capture/EBOOT.1.24.ca.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
Patch provenance:
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`
(CA bundle only). The a7950x read-only Ghidra project calls this program
`EBOOT.1.24.elf`; the hash, not that short name, establishes its identity.

Ghidra12.1.2 headless ran in the existing `netbugz/ghidra-mcp:7.0.0` container
image with `-readOnly -noanalysis`. Containers created by this pass used
`--rm`; no other agent's service was stopped. Local/remote scratch outputs
remain ignored. The useful native evidence is distilled into
`captures/ps3/analysis/20261003-workaround-research/checkpoint-native-evidence.txt`.

The existing `tools/GhidraForceDisasmDump.java` takes a hexadecimal center and
a **decimal** radius, for example:

```text
-postScript GhidraForceDisasmDump.java 003912c0 460
-postScript GhidraForceDisasmDump.java 003ae058 208
-postScript GhidraForceDisasmDump.java 001da1a0 320
```

Some old project functions incorrectly stop at ABI register-save or ordinary
returning calls. Temporary decompiler experiments suppressed save thunks in
read-only memory, but those decompiles are not the retained instruction oracle.
Full instruction listings were inspected for the branch conditions, argument
registers, callback linkage and clocks. No modified ELF was written.

## Combat result

The initial spike had searched schemas directly embedding the common incident
header, missing two compact schemas with another layer of inheritance.
Expanding the descriptor traversal found `80803021` and `80803023`. Neither
needs type25. The abandoned type25 width scan was not retained as a decoder.

All689 event606 reports fit at least one complete candidate with zero byte
padding:589 fit only30321,99 fit only30323, and one fits both. The ambiguous
July30 frame33890/connection14 is explicitly retained. Both candidates decode
the same actor prefix in that record; the remaining ambiguity is in the tail.

645 reports matching the existing owned-kill tags have the subject player key
only in actor1. Eight matching death tags have it only in actor2. This is
independent evidence for attacker/victim direction in those event classes.
There are also reports whose subject is neither actor, so subject ownership
alone is insufficient. No new precision, XP, weapon or species meanings are
claimed. Native event-to-schema registration still needs recovery.

## Checkpoint result

All1,406 C15 bodies decode completely. Extra and Goal have separate start
ticks, not equal operation IDs. July28's first reset has14502/14504; the second
has21092/21095 and Goal reference byte2. Other travel reports use reference
byte3. Multiple logical rows can share one network frame; the audit retains
the stream's frame index as well as capture frame order.

Tracing the actual native builder led through activity-manager state,
`001da1d4`'s virtual callbacks, constructor-installed vtable `013eca48`, and
the corresponding OPDs to:

- Extra machine `00391100`.
- Goal machine `003adf8c`.

Both explicitly initialize their own timestamps using `0012fc8c`. Extra has
readiness gates, a transition channel, a configurable timed phase, and a final
server/client handshake. Goal submits a slice reference, waits for the current
slice index, and waits for server completion. Current detailed branch tables,
clock conversions and addresses are in `notes/combat-checkpoint-protocol.md`.

The Extra phase3 delay defaults to3.0 and is overridden by a typed float
parameter with hash1965982f. Its deadline combines the activity-duration
conversion with simulationTicks(1.0). It must not be collapsed into the
server's separate four-second solo-wipe countdown. The transition channel key
is c446e77c, but its visual meaning has not been established. No matches for
either key were found in the extracted Guardian/Lair/story/destination tag
subsets inspected here; those subsets are not proof of absence from the game.

Two actionable server limitations are now supported by contrary evidence:
fixed1 Goal reference decoding/encoding, and cross-machine counter equality
in the coalesced Extra2/Goal2 start branch. The ordinary Extra1 path does not
require equality. These were documented, not changed during the research task.
Party wipe initiation, all-dead policy, full Load semantics and the authored
parameter name/value remain open.

A static sorted hash/BSS-table interpretation initially produced a supposed
Extra sender that was actually the four-byte C24 request. That mismatch was
discarded. The retained callback link uses constructor writes, actual vtable
slots, OPDs and call instructions; future research should not infer runtime
schema registrations just from nearby static tables.

## Door and mission timing result

Enabled the already documented native type34 selector/body handling in
`tools/offline_schema_record.py`; it now supports the object argument bodies
needed for this survey. Across the22 captures it decoded3,378 family4 and1,576
family40 authority prefixes without failure. Sensed suffixes are deliberately
outside this prefix audit, so this is not a full sensor round-trip claim.

Triplet first integers range0..71, with repeated fractional float cycles and
integer increments even when the float stays unchanged. The authored catalogs
identify the repeated-cycle examples as Taken FX objects, further supporting a
general parameter mechanism shared with doors. This is much stronger evidence
for a command counter than a three-state door enum. The concrete
consumer, second integer and per-object float meanings remain unproved.
No production fields were renamed from that hypothesis.

Guardian family40 observations retain earlier arguments as new hash pairs are
appended. The package descriptor binds a performance controller to the Ghost
actor; its nearby name offset must not be read as a duration. These are server
command lists, not recovered client callbacks. The current fixed cue delays
therefore remain reconstruction, as do Restoration's long mission timers.
The existing family5 concrete elapsed-time consumer is a separate mechanism.

## Durable output and validation

Added `tools/audit_combat_checkpoint.py`, documented in `tools/README.md`:

```sh
python3 tools/audit_combat_checkpoint.py \
  --elf .d1/ps3-capture/EBOOT.1.24.ca.elf \
  --output captures/ps3/analysis/20261003-workaround-research/combat-checkpoint-audit.json \
  captures/ps3/traffic/*/decrypted/decrypted_bap.jsonl
```

The report includes ELF/input hashes,29 native descriptor layouts, counts,
representative combat identities, every Extra/Goal delta, and selected object
and Guardian performance sequences. It retains ambiguity instead of choosing
the first candidate. Unexpected envelope/descriptor failures are listed;
this corpus produced none. The type35 64-bit assumption is scoped explicitly
to the observed actor context rather than advertised as a universal decoder.

Updated the current workaround note to correct its earlier undecoded-combat
claim. Added `notes/combat-checkpoint-protocol.md` and cross-links from current
Lair/object notes. Historical logs were preserved. Validation is offline
capture analysis and Python syntax/reproduction checks, not an in-game pass.
