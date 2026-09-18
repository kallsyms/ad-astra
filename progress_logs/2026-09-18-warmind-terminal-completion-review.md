# Warmind terminal and completion gate review: 2026-09-18

Bounded read-only review of current root `warmind_objectives.go`,
`warmind_defense.go`, `warmind_piperoom.go`, the embedded Warmind script,
projection/identity helpers, and June16 native connection13. No additional
runtime change or replay row is justified by this review.

A temporary read-only package test decoded actual native requests with
`DecodeStoryIncident` / `DecodeStorySense`; it passed and was removed. The
terminal's native evidence at frame59162 satisfies the current adapter:

| Native record | Verified fields | Current gate |
|---|---|---|
| Incident2934 | 13-byte payload, no arguments, player owner at bit35 | accepted in primary infiltrate phase |
| Incident2805 | 58-byte payload, no arguments, same owner at bit35 | accepted in primary infiltrate phase |
| Terminal85639451:4:47 | prefix0, sequence2, state1, enabled=true, counter0, words[1,0] | correct named role1 sensor |
| Terminal values | true80802021, followed by80802a74 with integers[0,0,0,0,0,0] and reals[1,0,0] | exact required two-value shape |

The two incidents have distinct four-byte prefixes and distinct event IDs.
The terminal phase also differs from the amplifier phase, so prior amplifier
incident receipts cannot suppress these native terminal events. The owned
character check remains necessary; it is not replaced by a captured player key.
Existing primary57976/766 and world57983/67 publish the terminal token before
admission;59164/702 clears primary tokens on deployment. No post-terminal world
clear was present in the previously audited bounded native interval.

The final object evidence also matches the implemented gate:

| Frame | Sensor | Sequence | State / enabled | Counter / words / values |
|---|---|---|---|---|
| 60744 | 85639451:4:48 | 4 | 1 / false | 0 / [1,0] / none |
| 60752 | 85639451:4:48 | 5 | 2 / false | 0 / [1,0] / none |

Only60744 is accepted, and only on the owned primary during `destroy_array`.
60752 is the later acknowledgment. Native60748 object response and60751
objective completion are selected; mission completion follows the persisted
array event. The named package binding for the array resolves the same
registry/family/index. Object identity here is the activity's scoped package
identity, not a character key. Shared effect projection rebases player identities
and live transport framing before sending; existing owner-rebase tests cover
terminal token rows. No extra captured character/stream identity was identified
in the final gate.

Known limits remain explicit. Normal defense requires squads30/31/32, then
33/35/37/38/39, then40/42, each with witnessed4 followed by2 and increasing
sequence. Native wave2 overlaps wave1; the adapter deliberately waits for the
previous wave. That conservative policy is already documented, not a newly
recovered retail predicate. The pipe-room11 witnessed4-to2 door policy likewise
remains unchanged. Missing pipe13/15 activation58536 and reinforcement16 at58597
are documented content gaps, but neither is an implemented completion prerequisite.

The terminal has no omitted amplifier-style cage closure: its initial
[0,0,0] dynamic state persists until selected60661 changes it to[1,0,1]. Array
preparation58434 ([1,0,0] to[2,1,0]) is unselected; selected60654 later supplies
[3,1,1]. Whether the intermediate update has a necessary side effect is still
unresolved. No replacement semantic name or extra row is inferred. Missing
music start59104 likewise has no proven causal role in combat/door progression.
These are bounded observation points if the matched live run fails, not reasons
to expand replay before evidence. Source detail remains in
`notes/mission-player-interaction-state.md` and
`progress_logs/mission-player-state-20260917-evidence/warmind-piperoom-terminal.json`.
