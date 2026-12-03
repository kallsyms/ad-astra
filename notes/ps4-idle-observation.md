# Orbis native inactivity departure

The independent `roi-walls-exit` run directly records the native client leaving
`activity:in_world` for `error.inactivity_timed_out`. Its prerequisite1 fails,
then cleanup and native session disband begin. Activity traffic continues up to
the activity socket closing at2026-12-02T05:10:19.902UTC, and the authenticated
main BAP connection continues ordinary keepalive requests/responses afterward.
This identifies the client inactivity check as the departure trigger; the
observed sequence supplies no server inactivity-kick or preceding transport
failure explanation.

The genuine SIVA scan completed at04:50:12.112UTC, frame1338/sequence34. The
departure followed1207.790seconds later. The owner reports ordinary movement,
look and actual jumps afterward, with no postscan fire/combat/ability/use and no
assists. Guarded camera/pose captures show the same body moving from
`(354.708,-540.505,8.272)` at05:09:55.924 to
`(360.716,-538.887,8.303)` at05:09:58.417, about21.5seconds before closure.
Thus real movement did not prevent this native inactivity exit. Actual jumps
mean the interval cannot be described as digital-button-free. Screenshot/pose
file times are capture times, not precise button-edge timestamps.

## Build 56578's input clocks

The installed Orbis build tracks per-user changes to a normalized digital
snapshot and to each stick's category. The digital snapshot includes button
and pressure values normalized to zero or one. The analog comparison uses
neutral and four non-neutral categories with hysteresis. In activity stage 36,
the updater chooses the earlier of the last digital and analog changes and
retains the later of that selection and the previous combined timestamp.
Other stages choose the newer input change before the same monotonic update.
The gameplay rule therefore depends on controller activity in both categories.

Prerequisite 1 in stage 36 compares stage elapsed and the age of the selected
user's combined timestamp against separate configuration fields. The ordinary
default fields are 60,000 ms and 900,000 ms. Other policy branches select
different configuration fields. A stage-36 failure supplies error 0x12, which
the client's reason table names `error.inactivity_timed_out`. The native
control flow and exact build provenance are in the
[source receipt](../progress_logs/ps4-port/roi-input-liveness.md). The
[independent PS3 analysis](client-errors-controller.md) also recovered the
earlier-of-two rule and measured all three clocks advancing during genuine
reload, stick and attack input.

A later Rocketyard episode adds a useful Orbis timing comparison. Two genuine
ADS scout shots ended at Unix1796194140.052, with native ammo15→13. The activity
stream ended at1796195039.966, about899.914seconds later. Genuine ordinary
movement occurred much more recently. In a later Hunter Plaguelands trial,
native C0E occurred 899.405 seconds after the last genuine Golden Gun R2
receipt and 3.274 seconds after the last measured position change. The seven
intervening input batches contained only W and K, which the accepted emulator
maps to left and right stick axes. Those controls supply no digital button
edge. These wall-time intervals include wrapper and transport delays. They
were measured independently of the guest clock variables.

During an ordinary route, verify the visible response to actual traversal
jumps, weapon use, reloads and objective interactions at gameplay milestones,
along with controller aim and movement. The
[read-only emulator observer](../tools/ps4/README.md#observe-the-emulators-pad-state)
records the raw button mask, stick axes, triggers, interception flag and
report timestamps. Its timestamps also advance while the pad is neutral.
A report sample cannot establish when the guest consumed it or when its
inactivity clocks advanced.

The compact receipt from the independent Walls run is
`progress_logs/ps4-port/roi-walls-idle-correlation.json`. It retains the private
console prefix hash and exact reason lines, payload-free BAP metadata, scan
provenance, pose captures and the explicit measurement limits. Original logs
remain on the private lab host.
