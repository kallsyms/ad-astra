# September26 public-world generation

## Scope and source selection

Replaced non-Lair Patrol admission/initialization/travel and public-world scene
replay with the shared generated selected-account core. No commit, deployment,
console writes or emulator run was performed in this lane. The parent owns
remaining Lair/Tower-probe migration, global audit, remote trials and Docker
cleanup. Other agents' dirty work was preserved.

Content comes from the exact855 manifest registrations through
`prepare_manifest_package_view.py`, not the highest installed package union.
The existing owned a3950x workspace was used. Independently verified missing
squad definitions:369 Cosmodrome tags/23 blocks and312 Venus tags/20 blocks,
no integrity issues. New normalized catalogs retain definition tag/SHA256 and
member category names/entity alternatives. Existing full scene catalogs retain
resource groups and authored names. Scenario roots: ambient80cca6a0 and80ff42f4.
The physical PS3 was not needed: the required sources were already verified.

`tools/public_world_catalog.py` follows component808007bc+44 to definition
808012d9. Native+1c is the808014d6 member array, stride28. Each member has three
80801348 alternative arrays at+04/+0c/+14, **stride12**, not4. Candidate+00 is a
relative pointer to80800406 entity-tag payload. Candidate+04/+08 intent remains
unresolved and is not treated as actor demand. Pool lengths describe alternate
entities, not authored placement counts or retail desired counts.

## RE and policy boundaries

Read-only Ghidra project `destiny`, EBOOT.1.24.elf SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`;
CA-only provenance:
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No patched executable was created. Analysis-only save-thunk NOPs were discarded
by read-only headless execution; they resolve false nonreturning GPR/FPR saves.

Decompiled0020e684,002489e8 and00246540. The first reads authority+48;
002489e8 uses the1664525/1013904223 LCG and upper16 bits for candidate scoring.
00246540 collects candidates and dispatches scorers through table012e1d58 using
definition byte+11. This does not recover retail server encounter scheduling or
member demand. The explicit local actor budget defaults16 (configurable through
`-world-population-budget`, maximum256); it is unrelated to the reference's six
active Venus squads. Seed-stable ordering and one actor per valid category are
reconstructed solo policy. First objective row activation is likewise local
policy, not a claimed native default. Capture populations and seeds are never
runtime constants.

For object predicates, schema80800952/root01184708 proves an unknown biased
2-bit enum at+00 and uint32 hash at+04. Headless reference/pointer search at that
root found no consumer; address-load search did not establish semantics.
`HashFilterPredicate.Unknown00` remains zero (wire1), not an invented operator
name. Typed object arguments reuse80802140 filter-reference and8080279a fields;
remaining field intent is retained under the existing Unknown/Field convention.
Sequence state uses the already recovered00c8e164/00c8d988 marker/clock behavior.

For event2665, inspected registration00293da8 and table01aa95e0.018e46a8 is
bitmask data, not a function pointer. Reference/scalar2665 searches did not
recover the generic event consumer. Direct hardware evidence establishes
Shore C12 connection16/frame56632, character200000000ef35ec8 and primary
79d97fdd/29/20; scanning every S05 on that connection contains no79d97fdd.
Routing now validates associated mission source/primary, character, selection
and map instead of granting the auxiliary a primary registry.

## Entry effects and delivery evidence

Audited June16 Mothyards host-state response45310 and host-scene45461;
Shore host-state56457 and host-scene56543; July28 Venus auxiliary request13960
and its response burst. Mothyards stable filters are
`obj_placement_m2_o1._object_filter` (tokeneaa339a4) and `of_m01_handler`
(31cad01c). Shore pairs include `obj_m2_o2b_placement._objects[0/1]` with
filters61/62 (c9a2ca78/9742d95d), and `ip_bounty_dry_sea2._object` with filter60
(83afccf8). Venus `m2_trigger_object_filter` uses75dc8d45. Existing Steppes
three object/filter pairs are reused. Each is resolved by authored registry/name
and serialized structurally. Public-event approach volumes are enabled as
observation sources, without claiming an implemented event scheduler.

Host-state Mothyards119 and Shore106 sequences, and Venus69 sequences, all had
marker255/start−1/empty arguments/null source. Initial generation now explicitly
installs stopped sequences, once per retained scene. Later commands/clocks survive
refresh/reentry. New entry snapshots do not preserve captured player observations.

Venus admission's18 pilot actors were disabled with generation0 and null routes;
no performance activations were present. Six positive squad records in authored
object80ff4a57 were middle/cliff/gate-steps Vex support, simple pillars-cave,
simple overhang-hill and Fallen cliff-ruins. Their names/keys/definitions and
historical demand evidence are in the prior story content handoff and new
normalized candidate catalog. Corresponding disabled pilot names are recorded
in the new content evidence. This supports an **inference of resident population
for these observed templates at this admission**, not an assertion that every
dropship-named template can omit delivery. The local controller requests authored
members directly and does not recreate retail arrival/transport scheduling.
Actual rendered population, death/despawn semantics and dropship behavior remain
remote acceptance risks; nonzero demand alone is not a gameplay pass.

## Ownership, protocol and regressions

`publicWorldState` is per-main selection/catalog/character, not a shared Strike
world. Scene demand, seed, generation, cleared state, static effects and later
commands survive refresh and closed-owner replacement. A new selection is fresh.
Exactly one live auxiliary can observe each scene. Source Requested-only updates
keep their Current scene; a target without Current admits Requested. The new
full-handler regression exercises both live sockets, target snapshots and repeated
source preloads. Missing admitted lifetime is an error, never constructor fallback.

Mothyards mission binding was incorrectly map0 (Skywatch); it is authored map6.
A regression verifies valid map6 role3 ownership and rejects Skywatch binding.
Warmind Shore forwarding verifies primary resource ownership without ambient
registry leakage; full64-bit foreign players and stale/closed owners are rejected.

Found a shared peer publication bug: C15's78-byte JoinDescriptor was passed to
strict60-byte ParsePeerRecord. It now uses the existing JoinDescriptor parser,
preserves Unknown3C in membership, and publishes only its typed PeerRecord.
Membership owner tokens must belong to a live same-generation auxiliary/character.
Malformed descriptor lengths and foreign/stale service owners are tested.
Multiple distinct current/requested transport identities do not overwrite the
single local peer publication. Server-issued service tokens are no longer
replaced by an unvalidated incoming selected-account token.

### Publication scope follow-up

The original delta-only publication helper could let a late old-world Current
replace a staged target within one selection. Added `publicPeerSelection`, owned
by the investment publication lock: full world reference -> typed descriptor,
origin/owner service; primary Current/Requested choose the preferred transport.
Auxiliary reports supply descriptors and cannot choose another transport. Target
reports before primary preload are retained and published once selected; preload
before target C03 retains the source until the target description arrives.
Unowned preparatory descriptors cannot replace a confirmed live auxiliary owner.

The direct publication regression covers both orders, simultaneous Current and
Requested, a late same-selection source update, source close, selected-target
close/cancellation and replacement. Reservation credentials stay stable, while
obsolete queued dials are cancelled and fresh descriptors use the replacement
lease. The target test uses connection identity0 with valid full account and
character keys. `peerScope` now revalidates the current activity lease as well as
selection/character binding. Lair must reuse this finer reference/owner selection
layer when adding shared host/guest transport, not publish every auxiliary delta.

## Removed paths and next-lane dependencies

Deleted `patrol.go`, `patrol_global.go`, `patrol_probe.go` and their obsolete
replay/probe tests. Removed `patrolBootstrapChoiceProbe`, `sendPatrolSensorProbe`,
`patrolSceneProbe`, `PatrolSensorProbeFile`, `-patrol-sensor-probe-file`,
`tools/patrol_sensor_probe.py` and its producer tests. README instructions were
updated; historical captures/progress logs remain evidence.

All nonempty `-activity-authority-override` values fail. Explicit retired names:
`dreadnaught-touchdown`, `dreadnaught-patrol`, `patrol-plains-oasis`,
`patrol-plains-oasis-staged`, `patrol-plains-oasis-mars-prep`,
`patrol-plains-oasis-mars-activation`, `patrol-plains-oasis-forced-destination`,
`patrol-plains-oasis-cosmo-access`, `patrol-plains-oasis-split-index`,
`venus-ishtar-portable`. `cosmodrome-patrol-venus-carrier` launch is rejected.
Nonzero `-activity-key` captured-membership overrides are also rejected; current
validated selection supplies generated identity.
Direct generated `mars-exclusion` and `cosmodrome-patrol` launch selectors remain.
Peer-reservation and remote-host switches remain live generated transport policy.

The former Mothyards/Shore adapters were renamed `legacy_lair_mothyards.go`,
`legacy_lair_mothyards_host.go`, `legacy_lair_mothyards_handoff.go` and
`legacy_lair_shore.go`. Their captures are still used by the isolated legacy
Restoration/Lunar **Lair owner**. Generated Patrol/story requests and unknown
requests cannot fall through to that dispatcher. These are not claimed removed:

- Mothyards primary/secondary source-setup, prepare, peer, ready, member;
  host setup/state/authorize/member-3/member-4; primary/secondary/host scene.
- Shore primary/source setup-source, preload, empty-peer, ready, peer, authorize;
  source-member; host setup/state/authorize/member-3/member-4; source/host scene.
- Seven direct reads remain in those adapters: Mothyards source setup and peer
  source rewrite, Mothyards scene; Shore source setup, peer source rewrite,
  phase fixture and scene fixture. `restoration.go` still loads its selected
  phase fixture. Lair projection/private-scene dependencies remain next lane.

**Mandatory Lair integration:** guests must attach to the host's ambient state,
not create one solo controller per guest investment stream. Retain exclusive
observation owners/source groups and lease generation during host/guest transfer.
Adopt authored resource-group provenance before the shared scope filter. No
socket-count/arrival inference should be carried into that migration.

## Verification

Temporary parity assertions passed and were removed:10 complete S12 membership
rows and9 complete S01 global rows across nine public preparation/authorization
bursts; every matching stopped-sequence and named-filter record in five entry
bursts; complete named interaction-object authority prefixes. Captured sensed
suffixes are deliberately omitted. Generated populations, identities, seeds,
clock values and constructor-only inactive records intentionally differ and are
not described as byte-identical capture replay.

Permanent tests cover bounded nonzero demand, absent/initial-zero observations,
cleared demand retention, seed/generation preservation, repeated entry,
closed-owner replacement, new-selection lifetime, source/target overlap,
Mothyards map ownership, Shore primary forwarding, stable effects retained across
replacement, malformed/foreign peer descriptors and stale selections. The
extractor tests reject malformed bounds/classes and distinguish alternatives
from demands.

Final checks for this lane passed: full `v2/internal/bap` (18.606s) and
`v2/internal/app` (0.840s), focused public-world/publication/admission race tests
(9.989s), pinned staticcheck v0.8.1 across `./...`, 20 Python catalog/package
provenance tests, formatting of all present tracked and untracked Go files, and
`git diff --check`. No emulator, deployment, commit or push was performed. These
checks do not establish visible population, retail delivery scheduling, or live
bubble traversal; remote gameplay acceptance follows the remaining Lair/Tower
migration under the orchestrator.
