# Plaguelands Rocketyard to Foundry, 2026-12-02 UTC

The Hunter earned the dead-Vandal scan and the Rocketyard exit trigger, then
stopped on the lower floor at approximately `(371.22,−193.98,6.859)`.
The native primary still reported Current112 while requesting 168 under
`58d91a3a`. Installed destination table `817da003` records that hash in
connection row 79, shared by map 14 and map 21. The normal stage waits for
Foundry's resource-owned entry trigger. The Rocketyard stage has no qualified
device-controller gate.

The independently decoded Map 14 and Map 21 compounds return the same near
obstruction on the straight east line. Static assets `817e9193` and
`817e9192` intersect the ray around x371.85–372.00. Asset `817e94ba`
adds another obstruction farther east. Acquiring the neighboring scene does
not remove those shared mesh instances. At the first failed jump position
`(369.93,−192.95,6.859)`, the overhead deck `817e94c1` is at z10.189.

The outer lip at `(368.50,−193.50,6.859)` has a full 0.4 m floor ring.
The modeled path retreats from the lower cap, rises at that position until
feet reach z10.90, crosses east to `(371.00,−193.50,10.80)`, and descends
onto `(371.80,−193.50,10.23)`. Rays at heights 0.15, 0.55, 1.00, 1.55
and 1.70 and lateral offsets −0.30, 0 and +0.30 were clear on each leg.
This is a clearance test. It does not estimate the input timing or promise
that this Guardian can sustain the required rise and horizontal speed.

The upper route is continuously sampled in both compounds, at 0.85 m
spacing with 0.25 m lateral rays and a 0.79 m step limit. It reaches actual
Foundry entry trigger `9d3694b6:F29:23`.

| Location | X | Y | Support Z |
| --- | ---: | ---: | ---: |
| Upper deck near landing | 371.80 | −193.50 | 10.23 |
| Approach to corner | 373.15 | −193.80 | 10.26 |
| Outer bend | 378.25 | −188.70 | 10.30 |
| Turn southeast | 380.80 | −188.70 | 10.35 |
| Stair approach | 383.35 | −191.25 | 10.80 |
| First stair turn | 384.20 | −191.25 | 11.29 |
| Next stair tread | 384.20 | −192.10 | 11.78 |
| Next stair turn | 385.05 | −192.10 | 12.28 |
| Final rise | 385.05 | −192.95 | 12.78 |
| Upper corridor | 385.90 | −193.80 | 13.26 |
| Before entry trigger | 388.45 | −196.35 | 13.26 |
| Inside the entry polygon | 389.30 | −198.05 | 13.28–13.40 |

The ordinary retail recording leaves the grated scan area, passes the
glowing SIVA growth, enters a dark opening in the structure and ascends a
straight stair flight. The footage does not fix the world coordinates of
the first climb. [Retail recording](https://open.video/@jasonsvideogamessource-com/v/destiny-rise-of-iron-the-plaguelands-scan-dead-vandel-push-into-rocktyard-lords-watch-combat)

The static route samples are in
`epyc2:~/d1-ps4-lab/roi-titan-preflight/plague-foundry/upper-deck-search.json`
at SHA-256 `00dfccdad1abcff62de640f94f68f40050e7128b99421c504b2846c0624e997c`.
The Map 14 mesh SHA-256 is
`67a86c3d3df04f9f27ec99642fbceacb92d470ccbc34a77cba1bab6c7a784aed`.
The Map 21 mesh SHA-256 is
`d763e1acf54a5ee81230bd977f21fe2f89eece2c125825735b1c50e7c9aadd9c`.

## Refined lower passage

A 0.35 m grid resolved the lower passage around the south end of the
obstruction. The two meshes return identical 25-point paths when limited
to upward-facing support. The passage is narrow. The sweep uses 0.12 m
lateral rays. Its largest modeled rise is 0.817 m, so an ordinary short
hop may be needed at the first treads.

| Turn | X | Y | Support Z |
| --- | ---: | ---: | ---: |
| Approach south along the wall | 371.00 | −194.25 | 6.859 |
| First tread approach | 371.35 | −194.60 | 6.859 |
| First rise | 371.35 | −194.95 | 7.676 |
| Second rise | 371.70 | −195.30 | 8.460 |
| Turn at the outer shelf | 372.05 | −195.65 | 8.524 |
| Wrap southwest | 372.05 | −196.00 | 8.189 |
| Wrap below the next rise | 371.35 | −196.35 | 8.365 |
| Lower stair | 371.00 | −196.70 | 8.911 |
| Upper stair | 370.65 | −196.70 | 9.462 |
| Turn northeast | 371.00 | −197.05 | 9.803 |
| Deck entry | 371.35 | −196.70 | 10.160 |
| Deck floor | 373.45 | −193.55 | 10.264 |

The full sequence is `fine-ground-entry-upward.json` in the same private
directory at SHA-256
`c0d1845aeb5be2d1a6ec067fad366350fe5de86073cac402f8389d44cff27e2a`.
