# Winter's Run lower01 placement

The ordinary arena's `sq_lower01` has an authored lower-floor placement region.
Its low native positions are not a routing or assistance anomaly merely because
policy7's firing areas are higher. The complete source and bounded native joins
are in
`captures/ps3/analysis/20261009-winter-reinforcement-review/lower01-authored-placement-contract.json`
and the adjacent `lower01-authored-placement-native.txt`.

Squad definition `80fec4e9` contains one `80801465` record (144 bytes), in the
array at root+2c/+30. The record begins at file offset2640 (`0xa50`), with
position/radius `(-599.848145,1044.136963,1.85,3)` and axis/extent `(0,0,1,2)`.
All nine authored member alternatives use local-zero placement transforms.
Their `80801333` and `80802b15` overrides supply AI identity and named choices;
they do not supply a different world-space anchor.

Native00245210 registers the region array at stride144, stores its list head in
squad runtime+338, and installs each definition reference through001640c4.
00246404 filters that list by its match hash and native flags;00246540 ranks
fitness.001640f0 builds a cached spatial-point list, and00164a1c emits points
through00164c70/0019e3a8 or a cached fallback. Raw `lvlx` instructions that the
static decoder does not support remain explicit; no substituted instruction
semantics are used for the claim.

The separate AI route remains selector9/attachment7, referencing sets129–132
and high firing areas81/78/79/82/85. This audit establishes a separate authored
placement path. It does not establish that later combat movement must stay
inside those areas, nor that it is unrestricted.

The pre-assist fixture
`captures/rpcs3/analysis/20261009-strike-trials/winter/fresh7-reinforcement-preassist-routing-and-pools.json`
shows the lower cluster before enemy preconditioning, after one disclosed rifle
input. The later guarded read in
`captures/rpcs3/analysis/20261009-strike-trials/winter/fresh7-lower01-current-placement-inputs.json`
retains generation2, match hash811c9dc5 and optional reference
`811c9dc5/ff00ffff`. Native00155f60 classifies that reference as absent; the
current path therefore uses its own registered region. All five sampled current
entity parent handles areffffffff. These are current observations, not the
first allocation transform or selected-point receipt.

The nearby circular-door candidate has a local proximity-driven device
component, independently of the squad placement. Entity `8100d2ae` wires
component9 (`8100d2af`, runtime `80802635`) to device input `808007d5` on
`808c8f6f`. Native00cc2c98 calls00cc2a74: its authored enable byte is true,
query radius is3, and no alternate query-volume reference is present. The query
accepts unit kinds9/12 whose queried death bit is clear. Presence requests device
target1 and refreshes a native hold counter from authored value2; absence can
request target0 after that counter expires. The conversion uses the native
clock scale, so this is not an observed two-second delay or host-time cadence.

The query center comes through a bound position provider with a nonzero authored
offset. The map anchor alone is therefore insufficient for an exact proximity
test. Device requests also require a bitmap check and native scalar conditions
(`runtime+78 > 0.999`, `runtime+2d8 <= 0.001`). Exact live instance, transformed
query center, accepted target and geometric open/closed polarity remain
unverified. Source spans, GUID/registry/method joins and the four verified
compressed-block extents are preserved in
`captures/ps3/analysis/20261009-winter-door/winters-run-arena-door-proximity-contract.json`
and its adjacent native text. No direct spawn-to-door action was recovered in
the bounded lower01 placement path; this is not a universal absence claim.

Matching an NPC placement region does not prove player floor support, an
open-door requirement, hit acceptance, targetability or immunity. The soul coffin at
`(-570.129211,1068.235596,2.699881)` is distinct from the nearby map candidates at
`(-607.957031,1059.784790,1.629869)`, as preserved in
`captures/ps3/analysis/20261009-winter-door/winters-run-arena-coffin-placement.json`.
The next bounded native check should qualify the exact local door and its
position/target during ordinary purposeful approach, before changing server
policy. No server routing, sensor, actor position or door state was changed by
this audit.
