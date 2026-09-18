# The Warmind

Implementation and live verification are in progress (September 17, 2026).
Hardware reference is `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`,
connections 13–16. Director selector `08c195f3cf0b10f4b3a6a406`, activity
hash3120351937. Its final captured63kills/6precision/2deaths belong to this
mission, not The Dark Within.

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
Generated scene initialization and live objective/defense/reward validation remain open.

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

The optional `-warmind-local-initialization constructor|triggers` experiment
rebuilds only the53 package-local records owned by the primary Terrestrial
entry. It retains all71 other records byte-for-byte. `triggers` additionally
enables the two authored guard-spawn triggers; `constructor` leaves local
constructor defaults. The public Shore primary snapshot owns only2 local
records, so full-local replacement is rejected there. This is a first-entry
probe; neither revisit preservation nor playable generated initialization has
been established. The default server path retains the baseline serializers.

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
