# 2026-10-16 — Unlock expression consumer research

Request: trace additional mapped unlock flags through expressions, then recover
the context in which those expressions are used. Research only; no runtime
unlock policy, database mutation, gameplay trial, commit or push was requested.

Read the current Director/source-map, investment and quest reward notes, then
reused the active package parsers and pristine PS3 1.24 Ghidra project. The
project was opened read-only with `-noanalysis`; no executable patch was made.
The ELF digest and selected native output are preserved with the research
artifact, not anchored solely to the ignored local project.

## Results

- Added `tools/package_unlock_contexts.py`: source slot/runtime flag joins,
  separate scalar-source joins, full postfix ASTs, exact expression field
  offsets, named Director/vendor contexts, raw unresolved action operands and
  deterministic compressed output. It reuses existing typed array, expression,
  Director, vendor and identity parsers instead of introducing a second wire
  decoder or an unrestricted server expression VM.
- Covered ten Director group resources/232 groups, 290 member expressions,
  758 state expressions, all 57 active vendor definitions, 8,909 sale
  prerequisites, 390 event conditions, 464 action conditions, and 144 global
  keyed expressions. Empty expressions remain explicit, not assumed false.
- 584 distinct character slots are read in those families. Union with the
  older catalog gives 757/1,628, adding 418 slots. All 93 character slots
  referenced by current quest progression policies occur in that union.
  This is consumer coverage, not exclusive naming or proof of retail writes.
- Recovered additional context for shared story/Director flags, Trials reward
  tiers and negated purchase predicates, and Eris armor conditions. Slot 935
  is read by Regicide state 4 and Taken War/Echo state 3, so its prior Echo label
  should not be interpreted as its exclusive meaning.
- 39 global keyed expressions match 20 installed vendor identities. They use
  47 distinct keys overall. Exact bytecode comparison finds no identity with
  the decoded Director group-state expressions. Consumer identity and matching
  hashes alone are insufficient to infer which UI operation uses them.

## Native checks and corrections

The expression evaluator's true entry is `00c5cbcc`, before the historical
`00c5cbd4` continuation label; its wrapper starts `00c5cfd0`. Fresh references
were followed into UI/prerequisite consumers. This confirms the need to retain
polarity, scalar/flag distinctions, signed constant construction, duplicate
inequality opcodes and the 64-entry stack bound.

`007d75b8` walks the selected event's 12-byte action records and conditionally
adds choices after checking action +0 expressions. Four installed actions have
nonempty predicates. The old exporter had retained their raw bytes but omitted
this expression layer. The new research exporter follows it explicitly.

The historically named child-group accessor returns `80a5f219 + 4`, while
iterator `0046a704` adds `28`: it uses file +2c, not the 144-record array at
file +1c. The old broad child-list description therefore overstates the proof.
Current notes now distinguish the keyed expressions from the child subarray.

The tentative interpretation of vendor action +0a as a runtime completion flag
did not survive scrutiny strongly enough to count as evidence. A direct join
connects the Sleeper reward action to the Trials armor gate (1991/source450),
and a Draw from the Void turn-in to the Warmind Sparrow history gate
(2507/source617). Native action selection confirms the expression but does not
establish the trailing field's namespace or effect consumer. A finite scan of
candidate halfword consumers did not resolve it; no claimed setter was added.

An early local exploratory export included 141 mapped action-operand slots and
would have inflated the union to 861. That inference was removed before the
durable export. The checked inventory is 757 and has no action-to-flag write
edges. Existing production `CompletionFlag` writes were left unchanged because
this research has identified an unproven assumption, not its correct replacement.
The current reward note now qualifies the Sleeper trial's observed server write
instead of presenting it as independent retail evidence. Old progress logs and
trial receipts remain historical evidence and were not rewritten.

## Evidence and validation

Durable derived outputs:
`captures/ps3/analysis/20261016-unlock-expression-contexts/`.
Current findings, examples, limits and next RE targets:
`notes/unlock-expression-contexts.md`.
Tool invocation and required active-package verification: `tools/README.md`.

Validation performed:

- Full re-export twice; compressed JSON and Markdown byte-identical.
- Fresh vendor parsing equals the independent October 14 vendor export for all
  57 definitions, including sale/event/action indices.
- All 152 scalar mappings match the existing generated native-source catalog.
- Four targeted tests cover actual Eris predicate polarity, scalar order/sign,
  malformed/oversized expressions and cross-namespace numeric collisions.
- All 10,955 recorded expression-field offsets were independently passed back
  through the typed expression decoder and matched their indexed bytecode.
- Four new targeted tests and seven related quest-schema/parser tests passed.
  `git diff --check` and whitespace review of new text files passed.

No Go server code changed. No emulator run or server test suite is needed to
validate an offline research export; this pass does not claim any new gameplay
behavior or independently establish retail producer/reset semantics.

## 2026-10-16 follow-up — expression result semantics

The user requested a second pass focused on the result of each expression,
including quest availability versus periodic reward lockouts. Completed this
before beginning the separately requested offline mission regression work.

A direct executable-section branch scan found 55 calls to the checked-context
wrapper, 20 to the direct wrapper, and eight to the core evaluator. Existing
Ghidra xrefs had only indexed 16/8/2 because misclassified PPC save helpers hid
blocks. Bounded analysis-only normalization recovered the important callers.

- `00c367b4` selects Director group states from the end, defaulting to0; empty
  predicates match. `002b8840` records state changes and uses state>2 before
  collecting member activities. Eight offline cases using installed Crota,
  Nightfall and story-threshold predicates verified last-match priority,
  completion indicators and later access vetoes. No client was launched.
- `0046b7b0` is the actual consumer of the144 global keyed expressions: it
  collects matching keys, caps at100 and sorts. `0038a480` publishes this list
  to listeners through an indirect dispatch. Exact final HUD marker bindings
  remain unresolved. This corrects the earlier unresolved-consumer boundary
  without resurrecting the disproven child-list-array association.
- Quest-stage/name joins show Sleeper stage0 offer versus stage200 turn-in,
  Back in the Saddle class-specific handoffs, and House of Wolves offer context
  behind the earlier Mars-related operand. Negative receipt flags do not by
  themselves establish permanent/daily/weekly reset behavior.
- `00c5f1b8` chooses the next passing vendor event; `007d75b8` independently
  filters its action choices. `00c5c780` selects the first passing result from
  a conditional companion resource used by prerequisite/failure-display paths.
- Periodic candidates include account scalar29's <1/==1 story-group split,
  character slot870's Vanguard Nightfall completion display, and legacy weekly
  slots424–427. Their setters/reset policy are still unproved. Crota's aggregate
  normal-or-hard completion display cannot represent per-encounter loot credits.

New compact native evidence, call inventory and worked cases are beside the
first export. Updated current findings in `notes/unlock-expression-contexts.md`.
No runtime reward/unlock behavior was changed or inferred from UI status alone.
