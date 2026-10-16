# Offline mission regression pass — 2026-10-16

## Scope and working agreement

Finish the expression-result research first, then reanalyze registered strikes
and story missions without running RPCS3. The expression work is recorded in
`notes/unlock-expression-contexts.md` and
`progress_logs/2026-10-16-unlock-expression-contexts.md`.

The regression pass must separate mission-domain behavior from independently
grounded client/map event feasibility. A script accepting an event is not proof
that the player can produce it. Unknown constraints and bounded exploration
remain explicit; successful happy paths do not establish complete coverage.

Starting revision: `efcdf3e0`. Expression research changes are already present
and must be preserved. No gameplay trials, remote hosts, commits or pushes are
part of this pass.

## Ownership and acceptance checklist

| Work | Owner | Deliverable and acceptance boundary |
| --- | --- | --- |
| Historical synthesis | `mission_retrospective` | Evidence-linked recurring defects, missing prerequisites and proposed checks, separated from navigation/tooling problems and unresolved hypotheses. |
| Dependency inventory | `mission_inventory` | Reproducible export of actual registered definitions, variants, inputs, prerequisites and source/knowledge limits. Custom adapters and unresolved extraction must be visible. |
| State exploration | `mission_explorer` | Real Go/JavaScript runtime execution with deterministic time, duplicate/reordered events, lifecycle recovery and bounded reachability/trap analysis. Report actual coverage per mission. |
| Event feasibility | `mission_constraints` | Evidence-backed, three-valued event constraints with historical negative controls; commanded gate state and acknowledged physical access stay distinct. |
| Integration/review | Root | Review shared contracts, check reported conclusions against evidence, run combined validation and document remaining gaps. |

The inventory exposes immutable adapter metadata through
`bap.OfflineMissionInventory`; it does not duplicate mission registration.
The explorer may inject a clock while preserving production defaults and the
existing deterministic JavaScript time source. The feasibility layer lives in
`v2/internal/missionconstraints` and joins inventory identities explicitly.

Review requirements:

- Account for every registered main-story/strike mission and its aliases.
- Do not label script-derived candidates as independent map constraints.
- Distinguish complete finite search, bounded/incomplete search and absent models.
- Check meaningful negative controls, including a locked-door dependency cycle.
- Test durable event receipts, timers and restore behavior using real runtime
  execution rather than a second implementation of mission policy.
- Retain concise reproducible evidence; do not copy bulk captures or secrets.

## Initial review observations

Existing mission reward and lifecycle tests provide useful seeds but sometimes
prepare resources or inject declared domain events directly. Their success does
not cover admission or client input feasibility. The historical acceptance
ledger also takes precedence over older rollout table rows that still describe
the initial implementation state.

## Integration review and intermediate validation

- The inventory now enumerates 69 script/capability policies and 117 selections,
  with an explicit primary roster of 14 ordinary strikes and 36 story missions.
  Older custom adapters have known binding subsets rather than empty coverage.
- Explorer review corrected implicit VM restoration on every event, omission of
  a sequence-relevant revision from state equality, and a predicate-only Shadow
  negative control. The final Shadow mutation withholds the upstream release;
  it does not substitute `final`, which also opens the real adapter's door.
- Constraint review narrowed provenance from any known source path to exact
  supported claims, preserved full-width identities, and retained unresolved
  platform support, timer semantics and F4 generation evidence.
- The existing runtime suite passed. The Python tooling suite passed 559 tests
  with eight skips. Actual Shadow projector tests selected by
  `TestShadow(ChaseRetreat|PhysicalGate)` passed. These are intermediate checks;
  the final combined validation is recorded separately below when completed.
- Local compilation exhausted disk space. Clearing only the regenerable Go
  build cache recovered approximately 6 GiB; captures, run evidence, source and
  conversation history were preserved. Subsequent builds are serialized.
- The corpus collection retained 1,036 opens and 36,346 dispatches from passing
  tests without truncation. Raw input stays ignored. Corpus baseline command,
  state and source-identity checks must pass before perturbations are interpreted.

## Final integration results

The final collection contains 1,039 opens and 36,452 dispatches after adding cold
Restoration and Ishtar completion scenarios. The bounded corpus executes 41,153
dispatches across 69 policy rows: 63 have verified baselines and 60 have a
verified baseline completion command. Among the 50 primary missions, 49 reach
their completion command; Guardian reaches script postgame and retains its
separate BAP completion handoff boundary. No baseline state/command/error
mismatch, retransmission/restoration property failure or unexpected diagnostic
error remains in the final report.

Initial diagnostic exceptions were invalid producer orderings, not confirmed
production defects. New BAP tests check scene reconciliation before tank-terminal
delivery and rejection of disabled Shield Brothers quest actors. Minimized
traces and the producer evidence are preserved in
`captures/ps3/analysis/20261016-offline-mission-regression/exploration-error-triage.json`.

Final checks:

- `GOMAXPROCS=4 go test -p=2 ./internal/... ./v2/... ./tools/...` passed, including
  BAP, DB, runtime and new offline packages. The corpus owner additionally ran
  its eight final focused controls after final reporting changes.
- `GOMAXPROCS=4 GOFLAGS=-p=2 go run honnef.co/go/tools/cmd/staticcheck@v0.8.1
  ./internal/... ./v2/... ./tools/...` passed on the final source.
- Go formatting and `git diff --check` passed. The Python tooling suite passed
  559 tests with eight skips. Local links in the research/analysis notes resolved.
- Literal `./...` analysis encountered old preexisting untracked `.go` fragments
  in capture directories. Those artifacts were preserved. The explicit roots
  above cover every actual tracked Go source package and every new package.

Reports, reproducible tools and source changes remain uncommitted. No emulator,
remote trial, push or production mission-policy change was made. Independent
physical feasibility remains partial: five missions have local contracts and
all full-route models remain open. The final report distinguishes baseline
events, injected diagnostics, observable effects, ignored inputs and unresolved
recovery instead of counting every injected event as validation.

An independent inventory-owner cross-check matched all 69 policy IDs and 117
alias selections, including exactly 50 primary IDs. The primary roster has 100
verified baselines, 100 exact retransmission trials and 100 durable-reopen trials.
It records interruption-clearing effects in 36 missions, 72 no-effect injections
across 24 missions and 184 skipped perturbations. Baseline dispatch coverage of
wipe/checkpoint events is only 9 of 42 missions declaring those handlers; this
must not be described as universal recovery coverage. The current summary is
`notes/offline-mission-regression.md`.
