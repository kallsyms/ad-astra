# World/environment clock probe boundaries

No clock or environment semantic A/B trial has run. The first client stopped
at RPCN protocol mismatch before account login. This design separates the
specific field hypotheses and prevents a cache or clock-domain mistake from
becoming visual evidence.

## Four inputs that must remain distinct

| Input | Proven source/representation | Unproven edge |
| --- | --- | --- |
| S01 `GlobalActivityState.WorldServerTime` | Admission builder samples `InstanceTime.Unix()`, required u64; native decoded+520; stable per activity snapshot | No recovered renderer/solar-phase consumer. It may be bookkeeping, entropy or one of several initial environment inputs. |
| S02 `WorldGlobalsState.TickIntervalMilliseconds` | Required IEEE754 binary32; default100 milliseconds/tick, event18 installs world+14 | Duration/counter conversion does not prove daylight control. |
| S04 `ClockAnchorTicks` / S05 Sequence / scoreboard `Ticks,WorldID` | Signed anchor and elapsed ticks, u32 S05 simulation/publication sequence; native scoreboard resolves referenced world's interval | Clock-domain alignment and start/pause policy must be measured. Native reset/slice StartTick is independently sampled and must not be equated to S05 packet count. |
| Native shared instance seed and relative activity clock | Activity goal member8 has u32 random_seed; change-world seed flag selects explicit copy or local RNG. Activity clock is local monotonic milliseconds+signed millisecond offset, initialized to zero and synchronized to host | No served production field for these inputs; exact seed→sky mapping and transport timestamp stamping points remain unresolved. |

The static sink chain for S01 is decode00e2e54c→forward002fcddc→copy0092bfbc
→simulation event17→001d97d0→provider slot40→store001da7b0. The persistent
activity-client core copies the full658-byte state to core+50b0 and sets
core+50a8. Therefore the timestamp is at persistent core+55d0. This establishes
retention, not interpretation by the renderer. Read-only Ghidra is queued to
qualify a current core/seed/clock observation route; no debugger breakpoint or
guessed pointer will be used. Prior stopping breakpoints in this chain crashed
the custom emulator and are not a suitable baseline.

Independent exact-ELF disassembly subsequently establishes the activity clock
reader/offset units:00902b54→00106618→000bd3e0→sys_time_get_system_time at
010a3f74. The imported microseconds are divided by1,000 with the signed
multiply constant20c49ba5e353f7cf before low32 truncation/wrap extension.
`native-clock-static/` preserves the instruction extracts, boot import witness,
numeric controls and provenance. This narrows the units claim; it supplies no
renderer or sunlight witness. Global018bf56c supplies the six-controller array,
but its actual active world/seed still needs runtime ownership qualification.

## S01 timestamp controls

Use the original baseline first and qualify a loaded outdoor Tower floor,
actual owned camera mode/output, settled view, Current reference, activity
identity and normal input/traffic liveness. Keep one game process and one world
lifetime for the live-update comparison. Read the actual retained seed and
clock if a qualified accessor can be resolved; do not label an unknown owner
as a fixed seed.

Capture two unchanged baseline intervals before intervention. Then compare
timestamp `t`, `t+21600`, `t+43200`, `t-21600`, reverted `t`, with the same
actual camera output and short equal settling/observation windows. Retain
original screenshot frames and a short clip for each state, actual emitted
wire body, timestamp decode/span, world/lifetime identity and seed/clock
observations. Measure sun location and shadow endpoints against static world
geometry as well as sky/ground color. Clouds, autoexposure and activity-age
drift can change pixels without a solar-phase change.

Fresh-world initialization is a **separate** comparison. Holding the timestamp
across restarts does not hold a locally generated instance seed, and a fresh
seed/timing confound cannot qualify either a positive or negative timestamp
effect. If live S01 updates are retained but the renderer only reads at load,
a live no-effect result also cannot reject initial timestamp influence.

## Cache-aware private override

The serving path retains `towerBubbleState.global` and resends that cached
body (`selected_account_core.go:804/872`). Mutating only the admission builder
or `GlobalActivityState.Marshal` cannot guarantee a changed later S01 packet.
A private trial variant must intercept the final typed
`SelectedAccountResponse.Marshal` S01 body, parse it, change only
WorldServerTime, and serialize it coherently on **every** repeated copy.
Keep the variant exclusively in the independent private source extraction,
with a patch/hash provenance record and a per-trial override fixture. The
production tree receives no override flag, file reader or altered serializer.

The fixture writer must use atomic replacement; absence means original
behavior and malformed/unsupported fixtures fail closed. The wire mutator
must preserve every field/padding bit outside the timestamp. Its output is
transport-only diagnostic state: the original core snapshot can still retain
its admission timestamp. Record that distinction rather than claiming a
persistent-state change. The tracer must retain the actual transmitted body.

An independent bit verifier can locate the timestamp without assuming the
old Tower bit offset. Its fixed prefix is692 bits: three booleans, u64,
biased s32 bubble count,64 biased bytes,10-bit insertion, two u32s, bool and
6-bit variable count. For every variable, read32-bit key and1-bit value
presence; a present value has32-bit schema plus payload width1(bool),32(real
or integer),2(tier/aggression), or128(bytes16). Skip the following32-bit
variable-state hash and1-bit flag; the next64 bits are WorldServerTime.
Tower's historical13 bools give bit1583/0x62f, but the current generated map
may have a different count. Decode each original/mutated packet, require the
requested u64, and prove XOR differences are confined to that64-bit span.
Never edit the old aligned u32 at body+ca.

## Tick-interval controls

Do not combine timestamp and interval changes in one trial. Prefer coherent
private50ms/100ms/200ms source variants of `sensorClockTick`; the default S02
interval, S04 anchor, S05 advancement and timer conversions must use the same
variant. Independently sample native scene-clock progression and scoreboard
elapsed time against host wall time, and film an actual visible countdown.
The numerical tick rate should change while equivalent wall durations remain
equivalent. That is evidence for milliseconds-per-tick, not time of day.

A live S02-only interval rewrite while the server remains10Hz changes
interpolation between updates and can create incoherent clock motion. Such a
diagnostic, if needed, must be labelled explicitly and cannot establish a
production-duration policy or a daylight meaning.

## Acceptance and stopping conditions

The native timestamp/state must actually change before interpreting images.
Require a qualified camera/render owner, unchanged scene/world lifetime,
bounded input response and current gameplay traffic. An input/cache/ownership
failure ends the dependent sequence. Do not bypass a helper guard, restore an
uncertain write blindly, or continue a screenshot comparison after a load,
respawn, idle departure or auth deadline.

No visible difference with an unknown final consumer or uncontrolled seed is
**inconclusive**, not a verified name. The current defensible name remains a
world-server Unix-time snapshot. No daylight, weather, sun-angle or sky-preset
name should replace it without the missing native/visual witness.
