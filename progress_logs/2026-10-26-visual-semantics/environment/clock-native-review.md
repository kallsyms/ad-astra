# Hot S01 timestamp comparison — 2026-10-26

All eleven controls below were **hot updates within one existing Tower
lifetime**, under Current 24. They do not test fresh initialization. The native
retained timestamp adopted every actual outgoing value, with no changed body
bits outside that field. The bounded images do not demonstrate a reversible
gross sky/lighting phase change. **Day/night meaning remains inconclusive.**

The semantic case is `ENV.FIELD.GlobalActivityState.WorldServerTime`.
`clock-wire-proof.json` independently locates the timestamp after the actual
variable map at bit 1055 of each S01 body of 236 bytes. It joins actual trace contexts
to requested values and native retained reads. The eleven cases have zero
changed bits outside the 64-bit timestamp span relative to the original body.

| Control | Wire/native retained value |
| --- | ---: |
| Original | 1793065453 |
| +1 second | 1793065454 |
| +60 seconds | 1793065513 |
| +6 hours | 1793087053 |
| +12 hours | 1793108653 |
| −6 hours | 1793043853 |
| Each of five individual reversions | 1793065453 |

The producer's unit is Unix seconds. The native observation is deliberately
reported as a raw u64 at the actual selected-account `core + 0x55D0`. It follows the
native slot/handle/wrapper route, with readiness and process/code guards; it is
not an arbitrary memory match. This verifies delivery and retained storage,
not a renderer read or a conversion into the separate activity clock.

The same owned actor/root, following-camera output, seed 4,010,596,451, instance
IDs and both active world-controller clock offsets stayed fixed throughout.
Every intervention used the actual writer's Current/epoch/admission/occurrence
guard. The retained server S01/cache remained original. Four untouched samples
over 30 seconds precede the interventions; the separate camera-angle receipt
does not substitute for these controls.

The native millisecond current-clock cache was available at two observations:
717539 ms in the +60 case and 934339 ms in a later reverted case. The other samples
correctly leave current time unavailable when the native cache-ready flag is 0;
the TLS fallback is not recovered through PINE. These are not paired conversion
samples, and no host timestamp substitutes for a native clock. The signed
controller offsets retain their independently established millisecond units.
No source type, serializer unit or stored column was renamed.

The view shows a nighttime sky without a visible sun. Intermittent horizontal
raster artifacts and unstable brightness on some surfaces limit fine color and
shadow comparisons. The original PNGs, both compact review panels and all raw
wire/state observations are retained on the owned NAS evidence path; hashes are
in `clock-evidence-hashes.json`. No claim is made that initialization cannot
anchor daylight from this value, or that a constructor-only consumer does not
exist. The final renderer consumer and initialization sensitivity remain open.

The final control restored the original value in native storage. The override
fixture was then archived and removed before the Tower boundary experiment.
The owned game/server were subsequently stopped and their DB preserved. Current
experiments use a different DB/trace directory.

Evidence: `clock-aba-first.json`, `clock-large-contrasts.json`,
`clock-wire-proof.json`, `clock-evidence-hashes.json`, `live-v3-trial-binding.json`
and the private source/test/driver artifacts. The original v2 pretransport
refusal remains separately recorded and is excluded from these eleven results.
