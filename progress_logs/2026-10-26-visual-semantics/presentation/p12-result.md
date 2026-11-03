October 27 — Read-only HUD-cache observation

Root review 151 accepted observational current health and shield cache associations in one ordinary nonlethal Flashbang episode. The native menu showed the equipped Flashbang and its L2 binding. The measured block used one L2, no assistance or memory writes, a three-second baseline and 20 seconds of natural recovery.

All 114 samples retained the same process, full owner, component generation, player datum, local cache index and limits. Median cadence was 0.21292 s; maximum gap 0.22815 s. Health cache 85 fell to about 10 and recovered to 85; shield cache 65 fell to 0 and recovered afterward to 65. The maximum words stayed 85/65. The visible sequence was a tiny red bar, a larger red bar, then a full white bar. Image acquisition brackets are preserved; this is not an exact pixel-to-scalar model.

The after-01 frame straddles the hit and is only action evidence; after-03 is a whiteout with no legible bar. After-06 shows a tiny red bar while within-bracket health is about 10–27.7 and shield 0. After-09 shows a red bar at roughly 28% of full HUD width while health is 83.49–85 and shield 0–6.77. After-15 shows a full white bar with 85/65. Maxima are held baselines, not independently verified visible controls.

The raw owned damage-fraction words stayed 1, 1, 0.88235295, 0.88235295 after the hit while cache values regenerated. Those words cannot be treated as measured instantaneous remaining health/shield. Their concrete timing interpretation and the final cache-to-renderer getter remain unresolved.

Initial read-only qualification used actor-row+4c and correctly refused. The reviewed correction reuses the accepted P07 native player pool mapping: full owner to a unique native player row, character/hardware identity and player datum; reverse/forward local-index mapping then selects cache0. Actor and native player rows are distinct namespaces. The refusal facts, 52-line correction and both offline checks are retained. No grenade occurred before corrected qualification.

`p12-result.json` links the exact four accepted current-field source IDs and the four unpromoted maximum-field IDs. `p12-original-manifest.json` hashes all 79 sealed originals; `p12-phase-frame-joins.json` and `p12-cache-trajectory.csv` retain the bounded timing associations. Root independently verified 15 episode originals and all 114 held joins in `p12-root-independent-review.json`.

The owned emulator, server and sampler are stopped. Original baseline launchers, profile and DB selection remain unchanged; the original stopped server endpoint is restored. See `p12-cleanup-receipt.json`. Runtime patch provenance is `progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`. No mission completion or reward claim follows from this episode.
