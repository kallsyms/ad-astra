# 2026-09-18: assisted combat cadence and guarded component reuse

Scope: offline tooling changes; no emulator inputs, live memory writes, process
controls or active remote helper replacement were performed by this audit.
Root continued to own trial H. Exact executable UUID was
`PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a`, with manifest
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

## H death3 evidence

Compact receipt: `progress_logs/2026-09-18-assist-cadence-evidence.json`.
Sources were the owned run `/run/devils-lair-20260918` on a3950x container
`d1-tower-pair-2-20260913`, and root's matching local trace. File hashes are in
the receipt; full process memory and bulk traces are intentionally not tracked.

- One-time scale at1789761192.0087306, PID708373, owner1727759020,
  component1615122576:65/65/85/85 became6500/6500/8500/8500.
- `health-refresh-h2.jsonl` records40 damage-write batches, first1231.0530179
  through1290.7649612 (times share178976 prefix). The last health fractions were
  0.03529411554. The current component address moved while the owner remained.
- Primary C12 frame7289 at1789761291.3466215 reports tags606/1484/1662/2184:
  owned death, only0.5816603seconds after the last refresh write. Root's screenshot
  attributed the death to Hidden Swarm Wizard / Darkness Blast.
- Therefore the evidence does **not** show that refresh permanently stopped
  before death. The final camera-discovery exception is compatible with the
  resulting death camera. It does not establish the prior camera mode.
- Old receipts log writes only; a27.14second gap between writes is not a polling
  outage. They omit current limits, so they cannot establish a death3 limit
  reset. Repeated3/85 fractions alone do not prove it either.
- Root's later post-kill55 inspect, same subsequent owner1308328693 and
  component1614902160, still reads6500/6500/8500/8500. This kill did not reset
  boosted limits. It is a different owner and does not fill the death3 gap.

## Narrow tooling changes

New explicit `--combined-seconds` maintains the fixed100x values and clears the
same already-measured damage fields in a single bounded loop. Existing refresh
mode remains damage-only. The new receipt logs every observed set of limits,
damage fractions and read duration, even when no write is necessary. Unknown
limits, layout, ownership or verification failure stops it.

New read-only `OwnedComponentProbe` retains only a full resource handle, then
uses the existing unsigned native resource-pool resolution on each observation.
It requires the full resource generation, schema, definition and owner to match;
checks both player caches through the generation table; checks executable and
PID/starttime. It avoids repeating the128MiB component scan. A compaction may
move the resource; a replaced owner/process may not be adopted. Every write is
preceded by another guarded observation. PINE writes remain non-atomic with the
running simulation; no claim of eliminating all races is made.

Only first-person camera4 permits a write. Validated camera0 and paused status
suspend until the original deadline, rather than treating a long animation as an
invalid owner or resetting the timeout. Invalid guard/camera failures are not
retried. There are still no writes during super-camera animation, so lethal
bursts there or between polls remain possible. This is assistance, not proven
invulnerability, and it is not yet a live validation of improved survival.

The super refill threshold now uses the exact float32 written value:
0.9998999834. Previously comparing this observed float against Python0.9999
caused redundant refills of the identical word. Energy/published semantics and
write target are unchanged.

Offline tests cover compacted/stale resource copies, generation/owner/schema
changes, PID reuse, camera/paused suspension, bounded long animation, bad damage,
postwrite failure, no compounding and float32 no-op. Parent must stop its owned
old helpers before deploying these files and bind a new invocation to the then
current living player.
