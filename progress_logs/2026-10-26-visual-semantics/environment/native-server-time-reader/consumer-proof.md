# Native server-time estimate and repeating phase

2026-10-26 review. This is static consumer evidence for
`GlobalActivityState.WorldServerTime`, AST ID
`sym_84a28a5c78c27d1ccbdb05b4`. It does not establish a daylight or UI effect.
The byte provenance, read-only query policy and extract hashes are in
[manifest.json](manifest.json). No guest function was invoked or clock memory
written for this analysis.

## Absolute server-time estimate

The already qualified selected-account receiver copies the decoded global state
to the selected core at `+0x50b0`, placing its u64 server snapshot at core
`+0x55d0` (global state `+0x520`). `001da240` returns core `+0x50b0`.
Of its 16 direct `bl` callers, the bounded instruction scan found one that loads
`+0x520` immediately afterward: `001d9054`, inside the instruction-delimited
routine beginning at `001d9038`. Ghidra has no function boundary at that entry;
the [exact disassembly](reader-disassembly.txt) supplies the evidence without
creating one.

The load at `001d9064` reads the u64 snapshot. The routine obtains a signed tick
count through `001da668`; when it is positive, it obtains core `+0x10` through
`001da238`, reads the f32 tick interval at core `+0x14`, and adds a whole-second
increment to the snapshot. In the normal positive finite domain its calculation
is:

```text
snapshot + trunc_u64(float(ticks) * float(tick_interval_ms * 0.001f))
```

The f32 multiplier at `001d9018` is exactly `3a83126f`, or
`0.0010000000474974513`; the u64 conversion uses the double `2^63` at
`012dc7e8` (`43e0000000000000`). See [reader constants](reader-constants.json).
For a nonpositive tick count the routine returns the snapshot unchanged.
This establishes an absolute server-time estimate based on the retained
second-valued snapshot and simulation progress. It does not identify a sky
constructor or a renderer.

`001da668` reads the tick anchor at core `+0x38`, timing state at `+0x50` and
the interval at `+0x14`, extrapolating and retaining a monotonic tick result
at `+0x3c`. Its [instruction listing](tick-getter-disassembly.txt) is authoritative
here. Ghidra's [getter query](getter-query.json) fails to recognize its FPR-save
prologue and emits an erroneous nonreturning decompilation; that decompilation
is retained as a limitation, not as evidence for the calculation. The upstream
timing helpers were not expanded into another clock investigation.

## Immediate caller computes a repeating phase

The sole direct `bl` caller found for `001d9038` is `002fc934`, in the
instruction-delimited routine beginning at `002fc8f0`. Its
[disassembly](caller-disassembly.txt) and [constant record](periodic-caller.json)
show an f32 argument, context gates and an unavailable fallback of `-1.0f`
(`002fc8c8`: `bf800000`). When the supplied period exceeds the double threshold
`1e-6` (`002fc8d8`: `3eb0c6f7a0b5ed8d`), it converts the absolute u64 seconds
to double, divides by that argument, and calls `00996f50` with a second argument
of exactly `1.0` (`002fc8e8`: `3ff0000000000000`). The u64 recombination uses
`2^32` at `012f30f0`. The threshold branch returns `0.0` for an ordinary finite
argument at or below `1e-6`.

The [complete helper decompilation](remainder-helper-query.json) shows the
binary-scaled divisor subtraction loop and sign restoration of a floating
remainder operation. In the positive finite domain the caller therefore
computes a normalized repeating phase equivalent to:

```text
float(fmod(estimated_absolute_server_seconds / period, 1.0))
```

The argument's actual value, registration and visible/content consumer are
unresolved. The direct-branch scan found no `bl` caller of `002fc8f0`; this does
not rule out indirect dispatch. The context gates at `003350a4`/`00336c5c`
and context byte `+0x10` were not given invented semantic names.

## Interpretation limits

The wire u64 snapshot, this simulation-derived absolute estimate, and the
separate synchronized world-controller millisecond clock are distinct measured
or recovered quantities. The eleven earlier hot S01 controls established exact
native retained delivery within one existing lifetime. They did not establish
the value returned by this routine, its period argument or a visible consumer.
Large offsets can alias an unknown repeating period. No claim that hot offsets
disprove a daylight effect at initialization follows from those controls.

No further blind hot/cold sky contrast is warranted by this finding alone.
A specific visible binding or recovered period would make the next experiment
meaningful. No source or stored field was renamed on this evidence.
