The F6 word should be modeled as `CinematicRevision`, separately from server
playback lifecycle. Revision048 demonstrates that a changed word3 with the
playback flag true starts this eligible dustoff recipient. Word2 with the same
flag already true remains inactive. A/B hold activation3214 and every other
transmitted sibling. Native00580a98 compares equality, then reevaluates flags
and eligibility; it does not interpret1/2/3/4 as playback modes.

Proposed wire change: `Revision CinematicRevision` with `json:"Phase"`, the same
u32 layout, existing JSON input/output keys, and unchanged original record
bytes. Do not change the distinct F16 `ActivityLifetimePhase`. Preserve the
original frozen source IDs and all028/040/042 scopes. The old named F6 values
remain historical server-policy associations; this result does not erase their
paired-input observations or promote new global enum meanings.

The current audit covers55 files, including16 production files. All55 hashes
still match `production-use-audit048.json`; no production edits were made.

| Current production files | Required separation |
| --- | --- |
| `activity_admission_state.go` | Rename the wire word and codec field, retain legacy JSON and exact bytes. |
| `cinematic_lifecycle.go` | Track requested/started/stopping/retired as local lifecycle; accept feedback by current command and lifecycle, not numeric wire values2/3. Ended must not require word2. |
| `guardian_command_state.go`, `mission_world_publication.go` | Preserve/resample activation and normalize participants for explicit start/stop/clear intent, rather than numeric2/3/4 tests. |
| `guardian_generation.go`, `city_publication.go`, `guardian_startup_publication.go` | Carry local lifecycle, generation, activation and publication observation through receipt handling; do not reconstruct lifecycle from the wire word. |
| `destination_startup.go`, `city_arrival.go` | Use local initial/active/retired policy to schedule scene or countdown transitions. Keep the destination skip allowance distinct from Guardian/City's required Started. |
| `mission_cinematic.go`, `mission_cinematic_result.go` | Bind one current command instance and its delivery receipts; drive result/completion ordering from local lifecycle and owned feedback. |
| `guardian_effect_commands.go`, `awoken.go`, `single_film_cinematic.go`, `tower_admission.go` | Preserve authored/default wire literals; identify their explicit local start/stop/default intent without granting the numbers native enum meaning. |
| `sensor_incident.go` | Keep complete422-bit decoding and the independent event serial. Establish any extra publication correlation before using it as an authorization guard. |

The raw initialization adapter in `sensor_initialization.go` and generated
`story_effect_commands.go` literals also need compatibility review when the
rename proceeds; they are contextual dependencies outside the55-file search's
16 production matches.

For repeated commands, retransmission of the same logical publication remains
byte-identical and idempotent. A new start after stop/retirement needs a word
different from the previously received word, eligible held inputs, and an
ordinary fresh activation when policy calls for one. A start while the native
provider is active needs an explicit stop/drain policy; changing revision alone
is not demonstrated to restart an already active provider. Selection of a
different u32 is server policy. Do not impose native monotonic ordering,
increment size, time units, or rollover rules from this evidence.

The exact incident does not echo the tested revision or retained activation.
Started frame950 has tail `Unknown48=3245`, matching B's S05 stream sequence3245;
held activation is3214 and word is3. This single equality is a candidate
publication/clock association, not proof of a reusable generation token.
`Unknown4C=19.5` is retained as a float without a new meaning. Keep owner,
sensor key, current admitted core, command instance, delivery state and serial
guards. Local generation resets feedback on re-entry, but cannot by itself
distinguish a delayed prior-command event carrying a fresh serial. Do not claim
that ambiguity solved, or reinterpret Unknown48 as an activation echo.

Before behavioral migration, add meaningful cases for an active word3 accepting
Ended under the current command; same-revision flag-only updates remaining
inactive; a genuine second start/stop cycle using changed revisions; duplicate
publication idempotence; retirement/scene handoff only after the correct whole
receipt; re-entry into the same sensor key with a fresh command/core; and stale
owner, core, sensor, serial, publication, and prior-command incidents. Keep any
unproved fresh-serial prior-command ambiguity explicit. Existing Guardian,
City, destination skip, single-film results, and original JSON/wire fixtures
must continue to pass.

This is a compact proposal for root review, not approval to perform the
migration. No inventory, ledger, master, production rename, or lifecycle change
has been applied.

November1 UTC follow-up: root340 accepted the exact change-word role. The finite `incident-tail-followup048.json` records one Started and one Retired in this trial: tails3245/3335 match B/cleanup stream sequences respectively. Native00580640 obtains the tail through0020fb58 and the separate rate/base/time supplier001da668, rather than reading F6 revision/activation. The earlier one-observation wording above refers to the single Started; there are two event kinds, and neither establishes a command-generation token. Production migration is now authorized, with review required before new gameplay.
