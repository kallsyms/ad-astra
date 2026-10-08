# Mission checkpoint configuration — 2026-10-07

The user requested replacing strike/raid identity checks in shared checkpoint
handling with declarative mission capabilities. This work builds on the
existing uncommitted raid and patrol implementation; it does not establish a
new in-game raid completion result.

## Implementation

- Added optional checkpoint policy to the existing activity catalog. Devil's
  Lair and both Crota difficulties register scene/phase eligibility, entry
  metadata, roster authority, retry event, countdown, generation and reset.
- Removed mission-name switches from checkpoint definition resolution, solo
  ownership hooks, transport routing and response serialization. Admission and
  hard-wipe sensor identities are resolved from the registered package catalog.
- Combat death/respawn context and startup lifetime preservation now use the
  same capability. The story request dispatcher delegates to the shared
  capability-aware handler without its former list of strike/raid names.
- Renamed the shared lifecycle/control/player/release/session files from
  `devils_lair_checkpoint_*` to `checkpoint*`; shared hooks and transport are
  `mission_checkpoint_hooks.go` and `mission_checkpoint_transport.go`.
- Retained mission-specific sensor constructors and reset adapters. Unknown
  roster state and multiple participants still cannot authorize solo recovery;
  unlisted scenes/phases remain unsupported.
- Removed production-only convenience wrappers used solely by fixture tests.
  The captured countdown assertion now exercises the configured duration and
  shared serializer directly.

## Validation

Extended the existing native checkpoint handshake/delivery-retry regression to
include normal and hard Crota plus a newly registered mission identity with a
different retry event and seven-second countdown. Requests pass through the
shared transport handler. Existing assertions retain native request ordering,
failed-publication retry behavior, player readiness, scene ownership, world
clock continuity and exactly-once retry dispatch.

The remote validation copy on a3950x was checked against local Go source.
`go test ./...`, CI-pinned staticcheck v0.8.1, formatting of all 841 Go files and
`git diff --check` passed. No RPCS3 trial was run for this refactor; its behavioral
evidence is the fixture-driven lifecycle coverage, not new dynamic gameplay.
