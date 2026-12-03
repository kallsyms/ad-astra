# Foundry beacon 19 northwest return screen — December 2, 2026 UTC

The direct walking chord from `(492.000, −240.000, 9.382)` to the northwest
takeoff at `(484.500, −239.250, 8.447)` loses the upper floor. At
`(486.079, −239.408)`, the interpolated foot was at z8.644. The only
qualifying floor was z3.219, source instance16 and tag `817e849a`, about
5.425m below the interpolated foot. The omitted-shape fences cleared this
chord. Beacon 19 was treated as retired for the route check.

None of 16 targeted alternatives with at most two turns passed. The known
terminal chord from `(486.000, −240.750, 8.545)` passed the earlier lateral
walking screen, but the expanded ring hit instance611 at the +0.10m foot
probe near `(486.259, −240.709, 8.642)`. The final 1.118m chord from
`(485.000, −240.250, 8.496)` to the northwest takeoff passed the expanded
screen. No tested connector from beacon 19 qualified a shorter route to
that point.

The screen reused `entry-Foundry.npz`, `nav.py`, and `qualify_routes.py`
from the private collision extraction. Its mesh SHA-256
`8df6f57d0e674b45124efc035549dc207062ee4b9d8b48eca605eb73f5a3ad7f`
matches the [Foundry route receipt](roi-foundry-route-support.json).
Floor samples were at most 0.20m apart, with center and sixteen directions
at 0.30m radius tested at heights +0.10m, +0.45m, +1.35m and +1.65m. The
same three omitted-shape fences stayed active. No controller action or
runtime change was made.
