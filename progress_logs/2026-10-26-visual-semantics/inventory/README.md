# Visual semantics declaration inventory

This inventory is a coverage baseline, not a gameplay acceptance claim. The
source baseline includes tracked files and nonignored untracked source in the
main workspace. Existing unfinished work is preserved. Test declarations are
separate from production declarations.

The historical [review 249 findings and remaining native consumers](../infrastructure/next-consumer-priorities-249.md)
separate source interpretation from scoped native results. Exact source-tail
closure and root input hashes are linked there; older checkpoint counts below
remain historical.

Bulk output lives at `a3950x:/mnt/nas/srv/tmp/d1-visual-semantics-20261026/inventory/`.
The corresponding NAS path on epyc2 is `/mnt/srv/tmp/d1-visual-semantics-20261026/`.

`tools/source-symbol-inventory/main.go` uses the Go parser to enumerate every
supplied Go file, every type declaration and alias, every constant (including
local constants and inherited `iota` expressions), and every field of every
struct, including anonymous structs, grouped names and embedded fields. All
build-tag variants are parsed. `go/types` attempts exact constant evaluation;
unresolved values retain their expressions and have explicit diagnostics.

The JSONL files are `go-symbols.jsonl` and `go-test-symbols.jsonl`. Each row has:

- `id`: deterministic SHA256 prefix of language, file, kind, owner, name and
  source position. IDs are stable for this pinned baseline, not after source
  lines move.
- `kind`: `struct_field`, `constant`, `type_alias`, or `type_definition`.
- `location`: file, line, column and ending line; `package`, `owner`, `name`.
- `type`, `expression`, evaluated `value`/`value_kind`/`evaluation` where present.
- `tag`, `comment`, `embedded`, `alias`, `test`, and initial `status=unreviewed`.

The file coverage report retains file SHA256, size, parse errors, test status and
declaration count, including files containing zero declarations. The source
manifest records every transferred file. The Go type is not a wire-width claim;
wire widths, units and serializers require a separate consumer review.

Workers should reference source IDs from this roster, retaining aliases and all
locations. A semantic assessment adds the claimed meaning, producer/consumer,
serializer/width/units, lane, scenario and manipulated control, expected visible
criterion, negative control, prior evidence, required current-run evidence,
result, screenshot plus wire/state evidence paths, revision/fixture and limits.
Every untested field stays untested. Equality of names, values or serializers
alone does not prove shared gameplay meaning.

A scoped visible witness qualifies the named field or enum meaning in that
consumer. Business-policy caveats remain separate limitations: finishing a
field does not require every transaction, eligibility branch, precedence
combination or atomicity test. Only distinct named visible effects add trial
obligations. Source associations still need an actual reader/writer path before
reusing an existing witness.

All named constants are retained. The user explicitly confirmed on October26
that the verification scope is **fields and enums**, with content IDs inventoried
separately. Representative assets may qualify a selector; each asset is not an
additional required experiment. No keyword shortlist defines the source universe. Operational,
authentication, tooling and test-only declarations may be excluded from visual
acceptance only with an explicit reason and retained file/declaration coverage.

Supplementary script/schema inventories must likewise retain every scoped file
and parsing failure. JSON object keys are schema/content names, not independent
proof of a field's semantics. Numeric content row keys need separate treatment
from semantic property names. Dynamic JavaScript properties require an explicit
unresolved entry rather than silently disappearing from coverage.

## Master queue and result reviews

Regenerate the compact indexes with `python3 tools/merge_visual_semantics_inventory.py`.
`master-input-manifest.json` hashes the exact domain inventories and receiving
reviews consumed. `master-declarations.jsonl` retains every production Go ID,
classification, effective owner review, earlier reviews and linked semantic
cases. `master-cases.jsonl` separates direct source references from reviewed
alias associations and qualified subcases. `master-handoffs.jsonl` distinguishes
actual receiving review, forwarding history and unresolved ownership cycles.
`master-scope-resolved-case-labels.jsonl` retains obsolete pending labels whose
source review excludes an independent live case; it does not fabricate a case
or discard the original source review. Exact cross-owner case IDs resolve only
when unambiguous. A stale label can also join an existing concrete case when
its exact frozen source ID has only one current case association. Multiple
consumer candidates and unmatched sources remain unresolved; the original
label and every case's status and route limits are retained. Consumer-group
relationships link existing members without
creating another group-level experiment or changing native result status.

The exact142 pure public HTTP/API output-property occurrences in
`external-display-source-boundary.jsonl` remain available for external-display
and native-alias source review. Their case IDs, kinds, owner scope, locations
and frozen file hashes must match before they leave the RPCS3 trial candidates.
This boundary does not apply to generic `groups.external` Go objects, API
mutation inputs or authoritative gameplay policies.

Type/container declarations, external API values, source identities, unknown
meanings, offline controls and reviewed transport bookkeeping do not become
additional live scalar cases. A live candidate count remains provisional until
its semantic claim and native consumer are established. Multiple source
occurrences and content identities are separate coverage dimensions.

Root appends source decisions to `root-scope-adjudications.jsonl`, ownership
routes to `root-handoff-routes.jsonl`, and accepted evidence reviews to
`root-result-reviews.jsonl`. A result review uses `review_id`, `reviewer: root`,
`lane`, canonical `case_ids` (`lane::inventory-id`), `status`, `evidence`,
`acceptance_scope`, `remaining_witnesses` and `not_claimed`. Optional
`covered_source_ids` specifies only the source subsets actually supported.
`runtime-semantic-cases.json` in a lane can introduce a narrower, explicit
result subcase without promoting its parent inventory rows. Historical
inventories are not rewritten to manufacture acceptance.

Resolve the canonical case from `master-cases.jsonl` and its exact
`inventory_location` before recording a result. A source declaration ID is not
necessarily a case ID: a supplemental definition may already own that field.
An explicit append-only `case_target_corrections` mapping can correct an absent
mistargeted ID through a later superseding root review. It must retain source
IDs, accepted status and scope, target an existing case, and preserve the
original address in history; it cannot merge two existing live cases.

Supported result statuses are `verified-causal`, `verified-observational`,
`existing-qualified-visual-evidence`, `misnamed`, `inconclusive` and `not-run`.
An explicit positive result needs attached evidence. Source names, source
aliases, native login/preflight and prior mission completion supply no automatic
positive result. Each accepted subcase retains scene, input, bit/slot/value and
remaining-consumer limits. `direct_result_reviews` is a scoped receipt link,
not acceptance of an entire AST field in every context.

Source-owner case associations are retained in `source_review_aliases`.
Unresolved owner labels appear in `master-unresolved-case-links.jsonl`; an
experiment/contract name absent from the inventory is preserved rather than
turned into an invented case. Python diagnostic source IDs and catalog enum
IDs have explicit supplement namespaces, separate from the Go census.

## Supplement scope and remaining review

The initial script/schema census covers 1,158 files and 335,787 syntax/key rows,
with production/test outputs separated. Acorn covers 66 live JS/ESM files,
40,132 syntax occurrences and 10,391 file/binding candidates, with zero parse
errors. Its 66-file manifest includes two ESM files omitted by the first lexical
scope. Repeated bindings, comparison thresholds and computed properties still
require semantic review; these raw counts are not live test cases.

The NAS `inventory/json-expanded/` sidecars preserve every observed JSON scalar
domain and each exact numeric/hex content-key occurrence. They cover 750 JSON
files, 31,410 property patterns and 216,024 content-key occurrences, with tests
explicitly tagged. Full domains remove the first census's 64-value display cap;
897 patterns exceed that cap. `json-expanded-summary.json` records counts,
hashes and the source scope. Content-key occurrences stay separate from named
semantic field/enum claims. Broad script/schema semantic review remains open
even when every Go declaration has a source disposition.

The current [supplement review summary](supplement-review-summary.json) and
[file coverage](supplement-review-file-coverage.json) make that backlog explicit.
The full queue stays at NAS
`infrastructure/supplement-review-007/supplement-review-queue.jsonl`; the
[input manifest](supplement-review-input-manifest.json) records its exact sources.
It includes 410 production JSON files, 66 JS/ESM files and 344 Python tools.
The Python groups include local variables and library references and require
whole-file scope review; they are not a count of gameplay fields. Matching an
existing pending script alias or an exact case/source ID does not certify the
group's other occurrences. Source-only proposals for typed reader associations
and tool roles are retained in
[supplement-scope-proposals.jsonl](supplement-scope-proposals.jsonl), separately
from visual results.

## 2026-11-01 checkpoint 377

The [checkpoint377 refresh](../infrastructure/checkpoint377-root-refresh001.json)
retains all 3,235 cases: 253 causal, 373 observational, 20 inconclusive and 2,589
not run. Those broad counts include source-only and unknown records; the
checkpoint377 eligible pending queue had 266 cases. Planning families are not a
count of independent experiments. Bounty Hunter's slot-5 XP gate and the held
definition-117 association are the only new visual status changes in this
refresh. Neutral Director operand names and reviewed transport/import roles
remain source-only. Earlier checkpoint prose is historical; exact current
case status and accepted limits are in `master-cases.jsonl` and the root ledgers.

## 2026-11-01 checkpoint 383

The [checkpoint383 refresh](../infrastructure/checkpoint383-root-refresh001.json)
retains 3,235 cases: 254 causal, 378 observational, 20 inconclusive and 2,583
not run. The eligible pending queue is256 cases; these are not256 independent
experiments. Reviews380–383 add the four bounded bounty-completion observations
(Target, bound EventKind, automatic succession and vendor turn-in). The earlier
Emblem and cold Tower slot results remain scoped. All61 merge inputs were
verified after regeneration, and earlier native-consumer checkpoint overlays
are retained. Use the normal four-builder pipeline recorded in this refresh;
rebuilding the separate frozen native-export census is not a refresh step.

### November 1 continuation, root checkpoint396

The refreshed index retains8,599 declarations and3,235 cases:258 causal,387
observational,20 inconclusive and2,570 not run. The eligible pending subset is
240; the larger not-run count also retains source-only and unknown records.
All61 manifest inputs were verified. Seven observational and two causal changes
since387 are enumerated in
[refresh396](../infrastructure/checkpoint396-root-refresh001.json).
Earlier checkpoint overlays remain preserved; no sibling or alias gains a
visual grade from these acceptances.

Checkpoint397 adds one canonical-case link to an already accepted Generation
trial and classifies twelve internal policy spellings without native promotion.
Checkpoint397 totals were 259 causal, 387 observational, 20 inconclusive and 2,569 not
run; 227 cases remain eligible and pending. Case counts are not independent
experiment counts. See [refresh397](../infrastructure/checkpoint397-root-refresh001.json).

The [checkpoint400 refresh](../infrastructure/checkpoint400-root-refresh001.json)
retains all3,235 cases:260 causal,389 observational,20 inconclusive and2,566 not
run. The eligible pending subset is224; these are case records, not a count of
independent experiments. Amanda account-history availability adds one visible
causal result. Actor command-cursor control and squad-generation feedback add
two bounded native observations, without claiming new rendered effects. All61
input hashes and current-obligation metadata hashes were verified; historical
checkpoint overlays are retained. ReferenceHash and Unknown518 naming changes
preserve representation and do not add native grades.

The prior [checkpoint401 refresh](../infrastructure/checkpoint401-root-refresh001.json)
retains all 3,235 case IDs: 260 causal, 390 observational, 20 inconclusive and
2,565 not run. The eligible pending subset is 205. The shield maximum adds a
bounded visible observation; 14 catalog/receipt/hint fields and four explicitly
unknown native meanings move out of the named visual-control queue without any
passing native grade. Unknown means unresolved, not harmless. All 61 inputs and
current-obligation metadata hashes were checked, with historical overlays held.

The prior [checkpoint406 refresh](../infrastructure/checkpoint406-root-refresh001.json)
retains the same 3,235 cases: 262 causal, 407 observational, 20 inconclusive and
2,546 not run. The eligible pending subset is 184. Four new scoped results and
two internal-adapter scope decisions preceded the reuse of 15 exact named
equipment-slot assignments from already accepted native Equip/UI witnesses.
Those 15 associations are not 15 new experiments. The scalar result addresses
its existing explicit case; the corrected source-ID mistarget is preserved in
root404/405 history. All 61 input hashes were verified.

The prior [checkpoint411 refresh](../infrastructure/checkpoint411-root-refresh001.json)
retains all 3,235 cases: 263 causal, 416 observational, 20 inconclusive and
2,536 not run. The eligible pending subset is 173. Ten existing cases gained
scoped results: nine reuse retained observations and one comes from the paired
lifetime Boolean trial. The unsupported patrol-completed policy token retains
native N and a source-only classification. Constant Ready and DefinitionHash
remain unresolved. All 61 input pins and prior checkpoint overlays are held.

The prior [checkpoint414 refresh](../infrastructure/checkpoint414-root-refresh001.json)
retains 3,235 cases: 264 causal, 418 observational, 20 inconclusive and 2,533 not
run, with 168 eligible pending. Three existing cases gained bounded results;
two environment fields were scoped as reporting context and opaque typed
container with native N held. Neither decision proves unknown values inert.

The prior [checkpoint415 refresh](../infrastructure/checkpoint415-root-refresh001.json)
retains 3,235 cases: 265 causal, 418 observational, 19 inconclusive and 2,533 not
run. Its 167 eligible pending rows include 16 historical or unlabelled rows
linked to accepted current roles; they are not 167 independent new trials.
Their original statuses and context-specific limits remain visible. Current
obligation metadata is loaded from explicit live rows, excluding archived prior
assessments while still rejecting duplicate current records.

The prior [checkpoint418 refresh](../infrastructure/checkpoint418-root-refresh001.json)
retains 3,235 cases: 265 causal, 426 observational, 19 inconclusive and 2,525 not
run. The 155 eligible pending rows include 19 historical or unlabelled rows
linked to accepted current roles. Eight exact cases gained scoped observations:
three class tooltip associations, four existing vault selector associations, and
the earned-weapon equip quest transition. Compatibility bucket aliases and the
Attack selector declaration received source-only classifications, without visual
grades. Three old environment attempts retain their original inconclusive results
and link separately to the narrower current field contracts.

The prior [checkpoint421 refresh](../infrastructure/checkpoint421-root-refresh002.json)
retains 3,235 cases: 267 causal, 428 observational, 19 inconclusive and 2,521 not
run. Its 148 eligible pending rows include the same 19 historical/unlabelled
links. Two waypoint glyphs gained isolated, restored comparisons; stored vendor
turn-in and unrestricted item-class labels reuse exact previously reviewed
endpoints. Three whole eligibility-predicate carriers are source-only contracts;
their named child predicates and visible availability outcomes remain independent.

The prior [checkpoint422 refresh](../infrastructure/checkpoint422-root-refresh001.json)
retains 3,235 cases: 268 causal, 428 observational, 19 inconclusive and 2,520 not
run, with 147 eligible pending rows including 19 historical/unlabelled links.
The exact Channel2ImmediateRevision comparison now shows native interpolation
bypass and faster visible door closure, with normal-speed restoration. Separate
recordings, required fresh target revisions and sampled timing bounds remain
explicit; no adjacent channel or collision meaning is inferred.

The prior [checkpoint423 refresh](../infrastructure/checkpoint423-root-refresh001.json)
retains 3,235 cases: 268 causal, 429 observational, 19 inconclusive and 2,519 not
run, with 146 eligible pending rows including 19 historical/unlabelled links.
The ordinary bounty claim crossing level39 to40 qualifies the fixed character-level
quest condition role. A separate isolated fractional-float P3 comparison left the
card label unchanged; its audited World meaning remains pending, with no new case
or visual grade inferred from that negative recipient result.

The prior [checkpoint424 refresh](../infrastructure/checkpoint424-root-refresh001.json)
retains 3,235 cases: 268 causal, 430 observational, 19 inconclusive and 2,518 not
run, with 145 eligible pending rows including 19 historical/unlabelled links.
The ordinary Master Ives introduction credits the exact vendor-visited objective
and displays its completed checkbox. The fixed event label and binding receive
a scoped observation; other vendor actions and quest completion remain separate.

The prior [checkpoint425 refresh](../infrastructure/checkpoint425-root-refresh001.json)
retains 3,235 cases: 269 causal, 430 observational, 18 inconclusive and 2,518 not
run, with 144 eligible pending rows. The sensitive squad assignment contrast
resolves the earlier inconclusive field result; its original failed attempt
remains preserved. Source-only metadata links reuse narrowly accepted actor and
sequence roles without transferring their grades to generic parent entries.

The prior [checkpoint426 refresh](../infrastructure/checkpoint426-root-refresh001.json)
retains 3,235 cases: 269 causal, 431 observational, 18 inconclusive and 2,517 not
run, with 143 eligible pending rows. Ordinary bounty XP caused the configured
Path of the Striker acquisition, qualifying the fixed true ConditionTriggered
role. Availability thresholds and the false branch remain outside that result.

The prior [checkpoint427 refresh](../infrastructure/checkpoint427-root-refresh001.json)
retains 3,235 cases: 269 causal, 434 observational, 18 inconclusive and 2,514 not
run, with 140 eligible pending rows. The original Shiplink database supplies the
exact activity kind/hash missing from three historical fixed-input role checks.
This reuses the accepted pickup endpoint without a new trial or selector intervention.

The prior [checkpoint428 refresh](../infrastructure/checkpoint428-root-refresh001.json)
retains 3,235 cases: 269 causal, 435 observational, 18 inconclusive and 2,513 not
run, with 139 eligible pending rows. Fixed physical Kind35893 now has a bounded
content-descriptor/allocation observation through the retained Shiplink proof.
Quantity, failure results, variant differences and exact mesh ownership are separate.

The prior [checkpoint429 refresh](../infrastructure/checkpoint429-root-refresh001.json)
retains 3,235 cases: 269 causal, 439 observational, 18 inconclusive and 2,509 not
run. Four fixed quest-binding roles now join independently checked source inputs
to their retained gameplay endpoints: Threshold, PriorStepHash, VendorIndex and
VendorBindings. They were source-binding cases outside the eligible pending
family count, which remains 139. Other thresholds, reward substitutions and
vendor tuples are not verified by these observations.

The subsequent [source310 refresh](../infrastructure/checkpoint429-source310-refresh002.json)
preserves every visual status and narrows one pending case to a supporting
protocol-completion role, leaving 138 eligible pending rows. The ordinary
physical pickup caller registers a transient ticket callback without a follow-on
entity callback. No result1 error display, retry behavior, or physical removal
effect is inferred; optional tracking and complete incoming dispatch remain
qualified gaps.

The latest [checkpoint430 refresh](../infrastructure/checkpoint430-root-refresh001.json)
retains 3,235 cases: 270 causal, 439 observational, 18 inconclusive and 2,508 not
run, with 137 eligible pending rows. A controlled AIObjective reference change
and restoration redirected the same Lair cohort between authored regions, with
native goal-set changes and visible foreground departure/return. Large position
jumps support relocation, not a claim of continuous walking or a specific
pathfinding mechanism. Other squad fields and policies remain separate.

### Review431 — Normal cinematic result and quest binding

[Result079](../equipment/activity-completed028/result079.json) adds three bounded
observations: ActivityKind, ActivityHash and the activity-completed binding.
Actual unskipped192 retirement generated the typed result and39137→39138
Exclusion Zone publication. The completed190 launch was explicitly prepared
from an earned snapshot; this is not a new190 gameplay pass or reward grant.
Root independently reproduced the full native decode and viewed the originals.

[Refresh431](../infrastructure/checkpoint431-root-refresh001.json) preserves all
3235 cases/8599 declarations and changes only those three statuses. Totals are
270 causal,442 observational,18 inconclusive and2505 not-run;134 eligible
pending rows remain. These totals include separate content/nonvisual/supporting
scope and are not a count of remaining gameplay experiments. All61 input hashes
and three remaining-consumer loader checks passed.

### Reviews432–433 — Authored actor input and visible bar strip

[Taniks054](../environment/taniks-expression039/result054.json) qualifies the held
ActorArgumentCommand.Name input observationally and Values[0] causally for one
authored recipient:0→0.5→0 adds/removes a half-length white upper strip on the
named Taniks bar. This does not name the value shield or health and does not
promote F40/route aliases or other float components. Exact vector restoration,
qualified live UI values and original A/B/A2 images are retained.

[Refresh433](../infrastructure/checkpoint433-root-refresh001.json) changes only
those two cases, preserving the census and61 input hashes:271 causal,
443 observational,18 inconclusive,2503 not-run;132 eligible pending rows.

### Review434 and source055–056

[Quantity410](../identity/physical-quantity314/result410.json) adds one bounded
observation: an actual allocation with Quantity1 is consumed by one ordinary
pickup and the quest visibly advances4→5/100. The persisted server binding
supplies credit; client arithmetic or physical-object multiplicity is unproven.
Root independently reproduced all47 native resource bodies/request/completion.

[Player reset055](../environment/player-reset055/proposal055.json) establishes
separate schema-buffer initialization before optional sparse payload decoding.
The former avatar/load contrast was unsupported; both historical not-run results
remain. [Initializer056](../environment/performance-initializer056/proposal056.json)
links three configuration members to the exact shared PerformanceCommand writer,
with cold-reset lifecycle caveats and no inherited grade.

[Refresh434](../infrastructure/checkpoint434-source055-056-refresh001.json) retains
all3235 cases/8599 declarations, with271 causal,444 observational,18 inconclusive
and2502 not-run.129 eligible pending rows remain. Only Quantity's status changed;
five exact source classifications and initial74's metadata association do not
claim new visual verification. All61 input hashes passed.

### Review435 and source057–058

[Health1309](../presentation/P12-maximum-health-full-result1309.json) verifies
the selected maximum-health denominator observationally: matched quiet frames
show a shorter red segment when the diagnostic maximum changes8500→17000.
The immediate source equation preserves current8500; ordinary recovery during
the B frame is measured, so continuous held current and exact pixel ratios are
not claimed. Original values were restored and the trial closed.

[State057](../environment/performance-state057/adjudication057.json) identifies
a requested status predicate gating command acknowledgement, rather than a
state setter. [Clock058](../environment/clock-anchor058/proposal058.json) traces
the successful join anchor and subsequent valid sensor sequence to the same
synchronized clock. These source roles retain not-run status; neither proves
an independent visible setting.

[Refresh435](../infrastructure/checkpoint435-source057-058-refresh001.json)
preserves3235 cases/8599 declarations:271 causal,445 observational,18 inconclusive,
2501 not-run;126 eligible pending rows. Only health471 gains a visual result.
All61 input hashes and20 historical overlays are preserved. The pending count
excludes separately inventoried content and supporting fields; it is not a
count of required emulator runs.

### Review436 and source059/061

[CombatBindings107](../equipment/combat-acquisition031/result107.json) adds an
observational policy result: one actual personal Thrall kill acquires Against
the Hive and shows its first Talk to the Speaker step. Root reproduced153
complete native bodies and viewed the before/kill/after originals. The prepared
access fixture, ordinaryXP15 and failed final assist-restoration guard are
explicit; native exit cleared the assist. No completion/reward claim is made.

[Incident059](../environment/activity-phase-incident059/proposal059.json)
establishes native activity/phase context copies and matching criteria.
[Passenger generation061](../actors/passenger-generation061/proposal061.json)
establishes an equality-based cohort rearm token, distinct from allocation
identity. Their source-only classifications preserve not-run history.

[Refresh436](../infrastructure/checkpoint436-source059-061-refresh001.json)
preserves the census,61 input hashes and20 overlays:271 causal,446 observational,
18 inconclusive,2500 not-run;123 eligible pending rows. Native placement064 is
strong spatial evidence but remains visually open because the recorded models
were occluded. Current action hints now distinguish accepted results from old
attempts; no historical result was deleted or promoted by that reconciliation.

[Source425](../identity/presentation-policy-status-source425.json) subsequently
clarifies that startup `pending`, `issued` and `retired` are durable JavaScript
publication states, not native codec values. Issued does not acknowledge playback;
retired here means cancellation before issue. Ownership and the broader timing
policies remain separate pending behavior.
[Refresh436b](../infrastructure/checkpoint436b-startup425-refresh001.json) changes
only those three classifications, leaving all result counts unchanged and120
eligible pending rows. The61 input hashes and three loader checks passed.

[Review437](../presentation/P39-audio-occurrence-addendum1403.json) accepts a scoped
observational Source225 result: the ordinary nonnull Source104 transform reaches
the queued positional sound record, and the expected media is identified in the
same original recording. Root independently reproduced the raw audio correlation.
This does not establish an isolated pan, gain or perceived-position effect.
[Refresh437](../infrastructure/checkpoint437-source225-audio-refresh001.json)
changes only that result:271 causal,447 observational,18 inconclusive,2499
not-run;119 eligible pending rows. All61 input hashes,20 historical overlays and
three loader checks are preserved.

[Reviews438/439](../actors/filter-program062/result063.json) qualify the ordered
filter program, Volume operation and valid-versus-unresolved Volume reference
against readable Shielded. Order and operation have complete A/B/A2; Volume has
a completed A/B and explicit later inactivity/refused-restoration limits.
[Refresh439](../infrastructure/checkpoint439-filter062-refresh001.json) changes
only those three fields:274 causal,447 observational,18 inconclusive,2496 not-run;
116 eligible pending rows. All61 hashes,20 overlays and three loader checks pass.

[Review440](../actors/squad-placement-view006/result134.json) qualifies SpawnSeed
and PlacementSource observationally: three controlled allocations have distinct
first sampled native positions and subsequently visible, attributed members.
The images show later AI movement, not creation-instant or fixed-camera effects.
[Review441](../infrastructure/boolean-player-interaction036/result083.json)
qualifies the cold typed Boolean through native options and a sensitive personal
body-recreation recipient. The initial checkpoint ordinal also differs between
its two legs; this is an observational result, not a Boolean-only causal claim.

[Refresh441](../infrastructure/checkpoint441-placement-boolean-refresh001.json)
changes only those three fields: 274 causal, 450 observational, 18 inconclusive,
2493 not-run; 113 eligible pending rows. The frozen census, 61 input hashes,
20 historical overlays and three loader checks remain intact.

[Scope correction441b](../infrastructure/checkpoint441b-route065-scope-refresh001.json)
keeps the renamed `ActorRouteState.ParameterIndex` in the active visual list.
Its earlier `source-binding` classification described a naming proof, but this
is a direct transform input whose visible behavior remains pending. Statuses
are unchanged; the eligible pending count is114.

[Scope correction441c](../infrastructure/checkpoint441c-cinematic089-scope-refresh001.json)
removes the stale numeric CinematicIdle-mode trial: accepted048 already changed
that name to a private initial-revision convention. Its historical not-run row
is preserved. The eligible pending count returns to113. The retained089 startup
records reproduce exactly, but do not independently establish native lifetime
phase0/1 meanings; those two names remain unverified.

[Review442](../environment/reference-role091/proposal091.json) accepts the
initial S01 ReferenceIndex and ReferenceHash roles observationally. Complete
native-produced Requested/Current references match the source-qualified
operands in five retained loading contexts. All observed hashes are empty;
optional overrides, Ordinal/Index distinctions and no-spawn limits remain.
[Refresh442](../infrastructure/checkpoint442-reference091-refresh001.json)
changes only those two statuses:274 causal,452 observational,18 inconclusive,
2491 not-run;111 eligible pending rows. All61 inputs,20 overlays and three
loader checks pass.


### 2026-11-02 — reviewed results443–447

Accepted the true/false story XP policy contrast (same15-XP Thrall kill, visible39→40 versus held39), exact initial-squad AI-objective forwarding, native-produced reference-hash and transition-state roles, and the retained Moon timed pre-defense deploy display. These scopes do not imply isolated effects for feedback fields, a new cold initializer run, or defense/success/failure outcomes. The stream Sequence obligation is now source-qualified clock synchronization with its not-run status retained.

Aggregate:275 causal,456 observational,18 inconclusive,2486 not-run;105 eligible pending rows. Frozen3235cases/8599declarations,61 input hashes,20 historical overlays, three loader checks and diff check hold. See `../infrastructure/checkpoint447-reviewed-role-and-XP-refresh001.json`.

Live work continues: paired Inspect436c reached one playable Tower client before a simultaneous disconnect under investigation; CandidateSet007 has an actual Knight endpoint and is establishing a fresh clear view for its Wizard contrast; F37 Walker154 stopped before treatment because a private travel-hash guard did not match the qualified cold-load reference. Route066 received0/1/0 without movement; native analysis identifies the existing-actor queue skip, and a fresh-allocation contrast is being prepared. None of these partial trials is recorded as a visual pass.


### 2026-11-02 — reviewed results448–450

Qualified the two exact descriptor fields as native-reported launch metadata and Kind0/1 as the normal reference builder’s source-labeled in-public-bubble predicate. The generic Kind name remains because-1/2 and other producer paths are unresolved; Mode remains pending. These are bounded observed metadata roles, not isolated visual-control proofs.

Retained ordinary Moon evidence now qualifies active defense, deadline failure/HUD withdrawal, and postfailure scheduled inactivity. Four original views and nine complete target records were independently checked. No success, earned reward, immediate HUD erasure, initial scheduling delay or next occurrence is inferred.

Aggregate:275 causal,462 observational,18 inconclusive,2480 not-run;99 eligible pending rows. Frozen3235cases/8599declarations,61 input hashes,20 historical overlays, three loader checks and diff check hold. See `progress_logs/2026-10-26-visual-semantics/infrastructure/checkpoint450-descriptor-kind-lifecycle-refresh001.json`.


Latest root refresh454:275 causal,465 observational,19 inconclusive,2476 not-run across3235 frozen cases;89 eligible pending rows. See `../infrastructure/checkpoint454-forwarding-scope-refresh001.json`. Inspect492 is a tested source fix awaiting real rendering; unknown time-field names and generic storage scopes add no native grades. Original a3950x pair remains open pending host recovery.


Refresh456:275 causal,466 observational,20 inconclusive,2474 not-run;75 eligible pending rows. See `../infrastructure/checkpoint456-success-and-scope-refresh001.json`. Source/case scoping never upgrades old results. Warsat success is an earned composite observation; route placement remains inconclusive; paired Inspect495 is preparing on7950.


Refresh457:275 causal,468 observational,20 inconclusive,2472 not-run;55 current eligible pending entries. See `../infrastructure/checkpoint457-squad-and-current-scope-refresh001.json`. Generic/static/historical dispositions preserve original outcomes and explicit native gaps; no claim of complete visual coverage.


Refresh459:275 causal,471 observational,20 inconclusive,2469 not-run;52 current eligible pending entries. See [refresh459](../infrastructure/checkpoint459-feedback-and-startup-refresh001.json). The ordinary scene-owned startup subtitle gains bounded observational support; its separate timing/cancellation/reconnect policy remains pending. All frozen IDs and earlier results remain. Original3950 pair is now closed; a fresh isolated row1 trial is preparing.


Refresh461:275 causal,472 observational,20 inconclusive,2468 not-run;51 eligible pending entries. See [refresh461](../infrastructure/checkpoint461-patrol-scan-refresh001.json). One retained ten-second local patrol scan gains bounded observational support; Inspect460 remains a functional partial result without a field-grade change.


Refresh466:275 causal,475 observational,20 inconclusive,2465 not-run;46 current eligible pending entries. See [refresh466](../infrastructure/checkpoint466-retained-actor-and-scope-refresh001.json). Exact Enabled/Body/key7 roles reuse reviewed native evidence with original limits. Timer88 is a duplicate declaration; the old half-Body write remains failed historical context. Normal566 foreign equipment icons are now functionally verified in047; no Account/Compact/material/Monitor grade follows.


Refresh 467: 275 causal, 477 observational, 20 inconclusive, and 2463 not-run cases; 44 eligible pending entries. See [refresh 467](../infrastructure/checkpoint467-object-authority-refresh001.json). Two object authority fields have bounded native lifetime observations from retained packets and guarded reads. Visibility, collision, and the earlier unsuccessful generation requests remain unresolved; no visual effect is inferred from an allocated entity.


Refresh 471: 275 causal, 480 observational, 20 inconclusive, and 2460 not-run cases; 41 eligible pending entries. See [refresh 471](../infrastructure/checkpoint471-retained-feedback-and-charge-refresh001.json). Exact interaction-revision feedback and the original actor-retention trial gain only their bounded native roles. A new Dread race contact visibly shows 30% charge; stronger counterfactual, gold-pickup, and target claims remain separate.

Refresh 488: 279 causal, 492 observational, 20 inconclusive, and 2444 not-run cases; 23 eligible pending entries. See [refresh 488](../infrastructure/checkpoint488-ownership-retained-refresh001.json). The completed quiet dialogue comparison distinguishes scene retirement from activity-owned publication in its qualified context. Retained Ready, patrol-goal, and collectible evidence supports bounded meanings; Stats11 remains inconclusive with no currently exposed compatible widget. Frozen case and declaration counts are unchanged.
