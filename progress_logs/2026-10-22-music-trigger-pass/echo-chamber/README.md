# Echo Chamber music reconstruction — 2026-10-22

Echo now publishes the installed family 11 controller `de6a20d5:11:11 ms_music`
through the recovered typed authority. The reconstructed progression is finite
intro `[1]`, low music `[2]` after the earned northern charge, two layers `[4]`
after the initial arena charge admits the boss, and finite ending `[32]` on
qualified boss death. These are best-effort event choices. The accepted capacitor,
moving-wall, narration, reward and ordinary-node alias behavior is unchanged.

The initial F5-only inventory missed this global music owner: the mission's 11
F5 controllers are narration; none of the catalogue's 295 F5 rows owns these
five decoded media. [Configuration extraction](f11-source-contract.json),
[raw-bank contract](bank-source-contract.json.gz),
[shared native proof](../shared-f11-native/native-contract.json) and
[shared branch map](../shared-f11-audio/branch-media-map.json.gz) establish the
separate F11 path. Config 80feb059 joins descriptor 80feb071, bank 80feb073 and
Switch 4a467c68. All 10 extracted tags / 53 package blocks verify without issues.

| Complete argument | Inferred event and observed context | Confidence; strongest alternative |
| --- | --- | --- |
| `[1]` | First fresh playable admission. A shows a new mission/playable world by 10s; B by 60s. Row 0 owns the finite 80-second intro. | Weak edge; medium startup association. Loading-to-world callback could precede admission. Opening fingerprints remain candidates. |
| `[2]` | Earned northern charge opens the route to the Echo Chamber. A changes to Enter the Echo Chamber by 474s and supports the low-layer asset at 506.195–527.650s during passage travel. B changes objective by 530s and enters the tunnel 535–545s. | Medium inferred trigger. A nearby authored travel volume is the strongest alternative. Neither camera directly witnesses the party's northern deposit. |
| `[4]` | Required initial harpies and initial charge admit the Restorative Mind. A reaches the arena 530s, shows the charge objective 555s and boss 590s; B reaches the arena 560s, charge objective 580s and boss 590s. | Medium-low event policy. Harpy clearance/charge availability could start the added layer earlier; B's weak layer candidate does not settle this. |
| `[32]` | Existing qualified terminal witness, retained through countdown/Results. A rewards appear 1424s and Complete 1428s; B rewards 818s and Complete 822s. | Medium inferred terminal association, weak observed music edge. A later completion callback remains possible. The authored finite ending identifies the operation; no ending fingerprint is promoted. |
| `[0]` | Cold constructor, accepted wipe, or committed owned departure. Reentry/retry restores only the earned phase. | Native close operation, distinct from the authored ending. Unknown/missing scene evidence does not imply departure. |

[Timeline and ranked policies](timeline-and-policy.json) preserves the source
clocks, all five references and candidate peaks, event intervals, 196 frame
samples and alternatives. A is GamesRadar's 2015-09-15 original-strike recording
`hW721RU7giI`; B is the same-era `v6CfRhPcgeE`. Exact platform/patch is unverified.
B's total audio/video durations differ by 0.85s, so analysis uses their common
interval without inventing an internal offset. [Context sheets](context/)
include dense opening, northern approach and terminal windows plus a full B
survey; the prior full-A survey remains in the accepted VO report.

Only A's `25224602.wav` peak is supported: 113 distributed landmarks versus 5
in the shuffled-time control. Its reference 42.400–63.855s fits rows 1/2/3
(bits 2/4/8), whose early clips share this material. It excludes the later
trims of bits 16/32, but does not uniquely identify bit 2. Under that early-clip
interpretation, the native trim gives a conditional selection near 465.614s.
This is **not an audible onset or measured server activation**. B's four-landmark
peak ties its null control and remains a candidate. Sparse later layer/stinger
peaks do not justify bits 8/16 or health-based escalation.

Each selected row uses the same descriptor, so native Switch changes retain
the handle; no stop/start pair or server delay is added between 2/4/32. Complete
one-word vectors are mandatory. Explicit zero closes the native selection;
an empty vector is unsafe and is never used. Row 0 is inactive under the
component's active-row flags; rows 1–5 apply State d72f1b3f=6277173e. The recovered
native inactive value is 2ca33bdb. The bank separately requires
State 556e3739=2ca33bdb; its producer is still unjoined. Those distinct State
groups must not be conflated. The descriptor's secondary selects a different
ending Switch and stops; zero-close is not treated as playback of row 5.

Music refreshes are separate from once-only narration. Fresh startup is consumed
once, survives persisted reopen, and cannot be invented for old ready snapshots.
Accepted wipes retire intro history and close combat music; cancellation or
retry restores the earned selection. Actual replacement primaries receive the
complete vector. Completed legacy snapshots have no reachable producer of a
fresh 32: observer restart skips completed state, completed scene departure sets
`musicDeparted` before emitting zero, and countdown/Results emit no music. This
is a callsite audit, not a dedicated legacy-completed replacement test. A current
earned ending remains retained through normal postgame; stale/foreign completed
scene events cannot close it.

The final [focused run](qualified-scene-tests.jsonl.gz) passes **67 top-level
tests /137 tests and subcases**, including existing Echo gameplay/VO/alias tests,
all 14 cold/source registrations and shared F11 checks. New positive assertions
force actual selected publication, with withheld/stale prerequisites, death
witnesses, duplicate events, wipe/cancellation/ordinary respawn/retry, persisted
VM reopen and actual new primary cores for north/boss phases. The intake-script
control fails all three new positive music checks while unchanged gameplay and
the same full contract route still reach Results.

[Before/after runtime](runtime-vector-audit.json) runs identical registered
script inputs through the actual adapter and selected writer. Before has no
F11 emissions; after publishes `[1] → [2] → [4] → [32]`, with the same five VO
keys. These are admitted synthetic contracts, not retail packet replay or
native audio execution. The final source re-export is byte-identical to the
earlier runtime artifact. [Validation](validation.json) and the
[tested receipt](tested-source-receipt.json) retain exact source hashes,
including the one subsequent shared metadata difference covered by parent
integration.

The reviewed music ledger has 42 observations: one supported identity and 41
unscored candidates/unmatched records. Both [before](music-feedback-before.json.gz)
and [after](music-feedback-after.json.gz) correctly leave F11 controller output
`unknown_runtime_controller_semantics`. There is no F5 marker or clock spoofing,
no F11 selection score and no claimed audible gain. The immutable prior VO
ledger stays 226 observations: two possible emitted bindings with unresolved
action role and 224 unscored, unchanged. Timing and causal acceptance remain
unregistered. No RPCS3, commit or push was performed.
