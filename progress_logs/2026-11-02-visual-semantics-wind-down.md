# Visual semantics research wind-down — 2026-11-02

The user requested that active experiments finish, research stop, and the current code and notes be committed and pushed. No successor experiments were authorized during this wind-down.

## Results and limits

The last merged inventory (checkpoint496) contains 3,235 cases derived from 8,599 declarations: 280 causal, 495 observational, 19 inconclusive and 2,441 not run. These are scoped evidence classifications, not a claim that every named field or enum is visually verified. Nineteen eligible cases remain pending; many other entries represent aliases, supporting structures, content IDs or unavailable consumers.

Recent accepted results include Crota's activity-specific Results Kills projection on both result screens, one installed actor performance key/task, and bounded actor-reference and candidate-set associations. Original failed attempts, missing restoration/pixel evidence, and content-specific limits remain in the lane inventories and root review ledger. The final performance112 attempt reached the activity but stopped at its pre-test state guard; it does not establish death/countdown behavior.

All six workers were instructed to stop new trials, builds and RE queries, close their owned clients/helpers, and retain compact handoffs. No unrelated GPU workload or another worker's container was stopped. Bulk native evidence was retained in the existing verified NAS archives; new bulk captures remain outside this commit. Three small independent contract fixtures required by the offline Python and mission-door tests are included.

## Evidence packaging

Research notes, inventory definitions, original outputs and hashes are retained. Six historical Go source snapshots were renamed to `.go.txt` without changing bytes; `2026-10-26-visual-semantics/presentation/go-evidence-path-migration1847.json` maps old paths to current paths. This prevents archived snippets from becoming Go packages. Explicit `.gitattributes` entries preserve whitespace in hashed experiment outputs and patches; production source remains checked normally.

Two zero-byte malformed shell-output filenames at the repository root were moved to ignored local quarantine; neither contained implementation or research content. No credentials, game executables, emulator builds, databases or new bulk capture directories are staged.

## Final validation

The final validation uses an exported staged Git tree on an isolated CPU-only worker, disposable PostgreSQL 17 state, and the workflow's pinned tools. Original failed validation logs are retained alongside corrected runs. See the accompanying validation receipt for results and the exact source tree. The push's GitHub Actions run is checked separately, including container publication and deployment.

The exact-tree check found that all 53 contracts still pinned the pre-comment `story_command_state.go`. Comparing it to the previously validated normal1752 source showed only the new Loot Source qualification comment and gofmt alignment; no controller, door, checkpoint or event behavior changed. Updated only that source fingerprint in the two current contract files. Historical source-review records remain unchanged.

Final corrected validation passed: SQLite and PostgreSQL full Go suites (34 packages each; 11,617 and 11,618 test/subtest passes), staticcheck v0.8.1, 793 Python tests (14 skipped), 11 inventory-model tests, and the live disposable inventory browser flow. Formatting and diff checks passed. The exported source matched all 32,195 staged files. Results and verified archive provenance are in [the validation receipt](2026-11-02-visual-semantics-validation.json). The disposable PostgreSQL service was stopped after validation. These closeout records add documentation only to that validated tree.

## Hosted CI timeout follow-up

Run [41579637401](https://github.com/kallsyms/ad-astra/actions/runs/41579637401) passed formatting, staticcheck, Python, inventory UI and SQLite. The PostgreSQL matrix job hit Go's default ten-minute **package** timeout in BAP after 600.630 seconds. The currently running test was only one second old, executing ordinary SQLite fixture creation; the PostgreSQL DB package had passed in 501.052 seconds. The same BAP package passed locally in both configurations (423.701/414.770 seconds). This is evidence of cumulative integration-suite runtime under runner contention, not a ten-minute individual operation or an asserted gameplay failure.

Set an explicit 20-minute package limit for both database jobs, bounded by a 30-minute CI job limit. No test, assertion, runtime timeout, server behavior or fixture was removed or weakened. The complete workflow checks are rerun before the follow-up push.

## Container build follow-up

Run [41582154104](https://github.com/kallsyms/ad-astra/actions/runs/41582154104) passed every test job but exposed a separate packaging error in `Publish d1-server`: `missionconstraints/catalog.go` embeds `testdata/catalog.json`, while the Docker context excludes test-data directories. The server compiles this package through BAP's shared offline-replay dependency. Add only that exact JSON file back to the Docker allowlist; other fixtures, captures, local state and credentials remain excluded. Validate the real Docker-filtered context and compile the server from those exported inputs before pushing. This does not change server behavior or catalog content.

## Echo fixture timer-lifetime follow-up

Run [41584838703](https://github.com/kallsyms/ad-astra/actions/runs/41584838703) exposed a distinct intermittent test-harness deadlock. `TestEchoNativeWallEndpointFeedbackUsesActualSparseRevision` spent 15 minutes blocked in `game.Instance.Snapshot`; a real mission-deadline callback held the runtime lock and waited in `sendFrozenStoryBatch`, but the fixture's temporary writer had already returned. Another callback waited on the activity lock. This differs from the earlier cumulative ten-minute package limit: this individual test was stuck.

The Echo fixture manually drives events and runs a writer only around each publication. Its raw input calls now use the normal activity serializer and cancel wall-clock wakeups before releasing that lock and stopping the temporary writer. Existing native sparse-revision, paired-wall, reentry and retry assertions remain intact. Production deadlines and delivery logic are unchanged; the CI time budget is not increased again. Repeated focused tests, the race detector and the full workflow checks validate the correction.

Inspecting the same wait path identified a related production omission: `sendFrozenStoryBatch` observed only operation cancellation and its write receipt, unlike the ordinary response path which also observes `connectionDone()`. A shared deadline or another participant's operation can outlive a disconnected recipient. Add that existing connection-lifetime signal to the frozen-batch wait, returning `net.ErrClosed` while retaining the unacknowledged plan. A regression test queues a real publication, disconnects only the recipient, and verifies prompt release without fabricated delivery; the unchanged replacement tests cover rebasing. This is separate from the Echo fixture cleanup and does not change mission timer policy.

The follow-up full PostgreSQL-configured suite exposed a second fixture omission in `TestCaydeStashUniqueActorObserverRecovery/retired=true`: accepted combat could acquire a quest, whose inventory publication waited on the fixture's nil main outbound queue. The shared presentation fixture originally supplied only selected-account writers; many older callers explicitly install their own main writer for completion. Add an opt-in main writer using the same serialization/acknowledgement loop, and enable it for both unique-actor recovery fixtures. Existing callers retain their own writer ownership. A deterministic regression forces the real native-value quest refresh, independently of incidental quest acquisition, and checks successful resource publication. No drop, reward, or gameplay policy is suppressed to make the test pass.

Final publication follow-up validation passed on staged tree `ceef412b40e580eb0dad91ae89c1f467c6da159a`: all 32,199 exported paths matched; full SQLite/PostgreSQL suites passed (34 packages each, 11,619/11,620 test/subtest passes), as did staticcheck v0.8.1, Python, inventory model and browser checks. Both new regressions failed against their respective omitted behavior, then passed with repeated and race runs after correction. One browser invocation rejected an already-existing output directory before running; the fresh-directory retry passed. [Validation receipt](2026-11-02-visual-semantics-publication-validation.json) preserves exact commands, outcomes and a byte-verified 68-member NAS archive including original failures. This receipt and paragraph add documentation only to the tested tree. Hosted image publication and deployment are checked after pushing.
