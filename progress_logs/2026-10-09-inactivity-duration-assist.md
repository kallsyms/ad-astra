# 2026-10-09: bounded native inactivity duration assistance

Repeated native idle exits during research and trace interruptions motivated a
separate opt-in diagnostic tool. The user authorized diagnostic cheats; this
changes no production server policy or mission progression.

The retained native watchdog source establishes a millisecond duration at
configuration `*(01a1d2e4)+30e0`, selected from `+94/+98/+9c` by the effective
gameplay substate. At `0035ebf8/0035ec08/0035ec18`, `lwz` reads one 32-bit word;
the following `extsw` sign-extends it. `0035ec38` rejects zero and `0035ec40`
compares the native unsigned 64-bit inactivity age directly. There is no
duration multiplication on this path. The new value, 43,200,000ms (12 hours),
fits below `2^31` and preserves its positive value through that conversion.

The new `tools/rpcs3_inactivity_assist.py` reuses the existing read-only probe
without changing it. It accepts only an observed 900,000ms selected duration,
writes only that field once, and durably journals the plan before the PINE
write. PID/starttime, PINE peer, executable/opcodes, active requested user,
stage, configuration roots and timer values are guarded. A process-wide flock
excludes another duration assist without claiming controller ownership.

The helper attempts conditional restoration at its bounded deadline or on
SIGINT/SIGTERM. A changed process, configuration, sibling policy value or
unrelated selected value prevents a write. Restoration can still occur after
leaving gameplay, provided the same configuration instance remains observed.
A lost write reply retains an explicit uncertain-application record and never
retries installation; the saved plan can support a later guarded restore.

This configuration is shared by the guest process, rather than one guardian.
It changes an inactivity duration relative to the existing combined input
timestamp. It does not create a new timestamp, repair a simulation stall or
reverse an already begun return-to-orbit. Useful real gameplay inputs remain
required. SIGKILL, host loss or refused restoration may leave the extension
until an explicit valid restore or guest restart. Read/check/write is not a
CPU-atomic transaction; no stronger configuration incarnation claim is made.

Independent field, opcode and type evidence, test/source hashes and limits are
retained under
`captures/rpcs3/analysis/20261009-client-inactivity-duration/`.
Offline tests cover refusals, lifetime replacement, concurrent helper locking,
journal failure, uncertain applied/unapplied writes, external policy changes,
actual CLI timeout and stage-exit restoration. Native application/restoration
qualification remains pending and is delegated to one live trial owner.

## First native qualification and config-only maintenance correction

Dread observed a verified install followed by an immediate conditional restore
when the original maintenance probe saw a native clock-ready transition from
0 to 1 during its observation. Its independent during snapshot occurred after
restoration and showed 900,000ms, so application/restoration qualification was
not complete. The original source hashes and compact partial journal remain
under the duration evidence directory.

Maintenance now checks the unchanged process/build/opcodes/roots/configuration,
active user, stage and effective substate directly, without sampling clocks or
input buffers. Initial installation still uses the unchanged strict probe.
A real CLI regression proves a clock-ready transition leaves the extended
configuration owned until timeout/restoration; other regressions reject real
policy, opcode or process changes. A fresh native qualification is required.

## Native application and conditional restoration qualified

Dread qualified unchanged helper49fe80a15d13b176134be00118b351e0581c8e3d9b6674460086b7c03078a3d3
in one sequential 30s install. Independent before/during/after probes reported
900000, 43200000 and 900000 respectively; all probe exits and the helper exit
were zero. PID35/start922500832 and config root1610623568 remained unchanged.
The journal retains planned/write-call-returned/applied and restore-planned/
restored events, while the sole controller performed genuine tank attacks,
reloads and paired strafe. No input was sent by this helper.

The full compact receipt is
`captures/rpcs3/analysis/20261009-dreadnaught-trials/shield-inactivity-duration-native-qualification.json`
(45a9f5bed162b4589cf7133fabb9e1c85c4841fd73e1d23a625416644dfc8d78).
The earlier clock-ready partial qualification remains preserved. This qualifies
application, same-session gameplay continuity and conditional restoration;
long-term prevention and repair of an already pending idle exit remain unproved.
This documentation update follows the immutable cohort snapshot and does not
change its diagnostic helper source.
