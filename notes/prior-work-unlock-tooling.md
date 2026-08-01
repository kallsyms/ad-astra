# Prior-Work Tooling For Unlock And Global-Flag Research

This note records what the repositories cataloged by `PRIOR_WORK.md` already
know about Destiny package structures, unlock expressions, and global flags,
and how to reuse them for the Destiny 1.24 PS3 tables documented in
`notes/director-unlock-tables.md`.

## Bottom Line

No audited upstream tool currently names or evaluates the Destiny 1.24 postfix
unlock-expression opcodes. The opcode semantics in
`notes/director-unlock-tables.md` still come from the PS3 client evaluator.

The prior work is nevertheless directly useful:

- [`tiger-pkg`](https://github.com/v4nguard/tiger-pkg) is the package reader and
  decompressor. It can extract the active rows and query tags by reference
  class, but contains no unlock-specific schema or opcode enum.
- [`QuickTag`](https://github.com/v4nguard/quicktag) is the best discovery UI.
  It scans decompressed tags for references, FNV1 names, localized strings, raw
  strings, and user-provided signatures. Its bundled wordlist contains the
  unlock/global-flag vocabulary listed below.
- [`tiger-parse`](https://github.com/v4nguard/tiger-parse) is the best base for
  a real headless disassembler. Its 32-bit, big-endian dynamic arrays and
  relative pointers match the active PS3 rows exactly.
- [`Charm`](https://github.com/MontagueM/Charm) provides useful schema patterns
  and evidence that the general unlock facility is reused by several
  investment systems, but its public D1 path targets Rise of Iron and does not
  define the Taken King Director/unlock tables.
- [`Ps3GhidraScripts`](https://github.com/clienthax/Ps3GhidraScripts) remains
  the right executable-side complement. It helps load and analyze the PS3
  EBOOT, where the actual evaluator semantics live; it does not decode package
  investment rows.

The older
[`destinypkgtool`](https://github.com/v4nguard/destinypkgtool) is deprecated in
favor of `tiger-pkg` and only supplies package extraction/verification. The
audited public `cohaereo/destinydocs`, `cohaereo/Deimos-Public`, and Demonware
examples do not contain relevant unlock schemas. `cohaereo/alkahest` shows how
to combine `tiger-pkg` and `tiger-parse`, including typed activity/destination
tags, but its public schemas are Destiny 2-oriented and contain no unlock
decoder.

## QuickTag Vocabulary

QuickTag hashes its bundled wordlist with 32-bit FNV1 and records matching
four-byte words while scanning tags. The official wordlist contains all of the
following machine-like names:

- `unlock_expression`
- `unlock_flag`, `unlock_flag_id`, `unlock_flag_type`,
  `unlock_flag_channel`, `unlock_flag_value`, `unlock_flag_set`, and
  `unlock_flag_clear`
- `unlock_value`, `unlock_value_id`, `unlock_value_native`,
  `unlock_value_amount`, `unlock_value_compare`,
  `unlock_value_compare_type`, `unlock_value_set`, and `unlock_value_clear`
- `unlock_flag_mapping_{account,account_offer,character,clan,class,dedicated,`
  `dedicated_server,dedicated_server_character}`
- `unlock_value_mapping_{account,character,clan,class,dedicated,`
  `dedicated_server,dedicated_server_character}`
- `investment_globals`, `investment_globals_client`,
  `investment_globals_client_interface`, `investment_globals_hostonly`,
  `investment_director_book`, and `director_book`
- `global_flag`, `hud_global_flag`, `notify_hud_global_flag`, and
  `ui_notify_hud_global_flag`
- `activity_node`, `activity_option_unlock`, and
  `activity_option_unlock_value`
- `unlock_server_message_type_unlock_{flag,value}` and their `set`/`clear`
  variants

Useful exact FNV1 hashes include:

| FNV1 hash | Wordlist name |
| --- | --- |
| `0xce9c877e` | `unlock_expression` |
| `0x2b81d6b1` | `unlock_flag_mapping` |
| `0xc69b7fb9` | `unlock_flag_mapping_character` |
| `0x853a21ac` | `unlock_value_mapping` |
| `0x9b44955c` | `unlock_value_mapping_character` |
| `0x290aa037` | `investment_director_book` |
| `0xb8747259` | `global_flag` |
| `0x3e901fa3` | `notify_hud_global_flag` |
| `0x727a7bac` | `ui_notify_hud_global_flag` |
| `0x953cb849` | `activity_option_unlock` |
| `0x12e4bff7` | `activity_option_unlock_value` |

This vocabulary is a locator, not a schema. QuickTag's wordlist spans multiple
Bungie games/builds, and the presence of a word does not prove that Destiny
1.24 uses that exact subsystem name. A direct byte check of the four active
rows `0x80a5f249`, `0x80a5f24b`, `0x80a5f219`, and `0x80a60d9f` found none of
the selected names above. Those rows are not self-describing with these FNV1
labels. Search package-wide for the names to find neighboring globals, scripts,
UI consumers, and reference paths.

## Using QuickTag As A Structure And Reference Explorer

QuickTag officially accepts the Taken King version code, although its README
marks `d1_ttk` support as work in progress:

```sh
quicktag -v d1_ttk <merged-ps3-package-directory>
```

Use a merged package directory that preserves the active update variants. The
current active rows are not always the row selected by a naive highest-patch
lookup; preserve the package/tag provenance from
`notes/director-unlock-tables.md`.

QuickTag loads `schema_d1_ttk.txt` from its working directory. The following
local schema names and decimal element sizes label the active root tags and the
embedded array classes already identified in the raw rows:

```text
8080189F s_d1_unlock_flag_source_table
8080183E s_d1_unlock_flag_mapping 8
808019F0 s_d1_unlock_value_source_table
80801A25 s_d1_unlock_value_mapping 8
808033F3 s_d1_unlock_expression_table
808036AC s_d1_unlock_expression_index 12
80801776 s_d1_unlock_expression_step 8
80801915 s_d1_activity_node_table
808018A7 s_d1_activity_node_index 8
808017F8 s_d1_director_simple_requirement 8
```

The class IDs are grounded in the embedded array headers:

| Active row | Embedded class | Meaning |
| --- | --- | --- |
| `0x80a5f249` / ref `0x8080189f` | `0x8080183e` | eight-byte public flag hash/runtime ID mapping |
| `0x80a5f24b` / ref `0x808019f0` | `0x80801a25` | eight-byte public value hash/runtime ID mapping |
| `0x80a5f219` / ref `0x808033f3` | `0x808036ac` | 12-byte expression index |
| expression body | `0x80801776` | eight-byte opcode/operand step |
| `0x80a60d9f` / ref `0x80801915` | `0x808018a7` | eight-byte Activity-node hash/pointer index |
| node requirement array | `0x808017f8` | eight-byte simple requirement |

QuickTag will then label the tag classes and array headers in its tag/hex
views. It will not assign fields inside those records or turn the RPN steps
into infix text. Its incoming/outgoing reference graph is still valuable for
finding Director-group parents, UI rows, and other consumers of the four table
families.

QuickTag also accepts a `signatures.csv` file containing named 32- or 64-bit
values. This is useful for package-wide reverse lookup of known public flags
and expression hashes:

```text
0xC08AF40B,Mars public unlock flag
0x8E61FF49,Venus/Reef public unlock flag
0x163AB17A,Mars compound expression hash
```

The Signatures view lists every scanned tag containing a value and its byte
offset. Runtime unlock IDs such as `0x00b9` are 16-bit operands and therefore
need a dedicated record parser rather than this 32-bit signature facility.

## Using tiger-parse As The Actual Disassembler

Enable `tiger-parse` features `32bit` and `tiger_pkg`. `tiger-pkg` supplies the
Taken King/PS3 package manager and endianness; `PackageManagerExt` supplies
`read_tag_struct`. The upstream `Vec<T>` decoder reads the same
count/relative-pointer/16-byte-array-header layout present in these rows, and
`Pointer<T>` is relative to its own pointer field, matching the pointer rule
already reconstructed manually.

The core declarations can be expressed directly as:

```rust
use tiger_parse::{tiger_type, Padding, Pointer, PointerOptional};

#[derive(Debug)]
#[tiger_type(id = 0x808033F3, size = 0x3FE0)]
struct UnlockExpressionTable {
    #[tiger(offset = 0x1C)]
    expressions: Vec<UnlockExpressionIndex>,
}

#[derive(Debug)]
#[tiger_type(id = 0x808036AC, size = 12)]
struct UnlockExpressionIndex {
    duplicated_step_count: u32,
    steps: Pointer<Vec<UnlockExpressionStep>>,
    expression_hash: u32,
}

#[derive(Debug)]
#[tiger_type(id = 0x80801776, size = 8)]
struct UnlockExpressionStep {
    opcode: u8,
    reserved: Padding<3>,
    operand: u32,
}

#[derive(Debug)]
#[tiger_type(id = 0x8080189F, size = 0x84B0)]
struct UnlockFlagSourceTable {
    #[tiger(offset = 0x14)]
    selected_character: Vec<UnlockFlagMapping>,
}

#[derive(Debug)]
#[tiger_type(id = 0x8080183E, size = 8)]
struct UnlockFlagMapping {
    public_flag_hash: u32,
    runtime_id: u16,
    reserved: u16,
}

#[derive(Debug)]
#[tiger_type(id = 0x808019F0, size = 0x508)]
struct UnlockValueSourceTable {
    #[tiger(offset = 0x0C)]
    mappings: Vec<UnlockValueMapping>,
}

#[derive(Debug)]
#[tiger_type(id = 0x80801A25, size = 8)]
struct UnlockValueMapping {
    public_value_hash: u32,
    runtime_id: u16,
    reserved: u16,
}

#[derive(Debug)]
#[tiger_type(id = 0x80801915, size = 0x2AE5C)]
struct ActivityNodeTable {
    #[tiger(offset = 0x04)]
    nodes: Vec<ActivityNodeIndex>,
}

#[derive(Debug)]
#[tiger_type(id = 0x808018A7, size = 8)]
struct ActivityNodeIndex {
    public_node_hash: u32,
    node: Pointer<ActivityNodeGateHead>,
}

#[derive(Debug)]
#[tiger_type(size = 0x2C)]
struct ActivityNodeGateHead {
    public_node_hash: u32,
    #[tiger(offset = 0x28)]
    requirements: PointerOptional<DirectorRequirementSet>,
}

#[derive(Debug)]
#[tiger_type(size = 0x30)]
struct DirectorRequirementSet {
    #[tiger(offset = 0x28)]
    simple_requirements: Vec<DirectorSimpleRequirement>,
}

#[derive(Debug)]
#[tiger_type(id = 0x808017F8, size = 8)]
struct DirectorSimpleRequirement {
    selector_or_result_hash: u32,
    runtime_id_a: u16,
    runtime_id_b: u16,
}
```

After structural decoding, add a small RPN printer/evaluator using the opcode
table in `notes/director-unlock-tables.md`. A useful textual disassembly should
print, for every expression:

1. expression index and expression hash;
2. each raw opcode/operand;
3. the symbolic operation;
4. runtime flag/value ID;
5. joined public hash and source scope/slot from the two mapping tables; and
6. reconstructed postfix and parenthesized infix forms, with stack validation.

This keeps package parsing in the reusable prior-work libraries while keeping
the PS3-client-derived opcode semantics in this repository.

## Global-Flag Leads Worth Following

The prior-work vocabulary suggests several concrete searches, with important
scope caveats:

- The separate account, character, clan, class, dedicated-server, and
  dedicated-server-character mapping names strongly support multiple source
  domains feeding one merged runtime namespace. This is consistent with the
  client building a merged state before evaluation. Do not assume every
  runtime ID comes from the selected-character packed array.
- The parallel `unlock_flag_mapping_*` and `unlock_value_mapping_*` families
  match the client's opcode-1 boolean region and opcode-10 scalar region. Find
  and decode sibling arrays in `0x80a5f249`/`0x80a5f24b`, then correlate each
  with the corresponding BAP account/character/clan state source.
- `unlock_server_message_type_*_{set,clear}` suggests that some unlock changes
  can arrive as explicit mutations rather than only as full snapshots. Search
  BAP schemas and package/script rows for those FNV1 hashes before inventing a
  server-side mutation format.
- `investment_director_book`, `activity_option_unlock`, and
  `activity_option_unlock_value` are good package-wide anchors for Crucible,
  difficulty/mode options, and expansion destination gates that may sit above
  or beside the currently decoded child expressions.
- `notify_hud_global_flag` and `ui_notify_hud_global_flag` are plausible leads
  for UI notification paths, including Director or vendor markers. They do not
  supersede the live proof that a quest step drives Ikora's purple quest
  marker; the words may belong to other builds or other HUD systems.
- Charm's current D2 schemas place guessed eight-byte unlock pairs beside
  equipping blocks, reusable plugs, collectibles, record interval objectives,
  and season definitions. This is useful evidence that the unlock service is a
  generic investment/UI facility, but those D2 layouts must not be copied into
  the Destiny 1.24 PS3 tables without a class-ID and binary-layout match.

The most productive next static pass is therefore a full QuickTag scan of the
merged TTK package set with the schema and signatures above, followed by a
typed `tiger-parse` decoder for every hit and sibling mapping array. The EBOOT
remains authoritative for the operation performed by each decoded opcode.
