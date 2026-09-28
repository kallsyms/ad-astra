# September 27 — offline bootstrap and resource corpus audit

Completed a bounded audit of R2–R7 and E3/E4. The root agent requested multiple
independent runs and real-handler publication evidence before further gameplay
trials. No emulator, server container, assist, commit or push was started.
Prior dirty work was preserved. This does not close all-site validation.

## Findings and changes

1. Director search policy matched the exact Tower hash rather than the social
   category. July 30 frame 37135 and July 31 frame 236 return the same social
   policy for the Reef, but the generator emitted the story policy (191 bytes
   rather than 189; first difference bit 133). `directorSelectionState` now uses
   the social activity category. A behavior regression uses the independent
   Reef client request and checks social timeout/optional fields plus non-social
   and Strike controls. `activityResourceDefinition` still rejects unsupported
   Reef world launches; this does not implement Reef gameplay.
2. The actual generated selection handler first sent current investment via
   `ProjectCharacterInventory(..., true)`, then Guardian called
   `BuildQuestProgressionResources(..., false)` with no intervening mutation.
   This republished the same owned investment/items while adding a world page.
   Guardian now sends only the additional current world page. The general
   quest/City full refresh remains unchanged. The retained regression checks
   one publication of every current item, one investment page, current world
   character identity, initial participation and one correlated completion.

`offline_bootstrap_audit_test.go` is opt-in (`offlineaudit`) diagnostic code,
not a server dependency or default whole-payload golden suite. The corpus
auditor compares current generated static fields with explicit reference
clock/account/sequence substitutions, and Director builders with captured client
requests. The main-sequence auditor invokes real clear/encrypted handlers,
`writeMessages` and successful-write observers, using an isolated current DB.
Only account/character keys are restored from client C03. The report tool
compacts source hashes, child presence and request/output shapes without storing
huge body literals. Complete resource histories are deliberately not fabricated.

The nine sources, precise counts and limits are in
`captures/rpcs3/analysis/20260927-offline-bootstrap-audit/README.md` and its two
JSON reports. June 9 was held out from the first category-fix stage, but already
appeared in migration evidence; it was later inspected for selection correction.
The initial audit used wrapper schema handles absent from the shared metadata;
switching to existing inner schema constants fixed the diagnostic. This was not
a production decoder defect. Only the final report establishes schema coverage.

## Results and remaining differences

After correction: all 38 Director selection responses (15 activity pairs),
44 summaries, 12 profiles and 344 compact completions match the stated static
comparison. All 2,662 outer resource packets round-trip and 5,283 nonempty child
bodies decode completely; 94 tombstones remain empty. These are codec/static
results, not historical DB or lifecycle parity.

Four real main-handler sequences (June8/June16/July28/June 9) execute through the
first Director request with no handler/write error. The duplicated second p4
publication is removed. First account-state mismatch remains current fields
0/1/2/3/6/10 versus all 26 in retail. Fresh profile history/preferences/inventory
and service epoch are not reconstructed. Initial compact joinability before
subscription ACK and selection-time resource/clock publications differ from
the observed retail windows. These need subscription/lifetime evidence before
changing policy. Immediate capture windows are not assumed causal groups,
especially for coalesced requests or responses arriving after another input.

Existing actual HTTP SignOn→C19 fresh-bearer integration was rerun. Retail
sealed ticket equality is neither expected nor claimed. A temporary manifest
equality check matched the generated response to the original May27 HTTP object
and normalized copy: 52,344 bytes, SHA256
`71b93e17069eeaa6288da7ceb4abc12a295fe5dea887dd33d8de1a875d3203c0`.
Those copies represent one content sample. The temporary equality test was
removed. No new native RE was needed for the two proven defects; existing
descriptor/consumer findings are cited by the September 26 generation logs.

## Validation and reproduction

Tests and bulk audit output ran on the owned 3950 workspace
`/home/nickgregory/d1-generated-acceptance-20260926/` because local disk remained
nearly full. Production source freeze `source-bootstrap-audit-final.tar.gz`
has 1,130 files and manifest SHA256
`eb04f98eb63895057405f852f4a9248c9e4c0b1b41e44b4c10610286ebf609b5`.
All source file hashes were checked after extraction. A later diagnostic-only
edit propagates transport write errors; the delivery manifest records that edit
and final tool documentation separately below.

The first full-Go attempt lacked the new checkout's read-only progress-log
fixture directory. After linking the existing prerequisite copy, `go test ./...`
and pinned staticcheck v0.8.1 across `./...` passed. No source workaround was
made for missing fixtures. Focused race tests cover both new behavior regressions,
local SignOn/preface and activation generation boundaries. Opt-in staticcheck,
final four handler audits, formatting and diff checks are recorded in the final
addendum. PostgreSQL/UI/images remain the root's final integration stage.

Use `tools/README.md` for opt-in environment variables and commands. Bulk
`bootstrap-*.jsonl`, full-Go/staticcheck/race logs and exact source archives stay
in the remote workspace. Compact evidence is tracked under the analysis path
above. No capture files are introduced into production serving/build paths.

### Final bounded validation

Delivery archive `source-bootstrap-audit-delivery.tar.gz` and manifest
`source-bootstrap-audit-delivery-manifest.json` contain 1,130 source/tool files;
manifest SHA256:
`d146ac84874b5243f05729c1a469da5e850dbd7ad807e61a7f10b855f036ebb9`.
The remote `check-bootstrap-audit-final` checkout was updated from that archive,
and every file hash was verified. No production Go changed after the passing
full-Go/staticcheck run. The final diagnostic write-error propagation edit was
compiled, checked with staticcheck `-tags offlineaudit`, and used for all four
final main audits. Focused race tests passed in 3.074 seconds. All Go files in
the delivery manifest passed gofmt; the Python report tool parsed and generated
both evidence reports; `git diff --check` passed.

Before/after four-run evidence shows selection parents `(4,0,4)` becoming
`(4,0)`, with the first investment sequence2 and world sequence1 retained.
Only the redundant second investment page is removed. No additional publication
ordering/default changes were made. Main audits intentionally drive only the
preface, generated bootstrap/selection/participation/preparation, subscription
and first Director handlers; network authentication, settings writes and other
connection traffic are outside this diagnostic. Existing SignOn integration
separately covers HTTP to C19. Later requests remain counterfactual after the
first unreconstructed account-state difference.
