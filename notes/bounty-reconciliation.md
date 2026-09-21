# Bounty reconciliation

## September 15 state ownership update

Bounty claims now initialize missing XP counters from stored character state
or zero, and atomically persist level and native history with the claim receipt.
The 2048-entry selected root.11 history is also the Director flag array. Its
native values have two bits; old three-bit probes included an adjacent presence
bit. See [state audit](server-state-audit.md).

## Observed protocol

Hardware reference: `captures/ps3/traffic/20260730-222358/decrypted/decrypted_bap.jsonl`.
Derived evidence: `captures/ps3/analysis/20260912-bounties/invincible.json`.

Invincible! (`96fe`, public hash 1005944510, objective 1730759188) requires
30 kills without dying. In this Patrol recording, 30 distinct client C12
incidents each precede a server runtime-item `80801732.root.6` counter update
by 45–216 ms. The final counter arrives at frame 25608. The player claims the
bounty 27.272 seconds later, before leaving Patrol. This is incremental
reconciliation during gameplay, followed by a separate client-initiated claim;
it is not a mission-end batch or a client-only inventory removal.

C12 here means selected-account action 0x12 inside BAP message 0x08. The
capture-correlated kill family includes event IDs 606, 1484, 1893, 3044.
Damage companion incidents are not extra kills. The first four decoded payload
bytes distinguish reports; bits 35..98 identify the reporting character.
The latter mapping agrees across all 348 kill reports and four death reports
in this recording. Remaining combat fields are mostly opaque. Death uses
606/1662/2184 without 1893; live misadventure reports also exercise a shorter
176-byte form. The server checks activity ownership and reporting character,
deduplicates by launch/report, increments the streak on kills and resets it on
death. Once complete, the bounty stays ready to claim.

Manual claim is generated request `0192`:

- token: 16 bits; key-present flag: bit 16;
- runtime key: bits 17..80; raw item kind: bits 81..96;
- quantity: bits 97..128, biased i32; trailing seven zero bits.

Invincible claim: connection 8/frame 25836, context 198,
`0192b000000cebebdd84cb7f4000000080`. Server frame 25838 deletes the runtime
item, clears selected slot 256, updates progressions and history; frame 25843
acknowledges with `00c801921800000000`. Eliksni Hunting (`96f3`) follows the
same operation at frame 10956, with a separate Bounty Hunter quest advance.

## Rewards and durable state

Selected-character root 8 carries a seven-bit active progression count (37 in
this reference), followed by capacity for 127 sparse entries. Slot **3** is
character XP; slot **17** is Vanguard reputation. The package mapping now identifies slot **5** as `character_level`
(public hash 1716568313), correcting the earlier Striker-XP interpretation.
The subclass runtime item `60000019d42416a9`, kind `82c6`, has a separate
progression which happened to advance alongside it. See
`notes/bungie-import-fidelity.md` for all 37 mapped character slots.

Invincible awards 2500 XP and 50 reputation; Eliksni Hunting awards 3000 and
65. Each progression has three accumulation fields, not three separate
rewards. The last sent pre-claim snapshot can predate ordinary combat XP:
subtracting two snapshots does not necessarily isolate the bounty reward.
Selected root 11 has 2048 optional two-bit history entries; the observed
claims set raw 3 at indices 1491 and 1480, respectively. These two mappings
are explicit; no universal kind-to-history-index formula is established.

The DB transaction validates owned active bounty identity, objective completion
and initialized reward baselines. It atomically removes the item/reference,
awards rewards and retains a claim receipt. Exact retries return that receipt
without awarding again. Claimed keys cannot be reused. Outbound investment
projection suppresses replayed creation and deletion rows, clears unused selected slots, and overlays
persisted progressions/history when the native progression update is sent.
Initial inventory membership must precede progression initialization.

`v2/internal/investment/bounty_rewards.json` now contains package-derived
reward declarations for all261 active bounty definitions. The two supported
claims read their amounts from that catalog. `bounties.go` retains only the
separately validated history mappings and reward-hash→progression-slot adapter;
it rejects unknown or zero-value reward semantics without a partial grant. Objective persistence remains
shared with other quests. Live event credit currently supports Invincible in
solo Patrol; this is not a general enemy-faction/weapon/medal predicate engine.
Equipment XP, level-up effects, reputation rank rewards, vendor acquisition,
and the Bounty Hunter follow-on quest transaction remain outside this change.
The progression overlay recognizes the observed sparse root-8 prefixes, not
every possible selected-character schema variant.

## Live verification

`captures/rpcs3/analysis/20260912-bounties/` contains the minimal kill/claim
wire excerpt, DB receipt and screenshots. A DB-seeded Invincible instance at
29/30 rendered with that counter. A subsequent fresh trial used the same
seed, killed a nearby Fallen with controller inputs, and received the native
kill report `06282f76`: persisted progress became 30. The menu displayed
Completed and X Complete. Pressing X sent `0192`, removed the bounty (6/16 to
5/16), and displayed +50 reputation. DB character XP changed from
[351,4351,12970] to [2851,6851,15470]; reputation changed from [65,65,65] to
[115,115,115]. These are explicit test baselines, not a reconstructed complete
character investment state. A full emulator/server restart with the claimed DB
passed character selection and catch-up; `restarted.png` shows the bounty still
absent (5/16). `restarted-projection.json` confirms the saved reward values were
sent and no claimed-bounty row was replayed. The receipt and balances remained
identical.

The September12 seed used the original imported runtime identity
`60000019d7d7bb09`; arbitrary identities failed initialization at that time.
The September15 state audit resolved the owned-item projection dependencies.
Candidate39 cold-loaded a DB-seeded Invincible with fresh identity
`6001a0d170000001` at30/30, displayed Completed and the2500 XP/50 reputation
rewards, and redeemed it through the native UI. The server removed only that
Titan's bounty and wrote one claim receipt. With no captured counter baseline,
slot3 became[2500,2500,2500] and slot17 became[50,50,50]; the Warlock's counters
and inventory were unaffected. Evidence is under
`captures/rpcs3/analysis/20260915-state-audit/`. This verifies initialization
and redemption of a fresh owned identity, not a general vendor acquisition flow.


### Counter identity versus combat incident type

The30 server updates address the runtime bounty item60000019d7d7bb09,
`0eb6ac38`/schema80801732, objective array root.6 slot0. This is a positional
counter on that particular item instance, not a global kill count or the first
bounty in the inventory UI. The same eight-counter field carries other quests:
Essential Elements uses slot0 for materials and slot1 for Arc ability kills.
The item's ordered objective definition supplies meaning and completion target.

Invincible96fe maps to objective hash1730759188, target30, description
“Kills Without Dying”, content identifier
`r1_s4_bounties.vanguard_prerelease.bounty13.kills_without_dying`.
That public objective is attached only to this item hash in the inspected final
manifest. Its package item has objective reference0142 in80804f8d and a separate
0184 reference in808019c3. The latter matches runtime root.5 selector388.
Those compact references are not the public manifest's index431 and must not
be interchanged or described as a generic kill-type enum.

The preceding client C12 packets are general combat incidents. Their
606/1484/1893 kill family also appears in Dark Within/Warmind mission accounting.
3044 is a companion tag used by the current narrow Patrol adapter, not a bounty
ID and not universally required for mission kills. The same event can feed
mission statistics and eligible item objectives. The server currently chooses
the Invincible objective explicitly, increments on an owned/deduplicated kill,
and resets on death until complete. The package reward extraction does not
replace that predicate/reset adapter with a generic rule interpreter.

### Package reward integration, September12

All261 active manifest bounty identities were extracted from the matching
0131_patch4 package view. `generate_bounty_rewards.py` reads the actual
80801908 component, resolves compact reward identities through80a5f241, and
independently checks every value against the manifest. It requires every bounty
row, preserves zero values, and records row/input hashes.211 definitions have
at least one nonzero declared value. The embedded artifact contains only derived
metadata; runtime needs no package files or public SQLite database.

`BountyRewardsByRawKind` exposes these declarations. `BountyByRawKind` combines
one with a supported history index and supported progression mappings. Reward
amounts are no longer literals in that function. Existing immutable claim
receipts continue to retain the exact decision used when redeemed. Additional
bounty history mappings and combat predicates remain needed before expanding
live claim/gameplay support beyond the two verified claims.

## Sandbox bounty management

These routes require `-sandbox` and an Ad Astra bearer token linked to the
owning RPCN account. Supply database character IDs, not public decimal IDs.

- `GET /Sandbox/bounties?character_id=...` lists active bounty items (including
  runtime keys), claim receipts, and reward progressions.
- `GET /Sandbox/bounties/progress?character_id=...` returns active bounty
  counters and supported objective definitions. The response retains the shared
  `quests` array name used by the quest progress API.
- `POST /Sandbox/bounties/progress` accepts the shared counter mutation:
  `character_id`, `runtime_key_hex`, unique `event_id`, `mode` (`set` or
  `increment`), and `objectives` with `objective_hash`/`value`. The first update
  must set every defined objective. `expected_revision` optionally guards
  concurrent edits; retrying an identical event does not apply it twice.
- `POST /Sandbox/bounties` accepts `action: "remove"` (or `"delete"`),
  `character_id`, and `runtime_key_hex`. It deletes the bounty/reference without
  redeeming it, awarding rewards, or manufacturing a completion receipt.

For Invincible!, objective hash1730759188 set to29 means29/30; setting30
makes it ready for the ordinary in-game claim. Objective definitions and native
claim support are still limited to the implemented catalogs/adapters.
Progress updates dispatch persisted counters; removal dispatches the current
inventory membership, including cleared selected slots. Responses distinguish
DB persistence from live delivery errors. Reconnecting restores stored state.
These endpoints have handler/persistence/auth tests, but no new live RPCS3
trial was performed specifically for the sandbox routes.
