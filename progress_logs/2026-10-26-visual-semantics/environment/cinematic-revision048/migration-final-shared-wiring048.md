# Final shared wiring review

These five files had no separate pre-migration copy retained. Their current
hashes are in `migration-final-owned-files048.json` and the complete validated
source manifest. The owned core patch compares 51 retained pre-migration files
and adds the independent test/fixture. It does not present a Git HEAD comparison
of these shared files as an isolated migration diff.

- `v2/internal/bap/selected_account_core.go`: adds the private per-sensor
  `cinematicLifecycle` map. This stores requested server policy; raw wire state
  never initializes it.
- `v2/internal/bap/story_command_state.go`: adds explicit `Cinematic` intent to
  a story command. Zero retains supplied raw F6 fields; start/stop/clear authorize
  publication policy separately from `Revision`.
- `v2/internal/bap/mission_command_application.go`: clones the lifecycle map
  for private whole-effect preparation, passes explicit cinematic intent into
  command application, and commits each changed key's local lifecycle only after
  the whole effect validates. The existing authority, clock and publication
  preparation paths remain the commit boundary.
- `v2/internal/bap/startup_load_publication.go`: transfers the validated private
  lifecycle map alongside Guardian state when preparing the compound startup
  publication. This keeps frozen activation retries and observed feedback on the
  same explicit command.
- `v2/internal/bap/generated_mission_binding.go`: clones lifecycle state during
  a qualified same-world core replacement. Fresh admissions do not infer it from
  a revision or playback flag.

The additional `tower_leave.go` edit lowercases one existing internal error to
pass pinned staticcheck ST1005. Equipment independently repaired the Warmind
test's stale sparse-history expectation; no inventory production edit belongs
to this migration.
