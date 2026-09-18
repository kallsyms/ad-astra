# The Warmind

Implementation and live verification are in progress (September 17, 2026).
Hardware reference is `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`,
connections 13–16. Director selector `08c195f3cf0b10f4b3a6a406`, activity
hash3120351937. Its final captured63kills/6precision/2deaths belong to this
mission, not The Dark Within.

Live proof now covers normal Director launch, Steppes→Mothyards→Forgotten Shore
handoffs, the real Sparrow Ghost interaction and its once-only equipped S-10
award. The next amplifier/private-area/defense/results stages remain unverified.
Evidence is under `progress_logs/warmind-20260917-evidence/`; the chronological
account is `progress_logs/2026-09-17-warmind-mission.md`.

The isolated trial uses PPU and SPU LLVM. Its cloned Titan needed coherent
level40 XP (native progression slot5 total346000), matching account display name,
and an existing backpack Khvostov equipped through normal UI. The successful
launch did not require modifying mission prerequisite history or adding quests.
The combined identity/XP change was not isolated further, so neither alone is
claimed as the Director fix.

The authored mission has a vehicle-grid interaction in the Mothyards, two
amplifier scans at Forgotten Shore, a terminal interaction in the Terrestrial
Complex, Fallen defense waves, and a destructible Fallen tap. This ordering
matches the [walkthrough](https://www.gamerguides.com/destiny/guide/walkthrough/earth/the-warmind)
and [objective/transcript reference](https://www.destinypedia.com/The_Warmind),
checked September17. Those sources describe player behavior, not protocol.

Package mission registry79d97fdd belongs to authored `cosmo_m2_*` phases.
Objective indices0/3/6/9/12/15 cover the successive stages. Registry82945a01
contains dialogue sequences. Final encounter85639451 names the guards,
three Fallen waves, Ghost terminal4:47 and destructible tap4:48.

The shared instance script advances only from owned live evidence. Interaction
pairs2934/2805 are combined with the corresponding fully decoded object report;
public transport roles and object identities remain explicit. Private-area
admission uses the shared transition implementation: destination72/b60fcbec,
source ForgottenShore88/86308fe4, source role4 and owner map slot11.

Current prototype preserves the existing capture-backed admission/encounter
serializers while binding mission events separately. This is not a timed replay
and not yet evidence of a fully generated scene or completed playable mission.
Authored-name binding is implemented against the full22-scene package catalog.
Generated scene initialization and the remaining objective/defense/results
validation remain open.

## Local initialization experiment

`-warmind-local-initialization constructor` replaces all53 package-local
Terrestrial sensors on the first private-area admission with native constructor
initialization. `triggers` additionally enables the two authored guard triggers.
The default remains the captured initialization. This is an opt-in diagnostic,
not a claim of reconstructed encounter or revisit state; use a fresh launch.
All global/common/resident records and the original header remain unchanged.

The primary's Shore frame56603 has only2 of199 package-local sensors; those
remaining belong to the public world stream. Applying the complete scene roster
there would cross ownership boundaries. Private Terrestrial frame58400 contains
all53 local sensors, with71 other global/resident records. The helper rejects
partial local coverage and tests preserve those other records byte-for-byte.
Live results are still pending.

The defense currently waits for all normal-tier squads of each wave to become
active and then clear. Retail wave2 overlaps the last wave1 squad; the exact
activation condition remains unresolved. Completion requires the native array
destruction report after the three waves, not a kill count or elapsed timer.

Native combat XP is mission-scoped: all63 captured kills total1685XP. Its
Fallen mapping differs from the earlier Guardian encounter. Mission completion
awards3700XP separately; a500XP quest award requires an owned98b7 item with both
its DarkWithin and Warmind objectives complete. No missing quest baseline is
inferred. Pending rewards are GatewatchType3 gauntlets and Marshal-A1 primary;
Continue delivers those same items to their equipment buckets once.

The witnessed Sparrow link also grants raw kind `8dc9` once per character,
independently of mission completion. Hardware frame 55865 adds selected slot 143
and equips vehicle slot 10; the adjacent history changes are 530, 613, 617 and
708. The adapter commits an owned-instance receipt, inventory and history in one
transaction, preserves existing vehicles, and publishes generated inventory.
Retries and later mission replays do not resurrect a dismantled reward.

The previously measured `broken-boat-overlook` point from another Cosmodrome
trial is **not Warmind-verified travel**. Reusing it after a complete Shore
admission produced a black view and a null Current reference; the prior coastal
road point remained playable. Initial host, source and primary sensor rosters
matched their native captures. The cause of the later recovery failure remains
unresolved; retain this as negative evidence rather than a safe route endpoint.

H subsequently verified the measured coastal-road approach, Shore arrival and
first amplifier object44 with the live HUD advancing to1/2. The second amplifier
prompt was not located during bounded navigation; package-derived diagnostic
placements near its candidate transform are not safe route evidence. Missing
captured player interaction-token mirrors were identified independently and
added for the next fresh trial. Their causal effect on the second interaction
has not yet been established.

Amplifier scan closure now follows endpoint-specific persisted stages at 9, 10,
and 11 seconds after an accepted native interaction. Hardware role 4 rows are
ship 57344/147, 57349/69, 57357/147 and coast 57973/147, 57981/69, 57991/147.
The adapter retains the timer after the second scan activates Skywatch; it never
manufactures the next interaction. Native timing supports this bounded policy,
but does not establish that the retail implementation itself uses a timer.
Live causal verification is pending the next run.

J live verification now covers both native amplifier interactions and all six
release stages, advancing to `infiltrate_skywatch`. The measured second prompt
that failed in I succeeds with closure, sequence-clock and stale-evidence fixes
combined. This proves the combined behavior, not individual causality. Private
encounters, final defense, rewards and Continue still require live verification.
