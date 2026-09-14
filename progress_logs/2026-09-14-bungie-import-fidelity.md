# 2026-09-14 Bungie import fidelity

Implemented the requested next import pass: weapon talent choices, exported
character/equipment appearance, and current quest/bounty counters now have
persistent game state, rather than only raw provider JSON.

Read current account, roster, quest persistence, protocol schema and client
patch notes first. Checked the user's supplied D1 account read-only through
Bungie's public API; no Bungie data was modified and no OAuth credentials were
committed. The public inventory showed equipped items but hid private buckets.
Authenticated account-service import continues to use its linked OAuth token.

## Investigation

The raw API confirms node hash/step/activation, item progression, customization
hashes and active peer-view equipment dyes. The importer previously excluded
all quests/bounties and saved customization only as provenance. Selected and
gameplay equipment projection overrode only the three weapon slots, leaving
captured armor/shader selections behind.

Static schema decoding needed the actual 1.24 ELF. An initial older ELF view
had a different schema layout and was discarded. Likewise, the highest `_5`
package variants contain unrelated entries at several older investment tag
indices; the coherent `_012f_4`/`_0131_4` view was required. Package extraction
used the existing tiger-pkg workspace on a7950x; no multiplayer work there was
consulted or changed. No emulator or graphical Ghidra session was launched.

The main RE breakthrough was locating native talent consumers near `c53xxx`
through their `lbz ...,0x22(base + node)` accesses. Read-only headless Ghidra
then exposed acquisition counts, the eight independent random variables and
property resolution. Functions and mappings are recorded in
`notes/bungie-import-fidelity.md`.

Rejected interpretations:

- The 36 node bytes are not bit masks. The acquisition routine stores native
  step + 1, and zero means inactive.
- The eight later bytes are not an opaque RNG seed. The constructor rolls each
  independently within package limits; nodes select a variable and use modulo
  choice count. Shared-variable constraints must be solved together.
- A public API step index cannot be written directly to the acquired-step
  array: it flattens native step/property choices.
- The API's single hair/feature color hash does not directly supply all three
  PS3 color channels. Only the exported channel is currently restored; the
  additional channels remain explicitly unset and reported.

Retained metadata is numeric and reproducible: 1,117 mapped talent grids,
18 unsupported entries, face/color/channel indices, and source SHA-256 hashes.
No package assets, ELF files, Ghidra projects, private keys or account tokens
were added to tracked files.

## Implementation

- Added typed provider nodes, progression, objectives and peer-view dyes.
- Added normalized talent and dye tables, included in durable DB copies.
- Converted API flattened perks to acquired native steps, random property
  choices and ability bindings. Imported base/required/quality levels and XP
  no longer inherit fixture values. Unsupported layouts are skipped explicitly.
- Projected saved item state after captured runtime item updates, with account
  isolation, idempotent overlays and vault/postmaster ownership handling.
- Converted exported appearance hashes to the fixed 234-bit schema and fixed
  imported gender normalization. Added persistent equipment dyes to roster and
  gameplay equipment; armor/shader selections use the decoded common slot map.
- Imported numeric quest and bounty objectives by hash into the existing
  generic persistence system, including current step identity, tracked state,
  and completed-but-unredeemed values. No import-time completion awards.
- Allocated bounded selected inventory/quest references and preserved atomic
  rollback and one-time import receipts. Existing receipts are not backfilled
  automatically, so a retry cannot reset ongoing play.

## Verification

- Native talent delta matches the captured Striker resource in
  `captures/ps3/traffic/20260529-003132/decrypted/decrypted_bap.jsonl`, sequence
  258, key `60000019d42416a9`. The test retains only the small item row.
- Ability reconstruction matched 22 distinct talent states from the June 26
  inventory capture, including armor and subclasses.
- A scrubbed live D1 weapon sample tests the distinction between active perks
  and available inactive random choices; inconsistent shared-variable choices
  are rejected.
- The provider -> account service -> game API integration test exercises rolls,
  dye hashes, quests and tracked state with authenticated provider requests.
- A 9/10 quest advances on a subsequent pickup, persists across reopen, and
  returns 10/10 through the API despite source provenance still saying 9/10.
- Tests cover ownership, malformed/missing counters, reordered nodes/objectives,
  wire field ordering, dye slots, capacity rollback, and re-import idempotence.

Validation uses Go 1.26.3 (the CI toolchain), complete SQLite and PostgreSQL test
suites, gofmt and staticcheck. PostgreSQL runs in a disposable container on
a3950x via a loopback-only SSH tunnel. No in-game visual import comparison is
claimed; further fidelity boundaries are documented in the current notes.

Final result: all 24 tested Go packages passed under each backend; gofmt and
staticcheck were clean. Both catalog generators ran successfully, and their
Python sources passed bytecode compilation. The disposable PostgreSQL container
and its SSH tunnel were stopped after verification.
