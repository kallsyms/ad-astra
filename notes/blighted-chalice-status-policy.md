# Blighted Chalice status and passage policy

The adapter implements an initial passage policy over the authored sources,
volumes and holders. Shrine entry arms four passage sources; each current
bound-destruction observation clears only its matching status demand. The
reactor hall and shared reactor floor/fence remain active until both reactor
sources are destroyed. Retry, shrine re-entry and the reconstructed Malok
refresh rearm fresh source generations while preserving earned Husk locks.
Completion disables all blights and floors and clears all nine holder filters.

The native regeneration trigger runs its children sequentially. Once trigger0
in `80d57784` starts and remains active, sustained0 runs its authored 3.7-second
duration before one_shots0 starts the `80d554ce` restoration impulse. The
one-shot's zero initial delay is an additional delay after that wait. It does
not make both children simultaneous.

The [focused fixture](../captures/ps3/analysis/20261008-blighted-chalice/status-policy-review.json)
retains raw event fields, placements and modifier flags; the
[native export](../captures/ps3/analysis/20261008-blighted-chalice/status-policy-native.txt)
preserves the producer/consumer chain. `001ef5e8` starts ordered children for
trigger kind0. `001eeea0` converts sustained kind0's duration to remaining
simulation ticks. `001f1c68` decrements them and reports completion through
`001efd58`; `001efa50` advances the parent to its next child. This proves
authored ordering, without measuring live restoration or establishing the
trigger's activation time, filter106 recipients or repeat cadence. Pause,
cancellation and pre-existing runtime state remain separate concerns.

Identifier actions also have distinct native paths. Slowed's embedded
`8080255d` definition has identifier `b8e3a61d`, +50 byte0a and +60 byte1.
`004a0e74` therefore skips direct removal and invokes the guarded `004a299c`
end-state path. That path changes state through `004a269c`, copies runtime
fields and calls `001e732c` when its group predicate succeeds. It does not prove
immediate detachment or eventual removal time. Regen-delay's identifier
`20d02ecc`, +50 byte08 and +60 byte0 permit the direct-removal branch. Effect
presence filters test attachment; an end-state change alone is not absence.

The four passage sources need separate policy from the central shrine blight.
The current script's `entrance-blight` ID refers to `pf_initial_blight`
objects26/27 near (-224.585,169.407,-53.112). Corridor entrance objects94/95
near (-226.801,222.102,-55.265) and outer-tunnel polyp53 near
(-200.644,231.270,-50.996) are distinct authored placements in map bubble9.

The following clear relationships are implemented server reconstruction, not
recovered VM conditions. All indices use registry `41a5545b`.

| Passage | Volume / filter / holder | Destruction source | Static support |
| --- | --- | --- | --- |
| Door | 176 / 98 / 70 | Entrance polyp95, paired with blight94 | Source pose is inside the volume bounds. |
| Outer tunnel | 177 / 105 / 77 | Outer polyp53 | Source pose is inside the volume bounds. |
| Reactor | 174 / 102 / 71 | Reactor[1] polyp89, paired with blight88 | X/Y association; source Z is slightly below the volume. |
| Reactor tunnel | 170 / 104 / 73 | Reactor[0] polyp92, paired with blight91 | X/Y association; source Z is below the volume. |
| Reactor hall | 175 / 103 / 72 | Both reactor sources89 and92 | Hall lies between them; requiring both is conservative policy. |

The packages contain one reactor floor/fence pair, objects38/39, for the three
reactor passage volumes. Clearing one source therefore removes that source's
holder demand while retaining the shared floor and hall. Door and outer-tunnel
floors are independent. Source rearm uses the existing object Restart command;
old generation and observation-epoch deaths cannot clear a replacement.

Malok refresh is deferred until the entire admitted primary C06 packet and its
existing clear outbox have finished. Every record in that packet sees the
authority copied before dispatch; publishing a replacement between its actor
and object records would let an old source death disable the replacement.
The Chalice adapter therefore drains old clears first, coalesces same-packet
thresholds, then publishes one fresh cohort. A failed clear receipt postpones
replacement; a failed refresh receipt retries its existing outbox once.
Scene changes, observation resets, retries and completion cancel deferred
refreshes. Malformed, unbound, old-generation-only and auxiliary packets cannot
flush a primary refresh. The [superseding source freeze and validation](../captures/rpcs3/analysis/20261009-blighted-chalice-batch-policy/validation.json)
cover both encoded record orders, previously unseen sources, current one-shot
destruction and publication failures. The regression reproduces the old
actor-first failure against the preceding source freeze.

Filter106 includes players and excludes those with attached Shadow Touched
identifier `d1cbdbbd`. Its config `80d576ce` is a controller descriptor with
native definition `8080069e`, rather than an authored predicate vector. Native
predicate consumers and the embedded modifier identifier ground this wire
policy. The recipient choice is reconstructed: it allows native regeneration
after miasma attachment ends, without adding an unsupported regen-delay
exclusion. The holder applies the existing client-owned regeneration entity.
The restoration wait must not be combined with the separate 3.5-second paused
regen-delay countdown into a guessed global cadence.

Retail guides support destroying blights to create safe areas and recurring
central blights with attendants. The [mechanics account](https://destinygamewiki.com/wiki/Blighted_Chalice)
describes three central sectors returning as Malok loses health. Extending that
refresh to the four passage sources is explicit server policy; the original
activation/reset VM and exact retail passage timing have not been recovered.
Behavior tests check isolated clears, both-source hall clearance, rearm,
generation guards, completion and retained Husk progress. These checks do not
prove native holder cleanup, eventual slowed detachment, full modifier attribute
effects, live regeneration cadence or reward timing.

The Chalice carry handler recovers only the currently required Tomb Husk after
a completed, current bound-death batch. Same-batch accepted deposit wins over
destruction, preserving earned lock progress. Focused tests cover all three
locks and both record orders. Ordinary335 has since earned all three native Tomb Husk pickups and deposits.
The [third-Husk receipt](../captures/rpcs3/analysis/20261010-chalice-upper1-route-diagnostic/native-husk3/receipt.json)
and adjacent independent review preserve two fresh elite kills, current quota2,
selected-character carry parenting and the accepted third-lock interaction.
All four installed Chalice aliases are now explicitly registered:
Nightfall87/level42, Heroic327/level41 and direct335/level36,336/level40. They
preserve distinct activity hashes, installed mode metadata and authored
insertion112. Nightfall has no matchmaking search; Heroic uses the existing
exact-hash weekly reward policy. The [registration check](../captures/rpcs3/analysis/20261009-blighted-chalice-registration/four-alias/validation.json)
binds the corrected batch-policy snapshot to all four aliases, admitted-roster
checkpoints, completion identity, generated readiness and admitted player-entry
publication. The independent70-row coverage leaves only the six SABER and four
Echo Chamber aliases unregistered in that exact snapshot. No native
Chalice gameplay acceptance or deployment to the frozen Undying trial is claimed.

Validate the retained raw fields with
`python3 captures/ps3/analysis/20261008-blighted-chalice/validate_status_policy.py`.


The ordinary335 Director card is natively selectable on the disposable level40
account with owned incomplete39320 and AtGates stage400 (native_values119). The
[starting-state proof](../captures/ps3/analysis/20261009-chalice-starting-state/README.md)
records the asset mapping, unchanged unrelated profile/offer/history state and
actual level36 Normal card/selection. This is an authorized offline starting
state; it does not establish a retail quest transaction or quest completion.
Gameplay and final status cleanup remain separate native acceptance.

Ordinary335 trial2 earned the opening Taken clear, first Hive wave, first Husk
deposit and second-wave floor/thrall clears (21 kills, zero deaths). Two upper
Wizards were not seen from the tested views. Their exact live squad
installed selector7/attachment5 and native death markers matched the authored
contract; neither those reads nor positive BODY fractions establish rendering
or targetability. Package door joins ruled out the distant rune-exit devices as
pocket doors. The client later returned to Orbit during inactivity-duration
renewal: the original900000ms was restored, then the replacement refused the
gameplay-stage guard before writing. Refresh genuine digital and analog input
clocks before restoring the original duration while gameplay is active, or stop
the game first. The [stopped-trial receipt](../captures/rpcs3/analysis/20261010-chalice-husks/chalice2-idle-loss-teardown.json)
preserves earned progress and the exact ordering without claiming full strike
completion or a recovered render predicate.

The clean quest-credit build's ordinary335 trial3 has earned the same first
Husk and floor/thrall clears (22 kills, zero deaths). Its remaining upper cohort
contains a Wizard and Knight. The [loaded receiver and actor association](../captures/rpcs3/analysis/20261010-chalice-interface-association/README.md)
are qualified through exact unit, export, method and lifetime guards. Earlier
component-relative zero reads used the wrong receiver and do not establish
missing AI. The separately reviewed [policy-byte comparison](../captures/rpcs3/analysis/20261010-chalice-stage-policy-review/native-method-policy-comparison.json)
found identical zero triples for the Wizard and visibly active IntroMalok;
those bytes have no recovered render or activation meaning.

Fresh centered views from the [measured raised socket](../captures/rpcs3/analysis/20261010-chalice-interface-association/native-raised-socket-current-view-v2.json)
and the [current Knight view](../captures/rpcs3/analysis/20261010-chalice-interface-association/native-upper-knight-current-view.json)
end on solid geometry. They establish obstructed sightlines, not invisible or
immune enemies. The [bounded method2 export](../captures/rpcs3/analysis/20261010-chalice-interface-association/native-method2-vector-boundary.json)
returns a vector in canonical PPC despite an empty decompiler result, but its
selector and coordinate space are unresolved. No independent render/physics
frame or authored first-deposit-to-upper0 stage link is established, and no
source correction follows from these negatives.

One distinct [camera-tracked Lift](../captures/rpcs3/analysis/20261010-chalice-interface-association/native-raised-socket-tracked-lift.json)
from the measured socket platform maintained fresh current-target aim throughout
the jump. Three raised samples aligned the native camera forward vector within
0.18 degrees of the target direction, but their centered rays still met a solid
support beam. The player settled with the same owner and physics body; no shots
or encounter progress occurred. This closes the earlier held-angle Lift's aim
limitation without establishing render absence or a justified policy change.

The exact-earned selector8/attachment6 comparison subsequently produced visible
upper0 elites, actual kills with disclosed positive BODY .10 assistance, native
consumed quota0→1→2, and real Husk2 pickup/deposit. The
[native receipt and independent review](../captures/rpcs3/analysis/20261010-chalice-upper-route-diagnostic/native-husk2/receipt.json)
support promoting this authored broader movement alternative for upper0 only.
The required count2, objective, member selection and first-admission lifetime
remain unchanged. This is reconstructed movement policy, not a recovered retail
selector or stage schedule. Firing-area polygons are not proven impermeable
confinement volumes.

The [production validation](../captures/rpcs3/analysis/20261010-chalice-upper-route-promotion/validation.json)
and [independent acceptance](../captures/rpcs3/analysis/20261010-chalice-upper-route-promotion/review.json)
pin two leaves on the clean quest-credit parent, all four alias projection and
duplicate controls, unchanged upper1, full BAP/game, pinned staticcheck0.8.1 on
those package paths, format and build. The old-population control fails all four
alias tests. A separate upper1 comparison subsequently preserved the original Knight kill
and33/0/locks2 history, invalidated only transient observations through normal
Resume, and admitted two new members with selector8/attachment6. Both were
visibly exposed and actually killed with disclosed positive BODY .10 assistance;
new quota0→1→2 then real Husk3 pickup/deposit advanced35/0/locks3 and the hunt.
The [native receipt](../captures/rpcs3/analysis/20261010-chalice-upper1-route-diagnostic/native-husk3/receipt.json)
records the prior Knight as historical rather than fresh quota. This separately
supports the minimal upper1 movement policy, retaining count2 and lifecycle.
All three Husk locks are independently verified. The later completion evidence
below qualifies travel, Malok, quest credit, rewards and Orbit separately.

The [upper1 production validation](../captures/rpcs3/analysis/20261010-chalice-upper1-route-promotion/validation.json)
and [independent acceptance](../captures/rpcs3/analysis/20261010-chalice-upper1-route-promotion/review.json)
pin its separate two-leaf promotion on the accepted upper0 parent. Four alias
controls retain quota and generation; replacing only population with parent7/5
fails them. Full BAP/game, affected-package staticcheck0.8.1, immutable Go
formatting, build and all5882 source hashes pass. Production promotion does not fabricate travel, boss death or rewards; the
later exact-earned continuation required that remaining native gameplay.

Circle40→Hall of Wisdom104 is now natively verified with49 kills, zero deaths
and all three Husk locks retained. The
[compact native receipt](../captures/ps3/analysis/20261010-chalice-wisdom-earned-continuation/native-circle-to-wisdom/receipt.json)
and independent navigation review separate a failed, unverified relocation to
a resident source connection tuple from the later natural landing that passed
fresh full physics. Three ordinary movement segments from that measured lower
floor produced Current104, the Hall title and saved Wisdom scene3. The route
runs near Z−64, below the previously inspected upper Circle paving; the closed
rubble Hive leaf also remains closed in retail footage. No door-opening or
physical gate causality is established. The
[reusable route](../tools/input_examples/routes/blighted_chalice_circle_to_wisdom.json)
uses only measured native floors and excludes the failed nominal source tuple.
Hall104→Shrine72 is also natively verified: ordinary travel around the metallic
East/NE/West corridor produced Current72, the Shrine title and saved outer-blight
scene4, retaining49/0/locks3. The
[boundary receipt](../captures/ps3/analysis/20261010-chalice-wisdom-earned-continuation/native-wisdom-to-shrine/receipt.json)
keeps the failed nominal resident104 row608 relocation and its unverified journal
separate from a later independently qualified actual standing floor. The
[measured west-bend route](../tools/input_examples/routes/blighted_chalice_wisdom_to_shrine.json)
uses that source bubble's actual floor; it has been schema-validated but not
replayed. No foreign72 landing or invented door state was used. The later ordinary completion used actual entrance-blight destruction, six
worshiper deaths and Malok combat; none followed from travel alone.


The final ordinary335 owner trial is complete on source 4108/server 6cac. Its
[compact receipt](../captures/ps3/analysis/20261010-chalice-native-completion/native-completion-rewards-orbit.json)
retains real entrance-blight destruction, six owned worshiper deaths/quota 1→6,
both Malok health gates and the final owned terminal followed 0.501287 seconds
later by current-generation retiredzero. Native BODY 14→12→11→4→3→2→1 preceded
death. Three positive Malok BODY operations (.80/.27/.10) and four worshiper .10
operations assisted actual controller attacks; no zero BODY or quota/progression
write supplied completion. Results showed 58 kills/0 deaths/12 precision. Owned
quest39320 objective 0→1/revision 1→2 and Acheron SR5/Agema Type0 delivery once
are retained; actual held-Triangle input reached visible Orbit with reward
queue/outbox 0 and FK0. The exact earned 49/0/locks3 snapshot was preserved before
fresh native admission. Owned teardown is complete. The
[independent final review](../captures/ps3/analysis/20261010-chalice-native-completion/review.json)
accepts the original native bodies, stopped backup/all49 tables, Results/Orbit
and teardown. Optional encounter, exhaustive wipe/variant and recovered
retail-selector parity remain separate limits.
