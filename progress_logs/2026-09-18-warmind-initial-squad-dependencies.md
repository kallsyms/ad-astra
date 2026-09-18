# Warmind initial squad dependencies — September 18, 2026

Read-only follow-up to `2026-09-18-warmind-objects-mode.md`. The `objects`
mode is a plausible full-mission **experiment**. The earlier warning about
omitted later guard vector arities should not be read as a proven progression
blocker. No additional annotations or live controls were introduced.

Capture source: `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`,
primary connection13, initial58400. The existing fully decoded squad table is
`mission-initialization-20260917-evidence/warmind-initial-versus-effects.json`.
Its `selected_effect` booleans predate addition of58536/58597; both are now
selected pipe-room effects. Current selections were checked against
`warmind_piperoom.go`, `warmind_travel.go`, and `warmind_defense.go`.

## Later supplied versus initial only

All indices below are in registry85639451, squad family1. Counts are logical
field3 vectors; routing is the numeric pair fields12/13, without invented enum
names. `objects` includes all27 initial squad→AI references, both zero AI
vectors, and pipe11/12 counts plus field5=1 through its `members` base.

| Squads | Selected native activation | Fields supplied by that activation | Remaining initial difference |
| --- | --- | --- | --- |
| 11/12 | Initial58400 only for positive demand | Generated members supplies [2]/[1], field5=1 | Native routing4/0 and5/1 versus constructor0/0 |
| 13/15 | 58536 | Counts[1,1]/[2], field5=1, seed, routing7/4 and2/2 | No missing positive count or routing at activation |
| 16 | 58597 | Counts[3,1], field5=1, seed, routing6/3 | Same |
| 20 | 58883 | Counts[1,2], field5=1, seed, routing2/0 | Same |
| 22/24/26/28 | 58887/58887/58890/58901 | Field5=1, seed, routing3/2; no field3 | Native initial[0] versus generated empty vector |
| 30/31/32 | 59206/59212/59228 | Counts[4,0]/[2,0]/[3,0,1], seed | Native initial routing8/6,9/4,10/5 retained; generated0/0 |
| 33 | 59594 | Counts[4,1], seed, routing13/9 | No missing positive count or routing at activation |
| 35 | 59621 | Counts[4,1], seed | Native initial routing11/11 retained; generated0/0 |
| 37/38/39 | 59648/59677/59700 | Counts[2], seed, routing5/3 | No missing positive count or routing at activation |
| 40/42 | 60277/60294 | Counts[0,3], seed, routing18/15 and19/16 | Same |

Later-wave field5 starts at0 in native58400 and remains0 through these selected
activations, matching the constructor. Their positive vectors replace the
initial zero vectors, including vector arity. This provides no basis to add
initial positive populations or reset field5=1 to later waves.

The guards-room rows also update actor family2 indices23/25/27/29. Their decoded
authority prefixes set field0=1, fields1/2 logical0, field3=true and include
field6. Its deeper type38 payload remains undecoded by the generic walker;
no claim about that nested payload is needed here. Frame58887 has two equal-size
72-byte rows; `loadStoryProjection` retains the second through its `extra` map,
so guard24/actor25 are not lost by the frame/size key. These explicit actor
updates mean initial squad[0] versus empty is not evidence that a positive
member demand is missing. Its runtime relevance remains unproved.

Native routing-only updates58490,58652,59104,59428,59478,59578,59979,60087 are
not selected by the current policy either. Any resulting behavioral difference
already exists in the captured-initialization baseline; it is distinct from
loss of the initial-only values listed above.

## Bounded routing consumer evidence

Static analysis used local `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
with patch provenance
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Tools: `tools/disasm_ppc_elf.py` and the existing descriptor walker. Constructor
proof remains in `mission-initialization-20260917-evidence/squad-constructor-defaults.json`.

Authority field12+68 copies to runtime+348 at20c978/97c; field13+6c copies to
runtime+34c at20c980/98c. The latter is more than an unexplained integer:
20c84c loads it, and20c850..858 skips attachment for -1. The path resolves the
AI-objective reference, passes that index to199b58 at20c8e0, and199b8c multiplies
it by8. The callee accesses a two-word head at AI-objective base plus its+120
relative offset, index*8, and+130/+134. It copies the old head into the squad
resource+394/+398 at199bc8..bd8, then writes the supplied squad handle/offset
as the new head at199bf0/bf8. Thus field13 selects an indexed squad-list
attachment within the AI objective. Zero selects a real slot; -1 skips it.

This establishes a meaningful routing difference, **not** that slot0 prevents
spawning, a semantic name for each index, or a full behavioral interpretation
of field12. Positive member deficits have a separate consumer at20c344..20c3a4
leading to248704/247300 through20c43c/44c. No new unconditional spawn requirement
was established. The seed remains legal constructor0 until replaced by later
authority; copying captured seeds is unwarranted.

## Trial interpretation

Proceeding beyond the first room with `objects` is reasonable without adding
more native differences as annotations. Observe terminal interaction, wave
actor appearance/clearing, and array activation separately. Failure of wave1 or
wave2 squad35 would make the retained routing difference a bounded next
investigation; it would not prove that copied routes are the correct fix.
Success through results would be evidence for this authored activity and
initializer mode, not a general recovered mission script.

Validation was read-only: selected native records were loaded with a temporary
focused Go fixture test (passed; removed afterwards), followed by descriptor
prefix decoding and bounded disassembly. No persistent code or live state changed.
