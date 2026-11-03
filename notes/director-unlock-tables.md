# Director Unlock Table Reconstruction

This note records how to reconstruct Destiny 1.24 Director unlock expressions
and Activity-node requirements from the active PS3 investment rows. It is the
methodology reference; extracted `.bin` rows under `.d1` are local derived game
data and are not durable evidence.

For the broader expression-to-consumer inventory (757 character slots with
references), native caller checks, and unresolved vendor action namespace, see
`notes/unlock-expression-contexts.md`. In particular, the 144 keyed expressions
below must not all be described as child-list gates: the native child iterator
selects a different subarray of the same resource.

For the audit of V4NGUARD/Charm tooling, reusable class IDs, a QuickTag schema,
and a `tiger-parse` implementation sketch, see
`notes/prior-work-unlock-tooling.md`.

## Active Rows

Use the highest active update variants for this client build, not a same-index
row from a later or stale package variant:

| Tag | Active package | Purpose |
| --- | --- | --- |
| `0x80a5f249` | `ps3_investment_globals_012f_4` | Selected-character source slot / public flag hash / runtime unlock ID bridge. |
| `0x80a5f24b` | `ps3_investment_globals_012f_4` | Runtime value mappings used by expression opcode `10`. |
| `0x80a5f219` | `ps3_investment_globals_012f_4` | Global keyed compound expressions and separate child-group arrays. |
| `0x80a60d9f` | `ps3_investment_globals_0130_4` | Activity-node definitions and simple requirements. |

Extract those tags with the established Oodle-backed Tiger package tooling
described in `tools/README.md`. Preserve the package name in the output
provenance: package indexes can otherwise select a same-index row from the
wrong patch variant.

All integers below are big-endian. Offsets are file offsets in the extracted
row, before the game's resource loader applies relocations.

## Source Slot To Runtime Unlock ID

The active `0x80a5f249` row contains several embedded arrays. The relevant
selected-character source array is the third one; it is not the tempting data
at file offset `0x30`.

For the active 1.24 row:

- the subtable header begins at `0x51b0`;
- its `u32` count at `0x51c0` is `0x65c` (`1628`);
- its fixed-width records begin at `0x51d0`;
- record width is eight bytes.

Record `slot` is:

```text
record = 0x51d0 + slot * 8
+0x00  u32 public unlock-flag hash
+0x04  u16 runtime unlock ID
+0x06  u16 zero/reserved
```

The record index is the decoded selected-character source slot. It is not the
same number as the historical `reefSelectedBodyThreeBitEntryAnchor` diagnostic
label in `v2/internal/bap/projector.go`: that raw-wire anchor starts 15 bits,
or five three-bit entries, after source slot zero.

The corrected raw-wire starts are:

| Selected-body layout | Source slot zero | Historical diagnostic entry zero |
| --- | ---: | ---: |
| 20,416-byte body | bit `0x1c0d1` | bit `0x1c0e0` (`0x381c * 8`) = source slot 5 |
| 20,338-byte body | bit `0x1be61` | bit `0x1be70` (`0x37ce * 8`) = source slot 5 |

Therefore:

```text
source_slot = historical_diagnostic_entry + 5
historical_diagnostic_entry = source_slot - 5
```

The five values immediately before the old long-layout anchor are real status
values (`5,5,5,3,3`) in the Tower, Moon, and 2026-07-31 Reef snapshots; they
are not padding. Historical debug projection names used the old entry numbers;
when reading those experiments, distinguish them from actual source slots.
The corrected sequence contains exactly 2048 status values and is followed by
`4,0,0,0,0`. Consequently the old-anchor all-2048 projection overwrote five
following fields and was not a valid unlock-array saturation test.

This correction produces two live/static joins:

| Historical diagnostic entry | Physical bit, long layout | Actual source slot | Public flag hash | Runtime ID | Live effect |
| ---: | ---: | ---: | ---: | ---: | --- |
| 57 | `0x1c18b` | 62 | `0x8e61ff49` | `0x00aa` | Venus/Reef exposure |
| 65 | `0x1c1a3` | 70 | `0xc08af40b` | `0x00b9` | Mars exposure |

This provides both useful joins:

```text
raw diagnostic entry + 5 -> source slot -> public flag hash -> runtime unlock ID
public flag hash -> source slot and runtime unlock ID
```

Do not compare the wire slot directly with an Activity-node requirement or an
active expression operand. Those consumers use the translated runtime ID.

The offset correction invalidates the earlier isolated Dreadnaught probe:
debug entry `879` changed source slot `884`, not the Dreadnaught requirement's
source slot `879`. A corrected probe for source slot `879` must change legacy
diagnostic entry `874`. The same `-5` conversion applies to the previously
listed Taken King campaign source slots.

The corrected live retry set actual source slot `879` to `7` at long-layout
body bit `0x1cb1e` (legacy diagnostic entry `874`). The client accepted the
20,416-byte projection and reached the Director, but the map remained
Earth+Tower with no Dreadnaught icon or reveal. Source slot `879` is therefore
insufficient by itself; the node still needs additional compound-expression
and/or Director-list state. A corrected multi-slot retry then set all known
Taken King campaign direct-requirement source slots
`469,470,871..880` to `7`. The client accepted the 23,905-byte projection and
reached the Director normally, but it again showed only Earth+Tower. All known
direct simple gates together are therefore insufficient; the remaining gate
is in compound-expression and/or other Director materialization state.

## Compound Expression Index

In active row `0x80a5f219`:

- file `0x1c` holds expression count `0x90` (`144`);
- the expression index begins at file `0x50`;
- each index record is 12 bytes.

For expression index `i`:

```text
index = 0x50 + i * 12
+0x00  u32 step count
+0x04  u32 relative offset
+0x08  u32 expression hash

expression = (index + 4) + relative_offset
```

The relative offset is based at the address of the relative-offset field, not
at the start of the file or index record. This base rule is also used by the
Activity-node index below.

At the resolved expression address, the raw extracted form has a 16-byte
header. The inline serialized steps begin at `expression + 0x10`; use the
index count (and verify it against the `u32` at `expression + 0x00`). The word
at `expression + 0x04` is loader/relocation metadata in this raw form, not a
file-relative step pointer.

Each step is eight bytes:

```text
+0x00  u8  opcode
+0x01  u8[3] reserved
+0x04  u32 operand
```

For runtime-flag and runtime-value operands, the client consumes the low 16
bits. Constants consume the complete 32-bit operand. Operator records commonly
carry `0xffffffff`; it is ignored.

## Postfix Evaluation

`EvaluateUnlockExpressionCont` at EBOOT address `0x00c5cbd4` evaluates the
steps as reverse-Polish/postfix bytecode with a maximum 64-value stack. Operand
steps push; unary operators replace the top entry; binary operators consume
the top two entries and push their result. A valid expression must finish with
exactly one stack value.

The decompiled 1.24 opcode behavior is:

| Opcode | Stack operation |
| --- | --- |
| `1` | Push boolean runtime unlock flag `operand & 0xffff`. |
| `2` | Boolean NOT. |
| `3` | Boolean OR. |
| `4` | Boolean AND. |
| `5` | Boolean NOR. |
| `6` | Integer inequality in the current decompile. |
| `7` | Boolean NAND. |
| `8` | Integer equality. |
| `9` | Integer inequality in the current decompile; the reason for the duplicate opcode remains unlabelled. |
| `10` | Push runtime scalar value `operand & 0xffff`. |
| `11` | Push 32-bit constant. |
| `12` | `left > right`. |
| `13` | `left >= right`. |
| `14` | `left < right`. |
| `15` | `left <= right`. |
| `16` | Addition. |
| `17` | Subtraction. |
| `18` | Multiplication. |
| `19` | Division; evaluation fails on zero divisor. |
| `20` | Remainder; evaluation fails on zero divisor. |
| `21` | Arithmetic negation. |

Opcode `1` calls the runtime-flag lookup against the first `0x2000` bytes of
the merged unlock state. Opcode `10` looks up a scalar in the second region at
merged-state offset `0x2000`. `BuildMergedUnlockRuntimeState` (`0x00c5b9d0`)
and `ApplyUnlockSourceToMergedState` (`0x00c5b068`) construct those inputs from
the available progression sources.

The source classification was corrected by tracing the live backing objects:
mapping case `3` consumes the 253-entry `account_offer` source, while case `7`
consumes the 1,628-entry selected-character source described above. The earlier
case-3 selected-character label was wrong.

Account history has a separate direct reader: dispatch index `4` targets
`0x00c5b0fc`, which calls `0x00c5ae9c` over account `+0x383c` using the
service `+0x13c` source mapping. Index `0` instead targets `0x00c5b49c` and
reads explicit selected runtime override vectors. The
[Amanda source correction](../progress_logs/2026-10-26-visual-semantics/equipment/account-history-amanda012/source-route-correction023.json)
withdraws the earlier source0 label. The default merger order `12,3,1,0`
does not itself establish how this vendor selects or expands direct source4.
The scoped source705/runtime1167 availability result rests independently on
the complete received account records and the native offer contrast.

For selected-character mapping case `7`, `ApplyUnlockSourceToMergedState`
copies the complete schema-decoded source status byte into the mapped runtime
slot; it does not mask a single bit. `CheckRuntimeUnlockFlagCont`
(`0x00c5be74`) later turns that decoded runtime status into a Boolean by testing
whether it equals enum value `2`. The later schema recovery established a
presence bit plus a two-bit value with bias1: stored/wire value3 decodes to
enum2. The historical value-aligned three-bit probe also included the next
entry's presence bit; its `7` corresponds to value3, not a three-bit status enum.
See `notes/bap-schema-bitstream.md` and `notes/investment-policy.md`.

Generated service flags provide a separate visible consumer. The
[accepted cold Crota contrast](../progress_logs/2026-10-26-visual-semantics/infrastructure/runtime-unlock-status020/result023.json)
held the normal node 15/group `31ef6850` context and changed only runtime ID
`00e9` Status 2/1/2 (wire 3/2/3): the named Crota skull and selectable Level 30 Easy
card with green Launch appeared, disappeared, and returned in fresh lifetimes.
Native source 1 copies these service statuses after schedule source 12; the
complete emitted selected-character source 0 owner was absent. Entire selected
and world resource bodies matched across all three legs; generated summary and
profile differed only in `00e9` and ordinary server times. This establishes that
exact cold availability predicate, without assigning meanings to statuses -1/0,
other IDs, hot updates, matchmaking, or gameplay outcomes. History codes 3/1
remain distinct: they decode to native 2/0, unlike target Status 2/1.

The account-offer source is materially different. In a live 1.24 run the
singleton at `0x01ab6250` pointed to the account-offer object at `0x600e3b58`;
its 253 decoded status bytes begin at object offset `+0x4f80`. The population
path through `0x002a8080` / `0x002af608` reads the account resource: the latter
calls `0x002aeec8`, which looks up parent4/type0 in the resource manager via
`0x0047e3cc`. The result is installed at unlock context `+8`, and mapping
case3 copies account bytes `+0x4f80` (BAP root14.1). The former local-only
entitlement-enumeration claim was incorrect. Boolean runtime checks require
decoded value2; the two-bit schema subtracts bias1, so packed3 is true.
This merge/check path does not read root14.0's timestamp at `+0x4f78`; other
refresh/expiry handling remains unproved. See
`progress_logs/account-offers-20260917-evidence/static.json`.

The current First Firewall card provides a direct visible account-offer
consumer. With the other 255 statuses held, cached source slot248 wire3→2→3
became native decoded2→1→2 at account `+0x4f80`. Normal selection at A and A2
returned to Orbit with green Launch; B opened the Taken King offer panel.
The promotion manager's last descriptor changed `ffffffff→80a5e24e` and,
after ordinary Dismiss and reselection, returned to `ffffffff`. The active
node260 requirements join common rows0/3 to `80a5f256`, whose failing
`0x138b` branch selects that descriptor while slot221/`0x0a6e` stays true.
This establishes a cached prerequisite/promotion role, not purchase or platform
license authority. No world launch was attempted. Exact wire/native/original
joins and the staged descriptor correction are in
`progress_logs/2026-10-26-visual-semantics/equipment/re-account-offers-001/result009.json`
and `source-and-descriptor-correction010.json` in the same directory.

The shipped Dreadnaught patrol root (active Activity-node short ID `91`) gave a
useful end-to-end check. Its dependency graphs require:

```text
!flag 0x0d3b
!flag 0x0131
 flag 0x01b3
 flag 0x0a6e
 flag 0x138b
```

The live account-offer joins were slot `1` -> runtime `0x0131` value `1`, slot
`221` -> `0x0a6e` value `2`, slot `231` -> `0x0d3b` value `1`, and slot `248`
-> `0x138b` value `1`. The negated requirements pass, `0x0a6e` passes, and the
only failing mapped requirement is slot `248`, public offer hash `0x78e1f4b5`
(`The Taken King`). This explains why selected-character unlock overrides and
content-manifest entitlement-record rewrites did not make the patrol load: the
failing value belongs to the separate account-offer source.

Here `91` is specifically a validated short ID in the active Activity-node
table. A separate contiguous `83..92` sequence recovered from the hiveship
activity package is package-local root ordinal data and is not generally the
same namespace. Active short ID `83` is public activity `0x670ac18a` (The
Summoning Pits), not `mission_touchdown`; active short ID `272` is public
activity `0xbe2a2b4d` (The Dreadnaught). Consequently the earlier short-ID-83
permission analysis and selected-character slot-85 probe describe a mismatched
Summoning Pits node and must not be used as Dreadnaught admission evidence.

The 2026-08-16 corrected node-272 activity-admission retry also set actual
source slot `879` to `7` after passing the local DLC branch and still returned
permission error `0x18` (`urchin`). The exact native node-272 record has
`+0x48 = 28`, which is compared to a character-derived scalar by the separate
rank/scalar predicate. Later server projection made level 40/light 42 render
in orbit, but the admission path still read derived float `0x41230453`
(`10.1885557`) from `state+0x4004`; resending the p0 summary did not change it.
Thus source slot `879` and visible level fields are both insufficient to
materialize the Director destination or admit the server-substituted node-272
transition.

A minimal static reconstruction loop is therefore:

```text
for each 12-byte index record:
    count = be32(index + 0)
    target = index + 4 + be32(index + 4)
    hash = be32(index + 8)
    for n in 0 .. count-1:
        step = target + 0x10 + n * 8
        opcode = u8(step + 0)
        operand = be32(step + 4)
        append opcode/operand to expression hash
    validate the postfix stack depth and evaluate if runtime state is known
```

### Mars Expression Trace

Source slot `70` maps to runtime flag `0x00b9`. It occurs once as an opcode-1
operand in the parsed active compound-expression set, at expression index
`116`. The eleven decoded steps are:

```text
flag 0x01b3
flag 0x00b9
value 0x037a
NOT
value 0x037a
constant 1
arithmetic negation
opcode 9 comparison
AND
AND
AND
```

The public `Meridian Bay, Mars` Director book cross-check also uses public flag
`0xc08af40b` in its visibility expression. Together with the live one-bit A/B,
this traces the formerly named wire entry `65` through source slot `70` and
runtime flag `0x00b9` into the Director's normal expression path. Runtime
`0x00af` belonged to the incorrectly joined table record at source slot `65`;
its absence from the relevant expressions was a symptom of the five-entry
anchor error, not evidence for a separate Mars-only control path.

## Activity Node Index And Simple Requirements

In active row `0x80a60d9f`:

- file `0x04` holds node count `0x152` (`338`);
- the node index begins at file `0x70`;
- each index record is eight bytes;
- the index number is the runtime Activity-node short ID.

For short ID `id`:

```text
index = 0x70 + id * 8
+0x00  u32 public Activity-node hash
+0x04  u32 relative offset

node = (index + 4) + relative_offset
```

The resolved node begins with the same public Activity-node hash, which is a
useful pointer-arithmetic check and the join to public manifest definitions.
Treating the relative word as an absolute file offset lands in the wrong row.

An October28 original Patrol the Moon / Level8 / Easy Launch independently
joins protobuf `DirectorSelection.ActivityHash` field1 to `0x4990ddce`. The
same-context response and ordinary Moon admission accompany that selection.
In this exact installed table, index93 at file0x358 resolves through relative
0x65b0 to node0x690c, whose leading hash is also0x4990ddce. The extracted row
and actual installed `_4` package were rehashed. [Root211](../progress_logs/2026-10-26-visual-semantics/presentation/P05-activity-hash-root-independent-review001.json)
accepts this observational selection association. Node index93 is this table's
short ID; it does not establish S01 ContentID or another catalogue namespace,
isolated hash causality, other difficulty values or other tuple fields.

The node's simple-requirement list is reached as follows:

```text
list_relative = be32(node + 0x28)
if list_relative == 0:
    the node has no direct simple requirements
else:
    list = node + list_relative
    count = be32(list + 0x28)
    records_relative = be32(list + 0x2c)
    record[n] = list + 0x28 + records_relative + 0x14 + n * 8
```

Each eight-byte requirement record is currently decoded as:

```text
+0x00  u32 requirement/result hash or selector
+0x04  u16 runtime unlock ID A
+0x06  u16 runtime unlock ID B, often 0xffff
```

`CheckDirectorNodeSimpleRequirementsCont` at `0x00c3d61c` shows that these are
runtime IDs. Join them back through `0x80a5f249` to recover the corresponding
source slot and public unlock-flag hash.

## Director map group states

Activity-node simple requirements are separate from map presentation states.
`tools/package_director_groups.py` decodes group resources808017ae. Root+4 is
an array of20-byte80801918 records: group hash, member count/relative pointer,
then state count/relative pointer. Members8080177d have stride16 and carry the
group hash, a16-bit Activity-node index, and a count/relative expression.
State rows80801791 have stride12: state byte, three reserved bytes, and a
count/relative expression. Both use the existing80801776 postfix steps.
Relative pointers name the array header; elements follow its16 bytes.

For Echo Chamber, verified80a5e24a group14d36b1a selects node294. State3
requires runtime0f07, mapped by80a5f249 to character history935/publice4864a2a.
State4 separately requires completion0f15/source949. This explains why a
level40/Light300 test character with TTK and PlayStation offers can still show
an inactive grey strike. It is the same structure as the independently
validated Crota discovery296 condition, not a reason to grant completion.
An October8 native retry confirmed that changing only discovery935 (leaving
completion949 unchanged) made the ordinary level36 Echo card selectable.
The retail progression action that discovers Echo remains unrecovered.
The October 16 full group inventory also finds `0f07` in Regicide state4 and
The Taken War state3. It is a shared progression input, not an Echo-exclusive
discovery flag; see `notes/unlock-expression-contexts.md`.

Sunless288, Shield291 and SABER285 instead use state3 runtime flags0e0f,
0e0c and0e13. Their reverse-map entries have source kind0/indexffff and do not
map to any of the three persistent arrays or installed time-schedule entries.
Native00c5b068 case10 calls00c5a7bc over the selected inventory. For an applicable
owned item,00c5a448 resolves its+10 objective component808018b5 and80804f8d
objective-definition indices. Each resolves through manager virtual+20c into
80a5f242 (root808019fa,40-byte80801e83 records). If00c40420 finds the objective
incomplete, its+18/+1c array8080479f supplies16-bit runtime flags to enable.
These are computed incomplete-objective flags, not persistent discovery slots:

| Strike | Quest raw kind | Objective hash | Value selector | Enabled flag |
| --- | ---: | --- | --- | --- |
| Shield Brothers | 39060 | 511bba1c | 0344 | 0e0c |
| The Sunless Cell | 39066 | c78202db | 034a | 0e0f |
| Fallen S.A.B.E.R. | 39069 | c1527dc3 | 034d | 0e13 |

All three use comparison mode0 and threshold1. Native00c44018 considers mode0
complete when current>=threshold; a nonzero mode instead requires a nonzero
current value<=threshold. The value can come from the owned instance or merged
scalar state. Objective-definition indices, value selectors and unlock IDs are
distinct. An unlocked disposable account can own these incomplete steps through
the existing item/quest APIs; no global availability override is required.
This static producer proof does not establish their native launch or the full
retail quest event dispatcher. The compact item/definition/native joins are in
`captures/ps3/analysis/20261008-strike-inventory/director-quest-unlocks.json`.

The owned-item value lookup is positional in the installed definition, rather
than keyed by the transmitted runtime selector vector. Native `00c5c1bc` walks
the installed item's relative list at `+0x28`, matches each signed16 value
selector, and reads the corresponding signed32 counter at runtime item
`+0x88 + 4*i` (`80801732.root.6`). It does not read runtime `+0x78` (root.5).
These value selectors are distinct from the objective-definition references at
installed `+0x10`: Essential Elements has references 377/378 and value selectors
447/448. Current source copies the latter into root.5, but that transmitted
vector's broader native consumer remains unresolved. The bounded historical
journal controls and current static reader qualification are recorded separately
in `progress_logs/2026-10-26-visual-semantics/equipment/re-quest-objectives-001/`;
they do not validate the current projector or a Director availability outcome.

Compact rows and source fingerprints, including a Crota cross-check, are in
`captures/ps3/analysis/20261008-strike-inventory/director-discovery-gates.json`.

## Public Manifest Cross-Checks

The local public Bungie manifest is useful for names and semantic checks, but
it is not the active binary table. Useful joins are:

- `DestinyDirectorBookDefinition.id` / `bookHash` for destination books;
- `DestinyActivityDefinition.activityHash` and `destinationHash` for named
  activities on a destination;
- `DestinyActivityBundleDefinition.bundleHash` and Director-book
  `activityBundleHashes` for public node/activity hashes from the first word of
  an active node index (some active hashes join directly to an Activity rather
  than a `nodeDefinitionHash`);
- `isVisibleExpression.steps[].flagHash`, translated through `0x80a5f249`.

Public expressions and active compound rows need not be byte-for-byte copies.
Use a shared flag hash/runtime ID as corroboration, and use the active package
row plus the EBOOT evaluator for the actual client-side expression.

The generated `notes/director-unlock-slot-catalog.md` applies those joins to
every selected-character slot currently seen by a Director expression, a
Director node requirement, or a flag-named public-manifest consumer. It also
lists Director runtime IDs with no selected-character source-slot join. The
generator and exact inputs are documented in `tools/README.md`.

## Reconstruction Checks And Known Boundary

Before trusting a decoded result, verify all of the following:

1. the package variant is the active `_4` row for this 1.24 client;
2. relative offsets are based at their own four-byte field;
3. a resolved Activity node begins with the index's public hash;
4. expression steps keep a valid postfix stack depth and end at depth one;
5. public flag hashes are translated to runtime IDs before comparing them with
   active expressions or node requirements.

The Director is not controlled only by these two requirement layers. A node
may be rejected by its direct simple requirements or hidden after none of its
compound-filtered children survive. `RefreshDirectorMapModel` (`0x007a3fbc`)
also consults an optional count-plus-six-short-ID array from character state,
but a live PINE A/B found that array empty both for the Earth+Tower baseline
and while source slot `70` exposed Mars. It is therefore not the authoritative
top-level destination membership list. Its exact semantics remain unresolved;
tracked/objective marker state is plausible, but the array capacity alone is
not evidence.

## V2 Debug API And Persistence

V2 treats the active `0x80a5f249` selected-character mapping as a first-class
registry in `v2/internal/investment`. The checked-in generated form is a
normalized six-byte record per source slot (`u32 public hash`, `u16 runtime
ID`); it does not include the extracted package row's reserved data. Rebuild it
from the exact active row with `tools/generate_investment_unlock_flags.py`.

The debug surfaces are:

```text
GET  /debug/unlock_flags
GET  /debug/character_unlock_flags
POST /debug/character_unlock_flags
```

`GET /debug/unlock_flags` returns all 1,628 rows and their package provenance.
Rows with known consumers also include an evidence-qualified `name`,
`usage_count`, and structured `usages`; `used_only=true` filters out unnamed
rows and `q` searches names, annotations, usage descriptions, and evidence.
`GET /debug/character_unlock_flags` resolves the character's effective values
from the actual projected selected-character inventory body and distinguishes
them from explicit overrides. POST retains the historical three-bit probe
representation (`0..7`) for RE compatibility. The September 15 schema audit
established that these probes contain **two value bits plus the following
presence bit**. Projection writes `raw >> 1` into the native two-bit value;
it never overwrites another field's presence bit. Clearing an override restores
the character's persisted native history baseline, not a transport fixture.

Selected 80801714 root.11 is this same 2048-entry history/Director array.
Completion receipts and explicit overrides share it. Structural schema spans
replace fixed body-length anchors, so preceding optional fields may vary.
The former 20,416/20,338-byte bit anchors remain historical RE evidence only.

The API setting is character-scoped because this mapping feeds the selected-
character resource. It becomes visible to the client on the next full
selected-character inventory projection; there is currently no immediate
out-of-band BAP update for this large state body.
