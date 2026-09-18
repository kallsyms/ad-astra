# Restoration O Dock generation audit

Read-only audit of the live owner's saved O trace, bounded through timestamp
1789713539.8110259. Compact non-secret evidence is in
`progress_logs/mission-input-20260917-evidence/restoration-o-dock-generation.json`.
No emulator access, controller inputs or profile changes were performed.

The entire bounded trace has no client C19/C20/C1a and no Current104 report.
Both placement probes instead cancel Requested to-1/state0; later requests
restore104/d2fc7db9/state3. The ordinary route subsequently reaches visible
LOADING and sends state4 on both streams at1789713449.6596, still without
an ownership release. A server dropping C20 is not supported by this receipt.
The proposed Current104/Requested56-before-C20 overwrite issue is likewise
not exercised here. Geometry and loading coherence remain separate possible
contributors; neither is proved the sole cause.

A concrete server projection defect is independently established:
`rewritePrivateTransitionFlags` calls `r.u(67)`, but `SchemaBitReader.ReadUint`
rejects widths greater than64. The bubble reader latches that error and the
helper exits without rewriting. Thus outgoing fixture generation4 remains
unchanged. O client generation3 (frames1123/1124) receives4 (1125/1128), and
client generation5 (5546/5547) also receives4 (5548/5554). The intermediate
retry generation4 happens to match. Existing Warmind test repeats the invalid
67-bit read and continues when its failed world-presence read returnsfalse;
there is no assertion that it checked a matching row.

Root owns the helper and regression-test fix: skip the67-bit prefix with
bounded reads, then require an actual changed generation in native source
and primary fixtures. This audit does not edit implementation files or claim
that correcting the mismatch alone completes Dock admission.

For comparison, native June16 primary sends C20 at3603, then state4 and
Current104/Requested56 at3615; source sends C20/C19 at3605/3607/3609, then
state4 and Current104/Requested56 at3614. Server ownership/scene rows follow.
O has not reached this native ownership-request checkpoint.

The owner was given the existing PID-scoped, read-only PINE sampler recipe:

```sh
python3 tools/rpcs3_transition_state.py --pid <owned-rpcs3-pid> --interval 1 --samples 180 > <owned-run>/o-transition-state.jsonl
```

Run beside `rpcs3ctl.py` in the owned Linux container. It validates socket peer
PID and executable UUID and does not attach a debugger or pause simulation.
Old nonzero latches are not new errors without a changed timestamp/count.
The sampler's ELF/address provenance is in
`progress_logs/2026-09-17-transition-memory-sampler.md`; this trace audit does
not perform additional static binary analysis.
