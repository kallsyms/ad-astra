# Offline Guardian differential audit — September 27, 2026

All emulators, controllers, assists and runtime servers remain stopped. This
stage replaces expensive live retries with captured **client input** through
the real Director and selected-account handlers. No reference server authority
is imported into mission state. No commit or push was made.

The audit is opt-in (`offlineaudit` build tag), not a production capture reader
or permanent whole-payload golden test. `offline_dispatch_audit_test.go` records
actual outbound batches on both streams. It issues a normal owned service lease,
retains the captured C03 ownership keys in a disposable account, dispatches the
captured main character selection, and calls the real successful transport write
path on a discard connection. `testing/synctest` advances real production timers.
The captured-to-issued service token correspondence is recorded explicitly.

## Corpus and scope

`captures/rpcs3/analysis/20260927-offline-guardian-audit/corpus.json` records hashes
for two independent full retail Guardian runs (May28 and July30), two independent
May28 opening variations, and optional historical capture-backed local trial R.
July30 remains held out from implementation tuning. Two extracts from May28's
same hardware run are one sample. Historical local replay success is not an
independent retail implementation. The old May28 decrypted derivative truncated
TCP overlap; the corrected `reassembled-full-mission.jsonl` is the reference.

The ledger explicitly leaves every R1–R13/E1–E5 site unpassed. This stage exercises
Guardian portions of R1/R3/R9; it is not a complete bootstrap/resource/transport
audit. Only the captured character-selection and Director events from main are
reconstructed. Other main/world inputs, exact retail appearance/history and the
original bootstrap epoch remain gaps. The disposable starter profile is Titan;
its state is not claimed equivalent to every captured account.

## Execution and first differences

The initial20-input run completed in0.45seconds. A fuller run reached captured
input1812/frame3460 in2.28seconds, through the Breach, Divide/drop, Dock13 and
departure inputs; it then rejected nonempty entity abandonment without a source
scene. That final boundary is outside the initial drop audit and remains
unclassified. This is dispatch coverage, not parity or gameplay acceptance.

Two harness errors were corrected before claiming that coverage: cancellation
created outside the virtual-time bubble prevented durable blocking; and merely
draining outbound queues omitted successful-write observers and the prior main
world-card baseline required by XP publication. The harness now dispatches the
captured main selection and uses `writeMessages`; it does not seed that cache.

The first strict S04 mismatch is retail frame498. Service-token mapping is
explicit. HostTag is current `SelectedAccountHostState.Name` (`ad-astra` in the
audit), versus the retail host/build tag. The unresolved host scalars differ:

| Independent run | Unknown184 | Unknown18C | Unknown190 |
|---|---:|---:|---:|
| May28 23:59:22 |404644|478823976|10|
| May28 23:52:21 |405616|2349228625|10|
| May28 23:56:41 |392564|3255289943|9|

Unknown184 exactly matches a decimal component in each retail HostTag. This is
correlation, not a recovered semantic name. Generation currently uses zero for
all three; that policy remains unproven. Initial outer response context is0 in
all three retail runs and1 in generation. No generic counter masking is used.

Earlier sensor/global differences precede any troop drop:

- Initial retail S05 contains scoreboard `4786c0e0:15:0` (1662bits) with
  stream-start true; generated S05 has no records and stream-start false.
- Later ownership acquisition matches23 slot owner/generation/ready tuples, but
  generated output repeats optional count while retail omits it.
- First S01 has18 retail variables versus6 generated, plus differing clock
  epoch. The omitted keys require independent profile/bootstrap provenance;
  they are not blanket-classified as harmless harness differences.
- Ordered message kinds first diverge at output ordinal8: retail S01 versus
  generated S0b. Packet/order/grouping differences are retained.
- At the first drop, retail publishes actor cohort and squad demand in one S05;
  the real generator produces separate S05 messages within its outbound batch.
  Generated actor state retains earlier route/command fields; generated squad
  state retains objective/Unknown60. Their causal role in missing troops remains
  unproven. The audit records projector state changes from actual preceding
  inputs, rather than using expected reference state.

## Independently demonstrated schema defect

Offline full actor decoding exposed an omitted array capacity in shared schema
`808047ac`, nested under actor sensed `808005d9` field4/`808015df` field0.
Native root `0115ebf8` declares capacity4, element stride4/4, field count1 and
total stride16; each element is an optional31-bit scalar. The extractor treated
this as one scalar because its optional-array recognition used a tag allowlist.

With the old metadata, a full974-bit actor record stopped at808bits and shifted
the fields after the array. Capacity4 consumes the entire record correctly.
Independent June16 Tower frame840 reproduces the issue;682 records in that run
are affected but count as **one** independent run. The May28 Guardian initial
record is the other run. July30 was not needed to establish this correction.

The metadata is used by production `DecodeStorySense`, not just audit tools.
The exporter now recognizes this optional-u31 array from its structural header;
the checked-in metadata is updated coherently. A bounded scan of every existing
exported one-field schema found no other missing arrays under that same rule.
`optional-u31-array-audit.json` records the scan. A native-fixture regression
checks four entries, following quantized fields, sequence boundary and truncated
input rejection for both runs. This is **not established as the troop-drop cause**.

The read-only descriptor artifact `actor-descriptors.json` names the existing
ELF hash and tracked CA patch manifest. No new Ghidra session or executable patch
was used. `tools/offline_actor_record.py` decodes full actor authority from those
layouts and the already recovered type38 registry, retaining optional presence,
unknowns, float bit patterns, command revisions/cursors and cohort generations.

Further report artifacts, exact source/output hashes and validation results will
be appended after the bounded rerun.

## Final bounded-stage handoff

The final May28 audit accepts1200 inputs in1.96seconds. The frozen harness was
then evaluated on held-out July30:1726 inputs accepted, input1726/frame5532
rejected with the same departure/source-scene error, total3.62seconds. Both
independent opening variations accept20 inputs (0.45seconds each). All four
reports first diverge in message kind at ordinal8. These are coverage numbers,
not equality assertions. No production policy was tuned from July30.

Durable reports and descriptor evidence are under
`captures/rpcs3/analysis/20260927-offline-guardian-audit/`:
`may28-report.json`, `july30-heldout-report.json`, `opening-a-report.json`,
`opening-b-report.json`, `historical-r-drop.json`, `corpus.json`,
`actor-descriptors.json`, `optional-u31-array-audit.json`, and `README.md`.
The historical R extract preserves the local capture-backed drop atframe4395;
its ignored full trace is optional, and its server build is not reconstructed.

The complete May drop neighborhood is retained, not merely a filtered actor
record: frame2335 updates another actor/scoreboard;2337 includes objective,
route and scoreboard;2339 includes16 player records, actor cohort, squad demand
and scoreboard. Generated input1096/frame2333 produces one outbound batch of
four S05 messages: objective2481bits, actor-route910bits, actor-cohort1000bits,
squad157bits. The retail cohort actor is104bits and squad71bits in the same S05.
The generated cohort additionally carries generation1, the earlier route, and
all seven command entries at revision1/start cursor0. The retained-state snapshot
before/after that real input is included. This establishes publication differences,
not that any one is responsible for the live missing troops.

The12 omitted S01 keys are `13bde3ae`, `13bde3af`, `13bde3ac`, `78c87fdd`,
`cad58de0`, `cad58de3`, `4bf49688`, `d97716a8`, `42cf25b4`, `039c3505`,
`8d2661a5`, `3f6557c9`; all are explicit false in the May reference.
`CharacterActivityGlobalInputs` reads same-named `activity_global_*` progression
assignments, which the disposable starter profile lacks. That identifies the
current implementation source, **not** independent proof of the retail predicates
or equivalence of omission to false. No assignments were copied from S01 into
the test DB to hide this mismatch.

### Exact source and retained execution

Owned a3950 workspace: `/home/nickgregory/d1-generated-acceptance-20260926/`.
Reusable exact checkout: `check-offline-audit/`. Source archive and manifest:
`source-offline-audit-delivery.tar.gz` and
`source-offline-audit-delivery-manifest.json`,1122 files, manifest SHA256
`d950954ac220972527617ccb9565251be0b3598c2bb72d90ad16b2befd342063`.
Every copied source hash was verified. No Go files changed after full checks;
the later source snapshot adds final reporting/documentation refinements.
Independent fixture prerequisites remain in the checkout's `captures/` and
`progress_logs/`, copied read-only from the prior complete check checkout.

Full audit files remain remotely (do not copy bulk locally):

| File | SHA256 |
|---|---|
|`offline-audit-may28-final.jsonl`|`ac60c97b5b5e77f53a361715508a7f0b404999f70e17e60f03b0329c99f73138`|
|`offline-audit-july30-heldout.jsonl`|`2fb607da748aa3de408b4ee72e7efce83925d8d08bd451d611701e734e567905`|
|`offline-audit-20260528-235221-final.jsonl`|`34f868a344879966a549eb5568c0c461bdbe675de4f880626a332472d634d9fe`|
|`offline-audit-20260528-235641-final.jsonl`|`b7729eafa4d49833c05e9a0f2e3fb653d18a749f898b40b8d8671bc9dacf7680`|

Run from the checkout using the command in `tools/README.md`, absolute input and
output paths, connection1, limit1200 for the May drop or limit0 for complete
coverage. The report command also runs after a dispatch failure. Raw bytes and
unknown fields remain available; host identity and explicit owned-token mapping
are labeled, not removed. RNG is not globally frozen: issued tokens and derived
mission seeds are recorded inputs, and unexplained derived-field differences
must not be broadly normalized. Other companion main/world inputs and exact
profile/bootstrap timing remain explicit harness limits.

### Checks and current-stage files

- Remote `go test ./...` passed, including the new independent native actor
  array/truncation regression. Log `offline-audit-go-test.log`.
- Staticcheckv0.8.1 across`./...` passed. Its `go run` invocation selected
  Go1.26.8; ordinary project tests used Go1.26.3. Log
  `offline-audit-staticcheck.log`.
- Focused production BAP race checks passed (`TestNativeActorSensedArray...` and
  `TestStorySense...`), log `offline-audit-race.log`.
- Seven existing Python schema tests passed: sensor arrays, inline descriptor
  locations, roster arrays and nested arrays. No ELF-dependent test was skipped.
- All present tracked/untracked Go files are formatted; `git diff --check`
  passed. No PG/UI/image work was run for this metadata-only production change.

Production correction: `internal/bapwire/schema.json`. Exporter correction:
`tools/decode_bap_schema_bits.py`. New behavior regression:
`v2/internal/bap/actor_sensed_array_test.go`. New opt-in audit code:
`v2/internal/bap/offline_dispatch_audit_test.go`,
`tools/audit_guardian_dispatch.py`, `tools/offline_actor_record.py`.
Documentation updates: `tools/README.md`, `notes/bap-schema-bitstream.md`,
`notes/capture-replacement-plan.md`, this stage log and the evidence directory.
Other preexisting dirty files are preserved.

Recommended next bounded stage: reproduce shared admission's initial scoreboard
and initialization contract, then separate command-delta publication from retained
refresh state in the common projector if native semantics establish that change.
Use both full reference neighborhoods and their actual prior state; do not repair
one frame or reorder one dropship effect by filename. Cohort/demand composition,
global assignment provenance and the departure error remain unresolved.

Owned server/client2 containers were rechecked **exited**. No live emulator,
controller, assist or server was started, no runtime binary/DB/startup configuration
was replaced, and nothing was committed or pushed.
