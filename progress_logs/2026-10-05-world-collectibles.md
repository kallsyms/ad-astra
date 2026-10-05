# World resources and chest implementation

Starting revision: `18ef57c67647ddef9c1a32c92a6d944bd974c094`.

Requested scope: generated resources and ordinary/gold chests across authored
maps, actual inventory rewards, durable per-character gold-chest discovery,
and native interaction/re-entry validation with reusable measured routes.
Ambient enemy scheduling is outside this task.

## Work checklist

- [x] Inventory resource/chest sensors and map/controller package bindings.
- [ ] Recover interaction identity, lifecycle and reward/history semantics from
  packages, hardware captures and native consumers.
- [ ] Implement typed generated activation/lifecycle and atomic, replay-safe
  resource/chest awards using existing inventory and persistence helpers.
- [ ] Verify gold chests remain discovered per character across reconnect and
  restart, with distinct character eligibility and appropriate rewards.
- [ ] Run static/behavior checks against independent evidence.
- [ ] Use a historical Destiny 1 location guide, navigate to ordinary/gold
  chests and resources, exercise actual interactions, and preserve coordinates.
- [ ] Update current notes and record validation limits; restore owned runtime.

The prior September 11 Spinmetal probe established activation and the harvest
incident, but not inventory credit or production respawn. October 4 Patrol
travel acceptance established zone transitions, not collectible behavior.

## October 5: authored definitions and native discovery path

The registered PS3 1.24 world scenarios contain 121 resource controllers and
130 ordinary chest controllers, with 4,853 candidate placements. Earth uses
the authored prefix `thorium_` for Spinmetal, Moon `coils_` for Helium, Venus
`bloom_` and Mars `iron_`. These are offline content classifications, not
client-supplied reward names. `chest_mc_` belongs to ordinary chests.

The `8080092e` object-spawner definition contains an `80800406` placement array
at descriptor +0x44. Each 128-byte entry names an entity template and carries
a quaternion and position. Entity class `80800734` names component definitions.
Resource/ordinary-chest component `808034a1` extends `808033f2`; root +0x194 is
the interaction target token. Spinmetal's `de9cb611` independently matches the
September 11 hardware harvest incident. The inventory reward is the actual
material definition (Spinmetal raw kind 34362/public hash 2882093969), not an
identically named quest/display token.

All 20 fixed gold-chest placements were recovered: five per planet, using
component `808034ad`, base `8080343d`. Root +0x188 is the interaction target;
+0x18c is a per-character discovery public hash. All 20 discovery hashes
already exist in the generated investment unlock registry. Global placements
have map index -1: their real scopes come from scenario scene/resource-list
membership, sometimes spanning adjacent bubbles. They must not be assigned an
invented map index or globally accepted solely by target hash.

Native PS3 1.24 evidence (CA ELF SHA-256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
patch provenance
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`):

- `00cb8df0` copies definition +0x188/+0x18c to runtime +0x1c8/+0x1cc.
- `00cb8ed4..00cb8fdc` resolves the discovery hash in the character's unlock
  catalog and removes an already discovered entity through `0013f4b8`.
- `00c5be6c` reads the character's source-index history byte and returns true
  for native value 2 (wire `HistoryTrue`). Use registry `SourceSlot`, not the
  registry's separate runtime ID.
- `00cb8fe0` suppresses interaction for either a prior local interaction or a
  previously discovered chest.
- `00cb900c..00cb90cc` gets the object's position and sends target +0x1c8 through
  `005b0a48`, then marks the local interaction performed.
- `005b0a48..005b0b34` constructs the actor snapshot and the incident tail:
  target at native +0x58, position +0x60 and current map ordinal +0x70.

The complete actor reference encoding remains under investigation. The known
74-byte Spinmetal and ghost incidents have an observed 25-bit reference, but
native type-25 serialization has dynamic dispatch. A decoder must not claim
that this observed width covers every possible reference form.

Hardware authority lifecycle evidence already preserved in
`captures/ps3/analysis/20260911-spinmetal/activation-lifecycle.json` requires a
generation change for both removal and recreation. Same-generation toggles
do not recreate a collected node. The one observed respawn interval is evidence
of lifecycle, not a universal timer policy.

## Implementation and initial checks

Added typed catalogs for all four planets, native object-controller activation,
retained collectible generations and observed candidate selection. Interaction
authorization joins actor ownership, current scene, target and object position
to a native-selected candidate or a fixed gold-chest placement. Incident serials
remain associated with their original controller generation so a replay cannot
claim a later respawn.

The existing activity-award transaction now supports stack-aware grants,
capped Glimmer and once-per-character discovery groups. Character locking makes
the history check, sequence position, item mutations and receipt atomic.
Inventory projection and DB discovery checks share one stored-history decoder;
Warmind and collectibles share the inventory/history publication helper.

Initial behavioral checks cover the independent hardware node position/actor,
wrong-zone/admission rejection, fresh observations after respawn, old-event
replay, stack merging/overflow, immutable receipt quantities, per-character
discovery across launches and rollback of a failed reward. The affected BAP,
DB and investment suites passed on a3950x before native testing. Later changes
add heartbeat-driven respawn and imported-history coverage; final validation
must include those changes.

Native trial uses the stopped `d1-generated-server-20260926` and
`d1-generated-client1-20260926` pair on a3950x, with a new disposable
`world-collectibles-20261005.sqlite` copied from the October 3 destination
fixture. Character `generated-destination:titan-light8` is level 40, light 8.
The first trial binary SHA-256 is
`606418e0dd4dc8099670a544f06e0baf4a4fdc5ae49d5026902b65e6fbc4e606`.
It precedes the heartbeat-only respawn addition. Baseline binary, launch scripts
and client config were backed up before starting the pair. LLVM PPU/SPU and
Vulkan 1280x720 were confirmed; no gameplay assists are active.

The client is the established custom Linux RPCS3, UUID
`PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a`, using
`progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.
An initial launch lacked the container's Qt plugin environment and exited;
relaunch with the existing `/usr/plugins/platforms` environment succeeded.
Initial cache compilation and account announcement dialogs were allowed to
finish. The inherited timing-only Director script missed its target at this
frame rate; screenshot-feedback cursor control uses the existing
`cursor --full-screen` option on the dedicated Xvfb display.

### Native interaction and launch-persistence correction

The Luna survey reached a real Steppes Spinmetal prompt at measured player
position `(-13.427447, -718.720459, 14.955947)`, near authored candidate 13
of `70c1fc84:4:3`. The four-second Square interaction emitted C12 events
1504/2677 at 2026-10-05 21:22:55 UTC. The typed decoder accepted it, but the
transaction failed because unscripted patrol launches had never persisted a
`game_instances` ownership record. The activity stream closed and the native
client re-admitted/respawned. No material was granted in this failed trial.

Unscripted launches now persist a typed creation snapshot through the existing
game-store interface. A regression test creates an actual patrol launch and
checks a durable, idempotent material award. Full Go tests and staticcheck
v0.8.1 passed on a3950x. The replacement binary SHA-256 is
`1a73fa7e3982308579ed7f798fada9056c26e676df16480f23e0f39a8c126660`.

A guarded return to the measured node after the failed stream applied its
position writes but failed the post-write physics-owner verification. Its
journal was preserved and the write was not retried. The emulator was stopped
and restarted for the corrected-server trial.

### Spinmetal grant and respawn pass

At 21:39:23 UTC the corrected server accepted a normal Square harvest from
`70c1fc84:4:3`, candidate 15, at `(-14.238317,-717.288940,14.786159)`.
The client displayed the Spinmetal reward notification; the character's
material balance changed from zero to one (`60000019d757b330`). No health
assist was active for that harvest. A guarded return to the previously
measured player pose avoided repeating navigation. The controller subsequently
reported generation 3, enabled, candidate 3 at 21:43:26 UTC. This verifies
the configured four-minute removal/recreation cycle, not retail timer parity.
Compact incident and lifecycle evidence is in
`captures/rpcs3/analysis/20261005-collectibles/spinmetal-grant.json`; reusable
player coordinates are in
`tools/input_examples/routes/cosmodrome_steppes_spinmetal.json`.

The first ordinary-chest approach targeted a low rock-wall placement beneath
the harvested hill. A Vandal killed the character during navigation. After
normal respawn, a bounded ten-minute damage refresh used the existing guarded
`rpcs3_vitality_assist.py` helper; its journal is retained with the trial. The
helper expired normally. No enemies, collection incidents, or award flags
were edited. The blocked rock approach was abandoned, and the existing
Restoration network-terminal pose replayed successfully in the same Patrol
Steppes geometry. Native entity inspection independently confirms all sampled
chest/resource positions agree with the authored catalog.

All four collectible JSON files regenerated byte-identically from the package
tags. All gold reward sequences resolved for Titan, Hunter, and Warlock in a
one-off check. Full Go and PostgreSQL suites passed; subsequent capped
Glimmer and concurrency checks passed on both databases. The tests cover
concurrent discovery, imported flags, character isolation, rollback, stack
overflow, and replay. Glimmer grants preserve an imported balance already
above the cap instead of reducing it. The disposable test character initially
had all 20 gold-chest discovery slots false.

### Gold-chest interaction and departure regression

A long analog-navigation-only trial triggered the native idle warning and
returned to orbit. No watchdog bypass was added. A fresh Patrol launch used
purposeful sprint/jump controls and the measured Dock 13 approach. The valid
leave exposed a separate handler fall-through: after the core retired its
admission, `handleGeneratedStory` still attempted gameplay admission checks.
Departure now returns after successful core handling; a regression test covers
both Patrol and Restoration without closing the transport. Full Go tests and
pinned staticcheck v0.8.1 pass after that correction.

At 22:18:42 UTC, the real Dock 13 gold chest opened via Square, emitted
C12 events 1504/2451, and displayed the Gatewatch gauntlets reward. The database
atomically recorded target `72079a33`, source history slot 276 changing from
false (1) to true (3), and one Gatewatch item. Evidence and the reward screenshot
are in `captures/rpcs3/analysis/20261005-collectibles/gold-chest-grant.json`
and its adjacent PNG. The measured player approach is
`tools/input_examples/routes/cosmodrome_dock13_gold_chest.json`.
No health assist was active. A fresh-login discovery revisit remains to be run.

The Steppes `chest_ship` candidate was confirmed in the native interactable
list at its exact authored position, but the visual route repeatedly reached
the basin beneath its platform. That approach was abandoned without claiming
an interaction pass. The existing Mothyards boundary hop applied its write,
then failed the post-write physics-owner guard during the zone transition.
It was not retried or bypassed. Read-only actor inspection and three authority
streams independently showed the character at the measured boundary pose with
Current=48. A separate hop to the established Mothyards resource reference
passed all guards. Its nearby active `00b02852:4:5` candidate 6 provides the
next ordinary-chest trial.

### Ordinary chest native pass

The nearby Mothyards candidate was behind the side panel of a plane wreck.
The visual driver repeatedly returned to the blocked west side; it was stopped,
then bounded supervisor controller inputs backed out north, crossed to the east
end, and approached the visible green chest between the container and fuselage.
At 22:40:05 UTC, Square opened it and emitted C12 1504/2705. The client displayed
Spinmetal x2 and Glimmer +50; persisted Spinmetal changed 1→3 and Glimmer 50→100.
Controller `00b02852:4:5`, generation1, candidate6 authorized the single receipt.
No health assist was active and no object/award state was edited.

The player pose is preserved in
`tools/input_examples/routes/cosmodrome_mothyards_ordinary_chest.json`.
Compact incident, DB comparison, and screenshot evidence are in
`captures/rpcs3/analysis/20261005-collectibles/ordinary-chest-grant.json`
and its adjacent PNG. This validates an actual ordinary chest, independently
of the successful gold-chest and material interactions.

Both emulator and server were stopped for the gold-discovery persistence
revisit. The same DB was retained; the final server build includes the departure
and imported-over-cap Glimmer fixes (SHA256
`94c1ede7337a100223981dcd5285a507683e286352426b12c4726b748c7ef713`).

### Persistence and final coverage

After the full client/server restart, the same character returned to the
measured Dock 13 pose. The chest was absent visually and its component
`80cd007b` was absent from the native registered-interactable list (17 other
interactables remained). Source history slot276 remained true. An additional
five-second Square hold produced no award; inventory, currency balances, and
receipts were unchanged, with exactly one gold-chest receipt. Evidence is
`captures/rpcs3/analysis/20261005-collectibles/gold-chest-restart.json` and PNG.

An additional component-level audit inspected all 1,189 object-controller
bindings outside the ambient resource/chest name families, resolving every
candidate template and referenced component from the registered package view.
It found no omitted ambient material or ordinary-chest controller. The only
additional collectible was Mars `pf_quest_house_of_wolves.o_treasure[0]`,
`844f6b71:4:7`, target `95f76c5f`. That quest encounter treasure is not made into
an always-enabled ambient chest. The complete audit output is
`captures/ps3/analysis/20261005-collectibles/controller-coverage-audit.json`.

Native passes cover Steppes resource collection/recreation, Mothyards ordinary
chest collection, and Dock 13 gold reward/discovery/restart. They do not claim
every candidate in every zone was visited. All four authored catalogs regenerate
exactly, and controller/component coverage was checked statically. Full Go tests,
pinned staticcheck v0.8.1, PostgreSQL award tests, Go formatting, route validation,
and diff checks passed. Original random loot odds and retail timers remain
unrecovered; explicit bounded preservation policies are documented in notes.

Trial teardown stopped the owned emulator and both owned containers. Trace
mirrors were stopped. The original server binary, server start script, RPCS3
config, and client launch script were restored and verified against their
pre-trial hashes. Disposable DBs and bulk media remain ignored; only compact
protocol/award evidence, three screenshots, and reusable routes are tracked.
No commit or push was requested for this work.
