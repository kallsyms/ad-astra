# September 29: ownership publication uses the retained world clock

The Ishtar complete-window audit previously ran all subsequent inputs at virtual
time zero and restored only the greatest preceding S05 sequence. It now retains
that sequence floor while using the earlier S04 ClockAnchorTicks and its arrival
timestamp as a declared reconstructed clock origin. Subsequent client arrival
intervals advance virtual time. Neither the origin's sampling uncertainty nor
original server dispatch ordering is recovered by this model. Target outputs
never supply clock values or events.

For July28 target stream4, S04 anchor10 at1785267067.082173 precedes cutoff14258
at1785267070.646830; prior S05 floor16 is retained. C20 frame14262 and the complete
frame14269 input bundle (C11, C15, C16, C15) then run in original input order.
The existing per-request serving dispatcher still emits immediately; the audit
does not reinterpret equal arrival times as a recovered retail flush boundary.
Prior state restoration remains per-stream, with explicitly logged missing
pending/shared state; this is not yet complete cross-stream replay.

Under that independent clock model, ordinary C11 publication reaches47 and the
committed ownership/full snapshot reaches48/49. The old standalone C20 map
withdrawal remained17: sensorMapResponse incremented a packet counter without
sampling the same simulation clock used by sensorResponse. Shared
reserveSensorSequence now advances the existing clock then reserves a tick for
ordinary records, map withdrawal/reacquisition, later initial ownership
acquisition and Tower migration ownership. C20 now carries46. This does not fix
its different publication timing/body: retail first sends a six-byte status at46
and later withdrawal at48. No delay or aggregation policy was invented.

First admission S05 remains exactly the already sampled S04 anchor+1. Shared
Tower's frozen room snapshot and staged mission command reservations remain
unchanged. A virtual-time behavioral test exercises30 seconds of idle time,
frozen initial admission, delayed acquisition/withdrawal, the wire clock,
write-before-commit ownership separation and subsequent ordinary publication.
The prior auxiliary test's exact delayed sequence+1 assumption was updated to
require forward progress; elapsed-clock values are checked by the new test.

The whole output window remains9 generated rows versus4 retail rows. Full
Ishtar record equality remains26/89; clocks do not repair other full local
sensor records, C11 refresh scope, C16/member replication or batching. First
preload and Patrol windows also remain unequal. No normalized byte comparison
or gameplay claim follows from this clock correction.

Source checkpoint and final affected checks are appended below. Tests run on
a3950x in the existing check-peer-parity exact-source workspace. During local
ENOSPC recovery,61 owned September26 Guardian/City trial PNGs (36,888,484 bytes)
were preserved under the remote local-evidence-preserved-20260929 directory,
with each SHA256 verified before local removal. Four owned current-trial menu
PNGs were likewise preserved. No unrelated state was removed.

Final checked1212-file manifest:
`b89aa6b0c4deed008c2726255b8f267ef64c49afb53fe1fe6406146322be266f`.
Full BAP16.726s, affected/shared/offline race22.775s and pinned staticcheck0.8.1
with Go1.26.8 pass. Logs are `ownership-clock-{full,race,static}.log` under the
remote acceptance base. The independent auxiliary initial-publication audit
also retains11/12 literal rows (`ownership-clock-auxiliary.log`,0.759s): three
3/3 windows and the existing July30 one-second WorldServerTime uncertainty.
Its earlier S05 floors exceed the declared500ms elapsed floor, so this preserves
the earlier byte proof without establishing the original clock origin.
