# 2026-09-15: Bound Bungie imports to PS3 Taken King

The importer used the active PS3 item catalog already, but copied character
Light and item primary stats verbatim. Added the 335 Taken King cap for new
imports, including all ten Light equipment buckets in character and shared
inventory. Compatible gear remains imported with the reduced Attack/Defense;
rolls, item XP, base/quality levels and quantity fields remain intact. Warnings
identify each adjustment. Ghost/artifact Defense now appears in the API's
stored primary-stat projection too.

Checked every one of the 6,489 catalog hashes and compact kinds against the
active package kind table (SHA256
`e1de9b27f654a87ba2b7b74384d375f1b73f2dcd5aefef61d0cc877c777ea415`).
The final public manifest includes Rise of Iron, but the generated catalog
joins only active PS3 entries. Unknown items now receive explicit compatibility
warnings. Shared currency balances previously bypassed this allowlist; they
now use it too, excluding Silver Dust. Regression hashes cover Outbreak Prime,
Khvostov 7G-0X, The Young Wolf's Howl, Iron/Year 3 Gjallarhorn, Memory of Jolder,
Splicer Key, Silver Dust and an Outbreak quest step. Year 1 Gjallarhorn and
Wyestar X9 remain present. No name-based item substitutions were introduced.

The 335 limit includes the April 2016 update, not the original TTK limit of
320. References are in `notes/bungie-import-fidelity.md`. Raw snapshots remain
provenance; API projections use the stored capped values. Import receipts
continue to prevent duplicate imports or gameplay rewinds. Existing imported
characters/items are not migrated retroactively by this change.

Validation:

- macOS `go test ./...` and staticcheck v0.8.1 passed.
- The added persistence test also passed against PostgreSQL17 on a3950x.
  It covers equipped, backpack, postmaster and vault items; account materials
  and currencies; 400/399/336 reductions; unchanged 335/280; preserved talents;
  skipped hashes and warnings; duplicate retry; and durable database copy.
- API tests check that raw source Light/Attack 400 cannot override stored 335,
  and that base item level 48 remains distinct from Attack.
- Focused tests passed again after adding lower-Light character cases; gofmt
  and git diff --check passed. No RPCS3 session was needed or run for this
  import-boundary change.

The isolated PostgreSQL container was removed after testing. Existing remote
emulator/service processes were untouched. Temporary logs remain ignored under
`.d1/runlogs/import-ttk-20260915/`.
