# Mission entry gate preflight — October 2, 2026

Bounded offline follow-up to Dark J. No RPCS3 was started, no client or NPC state
was changed, and no commit/push was made. Scope was Restoration, Warmind and
Lair first/private scene authority and the actual progression inputs, preserving
the existing dirty source tree. Exact clock/seed/ciphertext equality was not an
acceptance criterion.

## Confirmed corrections

- Lair Refinery's local scenario placements `3c3ec728:29:42..47` were constructor
  resets without enabled authority. Independent July27 primary1/frame3145 and
  July29 primary2/frame2396 enable all six. Named entry commands now enable the
  trash/playfight, central/dialogue, phase01 arrival and phase03 approach
  placements. Trigger47 is the real later Blast-approach input; 42/43 drive
  entry encounters. Authored map19/resource group0, rather than registry alone,
  establishes primary ownership. The differing phase01 activation samples2465
  and685 are retained as evidence only; production uses its live clock.
- Lair Rocketyard's two local placements40/41 are likewise enabled in both
  independent initial snapshots (July27 frame1208; July29 frame1912). Named
  entry commands now cover state16ef45fe through the existing initializer.
  Blast48 was already explicitly enabled in the complete e54193d4 command
  table; no duplicate policy was added.
- Warmind Shore's named arrival20 belongs to primary map11/group0. June16
  primary13/frame56603 explicitly enables it; there is no earlier/later
  primary update to that trigger in this capture. Public companion16 carries
  the real incident2665 at56632 without declaring this registry. The existing
  primary initializer covered only private Terrestrial map9 and omitted this
  Shore placement. A primary first-entry annotation now restores it. Neither
  companion ownership/routing nor the mission's `reach_shore` prerequisite was
  changed. The accepted Sparrow interaction still precedes progression to
  `scan_amplifiers`.

Compact independently decoded evidence, capture hashes and authored names/scopes:
[`entry-authority.json`](../captures/ps3/analysis/mission-entry-gates-20261002/entry-authority.json).
It contains decoded fields rather than response blobs or captured scheduling
rules. No new unknown-field semantics or Ghidra claim was necessary for these
known trigger authorities.

## Behavior checks and limitations

`TestMissionEntryPublishesAndRetainsTriggerGates` uses actual owned admission,
C15 Current and successful writer receipts for Refinery, Rocketyard, Blast and
Shore. It decodes enabled authority from publication, then applies a later owned
disable at sample901 and verifies both fields survive refresh and departure/
re-entry. First-entry activation samples are deliberately unconstrained.
Existing phase-scene failed-write/retry tests exercise the same preparation and
commit path; no second copy of that machinery was introduced.

The existing `TestPublicWorldRoutingUsesPrimaryAuthorityWithoutAmbientRegistry`
now checks actual primary authority and companion omission (including absence
of a companion lifetime), then sends the real captured Shore C12 through the
adapter with only authenticated player identity changed. Before the Sparrow
prerequisite it leaves `loading` unchanged; a foreign player cannot leave
`reach_shore`; the owned player advances to `scan_amplifiers` with real writer
receipts. Existing foreign-character, mismatched-map and closed-companion checks
remain. The prior Sparrow interaction is explicit test state; its unrelated
award/publications are covered elsewhere, not claimed by this test.

Two harness corrections during development were necessary: frame56632 has four
messages, so lookup must select C12 rather than its first C06; the adapter drains
its outbox and needs a writer, so a bare routing predicate harness cannot call
it synchronously without receipts. Neither failure justified a production change.

## Remaining scene inventory

- **Restoration Dock:** actual entry trigger7556a7bb:29:9, all17 squad-to-AI
  bindings, ambient AI vector and positive north2/south1 demand are already
  explicit. Other local phase trigger1200a031:29:24 and private monitor resets
  were also defaults in successful generated-local R. R independently spawned
  nine ambient enemies and Riksis/three support, completed thirteen real kills,
  both rewards and Continue. These are preserved historical behaviors, not
  newly missing initial authorities. Reference: September17 Restoration log,
  Q/R sections and `live-r-members-completion.json`.
- **Warmind Terrestrial:** guards52/53 enabled, all27 AI bindings, pipe-room
  squads11/12 demand[2]/[1], terminal/filter, door and array arguments are already
  explicit. Monitors49/50/51 lack captured sensed state, as in the successful
  September18 `objects` run: real first-room kills opened the door, monitor49
  activated room02, actual later guards/terminal/waves/array completed. A191-bit
  captured sensed record versus a constructor reset is not by itself a missing
  producer. Monitor timing and real full progression on this complete generator
  still need native acceptance; no sensed observations were manufactured.
- **Lair Sepiks:** pre-removal revision
  `69fe05b9b800e02674244abc00c8de62729898c1`,
  `devils_lair_sepiks_initialization.go:generatedDevilsLairSepiksInitial`,
  explicitly enables only registryfe8501fa's `pt_arenaentry01`. Scenario local
  triggers49/50 remain constructor resets. That initializer policy is unchanged;
  historical AC fully completed the generated Sepiks stage, two fresh
  reinforcement rounds, boss, results and Orbit. Reference:
  `2026-09-20-devils-lair-ac-live.md` and its `sepiks-ac-completion.json`.
  Absence of a July retail Sepiks scene does not justify inventing new enables.
- **Objectives and progression:** existing mission phase prerequisites and named
  objective selection remain intact. Tests which directly inject named effects
  establish serialization only. This slice establishes the repaired entry
  observation gates, not all downstream native HUD/audio/objective behavior.
- **Extra resident globals:** the old cold-scene audit omits four earlier
  Restoration/Warmind resident globals (51f665ba:33:30,6071a5f0:17:17,
  bdf3e29c:17:26/30) and Lair's earlier Sepiks soul/filter globals. Their required
  earlier lifetimes are not established by a fresh isolated private snapshot.
  Current selected-scene filtering can exclude previously retained controllers;
  this remains a prior-scene/retained-roster question for the separate audit,
  not proven harmless and not a reason to initialize every registry globally.
  The ambient respawn timer's rearm policy remains separate from startup timing.

## Checks and source identity

Final source snapshot has1281 entries, verified on a3950x; manifest SHA256
`a08534d334b986ac20534bfba626b1df2b6fc2f12d11db67bd153ededf0a371e`.
Manifest basename `source-mission-entry-gates-typed-fixture-20261002-manifest.json` is
preserved locally under `.d1/runlogs/generated-acceptance-20260926/` and remotely
under `/home/nickgregory/d1-generated-acceptance-20260926/check-peer-parity/`.
These paths locate checks; durable semantic evidence is linked above.

- Focused entry/routing/shared whole-write tests: PASS0.795s.
- Full `go test ./v2/internal/bap -count=1`: PASS23.389s.
- Relevant entry/routing/phase-scene/story-delivery race tests: PASS10.699s.
- Full BAP and race ran concurrently on immutable source manifest
  `d83f6348f4367d2b4b57f8beaa8909f24537b5ed5f06be4af935f858b25cf9b1`.
  Final review changed only test fixture reconstruction: decoded TriggerIncident
  plus existing Header/Player/Sensor writers preserve Unknown48 and replace raw
  identity-offset edits. Production did not change.
- Final typed-fixture routing check: PASS0.539s on final manifest a08534d3…
  (log `mission-entry-gates-typed-fixture-20261002.log`).
- Go formatting and `git diff --check`: clean.
- [Compact verification receipt](../captures/ps3/analysis/mission-entry-gates-20261002/verification.json)
  records exact affected-file hashes and distinguishes the two tested snapshots.

Remote logs beside `check-peer-parity` are
`mission-entry-gates-focused-20261002.log`,
`mission-entry-gates-bap-20261002.log`, and
`mission-entry-gates-race-20261002.log`.

Task-owned production edits: `devils_lair_entry_commands.go`, two-line map20
dispatch in `devils_lair_scene_generation.go`, five-line Shore policy in
`story_scene_commands.go`. Tests: new `mission_entry_gates_test.go` and extension
of the existing Shore routing test in `public_world_state_test.go`. Other dirty
changes in these files predate this task.

## Next native prerequisites

Use J's consolidated owned-container preflight and independently verify serialized
equipment/talents/history before a fresh disposable profile is booted. An old
SQLite copy alone can omit the static resources the old replay supplied; do not
debug that as mission progression. Preserve original DBs and use ordinary
selection/restart, current custom RPCS3, both LLVM decoders and the documented
signedmanifest EBOOT provenance. No new native acceptance is claimed here.

- **Restoration:** declare the historical pre-Q owned98b5 quest and totalXP101941
  if matching its exact reward transition. Q/R earned565combat+1800mission+
  500owned-quest XP; exact precision counts need not match. Routes:
  `restoration_ghost_transition.json`, `restoration_network_terminal.json`,
  `restoration_dock_entry.json`; visual guide `restoration_complete.md` under
  `tools/input_examples/routes/`. Confirm both real scans, Dock entry, nine
  ambient enemies, Riksis/support, reward identities and Continue. Later retail
  reinforcements beyond that historical adapter are not this parity target.
- **Warmind:** historical successful fixture was coherent Titan level40 with
  owned335 gear and Dark1/Warmind0 quest baseline. Verify owned item/native values
  as in J, rather than merely assigning a displayed level. Routes in the same
  directory: `warmind_sparrow_link.json`, `warmind_mothyards_entry.json`,
  `warmind_shore_entry.json`, `warmind_shore_arrival.json`, first/second amplifier,
  private approach/first room/room02/upper guard/terminal, and
  `warmind_array_firing.json`. Observe real Shore incident and amplifier objective,
  door/room02/reinforcement/guards, actual Ghost, three defense waves, array,
  results and Orbit. Keep a valid post-respawn ownership receipt if death occurs.
- **Lair:** fresh Titan owned equipment/talents must be preflighted; start a new
  strike lifetime rather than AC's completed DB. Use `devils_lair_approach.json`,
  refinery combat/exit, blast entry/approach, Walker combat/exit and Lair/guard
  approach routes. Confirm actual42/43 observation, Ghost, three mesh layers,
  real47 approach, Walker, guards, one Sepiks and two health-driven fresh
  reinforcement rounds, final2200XP/history71, results and Orbit. AC's101kills
  describe its run, not a forced completion count. Checkpoint/death lifetimes
  need their separately assigned audit/validation.
