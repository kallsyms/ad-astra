# Warmind Shore admission audit — 2026-09-17

Read-only comparison of the Warmind agent's `traces-e` trial against
`captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`.
The trial crossed public references 48→88, remained playable at a coastal road,
then went black after a measured patrol-route move to approximately
`(-319.836,-74.982,-6.720)`. No emulator controls or profile mutations were made
by this audit. Live frame numbers below belong to that trial, not the hardware
capture; the original live trace remains ignored local run evidence.

## Admission and sensor comparison

All Shore host admission phases were sent: setup, state, authorize, member-3,
member-4. At Unix time `1789701713.001`, role 4 received its destination scene.
Primary and source streams received their destination scenes in the same burst.

| Stream | Native frame | Live frame | Exact comparison |
| --- | --- | --- | --- |
| Primary | 56603 | 4078 | 71 record payloads identical; only the two intentionally filtered mission stats/reward records `4786c0e0:15:0` and `4786c0e0:17:2` are absent. |
| Mothyards source | 56547 | 4069 | All 148 keys and payloads identical. |
| Shore host | 56559 | 4089 | All 337 keys present; 336 payloads identical. |

The sole changed host record is global `0eac8b67:32:56`, package name
`pf_event_patrol[0].pf_preset.po_event_patrol`, schema `80802a1b`. Only bit 2972
of its 3160-bit payload differs. This audit did not establish that bit's meaning
or connect it to the later failure. It is not a player record.

All three streams restored ownership slot 6 enabled with generation 2, matching
the native withdrawal/restoration sequence. No omitted initial host phase,
sensor record, or map generation was identified.

## Later failure boundary

The broken-boat move began at `1789701821.821` and its recorded actor observation
ended at `1789701831.052`. Client authority changes surrounding it:

| Live frame | Time | Observation |
| --- | --- | --- |
| 4466 | 1789701814.356 | Primary state 1; role 4 and old source also report state 1. |
| 4505 / 4506 | 1789701824.885 | Primary/host Requested ordinal/index -1, empty-definition hash `811c9dc5`, state 0. |
| 4538 / 4541 | 1789701831.332 / .550 | Requested index 88 but hash `811c9dc5`, flags 4, state 2. |
| 4542 | 1789701831.551 | Primary Current becomes ordinal/index -1 with empty-definition hash. |
| 4549 / 4556 | 1789701837.465 / 1842.466 | Primary states 3, then 4. |

The current-clear follows client abdication/abandonment messages. No Terrestrial
reference 72 request appeared. There were **zero C12 incident reports** in the
live interval `1789701800..1789701860`, so no decoded death event supports a
death-stat increment. Native Warmind has ordinary Requested=-1 resets, but none
of its inspected frames `54800..61000` clear Current=-1 in this way.

The live tool reported camera mode 4 during healthy play and mode 5 during the
black screen. Therefore the older camera vocabulary table in
`notes/client-freecam.md` is not sufficient to label these tool values as death
or respawn states. Death/recovery and an invalid route pose remain possibilities,
not established causes. The evidence distinguishes a later bubble reset from
an obviously incomplete original Shore admission; it does not justify a new
initialization replay or a synthetic death grant.
