# 2026-09-18: Sepiks filter population and door limits

Current-main audit found a concrete omitted dependency in the reconstructed
Sepiks guard phase: holder `fe8501fa:24:33` references global filter38, but the
server had only emitted its constructor and had never populated a selector.
Authored config80cb939b does not provide a boss actor reference to fill this gap.

## Native selector analogue and implemented change

Schema `80800750` root`011752b4` wraps `808042e0`/`808043f9`: a four-bit count
and capacity-eight dynamic type34 entries. Guardian filter`fc0e45a3:33:124`
receives native reset+authority count0 (`c0`,6bits) at554/576/719/1007. At1069
it receives count1, dynamic schema`8080091d`, unnamed two-bit enum raw1/logical0,
and actor reference`fc0e45a3:2:95`. Exact payload:
`c70100123afe0722d183805f`,96bits. The same frame contains actor95, holder101
attached to filter124, then the populated filter record; this is an actual
selector/holder dependency rather than a guess from the word "filter".

[Compact receipt](devils-lair-20260918-evidence/sepiks-actor-filter.json) preserves
all five filter records and the exact target. Source:
`captures/ps3/analysis/guardian-intro/reassembled-through-first-weapon.jsonl`.

The new bounded encoder supports this single actor-reference shape only. The
Sepiks guards effect now adds exactly one authoritative filter38 record selecting
its authored fixed boss actor4, with reset=false and no sensed schema. It precedes
the existing holder33 attachment in the generated batch. The effect now has seven
records; boss transition remains two records (holder detach, boss squad demand).
No unrelated filter, visual shield holder, field0 toggle, or guessed health gate
was added. Native Guardian record order is documented above; generated dependency
ordering is policy, not claimed native Sepiks ordering.

This is still a **reconstructed Sepiks experiment**, with no complete native
Sepiks capture and no live shield proof. The encoding and exact native actor
selector are proven; the choice of boss4/filter38/holder33 comes from the scoped
authored names. Populating the selector is necessary for that experiment to
specify an actor; it does not prove invulnerability or visual-shield behavior.

## Door and remaining shield limits

The earlier door evidence remains unchanged: `3c3ec728:4:26`, config80cb93c4,
shares authored entity80aad73d/attachment80ccb1dc with captured door22. The
minimal analogous candidate is its existing typed object authority with
generation1, enabledtrue, invalid source and8080279a fields
`[0,0,1.0,0,0,0.0,1,0,0.0]`. This establishes activation/restore for native22,
**not** an open-door semantic or the correct lair trigger. No door command is
added by this commit. Parent should evaluate actual passage before adopting it.

Shield holders30–32 point to asset80cb9a29, holder33 to80aabb15 and performance
holder34 to80cb9a2a; these different assets do not establish an activation or
release sequence. The existing boss command already detaches33. There is no
capture-supported additional detach/toggle command to recommend yet.

## Validation and provenance

Focused tests compare the complete96-bit native Guardian record, independently
read its dynamic selector/reference, check reset-only delta behavior, reject
unsupported actor references/layouts, and verify the seven-record guard scope
and unchanged boss scope. `go test ./v2/internal/bap -run
'Test(SepiksActorFilter|DevilsLairSepiks)' -count=1` passes.

Schema decoding used `tools/decode_bap_schema_bits.py --handle 0x80800750`,
ELF `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`, manifest
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No additional package extraction, live process access, input, or writes occurred.
