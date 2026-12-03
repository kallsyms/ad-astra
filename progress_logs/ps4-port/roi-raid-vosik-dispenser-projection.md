# Vosik charge dispenser projection

## 2026-12-02

The normal nest-boss registry `9d51e118`, native Current 192, resolves the nine
F22 indices 37–45 to distinct placed instances of `817eb36b`. In that template
the exported interface `8080076b` with GUID `85c13fa6` resolves through authored
export 126 at offset 12976 to the installed device component `817eb3f9`.
The component has runtime type `808028ef`, adapter `80ab02d5`, and the native
`device_position` property hash `6d408b83`. Native code joins this property to
controller channel 0 (getter `5d2e00`, authority receiver `404204` → `5d3eb0`).

The authored graph `817eb400` binds input 0 to `817eb3f7` and that device
property. Trigger 6 enters on the inclusive range `[1, FLT_MAX]` and exits
below it. Its entry runs ordered actions 10 and 11, then entity creation 12
with asset `817ebbfa`. The authored graph includes a duration operand of
three seconds. The inner action has a completion limit of one with the
alternate restart byte clear. Native code resets the counter on start
(`2f8da5`), increments on completion (`2f9743`), and restarts only for a
count below the limit or a nonzero alternate byte (`2f974b` through `2f9768`).
The outer action has both bytes clear. The range latch blocks another start
while position stays high, so this local chain has one constructor opportunity
per qualifying range entry. A separate encounter driver could still change
the device position. This evidence leaves the number of successful native
allocations and their actual wall-clock cadence open.

Requesting target `1` can enter the active range. Requesting target `0` gives
the previous placement an inactive destination so it can exit and clear its
range latch. A normal trace must confirm motion settling.

`roi_raid_vosik_dispenser_activation.py` consumes the normalized 56578 ELF,
the extracted Vosik device/graph tags and the released
`roi-raid-vosik-device-targets.json.gz` and `roi-raid-vosik-dispenser-source.json.gz`.
The image SHA-256 and component, graph, instruction and placement evidence are
in [the activation contract](roi-raid-vosik-dispenser-activation.json). The
[mutation results](roi-raid-vosik-dispenser-activation-validation.json) reject
changes to the exported component linkage, position property, range, input,
both kinds of completion restart, the outer limit and the spawned asset.

The projector uses the existing `encounter.activate/vosik-charges` capability.
A command binds to a durable plan through its exact publication deadline and
the current nest-boss encounter epoch and batch. A plan selects one location
per lane using a round-robin rotation of the installed placements. Rotation
is reconstructed server policy. F22 target authority goes to those three
placements and the six remaining placements receive target zero. A prepared
publication keeps its original bytes and controller revision after a transport
failure, including retry after its preparation deadline. Scene occurrence,
bubble reference, load epoch, admission, connection and map simulation
ownership still apply. Fireteam outbox delivery selects the one current
simulator for the whole cohort and keeps its receipt for every facade. If the
simulator changes, an uncertain original write retires without sending a
second activation. A later plan explicitly writes all nine targets on its own
simulator. A fresh batch needs independent qualification that its reused
placements settled out of the active range, including applied revisions from
that simulator after a handoff.

The offline writer test decodes the actual F22 authority records and checks
endpoint polarity, controller revisions, frozen retry across the deadline and
retirement after scene occurrence or map simulator ownership changes. For a
native check, retain the outbound F22 authority and corresponding inbound C06
for slots 37–45 in the same Current 192, load epoch, admission and map simulator.
The existing `deviceControllerMotionSenseData` decoder names optional field 0
`motionCurrent` and optional field 1 `appliedRevision`. Compare these with each
emitted target and revision, including the settled zero before reusing a
placement. Preserve the original `817ebbfa` allocation independently, then its
logical owner and any impact on Vosik in the same qualified player life. Device
publication carries no sensed value or credit for those events.
