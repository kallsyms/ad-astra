# Generic quest progress persistence — 2026-09-12

User requested real persistence, generic across quests rather than an Essential
Elements-specific probe. Work began late September 11 and completed after
midnight Pacific.

## Implementation

Added `db.Store.ApplyQuestProgress`, `quest_progress` and
`quest_progress_events`. State and deduplication receipts commit together;
mutations resolve public objective hashes through the item definition, preserve
other slots, clamp to objective targets, validate active ownership and support
optional revision checks. Unknown initial legacy counters require a full
explicit baseline. Item deletion/identity change cleans up incompatible state.
SQLite uses one configured connection, ensuring foreign-key pragmas apply to
all writes and serializing concurrent mutations.

Generated an embedded catalog of 744 numeric quest/bounty definitions from the
public manifest and v1.24 compact-item table using
`tools/generate_quest_objectives.py`. Inputs and SHA256 values are recorded in
`v2/internal/investment/quest_objectives.json`. Definitions include one through
seven objectives in this dataset; the wire codec supports eight. This is an
ordered hash/target mapping, not a quest-specific hardcoded counter switch.

Added `/debug/quests/progress` GET/POST and `tools/quest_progress.py`, plus
initialization/increment file examples. The API persists even offline and
reports failed delivery separately. Retried event IDs return current state
without another credit. `quest_progress_sync` dispatch only reads saved state.

`ProjectPersistedQuestProgress` applies at inventory projection and the main
resource-send boundary, covering captured login/launch/catch-up updates. It
restores managed quest membership and counters while preserving unrelated
runtime-item fields. Projection/queue insertion and quest sync are serialized.
Repeated projection is idempotent. The old transient Essential Elements probe
rejects already-managed quests.

This implements objective persistence, not loot eligibility, kill filtering,
questline finalization or reward distribution. All live values below were
controlled admin inputs, not observed real eligible kills/rare-material drops.
The event IDs contain “validated” only as example caller-owned identifiers;
that naming is not evidence that gameplay eligibility was tested.

## Live restart verification

Used `a7950x` Docker `d1-bubble-20260910b`, Xvfb DISPLAY `:99`, custom
`/run/bin/rpcs3`, PINE/control through `tools/rpcs3ctl.py`. Boot binary was
`EBOOT.1.24.signon8443.signedmanifest.elf`, UUID
`PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a`. Patch provenance:
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No new client/emulator patch was introduced.

Run A: `.d1/runlogs/quest-persistence-a/`, SQLite backup of the preceding
completion trial, compiled server `.d1/bin/d1-v2-quest-persistence`. Server
PID 62047, RPCS3 PID 271880. Selected Titan `titan-light8`. Before game launch:

- Existing Essential Elements `60000019d457b1aa`, raw kind `9738`, slot 282:
  persisted [9,500], revision 1.
- Added Slay Enemies `60000019d457b1ab`, raw kind `97c2`, slot 281:
  persisted [23], revision 1.

`rpcs3_tower_setup.py --stop-at-orbit` drove the deterministic title and
character menus. Dismissed captured Mars destination-reveal modal, then opened
quest menus. Verified Essential Elements **9/10, 100%** and Slay Enemies
**23/50** from login projection, without sending transient probes.

Submitted one materials increment and one Slay Enemies increment through the
generic API. Database values became [10,500] and [24], both revision 2;
Essential Elements immediately showed Completed. Stopped emulator/server.

Run B: `.d1/runlogs/quest-persistence-b/`, **same database file from A**, latest
compiled server (including preserving other item-field deltas). Server PID
62926, RPCS3 PID 272826. No initialization or progress write was sent before
checking the new login. Quest UI verified Slay Enemies **24/50** and Essential
Elements **Completed**, with Details displaying **10/10 and 100%**. GET state
also retained revision 2 and the original update timestamps.

Re-delivered the Slay Enemies increment using the same event ID after recording
the reload evidence. API returned `applied:false`, value 24, revision 2, and
successfully synchronized current state. It did not apply a second credit.

The restart trace contains the expected persisted 33-byte sparse counter rows
through login/catch-up packets. Durable minimized wire/API evidence and five
screenshots are in `captures/rpcs3/analysis/20260912-quest-persistence/`.
`trial.json` records input operations, reloaded state, retry response and the
first frame for each distinct projected value. Broader inventory remains
capture-backed; only initialized active managed quests receive this overlay.

## Validation and cleanup

- `go test -p 1 ./v2/...`: passed.
- Focused DB/BAP/debug API tests under `-race`: passed.
- Coverage includes three different one/two-counter definitions and the
  seven-objective Touring the Tower definition, reversed request order,
  partial updates, numeric saturation, duplicate concurrent delivery,
  invalid fields/hashes/ownership, restart, definition identity cleanup,
  offline/failed delivery and preservation of other item fields.
- Generic CLI dry runs and Python compilation checked.
- `git diff --check`: passed.

Stopped both owned emulator/server pairs. Final PINE status reports no RPCS3
process. No resource visibility override or other probe was enabled in these
runs. Physical PS3 capture/MITM was left alone. Preserved unrelated workspace
changes; no commits or staging performed.

Current reference: `notes/quest-progress-persistence.md`. The prior completion
notes remain historical evidence for the separate quest/reward-finalization
work that is still needed.
