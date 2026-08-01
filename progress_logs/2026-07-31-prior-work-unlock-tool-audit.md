# 2026-07-31 Prior-Work Unlock Tool Audit

Audited the repositories cataloged through `PRIOR_WORK.md` for existing names,
schemas, or decoders related to Destiny unlock expressions and global flags.

## Findings

- `v4nguard/tiger-pkg` supports Destiny Legacy/TTK PS3 package extraction and
  typed `binrw` reads, but contains no unlock-specific types or opcode names.
- `v4nguard/quicktag` supports `d1_ttk` as work in progress and scans every tag
  for references, localized hashes, raw strings, wordlist FNV1 hashes, and
  optional named signatures.
- QuickTag's official compressed wordlist contains `unlock_expression`,
  account/character/clan/class/dedicated unlock-flag and unlock-value mapping
  families, `investment_director_book`, `global_flag`, HUD-global-flag notify
  names, activity-option unlock names, and unlock set/clear server-message
  names. It does not contain a useful symbolic opcode list.
- Selected wordlist FNV1 hashes were checked directly against the four active
  extracted rows; no direct name hash occurred. The vocabulary is therefore a
  package-wide locator, not embedded field metadata for those rows.
- The active raw rows expose enough embedded class IDs to label them in a
  QuickTag `schema_d1_ttk.txt`:
  - `0x8080183e`: eight-byte flag mapping;
  - `0x80801a25`: eight-byte value mapping;
  - `0x808036ac`: 12-byte expression index;
  - `0x80801776`: eight-byte expression step;
  - `0x808018a7`: eight-byte Activity-node index;
  - `0x808017f8`: eight-byte Director simple requirement.
- `v4nguard/tiger-parse` has a `32bit` mode, big-endian reads, dynamic
  count/relative-pointer arrays, typed relative pointers, and a `tiger-pkg`
  `read_tag_struct` extension. Its `Vec<T>` and `Pointer<T>` layouts exactly
  match the active tables, making it the best upstream foundation for a typed
  disassembler.
- Charm contains an eight-byte unknown pair used near several D2 investment
  definitions, commented `UnkUnlock*` arrays for plugs/collectibles, and a
  record interval field guessed as an unlock/unlock-value/expression mapping
  index. It also implements `DestinyUnlockValueUIStyle`. These are useful
  cross-system leads, not a D1 TTK schema: Charm's public D1 support is Rise of
  Iron-oriented and its hardcoded D1 investment loader does not load the
  Director/unlock tables.
- `clienthax/Ps3GhidraScripts` is relevant only on the executable side. It
  remains necessary for the PS3 evaluator semantics that the package tools do
  not supply.
- The older `destinypkgtool`, public `cohaereo/destinydocs`,
  `cohaereo/Deimos-Public`, and Demonware examples did not add relevant logic.
  `cohaereo/alkahest` is a useful example of `tiger-pkg` plus `tiger-parse`, but
  its public activity/destination schemas are D2-oriented and contain no
  unlock decoder.

## Durable Result

Added `notes/prior-work-unlock-tooling.md` with:

- exact QuickTag wordlist names and useful FNV1 hashes;
- the active root and embedded class IDs;
- a ready-to-use `schema_d1_ttk.txt` block;
- a `signatures.csv` workflow for known public flags/expression hashes;
- a `tiger-parse` declaration sketch covering all four active tables and the
  simple-requirement array; and
- evidence-qualified leads for other global-flag source scopes and consumers.
