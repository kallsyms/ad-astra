# October 8: installed PS3 strike implementation and acceptance

## Scope and work queue

User requested all installed strikes, researched from retail guides and static
packages/native code, followed by end-to-end RPCS3 acceptance on a3950x and
a7950x. Player assists and guarded boss-health preconditioning are explicitly
authorized for these trials. They are test assistance, not server mechanics;
each proof must disclose them and distinguish a full run from a targeted check.

- [x] Commit previous work: `e9d970bee63ca290030d7b745cd8e619c2b1cf07`.
- [x] Run exact-revision pre-push checks and push `main`.
- [x] Check final GitHub Actions result: all checks, image publishing and deployment passed.
- [x] Inventory installed activities, variants, scenes and native contracts.
- [x] Prepare isolated, level-40 unlocked accounts and clients on both hosts (Director visibility verified; individual launch gates remain in acceptance).
- [ ] Generalize existing mission adapters without changing accepted behavior.
- [ ] Implement and statically verify each strike below.
- [ ] Dynamically verify each strike's entry, progression, boss, rewards and exit.
- [ ] Run final checks and document precise acceptance limits.

Initial installed-node inspection found 14 distinct strikes and 21 selectable
variants. The public manifest contains later-platform entries; it does not define
this client's installed scope. The inventory research will record the exact
joins in `notes/strike-reconstruction.md`.

| Strike | Static implementation | Native acceptance |
| --- | --- | --- |
| The Devils' Lair | Existing; review against new contracts | Prior proof; new review pending |
| The Summoning Pits | Initial implementation and focused behavior/projection tests pass | a3950x: Hellmouth load-in confirmed; encounter trial in progress |
| The Nexus | Initial implementation and focused behavior/projection tests pass | a7950x: build3 load-in confirmed; encounter trial in progress |
| Winter's Run | Pending | Pending |
| Cerberus Vae III | Pending | Pending |
| Dust Palace | Pending | Pending |
| Will of Crota | Initial implementation and focused behavior/projection tests pass | Pending available host; exact final-death observation required |
| The Undying Mind | Pending | Pending |
| The Shadow Thief | Pending | Pending |
| Fallen S.A.B.E.R. | Pending | Pending |
| The Sunless Cell | Pending | Pending |
| Shield Brothers | Pending | Pending |
| Echo Chamber | Pending | Pending |
| Blighted Chalice | Pending | Pending |

## Baseline validation

All tracked Go files passed gofmt and the staged diff passed whitespace checks.
An exact `git archive` of the committed revision passed on a3950x with Go1.26.3:
SQLite and PostgreSQL17 `go test ./...`, staticcheck v0.8.1, the full Python tool
suite with CI-pinned dependencies, inventory Node tests, and the Chromium
inventory browser test. Temporary PostgreSQL was removed after the checks.
GitHub CI: https://github.com/kallsyms/ad-astra/actions/runs/37771097646.

The requested Sol6.1 model is not exposed by the agent tool. The user was
notified; initial independent research/framework/host tasks use Astra xhigh.
The newer explicit request for parallel work supersedes the older one-agent
repository coordination instruction. Shared file ownership is assigned before
edits; Ghidra project access and each emulator controller remain exclusive.

Initial free space was approximately85GB on a3950x and37GB on a7950x; no old
experiment data has been removed for this task.

## Isolated account preparation

Both hosts have new owned trial directories at
`/home/nickgregory/d1-strikes-20261008`. Their stopped source database was copied
with SQLite backup, and an untouched baseline was preserved. The selected Titan
already had level40/Light300 and level-progression baseline346000; that baseline
was checked rather than changing only the displayed roster level. Five mapped
destination-history entries and the Taken King account-offer entry were enabled
on these offline copies. Other history, including negated requirements and raid
checkpoint flags, was preserved. No combat/completion observations were injected.
The compact setup record is
`captures/rpcs3/analysis/20261008-strike-trials/account-setup.json`.

The inventory subsequently established70 installed Director/playlist/Nightfall
aliases sharing18 distinct authored scenarios across14 named strikes. Four
additional scenarios are installed remixes, not additional strike names. See
`captures/ps3/analysis/20261008-strike-inventory/activity-matrix.json`.

## Shared launch and completion identity

The exact admitted Director activity hash now persists in the game snapshot and
immutable mission definition. Reopening a saved instance as another variant,
including a zero-hash legacy definition, fails before replaying its outbox.
Completion derives identity from this durable launch, validates any supplied
hash, and chooses only that activity's XP policy. Legacy zero-hash snapshots keep
the prior named policy lookup. Activities without an XP policy can still use
explicit introductory/raid rewards or history credit; they no longer inherit the
first same-named variant's bonus. This does not claim missing retail reward
policies have been recovered.

`investment.OrdinaryStrikeRewards` generalizes the documented Devils' Lair
curated world-gear fallback with a per-strike hash domain. Lair's previous domain
and output remain unchanged. New strike adapters may use it explicitly; it does
not implement exclusive drops, Nightfall bonuses or playlist rewards.

Focused game, DB, BAP and investment suites passed in a separate integration
copy on a3950x. Behavioral coverage includes preserving an admitted variant and
its outbox across restore, rejecting a mismatched completion before recording a
receipt, and reusing the original reward receipt on retry.

Both isolated custom RPCS3 clients reached orbit concurrently. An existing
second RPCN identity was used for a3950x to avoid signing the same RPCN session
out on the other host. Private credentials remain in ignored trial state.
See `captures/rpcs3/analysis/20261008-strike-trials/host-setup/proof.json` and
`tools/strike_trials/README.md` for environment evidence and operation.

The ordinary Summoning Pits (`0ca436da`), Nexus (`c43c973a`) and Winter's Run
(`c43c9739`) now have explicit completion-XP policies of2000/3600/3600 from the
historical GamerGuides pages linked in `reward_policies.json`. These remain guide
fallbacks, not captured PS3 award amounts. No quest, playlist, Taken remix or
Nightfall node inherits them. The investment and DB suites passed after adding
these policies. The catalog test now checks unique supported reward identities
and provenance instead of freezing an arbitrary total number of activities.

## First static mission implementations

Summoning Pits and Nexus now register their ordinary Director nodes explicitly.
Both use typed authored controller bindings, the shared population/checkpoint
adapter, durable script state and completion outbox. Focused checks cover their
required gates, stale/late observations, checkpoint reconstruction and terminal
results. Static review corrected Nexus's first-then-two Servitor staging and
ordinary scene re-entry so an unloaded arena does not leave an empty boss phase.
Pits retains earned wave groups across observer replacement and distinguishes
ordinary re-entry from a wipe that restarts its Ghost defense.

The shared actor-terminal proof was strengthened without making one-shot kills
unfinishable: fresh Ghidra inspection confirmed an enabled unbound fixed actor
reports full vitality while not retired, and zero only after retirement. Thus
acknowledged-generation body zero while **not retired**, paired with an actual
terminal combat report, corroborates the current actor even when introduction
and final incarnations share a combatant hash. No intermediate damage sample is
required for this terminal case. Evidence is
`captures/ps3/analysis/20261008-strike-inventory/actor-terminal-vitality.json`.

Native acceptance is still pending; a compiled script or generated checkpoint
packet is not proof of loaded geometry, living enemies or a completed run.

The first combined strike integration snapshot also passed SQLite `go test
./...` on a3950x. This included the new adapters and early mission scripts plus
the existing server/API/protocol suites; later edits still need their final
exact-tree checks.

Nexus build1 reached launch/loading but could not enter the world: the server
rejected `activity.opening-objective/nexus`. The shared authored adapter now
handles that startup stage and preserves authored lifetime state during the
player-ready transition. A static startup-publication regression was added;
subsequent native trials use a rebuilt binary. This failed probe is not counted
as gameplay acceptance.

The generated-admission startup regression now automatically exercises every
registered installed direct strike: admission, separate or combined native
Ready/Started feedback, production startup projections, the script outbox,
retained selected activity identity, and idempotent repeated readiness. It passed
for Lair, Pits, Nexus and Will. This catches startup omissions before an emulator
trial, without manually manufacturing the lifetime authority under test.

Initial native entry now succeeds on both hosts: Summoning Pits at Hellmouth
(position149.919,83.121,22.155; insertion16/default group), and Nexus build3 in a
controllable Venus world. These are entry milestones, not enemy/gate/completion
acceptance. Ongoing runs retain their exact binary identities; the later shared
quota-retirement correction needs targeted re-entry validation rather than
throwing away otherwise useful core-route evidence.

### Entry corrections from the first native trials

The first-person milestones above did not establish the initial scene policy or
objective presentation. Native Nav Mode identified Nexus insertion80 as Ishtar
Cliffs, not the intended Commons. A cross-bubble static relocation failed its
post-write movement guard and entered unloaded geometry; it was not retried or
counted as successful travel. The Venus lane is correcting the starting scene
and restricting relocation candidates to loaded geometry.

Pits and Nexus also exposed two shared setup omissions. Their objective phase1
left Nav Mode with no tracked objective; established mission presentation uses
phase3 and authored waypoints. The package graph extractor now decodes the
family44 navigation records so those positions come from authored placements.
Separately, the authored input adapter required `purgeReceived` plus a new local
controller observation to enter a scene. Initial entry has no source release,
and player Ready/Started can precede a later purge acknowledgement. Both trials
therefore had playable clients while script `scene` remained empty.

The adapter now reconciles retained player feedback against the exact committed
scene after startup and successful entity-ownership control. It requires the
primary admitted stream, initialized scene, matching player content ordinal,
Ready/Started, and no pending scene or unresolved handoff. It does not fabricate
an encounter sensor report. Repeated reconciliation leaves progress unchanged.
Generated-admission tests now require an entered initial scene without a purge;
additional behavior checks reject wrong identity/ordinal, withdrawal and pending
publication, and release an early ready observation after the handoff barrier
without another C06. Startup, authored-strike, checkpoint and entity-authority
checks passed on a3950x (BAP2.611s). Native confirmation follows in rebuilt trials.

The rebuilt Nexus confirmed Commons120 and the visible “Descend into the
Academy” objective. Its still-empty script scene exposed a second reference
mismatch: initial Current frame286 echoes the admitted spawn-group hash
`811c9dc5`, whereas Commons' authored scene-state hash is `0cbb0ba6`. Primary
Ready/Started frames307/348 correctly report content ordinal15. The scene check
now accepts the exact admitted insertion/spawn pair or the ordinary authored
scene reference. It never treats the default spawn hash as valid for every map.
The independent three-frame fixture is
`captures/rpcs3/analysis/20261008-strike-trials/nexus-initial-readiness.jsonl`.
Startup tests now use the admitted spawn hash rather than manufacturing a
scene-state reference. Native-reference, generated startup, entry publication
and authored-strike tests pass together (BAP1.695s). Existing native trials
continue toward their first private crossings before another necessary rebuild.

A related scene-reference review covered transport replacement into a later
encounter: a completed, server-owned readmission goal can also use a spawn hash
instead of the ordinary scene-state hash. The shared matcher now accepts that
exact resumed scene and completed goal, while rejecting a pending load or a
spawn hash borrowed from another map. Resume/replacement, native-reference,
startup and interaction regressions passed together (BAP2.567s).

The Venus lane's recurrence test exposed a general script-runtime defect:
`json.Unmarshal` into the populated next-state map retained top-level keys that
JavaScript had deleted. Dispatch now decodes its complete exported state into a
fresh map, so cancellation retires a deadline durably. A behavioral regression
cancels, restores, observes a late tick, rearms, fires once, and restores again.
Full game and BAP suites passed with the corrected runtime and current strike
implementations (game15.170s, BAP28.156s), including existing Crota and Lair cases.

### Dreadnaught shared world recovery

The ambient package roots identify `8127e282` as the `hiveship` world scenario,
with primary checksum `ea0883e0`, world checksum `3608a83b`, and 19 authored
states. Its world checksum matches both Sunless Cell and Shield Brothers.
Following state entries, resource lists, placements, indirect configuration
references and squad definitions produced complete sensor and candidate
catalogs without missing dependencies. Verification covered 3,878 tags and 34
compressed source blocks from the manifest-selected package view, with no SHA1
mismatch; the compact report is
`captures/ps3/analysis/20261008-strike-inventory/dreadnaught/package-integrity.json`.

The normalized outputs are `v2/internal/bap/content/dreadnaught_world_sensor_catalog.json`
and `dreadnaught_world_encounters.json`. They preserve source hashes and authored
scene/resource-group scope. The global registry is `4786c0e0`; the population
file has 510 squad candidates across states. These are available definitions,
not a claim that every candidate should spawn. The public population allowlist
has not been expanded automatically, and Dreadnaught strike admission/native
gameplay remain to be implemented and verified.

Embedding that catalog exposed one previously unseen sensed schema, family63
`8080315e`, causing the shared loader to reject all catalogs. The retail ELF
descriptors establish mandatory bool/float32/biased-int32 fields and companion
authority `808030cc`'s biased-int32/bool. They are now included in the shared
structural codec and generator roots. Startup leaves this controller at its
native constructor; no gameplay field meanings or policy were guessed. The
descriptor evidence includes ELF hash and patch provenance in
`dreadnaught/ghost-link-schemas.json` next to the integrity report. Full BAP and
shared-wire suites passed afterward (26.965s/.005s); the full game suite had
already passed on the same source (14.911s).

### Scoped destination spawn maps

To resolve the Nexus route bottleneck, followed Venus destination `81004002`
through map references, resource containers and `808009a2` placement tables.
Unlike the scenario sensor-placement branch, this reaches the previously
decoded player spawn tables with precise map membership. Commons/map15 links
`8100a6d3`, N/GEN/map7 links `8100504f`, and their shared `8100edeb` is empty.
Commons' authored default (-468.5688,-299.6252,27.4492) matches the independently
observed build4 native insertion within2cm. Its southeastern group also provides
better loaded-map approach candidates near (-306,-346,25.5), without inferring
that a direct jump to unloaded N/GEN is valid.

Added `tools/package_destination_map.py`, a complete two-map join with source
hashes at `captures/ps3/analysis/20261008-strike-inventory/venus/nexus-map-spawns.json`,
and small original package metadata fixtures. Three behavior tests check native
position agreement, map isolation/missing dependency reporting, invalid map
indices and incorrect dependency classes. All pass. Resource layer words and
placement transform composition stay explicitly unresolved.

The same exporter subsequently resolved all authored maps for Cosmodrome
(`80cda002`,22), Moon (`80d6e002`,15), Mars (`80d24002`,29), Venus (`81004002`,29)
and Dreadnaught (`8128e008`,20). The latter's root is not package entry2;
structural validation rejected that guess before any output was used. The
`map-<root>-spawns.json` artifacts under the inventory directory retain the
complete joins and package-integrity summaries. They expose1,966 authored player
spawn rows across125 distinct tables, including empty shared tables. These are
navigation/checkpoint research candidates, not1,966 verified teleport sites.

Shared actor-argument and bound-object witness checks passed (BAP1.190s,
game.214s). Review caught a tooling defect during schema regeneration: the
generator's hardcoded roots omitted78 descriptors previously added with
one-off command-line roots. Restored all existing descriptors and replaced that
partial root list with `tools/selected_schema_roots.json`, containing32 independent
roots. A clean retail-ELF regeneration exactly reproduces all307 current schemas;
no old layout changed. This prevents an unrelated sensor addition from removing
world/inventory/timer codecs. The broader shared suites are being rerun.

### Shared mechanics validation and scoped map names

The broad shared suites passed after actor scalar arguments, bound-entity death
witnesses and complete schema regeneration: BAP28.630s, game15.383s,
bapwire.005s. Family22 adds one maintained root (308 schemas); focused device,
reversal, object-device and Crota Hall checks subsequently passed (.594s), as
did FallenSaber game behavior (.175s). These are static checks, not native
strike completion. Nexus build5 independently confirms initial scene `commons`
with sceneEpoch1; both native approach trials still require private crossing
and combat verification.

Extended destination-map export with optional `--scenario`. The exact
scenario+24 string-bank reference and bank+0c English resource decode names
through the existing localized-string codec. This avoids a real hash collision:
1ad5e415 is Ishtar Commons in Venus bank81656cea but Tower Plaza in80c8800a.
All five full destination exports now retain scoped labels; Venus confirms
map1 Ash Coves versus map23 Winter's Lair. Unresolved strings stay null. All46
package-tool behavior tests pass. Coordinates remain authored candidates;
resource membership and a localized name do not prove live collision.

### Bounded ammunition assistance for combat validation

Added `tools/rpcs3_ammo_assist.py`, using existing player-lifetime and full
owned-weapon/magazine discovery. Inspect is default; opt-in writes require a
new journal. Refills affect reserve counts only, bounded by observed total
capacity minus loaded rounds, leaving native reloads/attacks intact. Maintenance
has a600-second maximum and no write is retried after failure. Three behavior
tests use the independent owned-ammunition observation to check loaded-round
preservation, full-weapon no-op, stale generations/ammo races and a simulated
partial-write failure. All pass; native refill/HUD verification is assigned to
the Pits trial and is not yet claimed.

### Native Pits crossing corrects the scene-hash model

Trial3 ordinary movement reached Gatehouse: primary frame1033 changes Current
from16 to96 with hash767553f6, and frame1044 reports Ready/Started player
ContentOrdinal12. The script remained `route-2`, exposing an incorrect shared
assumption from the earlier initial-spawn fix: later travel also carries a
spawn-group hash, not the authored scenario state hash. The scoped Gatehouse
placement table independently contains767553f6. Removed that hash comparison;
scene identity uses the catalog-resolved committed slice and retained player
readiness, with publication/ownership/readmission gates still enforced. A small
native fixture now checks one-and-only-one Gatehouse arrival; negative tests
use actual alternate slice/state identities rather than an unrelated spawn hash.
This supersedes the earlier log's claim that later travel uses a scene hash.

The bounded ammunition trial also passed natively: primaryreserve348→659 with
loaded56 unchanged; ordinary reload gave72/643, followed by real firing72→68.
Special reserve3→13 and heavy0→87 were observed; heavy reload and maintenance
were not yet validated. The Moon agent is preserving compact durable evidence.

### User-requested pause for CLI/model restart

The user requested a temporary pause to restart Codex and obtain the requested
new model. The original baseline commit `e9d970b` is already pushed and its CI
passed; the subsequent strike work remains uncommitted and is preserved.

The corrected scene matcher passed native Pits trial4: ordinary movement from
Hellmouth16 to Gatehouse96 now advances the script to `deploy-ghost`. A guarded
same-map relocation to the authored player spawn near (-3.7,-120,-25.2) established
standing floor and a real Deploy Ghost prompt. Holding Square started the
defense; actual enemies appeared and attacked, and actual combat cleared wave1.
At teardown the persisted state was `gate-defense`, wave2, with15kills/0deaths.
The remainder of the gate, Phogoth, results and rewards remain unverified.

Will of Crota independently reached Forgotten Shore with the correct initial
mission scene. Its approach trial then encountered an emulator stall before
private crossing or combat; no server transition failure or completion is
inferred from that trial. Its agent preserves the evidence before teardown.

The combined BAP/game/bapwire suites passed after the initial Dust/Sunless
implementations and310-schema catalog (29.226s/15.382s/cached). Later Sunless
HUD and earned-door re-entry changes passed focused BAP/game checks
(.623s/.183s). These checks do not replace exact-tree pre-push validation.

Two static leads should be followed on resumption:

- Shadow Thief's authored `ho_boss_damage_spider_tank`, `ho_boss_damage_final`
  and `ho_boss_damage_chase` attach entities80d4dec3/4/5. Their spawn events
  dispatch native damage impulses80d4df9c/d/e. The impulse header has paired
  floats5600/12600/11200 respectively at definition+4c/+50; the exporter currently
  omits these fields while decoding only restoration behavior arrays. Decode
  their native power/scaling/receiver semantics before assuming later Taniks
  appearances require a new arbitrary health setter.
- Shield Brothers' `ho_ultra_health` attaches81276b82. Its spawn event81276ba7
  emits808023ec/dispatch28 with bodysection6dfe676d and response247b889f, the
  exact native50% body response. Determine whether this invokes a response or
  assigns its threshold before using it for boss health restoration. See
  `captures/ps3/analysis/20261008-strike-inventory/dreadnaught/shield-boss-contracts.json`
  and `progress_logs/2026-10-08-venus-dreadnaught-strikes.md`.

Both hosts' owned trial containers are confirmed stopped for the requested
pause, preserving disposable DBs, traces, routes and research. The Moon archive
has verified hashes and SQLite integrity; its final stopped revision is195.
See `progress_logs/2026-10-08-moon-mars-pause-handoff.md` and the Venus/Dreadnaught
handoff above. No new strike is claimed to have passed end to end yet.

### Resumed with Sol 6.1 xhigh

After the CLI restart, the requested `gpt-6.1-sol` model accepted all three
subagent launches at xhigh. The resumed lanes retain the existing work and
ownership: Moon/Mars on a3950x, Earth on a7950x, and Venus/Dreadnaught static work
until a host is handed over. The fully unlocked accounts and archived trial
evidence were preserved. Ghidra access remains serialized across the lanes.

The shared exporter now includes ordinary impulse descriptions, independently
of restoration behavior arrays, and the native event owner/parent target flag.
Three original Taniks impulses preserve their distinct authored amount pairs;
the original Crota relic impulse independently checks category4 and properties9/67.
All47 package-tool behavior tests pass. Compact findings are at
`captures/ps3/analysis/20261008-shadow-thief/authored-damage-impulses.json`.
The damage values are not interpreted as final scaled vitality fractions.
Existing Crota callback evidence was reused before performing a bounded native
follow-up on owner routing, avoiding an unnecessary gameplay experiment.

The user narrowed dynamic acceptance to the main ordinary Director launch for
each strike. Heroic, Nightfall, quest and playlist variants remain implementation
scope, including meaningful behavior differences, but receive static and
behavior-test validation rather than separate RPCS3 runs. This scope was relayed
to all three implementation lanes.

A follow-up inventory distinguishes ordinary Undying Mind node303 from the
Hunger Pangs quest node297 using the exact manifest descriptions and contemporary
player reports. The three installed Mars remix catalogs preserve their original
controller names while changing registries/indices and adding Taken encounters.
The compact structural comparison is
`captures/ps3/analysis/20261008-strike-inventory/mars-remix-structure.json`; this
supports explicit variant adapters, not aliasing the original numeric bindings.

Damage routing research now joins authored runtime metadata80aabd3f method names
to concrete native methods: `process_impulse_event`00436398,
`process_named_event`00436848 and `process_fraction_event`00436b20. The exposed
interface8080206f has a separate binding table; its thunk offsets must not be
equated with those concrete method ordinals. The named-event method moves section
vitality directionally to a named response threshold; linking the Shield holder
to that recipient remains the last dispatch question. See
`captures/ps3/analysis/20261008-strike-inventory/damage-interface-bindings.json`.

Correction to the initial remix inventory: Cerberus's dialog registry changes
83f52850→78ea7633, while its mission registry changes3637bb69→081b2662.
The latter renames global phase paths with `_com01`; all75 original names match
only after that normalization. The current structural artifact and notes record
this distinction and provide explicit replacement objective names.

Variant wiring audit found additional shared work beyond adding registrations:
`handleDirector`, selected mission admission, activity-entry events and gameplay
clock initialization still special-case the ordinary Strike category. Matchmaking
must instead use explicit policy: ordinary/playlist strikes can matchmake, while
Nightfall and the Hunger Pangs Undying quest must not inherit that policy. A
variant needs its exact installed activity/scenario identity, completion flag,
population/modifier policy and quest requirements; an alternate hash alone is
not sufficient. These shared gates remain pending while ordinary adapters and
native trials are completed.

The shared variant gates are now implemented: supported Nightfall and playlist
selections use strike admission, player-entry incidents and initially paused
mission clocks. Matchmaking consults exact registered installed identities;
Nightfall and Hunger Pangs node297 do not enter the public search queue or
advertise its deadline. This does not register incomplete variant adapters or
supply still-pending modifier/quest behavior. Behavioral tests exercise queue
cancellation across ordinary, Nightfall, playlist and quest selections and reject
unsupported selections before mutating the current activity.

The Mars startup test exposed and fixed a real shared lifecycle gap: public-world
mission binding previously exited outside Cosmodrome. Authored adapters now
resolve their world role from exact scene bindings, allowing Cerberus's garage
command to drain only after the proper current-world admission. The combined
BAP/game/bapwire tests passed locally (17.876s/5.923s/.716s) with this fix, the
variant gates, schema311 and Shield Brothers' newly confirmed named-response
health handoff. Native strike acceptance remains pending.

### Shared diagnostic and initializer follow-up

Added `rpcs3_enemy_vitality.py` for explicitly authorized nonlethal target
preconditioning. It derives the named body pool/storage from exact extracted
entity/component resources, binds full native owner/component/process lifetimes,
preserves other pools and journals a single guarded write batch without retries.
The independent Crota storage evidence matches its derived offsets. One-off
mutations rejected malformed pool layouts, foreign component bindings and body/
shield aliases. Focused assist tests passed55; the full Python suite passed354
with the workflow's pinned requirements. Native read-only confirmation on a
new strike enemy remains pending. No new enemy writes were performed in this
follow-up.

The default interpreter initially lacked Pillow during broad test discovery;
rerunning through `uv` with `tools/tests/requirements.txt` passed. This is a local
dependency issue, not a suppressed test failure.

Verified current package extraction of16 activity initializer/startup tags
(5 package blocks, no integrity issues). This exposed stale generic objective
initialization in new strike factories. Exact Activity-node `+44` references now
select the existing authored first-play/repeat-play initializer centrally. The
initializer is not inferred from category: many playlist nodes and Hunger Pangs
use the repeat-play list. Per-node extra variable overlays are recorded as typed
research data but remain unimplemented pending their native enum/overlay join.
The older local startup table differs from the current manifest and is no longer
used as the basis for these findings.

The shared initializer tests matched the independently extracted declarations;
all registered strike startup tests passed. After waiting for the in-progress
Shadow adapter to become coherent, the entire BAP suite passed17.142s; the game
and bapwire suites also passed. A test run during Shadow's intermediate file
creation failed to compile and was not counted as validation.

Device research exposed a second important distinction: family4 object argument
channel2 and family22 controller channel0 both address native physical motion
at device+3f0. The shared constants now name both independently. Agents audited
and corrected their own call sites; this is not a global channel renumbering or
a claim that target1 opens every authored template. Pits trial6 uses the corrected
object-motion channel, while Sunless/Shield family22 corrections are separately
being verified.

### October 8 follow-up: exact per-node modifier values

Recovered native initializer converter002139dc and keyed merge00e49ab8. The
specialized tier and AI-aggression initializers use byte+4 as the runtime enum,
with separate Director use of byte+5. Implemented typed int32/tier/aggression
wire values, exact ordered per-node overlays, and independent descriptor-derived
boundary fixtures. Full BAP/game/bapwire suites passed18.070s/6.008s/1.448s;
`go test ./...` then passed. Staticcheckv0.8.1 reports only the deliberately
unregistered incomplete Echo factory (U1000); this must be resolved through
finished registration, not a suppression. These are intermediate integration
checks while agents continue editing, not the final exact-tree pre-push checks.

Native Pits trial6 is using the corrected family4 motion channel and has
confirmed the enemy-body helper's resource-derived pool layout read-only on a
real actor. Its subsequent attack/gate results are still pending. Will build4
repeated the same vehicle-bay SPU reservation stall; repeating that approach
has been stopped in favor of one guarded authored player-spawn travel trial.
Echo carry RE has not yet found a trusted pickup/drop witness. A bounded native
pickup/drop probe is being prepared for the next explicit host handoff, with
progression kept fail-closed. No new strike end-to-end pass is claimed here.

### Continued integration: Pits retirement ordering and quest-credit persistence

Root independently decoded trial6's incoming C06 and combat reports and outgoing
S05 publications. The six-member left03 cohort was actually allocated, then
native quota consumption preceded the server's zero-demand command. No intervening
server generation or routing change was published. Unowned606/1165 and606/1167
combat reports accompany removal; those reports correctly do not increment
player kills. This rules out the shared retire-cleared command initiating these
removals, but does not establish their cause. Enemy self-destruction remains a
hypothesis. Compact original packets and limits are retained in
`captures/rpcs3/analysis/20261008-strike-trials/pits-trial6-cohort-retirement.json`.
Moon independently confirmed actual movement through the earned physical gate
using channel2. The live run continues toward Phogoth; this is not an end-to-end
strike acceptance claim.

Added named, exact-variant quest credit policy for the three elemental
Sunless sword objectives and the two Shield Brothers objectives. The durable
outbox command is required before the DB transaction can credit an active owned
quest. The decision includes an empty receipt when no matching quest is owned;
retrying it cannot credit a subsequently acquired step. Counter changes reuse
the existing quest mutation logic within the same transaction. No new reward,
XP, or quest-successor policy was inferred. The common authored adapter now
accepts explicit unique quest combatant bindings for dynamic squads and emits
scoped quest kill evidence before the existing fixed-actor terminal event.
Shotgun classification and Warden identity-to-element joins remain lane work;
these hooks alone do not claim the quest variants are complete.

Meaningful DB checks cover wrong activity/variant/owner, missing outbox command,
idempotent partial brother credit, timed-objective pair persistence, empty
receipt retries, and absence of invented XP. Existing quest behavior passes
following the transaction-helper extraction. The full DB suite passed on local
PostgreSQL17 (24.734s), using a disposable instance on127.0.0.1:55483, and the
shared DB/investment/game/BAP suites passed on SQLite. These were integration
checks during concurrent work, not final exact-tree pre-push validation.

Root statically joined the three Warden candidate placements to their intended
quest roles: squad0 selects Blood of Oryx/cleaver, squad1 Blood of Oryx/boomer,
squad2 Taken/arc_rifle. The three guide descriptions uniquely match
Thracu/Arc, Heolstor/Void, Adleg/Solar respectively. The exact typed placement
arguments, verified FNV preimages, per-resource hashes, all three candidate
sets, guide links and inference limits are durable in
`captures/ps3/analysis/20261008-strike-inventory/dreadnaught/warden-identity-join.json`.
This avoids guessing from numeric squad order. The native display-name table
and shield enum remain unrecovered; neither the join nor guide establishes
exact spawn thresholds.

Further quest-credit review found command IDs are scoped to one game instance,
whereas quest event receipts survive it. The new receipt key now includes the
instance ID. A behavioral check completes the two brother objectives in separate
instances with the same local command ID; all focused quest-credit tests pass.

The Echo Director probe prompted a test-account setup audit. The original
preparation enabled only Taken King offer248. Verified source80a5f249 maps
Dark Below to account-offer222 and House of Wolves to223. The compact join is
`captures/ps3/analysis/20261008-strike-inventory/account-expansion-offer-join.json`.
The ignored preparation script now includes all three for the explicitly
fully unlocked disposable account; live databases have not been edited by root.
An inactive nearby HoW node does not prove the Echo node lacks entitlement.
Public Director-book geometry places Echo95 units right and85 above Nexus,
which was handed to the live controller to verify the correct activity card.

### Continued integration: Director discovery and owned-objective unlocks

The Director group exporter now decodes presentation predicates separately from
Activity-node requirements. Exact Echo294 group state3 requires character
history935, while state4 separately requires completion949. Venus's retry
confirmed the normal level36 card became selectable after discovery935; no
completion flag was granted. The first corrected boot froze in orbit before
launch and was restarted with the unchanged LLVM profile; that emulator freeze
was not counted as strike evidence.

Native00c5a448 resolved the source-less Sunless0e0f, Shield0e0c and SABER0e13
flags: their8080479f arrays enable runtime flags while the corresponding owned
quest objective is incomplete. The item definition's+10 component carries an
objective-definition index, which is separate from the objective value selector
and runtime unlock ID. All three ordinary discovery quests already exist in the
item/objective catalogs. Their package hashes, manifests, block integrity checks,
field layouts and native producer addresses are preserved in
`captures/ps3/analysis/20261008-strike-inventory/director-quest-unlocks.json`.
The exporter accepts an optional80a5f242 catalog to annotate such predicates;
notes now replace the older unnamed-requirement interpretation. No serving
runtime-flag override was introduced.

Named ordinary completion credits reuse the existing durable strike outbox and
quest mutation transaction. They cover the installed aliases of these three
strikes, require persisted completed encounter state, and neither infer quest
XP nor use the old fixed500XP story adapter. Focused DB tests verify no credit
before earned completion and correct active-step completion without new XP;
the earlier ownership, variant, empty-decision and retry tests remain passing
(0.760s). Script command producers are being added by their respective lanes.

Multiple same-kind aliases exposed a nondeterministic pre-admission default.
The shared kind lookup now names ordinary installed nodes explicitly, rejects
unlisted ambiguous variants, and keeps exact bound launch policies authoritative.
Focused default/alias/adapter/startup checks passed2.858s. This is an integration
check, not final exact-tree validation.

### Ordinary-only dynamic scope and resumed integration

The user limited live acceptance to each strike's ordinary Director launch.
Alternate playlist, Heroic, Nightfall and quest identities still require their
appropriate implemented policy and static checks; none is being counted as a
separate gameplay trial. Registered the verified Sunless73/281/320,
Shield74/282/321, Nexus85/315 and Winter86/316 aliases using the existing
parameterized factories. Their exact levels and retry/completion identities
pass the focused alias checks. Ordinary Sunless, Shield and SABER quest credit
now also includes the installed playlist identities; special sword/shotgun
credit remains restricted to its exact quest activity.

Following the control-session recovery, the existing Undying Mind303 trial on
a3950x was still playable, with the original server binary and encounter. The
same visual-driver conversation resumed; bounded player vitality, super and
reserve-ammunition assistance uses new journals. The lower-garden route is
being measured through actual walking. No end-to-end acceptance is claimed.
Echo294 on a7950x remains in a loading investigation after an automatic224→80
request; source-scene ownership is preserved while native transition predicates
are being examined. No guessed requested-scene publication has been added.

The first full Go run failed during linking because the local filesystem ran
out of space. Removing reproducible Go build cache allowed `go test -p2 ./...`
to pass. Focused alias/quest-credit checks then passed after the additional
registrations. All354 Python tool tests passed. Staticcheck identified three
unused legacy selection constants, which were removed; Echo's unregistered
factory still remains outstanding until its interaction/load implementation is
ready. These are intermediate integration checks, not final exact-tree checks
or a claim that the strike rollout is complete.

### Lower-garden native progress and object-parent feedback

Ordinary Undying303 continued in the existing a3950x trial. Actual rifle and
Striker attacks cleared the opening squads and all three first-wave squads;
native progression entered `lower-wave-2` at revision459. The second wave visibly
spawned. A compact partial proof records binary provenance, assistance and the
limits in `captures/ps3/analysis/20261008-strike-inventory/undying-lower-first-wave-proof.json`.
This is not lower-garden exit or end-to-end acceptance. Bounded player health,
super, reserve-ammunition and camera assistance remain diagnostic; no enemy
vitality or mission-state writes were used in this trial.

The remaining object-filter dispatch audit led to a more direct carry candidate.
Family4 requested value80800478 reads the bound entity's attachment parent at
+2c, reports its presence, and resolves its direct player parent's character key.
Native00140540 clears that field and unlinks the parent's child list on detach.
Live equipped weapon entities confirmed the parent relation; the player's64-bit
key matched the exact disposable character runtime key. Pickup getter004d4fdc
reads the same parent while its component state is nonzero. Renamed the typed
response fields `HasParent`/`ParentCharacterKey`, preserving wire decoding and
the existing independent bound-death proof. Focused Object/Authored tests passed
1.444s. The semantic contract and limitations are recorded in
`captures/ps3/analysis/20261008-strike-inventory/object-parent-sense-contract.json`.
Actual charge pickup/drop feedback and deposit authorization remain pending.

The fresh Echo probe kept its player playable while Requested80 waited for
spatial admission. Later incoming damage and death explain the earlier apparent
load stall; no server loading workaround is justified by that evidence. The
Venus lane is repeating the ordinary launch with assistance ready at first
playable ownership, then proceeding to its charge probe.

Subsequent intermediate checks after removing all four unused selection
constants and adding Echo factory variant checks: staticcheck0.8.1 passed, and
the full DB package passed against PostgreSQL17 (24.919s). Temporary local
PostgreSQL was stopped. Final exact-tree validation still remains before push.

### Blighted Chalice phase correction and exact-player filter

Guide cross-check found that the draft Malok script's thirds were unsupported.
The [mechanics account](https://destinygamewiki.com/wiki/Blighted_Chalice) places
attack changes at75% and25%, and replenishment at each10% loss. The script now
uses the first conservative four-bit observations below those thresholds,
keeps replenishment independent, coalesces large hits to one current refresh,
and rejects repeated/healing-induced replenishment. Focused game tests passed.
The BAP adapter and native Malok acceptance remain pending; this does not prove
that the installed scalar values already drive all three attacks.

Added native808005f2 exact-player SensorReference serialization, reconstructed
from the unpatched PS3 1.24 ELF descriptors and earlier00286a28 RE. The writer
rejects unresolved and non-family12 references. Native parent report to carry
mapping is separate work; this codec does not by itself prove a held relic.

Focused exact-player filter and object-sense tests passed (1.436s), including
invalid-reference rejection and the independently constructed descriptor vector.

### Ordinary Undying Mind lower defense earned clear

Director303 reached revision644/lower-wave-3 after41 real kills, then
revision714/travel after54 real kills and0 deaths. All four final-wave groups
reported earned clear. Harpy cleanup used bounded player-camera aiming and
actual rifle attacks. The last Axis Hydra's shield and natural rifle damage
were visible before its body pool was nonlethally reduced to0.02 using the
resource-validated helper; a subsequent actual rifle hit caused death and the
travel transition. No mission sensor, quota or completion counter was edited.

The measured lower courtyard route successfully replayed with normal guards.
Physical gate passage and the remainder of the strike are still pending.
Compact provenance is in
`captures/ps3/analysis/20261008-strike-inventory/undying-lower-defense-proof.json`.

### Malok value-input join and static travel recovery

Package inspection now links Malok AI input5 (`boss_phase`) to expression
output1 through the entity wiring table. The shared event/AI getter exporter
preserves these ordinal spaces and the unresolved getter words. Fresh read-only
Ghidra inspection plus exact ELF disassembly confirms equality operator4 at
00239e7c/0023a044; child attack semantics remain open. The focused package
suite passes49 tests, including a native Malok fixture and corrupt-count case.
The contract is `captures/ps3/analysis/20261008-strike-inventory/malok-ai-value-contract.json`.

Undying's visual route repeatedly reached blocked ledges after the earned lower
defense clear. Destination root80d24002 exported all native player-spawn bindings
for maps13/25/11 with no missing source tags. The compact coordinates/provenance
are `captures/ps3/analysis/20261008-strike-inventory/undying-authored-spawns.json`.
A supervised guarded relocation to map13 default spawn[-608.745,-1063.511,-240.402]
settled on the loaded floor with unchanged live scene104 and playable camera4.
This is travel assistance, not proof of lower-door passage; the ordinary walk
through the gate and subsequent upper encounter remain pending at this point.

### Undying navigation limit and corrected decoder trial

The first Undying303 trial retained the earned54-kill lower-defense clear,
but navigation near[-581,-1089,-246] ended with the native inactivity return
to orbit. It is not an end-to-end pass. The source-side default spawn was safe;
the paired-spawn approach did not yet prove a lower-to-upper crossing. Analog
travel alone was insufficient to preserve this trial; subsequent supervised
travel must include ordinary digital interactions.

Device initializer808028fa now exports its exact relative device-group string.
The native map placements identify dg_lowergarden_door near[-804,-1233,-241],
dg_door_lowergarden near[-425,-855,-178], and dg_door_hypogeum near[-419,-717,-161].
The obstruction near[-581,-1089] therefore is not established as any of these
mission-controlled doors. Compact joins are in
`captures/ps3/analysis/20261008-strike-inventory/undying-map-door-bindings.json`.

A second trial uses the corrected selected-state decoder binary SHA256
15baeb0541430cbcb8ffc02331fff3f6072952bfdd6c7a8a990ef3535b1fdee9.
It also contains the isolated Echo charge-report probe registration; that
registration does not authorize deposits and is not a production completion
claim. Client remains the baseline signedmanifest patch manifest above.

### Malok fallback graph and transition sequence correction

Further static inspection corrects the earlier graph1401 "default" label.
Interface80d580d4+10 names fallback graph110. Native00233b98 appends it at
00233dc4 when named-input admission has not selected a replacement graph.
The interface's80801485 rows join sequence hashes, paths and resources. The
exporter now retains these rows and the fallback ordinal.51 package tests pass,
including the independent native Malok interface and malformed-array rejection.

Fallback graph110's phase1 gate2614/node5384 reaches sequence-node5386:
action10944/op08/parameter10 ->808014aa ->fe73c0a9 ->80d58106,
`phase_2_transition.sequence.tft`. Its subsequent node5388 emits action10949,
op4d/parameter14 ->eb9afc50 ->80d55ddc, Taken Knight fire-breath.
Phase2 gate2607/node5379 reaches node5381/action10934/op08/parameter9
->0ccd4632 ->80d58104, `phase_3_transition.sequence.tft`.
The durable Malok contract now preserves these joins and corrects its graph
label. This supports native phase numbering; projectile behavior and actual
Malok acceptance remain pending.

Undying trial2 passed its initial encounter through actual rifle and assisted
Striker attacks and entered lower-wave-1. The targeting guard correctly stopped
on a killed Harpy's lifecycle change; server kill count corroborated it. Local
disk exhaustion interrupted trace mirrors and one post-attack screenshot.
`go clean -cache` recovered3.7GiB of rebuildable cache; the remote native client
and server continued. Root restored the complete trace mirror from the server
and resumed the same visual-driver conversation. This is ongoing partial
validation, not an end-to-end pass.

### Blighted Chalice native population binding

Added finite population policy using installed squad categories and distinct
selector/attachment ordinals. Wormway selector6/row4 binds lower-floor sets;
selector7/row5 binds upper ledges. Bounds were inspected in80d57aad's decoded
80800633 resources before assigning those policies. Renamed script group aliases
from speculative Knight/Wizard subtypes to floor/upper roles. Malok introduction
and final arena each allocate exactly one fixed actor and zero dynamic boss
members. The named boss-phase update uses the shared retained-scalar projection
and does not replace the live actor. Focused BAP/game Chalice tests pass.
The activity adapter and carry/deposit integration remain unfinished; these
population helpers are not evidence of a launchable or accepted strike yet.

### Chalice adapter construction and carry integration

Added the generated Chalice scene/initial-state/objective/effect adapter around
scenario80d54fdb. All13 installed Moon slices, authored door controllers, native
objective/activity-point references, fixed introduction/finale Malok actors,
finite Hive waves and miasma cohorts resolve against the exported catalog.
Population counts remain explicit reconstruction policy. Malok stage changes
patch the retained named scalar through shared ActorArguments; they preserve
its live actor and route. The authored terminal phase is end_reactor_phase,
not a generic end_phase. Focused projection/serialization checks pass.

Integrated the shared carry-binding API for all three Tomb Husk keys. Deposits
start disabled with empty filters; only the exact current native parent plus
current roster identity can authorize them. This depends on the native Echo
pickup/drop/re-pickup proof recorded by the Venus lane. Restoring the Pits now
also emits the physical unlocks already earned before a checkpoint/re-entry.
The adapter is not registered yet and does not have a native Chalice pass.
Miasma holder/debuff semantics and full arena behavior still require validation.

Undying ordinary303 trial2 has reached lower-wave-3 through real controller
attacks, with no deaths at the latest observation. Player health, super and
reserve-ammunition assistance are bounded and journaled; guarded camera aim
performs actual ADS/fire. A target lifecycle guard stopping immediately after
a kill is checked against traces and squad/DB state rather than blindly retried.
This remains partial-run evidence, not a completed strike claim.

The three central miasma sectors now use exact authored family58 volumes:
left171, right172, center173 in41a5545b. Their family33 filters101/99/100
restrict family24 holders75/74/76 to players inside the corresponding volume.
Holder configs80d576de/dd/df all bind native status entity80d57713 at definition
+0x40; ho_regenerate separately binds80d57714. Generated blight activation and
clear also enables/disables each sector's floor/fence objects and holder.
This recovers the spatial binding; live debuff behavior remains unverified.

Undying trial2 lower defense completed at instance revision493,54 kills,
0deaths, phase travel, all four third-wave cohorts cleared. Wave major entity
80d12491/damage80d12494 owner133923221 was explicitly lowered nonlethally to5%
body remaining (both independent storage values), then killed through actual
rifle attacks; this is assisted mechanics evidence, not a damage-balance pass.
The repeat native authored map13 default spawn relocation settled successfully.

### Undying lower-to-upper transition confirmed

Trial2 crossed from lower13/scene104 to upper25/scene200 through ordinary pad
movement, with server revision496 entering upper-residents. The useful authored
approach is b72b95e3 at[-608.5,-1085,-244.8], not the recessed default spawn.
After walking east, a southward sidestep and two short Striker lift sequences
cleared the low obstructions by the orange structure. The last approach was
[-553.72,-1080.55] and ordinary northward movement reached[-553.78,-1070.88],
showed Darkness Zone and triggered scene200. No load-boundary or completion
state was written. The measured approach and documented input sequence are in
`tools/input_examples/routes/undying_mind_lower_exit_approach.json`.

The loaded upper map's authored player spawn1d9e6fd1 at
[-471.4402,-911.2761,-201.9238] also passed guarded landing validation. This is
an approach to the next encounter, not evidence that its enemies or gates pass.

### Seamless Current initialization barrier (Undying upper garden)

Trial2 earned54 kills and crossed104->200 with ordinary controller input.
Upper enemies remained absent even near authored upper spawn716941ba. That
first guarded hop settled0.42m below the authored point and correctly reported
a failed position check; read-only inspection found a stationary visible player.
It was not blindly retried or treated as an encounter pass.

Read-only native sensor inspection found21 pending family17 global timers in
66dc83e1 (indices106,108,...146), while205 other sensor updates remained queued.
Upper squad commands had been sent correctly. The timers had received reset1
before their resources existed in the lower garden, then reset0 at the seamless
upper Current. No intervening negative Current had cleared the shared
ClientSceneInitialized flag. Native001df358's scene-wide barrier therefore
prevented all subsequent commands from applying. Compact evidence:
`captures/rpcs3/analysis/20261008-strike-trials/undying-upper-initialization.json`.

The shared Current handler now invalidates initialization when the committed
slice changes. Retained authority is supplied again; duplicate Current reports
do not restart initialization. A behavior regression reproduces the old failure
and passes with the correction, including duplicate-current behavior. Focused
PhaseScene/InstalledStrikesStart/AuthoredStrikeScene/Compound/EntityAuthority
checks passed. This changes no encounter counts, sensor gates, or progression.

Stopped owned trial2 client84390 and server after retaining
a consistent DB backup. Trial3 starts corrected binary SHA256
4c7d1b9c6976c69fe6c77a1e415dbd9476f00ffcb657d09da06e8d725999cff0,
from the exact prior trial source plus the Current fix and regression test;
new client PID143678 uses the same baseline patched executable. Native recovery
and upper acceptance are pending at this entry; no end-to-end pass is claimed.

The full current-worktree BAP and game suites passed after that correction
(20.613s and7.071s). An isolated remote source-only copy could not run fixture
checks because its capture/progress fixture directories were absent; that run
is not counted as validation. The complete local checkout supplied the fixtures.

### October 8, continued Undying trial3 validation

The corrected build's warm launch earned13 actual kills and reached
lower-wave-1. Bounded aiming uses guarded player-camera writes and normal
L1/R1 controller attacks, with reserve-ammo and player vitality/super assists.
It never advances mission state directly. The client then returned to orbit
through its inactivity watchdog during an interruption before defense-wave
continuation. This partial run does not validate the upper initialization fix.
A subsequent menu-script attempt selected Exclusion Zone; screenshot review
caught that before launch. A supervised correction selected the ordinary
Level20 Undying Mind card. Fixed-duration menu paths still require visual
confirmation because cursor acceleration and map panning affect their result.

### Holder relationship export and Chalice passage inventory

Rechecked the raw native holder definitions while the Undying combat sequence
ran. Correction to the earlier arena note: the entity field is definition+0x44,
not+0x40; +0x40 contains0x6c in these resources. All eight miasma holders
80d576d9..80d576e0 bind80d57713. Regeneration holder80d576e1 binds80d57714.
The compact arena artifact now includes all eight volume/filter/holder joins,
including five passage regions. No activation policy was inferred solely from
those names. The encounter exporter now follows this typed holder entity edge;
24 encounter-export tests pass, including an independent two-holder fixture
that distinguishes the two status entities.

### October 8 ammo-maintenance pre-write race

Undying's live ammo-maintenance helper repeatedly stopped when ordinary firing
changed loaded/reserve counts between the initial sample and the pre-write
check. The run continued consuming reserves, eventually reaching2 primary
reserve rounds. The helper now distinguishes binding changes from count
changes: unchanged equipment with a count race suspends that iteration before
any write, then takes a fresh sample. Equipment changes and all errors after
starting a write remain fatal. Four focused behavior tests pass, including a
firing race with no write followed by a successful fresh-sample refill, stale
ownership, and uncertain partial-write failure. Deployed to the owned a3950x
trial helper directory; no server flag or mission behavior changed.

### October 8 continued courtyard validation

Trial3 second warm launch retained ordinary303 selector and instance
`undying-mind-daf7504fbd9c95a91f59991793e78afd`. Normal walking and Striker
lift reached the open courtyard floor[-744.3513,-1149.2437,-259.9326].
Rifle attacks from there advanced wave2, reaching35 kills/0 deaths. The
measured route is `tools/input_examples/routes/undying_mind_lower_open_floor.json`;
its exact teleport replay is pending. An expired bounded ammo assist left the
rifle empty; read-only inspection established0 loaded/0 reserve. A fresh
guarded reserve assist restored actual attack progress. No mission state or
enemy health was edited during this courtyard sequence. Upper validation and
end-to-end acceptance remain pending at this entry.

The same launch reached lower-wave-3 through actual kills. For its final
major80d12491 (owner1861976530), the opt-in enemy vitality helper verified
entity/damage contracts and changed only the two body fractions to positive5%.
Target component1615940944, body addresses1615942144/1615942228; shields and
mission state were unchanged. The resulting kill still requires normal attacks.
The journal remains in this disposable trial; this is disclosed preconditioning,
not a full-health combat claim.

At53 kills, the client returned to Orbit with the native inactivity dialog.
Repeated real ADS/fire/reload plus memory-assisted camera aiming did not satisfy
the movement watchdog. This is a validation-loop failure, not an upper-garden
pass. The next bounded courtyard loop includes ordinary camera-stick and short
forward/back movement between bursts on the measured floor. Do not remove the
client watchdog or add durable strike checkpoints to avoid repeating this run.

Third warm launch `undying-mind-8a3b2a6e4b4e31dc3315a197b48b8d8d`
selected the ordinary Level20 card, retained corrected server4c7d1b9c, and
entered scene104 with fresh guardian301694987. The measured open-floor hop
passed all landing guards. Fresh bounded player assists started; the next
combat loop uses6-second actual firing bursts with native stick movement.


### October 8 delegated Moon/Mars takeover and Chalice partial status graph

Moon/Mars worker took exclusive ownership of a3950x during trial3's third warm
launch. The inherited bounded controller ended at26 kills/0 deaths. Read-only
inspection and a screenshot showed empty primary ammunition; a fresh owned
reserve helper restored rifle combat after the previous helper had exited.
Player health and Striker-super intervals were renewed only after their older
bounded helpers had ended, with new journals. ECS relocation did not weaken any
post-write identity guards.

A later loop left two living Minotaurs. The identified parent was stopped,
its bounded aim child finished, and the pad was cleared before supervised
ordinary walking and an actual Striker super. The mission advanced naturally
to lower-wave-2 at28 credited kills/0 deaths. No enemy vitality or mission state
was edited in this takeover sequence. The corrected scene-initialization
binary remains4c7d1b9c; upper native acceptance is still pending at this entry.

The partial Chalice regeneration graph is now durable in
`captures/ps3/analysis/20261008-blighted-chalice/regeneration-status-contract.json`.
It includes entity/component hashes, native view bindings, event tree and the
324-byte restoration impulse. Trigger0's sustained0 has3.7-second active
duration but zero initial delay; sibling one_shots0 independently has zero
initial delay and invokes80d554ce (80802976 mode0, body1/shield1, no full-other-pool
gates). This does not recover repeated timing, filter106 recipients or passage
activation policy. An independent two-tag fixture preserves this separation;
26 encounter-export tests pass. The earlier partial-extract export fix also
retains unresolved controller bindings instead of crashing or inventing edges.


### October 8 native Undying Current recovery and upper combat

The Moon/Mars-owned third warm launch cleared lower-wave-2 at44 kills, then
completed all lower-wave-3 support groups. At56 kills, the final Axis Hydra
80d12491 received one guarded, positive5% body-only preconditioning operation;
all four native shield pools remained full. A subsequent actual rifle burst
at2m aim height killed it, bringing the native total to57/0 deaths and earning
lowerCleared/travel. Target-camera assistance stopped correctly when that
owned entity retired. No sensor, completion or mission state was written.

Replay inspection between each individual jump input initially stretched the
Striker lift interval until the player landed. Bounded uninterrupted chunks and
an explicit remote d1script for Cross/release/Cross while moving forward crossed
the low rocks. Ordinary northward strafe from[-557.2327,-1084.2871,-244.8608]
reached[-557.2281,-1072.9443,-244.9664], triggering104->200/upper-residents.
Native rpcs3_sensor_catalog --require-initialized passed:226 loaded sensors,
zero pending initial authority and zero queued updates. Upper66dc83e1 had155
loaded sensors, including all21 formerly blocked timers. The exact corrected
server binary, source scope, assists and compact timer witness are preserved in
`captures/rpcs3/analysis/20261008-strike-trials/undying-upper-current-recovery.json`.

The authored upper approach passed fresh landing guards. Native Goblins and
Hobgoblins appeared; an actual Striker controller super raised57 to61 credited
kills, followed by four rifle kills to65. The four-super-kill witness is a later
section of the same recovery artifact. Brief opt-in emulator decision pauses
are disclosed separately and do not count as uninterrupted stability evidence.
The ammo helper stopped correctly on the paused lifecycle. A fresh renewal was
made only after first-person camera/ownership returned. Health and super helpers
were renewed after their older bounded processes exited; component movement did
not weaken post-write guards. Upper clearance, Cyclops, final boss and rewards
remain unverified at this entry.


### October 8 Chalice status dispatch and distinct countdown contract

Extended the offline encounter exporter with808028b6 activation and periodic
pattern edges grounded in native00c87d28/00c87ea4. The independently extracted
resource fixture preserves activation versus periodic dispatch, a0.5s slowed
attachment poll, conditional identifier predicates, a paused3.5s countdown and
its separate1s rate-only start poll. All27 encounter graph tests pass. Compact
resource hashes, bindings, native field offsets and typed graph are in
`captures/ps3/analysis/20261008-blighted-chalice/shadow-touched-pattern-contract.json`.
The countdown is80d55695/identifier20d02ecc, initially rate0; absence of slowed
b8e3a61d sends rate5 without resetting duration. This is distinct from the
regeneration entity84's3.7s sustained action and its zero-delay restoration.
No repeated regeneration cadence, filter106 recipient policy or passage
activation schedule was inferred. Native Chalice registration/acceptance is
still outstanding. The offline exporter remains exclusively owned by the
Moon/Mars worker for this status extension; no shared server code changed.


### October 8 user-requested Moon/Mars shutdown for CLI restart

At02:10UTC October9, the last bounded actual rifle burst killed the remaining
nearby upper Hobgoblin and raised the native total to67 kills/0 deaths. Earned
upper clears were sq_stair_a/b/c/d; the phase remained upper-residents.
The final state witness is appended separately to the Current recovery proof.
Cyclops, upper clearance, boss and rewards remain unverified.

The measured upper stair floor[-416.3668,-825.0504,-187.5527] had been reached
through real walking/jumping. Its first guarded replay wrote the position but
correctly failed camera-orientation settlement under incoming attacks. No
blind retry or weaker guard was used. The new route and compact landing record
explicitly preserve that failed/unverified replay. After a fresh owned-camera
read, ordinary movement continued. One later Luna decision timed out; its
controller exited before supervised movement/rifle attacks took over.

On the user's stop request, the current bounded rifle child finished. All three
owned ammo/health/super maintainers were identified and stopped; no controller
or camera child remained, and the pad was cleared. tools/rpcs3ctl.py stopped
owned RPCS3 PID143678 and reported no process. Owned client/server containers
were stopped, leaving only ignored evidence and coherent disposable DB backups.
Ghidra had already been explicitly released; its short read-only helper export
saved no project changes. No commits or pushes were made.
The exact ignored resume handoff is
`.d1/handoffs/moon-mars-drive-stop-20261008.md`; durable acceptance remains
`captures/rpcs3/analysis/20261008-strike-trials/undying-upper-current-recovery.json`.
A fresh Director launch restarts the strike; the saved DB is evidence, not a
native upper-garden resume checkpoint.


### October 8 resumed CLI session — ordinary Undying trial4 restart

The Moon/Mars owner resumed the stopped a3950x pair only. Custom RPCS3 PID46
uses the accepted signed-manifest ELF/patch manifest, LLVM PPU/SPU and Vulkan.
Server SHA256 `4c7d1b9c6976c69fe6c77a1e415dbd9476f00ffcb657d09da06e8d725999cff0`
retains the proven positive-Current scene initialization correction and predates
the unrelated managed carry retirement change. Network redirection remains the
isolated `172.29.108.0/24` trial. A new ordinary Director303 launch was confirmed
on screenshots and persisted instance `undying-mind-df98e1210e639455d755c82ede10feb9`
(activity51311972). The previous stopped67/0 upper-residents proof remains a
separate witness: this launch has no saved upper checkpoint and must re-earn
the lower encounter. No mission, sensor, completion or checkpoint state write.
New ignored evidence and trace are under `.d1/runlogs/undying-trial4/`; fresh
player ownership and a new Luna conversation are required before driving.

### October 8 resumed session: Hunger Pangs owned objective credit

The mode audit established installed node297/hashf9988d64 and quest
raw38955/public951387322 -> objective2970726348. Read-only verified native
package extraction independently joined sole squad80d0abcb membera9226ab6,
entity80d0ad5f, controllerd50aa1c1:1:45/sq_named_knight, to placed AI
80801333 initializer combatant3699bd3d in all three tiers. Compact raw bytes,
package/catalog hashes and claim limits are preserved in
`captures/ps3/analysis/20261008-strike-inventory/undying-morgath-quest-binding.json`.

Only Hunger Pangs binds the trusted selected-player terminal incident. The
script keeps positive controller demand admitted until terminal and quota
observations corroborate one authority generation, then emits one
undying.morgath credit without requiring unrelated boss death. Exact-hash
policy uses existing persisted outbox and owned-objective mutation; there is
no Essence item/XP grant, DB implementation change, or native variant claim.
Focused Undying/Hunger tests and complete game, BAP, investment and DB package
tests passed on an isolated exact source copy on a3950x. The initial broader
copy lacked existing capture fixtures; after copying captures/ps3 and
captures/rpcs3, BAP passed34.002s. Game passed15.431s, investment0.218s,
DB9.628s. Live ordinary303 binary stayed4c7d1b9c6976c69fe6c77a1e415dbd9476f00ffcb657d09da06e8d725999cff0.

Fresh trial4 separately earned lower57/0, crossed104->200 by native strafe
at[-556.990234,-1072.098022,-244.969589], and initialized all226 loaded
sensors with initial_pending0/update_pending0. Its guarded upper approach
passed before actual upper combat. Earlier67/0 remains a distinct stopped
trial witness. No Cyclops/boss/reward acceptance is inferred.

Review addendum: Hunger Pangs observation/re-entry regressions passed0.493s.
Partial terminal or completed quota survives observation-epoch restart only
when the corroborating authority generation matches; a replacement generation
cannot bank old proof. Ordinary scene departure retains admitted terminal
proof but clears quota getters, requiring fresh scoped quota after re-entry.
This preserves earned proof without weakening generation boundaries.

Native trial4 reached66/0 through an actual close Minotaur Striker kill, earning
sq_bottom_1. The subsequent Luna descent toward sq_bottom crossed a fatal
ledge. Driver stopped on playable-camera guard and native solo checkpoint
restarted upper, sceneEpoch3,66kills/1death, upper clears reset, lower retained.
All old assistance processes exited; fresh player2113634867 was rediscovered
before new bounded health5/ammo5/super5 journals. Prior65/0 evidence is a
pre-fall witness, not final trial state. No completion acceptance inferred.

### October 8 resumed trial4: earned upper checkpoint recovery

Native supported entrance-ramp walking reached the five-Goblin floor near
[-578.740,-1035.583,-234.944]; real Striker earned sq_bottom and 71 kills.
The measured bottom-floor route passed guarded replay from the known upper
approach. A separately measured native Minotaur approach also passed its
first replay; actual close movement to 4.82m and Striker killed fresh
Minotaur1308328467, earning sq_bottom_1 and 79 total kills. Neither route
bypassed failed guards or changed enemy HP.

The higher stair obstruction was solved by reproducing the old successful
ordinary walking detour: south/east near [-453,-879], then north/east
serpentine steps to [-414.536,-833.973,-187.759]. Real rifle killed the last
Goblin and both higher Hobgoblins, reaching 82 kills/1death with earned
bottom,bottom_1,stair_a/b/c/d at sceneEpoch3. Fresh compact evidence appends
these states separately from the pre-fall65/0 sensor witness. All6-series
player assists ended normally after600s; fresh health7/ammo7/super7 were
independently rediscovered before further combat. Three upper majors remain,
then Cyclops/Hypogeum/boss/results; no full strike pass claimed.

### October 9 trial4: top approach and unloaded-support recovery failure

Authored map25 player spawn14d6e821 at[-386.8,-669.1,-169.3] passed its first
unchanged guarded replay inCurrent200. Subsequent native west/north walking
retained supported floor; `undying_mind_upper_top_spawn.json` records this
approach only. A bounded continuation of the same Luna thread later crossed
natively intoCurrent88/boss-room at sceneEpoch4, still upper-residents82/1
with all six earned upper clears. No major/Cyclops/boss completion followed.

Native reverse walking retainedCurrent88. The farther passing upper-approach
request was rejected before any write by the250-unit limit. A distinct measured
higher-floor request,[-414.536,-833.973,-187.759], then applied once but failed
post-write stationarity verification: map25 collision was not loaded in88.
Independent fresh read confirmed the same owned player falling belowz-1742 at
about100u/s. The write was not repeated, guards were preserved, and assists had
been deliberately stopped before the relocation. Native recovery controls are
being tried; no death credit or checkpoint recovery is inferred from the fall.
Compact failure evidence is appended to
`captures/rpcs3/analysis/20261008-strike-trials/undying-trial4-current-upper.json`.
Tool/route documentation now requires supporting collision already loaded in
the source scene; a coordinate measured safely in anotherCurrent is insufficient.

Independent pre-launch checksum regression now compares29 Moon/Mars nodes,
nine catalogs and both Primary/CurrentWorld globals against native package
header provenance. Cerberusordinary's older catalog lacks header provenance,
so a small independent extraction fixture preserves scenario80d000f1 SHA and
words8/12. Focused remote BAP test passed0.255s; no production checksum changes
were required. Partial Chalice global checks do not claim registration/native
mission acceptance.


### Fresh Undying attempt 5 — upper residents and Cyclops terminal blocker

Ordinary Director303 instance `undying-mind-f14c9f0130ddb4ba6e7cf7a91c8cd320`
earned 57 lower kills and crossed Current104→200 with actual paired Cross/Lift
and stick input. All 226 sensors loaded with zero initial or update pending.
Guarded higher-floor and decoded near-major terrain landings passed in loaded
Current200; independent settled physics and ordinary movement qualified the
latter, followed by actual close Striker attacks and rifles earning all three
majors. A short same-thread Luna southeast detour exposed the final stair Hob.
Real shots reduced its body to .7210758; one positive 5% body precondition and
an actual eight-second rifle attack earned 76 kills, zero deaths and Cyclops
phase.

Cyclops resources `80d0b4a9`→`80d0b4ab`, bound actor `66dc83e1:2:9`, were
independently validated. Real rifle fire reduced body to .93836135 and the
active-generation native getter reported 14. One strictly positive 5% body
precondition followed by actual rifle fire ended the entity, but terminal tags
`606/2279/180` were unrecognized and the persisted actor had zero body vitality,
`retired=true` and no accepted terminal. Phase stayed `cyclops` at 76/0. This
is a progression blocker, not accepted Cyclops completion. No mission, sensor
or completion writes or guard changes were made. Compact current proof:
`captures/rpcs3/analysis/20261008-strike-trials/undying-trial5-native-progress.json`.

During independent terminal review, the native inactivity watchdog returned
the client to Orbit. Tiny ±.3 stick pulses and reload without need had produced
only about .004m displacement. The player health and ammo helpers stopped with
`unsupported player camera/lifetime`, correctly retaining their strict guards;
they did not expire normally. Their journals and the native inactivity UI were
preserved. Future waiting intervals require full measured movement. The partial
76/0 does not create a saved Director checkpoint.


### Moon/Mars native combatant identity and bounded Chalice review

The independent C12 producer reconstruction now proves that actor +0x04
carries the resolved 80801333 initializer +0x10 value, falling back to the
AI interface +0x04 on sentinel. Placement names, fixed member hashes and
initializer +0x14 feed separate fields. The compact source is
`captures/ps3/analysis/20261008-strike-inventory/fixed-actor-combat-identity-native.txt`;
`cyclops-combatant-identity.json` in the same directory retains typed joins
and raw spans for all three authored tiers. The Moon/Mars factory corrections
are Cyclops 4a7bc317, Taken Necromancer 177e24da and Goliath ddc332db. The
Mind's explicit override 98628da9 remains valid.

This also corrects an earlier interpretation in the Hunger Pangs binding: the
retained Morgath bytes place 915f60d2 at initializer +0x10 and 3699bd3d at
+0x14. The adapter and script now use 915f60d2; the independent binding fixture
keeps both fields, and regressions reject the separate +0x14 value. Exact
quest/activity/objective policy and persisted credit behavior are unchanged.
Focused Go verification awaits the coordinated remote snapshot containing
the shared terminal/observation fixes. No variant gameplay acceptance is added.

The bounded Chalice review retained embedded 8080255d definitions at
most-derived definition +0x144 for Shadow Touched and regeneration. Interface
+0x54 identifiers are d1cbdbbd and 3f10af51, respectively; these differ from
the most-derived +0x238 activation signal, which is sentinel in both, and
+0x5c activation-helper flags, which are zero in both. Raw spans and native
consumer decompilations are in
`captures/ps3/analysis/20261008-blighted-chalice/modifier-identity-contract.json`
and `modifier-native-consumers.txt`. The parent-counter helper does not prove
subordinate attribute production, filter 106 recipients or five passage
activation/clear policy. Chalice remains unregistered and has no native pass.

The a3950x client remains in Orbit after trial5's watchdog return; there is no
controller or player-assist process running. Its 76 kills / 0 deaths, earned
upper resident groups and unresolved Cyclops terminal are preserved separately
from these source changes. The next ordinary Director 303 run will use a new
reviewed binary after contextual tag 2279 and getter ordering are resolved.

### October 9: sparse squad generation and combined snapshot checks

The Dreadnaught Founts fixture exposed a sparse identity problem after ordinary
respawns. Native `62f33e56:1:22` supplied generation 2 once, then omitted it in
the final fresh consumed `[1,1]` delta. The current implementation caches only
received generation scoped to the sensor and published authority, enriches only
newly committed current-epoch C06 deltas, and invalidates the proof when
authority changes. It does not replay quota or default generation to authority.
Prepared command copies clone the cache. Multiple same-sensor records retain
their ordered, per-sequence freshness and identity proof.

Independent regressions decode both exact received C06 bodies from
`captures/ps3/analysis/20261009-dreadnaught-trials/sunless-founts-sparse-generation-native.json`,
exercise five observation resets, reject absent/mismatched/changed identity and
quota replay, and verify failed prepared authority cannot mutate live proof.
Focused BAP checks including these and Moon/Mars identity/quest tests passed
on a3950x in 0.985s against source manifest
`0fdf2d48bac74ed6c6ee99a1777f6905cf69a19c17e4ec5a09de4316c28fef45`.

The broader exact-snapshot checks found missing `progress_logs` fixtures in the
snapshot selection and a genuine shared retired-zero regression: the new path
also admitted ordinary cleanup records. DB tests passed in 10.526s, but BAP,
game and investment packages did not pass; no binary was built or deployed.
The shared reviewer owns the narrowly scoped correction. The retry is built
from the immutable first source copy plus reviewed patches and the required
small evidence files, excluding concurrent next-snapshot carry changes.
Native Founts recovery and fresh Undying Cyclops progression remain pending.

The corrected combined snapshot passed all four complete packages on a3950x:
BAP 33.677s, game 14.610s, investment 0.190s and DB 9.561s. The final two new
BAP regressions now classify the exact captured ordinary Crota producer rather
than changing tags on an incompatible special-event payload. The reviewed
production patch restricts retired-zero corroboration to the independently
decoded special lethal class; ordinary cleanup remains rejected. The server
build succeeded with SHA256
`10c4a31136cc819707c13cac4a87a6668184a9be3c36cbfeb982203524d12354`.
Exact file hashes, source manifest
`7822ac3d3450965d09485ddc0e97dc951cb2ac57eb84a11dabca8ad08bbf3384`,
commands and limits are preserved in
`captures/rpcs3/analysis/20261009-strike-integrated-build/validation.json`
and its sibling `source-manifest.json`. This adds no native gameplay pass or
full-repository CI claim.

Before the new trial, the old client was stopped through `rpcs3ctl.py`, with
no controller or assist running; the owned server container was stopped.
The coherent trial5 DB backup is
`/home/nickgregory/d1-strikes-20261008/server/undying-trial5-final-20261009-063057.sqlite`,
SHA256 `219a85f4697a2663a43127c3b06038922781ef569e4950d2c36d33782133196f`.
Its trace directory was archived under
`server/traces-undying-trial5-final-20261009-063108` on the same host. A fresh
ordinary Director 303 launch uses the existing disposable account and creates
a new mission instance; the old 76/0 partial state is evidence, not a checkpoint.


### October9 trial6 integrated Current acceptance

Ordinary Director303 trial6 on reviewed10c4/source7822ac3d earned the lower
clear at51 supported kills/0deaths. The Axis Hydra received one guarded,
strictly positive5% body-only operation with all shield pools preserved, then
died from actual rifle attacks. Native4s northward movement crossed104→200;
upper-residents retained the earned lower clear. The native initialized catalog
passed226loaded/0initialpending/0updatepending, including155 upper sensors.
The first actual upper rifle kill brought the supported counter to52/0.

A newly measured, stationary Current104 corridor floor at
[-551.0441,-1082.1575,-244.9868] passed guarded replay. Its route requires
loadedCurrent104 before any write, then uses ordinary movement across the
boundary separately; it avoids repeating the rock passage in later trials.
The copied older corridor controller's obsolete lift action had stopped at a
ledge; native uninterrupted Cross/release/Cross scripts recovered without
weakened identity/physics guards or unloaded destination writes.

Exact build, native counts, body journal summary, sensor metadata and limits
are preserved in `captures/rpcs3/analysis/20261008-strike-trials/undying-trial6-native-progress.json`.
This milestone does not establish Cyclops, boss, results or rewards acceptance.

### October9 trial6 actual upper and Cyclops acceptance

Frozen server10c4/source7822 ordinary303 instance `undying-mind-fa60d6aa73e640d1efa1ba90faffe964` earned all seven upper resident squads at69kills/0deaths using validated loadedCurrent200 floor hops, actual rifles and close Striker attacks. First positive1%body preconditions were limited to freshly guarded live targets, with native shields retained. The Cyclops first received actual rifle damage: current generation1 getter body14/retiredfalse established boundWitness. One positive1%body-only operation then actual rifle fire produced the typed contextual terminal and retiredzero seq8. Persisted killReported, allowsRetiredDeathWitness and upperCleared are true, phase travel. The aim helper stopped on expected target ownership/lifecycle change; no guard was weakened. Special terminal remains excluded from universal statistics classification, so69/0 is retained. The dated later section in `captures/rpcs3/analysis/20261008-strike-trials/undying-trial6-native-progress.json` preserves both actor states, exact write receipt and actual attack summaries. Finalboss/results/rewards remain open.

### October9 trial6 inactivity return after earned Cyclops

At09:07:27UTC the native client sent departureC0E frame12873 and returned to
Orbit with the explicit inactivity message. The sole bounded corridor controller
had exited normally after16 independently measured5.25–6.56m legs, followed by
the same fast/low Luna conversation's forward movement and actual camera turns.
Those controls did not establish watchdog reset. The visual controller stopped
on activity departure, cleared the pad, and health12/ammo12 both stopped on their
unchanged player camera/lifetime guard. No helper was allowed to write in Orbit.
The accepted69/0, upper clearance, scoped actual Cyclops death and initialized
Current88 scene remain partial evidence; entry defenders, Mind and rewards were
not completed. A coherent read-only SQLite backup and immutable trace snapshot
are preserved, with compact native departure/input/teardown evidence in
`captures/rpcs3/analysis/20261008-strike-trials/undying-trial6-inactivity.json`.
Fresh replay is deferred for the actual watchdog reset contract and a qualified
boss-entry collision landing; no synthetic checkpoint is created.

### October9 reviewed Chalice registration

The corrected Chalice batch-policy source freeze was independently verified:
1724-file source manifestb5917899dd993340b99a0694ce3c1a69836c13e7be22f7d8aef8dd64db503802,
overlay422710676c448a64b1d547fc33fbe97a2f8871e5d056411758c17411c8517f87,
and all14 local overlay leaves matched. Two registration rows now expose
installed335/hash78882a7c at manifestlevel36 and336/hashacb681d8 at40. Both
retain strike_kingpin/scenario80d54fdb and their installed launch identities.
Independent manifest metadata and existing alias/checkpoint checks cover both.

The exact accepted parent was copied read-only to isolated a3950x scratch at
8MiB/s; only the two registration rows, owned alias test additions and a new
independent fixture test changed. All1725 resulting source hashes matched before
and after testing. Focused BAP checks passed7.665s, including every Chalice test,
both stream checksums, Moon/Mars aliases, every registered strike's generated
startup and admitted entry publication. Durable source/overlay manifests and
receipt are under `captures/rpcs3/analysis/20261009-blighted-chalice-registration/`.
Source manifest7e6c9c624ba4bf334a90d5b257a1d45e9fb3e02740c63e87a531559a9c0515f4;
overlay28787ed55ee524db796ef44e1249b07c34739b42c2bbaf4d464473c588a22c9d.
No build/deployment or native Chalice completion is claimed; the live client
remains in Orbit on frozen Undying server10c4.

The subsequent registration review added the same scenario's Nightfall87
(75aaf5c8, manifestlevel42) and Heroic327 (7b8b5941, manifestlevel41). All four
Chalice aliases now pass independent matrix metadata, both checksum streams,
admitted-roster checkpoints, exact selected completion and mode policy checks.
The existing exact-hash Heroic weekly implementation recognizes327 only; the
Nightfall alias has no matchmaking search. Focused BAP/investment/DB validation
also exercised the existing persisted Heroic receipt/retry/weekly tests.

The superseding1726-file source is
3770114349761c27e385c34b5b3f58c85256f7ab34d78eead139654c0176f687;
five-file overlayd6db21ad0e11b23a690dc40366ae8105f546ac7fb247f984a31a99b75124ae90.
Receipt, exact manifests and compact70-row coverage are under
`captures/rpcs3/analysis/20261009-blighted-chalice-registration/four-alias/`.
All source hashes were reverified after tests. The actual registered map has
60/70 entries: remaining Echo Chamber89/283/294/322 and Fallen S.A.B.E.R.
72/280/285/286/287/319 belong to other lanes. No other factories were changed,
and no native variant trials or Chalice gameplay acceptance are claimed.


## October9 trial7 lower and Current200 recovery

On unchanged10c4/source7822, fresh ordinary303 instance3a065d23b8781a49fd24667bc02d90f4 earned lower55kills/0deaths. One guarded positive5% Hydra body-only operation preserved all other pools; two actual rifle bursts earned native retirement and lowerCleared. Known Current104 boundaryfloor followed by ordinary north movement crossed104→200. Native226loaded/0initialpending/0updatepending. Compact proof: `captures/rpcs3/analysis/20261009-undying-replay/lower-and-current200.json`, SHA256ccc4a16029c22d47e7ddd4180df2cdbd9cb0c771ba0ce0864cccd555c2e63173. Fresh safe-spawn actual Square1.5s plus sticks qualified both watchdog categories; preceding readiness-race failure preserved, no clock writes or long-term guarantee.

A subsequent actual1.5s Striker cleared bottom cohort at60/0. Known Current200 minotaur approach passed completed route guards; real rifles and Striker cleared second bottom/stair-a at63/0, with renewed guarded both-category feedback. Upper approach passed before its dependent controller began; real rifle kills reached66/0 during this addendum. Upper/Cyclops/entry/Mind/results remain in progress and are not established by the earlier lower-only receipt. Player assists are opt-in bounded100x limits/damage refresh, reserve ammunition and Striker energy, with exact-process liveness registry and fatal identity guards. Single positive enemy body preconditions precede actual attacks; retained journals are never repeated.


## October9 trial7 upper, Cyclops and Current88 addendum

Same frozen10c4/source7822 earned all seven upper resident cohorts at74/0. RequiredCurrent200 minotaur, approach, major, north-stair and higher-floor routes passed strict guards before dependent controls; actual rifles/Striker earned deaths. One positive1% operation per fresh target, retained journals skipped on later intervals. Exact Cyclops rawgen1 seed seq2/frame20430/conn2, actualbody14 nonretired seq5/frame20539, owned special C12frame20703, finalretiredzero seq7/frame20706; delta0.344452s. Native upperCleared/travel accepted; broadstats remains74. Compact source/assistance/mission/seed/prior/terminal/final receipt `captures/rpcs3/analysis/20261009-undying-replay/upper-and-cyclops.json`, SHA2561a27a5e38c2a57f716892f4827e2a8c48bd2c2d4e632d01cac23a20c4bf50ef4. Canonical terminal decoding offered for independent review, no new source changes.

Actual200→88 movement reproduced near(-427.023,-650.862,-167.796), native132/0/0. ONEroot-approved Current88 regular-convex-face candidate replay passed guards; live scene attacks/collision then displaced player fromnominal(-531.744,-547.725,-154.654) through(-530.713,-547.467,-154.806) to lowerfloor(-522.711,-543.963,-158.028). Fresh ownedphysics/camera4 and actual Square+forward feedback passed. Exact causal displacement and compressedmesh standingclearance remainunqualified; no repeatedposewrite/openplatform claim. Compact receipt `captures/rpcs3/analysis/20261009-undying-replay/current88-collision-candidate.json`, SHA25633d575115857767735ed2133adf7c8d6ae2ae1da8d8c1cae40b2c9c0f1a5a5ae. Actual rifles/Striker subsequently earned sixentry defenderkills at80/0; entryquotas/bossTrigger/Mind/results stillopen. Bulkmedia ignored.

Helperhealth5/ammo5/super6 exactargvSIGTERM143 deliberatelyretired beforefreshstartup; controller23716 stopped ontheir livenessguard, notnormalexpiry. Laterhealth6/ammo6/super7 all600s normalexpiry0. Freshhealth7/ammo7/super8 started1791543747, exactregistry/PIDs337683/337681/337682,600s andunchangedguards. No watchdogclock, mission, sensor, quota or completionwrites.


## October9 trial7 actual Mind gates and ordinary terminal completion blocker

Same ordinary303/frozen10c4/source7822 earned entry84/0 and actual boss-start after a guarded distinct measured interior floor. A new exact collision-backed inclined face from map11compound80d259b2 instance138/importi5→80d2f677 supported ONE guarded candidate, then independent real movement and actual close rifle damage. Earlier enclosed-wall aim attempts were bounded and earned no boss damage; no target precondition occurred before actual generation1/body14/boundWitness.

Exactly three positive body-only operations followed: .74, .41 and .01 in separate exclusive journals. Only two body fields were written per stage; all other pool words were retained, and a fresh component was reacquired independently before stage3. Actual rifle fire crossed native11→10 (first required health gate, native squads17/19/20=6/5/5 actual resolved members) and6→5 (second required gate, squads18/21/22/23/24=6/3/3/3/3 actual resolved members), before final1%body plus real lethal rifle. Native final Mind body stores0/0, selected-owned ordinary terminalframe27918, then retiredzero seq277/frame27923 .514050245s later; stats89/0. Frozen mission records killReported/boundWitness/gen1 but excludes ordinary retiredzero, leaving bossDefeated/completed false. No mission/sensor/completion writes or synthetic pass.

Compact raw generation seed/live/body thresholds/terminal/final state/native16+18 rosters/all positive journals: `captures/rpcs3/analysis/20261009-undying-replay/mind-health-gates-terminal-getters.json`, SHA52520d06294b3af8c084aa08f18475aff72a5bf3a375c08a9489b38de9ba2c3a. Independent decoder artifacts beside it prove ordinary typed AI flags/98628da9/a1c3e84c and all10 C06 frames. Root correlates the same Darkblade defect; a narrow shared adapter fix admits this typed ordinary terminal only with a previously received current-generation live intermediate body witness. NEW production Undying regression replays the captured packets through completion/outbox/ordinary reward receipt/results scheduling, testing both gates and duplicate stability; validation is pending. Native completion/rewards/results/orbit remain open. Dead Mind is not attacked or preconditioned again.

Player helperhealth13/ammo13/super14 expired normally0. Fresh health14PID386243/ammo14PID386255 start1791548516/600s on unchanged owner637239307. New super15 startup rejected BEFORE journal/write because publishedenergy1.013280034 exceeded unchanged1.01 guard; no tolerance change or uncertain retry. Useful real Square1.5s plus native2.326m/2.876m stick movement separately advanced digital/analog/combined clocks under the same guards. This is sampled feedback only, no watchdog-clock writes or long-duration guarantee.


### 2026-10-09 trial8 lower clear on accepted typed ordinary terminal build

Fresh ordinary Director303 uses exact server24cf076d8401e17bbf911c43c987227b7be2d3a9056199eca14aa3c89bd5ef95/source563fe0cfd246d6648824a3b2c86f2bde07863e2bd850599bcb7ade7c6f0f7582 with FK-clean disposable baseline. Actual rifle/Striker attacks cleared all lower quotas at53 kills/0 player deaths. Hydra received only one strictly positive5% body operation, preserving native shield and other pools, followed by actual lethal primary rifle fire. Luna had selected the special weapon; this was diagnosed from visible magazine/actual slow body changes, corrected with ordinary Triangle+reload and primary72 screenshot before the successful burst. No weapon, quota, sensor or completion memory writes occurred. Expected killed-target lifecycle rejection ended the aim helper safely.

Known loaded104 boundary floor passed, followed by real4-second north stick movement into Current200/sceneEpoch2/upper-residents. Native loaded sensor count226 had zero initial/update pending. Direct major-floor hop exceeded250-unit tool limit and was rejected before pose writes; known Current200 approach then major floor passed. Two camera-angle prewrite rejections preceded the single successful major relocation and are retained. Ammo helper then rejected component compaction during observation; the dependent combat controller stopped before inputs, and fresh guarded health/ammo helpers replaced the old set. Super startup rejected full energy above its supported range before any journal/write; natural Striker remains available. Fresh accepted-build upper combat/rewards are still pending. Compact durable lower/boundary proof: `captures/rpcs3/analysis/20261009-undying-replay/trial8-lower-and-current200.json` (SHA2563bcbfe7cef8951f9cf378c9c136f1626dc0fade597f8d9e5d832731f44620b56).


### 2026-10-09 Undying ordinary completion, rewards and Orbit accepted

Trial8 on accepted server24cf/source563fe cleared the upper residents through real rifles/Striker and guarded known floors. Cyclops real body14/8 witness, one positive1% body operation, exact native terminal and retiredzero completed upper travel; ordinary movement enteredCurrent88. All11 entry defenders died to actual attacks, then measured interior travel/ordinary input earned the boss trigger. Known inclined ramp passed one guarded relocation; a transient independent read failure was followed by fresh read-only identity/physics qualification, with no second pose write or relaxed guard. Real primary fire produced Mind body14. Per the user's throughput correction, prior trial7 real health gates were carried forward; this final client check used one positive1% Mind body operation and actual lethal primary fire.

The accepted typed adapter admitted the actual owned ordinary terminal and retiredzero, yielding completed/bossDefeated and84 kills/0deaths/3precision. Results displayed both Nox Cantor III and Agema Type0 reward tiles. One durable completion award contained2 deferred items; ordinary held Triangle4s returned to visible settled Orbit. Pending rewards2→0, each runtime item present once, FK0 and pending mission outbox[] were independently read. Owned assists were inactive and archived, pad clear, no further Undying replay planned. Compact exact raw getter/terminal/journal/award/UI evidence: `captures/rpcs3/analysis/20261009-undying-replay/trial8-native-completion-rewards-orbit.json`, SHA256bce8150e72ceff103466d2f996fe77d9e96cc32fa21ede5163527f2a8a7303b9. Next ordinary Summoning Pits uses retained first-gate/routes evidence; remaining native variants are not requested.


### 2026-10-09 Pits trial7 earned gate and bounded lower route

Fresh ordinary304 on24cf/source563fe uses clean43cc63 baseline and customRPCS3PID46. Actual Ghost interaction and rifle/Striker attacks earned three defense waves and gateComplete/reach-phogoth at17 credited kills/0deaths. Native left quotas also contain unowned lifecycle clears; these are not counted as player attacks. Current96-only authoredlowerexit(-24.53049,-93,-40) passed one strict relocation then separate native movement/input feedback, but the northward passage ascended and did not loadCurrent40. Two8step Luna chunks were bounded and stopped; no foreign-map landing was attempted. The prior trial6 knownpostgatefloor(-5.49,-130.16,-25.30) passed one loaded96 hop, followed by actual5s forward15.92m to(-5.36,-145.95,-27.28). Lowerroute remains open; geometry support now assigned separately. Compact currentgate/lowercandidate evidence: `captures/rpcs3/analysis/20261009-pits-replay/trial7-earned-gate-and-lower-exit.json` (SHA4682ea51090a0236d69d869c455b7613499a1ac2d4f5a172db4eded139fd4146). Earlier center candidate strict settling failed and was not retried; fresh independent native recovery established ordinary movement separately. Local disk pressure interrupted trace mirroring, preserved oldpartialcopy and restarted full mirror from intactremote trace after root centralarchives; no active evidence was deleted.


### 2026-10-09 16:24 UTC — Pits7 bounded wormway inspection

The same earned17-kill/0-death ordinary304 trial remains in LowerCitadel40 on24cf. One genuine Titan Lift from the native-qualified NE floor reached rootZ−48.8233 then settled back at−54.9889; noCurrent112 was inferred. The exact source40→112 spatial cohort suggested east/northeast navigation, but its heights are not floor evidence. A bounded manifest-selected geometry query inspected the20 map5 resource containers, base compound80d6f528/descriptor80d6f47e and near-entry static model80d773ea. No regular-convex face or supported standard-render floor qualified for a new raised landing. Existing experimental compressed decoding rejected shared-index bounds; those guards were left unchanged. A short six-step Luna continuation now inspects the visible eastern side corridor toward the authored wormway device, without further Lift loops or speculative pose writes.

Diagnostic inactivity-duration assist1 conditionally restored its own900000ms configuration after its bounded interval. A renewal command with missing PID failed argument parsing before creating a journal or writing; its stderr was retained. Fresh unique assist3 applied the reviewed900000→43200000ms change under PID46/process/config guards. It writes no input clocks, mission state or sensors and must conditionally restore before teardown. Actual Square/stick input continues. Health/ammo9 were owned-SIGTERM-stopped and journals preserved before fresh600-second health/ammo10. Ignored detailed package/route/controller evidence remains in the trial directory and handoff; no additional gameplay acceptance is claimed here.


### 2026-10-09 16:46 UTC — ordinary Summoning Pits accepted

Trial7 on exact24cf/source563fe earned gate17/0, native96→40, then native40→112 with actual south3s/east3s bypass around the pillar. The bounded raised-floor geometry query did not establish a landing and its compressed-index guard was preserved; no guessed raised/foreign-map pose write occurred. In loaded112, authored arena entry passed relocation guards and settled at z−56.3505 (not the nominal spawn height−55.7). A later independent camera/posture check rejected under boss fire; no dependent pose write followed.

The initial L2/R2 interval was Striker, not rifle, and earned one actual kill. Correct L1/R1 rifle5s earned Phogoth gen1/body14 and visible chains release/first reinforcement. ONE exact positive BODY8% operation preserved the other pool; actual aim/rifle bursts then earned body1, canonical owned C12 combatantfaccfdb1/memberce573cc0, and retiredzero43 0.064538s later. Production completed with19 actual kills/0 deaths/14 primary. Results showed Cydonia-AR3 and Arihant Type1; held Triangle4s returned to visible Orbit and delivered both rewards once (deferred2→0/FK0/outboxempty). No completion/sensor/quota writes.

Durable receipt `captures/rpcs3/analysis/20261009-pits-replay/trial7-native-completion-rewards-orbit.json` SHA9c31c172baa825d401d7c9ac1e90ed7448591070e892492d9449df27ebb2269b retains raw generation1/body14/body1/terminal/final43, independent canonical descriptor decode, exact bodywrite journal, completion/reward delivery and small Results/Orbit images. Health/ammo ended; diagnostic inactivity duration900000→43200000ms conditionally RESTORED at1791563818.453 before emulator stop. Both owned containers and RPCS3PID46 stopped; sole trace mirror79707 SIGTERM stopped after server teardown. Coherent complete DB archive `/home/nickgregory/d1-strikes-20261008/server/pits-trial7-complete-20261009.sqlite` SHA f7ad42f91a4147196b375c7bee93bd37fabb2a200733a2e8882afcbd5338cc27 has FK0/integrityok/award1/pending0. No further Pits replay required; fresh Shadow305 next, pending reviewed shared vehicle-consumer build.

## 2026-10-09 17:20 UTC — House of Wolves setup and ordinary Shadow admission

The actual Level20 Shadow305 card displayed Requires: House of Wolves because
the disposable generated-destination offer223 was2; Dark Below222 and TTK248
were already3. The independent installed offer fixture maps223 to public
78e1f4b2/runtime0a70/enabled packed3. The earlier private unlock setup changed
only248. With explicit fully unlocked test-account authorization, the owned
server/RPCS3 were stopped and SQLite backup prepared a separate copy changing
only223→3. All48 other tables and other accounts remained unchanged; FK and
integrity checks passed. Original DB/baseline preserved. A new reusable clean
baseline was prepared with the same change. The clone helper and isolated
behavior/mapping check are tools/strike_trials/prepare_expansion_offers.py and
tools/tests/test_expansion_offer_setup.py.

Fresh custom RPCS3 sign-in on unchanged accepted3dbf/sourceeb83 now shows the
ordinary Level20/Easy card with Select enabled. Actual Director selection
08a8caedc40b1087ba8ba80f admitted
shadow-thief-17ff3fcb990229f3f71618754a05ced1; native world/combat acceptance
remains pending. Compact setup/card/admission proof is
`captures/rpcs3/analysis/20261009-shadow-replay/expansion-setup.json`. No client
card-unlock patch, inferred platform license claim or mission state write.

### 2026-10-09 18:15 UTC — Shadow ordinary Warrens and coarse retreat

Accepted3dbf/sourceeb83 ordinary305/instance17ff earned actual24→64 source passage, then eleven actual Striker/rifle kills at zero deaths cleared all five required Warrens cohorts. Poor doorway LOS and blocked strafe were recovered by fresh independent same-owner physics and ordinary North/NW floor travel; guard failures were preserved without coordinate retries. Actual Taniks rifle damage established gen1/nonretired body14, one unchanged BODY-only positive0.74 write produced11, and explicit reload plus actual eight-second rifle fire produced10/boardingEarned. Native finer70-percent retreat and physical boarding remain separate unverified checks: Taniks still visible and approaching the blue lift has not yet produced56. One bounded Luna pass ended at six decisions without movement; supervisor returns to an independently measured already-loaded64 approach floor, then actual lift input. No mission/sensor/completion writes. Native coarse receipt: captures/rpcs3/analysis/20261009-shadow-replay/warrens-cohorts-and-earned-retreat.json, SHA006141118ea2614aca4166daae54ec2ce810c9481f2913bc68403e3064e45dc5. This is partial native acceptance, not whole-strike completion.

### 2026-10-09 19:15 UTC — Shadow native lift, South floor and held upper boundary

Ordinary305/3dbf/sourceeb83 earned boarding persisted through two actual deaths.
The native earned lift transported the player twice into upper Warrens64; South
ordinary1.5s movement qualified3.65m of floor with independent physics before
and after. Apparent stairs then guided bounded diagonal/left inputs, but a
pure left strafe ended in an actual second death at178.609,-117.269,84.176,
near the earlier jump death178.084,-115.937,84.214. Driver and health/ammo11
stopped on player-camera/lifetime guards; pad cleared and fresh respawn physics
passed. No upper pose write, jump repeat or synthetic progress. Native Requested56
was present on both approaches, without Current56. A strict S05 audit found no
Ketch9f24395b records, but successful64 also first published local controllers
only after native Current64, so no preload defect is yet proved. Delivered
lift-open authority enabled all6 authored objects/gen1, with no native Family4
sense records; actual lift operation provides narrower native function evidence.
Both deaths independently decode to80803021/tags606/1165/1662/2658/2184 with empty
attacker and owned victim; raw +0a5/2 decode2/−1 without assigned cause semantics.
Root holds further upper movement pending bounded read-only admission/cause review.
South floor supersedes the incomplete enclosure impression; a full Ketch route
remains open. Compact proof upper-floor-death-and-admission.json under
captures/rpcs3/analysis/20261009-shadow-replay has SHA256
040e0918f58c32e229eddda956a59febb973bc75dff36983038c8f65d1dc8cbe.
Current state11kills/2deaths, board/sceneEpoch2/observationEpoch2, all5 cohort
clears and boarding retained. Inactivity3 conditionally restored before renewed4;
helper4 only extends the observed900000ms duration, not clocks or mission state.


### 2026-10-09 19:39 UTC — Shadow upper placement and bounded native context audit

Source64 authored player spawn80d75b84 row608 was independently joined through map80d74c3a/resource80d74c4e/table80d75b81 identity placement. ONE root-authorized candidate attempted: strict settling rejected nominal89.962059→native89.522171. No retry or dependent controls from failed receipt; fresh independent same-owner stationary physics and screenshot expose actual upper floor, and one bounded same-session Luna visual recovery is underway. No native56 claim. Read-only Ghidra batch discarded and lease released; exact applied-hit+24 signed-byte provider maps actor+0a but enum/cause remains unknown. Supporting collider/warp offset not recovered. Compact source/limits at captures/rpcs3/analysis/20261009-shadow-replay/upper-native-applied-context-audit.json.


### 2026-10-09 19:50 UTC — Shadow native Ketch admission

Fresh independent recovery from the ONE failed source64 authoredspawn candidate allowed actual ordinary chamber/stair/Northdoor traversal. Target56state3 first appeared frame11723/time1791574612.9115365; nativeCurrent56 committed frame12581/time1791575285.1827374. All271sensor initial/updatepending counts0; persistedketch/eye sceneEpoch3/obs2,11kills2deaths, allWarrensboardingproof retained. ActualnativeEyeTaniks gen1/body12/nonretired andthreecohorts gen1 present. No genericready/liftpolicy change, no foreignmaphop or missionwrites. Compact rawCore/independentphysics/sensors/state/inputclockproof captures/rpcs3/analysis/20261009-shadow-replay/native-ketch-admission.json. Eyecombat remains open; ordinary room approach continues sameLuna session.

### 2026-10-09 21:10 UTC — Shadow Eye earned, actual Walker death and narrow static repair

The existing ordinary305/3dbf/sourceeb83 run retained boarding and cleared all three Eye cohorts at generation1. Actual Taniks body11 plus one positive BODY0.67 precondition and further rifle damage produced body9/sequence606 and Eye completion. Loaded56 authored player rows80 and368 passed unchanged guarded relocation, independent physics and native movement before actual Walker combat. Positive named-section0.10 preconditions preserved other pools; actual rifle fire broke a section and produced native body13→11→9→7. One positive BODY0.10 after the real break retained body1, followed by further actual rifle attacks and the Walker corpse/loot. No mission/sensor/completion writes.

The real terminal is uniquely80803021/1627bits with owned attacker2000000011f35ec8, AI9c15d791/member6dcfb1b9/key0 and tags606/2279/950. Native retiredzero sequence388 followed560.395ms later. Frozen3dbf rejected that unhandled class; current persisted phase remainswalker/walkerCompletefalse,16kills/2deaths. Actual kill is accepted; Chase/final/rewards/results are not yet accepted. Raw ten-frame proof and assist journal are captures/rpcs3/analysis/20261009-shadow-replay/walker-terminal-getters.json SHA0c06e70c19a05d87ace54565713df193fc1923437c4f8ebd7f6d23cff0380252; bounded publisher/class limits are walker-terminal-policy.json. Numeric950 meaning remains unknown.

Root granted only the shared destruction-predicate hunk. Four-leaf overlaydfbc6619554dd29e649a128a9acbafa6542c5ce6aac7520cd7c1c44ccb06d80c on acceptedSkywatchabb89 yields exactsource8c6baa51fd24d7eb643954653777f6ee4699f24e7c7410c65d2da61a13c6d09e. Existing prior-live/owned-identity/current-generation/epoch/later-retirement guards and statistics classifier remain unchanged. Actual-packet production tests publish Chase/exit once, retain failed publication for retry and award no strike/player/quest credit at Walker. Focused184PASS; full BAP/game3303PASS (47.554s); pinnedstaticcheck0.8.1./...PASS; all1118Go leaves formatted;5875manifest hashes verified before/after. Durable metadata captures/rpcs3/analysis/20261009-shadow-walker-terminal/validation.json SHA53be642aa558cf909cfa7709e20cfb761056fcb562397c7bd96db6457b41da48. Cyclops independently accepted typed rawfixture/source/focused scope; no fixed-build native pass or replay claimed.


### 2026-10-10 02:13 UTC — Chalice second-wave routing/visibility limit and actual inactivity loss

Ordinary335 clean7ea/source1758 retained actual opening6, Hive1eight, Husk1pickup/deposit and wave2floor4/thrall4:21kills0deaths/rev804/locks1. Package-only pocket-door and wrong-placement hypotheses were negative. An adapted existing strict read-only native reader independently matched upper0 installed selector7/attachment5/resource07fa207b/gen1 and both bound owners, with deathbyte00/native deadbitmapclear. Upper Wizard BODY remained positive. These values do not prove render eligibility. Source-first support candidates did establish local supporting floors, but backside views were LOS-negative; no visibility writes or unknown unit-flag interpretation occurred. Retail footage guided a central/front raised-floor view rather than another backside hop. One partial Lift/fire interval failed its Linux screenshot path and cleared pad; the corrected one Lift-only diagnostic climbed7.617m, took three explicit full-screen apex views and independently landed with unchanged player/body/physics ownership, still without a rendered Wizard. No kill/completion from those diagnostics.

During normal inactivity4 teardown/renewal the helper restored43200000→900000 at1791597835.887276; replacement5 started1791597836.607781 and rejected active-user/gameplay-stage36 before any write. Native screenshot explicitly reported inactivity return to Orbit. Restoring the shorter duration with old input clocks can re-enable timeout immediately; exact native timeout consumer time was not captured. Future live renewal must first qualify actual digital/analog/combined input feedback; otherwise stop the game before restoring duration. No clock writes or guards relaxed. Health12/ammo12/super12 ended under unchanged lifetimeguards, exact owned stop remaining0, pad clear, standardRPCS3stop, owned client/serverstop and solemirror normalstop. StoppedSQLitebackuped03070b/snapshotace01aa0/trace16dd238c local=remote, all49table inventory/FK0/integrityok. Compact durable receipts: captures/rpcs3/analysis/20261010-chalice-husks/chalice2-idle-loss-teardown.json (0a44944d…) and upper-installed-routing-native.json (fe0f076b…). No repeatedChalice trial or restore; bounded Ghidra lease released without export at the native comparison limit.

At this clean boundary root released the user's exact earned Shadow continuation. A NEW application copy reproduces immutable5649/549d/rev2148/all49tables and binary09601/sourceb206 with exact reviewed launch dependencies; originalbackup and reviewedclone unchanged. Fresh own server d1-shadow-restored-server-20261010 started from prepared-for-application-first, own RPCS3PID86/custombe149 after exact absent-process/staleX99 cleanup. One fresh trace mirror77207; title-to-Orbit controller85558 is sole input owner. Actual restoredadmission/final187/combat/Results/Orbit remain pending. No network/mission replay or synthetic progress.


### 2026-10-10 02:45 UTC — Shadow earned continuation, competing gate controllers and corrected freeze

The user-approved exact5649/549d continuation actually claimed the saved instance in fresh native Current56, cleared old observations and retained earned Eye/Walker/Chase progression (16 kills/0 deaths). Loaded56 authored player-entry relocation and independent physics passed, then ordinary South travel reached the closed depot bulkhead. Existing guarded Family4 object reads independently found three distinct live generation1 depot wrappers at the same authored pose. The raw all12-row fixture and typed808028fa component0 named groups identify depot30/40/44, bay exit29/35 and bay entrance31/36 as competing phase controllers for three map gates. Wrapper templates contain controller components without solid geometry, so three wrapper owners alone do not establish three meshes. An initial31/36 “mirrored” interpretation was corrected: q and −q encode the same orientation. No arbitrary door write, new trigger alias or whole combat replay.

Root authorized one stable controller per proved physical gate; Go policy canonicalizes40/35/31 and disables aliases before allocation. Actual187 remains the final admission fence; captured54/183 stay distinct. Five-leaf overlay78516e38 produces productioncc48f824/5881 and approved-continuationde1d4453/5883, preserving all six original restoration leaves. Focused186/199, full BAP/game3308/3321, pinnedstaticcheck0.8.1, formatting, before/after source hashes and both Linux builds passed. Continuation13 exact-fixture restoration cases ran with zero skips. Old-main-only control reproduces overlap failures. Builds are production7dd217f8 and continuation9ccd1eeb, compiled by Go1.24.6; durable receipts are captures/rpcs3/analysis/20261010-shadow-physical-gates/. Corrected native gate opening/final combat/rewards remain pending independent review and fresh session.

Owned health/ammo/super3 stopped exactly; new genuine Square plus3.683m ordinary stick travel qualified all digital/analog/combined clocks before inactivity900000 restore, then RPCS3PID86 and only owned containers stopped. Mirror normalexit preserves identical local/remote tracefe54e688. Stopped DB5e1b57c8/rev2480/snapshotdea86a3f retains phasechase/187false/completedfalse/0awards/FK0/integrityok. Original5649 untouched. Compact teardown is captures/rpcs3/analysis/20261010-shadow-depot-overlap/first-continuation-teardown.json. New corrected clone keeps all49 original tables and549d unchanged, binary9ccd/source de1d with unchanged private launch files; it has not been started.


## 2026-10-10 03:50 UTC — Shadow ordinary305 completion, rewards and Orbit

The approved corrected earned continuation on source de1d4453/binary9ccd1eeb is now accepted. Its original5649 DB,549d snapshot/revision2148 and all49 table digests were unchanged before fresh native admission; prior opening/boarding/Eye/Walker/Chase evidence is preserved, not replayed or synthesized. Canonical depot40 alone was live, aliases30/44 unbound, and visible South-gate travel succeeded. A genuine loaded56 authored player row848 plus independent physics and ordinary East/North travel earned actual F29:187. The blocked North-window approach did not earn a trigger and was abandoned.

Actual rifle damage crossed native body5 and2, allocating both reinforcement rounds. Positive BODY stages .40/.34/.14/.10 preserved other pools and were followed by real attacks. The first .40 stage stopped on a postwrite movement guard; no retry occurred, and fresh independent full-owner/body discovery established both copies .400000006 before further controls. Two later controllers stopped on player physics discovery during knockback; ordinary crouch recovery and fresh guarded discovery preceded the final real rifle burst. Exact owned final Taniks C12 AI9c15d790/member5cfe4c22 preceded generation1/body0/retired getter194 by0.011085s. Completion committed once,20 kills/0 deaths/15 primary.

Populated Results showed two item tiles. Actual held Triangle4s returned settled Orbit; Psi Tempus III and Arihant Type1 moved into the selected character inventory, deferred rewards2→0/outbox0/FK0. Compact raw generation/getter/terminal/187, write journals, build/snapshot pins and delivery/teardown receipt: `captures/rpcs3/analysis/20261010-shadow-completion/native-completion-rewards-orbit.json` SHA031ba1625a7c91467e5ad3bd634fb82776642b119ab260526119989b51eb5cc4.

Health/ammo and all controllers stopped; emulator/server/client/mirror are cleanly stopped. The second inactivity assist automatically restored900000ms on the genuine Return-to-Orbit gameplay-stage change, before manual teardown; no clock writes. Its earlier renewal restored only after useful reload+2.542m ordinary movement advanced all three native clocks. Private stopped DB3b53247e/snapshota2d2e617/rev3186 and exact local/remote trace893dd94d remain ignored. Bulk media and private account/profile data remain ignored. No source change or full replay is needed. Next single trial is Chalice335 on its accepted quest-credit build; the earlier21/0/Husk1 proof and upper-Wizard negative audits remain preserved.


### 2026-10-10 04:24 UTC — fresh Chalice opening and first Husk

Fresh ordinary335 on accepted clean quest-credit binaryb045/source40aec2be reused the independently reviewed authored startingstate (owned incomplete39320/objective0, selectednative119400), with no earned snapshot import. The known loaded-Current112 arena/Hive/lock routes passed unchanged guards. Real attacks cleared Taken6 and Hive8; actual Square pickup plus current parent observation and actual Square release earned the first lock. Wave2 floor/Thrall quotas then cleared with real Striker/rifle,22kills0deaths. Upper Wizard and Knight remain pending, with the Wizard still at original fullBODY. A target-movement guard stopped one Hive1 precondition before any planned write; an actual close Striker completed the remaining cohort instead, without retrying the guarded operation. Three bounded new front views showed cover, no visible upper actor and no fire; no new LOS/targetability claim. The narrow AI lookup corrected a namespace error: native808013d3 resolves GUIDb98a250a, which the Wizard actually exports. AI/render registration remains under bounded read-only analysis. Later accepted completion/quest/reward/Orbit evidence is still required.


### 2026-10-10 04:59 UTC — Chalice3 upper-view and receiver corrections

The second fresh ordinary335 run retains22 actual kills/zero deaths and the first actual Husk deposit. Its remaining Wizard is unpreconditioned at fullBODY1.0. Earlier Luna inspection images were54–94degrees away from the fresh roster bearing; they cannot establish absent rendering. A corrected normal-pad heading exposed foreground pillar/balcony cover. One ordinary lateral move and one stationary Lift settled with unchanged full player ownership, while the apex image remained covered; no shots or repeated jumps followed.

The original association probe also selected the wrong receiver: native00230278 carries the UNIT resource through the interface copier, not the separately discovered AI component. Loaded metadata contributes a further receiver adjustment. The zero component+984 word is retained as a raw observation only. The bounded corrected first read now qualifies the unit header and native metadata prefix; its subsequent loaded definition candidate72f9ce50 was rejected before dereference under the borrowed generic pointer bound. This does not establish a missing AI or bad pointer. Root authorized preparation of a source-qualified resource-arena/readable-mapping/typed-extent contract, requiring independent review before following it. Raw read evidence is durable at captures/rpcs3/analysis/20261010-chalice-interface-association/native-unit-metadata-boundary.json; corrected source chain is unit-receiver-and-metadata-boundary.json in the same directory. No mission, enemy, or pointer-guard changes occurred.


2026-10-10 05:20 UTC Chalice interface correction: captures/rpcs3/analysis/20261010-chalice-interface-association/native-unit-association-stage4.json pins independently reviewed exact one-shot loaded UNIT association. Serialized export offsets differ from materialized runtime offsets; component-only receiver inference was wrong. Live loaded7e70/methodadjustment0/fullcomponentextent gives actor14f5800a matching samegenF1; no AIcreation/render/targetability defect is established. Earlier namespace/arena/receiver refusals stay historical. Knowncentralfrontfloorroute passed allguards before independentphysics and normalcamera; no arbitraryflags/writes/geometryexpansion.


2026-10-10T05:31:15.263007+00:00 — Chalice3 front obstruction/actual grenade negative: captures/rpcs3/analysis/20261010-chalice-interface-association/native-front-obstruction-and-grenade-negative.json distinguishes centeredcamera+visiblewall from absentrendering. The current native UNIT/AI actor association matches, so formerwrongreceiverzero cannot justify activationfix. FourboundedLunafloormoves exposedslopedwall; oneactualgrenadeoverlip gaveblueeffects butBODYstayedfull. No blindrifleloop, repeatedLift/backsideteleport ornewfloorquery. Earned22/0/Husk1consistentreadonlybackup preserved; root assignedindependentretailstage/controlleraudit. UsefulSquare/1.962m movement/all3clocks refreshedBEFOREinactivity3restore; current4andassist11actualliveness remainguarded. Earlier05:20progresslabelwaswrittenbeforeitslabeltime; exactnative observationtimestamps remainauthoritative.


2026-10-10T05:42:26.114988+00:00 — Chalice335 one fresh correct-current view from independently measured raised socket after full loaded112 route guard and separate physics pass. Target ray remains at solid beam/ledge junction; no upper actor exposed, no attack or progression claim. Active Intro Malok visible sameframe can serve only after exact interface/control qualification. Compact evidence `captures/rpcs3/analysis/20261010-chalice-interface-association/native-raised-socket-current-view.json`; bulk images ignored. Correct actor association has already been proved and does not establish rendering or targetability.


2026-10-10T05:49:15.947795+00:00 — Chalice future Wormway40/Wisdom104 combat resources prepared through unchanged validator: eight exact entity→damage contracts, sixteen primary/cache byte comparisons, manifest block verification zero issues. New isolated resource directory; future controller remains unstarted. Compact `captures/rpcs3/analysis/20261010-chalice-travel-preflight/combat-aids.json` (SHA59ef5919), sibling primary/block proofs. This is static preflight, no future native allocation, landing, damage or completion claim.


2026-10-10T05:55:35.398438+00:00 — Chalice policy stage5 one-read comparison, independently reviewed before execution: both upper Wizard and visibly attacking Intro Malok yield requested/applied/associated-actor triples `[0,0,0]`. Correct loaded UNIT offset, signed method adjustment, full current actor handle and before/after component/method/export/mapping coherence all pass. New post-byte lifetime bracket was added after review caught its absence in the unexecuted proposal. This closes only the specific unknown-byte-difference hypothesis; no render/activation or mission-policy meaning is inferred. Durable `captures/rpcs3/analysis/20261010-chalice-stage-policy-review/native-method-policy-comparison.json`. No damage or progression.


2026-10-10T06:04:01.190066+00:00 — Chalice3 single method2 export ended read-only/noanalysis and Ghidra lease explicitly RELEASED. Exact canonical PPC contradicts empty-return decompiler output: method002205b8..0022066c returns vector through nested resource/table, r4 selects44-byte record; selector/schema/coordinate semantics UNKNOWN. No new live pointer follow, guest call, NPC physics adaptation or sourcefix. Durable native-method2-vector-boundary.json under captures/rpcs3/analysis/20261010-chalice-interface-association. Both stage5 policy probes remain qualified ALLZERO negative. Helpers14 actuallyalive then exactstopped remaining0; fresh15 PIDs75005/75006/75007 start1791612128.766=06:02:08UTC/hard600s deadline06:12:08UTC. Inactivity5 PID66655 applied43200000 until06:16:04UTC. Freshfeedback9 useful Square+3.682m normal movement advanced ALLthreeclocks, ready0/agesunknown. Native earned22/0/locks1 unchanged; no pad/Luna/Ghidra process, soletrace mirror50393. User/root may authorize reviewed exact-earned restart, but no Chalice correction/restore proposal exists.


2026-10-10T06:07:39.041923+00:00 — ONEfreshcamera-onlyKnightcomparison at currentqualified arena floorcompletedguardPASS; exactowner1610318220/entity80d55a86/52.025,117.425,-48.902, player4.107,109.027,-61. Crosshairsolidribbedwall/ceiling; no shots/hop/HPwrite or newprogress. Compactnative-upper-knight-current-view.json under20261010-chalice-interface-association. SamecohortKnightmotionandWizardassociation do not prove exposure; no repeatedfire.


2026-10-10T06:10:49.008686+00:00 — Helpers15 actuallyalive exactstoppedremaining0; health16/ammo16/super16 PIDs79545/79546/79547 start1791612628.527=06:10:28UTC/hard600s deadline06:20:28UTC. Inactivity5 conditionallyRESTORED900000 onlyafter renew6 qualified usefulSquare+ordinary movement/all3clocks; new6 registry {"pid": 79799, "journal": "chalice-trial3-20261010-inactivity6.jsonl", "started": 1791612645.1051629}. No nativeprogress beyond22/0/locks1; one pad owner and no Ghidra lease.


2026-10-10T06:28:40.587590+00:00 — Chalice3 ONE corrected tracked raised-socket Lift completed with fresh guarded target/player/F1-gen1 before each camera write, nofire, stable process/current112. Three sampled native-forward/target errors0.178/0.171/0.054degrees atrootZ-54.00/-50.53/-48.19; imagecapture intervals retained, exactapex/FOVunknown. All centeredframes meetSOLIDuprightbeam, no exposedactor; sameowner/body fullphysicssettlePASS at[-16.48547,89.95905,-55.49817]. No progress:22/0/Husk1/rev779. Durable native-raised-socket-tracked-lift.json SHA4d05a781be7dc4b9fbcee850cc7a7fd3d5380589670de2cbc8435518d89aa221. Prior held-angle Lift retained as inconclusive. No further coveredview/jump/fire planned. Health17/ammo17/super17 PIDs85278/85279/85280 started1791613218.601 hard600sdeadline06:30:18UTC; inactivity6PID79799 deadline06:40:45UTC/APPLIED43200000. No pad/Luna/Ghidra process; trace mirror50393. Method2 independent347eddc7 closes unknownvectorselector/space lead withoutprobe.


### 2026-10-10 Chalice upper-routing diagnostic preparation

The current335 trial was cleanly stopped at22kills/0deaths/Husk1; no completion, reward or upper kill was fabricated. The byte-identical original revision729 remains protected. The isolated route8/6 same-count2 continuation passed fullGo/staticcheck/format/build and the actual early-refresh cold-core regression. The old initializer failed that request-order control; normal scene-baseline construction before Resume fixes only the private continuation. Full source, raw routing tags/areas, all49-table clone proof, private launcher and bounded remaining native acceptance are pinned in `captures/rpcs3/analysis/20261010-chalice-upper-route-diagnostic/`. Independent release review remains pending at this entry. Actual upper movement/damage/kills and Husk2 deposit remain required before any production promotion. The old trial finalbackup/trace and exact genuine-input-before-duration-restore order are retained in `old-trial-teardown.json`; bulk media stays ignored.
