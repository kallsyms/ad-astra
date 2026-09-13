# Database roster validation — September 11, 2026

Headless custom RPCS3 on a7950x, fresh isolated databases. No guest memory
writes or new executable patches. Executable provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

- `three-characters.png`: run D displays all three DB characters and their
  class, race, gender, level and light. `three-character-evidence.json` records
  the DB values and the later account snapshot's membership vector.
- `three-character-roster.jsonl`: synthesized live generated0x00ce response.
- `empty-account.png`: run E enters Choose Your Class without selecting any
  character. The DB retained zero characters after this check.
- `empty-roster.jsonl`: zero-member roster response from run E.

The selector's 3D model preview is absent because its appearance/loadout block
is omitted pending DB serializers. The creation screen uses its own preview.
See `notes/character-roster.md` and
`progress_logs/2026-09-11-roster-from-db.md` for implementation and limitations.
