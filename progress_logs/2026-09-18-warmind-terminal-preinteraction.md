# Warmind terminal preinteraction audit — September 18, 2026

Bounded read-only recheck while the live owner approached terminal47. No missing
prompt-opening authority row or exact enemy-clear prerequisite was established.
No runtime change, mission injection, or client access was performed.

Source: `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`.
Primary is connection13; public source is connection16. All S05 sensor records
from frame57983 through59164 were parsed with the existing ordered-record
helper, then the relevant records were decoded using their schema descriptors.
A temporary focused Go fixture audit passed and was removed afterwards.

| Evidence | Observation |
| --- | --- |
| 58400 initial `85639451:4:47` | Terminal generation1/enabled. No intervening terminal authority change before59162; next change is60661 after defense, already selected. |
| 57976/766 primary, 57983/67 world | Selected player rows establish object token9df3a02e for the terminal. |
| 57998..59141 primary player12:5 | All51 404-bit updates have identical bits240..403 (owner, token list and suffix), preserving9df3a02e. All48 post-admission updates58480..59141 also have identical header bits2..73. Their changing middle portion is progression/counter state, not a new terminal token. |
| 59022/61 primary | Omitted `bdf3e29c:17:30`, package name `wave_encounter_fallen_blast_transition._respawn_timer`, schema80800725. It is not terminal/filter authority. |
| 59104 primary | Omitted guard20 routing1/1, dialog15 stop and music23 argument1 start. No terminal object or interaction-filter update. |
| 59133 at1781654495.649010 | Guard20 sensed sequence53, rawfield7=2. |
| 59162 at1781654501.587083 | Actual2934 and2805 incidents, 5.938073s after that clear. |
| 59164 at1781654501.820524 | Selected defense transition, including player-token clear. This follows the interaction. |

The clear→interaction ordering does not recover an enemy-clear predicate:
there is no corresponding terminal/player enable update between them. The
client may have local authored conditions; this audit does not disprove those.
Current `warmind.js` accepts corroborated owned Ghost incident and terminal
sense during `infiltrate_skywatch`, without an added guard-clear condition.
The existing adapter binds primary-role `85639451:4:47` and validates its
interaction-value schemas and owner evidence.

The timer record at59022 decodes exactly to228 bits: nested root0 logical
fields `[true,0,300,0,300,5110,1.0]`, root1=false, root2=0. These numeric values
are recorded without inferring a terminal gate or adding replay of a captured
clock. The current stats/timer filtering policy is a separate concern.

Schema analysis used local `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
with provenance
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
Existing detailed object lifecycle evidence remains in
`mission-player-state-20260917-evidence/warmind-piperoom-terminal.json` and
`notes/mission-player-interaction-state.md`.
