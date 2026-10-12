# Native inactivity input feedback audit

Undying trial6 reached native Still There at frame12873, timestamp
1791536847.3032134, after16 measured corridor legs of5.25–6.56m. Its exact
keepalive script and latest visual-input journal contain stick/face actions,
which do not establish digital input changes. The last saved rifle observation
was1791535524.2462. Dread's saved movement diagnostic independently records a
Still There departure despite real displacement; its current LLVM trial remains
separate genuine-combat evidence.

The bounded read-only Ghidra passes confirmed the existing stage36 minimum
selection and recovered its monotonic store, binary digital normalization,
active-user entry, threshold substate and millisecond clock conversion. The
canonical ELF SHA256 is
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
with patch provenance
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
The13 native source spans and12 opcode guards are retained in
`captures/rpcs3/analysis/20261009-client-inactivity/native-input-watchdog-contract.json`.
All Ghidra exports exited readOnly/noanalysis and discarded changes; the lease
was released to the reviewer. No emulator controls or guest-memory writes were
performed in this support lane.

The new read-only `tools/rpcs3_inactivity_probe.py` samples native digital,
analog-category and combined clocks and actual runtime thresholds. Seven
focused Python checks passed, covering independent source-byte guards,
unavailable cached clock, stale category, combined-clock lag, process lifetime,
absent active user and future timestamps. Dread copied only the probe leaf into
its owned controller environment. Its first live attempt stopped because the
cached clock-ready flag was zero, before any feedback comparison; no sampling
or prevention claim followed.

The coordinator authorized a separate `--input-clocks-only` observation mode.
This retains the strict default ready-clock guard, permits the native ready0
fallback only explicitly, and leaves current clock, ages and threshold predicates
null. It never invokes the fallback function or substitutes host wall time.
The updated leaf was handed to Dread for native observation around genuine
combat inputs and to Moon for first safe-spawn qualification. Actual feedback
and numeric runtime thresholds remain pending in this source freeze. Even
three observed clock increases establish one sampled input interval, not a
long-term inactivity-prevention guarantee.

The geometry result was preserved before this audit:
`captures/ps3/analysis/20261009-strike-landings/undying-entry-platform-support.json`.
Its regular convex face is at
`(-531.743832,-547.725095,-154.754270)`, with1.027m XY edge clearance and
serialized convex radius zero. Seven selected resources' compressed blocks
were verified. An overlapping compressed-mesh instance leaves standing
clearance unqualified. Trial6 exited before the proposed hop, so floor,
stationarity and combat qualification remain false. The static reconstruction
note links this source and limitation.

## Native feedback qualification after the source freeze

The immutable current-tree CI snapshot `6b1bdbef17071f39d2ebd043ca3b45b4597e3065230982855caf265cbe06e605`
completed before these evidence and documentation additions. Probe source
remains frozen at SHA256
`e84a5f65e2f517b7304337bf4c32f0699cbf73caedb9ac57415c63cc48dceb41`.

Dread's sole controller used genuine Square reload for 1.5 seconds, ordinary
forward movement for 1.5 seconds and an L2/R2 attack for 0.5 seconds. Probe4
accepted18 guarded rows between1791538674.2030742 and1791538682.7497365.
At1791538680.2337615, native digital/analog/combined timestamps were
3023936/3022969/3022969ms, increases of78184/80000/80000ms from the initial
2945752/2942969/2942969ms. All three clocks remained monotonic through the
accepted samples. The prior reload interval also observed normalized button
and pressure index12. Process52659, user0, stage36, substate0 and configuration
remained stable; this trial read a60000ms stage minimum and900000ms inactivity
threshold.

The native cached clock was not ready in the accepted rows. Current clock,
ages and threshold predicates stayed null; host timestamps only order the
observations. The command stopped on a strict clock-ready race, before1/after0,
after18 accepted rows. It did not complete the requested30-second observation
and no guard was widened. The successful interval and failure are retained in
`captures/rpcs3/analysis/20261009-client-inactivity/dread-input-feedback-qualified.json`,
including the exact source-journal SHA256 and selected native rows.

This qualifies actual input feedback without watchdog memory writes. Moon was
released to a new run with early safe-spawn qualification and regular feedback
checks. No full inactivity-period prevention guarantee is claimed. Seven
focused Python checks were rerun after the evidence addition, and the owned
documentation/fixture diff was checked separately from the earlier CI snapshot.
