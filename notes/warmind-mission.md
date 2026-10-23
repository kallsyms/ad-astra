# The Warmind

The fully generated serving path passed native trial X on October 3, 2026:
normal Director admission, first objective/waypoint, Sparrow, Shore entry,
both amplifier scans, private Terrestrial encounters and reinforcement,
upper guards, terminal Ghost, all three defense waves, rifle destruction of
the Fallen Tap, two rewards and ordinary held Continue to populated Orbit.
No serving change, capture fallback or runtime overlay was needed. See
[the compact proof](../captures/rpcs3/analysis/20261003-native-warmind-x/proof.json).

X used the legitimate pre-N3 checkpoint after normal migration, with all 31
owned items, 23 talent rows and 74 earlier award receipts preserved. Independent
preselection resource decoding verified equipment, talents, quest/history and
account state; only the session activity tuple and explicit native-values
baseline differed. Actual results were 51 kills, 36 primary, 7 precision and one
public Shore death. Normal respawn retained the first amplifier scan. XP
347230→352745 reconciles to 1315 combat + 3700 mission + 500 quest; history 44
completed, 98b7 advanced to 98b8, Gatewatch Type 3 and Marshal-A1 delivered,
and no rewards remained pending. The run used disclosed guarded player travel,
camera aiming and bounded vitality/damage assistance with real controller
attacks/interactions. It does not establish unassisted difficulty, shared-fireteam
behavior.

The September comparisons below describe earlier initialization modes; their
capture-backed limitations do not describe the current X serving path.

Both captured and generated-local solo trials completed on September 18, 2026,
including actual array destruction, results, quest advancement and Continue to Orbit.
Hardware reference is `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`,
connections 13–16. Director selector `08c195f3cf0b10f4b3a6a406`, activity
hash3120351937. Its final captured63kills/6precision/2deaths belong to this
mission, not The Dark Within.

Captured-initialization N3 finished with 52 kills, 46 primary kills, 9 precision
kills and no deaths. XP 347230→352765 reconciles to 1335 combat + 3700 mission +
500 owned quest XP; the owned 98b7 step advanced to 98b8. Gatewatch
`6fafec38835fe1bb` and Marshal `6ca274c6bcaa3d3b` moved from pending 163/164 to
ordinary 55/99 after Continue, with zero pending rewards and no repeated XP.
Both defense routes and the final array firing route passed fresh guarded replay.
Actual rifle fire destroyed the array. Continue required a four-second Triangle
hold; tested shorter inputs did not leave results. See
`progress_logs/warmind-20260917-evidence/n3-completion-receipt.json` and the
independent sensor/database audit `n3-independent-completion-audit.json` beside it.

Live proof covers normal Director launch, Steppes → Mothyards → Forgotten Shore
handoffs, the actual Sparrow interaction, both amplifier scans and release
stages, private Terrestrial admission, all lower encounters, upper guards,
actual terminal deployment and all three defense waves. The a7950x `objects`
trial then destroyed the exposed array with normal rifle fire and completed
the results/Continue flow. Its 51 kills, 31 primary kills, 4 precision kills and
one earlier public Shore death were persisted; the displayed results showed
51/4/1. XP 346095→351595 is 1300 combat + 3700 mission + 500 owned quest XP.
The owned 98b7 step advanced to 98b8. Gatewatch `67c27e00aa774ff7` and
Marshal `677c28f159a36f2f` moved from pending 163/164 to ordinary 55/99, with zero
pending rewards after normal Continue to Orbit.

The completed trial generated 53 local records and retained 71 global/resident
records; later encounter effects were capture-backed in that trial. It used measured
player-position/camera assistance, guarded player vitality scaling, owned test
weapons capped at 335, and real controller interactions and combat. This is
solo first-visit proof, not a fully generated scene or retail checkpoint,
reinforcement-timing or fireteam parity claim.

Captured-initialization N2 reached 43 kills before the native Still there?
inactivity return: camera memory aiming and digital firing did not refresh the
separate analog timer. Ordinary stick movement between combat targets avoids
that specific failure. Fresh N3 completed with ordinary movement. Correct
membership generation is also essential: M/N2/N3 and the generated trial use
the live request generation; L retained captured generation 10 and stalled.
Captured-initialization evidence is under `progress_logs/warmind-20260917-evidence/`;
its chronology is `progress_logs/2026-09-17-warmind-mission.md`. The independent
generated comparison is documented in
`progress_logs/2026-09-18-warmind-objects-comparison.md` with linked receipts and
screenshots under `progress_logs/restoration-20260917-evidence/`.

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

As of September26, admission, travel and mission effects use typed generated
state over the full manifest-selected22-scene catalog. Clocks, demand generations,
player identity and retained progress come from current ownership. Amplifier effects
follow the actual completed endpoint set, not historical frame order. This complete
generator awaits remote gameplay acceptance. Cosmodrome public population and
Shore cross-service incident routing remain required next-stage work; see
[the generation log](../progress_logs/2026-09-26-story-generation.md).

## First-entry initialization

Private Terrestrial entry initializes the 53 package-local sensors from typed
state: two guard triggers, 27 named squad-to-AI references, both zero AI vectors,
pipe-room desired counts [2]/[1] with Field5=1, and the named terminal/filter,
door and Fallen tap. Seed and routing retain constructor defaults; sensed
state is not copied. These relationships are explicit native annotations.
The former selectable diagnostic subsets have been removed. This is the
validated `objects` policy from the historical trials below. Scene refresh
retains authority and does not reset a cleared encounter.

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
Square started defense wave1, with squad30 active and31/32 present. All three
waves subsequently cleared, then actual rifle damage destroyed the array and
the mission completed through normal results and reward delivery. Wave1
credited nine owned kills versus ten in captured N2/N3, although all required
squads became active and cleared. The cause of that count difference remains
unresolved; it is not hidden by a fixed kill-count completion gate. The combat
XP histograms differ only by one additional 35-XP credit in N3; this does not
identify the actor or why it lacked a player credit in the generated run.
N3 retained XP from its earlier interrupted attempt, so the two starting profiles
were not identical. Each completion delta was audited against its own baseline.
The initial payload still contains124 records (53 generated,71 retained);
that count is distinct from the120 tracked sensor acknowledgments. See
`progress_logs/2026-09-18-warmind-objects-comparison.md` and its linked evidence.
Measure native active reports separately from door traversal or terminal use. The
`objects` mode now has a completed solo trial: later effects already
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

The [October22 offline source/audio review](../progress_logs/2026-10-22-story-av-pass/warmind/README.md)
arms music controller82945a01:5:23 with the silent allowed choice1 at earned
upper guard-room entry; terminal choice1→3 retains that activation age. The
entry volume lies inside the source music volume and precedes the terminal,
but this is an earlier reconstructed anchor rather than the recovered retail
activation time. Native choice1 is empty, so no audible gain is claimed. The
bounded overlap investigation also found AI subordinate state59589 before
wave2 demand59594; native copy/export code associates it with authored
firing-area state, while its enum and the original wave callback remain
unresolved. The sequential all-clear wave policy remains an explicit fidelity
gap, without an invented timer or numeric-state trigger.

Native combat XP is mission-scoped: all63 captured kills total1685XP. Its
Fallen mapping differs from the earlier Guardian encounter. Mission completion
awards3700XP separately; a500XP quest award requires an owned 98b7 item with both
its DarkWithin and Warmind objectives complete. No missing quest baseline is
inferred. Pending rewards are GatewatchType3 gauntlets and Marshal-A1 primary;
Continue delivers those same items to their equipment buckets once.

The witnessed Sparrow link also grants raw kind `8dc9` once per character,
independently of mission completion. Hardware frame 55865 adds selected slot 143
and equips vehicle slot 10 with history 613/617/708; history 530 changes earlier
in frame 55863. 613 is catalog vehicle discovery; 530 participates in a Director
gate; 617/708 and the retail write predicates remain unresolved. This single
capture supports a narrow link-event compatibility policy, not four effects
derived from the item grant. See [investment-policy.md](investment-policy.md).
The adapter commits an owned-instance receipt, inventory and history in one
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

## Ownership of reconstructed encounter policy

The game script owns the supported mission predicates. The authored catalog and
native squad consumers establish squad identity, population and active/clear
states; they do not supply the retail server's complete condition graph. The
pipe-room first-group clear, both room-02 groups' witnessed clear, and the
three defense-wave gates remain explicit supported local policies. They require
fresh scene/sequence evidence and preserve retained progression. Do not replace
these predicates with elapsed time or initial empty squads, or describe their
conservative overlap behavior as recovered retail scheduling. BAP supplies typed
observations and projects effects; it does not own encounter completion policy.


## Current unlocked level-40 validation

The October10 ordinary167 pass is independently accepted in
[captures/rpcs3/analysis/20261010-story-warmind-native-review/final-independent-review.json](../captures/rpcs3/analysis/20261010-story-warmind-native-review/final-independent-review.json).
Actual Sparrow and amplifier interactions, private guards and all three required
defense waves precede rifle destruction of the Tap’s exposed blue core. The run
records49 owned kills, zero deaths, two once-only mission items, separate earned
Sparrow S-10, pending0 and settled Orbit after four-second Triangle. Player
health/super, guarded travel and measured camera aim assists are disclosed; no
NPC vitality or mission/reward writes were used. Level40 XP was already capped
and the associated quest was absent, so neither is new progression evidence.
Optional entrance Dregs and retail overlapping-wave timing remain separate
from the reconstructed sequential required-wave policy. All helpers closed;
the healthy owned client/server session was retained for the next mission.
