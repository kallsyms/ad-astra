# Quest progression BAP integration — 2026-10-14

This work integrates the shared source-qualified investment quest policies with
the normal BAP and owned-character API paths. It is separate from the completed
Wolves' Gambit validation; the prior earned databases, traces and accepted
completion packet remain unchanged.

## Native vendor and current-state projection

The ordinary `0x0388` request selects a vendor, event, action and sale. Its
handler now uses the same DB eligibility evaluator as offer enumeration and
executes acquisition, manual advancement or redemption atomically. The
authenticated Sandbox offer listing is supplemental diagnostics; it does not
replace the native NPC interaction.

Current quest resource updates publish committed item tombstones, current
inventory/equipment/currency, progression and scoped history. Qualified quest
stage updates use the current trusted 1024-value selected-character field12
baseline. Current account-offer values use account field14.1 with no fabricated
refresh timestamp. Initialization-only selected fields6/7 are not replayed.
Durable claim and acquisition receipts retain the removals and stage-publication
need across a failed whole transport write.

Automatic transitions run in the existing owned-counter, bounty, activity-XP
and authenticated equipment transactions. Current-condition reconciliation at
character selection and quest synchronization repairs already earned automatic
steps without completing counters or bypassing manual NPC actions. Actual
activity-start acquisitions run only after current-scene Ready/Started.

The ordinary `0x0385` purchase path now dispatches exact declared quest sales
before the existing engram fallback. Return to the Prison's Variks sale23
charges100 Glimmer, grants the source Elders Sigil, and freezes the original
owned objective or EMPTY decision in the same transaction. Its request identity
comes from the actual session/context, never the optional timestamp.

## Factual gameplay boundaries

Speaker, A Key Awaits and A Hero's Return use real admitted native activity
results. The DB freezes the original eligible quest keys or EMPTY before the
whole result write and commits only afterward. Speaker's source boundary is
before movie playback; the latter two use their guarded movie retirement.
The Awoken has its own installed two-film adapter and emits one result only
after both declared films retire. Its initial insertion/spawn remains an
explicit reconstruction because no retained native183 entry was found.

Source artifacts are in
`captures/ps3/analysis/20261014-story-quest-progression-base-dark-howl/`, including
the Speaker/Awoken catalogs and contracts, tutorial-cache hardware receipt,
Against the Hive acquisition contract, and talent-node upgrade contract.

Against the Hive uses an actual personal kill, the current admitted Cosmodrome
activity, and an explicit source-classified11-hash Hive roster. Unknown victim
hashes remain unsupported. Authored activities attach evidence to the existing
`combat.report` CAS transaction. Unscripted patrols require a separate durable
first-source transaction; no fictitious mission controller or completion award
is introduced.

## Follow-up native handlers

The source-qualified `0x0321` request upgrades an owned subclass node using its
persisted item XP and exact deterministic free-step policy. It always publishes
the current item/talent and gameplay build on success or delivery retry, even
when no quest transition occurs. Its ordinary generated completion carries the
changing sequence shown by actual hardware1838/54814.

The generic `0x0259` loot request and selected-character field10 allocation
codec are grounded in actual hardware kill5133, allocations5136 and
pickups5346/5354. Shiplink scheduling is an explicit preservation policy over
source-qualified Venus Patrol Vandal kills: each qualifying drop describes four
Shiplinks, and only an actual bound pickup can increment the original owned
Scattered Pack objective. Shiplinks are quest-only world allocations, not an
invented persistent inventory reward. Allocation source/list/pickup are scoped
to the actual native C03 prefix, owned world and current content ordinal, so
old allocations cannot be projected into a restarted native death ring.

At this log's initial write, the vendor/Dread interim snapshot has passed the
focused BAP/game/debugAPI/DB checks. Static/build validation and native110
Amanda/offer validation are still in progress. The later talent/loot handlers
are outside that interim snapshot and require their own integrated checks.

## 2026-10-14 native NPC and cinematic validation addendum

The normal vendor/Dread interim binary `51fc83bd` from exact source manifest
`16ed930a` passed the focused four-package checks and staticcheck0.8.1 with
Go1.26.3. It excludes the subsequent loot/talent changes. Four of the agreed
seven focused native workflows completed on owned110:

- Amanda's actual claim retired Titan38747, granted the Arcadia jumpship and
  Nothing Left but the Fall39092. Zavala's actual Continue advanced39093;
  the separate level4 Patrols101 offer was also accepted.
- Petra's actual Queen's Wrath Welcome to the Reef acceptance created39112
  once with all counters zero and parent stage100. The exact visible offer
  references Variks, the Cryptarch and the Eye of Osiris as its objectives.
- The Speaker's actual film/result advanced39104 to39105 with zero new
  objective progress and stage200. The native successor tooltip is titled
  THE DARK BEYOND; the DB policy describes Get a Warp Drive. Actual Orbit,
  quest inspection and Circle back to Orbit remained responsive.
- The Awoken played its two distinct films in package order, changing native
  Current17 to Current1. A read after the first retirement/second arrival still
  had zero result/claim and owned39133/stage200. Only the final second-film
  result advanced39134 Ishtar Collective/stage300 once. Actual quest inspection
  showed it incomplete; Circle returned to responsive Reef Orbit.

All starting states were explicitly declared fixtures. The minimal Amanda
fixture needed the normal post-intro native673 correction; the later level40
fixtures retained accepted access/loadout state while removing legacy ambiguous
quest ownership and inserting only the requested starting child. Normal offline
conditions/transitions ran twice without changes before those boots. Failed
rank4 Reef access and legacy duplicate-parent trials remain separately retained;
no eligibility or duplicate-parent guard was weakened for these passes.

The reviewer owns the compact independent packets under
`captures/rpcs3/analysis/20261014-story-quest-progression-native-*` and the shared
native checklist. Bulk media/private DBs remain in their per-trial ignored roots.
The exact last owned110 native lifetime60/start970320357 and both owned110
containers were stopped after the Awoken quest/Orbit proof; stopped receipts
remain in `.d1/quest-awoken-level40-coherent-native-20261014-sol/`. Other clients
were untouched. No combat, rewards or earlier Wolves proof was replayed.

The measured Petra stance is now reusable through
`tools/input_examples/routes/reef_petra_measured_approach.json` with ordinary
identity/physics guards. Route validation and scoped `git diff --check` pass.
The route establishes travel only; the actual NPC offer/action must still be
observed separately.

A finite subsequent source-only Super action discriminator is retained at
`captures/ps3/analysis/20261014-super-node-action-classification/`. Exact pristine
native instructions show state3 for an unacquired node whose full eligibility
mask remains nonzero after display ignores bits2 and5. Tooltip reason13 is a
generic denial rather than an observed failure bit13. The separate111 owner
observed a real Flashbang15 request but no Super20 request. This addendum does
not claim the exact failing bit, a successful upgrade, or a seventh-workflow
pass. No native111 access or writes were performed by this source worker.

Exact durable review directories for that addendum are
`captures/rpcs3/analysis/20261014-quest-vendor-native-review/`,
`captures/rpcs3/analysis/20261014-quest-vendor-expansion-native-review/`,
`captures/rpcs3/analysis/20261014-quest-speaker-native-review/`, and
`captures/rpcs3/analysis/20261014-quest-awoken-native-review/`. The last directory
also retains the zero-before-final and stopped-process receipts.

The subsequent source/native-owner join identified a concrete missing
prerequisite. The old talent extractor named the serialized property header as
the activation structure, eight bytes early. The native activation pointer is
`S=N+relativeStepOffset+0x28`; its required set is `S+0x10`, rather than the
sentinel previously read from a different field. Striker Super20 requires an
acquired member of movement set `cef1391d` (Lift0), and Lift0 requires any
acquired grenade member of set `2305c3b4` (nodes1/15/16). Flashbang15 is the
actual native eligible first choice. The source check therefore establishes a
missing required-set failure; it does not claim a sampled raw failure mask.

Independent cached-source confirmation covers all30 dependency nodes across
six legacy subclasses in `dependency-confirmation.json` under the action-source
folder. Every node has one deterministic free step with no explicit node-index
prerequisites, material/condition arrays, alternate-action flag or bound item
restriction. The corrected policies retain every legal any-member group
alternative; they do not require all grenades or grant a starter node silently.
The investment/DB owners are implementing those source checks. The BAP handler
integration test now uses ordinary15→0→20 requests, retains out-of-order denials,
and verifies current talent/XP publication after a failed whole write. That
changed integration test still awaits the coordinated focused check at this
addendum; no native upgrade pass is asserted here.

The coordinated `talent-focus1` run subsequently passed both
`TestTalentNodeUpgradeNativeRequestAndBounds` and
`TestNativeTalentUpgradeUsesOwnedItemXPAndRetriesCurrentBuild` against the
corrected30-policy catalog and DB prerequisite enforcement. Investment and DB
focus also passed. No further BAP change was needed after the test's
`c6de8259` source freeze. Native111's owner preserved the stopped earned state;
actual15→0→20 client purchases remain pending the combined normal build and are
not counted as a pass by this source/test result.
