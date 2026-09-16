# FNV names behind server constants

September 15, 2026: `tools/fnv-recover` inventories Go integer literals and
standalone hexadecimal string literals in `cmd/`, `internal/`, and `v2/`,
excluding tests and comments. It found 229 unique values in the range
`0x00010000..0xffffffff`. This is a candidate inventory, not 229 asserted hashes:
it includes schema handles, masks, floats, checksums, and ordinary numbers.
Embedded binary/hex payloads, JSON catalogs, expressions, and arbitrary substrings
of strings are outside this inventory.

The source dictionary is QuickTag commit
`5abe72c742e89fde050f328c502fb9dd9d081711`,
`crates/strings/wordlist.zst`: 4,449,879 lines / 134,579,207 decompressed bytes.
The decompressed SHA-256 is
`40fc5e5d4f1acdd40efcd29fb4ac9378efbdac41bc31042e41109d5e06634b95`.
QuickTag's implementation in `crates/core/src/util.rs` uses FNV-1:

```text
h = 0x811c9dc5
for byte in UTF-8(name):
    h = ((h * 0x01000193) XOR byte) modulo 2^32
```

Exact dictionary lookup also tested FNV-1a (XOR before multiply); it produced
no matches in this inventory. Derived-name searches below use FNV-1.

## Useful results

[The compact candidate catalog](fnv-constant-preimages.csv) preserves names,
recovery methods, confidence categories, and every source location. It includes
59 direct/lowercase/underscore-fragment matches, five additional context-supported
recombinations, and one explicitly tentative recombination. Many direct matches
were already named in code or prior research; this is not 64 new discoveries.

The five useful recombinations are absent as whole lines from this QuickTag
corpus. They come from joining its underscore components:

| Constant | FNV-1 preimage | Independent code context |
| --- | --- | --- |
| `0x40aebf90` | `tower_common` | Tower player-sensor namespace in `v2/internal/bap/tower_players.go` |
| `0xf12f3851` / `4046403665` | `vault_weapons` | Weapons branch of `VaultBucketHash` |
| `0xb3062353` / `3003523923` | `vault_armor` | Armor branch of `VaultBucketHash` |
| `0x083cbb2a` / `138197802` | `vault_items` | Remaining-items branch of `VaultBucketHash` |
| `0xe247d2c1` / `3796357825` | `vehicle_horn` | Horn bucket in `investment.BucketHashes` |

The three vault names matching the three existing bucket categories are
particularly strong contextual evidence. These remain recovered preimages, not
literal strings extracted from the D1 executable.

Useful direct or existing-fragment controls include:

| Constant | Preimage | Context |
| --- | --- | --- |
| `0x992bb471` | `act_cosmo_m0_highway` | A Guardian Rises mission sensor namespace |
| `0xff4a0c1a` | `act_cosmo_m1_dome_a` | The Dark Within mission sensor namespace |
| `0x4786c0e0` | `story_common` | Shared story sensor namespace |
| `0xeaaf16e2` | `public_common` | Shared public-world sensor namespace |
| `0xeaec2335` | `spawn_highway_ch1` | Intro spawn identifier |
| `0x06e8f892` | `first_play` | Global-activity boolean |
| `0x66a8938f` | `action_mock_objective_type` | Global-activity objective array |
| `0xf00beea0` | `action_mock_objective_parameter` | Companion objective array |
| `0xcc635276` | `bootflow_user_advance_event_handler` | Legacy bootstrap parameter-key experiments |

`0x198b9b1f = FNV1("ambient_penthouse")` is an exact new pair match, but its use
as the Mars Oasis spawn hash does not establish that this is the actual source
name. Keep it tentative; no code behavior or constant name was changed on this
basis.

## Search coverage and rejected collisions

From lowercase identifier-shaped dictionary entries, the tool extracted
402,485 distinct underscore components, including numeric components. It tested:

- Every original line with FNV-1 and FNV-1a, lowercase FNV-1 variants, and every
  contiguous underscore fragment of identifier-shaped lines.
- All component pairs: 161,994,175,225 candidate constructions **per separator**.
- Triples from the 1,000 most frequent components: 1,000,000,000 constructions
  per separator.
- Separators `_`, empty string, `.`, and `-` for both pair and triple searches.
- Whole dictionary entries with 14 prefixes and 26 suffixes, including
  `gv_`, `av_`, `global_`, `unlock_`, numeric endings, `_complete`, `_unlocked`,
  `_enabled`, and `_state`: 1,619,755,956 constructions.

These are search-space sizes, not counts of individually forward-hashed strings.
FNV-1 multiplication is invertible modulo 2^32. The tool reverses each target
through each suffix using inverse prime `0x359c449b`, then joins the resulting
state against a forward prefix map. It retains colliding prefixes and verifies
every result by independently hashing the complete candidate forward.

At this scale, arbitrary preimages are easy to manufacture. Each pair search
alone has roughly 38 expected accidental matches per target under a uniform
32-bit model. Even the known FNV offset basis collides with
`eflg_crossing_tank`; the STUN cookie collides with `killed_seraph_during`.
Neither changes the established meaning of those constants. Likewise, matching
a numbered family is not independent proof: one prefix collision can generate
an entire matching family of numeric suffixes.

No defensible source names were recovered for the twelve shared activity flags:

```text
13bde3ae 13bde3af 13bde3ac 78c87fdd cad58de0 cad58de3
4bf49688 d97716a8 42cf25b4 039c3505 8d2661a5 3f6557c9
```

The BAP resource-child tokens (`b5df2907`, `eb4b8439`, `e274e8af`, `30d274d2`,
`0eb6ac38`, `1d7bb8f6`, `3e3ace74`) and intro encounter namespaces
`ecf574b5` / `fc0e45a3` also remain unnamed. This search does not prove every
one is an FNV string hash. Do not turn arbitrary matching garbage into enums.

Full candidate outputs and the decompressed third-party dictionary remain in
ignored working state. The compact CSV and tool are the durable results;
reproduction instructions are in `tools/README.md`.
