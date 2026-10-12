# Shield Brothers source approach

Ordinary291 starts in Mausoleum Current152/map19. Its resource0 joins
`8129e7fa → 8129e80f → 8129e803 → 8129e81a`. The player-spawn placement
is identity; row272/group `c436889c` is
`(25.050182, 69.247833, 31.463875)` inside the Cabal ship approach.

One RPCS3 trial reached that exact row from the native initial area with the
unchanged Current152, ownership, physics and stationarity guards. The relocation
was217.5m, and an independent player/physics read retained the requested height,
camera4 and the same owner. This qualifies that single source-map landing.
The raw spawn bytes, compressed-package block hashes and compact native receipt
are in
`captures/ps3/analysis/20261009-strike-landings/shield-mausoleum-source-approach.json`.
It does not establish onward passage, Hold admission or mission completion.

Source group `47e80915` has rows near `(-4.6, 103.5, 30.8)` and recurs in
Hold Current96/map12 near `(42, 142, 28.3)`. That pairing is an approach hint;
the directed connection, trigger volume and door state are unproved. Use the
loaded source map and ordinary movement across any boundary. A Hold spawn must
not be used while only Current152 is loaded.

The same trial later committed Current152→96 by ordinary movement. Positions
`(29.705574,133.161026,30.610640)` and `(38.852306,140.343781,28.327143)`
remained in the source; the next leg reached
`(42.376755,138.206955,28.415377)` and admitted the Hold/tank phase. The compact
owner-backed observations are retained in the artifact above. This qualifies
that measured crossing without recovering the static connection-volume or door
polarity, and does not prove the tank encounter or strike completion.

The owner tried source row1376 once. Its strict settle check failed:
requestedZ30.761518, observed rootZ30.361845, with no retry. The later stationary
same-owner root observation remains separate from that failed route. It does not
authorize a height correction or qualify the47e80915 landing.

A separate source collision query reconstructed regular-convex instance2240,
import `i21`/shape `8129f7c9`, with an upward face centered at
`(-10.259861, 105.222782, 30.065061)` and0.755m XY edge clearance. Standing
clearance remains unqualified: external bounds from four other instances overlap
the sampled headroom band, and three compressed shapes reject the existing
supported decoder profile. Bounds overlap alone does not prove obstruction.
The query also excludes other triangle assets and map layers; this face is not
a qualified landing recommendation.

The source's `80800997 → 8129e816 → 8129e8f5` volume path remains unclassified.
Serialized shapes and their extent alone do not identify a portal or authorize
a door action. No controller, door state or mission policy was changed by the
static investigation.
