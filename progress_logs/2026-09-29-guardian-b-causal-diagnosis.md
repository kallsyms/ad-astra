# Guardian B: encounter and Continue diagnosis

Read-only follow-up to the native mission matrix and accepted sparse-feedback
checkpoint. No serving change or new native attempt in this investigation.
Compact evidence: `captures/rpcs3/analysis/20260929-native-guardian-b/diagnosis.json`.

The first purported early clear was a real kill: C12 frame3574 has the owned
606/1484/1893 kill classification, 8.3ms before group9 population reaches zero.
There is no duplicate serial or collapsed multiple-kill report at that boundary.
The later frame3823 incident carries606/1484/1662/2185, not known death2184;
it remains unclassified. Group8/10/11/12 cleanup is not demonstrated victory.

Player C06 frame3824 flips Core.Unknown0A false→true. The old unconditional
refresh echoes that value in authority at3825, 1.19ms later: player4786c0e0:12:5,
372bits, resetfalse. It persists through3837. The accepted sparse-feedback fix
removes this ordinary feedback echo, but neither its causal role in cleanup nor
the native flag meaning is proved. The September18 Warmind public-death audit
independently associates the same root0.4 flag with two death2184/respawn
windows and squad cleanup. This supports a lifecycle interpretation, not a new
incident classifier. Existing health refresh cannot exclude fall/kill volumes.

A bounded headless lookup of80800540 and descriptor0117d6bc found no direct
address-load or reference consumer. It used the task-owned read-only Ghidra copy
on a7950x; log `player-core-handoff-consumers.log` under
`/dev/shm/d1-peer-parity-20260929`. The CA-only RE ELF is
c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8,
manifest `progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No gameplay binary was modified. Unknown naming remains appropriate.

For Continue, B3892 already publishes the complete ship child before the movie
retires. All1238 schema bits of its state match successful historical P4136/P4317
except the admitted runtime key. At B4063 the ship reference123, cleared reward
reference163, equipment slot9 and history40/41/610/673 agree with P4317 modulo
live keys. Main0068 responses are9bytes and preceding00cd summaries36bytes in
both runs. No missing delivery hook, item definition, equipment slot or history41
value was found.

The old outgoing rewrite chain expanded P4317 into a full selected membership
and all inventory children, whereas B4063 is the explicit transfer/equipment/
history delta. P redundantly republishes participation transform7.0. Chronological
merge establishes that both clients already retained its identical zero vectors
and unit scale, so adding it has no demonstrated state justification. The
independent selected+30 compatibility header is320 in P,322 in B; its consumer
remains unresolved as documented in `notes/investment-policy.md`. It is not the
fixed array extent, and no target-based counter correction was made.

Historical P started with richer history than UI-created B. The preserved
`.d1/runlogs/guardian-full-20260916/q.sqlite` was verified read-only:
SHA58f203d6fe67f9365a38539adfc0436074154775d4af1ad1f8c3906260adbc9b,
one level-one intro character,13items, no primary weapon/ship, no awards and
guardian_intro=true. Its2048 history entries exactly equal initial hardware
frame403 in the corrected full-mission capture. Q versus P immediately before
City differs only by40 false→true,610 false→true and673 true→false. This is a
legitimate historical baseline input for the next trial, not proof that fresh
B's City failure is repaired. Hardware3369 instead sets673 to native2; the
historical local policy uses1, so no broader equivalence is claimed.

Fresh B's automatic City failure, final cleanup classification and lighting
remain open. The next bounded native comparison uses the verified Q baseline
and accepted sparse-feedback source, actual combat and the measured route;
it must not count cleanup alone as combat completion.
