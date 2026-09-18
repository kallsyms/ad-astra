# The Warmind

Implementation and live verification are in progress (September 18, 2026).
Hardware reference is `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`,
connections 13–16. Director selector `08c195f3cf0b10f4b3a6a406`, activity
hash3120351937. Its final captured63kills/6precision/2deaths belong to this
mission, not The Dark Within.

Live proof covers normal Director launch, Steppes → Mothyards → Forgotten Shore
handoffs, the real Sparrow interaction and once-only equipped S-10 award, both
amplifier scans, and their six persisted release stages. Canonical N2 repeated
these checkpoints and the private Terrestrial admission. Its combined measured
route reached both private streams at 09:32:06Z on September 18, followed by
stable dwell. Correct membership generation is essential: M/N2 use the live
request generation; L retained captured generation 10 and stalled.

N2 then genuinely killed all three initial Dregs, opened the basement door,
entered native monitor 49, cleared squads 13/15, and cleared reinforcement 16.
The last clear is primary frame 6025, sequence 51, state 2, following active
state 4. All eleven lower-room kills used real controller damage, with zero
deaths. The measured upper landing plus ordinary strafe fired both guard
triggers. N2 then cleared every initial upper guard and deployed Ghost through
the actual prompt, reaching defense wave1 with18 kills,10 primary,1 precision
and0 deaths. Wave1 then cleared all ten actors and advanced to wave2 at28 kills. N2 later reached43 kills with one wave2 Dreg remaining, then exited to Orbit
with the native Still there? inactivity message. Digital firing plus camera memory
aiming did not refresh the separate analog timer. Later defense and completion
remain unverified; use ordinary movement between combat targets. M previously demonstrated a real terminal
Ghost interaction and `defend_wave_1` after diagnostic player placement.
Complete guard/defense progression, final results, rewards and Continue remain
unverified. These trials use captured initialization, measured player-position
assistance and owned test weapons capped at 335. No fully generated scene or
completed mission is claimed.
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

The `amplifier_ship`/`amplifier_coast` operation names are historical aliases
for sensor44/43, not reliable geographic identities. Fresh N3 used the same
measured first and second prompt poses but reported43 then44; earlier trials
reported44 then43. Both initial sensed values were false, and each actual
interaction supplied its own fresh true report and release stages. The adapter
accepted either order. The cause of the changed spatial association remains
unresolved; do not infer a fixed placement from the alias or array index. See
`progress_logs/warmind-20260917-evidence/n3-amplifier-wire-and-poses.json`.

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
`bindings` also supplies all 27 named squad-to-AI references and both native
zero AI vectors. `members` adds only pipe-room squads 11/12 desired counts
[2]/[1] and Field5=1; seed and routing retain constructor values. These are
capture-derived named annotations, not relationships inferred from names.
`objects` additionally initializes the named terminal/filter, door and Fallen
tap using typed authoritative arguments, without captured sensed state.
The default remains the captured initialization. This is an opt-in diagnostic,
not a claim of reconstructed encounter or revisit state; use a fresh launch.
All global/common/resident records and the original header remain unchanged.

The primary's Shore frame56603 has only2 of199 package-local sensors; those
remaining belong to the public world stream. Applying the complete scene roster
there would cross ownership boundaries. Private Terrestrial frame58400 contains
all53 local sensors, with71 other global/resident records. The helper rejects
partial local coverage and tests preserve those other records byte-for-byte.
The fresh a7950x `objects` comparison verified generation6 admission, all120
expected package sensors acknowledged, three visible first-room Dregs killed
through actual rifle fire, and the resulting door opening. Monitor49 then
activated room02; its two Vandals and two Dregs were killed normally, and their
clear reports activated reinforcement16. The same run then cleared that
reinforcement and every upper guard, reaching18 actual kills and one earlier
public Shore death. The generated terminal showed the real Deploy Ghost prompt;
Square started defense wave1, with squad30 active and31/32 present. Later
defense, array destruction and completion remain under live test.
The initial payload still contains124 records (53 generated,71 retained);
that count is distinct from the120 tracked sensor acknowledgments. See
`progress_logs/2026-09-18-warmind-objects-comparison.md` and its linked evidence.
Measure native active reports separately from door traversal or terminal use. The
`objects` mode is a plausible full-mission experiment: later effects already
provide the positive wave populations, and guard-room effects also activate
individual actor authorities. Some initial-only AI routing values still differ
from constructor defaults, but no mandatory missing spawn field is established.
Observe terminal, each wave and the array separately; do not assume a failed
encounter requires copying every native difference. See
`progress_logs/2026-09-18-warmind-initial-squad-dependencies.md`.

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

Measured opening, Shore arrival and both amplifier prompt poses are available in
the Warmind routes. The second prompt pose was first reached with an explicit
player-placement probe, then replayed successfully in J; it is not a continuous
on-foot route. Some later return trips produced a black view and cleared Current
references despite initially stable camera4 checks. Cause remains unresolved;
initial Shore sensor rosters matched native captures. Do not treat the earlier
`broken-boat-overlook` or a return toward the Mothyards boundary as verified safe
post-scan travel. Failed run chronology is kept in the progress log.

Amplifier scan closure now follows endpoint-specific persisted stages at 9, 10,
and 11 seconds after an accepted native interaction. Hardware role 4 rows are
ship 57344/147, 57349/69, 57357/147 and coast 57973/147, 57981/69, 57991/147.
The adapter retains the timer after the second scan activates Skywatch; it never
manufactures the next interaction. Native timing supports this bounded policy,
but does not establish that the retail implementation itself uses a timer.
J verified delivery at the intended deadlines and successful second interaction.
The comparison combines closure, sequence-clock and stale-evidence fixes, so it
does not isolate their individual causal effects.
