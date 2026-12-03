# Wrath Foundry native admission route

This is the measured menu route from the isolated shadPS4 trial, at 1280×720.
It is not an accepted Foundry gameplay route or a player landing definition.
The owning worker must substitute only its own container/profile. Do not send
input to another worker's client. Current evidence and build/fixture hashes are
in `progress_logs/ps4-port/roi-raid.md` and
`progress_logs/ps4-port/roi-raid-foundry-native-build.json`.

The trial uses the existing scoped `docker exec CLIENT wtype`/`grim` control
surface. Every wtype invocation starts with `-s 700`. Mappings are Cross=n,
Circle=b, Square=v, Triangle=c; w/a/s/d move the left stick, i/j/k/l the camera.
Screenshots are `docker exec CLIENT grim /trial/NAME.png`.

1. Run the existing private `runs/drivestart LABEL` title/sign-in helper. Wait
   for native `character:signin`, then inspect character select. From a centered
   cursor, right 450 ms, up 80 ms, wait 250 ms, Cross 170 ms selects the retained Hunter.
2. After the orbit transition, inspect any returning-character popup. The
   prepared profile showed Venus then Mars; Cross 170 ms, wait 700 ms, Cross 170 ms
   dismisses that measured pair. Do not reuse those presses against an unknown
   screen.
3. From centered orbit, left 700 ms, down 300 ms reaches Set Destination. Cross 170 ms
   opens the solar map. From its centered cursor, down 390 ms and Cross 170 ms opens
   Earth. Confirm the map before further input.
4. Wrath's source map point is (1169,543), relative to Iron Temple (1357,636):
  188 left and 93 up in unscaled map coordinates. The locked Wrath icon is a blue
   hexagon. The purple triangle over the golden Temple is its quest marker.
   Cursor movement also pans the map, so use these relative anchors instead of
   treating screen coordinates as fixed.
5. In the measured default Earth frame, right 330 ms then up 200 ms hovered The
   Walls Come Down next to the raid. A further right 120 ms hovered Wrath. Confirm
   the exact tooltip text before Cross. The initial observed tooltip was Level 42
   Raid, recommended Light 370, Requirements Not Met.
6. On this trial, Cross opened a PlayStation Plus upgrade prompt. Circle 170 ms
   cancelled it. Purchase was not selected. Source-qualified main quest terminal
   state/native baseline closed visibility, while the platform Plus callback
   remained the next launch boundary. No raid world admission was accepted.

The four selected beacon and three station coordinates are retained as authored
navigation targets by the existing encounter export. Their transforms and
heights do not establish safe player floor. Read the owned native player pose
with `tools/ps4/player_position.py` after actual world admission, qualify any
landing and traverse contact volumes with ordinary movement. A screenshot,
source coordinate or sent input alone does not establish collection or deposit.


The later2026-12-01 private-network feature comparison clears the Plus gate
through an authenticated expiring provider decision and actual native account
field12 raw3. At Light300, the tooltip instead says Requires Better Gear and
Select leaves the map. The next trial equips the source-computed base50/
quality100 fixture, Store-derived Light400, via ordinary grant/equip APIs.
Verify native item and character display before claiming that prerequisite.
This addendum supersedes only the current Plus blocker, not the first observed
negative above, and still claims no Foundry contact or encounter completion.


The later Light400 native check accepts400 Attack and400 Defense tooltips and
normal Wrath's green LAUNCH pane. From the measured launch pane's centered
cursor, right800ms/down350ms/Cross170ms presses LAUNCH. The first trial then
failed server startup dispatch before the opening, so logged in_world alone is
not accepted world play. Require a rendered body, owned pose/movement and
committed source observations after the corrected startup build before driving
the Foundry. See `progress_logs/ps4-port/roi-raid-native-first-load.json`.


Accepted native opening guidance on the corrected startup build:

- Guarded initial player pose is approximately(422.09,-182.33,11.32). Actual
  ordinary respawn returns to the same platform. Jump the visible railing and
  walk down to the snowy approach; a measured lower pose is(430.84,-192.94,4.63).
- Walk around the snow-covered car and the first generator, using screenshots
  after bounded bursts. Accepted approach points are(446.73,-199.90,4.60),
  (455.88,-206.35,4.34), then(461.70,-207.18,4.58).
- Approach the crates near(475.71,-209.22,4.83). A single jump stalls at the
  box; a genuine double-jump crosses to(484.51,-212.83,7.46). Traverse toward
  source beacon33(490.51,-211.62,6.90). A nearby double-jump at measured
  player(490.27,-213.82,8.31) produces Voltage Rising0:14.
- This is measured visual guidance, not a fixed input macro or a teleport
  landing contract. The source position is a contact target. Continue using
  the owned build/body guards and actual geometry; do not feed these Orbis
  points into the PS3 RPCS3 route writer.

The accepted episode returns to orbit normally and has no station charge,
encounter completion or raid award. Its native buff reaching0:00 does not
produce a qualified server expiry receipt.

The alternate private draw5/17/31/34 has a measured three-contact route. From
the lower approach near(468,-207), ordinary travel around the northern side
reaches(492.38,-216.41,3.68) after the actual17 contact. Southward movement
reaches(484.11,-228.85,3.39) and genuine5 contact. Eastward travel passes34 and
shows Voltage Rising x3 before reaching(526.44,-242.54,4.14). These positions
are observations, not a safe landing or fixed camera contract; the increasing
native movement speed changes displacement. The attempted southern approach
to31 is blocked by the raised structure, and its western alternative remains
unaccepted. See `roi-raid-native-authored-draw-observation.json`. Native17's
successor18 is an authored contact target near(514.58,-241.93,2.93); no contact
or landing there is claimed yet. Four-stack timing and station use still need
a genuine native control.

2026-12-01 control erratum: some historical long batches yielded a still-running
exec session before a pose was sampled. Treat their listed positions as actual
observations, not completed-batch timing or heading calibration. Await every
input process exit before a dependent command, and hold the owning controller
lease. The later timed four-contact route was aborted after a mismatched start
and produced no contacts/use. Recalibrate with the guarded route helper before
reusing a macro; no movement write or completion counter may replace that work.

Later native controls qualify actual contacts5→17→34→replacement18 with the
expiry punishment active. The observed northern approach through
(510.31,-231.99,3.45) reaches18 near(514.87,-241.07,3.06). Ordinary travel then
reaches the right station at(538.09,-212.72,2.17), but that attempt expires during
Square and emits no107. These are measured contact/floor observations; no timely
deposit or generator credit is established by that sequence.

Use the guarded read-only `tools/ps4/camera_observe.py PID --body HEX` for the
actual near-body view basis before movement. It is now qualified on this
Foundry build. Short look durations vary with native advancement, so measure
the resulting yaw instead of assuming a fixed degrees-per-millisecond value.
Reject wrong-body/build or unsupported camera origin. A coherent-read retry
must acquire a fresh complete observation; it cannot reuse a failed sample.

The later016 and018 controls accept all four contacts and timely ordinary
Square. The reliable station approach goes west/north around the obstruction:
measured intermediate points include(519.78,-231.96,3.09),
(519.60,-228.09,3.41), (522.57,-222.68,3.38),
(527.41,-224.76,2.64), (528.15,-223.31,2.63),
(532.56,-213.03,2.31), then(537.86,-213.89,2.19).
These are actual walked floor points, not teleport destinations. The direct
45-degree diagonal collided near(526.80,-230.19); stop on zero progress and
use the measured corridor rather than repeating that direction. Native view
was approximately67–75degrees through this corridor, with fresh guarded reads
between acknowledged pulses and ordinary sprint on forward movement.

At the final foot point, face the actual interaction near(535.665,-210.538)
using measured short looks. A normal2000ms Square produces107 only with the
source-qualified maximum charge. The native singleton query must still resolve
within its original1200ms window after restoring all Eater leases; arrival in
the station volume alone is insufficient. Episode018 earns the first right
station quarter and actual device feedback settles at0.25. See
`progress_logs/ps4-port/roi-raid-native-station-quarter-observation.json`.
The successful private acknowledged-input journal/driver is retained under
`roi-raid/foundry-native/guarded-station-quarter-018.{py,jsonl}` on the approved
lab host. Its process, Current, admission, socket, focus, body, camera and
collision guards are mandatory; no fixed initial heading is assumed.

2026-12-02 UTC asset-fixture navigation: the separately named no-encounter-AI
fixture `472acc…` measures the other two ordinary approaches with acknowledged
input, current-body/scene/socket/focus guards, and fresh camera reads. Player
maximum-stat assistance was initially100x and restored when native stats reset;
no position or encounter-input writes were used. These are floor/navigation
observations, not charged-use or cooperative-combat acceptance. Exact private
action journals are normalized in
`progress_logs/ps4-port/roi-raid-native-other-station-routes.json.gz`.

From the entrance floor(430.61,-190.91,4.70), the left approach passes
(445.38,-200.12,4.79), (455.32,-207.60,4.35),
(462.08,-207.88,4.63), (462.05,-211.45,4.30), and ends
(465.93,-216.49,4.85) inside F58volume124/F22station69. Its actual interaction
anchor is(465.356,-211.513,5.525), not the differently ordered F4spark.
The final floor point does not itself prove use eligibility or a charge delivery.

For the bottom station, the direct western line hits a real wall near
(462.57,-238.12,4.20). Stop there; the measured detour goes east to
(473.84,-238.19,3.85), then(474.35,-250.72,3.60),
(474.92,-261.36,3.15), (470.12,-274.90,2.62),
and(464.74,-282.52,2.95), inside F58volume126/F22station71. The actual
interaction anchor is(461.213,-280.773,5.525). No beacon retired during these
left/bottom measurements and the three generator counters stayed zero.
Avoid cutting the return corner through(483.85,-227.26): it contacts beacon5,
and the later native Voltage death remains effective with encounter AI disabled.

2026-12-02 normal-AI continuation adds a southern route. From the west,
(480.13,-234.83,3.47) to(479.09,-244.56,2.91) is ordinary floor, while the
following eastward line stops near(480.21,-247.04,3.88). A jump there is also
blocked below the upper structure. Use the previously walked lane through
(475.13,-251.08,3.33) and(474.24,-261.48,3.16). An eastern crossing stops on
actual displacement, is resampled, then a fresh ordinary approach from
(480.69,-258.61,2.54) reaches genuine source31 contact at
(489.07,-258.08,3.07). Its southwestern exit passes
(476.37,-261.46,3.36),(469.57,-274.97,2.61), then the bottom station foot
(464.70,-282.21,2.93). These are measured native observations under normal AI;
they are not teleport landings or four-stack timing guarantees. The one-contact
run expires before Square and supplies no interaction negative or generator credit.

An ordinary forward/double-jump on the western floor reaches feetZ8.612 from
4.723. The direct jump beneath source19 is limited by geometry below that
beacon and earns no contact. Do not treat an authored upper position as reachable
from the lower floor, or repeat a blocked jump without changing the approach.
A stationary turn at the same foot makes the world behind visible; a dark
forward view alone does not diagnose a renderer stall.
