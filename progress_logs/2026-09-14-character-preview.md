# 2026-09-14: character-selector preview initialization

Follow-up to `0080496` and `2026-09-14-character-creation.md`. The request was
to investigate the selector's missing 3D character, without client patches.

## Environment and provenance

Used the existing custom RPCS3 on a3950x, container
`d1-tower-pair-1-20260913`, with Xvfb/matchbox on DISPLAY :99 and
`tools/rpcs3ctl.py` for every screenshot, restart and controller input.
a7950x and client2 were untouched. The ELF was the existing
`EBOOT.1.24.signon8443.signedmanifest.elf`, documented by
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No client/emulator code changes, new ELF patches, or guest-memory writes were
used. The isolated server authenticated against the existing signed local RPCN
service. Headless Ghidra read the original 1.24 ELF; offset-cluster searches
found no decisive preview consumer and are not claimed as static proof.

Initial DB had two female Awoken Titans from the previous creation tests.
The older purple-haired character retained Warlock starter equipment from the
pre-fix create prototype. The newer pink-haired character had the correct Titan
armor. This distinction matters when interpreting the generated-card run.

## Hardware references and ablations

Armed reference: `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`,
frame110, roster card `200000000ef35ec8`. This is a level2 Titan with Scoutmail
chest and Marshal-A, not a starter Khvostov. The exact native unarmed reference
is `captures/ps3/traffic/20260528-235221/decrypted/decrypted_bap.jsonl`, frame256,
repeated unchanged in frame389: Exo male Titan, level1/light5, 2004-byte card,
SHA256 `42631592bde196c6ae1426b06841c10b17f4f34491d6b88d8ad015cb6b2795d3`.
Frame389's other card is the newly created Warlock and establishes key-zero
ship/Sparrow visual defaults.

A temporary server-only hook copied selected field spans from the armed card
into a DB identity/appearance/progression prefix. It was removed from production
code. Each trial restarted the client before login. The first card is the
independent observation; hovering to a second card can inherit/delay preview
state and must not be interpreted as an independent cold-start test.

| Trial | First-card variation | Result |
| --- | --- | --- |
| A | DB prefix plus complete summary equipment field6 | Blank |
| B | Equipment plus summary arrays8,9,10,11 | Visible |
| C | Equipment plus only summary array9 | Visible |
| D | Equipment key/kind only; summary9 present | Blank |
| E | Equipment fields0..4; summary9 present; dye overrides absent | Visible |
| F | E, but weapon slots6/7/8 explicitly empty | Blank |
| G | Complete original unarmed hardware card, including original appearance | Blank |

The array9 test sends sixteen **present -1** entries. Absence is not the same
initialization. Equipment fields2/3 map exactly to manifest
`weaponSandboxPatternIndex` / `gearArtArrangementIndex`. Examples: Lightmail
helmet(-1,191), chest(-1,189), Khvostov(19,2364), Marshal-A(5,2339),
Arcadia(18,2321), Sparrow(41,-1), Generalist Shell(0,-1). Equipment field4 is a
nested `80801069`, observed as `811c9dc5` plus biased zero throughout these
reference records. Its complete semantics remain unknown. Field5 contains
six dye channel/index pairs; it is optional for loading the tested model, but
omitting it changes material colors relative to the fully captured loadout.

The full original unarmed reference also failed to display a model. This is
consistent with a client limitation before the first primary weapon, but this
run did not independently reproduce it on physical hardware or identify the
exact client branch. No client patch or fake starter gun was added as a remedy.

Configurations and selected screenshots are in
`captures/rpcs3/analysis/20260914-character-preview/experiments.json` and the
same directory. Intermediate runtime traces remain local, under
`.d1/runlogs/character-preview-20260914/`.

## Server implementation

`BuildCharacterRoster` accepts equipped inventory state and emits the fixed
20-entry visual loadout from this character/account's DB items. The API catalog
generator now includes manifest visual definitions and class-specific model
arrangements. It preserves every previously generated catalog field and input
hash. Roster construction has no capture lookup or probe configuration path.

The wire initializes equipment metadata and summary9 explicitly. Empty weapons
stay empty. Empty ship/Sparrow entries have key0 and the captured default visual
kinds; this is display metadata and does not create inventory items. Unsupported
slots stay empty. Dye overrides, custom shader evaluation and arbitrary rolled
visual state are not fully implemented by this change.

A separate starter-definition error was exposed when captured gear was removed:
`833d` was labelled ship, `8d70` emblem, `9176` shader and `975d` emote. Their
actual buckets are emblem, shader, emote and quest. New creation keeps the same
12 item roles/instances with correct buckets and a class-appropriate emblem;
it does not grant an owned ship. A transactional startup repair corrects these
exact legacy pairs only for BAP-created starter-version1 profiles. It preserves
keys, ownership and current inventory placement, and retains a later valid
equipped item if the corrected slot is occupied. Existing cross-class armor
from the earlier prototype is not silently replaced.

The two-character generated run initially remained blank on the invalid old
loadout, but the valid pink Titan rendered after hovering and allowing assets
to load. A temporary **DB** Khvostov grant supplied the armed test case; no wire
fixture or client memory was used for that weapon. This is a serializer test,
not another playthrough of the intro's weapon pickup. The final cold-launch
verification uses an isolated copy containing only the valid pink character.

## Validation

- `go test ./...` passes after the roster, starter and projection changes.
- Regression tests cover the fixed wire arrays, class-specific armor, default
  vehicles without item ownership, empty weapon slots, an actual persisted
  equip operation, account/character filtering and duplicate-slot rejection.
- New starter buckets are checked against the manifest definitions.
- Legacy repair tests cover reopen/idempotency, preserving item IDs/counts,
  equipment references, other profiles and later valid equipment. The same
  repair tests pass against an isolated PostgreSQL17 schema as well as SQLite.
- The temporary PostgreSQL container and SSH tunnel were stopped after testing.

## Final cold-launch result and cleanup

The single-character cold launch rendered the pink-haired female Awoken Titan
immediately upon reaching the selector. This used only the final generated
roster, valid DB Titan armor and the temporary DB Khvostov. Evidence:

- `captures/rpcs3/analysis/20260914-character-preview/generated-preview.png`
- `captures/rpcs3/analysis/20260914-character-preview/generated-response.hex`
- `captures/rpcs3/analysis/20260914-character-preview/generated-state.json`

The response is783 bytes. The live decoder verified that all234 appearance bits
match the stored appearance and that the primary slot refers to the temporary
DB item `6001000000abc002`, kind8e0e, pattern19, arrangement2364. Ship/Sparrow
are explicit key-zero visual defaults. No captured equipment is present.
The final `go test ./...` run passed with these defaults included.

Removed test weapon keys `6001000000abc001`/`6001000000abc002` from both the
original isolated DB and the one-character copy; foreign-key checks passed.
Stopped RPCS3, the task server and the RPCN service started for these tests.
The task server container was restored to its original DB path with the final
server binary, then left stopped. Client containers were left running as found;
no emulator process remains. The PostgreSQL test container/tunnel are stopped.
