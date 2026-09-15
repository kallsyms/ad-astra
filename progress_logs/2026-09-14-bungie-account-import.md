# Bungie account inventory and progression import

Extended authenticated import beyond the character snapshot. The account service
now requires private `MyAccount/Vault/` and retains optional account advisors,
triumphs, character Complete, Activities and Advisors/V2 responses. Optional
failures produce warnings; failed/malformed vault reads cannot record a successful
empty account import. Membership ownership still comes from authenticated Bungie
membership lookup, never public profile data.

## Implementation

- Account receipts bind a source membership to one RPCN account per environment.
  Currency balances and shared items initialize once. Source-item receipts survive
  dismantling, so retries and another character import cannot duplicate items or
  rewind spending. Older character receipts seed the source-item ledger before
  account backfill. All changes are transactional and included in database copies.
- Vault items retain the existing supported roll/level/lock/dye import. Native
  account references now use package ranges and clear unused captured entries.
  Character references also use actual bucket ranges; replaced starter equipment
  and the seeded intro quest are removed. Retained fallback equipment has valid
  references. API vault transfers rebuild imported references and enforce each
  vault group's capacity.
- All exported progression hashes retain metadata. The 37 mapped native character
  progressions initialize current/daily/weekly counters without overwriting live
  values. API progression reads overlay those live counters and rank thresholds.
- Explicit advisor completion and exported activity access are normalized,
  account-scoped records. The Activities API exposes the latter. These records
  do not grant rewards, mark an item redeemed, or invent native unlock flags.

## Evidence and corrected interpretation

Generated numeric-only catalogs, with source SHA-256 hashes:

- `v2/internal/investment/import_buckets.json`: active `80a5f239`/`80801766`
  records join bucket hashes in `80a5e1fd`/`80801937`. Layout records start at
  `0x8c`, count 36, width 20. Character primary slots are 93..102, postmaster
  189..208, bounties 250..265, quests 278..309. Account armor/general/weapons
  are 20..127, 128..199, 200..307; Glimmer/Silver/Marks are 308/309/310.
- `v2/internal/investment/import_progressions.json`: `80a60da6`/`808010e1`
  character array starts at `0x50`, 37 eight-byte records, joined to the public
  manifest's rank thresholds. Slot 3 is `character_display_xp` (3298204156),
  slot 5 is `character_level` (1716568313), slot 17 is Vanguard (3233510749).
  Earlier notes called slot 5 Striker XP because those totals moved together.
  The package identity disproves that interpretation; subclass item XP has its
  own talent-state counters. Current notes are corrected; old logs are retained.

Hardware anchors:

- `captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl`, frame 118:
  account root.6 starts at body bit `0x23ba`, contains 326 references, with
  Glimmer raw kind `8365`, key zero, slot 308, balance 50.
- `captures/ps3/traffic/20260609-154432/`: the vault deposit body also retained
  in `internal/bap/demo_vault.go` puts weapon key `60000019d4579372` in slot 200,
  raw kind `8e0e`, quantity 1. This supplies an independent sparse-array anchor.
- Decoder fixes recognize presence-gated u64 arrays `808019c6` (2 elements) and
  `808047c9` (128). This does **not** finish decoding the entire full account
  schema: an earlier account substructure remains misaligned. The account
  reference mapping above was checked independently of that incomplete walk.

Read-only public Bungie requests to account, Inventory, Progression, Activities
and Advisors/V2 succeeded. Complete required OAuth (ErrorCode 99 without it).
The official D1 endpoint help documents private vault and optional routes:
https://www.bungie.net/d1/platform/destiny/help/
No live provider account was changed. Actual private OAuth data retrieval was
exercised with a controlled HTTP provider, not a new real Bungie consent session.
Headless Ghidra exploration was read-only; no client patches were made.

## Director and history limits

The known 1,628-entry flag-hash mapping identifies native inputs, not their
values for the imported account. Director eligibility evaluates expressions over
those flags and other state. An activity's exported `canLead`, `canJoin` or
`isCompleted` is a result, insufficient to uniquely reconstruct the inputs.
Quest item presence alone was already shown insufficient for destination unlocks.

The separate 2,048-entry completion array is only partially mapped. Advisor
`completed=true` is retained as reported completion, not proof of a redeemed
questline. Neither it nor activity completion is converted to guessed indices
or blanket raw-7 overrides. Exact native Director restoration and complete
historical quest redemption remain unresolved. Faction pledge and other source
metadata are retained even where a native field mapping has not been established.
See `notes/bungie-import-fidelity.md` for current coverage and limits.

## Validation

- `go test ./...`: passed.
- `.d1/bin/staticcheck ./...`: passed.
- `D1_TEST_POSTGRES=<local forwarded test DSN> go test ./v2/internal/db`: passed
  against disposable PostgreSQL 17 on a7950x, accessed through a loopback tunnel.
  The test container and tunnel were removed after validation.
- Python import-catalog tests: 3 passed; existing schema regressions: 6 passed.
  These cover bucket bounds/disjointness, progression slot identity and the exact
  presence-bit behavior of the two u64 schema arrays. Both catalogs regenerated
  byte-for-byte from the recorded package/manifest sources.
- Integration covers authenticated provider → account service → game API,
  imported vault rolls, balances, XP/reputation, objectives and exported history.
  DB tests cover local spending/XP/dismantling surviving retries, multiple
  character imports, ownership isolation, rollback, vault transfer round trips
  retaining rolls, and durable SQLite copies (from both backend test runs).
- Native serializer tests verify all 326 account references, empty slots,
  keyless currencies and captured weapon placement. Existing native talent and
  quest tests pass with the corrected character slot layout.

Local evidence is under `.d1/runlogs/import-account-20260914/`; required mapping
provenance lives in the tracked catalogs and capture references above. No fresh
OAuth-to-RPCS3 visual trial was performed, so this is not evidence of a fully
restored Director or a pixel-identical in-game imported account.
