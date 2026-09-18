# Warmind final defense: September 17, 2026

Retail June16 primary connection13 supplies the final defense state machine's
inputs. Package object80cb8952 names squads30/31/32 `sq_fallen_wave01[a-c]`,
33/35/37/38/39 `sq_fallen_wave02[a-e]`, and40/42 `sq_fallen_wave03[a-b]`.
The tier2 alternatives34/36 and wave03c44 never activate in this normal run.
Sensed family1 schema field7 changes1->3->4->2. State4 precedes live combat;
state2 follows the group's final death. Scripts must see an active group before
accepting its cleared state, and reject stale per-sensor sequences.

Wave2 begins at59594 before the final wave1 group32 clears at59661. The exact
retail overlap rule is unresolved. The preservation adapter conservatively
waits for all wave1 groups to clear; it does not advance on a timer or kill
count. Wave3 starts60277 after the final wave2 group35 clears60269.
The final group40 clears60610. Subsequent server rows complete the defense
waypoint and enable a distinct destroy-array objective/device.

The array is85639451:4:48 (`obj_placement_m2_o4b._object`). Client60744 reports
state1/disabled, counter0, words[1,0], no values, sequence4. Server60748 updates
the object and60751 completes the objective. Client60752 reports state2/seq5
as an acknowledgment. The mission must require the first event while in the
array phase; clearing enemies alone must not award completion.

`warmind_defense.go` names the captured control rows and decodes these events.
The primary-stream/instance gate belongs to the mission adapter, while phase,
wave, increasing sequence and active-before-cleared guards belong to its
persisted script. Generated player statistics/rewards/timers must replace
captured records during projection. This evidence is a retail/static analysis,
not a claim that the new adapter has completed a live playthrough.
