# 2026-10-08 Moon strike implementation and validation

## Summoning Pits first native load

Initial normal implementation uses installed node304 (`0ca436da`), scenario
`80d4c07f`, generated sensor state, independent squad candidate categories,
and the common authored-strike adapter. Static behavioral tests cover three
gate waves, scoped boss death, ordinary re-entry, solo checkpoint reset and
exactly-once completion/results. `notes/summoning-pits.md` retains acceptance
gaps and the policy/evidence distinction.

On a3950x, binary SHA256
`e8f31beadf3bc0c4f21114ccadfea3f05926566d99c3a52a9906aeb0183d614f`
includes the initial shared startup projection fix, but predates squad-demand
retirement and initial scene reconciliation. The disposable trial is under
`/home/nickgregory/d1-strikes-20261008/pits-trial-1`; media, DB and full traces
remain local. Client provenance is
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
Both recompilers use LLVM and the accepted custom RPCS3 build.

Director visibly reports level10. The standard one-minute solo matchmaking
window completes, the authored Moon introduction plays, and insertion16 with
the empty spawn-group hash produces a controllable player at
`(149.9191,83.1213,22.1550)`, yaw2.94147 in Hellmouth slice16. The new checked-in
Director input script records the successful card selection. This is admission
and spawn proof, not encounter completion.

Luna low/fast walked the entrance area with normal controller input. A small
white icon initially mistaken for a waypoint was the health-bar icon. Ghost
inspection actually showed `No Tracked Items`. The run therefore stopped
before guessing further route directions or claiming gate/enemy validation.
Player-only bounded vitality/super assistance was enabled during the survey;
no enemy health, mission counter or sensor was written. Assistance terminated
through its process identity guard when the owned emulator stopped.

Two production issues were identified. The objective builder used phase1,
where existing Lair/Crota presentation uses phase3 with explicit waypoint
entries. Also, the adapter's strict initial `purgeReceived` condition discarded
the only initial player-readiness reports, leaving the script scene empty.
The parent owns the shared scene reconciliation correction.

## Static waypoint recovery

The graph exporter now decodes component `808008b0` as paired scoped bindings
(`808003e0`) and48-byte activity-point transforms (`808005da`). It validates
binding uniqueness, authored FNV names, bounded arrays and finite transforms.
The decoder is shared with other strike lanes. All17 focused graph tests pass,
including malformed scope/name rejection against the small native fixture.

Pits config `80d568d0` contains15 points. The durable normalized extraction is
`captures/ps3/analysis/20261008-summoning-pits/activity-points.json`. Pits now
publishes the appropriate gate approach, Ghost, defense, lower-citadel,
wormway and boss points with phase3; these are navigation targets and are not
asserted safe teleport landings. The next native build must confirm visible
objectives, then actual gate, enemy, boss and reward behavior.

### Second Pits build and concurrent Moon research

Trial2 binary `9dc7fbc80b1b771411bd962b7ec372ad56a7b244ebf479613196cae0c64d1a8a`
includes active objective Phase3 and package-derived family44 waypoints, common
cohort retirement and the first scene-readiness reconciliation. Actual Ghost
view now displays ENTER HIVE FORTRESS and its navigation diamond. Initial
player C06 sequence2 reports Ready/Started in content ordinal2 with default
spawn hash811c9dc5. That build predates the subsequent shared correction that
accepts the exact admitted insertion/default-spawn reference, so initial JS
scene remains empty; the outdoor route continues toward an ordinary private
crossing. This is presentation/admission evidence, not encounter completion.

The measured fortress-facade approach is preserved in
`tools/input_examples/routes/summoning_pits_fortress_approach.json`; guarded
replay is still pending. The first visual pass walked slowly and repeatedly
pressed into pillars. Inspection also found crouching after Circle was used
to dismiss Ghost. Corrected the route: Select toggles Ghost, Circle toggles
crouch, and the top skull diamond is the player's health bar. These navigation
failures do not establish a server scene or enemy-spawn defect.

Shadow Thief static extraction followed all explicit references through five
levels, recovering1458 definitions. Durable compact research is in
`captures/ps3/analysis/20261008-shadow-thief/encounter-research.json`.
Taniks's shared damage component has15000 base body vitality and downward
70/65/60/59/57/55-percent child events. Their80800673 dispatch37 callback is
00469c70, resolved through the initialized read-only callback registry on the
accepted client, and emits local event schema80800c95. Its relationship to
server retreat progression remains unresolved. Do not substitute those
thresholds for the guide's retreat phases without that binding.

Actor key8's executor00289640 calls001fe454 with actor entity, name and vector;
001fdcdc/001fdbe8 search the expression component's writable-name index before
001fe344 writes and dirties a retained vector. Definition+88 is distinct from
the native getter-name table at+90. Taniks body_vitality is getter-only;
shield_vitality has a writable entry. This does not establish a way to transfer
body health between Taniks's separate encounter actors. Added a precise codec
comment and shared the findings with the Earth/SABER lane. No guest-memory
writes were used for this RE.

Blighted Chalice extraction now resolves2164 definitions. The retail
[mission transcript](https://destiny.fandom.com/wiki/Blighted_Chalice) and
[walkthrough](https://www.destinypedia.com/The_Blighted_Chalice) identify its
Pits start, three Tomb Husk door unlocks, travel to the Shrine, and final Malok
fight. Package registrya773c623 has three exact lock/key/interact/receptacle
sets and key-holder filters; Malok's final controller is41a5545b:2:6 in map9.
The catalog also retains Cabal/Goliath prototype names, which must not be
activated merely because they exist. Implementation remains in research.

### Shared input decoding and route fixture checks

The expression exporter now exposes signed mutable-slot indices plus separate
writable/native-input name indexes; the independent Taniks fixture rejects
read-only and invalid channel writes. All43 package tool tests pass. Malok's
`boss_phase` getter joins scalar component80d580d1 (definition808005a8,
runtime808006f7), matching SABER. The Earth lane recovered a second, distinct
route-argument path0025697c→001fe500 that can write native scalar variables.
Compact Chalice provenance is now in
`captures/ps3/analysis/20261008-blighted-chalice/encounter-research.json`.

The shared initial-state helper now serves Pits too. Focused current-tree BAP
and game tests pass, including exact alias retention, native initial references,
Pits checkpoint/projection behavior, and generated startup for all registered
strikes including original Winter's Run307. A transient new Dreadnaught schema
coverage gap was fixed centrally before this pass.

The measured fortress-facade guarded route replay passes all identity, physics
and bubble guards in trial2. That is only a safe relocation check: the exterior
facade and a lower side room are not yet the private Gatehouse boundary. No
encounter completion or enemy-spawn acceptance is inferred from this travel.

### October 8 resumed trial 5 and physical gate correction

The resumed native run used the accepted signed-manifest EBOOT and custom
RPCS3 8c36f4a6 with both LLVM recompilers. The server binary was SHA256
`7c96eea0595e6869fc4adad6341723a9657fc12efa2fa811005009b6bfe21fe7`.
The first Gatehouse attempt wiped after its bounded assists expired. A fresh
native Ghost interaction restarted the encounter; the subsequent actual rifle
shots and Striker L2+R2 casts reached gate wave 3 and earned the gate state at
revision 919. Total combat statistics were 41 kills, 14 primary kills, five
precision kills and one death. The wave3 final Knight died to ordinary rifle
shots. Camera aiming, guarded reuse of measured same-bubble floors, bounded
player vitality/super maintenance and reserve ammunition refills assisted this
solo run. No enemy vitality or mission sensor writes were used.

This is partial acceptance. Wave3 `sq_wave_left03` consumed quota six immediately
without appearing or adding six combat kills. Native unsuccessful allocation
also consumes quota, so these six are not claimed as real kills; template,
selector and spawn eligibility still need a targeted population correction.
Ordinary movement at the central gate then hit the visible solid rune bars.
The server had delivered `o_door_dummy` with device argument channel0 target1,
but that channel did not move the physical gate.

Earth's device tracing proved that placement `808028fa` +8 is a relative string
pointer to `dg_uppercitadel_door`, resolved by `005ba0a8` and `004a139c`.
Object argument channel2 reaches physical motion through `005ba408` and
`005e4840`; the updater interpolates through `005bb07c` and `005e4868`.
Family22 has a different wire order: its channel0 selects that same physical
channel. Pits now uses the shared object-motion constant and preserves channel0
activation while moving channel2. A regression checks retained activation,
physical-channel target and newer motion revision.

The earned DB and traces were archived before trial 6. Its compact durable
partial evidence is `captures/rpcs3/analysis/20261008-strike-trials/pits-trial5-earned-gate.json`.
The full server restart cannot restore this instance: admission creates a new
nonce and ordinary transport replacement retains only in-memory ownership.
This is separate from within-run scene/wipe checkpoints. Root explicitly
accepted a fresh Director trial with the coherent corrected binary, SHA256
`edf557bef8eeaa73c7f6259714d0eef455301f9147f100a14f4953d02a0fbbb3`.
It includes the Role2 admission fix and current per-node authored initializers.
Phogoth, results and rewards remain pending.

### Shadow Thief adapter and static behavior milestone

The new adapter resolves all named bindings against a separate installed
`strike_vampire` catalog. The Taniks incarnations are Warrens actor9, Eye actor165,
chase actor125 and final actor127; each has its own generation and terminal
witness despite sharing placed native combat identity `9c15d790`. The Walker
actor98 uses combat identity `9c15d791`. The first Warrens candidate's display
hash differs from its embedded `80801333` combat identity override.

Eye/chase/final bind the actual authored damage holders to their own actor
controllers through exact filters199/200/201. Their original native impulse
amounts and damage-interface routing remain intact. Precise carried health and
physical native acceptance are still pending; no direct health setter replaces
these authored effects. Coarse retreat observations are explicitly documented
as four-bit reconstructions, with a fresh baseline so an initial pre-damaged
sample cannot instantly retire the incarnation. A real one-shot terminal
report plus its bound zero getter advances an early retreat without completing
another incarnation. Tests cover this ordering, fast multi-threshold damage,
stale scene samples, required cohorts/Walker and exactly-once final results.

Focused projection/checkpoint/continuity and gameplay tests pass. Ordinary node
305 is registered for native validation. Taken Winter's ready nodes88/328/337
are also registered with exact manifest activity levels42/41/36; all-registered
startup checks pass. Echo294 remains deferred until physical carry and boss
windows are ready. Undying303/297 and its Taken revision now belong to Earth;
Dust/Cerberus remixes and the Chalice adapter remain pending in this lane.

### Trial 6 body preconditioning, earned gate motion and route recovery

Trial 6 used the same corrected binary SHA recorded above. Exact native enemy
component inspection confirmed the source-derived body storage contract for
Thrall and Knight entities. The helper lowered only the two remaining body
fractions to a strictly positive 0.01, retained all other pools, and journaled
each guarded write. Stale owner observations stopped before writes. Actual
controller rifle attacks then produced the native terminal incidents and kill
statistics. Compact proof is in
`captures/rpcs3/analysis/20261008-strike-trials/pits-enemy-body-native-proof.json`.
Player health, Striker super and ammunition reserves were refreshed with
bounded helpers; native controls remained R1 fire, L1 aim, R2 melee and L2+R2
super. Reserves do not refill the loaded magazine.

The Gatehouse earned all three waves with 20 real kills, 16 primary kills and
zero deaths before the travel experiment. Unlike trial 5, six left03 members
were independently observed alive in trial 6. Their native unowned lifecycle
incidents606/1165 and606/1167 preceded consumption and server retirement. Root's
publication audit excludes a server reset; their subtype/self-destruction cause
remains under investigation, and these six are not player-kill credits.

The corrected family4 physical channel2 target opened the rune gate. Ordinary
forward movement crossed the door plane to(-5.49,-130.16,-25.30), beyond its
previous solid bars. Subsequent visible travel explored a south dead end and a
west side passage. An explicitly bounded authored lower-citadel landing trial
used Moon map5 player spawn80d74c5a, offset944, group17c2bd64 at(0.1,-121,-52.3).
Its post-write physics guard failed while the player fell; a native Misadventure
death followed. The write was not retried. The adjacent map's collision was not
loaded at that location. Native Square respawn restored the earned gate phase
and produced a fresh player owner, after which assists were reacquired. Actual
route recovery continues within map12. Phogoth, results and rewards are pending.

### Exact same-scenario Moon and Mars aliases

Pits, Shadow, Dust and Cerberus factories now take the selected node and exact
manifest level. Their checkpoint closures retain that same selection. Registered
aliases80/81/82/83/84/284/310/311/312/313/314/325/326 include original Undying and
its distinct Taken factory where applicable. An independent table checks each
catalog, level, admission hash, completion metadata and checkpoint selection.
The 17-case behavior test plus all-registered startup checks passed in2.548s.
Earth's ready Will and Lair aliases78/79/279/308/309/318 were then registered;
Earth owns their additional behavior coverage. Distinct Dust/Cerberus Taken
scenarios and the Chalice physical carrier remain separate pending work.

### Trial 6 termination and host handoff

Bounded visual route recovery stayed in Gatehouse map 12. Ordinary movement
crossed the earned gate but did not find the lower-citadel transition. The
native inactivity watchdog returned the player to Orbit. The archived instance
retains gateComplete, wave 3 and reach-phogoth with 20 real kills, 16 primary
kills and one death; Phogoth never started. The compact current evidence is
`captures/rpcs3/analysis/20261008-strike-trials/pits-trial6-earned-gate.json`.
This replaces no historical trial record and is not full strike acceptance.

The live DB was archived through SQLite's backup API, and the owned pad was
cleared before RPCS3, server, client container and trace tail were stopped.
All assists and the Luna conversation had already ended. Controller and process
ownership of a3950x was explicitly released to Earth for ordinary Mars trials.
No new Pits trial will start until the physical route and remaining device
bindings are understood. Static inspection found a second map-device wrapper,
`o_strike2_norender_scan`, whose placement binds `dg_portal2_door_rune`; the
current earned command drives `dg_uppercitadel_door` only.

### Distinct Dust policy and Taken Cerberus registrations

Dust's original policy now has typed catalog, registry, encounter, console,
Flayer and objective data, allowing distinct installed revisions to use their
own package identities. The ordinary behavior remains unchanged. A separate
com01 candidate uses its exact registries, controller indices, checksum and
required Taken cohorts. It remains unregistered while the alternate Vex branch
and native blight-child activation are unresolved. Spawn counts and overlap
remain explicit reconstruction choices, not values claimed from package arrays.

Earth's ready Taken Cerberus nodes 76/42, 296/36 and 324/41 were registered through
its separate com01 factory. Focused Cerberus projection and all-registered
startup tests passed in 3.084 seconds. Native variant runs remain outside the
requested scope; ordinary gameplay completion is still required.
