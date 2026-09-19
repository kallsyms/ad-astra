# Q Blast initialization dependencies — 2026-09-18

Q did send the exact native phase4/map2 controller at8116 and then completed
Current16/f70c9918 at8278, purge8284, and initialS05 at8287. The primary remained
without a local634863c2 C06 report. Native8770 is followed0.322seconds later by
8790 containing initial squad3,5,7–20 reports (sequence1/state1) and actors4/6,
BEFORE Walker activation8813. This does not justify weakening the squad arrival
gate or forcing the Walker to start.

Full comparison of native8770 against every previously sent Q primary S05
identifies exactly two absent keys: `3c3ec728:4:22`, named
`phase04.o_cosmo_strike01_door01`, and `3c3ec728:29:48`, named
`phase04.pt_play_s01_x100_s01_x110`. They are **map-local**, despite belonging to
the shared scenario registry: the normalized authored Blast roster contains23
634863c2 descriptors plus these two3c3ec728 descriptors, for25. Filtering solely
by encounter registry omitted both. Objective23 was already initialized and
updated; it is not another missing sensor.

The new named-dependency filter retains these exact native first-entry records
alongside the prior23locals/3common globals, for28total. It still excludes
captured players/statistics/timers, previous encounter registries and unrelated
scenario authorities. Missing dependency records fail rather than silently
producing another partial scene. Their native initial sensed state is preserved
only in this admission snapshot, not replayed as a runtime encounter effect.
The snapshot is also the existing Blast checkpoint source, so its reload now
receives these same required local initial records.

The client initial-pending mechanism makes this a strong explanation for the
silent local sensors; no read-only live pending-bit measurement was taken before
root stopped Q. This fix is not yet a live success claim. Exact compact timing
and bindings are in `devils-lair-20260918-evidence/q-blast-initial.json`. Native
source is July27 primary8770/8790/8813. Q uses server00ad3cf and the manifest
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
No emulator or server operations were performed by this audit.

Integration patch for root-owned bubble/travel files:
`devils-lair-20260918-evidence/q-blast-initial-integration.patch`.
The focused native test compares all25 authored locals byte-for-byte, rejects
each missing dependency, confirms28total and excludes prior/player state.

## Lair forward check

Map21/state9c04bad4 has four map-local descriptors in3c3ec728:
`4:26 phase05.o_cosmo_strike01_hangar_door01`,
`29:49 phase05.pt_play_s01_x120`,
`29:50 phase05.obj_s1_phase05_m1._player_trigger`, and
`4:33 phase06.o_sepix_stim`. The current generated Lair initializer iterates
ALL non-global descriptors, independent of registry, so these are included in
its35locals. `devilsSepiksScene` adds filterfe8501fa:33:38, yielding36records.
Existing complete-roster tests assert each non-global descriptor is present.
There is no analogous missing-registry initialization defect in this builder.

These four remain constructor-default authorities, which establishes initial
coverage only. It does not prove door activation, cinematic triggering or boss
stim semantics. Phase05 objectives27/30 and phase06 objective34 are separately
placed global resources. The new Blast finding does not justify inventing
activation values for Lair's existing constructor records.
