# Deployment, catalogs, and cross-cutting review — 2026-10-04

## ROOT-01 — P2 — Frame tracing retains a file descriptor for every historical connection

`v2/internal/bap/trace.go:82-113` opens a separate file for each connection and retains it in `connFiles`. Only process-level `FrameTracer.Close` closes those files (`trace.go:63-80`); session cleanup has no corresponding retirement operation. `v2/internal/bap/server.go:541` invokes this after authentication in secure mode. Successive admitted connections therefore consume descriptors even after their sockets close, eventually impairing unrelated file/socket operations. Aggregate and per-connection trace files also have no rotation.

This is enabled by the CLI default (`v2/internal/app/config.go:19`) and Docker default (`Dockerfile:41`). The checked-in VM Compose configuration explicitly disables BAP tracing, so this is not a claim that the present VM has the leak enabled. Local insecure mode admits connections without authentication, but production reachability does not require that mode: ordinary authenticated reconnects suffice.

Add per-session trace retirement and bounded retention; make production defaults appropriate for a long-running service. Preserve useful opt-in diagnostics. Confidence high, source-proven; no deliberate descriptor-exhaustion load test was run.

## ROOT-02 — P3 — The implementation plan still presents removed replay mechanisms as current requirements

`v2/IMPLEMENTATION_PLAN.md` remains a 1,015-line June implementation/run-history document. Its checked requirements instruct maintainers to retain large fixture-backed selected-account bodies and captured challenge responses, describe the deleted v1 server, claim a default seeded account, and list already-resolved Tower blockers. These contradict current source and `notes/private-server.md`. This is stale guidance, not evidence that runtime capture replay has returned. Clearly mark/archive it as historical and point to current notes; retain chronological evidence rather than deleting it indiscriminately.

## Catalog coverage

All 19 BAP content JSON files were parsed with duplicate-key detection. The audit checked every one of 40,140 sensor occurrences for hash/range/identity/name structure, scene and sensor uniqueness, and all 687 encounter squads against their exact catalog scene/family-1 sensor/name, including all member hashes and alternatives. No inconsistency was found by those checks. Existing Go validation/tests additionally check typed defaults. This is whole-data structural coverage, not manual reverse engineering of every authored identifier. The audit script and JSON results record its exact limits.

## Deployment conclusions and existing operational gaps

The Docker build copies compile-time Go sources and embedded catalogs/scripts; no runtime capture directory is copied. Retail package files remain explicit optional mounts. Commit-only Git history is an intentional changelog dependency, with an explicit export helper. Insecure authentication and demo seeds are not silently enabled by the images or VM Compose stack.

The VM already documents three production operations gaps: backups remain on the same host with no full restore drill; alert rules have no notification receiver; image rollback does not undo schema migrations. These are real limitations to a production-readiness claim, but not newly discovered application bugs. Live service enablement is deliberately opt-in during alpha. Static review found no additional definite deployment-script defect. Grafana and Prometheus configurations were inspected, not executed. Docker runtime checks could not run because the local daemon was unavailable.

## Cross-checks

The parent independently reproduced the transport rekey-index defect (reported in the wire/transport review), inspected the import-level and item-relocation persistence defects and API failure paths, and checked known October 3 findings against current code. The earlier suspected malformed PromQL expression was disproved and is not a finding. Public vault visibility is explicit API policy, not an established authorization bypass.

Production-entrypoint dead-code analysis found 129 unreachable functions across both services. This is a triage list, not 129 defects: reverse-direction codec helpers, offline commands, capture comparison and useful independent-fixture tests can legitimately need them. Lane reports identify concrete duplicate or obsolete paths rather than proposing blanket removal.
