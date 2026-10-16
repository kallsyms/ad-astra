# Unlock flags: expression consumers

The October 16 static pass traces **584 character-history slots** through
installed expressions. Combined with the older 339-slot catalog, **757 of 1,628
slots** now have a recorded reference: **418 additional slots**. These counts
describe consumer coverage, not fully understood meanings or proven setters.
The older server/API naming catalog remains at 339; this is a separate research
inventory, not a policy update or a reason to enable every referenced flag.

The reproducible exporter is `tools/package_unlock_contexts.py`. Its compact
output and native evidence are under
`captures/ps3/analysis/20261016-unlock-expression-contexts/`. The JSON preserves
full expressions, including NOT, OR, scalar comparisons and operand order;
flattening an expression into a list of required flags loses its meaning.

## What was traced

| Installed consumer family | Expressions, including empty ones | Character-history slots read |
| --- | ---: | ---: |
| Director group state | 758 | 136 |
| Director group member selection | 290 | 6 |
| Vendor sale prerequisite | 8,909 | 415 |
| Vendor event condition | 390 | 136 |
| Vendor action condition | 464 | 2 |
| Global keyed compound expression | 144 | 43 |

Counts overlap. The inputs contain ten Director group resources (232 groups)
and all 57 vendors in the active vendor index. They do not constitute every
possible expression-bearing resource in the game. Unreferenced flags remain
unresolved; absence from these families does not mean a flag is unused.

The source map keeps account history (2,352 slots), account offers (253) and
character history (1,628) separate. Scalar reads join a different table:
31 account values and 121 character values. A scalar ID equal to a flag ID
does not identify the same state. Matching scalar public hashes to installed
item names supplies useful quest-chain context without inventing a producer.
Computed incomplete-objective flags retain their objective definitions rather
than being assigned fictitious persistent-history slots.

## Concrete relationships

| Character slot / runtime flag | Installed read context | Interpretation boundary |
| --- | --- | --- |
| 56 / `009f` | The Dark Beyond group state 4; Patrol the Moon group state 3 | Same progression input participates in completion and later availability. |
| 62 / `00aa` | A Stranger's Call state 4; Patrol Venus state 3 | Consistent with the earlier Venus/Reef book visibility joins; not an independent universal destination bit. |
| 70 / `00b9` | A Key Awaits state 0; Vestian Outpost state 4 reads `09f7 OR 00b9` | The OR branch must survive any policy reconstruction. |
| 935 / `0f07` | Regicide state 4; The Taken War and Echo Chamber state 3 | Broader than the previous Echo-discovery label. This pass does not prove the retail setter. |
| 949 / `0f15` | Echo Chamber state 4 | Distinct from the preceding discovery input. |
| 180, 181 / `0157`, `0158` | Eris armor sale prerequisites at sale field `+44` | The predicate requires `0157 AND NOT 0158`, not both flags enabled. |
| 447, 448, 451, 453 / `07c4`, `07c5`, `07c8`, `07ca` | Disciple of Osiris Stone, Bronze, Silver and Gold Tier sale prerequisites | Named reward-tier uses; exact win thresholds and reset/write rules are not established here. |
| 450, 452 / `07c7`, `07c9` | Disciple of Osiris armor and weapon sale prerequisites | Separate reward eligibility inputs, not generic purchase completion. |
| 459–463 / `087d`, `087e`, `087f`, `0881`, `0882` | Boon/Favor/Mercy sale prerequisites | These occurrences negate their flags; receipt/reset semantics need producer evidence. |

State numbers above are the installed bytes, not newly invented enum names.
The existing Echo live check establishes state-3 discovery behavior for that
card. It does not prove that setting every state-3 operand admits every mission.

The keyed `80a5f219` table also has better context: 39 of its 144 expressions
use one of 20 installed vendor hashes (47 distinct keys overall). Examples
include Xûr `a6ada445`, Xander `5b06d63a`, Banshee `2207b0a3`, Amanda
`1b6696cd`, Zavala `001e6126`, Cayde `b307cec2`, Ikora `5ded1eaf` and Eris
`0a6717f7`. This is an exact identity association, not proof that each keyed
expression controls vendor admission. None of the 144 bytecodes exactly
matches the decoded Director group-state bytecodes.

## Native consumer checks

All addresses refer to pristine PS3 1.24 EBOOT SHA-256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.
Ghidra was opened read-only; save-helper normalization was analysis-only.

- The evaluator starts at `00c5cbcc`, eight bytes before the historically named
  continuation `00c5cbd4`. It uses a 64-entry stack, distinct flag/scalar lookup
  paths, and full-width constants. `00c5cfd0` is the expression wrapper. Keep
  opcodes 6 and 9 distinct despite the currently equivalent inequality decompile.
- `007d75b8`, call at `007d7838`, walks a selected vendor event's actions with
  stride 12 and evaluates the expression at action `+0`. Empty expressions
  bypass evaluation; accepted choices are appended to the UI list. This is
  a separate condition layer from the event itself. Only four of the 464
  installed action expressions are nonempty, but those include real gates.
- Eris event 1/action 0 requires flag `13c4`, scalar `02be == -1`, scalar
  `02cb == -1`, and `NOT flag 12c6`. The other nonempty action expressions
  belong to Guardian Outfitter, House of Judgment and Queen's Wrath.
- `00474900` and `00474b10` evaluate prerequisite lists and consult companion
  failure-display data. A predicate read is therefore presentation/eligibility
  evidence; it is not itself a persistent-state mutation.
- The historically named `GetActivityNodeChildGroupTable` (`002a33e8`)
  returns `80a5f219 + 4`. Iterator `0046a704` adds `28`, selecting file `+2c`,
  **not** the 144-expression array at file `+1c`. The global `+2c` array is
  empty in this build. The previously identified child-list loop therefore
  does not establish the use of all 144 keyed expressions. Other consumers
  of that table still need tracing.

## Unresolved vendor action operand: do not infer a setter

Older extraction calls action `+0a` (`808019c1`, stride 12) `completionFlag`.
The field's numeric namespace has not been established by this pass. The new
export retains `unknown_08`, `unknown_09`, and `unknown_0a`, and excludes the
last field from unlock coverage or write edges.

Two counterexamples make a direct runtime-flag join suspect:

- Banshee event 9/action 0, associated with the Sleeper Simulant sale, has
  `+0a = 1991`. Treating that as runtime `07c7` selects character slot 450,
  which is read by Trials armor eligibility predicates.
- Cayde event 36/action 0 has `+0a = 2507`. Its event expression tests the
  Draw from the Void scalar `03ff == 200`, scalar `0401 == 0`, and absence
  of flag `1779`. Directly joining 2507 to runtime `09cb` instead selects
  character slot 617, the previously researched Warmind Sparrow history gate.

These surprising links do not by themselves prove the field is wrong or reveal
its true namespace. The 141 character slots that would result from this join
are deliberately **not counted** as additional understood uses. Recover the
action-effect consumer or obtain independent retail before/after evidence
before assigning write semantics.

This also identifies a production assumption requiring follow-up:
`v2/internal/db/quest_vendor_actions.go` resolves `binding.CompletionFlag` as
a runtime flag and writes it. The older Sleeper evidence shows our server
performed that write and the UI accepted the reward; it does not independently
prove the retail write. No server behavior was changed during this research.

## Next useful research

1. Resolve the action `+0a` namespace and its effect application path before
   expanding generic vendor completion writes.
2. Trace the published global keys into their final listeners/HUD presentation,
   and investigate the separate 25-record array at file `+24`. The follow-up
   below recovers the actual keyed-expression collector.
3. Follow flag producers for the newly named reward-tier and purchase-blocking
   inputs, preserving account/character scope and reset behavior.
4. Extend the inventory to other expression-bearing components and compare
   predicates with independently observed retail state changes. Consumer
   coverage alone should never become blanket unlock policy.

## Expression results: what the caller does with them

The follow-up traced result consumers, not just operand occurrences. Native
excerpts and worked cases are in `result-consumers.txt` and
`result-cases.json` in the same evidence directory.

| Family | Proven result use | What that does not establish |
| --- | --- | --- |
| Director group states (`80801791`) | `00c367b4` walks states **backwards**, returning the last matching row's state byte; an empty expression matches. Default is 0. `002b8840` stores the state, tracks changes, and only considers member activities when state >2. | A state-4 completion indicator is not itself a loot grant or a server lockout. Other admission checks follow. |
| Vendor event expressions | `00c5f1b8` scans forward from the supplied event index and returns the first empty/true event, or -1. | Selecting a dialog event does not apply its action or prove the resulting inventory mutation. |
| Vendor action expressions | `007d75b8` includes a dialog response only when its action expression is empty/true. | Event availability does not imply that every response is available. |
| Sale prerequisites | The `00474900`/`00474b10` paths evaluate failure and prerequisite presentation. `00c5c780` scans a companion conditional resource and returns the first passing row's result value. | Not every false expression means a quest or weekly reward is locked; some choose a failure-display result. |
| Global keyed expressions (`80a5f219 +1c`) | `0046b7b0` appends the hash from each empty/true row, up to100 entries, then sorts the list. `0038a480` rebuilds it after merged-state changes and dispatches it to registered listeners through `00290564`. | These are matching-key publications, not direct writes to those keys, unlock flags or inventory. The final listener-to-HUD-marker binding remains unresolved. |

The global collector is now a confirmed consumer of the actual144-row array:
the accessor returns file+4 and the collector reads returned+18, i.e. file+1c.
This is distinct from the child-list iterator discussed above. Duplicate keys
are possible: several independent quest/vendor conditions can publish the same
destination/vendor-related key. The collector sorts but does not explicitly
deduplicate them in the recovered loop.

### Quest offers and turn-ins

These cases distinguish offer/notification eligibility from accepting an action:

- Global expression29: **The Sleeper Stirs scalar793 ==0 AND flag5080**.
  If true it publishes key `2f2facd4`. Banshee event35 independently tests those
  same two conditions plus **NOT flag5978**. This strongly associates the
  global result with the available Sleeper quest/attention condition. The
  specific marker icon is not yet proven; the dialog event condition is.
- Banshee event9: **The Sleeper Stirs scalar793 ==200 AND scalar795 ==0
  AND NOT flag5978**. This is a later-stage turn-in/reward dialog, distinct
  from the stage0 offer. Existing native tuple/owned-item evidence identifies
  the final reward action. No day/week counter occurs in either predicate;
  flag5080's producer may itself be time-dependent.
- Global expressions118–123 publish the same `2f2facd4` key for the three
  class variants of **Back in the Saddle**. Each pair distinguishes the first
  stage0 chain from its successor: one requires successor progress=-1 and
  predecessor progress=0; the other tests successor progress=0 with additional
  prerequisites. Their scalar hashes resolve to separate installed quest
  definitions, despite identical display names. This is quest handoff/offer
  logic, not evidence of a weekly loot cap.
- Expression116, previously used in the Mars discussion, tests flag435,
  flag185 and **House of Wolves scalar890 ==0** (encoded as NOT scalar and
  scalar!=-1), publishing key `163ab17a`. Thus this expression's entire purpose
  cannot be reduced to “unlock Mars.” Slot70 also has independent Director book
  visibility uses; identical inputs can feed different outputs.

Stage meanings above are cross-checked against the existing installed quest
chain/state joins. A negative flag alone is not called a permanent completion,
daily receipt or weekly receipt without producer/reset evidence.

### Completion indicators and possible periodic reward state

The exact installed comparisons supply useful candidates, but not recovered
server reward enforcement:

- **Vanguard Nightfall:** state3 when `NOT flag3782`; state4 when flag3782.
  Flag3782 maps to character slot870/public `3bff9c50`. Later negative access
  predicates can still select state0. This is a completed/not-completed display
  split for that Nightfall group; the reset/write policy is not in this loop.
- **Weekly Nightfall Strike:** state4 reads flag1968, character slot427.
  **Weekly Heroic Strike:** state4 reads `1965 OR1966 OR1967`, character slots
  424–426. These are legacy group definitions; presence in installed packages
  does not prove that every old playlist is currently selected or reward-active.
- Group `0c28cfe1` selects among41 story activities. Its state3 expression is
  **account scalar29 <1** and state4 is **scalar29 ==1**. Scalar29 maps to
  account-values slot17/public `c592eedc`. This is a shared, account-scoped
  one-completion threshold, a strong periodic-story-reward candidate. Its
  clock/reset producer and exact playlist presentation remain unresolved.
- **Crota's End:** state4 is **normal-completed232 OR hard-completed234**;
  state3 uses discovery1763 and a later missing-offer429 veto selects state0.
  This single aggregate Boolean cannot represent separate Abyss/Bridge/Council/
  Crota/chest reward credits. Do not use it as an encounter lockout policy.

For example, a completed Crota flag plus missing required offer still produces
state0, because the later access rule wins. Evaluating the list as “first match”
would instead select its initial empty state2 and ignore every later rule.

Bungie's [legacy-console documentation](https://help.bungie.net/hc/en-us/articles/360049497531-Destiny-1-on-Legacy-Consoles)
separately confirms that Daily Heroic, Weekly Heroic and Nightfall activities
belong to the legacy-console feature set. It does not identify these internal
fields. The periodic associations above remain qualified static inferences;
no original reward reset service or encounter entitlement table was recovered.

### RE coverage correction

Ghidra's existing reference index omitted calls in blocks it had marked
unreachable after misclassified PPC save helpers. An aligned direct-branch scan
of pristine executable sections found55 calls to `00c5cfd0`,20 to `00c5cfa4`
and8 to the evaluator, versus16/8/2 previously indexed calls. Following those
additional calls recovered the state selector, global collector and event
selector above. These counts are direct calls, not a guarantee of complete
indirect-call coverage. Use bounded save-helper-normalized decompiles and check
the actual branch instructions before treating an empty xref list as absence.
