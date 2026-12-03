# 2026-12-02 UTC — Foundry southern ascent and left station

The installed Map 21 collision export supports a route from the southern
slope to the upper deck, then around active beacon 19 to the left station.
The [machine-readable receipt](roi-foundry-route-support.json) records the
waypoints, blocked cases and clearance checks. This pass used the previously
qualified `817e83b4` descriptor and `817e843c` compound and retained all three
source-shape fences. [Foundry collision provenance](roi-raid-foundry-surface-route.md)

## Southern slope

The existing right-station approach and connectors passed the same source
walking screen. The measured Hunter route then uses steps near
`(528.55,−237.31,2.73)`, `(531.48,−241.70,3.39)`,
`(535.37,−241.21,4.30)` and `(533.83,−245.35,5.69)`.
[Native Hunter route](roi-raid-native-upper-beacon35-route.json.gz)

From that last step, or from the observed slide near
`(532.51,−243.58,4.63)`, a source-screened walk reaches the ridge.

| Action | Source floor xyz |
| --- | --- |
| Approach uphill | `(532.65,−246.75,6.381)` |
| Walk west for 1.10m horizontal | `(531.55,−246.75,7.119)` |
| Walk northwest to the ridge | `(529.00,−245.00,8.635)` |

The west chord gains 0.738m. It is the shortest turn and warrants ordinary
walking with a settled pose check. A second, more tightly turned set in the
receipt uses a 0.50m west chord. Both options were screened at 0.20m intervals
with 0.30m lateral clearance and retain more than 7.86m centerline separation
from the observed beacon 35. The known lower floor
`(531.25,−247.02,6.948)` also connects directly to the ridge over a rising
3.024m horizontal chord.

## Ridge Lift

Both original ascent arcs from the southern step through the historical lower
landing hit the slope shoulder at the first +0.10m foot ray. The installed
mesh instead supports a staged Lift from `(529.00,−245.00,8.635)` to
`(526.00,−248.20,9.415)`. The horizontal chord is 4.386m at yaw −133.15° and
stays at least 7.106m from beacon 35.

The vertical rise, horizontal translation and vertical descent each passed
at nine tested rises from +4.40m to +6.25m, including the observed Titan lower
bound of +5.58m. The screen covered the center and sixteen directions on a
0.30m ring at +0.10m, +0.45m, +1.35m and +1.65m. A separate vertical column
check at 56 points along the translation chord was clear from z13.135 to
z16.535, covering those tested foot heights and offsets. Direct parabolas at
4.40m, 5.58m and 6.25m passed. The lower 1.27m through 3.40m peak tests met the
intervening rock.

The ridge stand needs a precise approach. The exact y−245.00 stand at x529.00
passed, while y±0.15 met the original low shoulder screen on nearby slopes.
The geometric checks support waiting for vertical rise before translating.
The Titan's actual apex, steering and landing remain native checks.

## Upper deck to left station

The upper landing connects to `(516.00,−250.50,9.358)` while staying at least
6.464m from beacon 35. From that upper-20 floor, follow the source route below.

```text
(516.00,−250.50,9.358) → (496.50,−243.00,9.078)
→ (492.00,−245.25,9.061) → (486.75,−244.50,8.901)
→ (485.25,−242.25,8.888) → (486.00,−240.75,8.545)
→ (484.50,−239.25,8.447) [takeoff]
→ (481.02,−235.47,3.495) [21-side landing]
→ (480.00,−230.25,3.766) → (467.25,−213.00,4.694)
```

The raised walking route stays 4.486m from the supplied beacon 19 position.
The descent and lower path stay 7.574m and 11.977m away respectively. The
descending jump passed the previously screened 1.20m rise envelope. The left
staging floor faces the station near `(465.51,−211.50,5.48)`. These are
source-screened rehearsal conditions. Actual traversal and the left prompt
require native witnesses.

## 2026-12-02 UTC — Titan slope crossover

The Titan walked the preceding steps, reached `(532.463,−246.705,6.503)` and
then slid back during the short westward chord. A single ordinary Cross +
forward input rose about 1.27m, moved only about 0.36m horizontally and slid
back. Walking directly from the known lower floor toward the ridge also
stopped at `(530.603,−246.843,7.008)`. The collision screen establishes floor
support in this area. These actions establish the limits of ordinary walking.

The earlier Hunter's measured Lift ascent from
`(532.566,−245.945,5.893)` contacts the conservative 0.30m ring twice at the
+0.10m foot ray on source instance 23. The Hunter nevertheless landed at
`(531.249,−247.017,6.918)`. The descent interval lacks intermediate samples.
A hypothetical straight descent chord crosses instance 1988. The Titan then
used ordinary W for 2000ms with two 170ms Cross presses separated by 1000ms.
The body settled at `(532.007,−247.909,7.215)` and walked to
`(531.283,−247.060,6.974)`. The Titan controller retained this independent
evidence in `lower-lift-017` and the following ordinary movement journal.
The staged route samples and conservative contact locations remain in the
private `roi-assists/foundry-route-support/short-crossover-native-offsets-private.json`
on the geometry host. [Native Hunter trajectory](roi-raid-native-upper-beacon35-route.json.gz)
