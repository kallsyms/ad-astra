# Clean server/API review — 2026-09-21

Reviewed revision: `7dab20412b10b76cbf172fa527d2f51df50bbd12`.
Scope: both server generations, shared protocol packages, v2 persistence,
investment, mission scripts, account/inventory UI, API, and command wiring.
Two Sol reviewers assisted serially, as required by the repository guide.
This is a review, not an implementation change. Existing unrelated workspace
changes were preserved.

The findings below distinguish reproduced defects, architectural risks, and
explicit research modes. A successful local reproduction is not evidence of
retail protocol equivalence. No emulator or Ghidra session was run for this
review. Paths and line numbers refer to the reviewed revision.

## Reproduced behavior defects

### 1. Activity preparation crosses account/session boundaries

**High priority; ordinary v2 activity path.**
`v2/internal/bap/server.go:3233` calls `pushMainActivityPrepResources` on the
second selected-account heartbeat. At line 4717, that helper iterates every
main connection; it restricts the target to `towerMain()` only when SharedTower
is enabled. Main and activity listeners share the registry. Sending the prep
also consumes the recipient's one-shot `activityPrepResourcesPushed` flag
(line 5064).

A one-off test created main sessions for accounts A and B and an activity
session for A, with authentication enabled and SharedTower disabled. A's push
queued four resource messages for B and set B's prep flag. This prematurely
advances B's protocol state and can suppress its later legitimate prep. This
does **not** establish disclosure of A's database contents: each target uses
its own account-scoped projection.

Use a common account/launch/session association to select the intended main
connection. Apply it to the analogous opt-in Venus interleave (line 3682) and
late prelude (line 3888), too. Verify both multiple accounts and multiple
connections belonging to one account.
The existing `TestActivityPrepResourcePushTargetsMainSessionOnce` creates only
one main session with no account identity, so it cannot catch this routing
error; the Venus interleave test has the same single-account setup limitation.

### 2. Inventory transfer has a separate, incorrect capacity rule

**Medium priority; shared API and normal BAP mutation path.**
`v2/internal/db/api.go:110` rejects transfers after nine items in any character
bucket. `investment.InventoryLayout` already describes bucket-specific limits:
materials and consumables have 20 slots; gear has 10 including equipped items.
Import/reference allocation uses those definitions, but mutation does not.

Reproduction: nine Strange Coin material stacks on a character, another in the
vault; transferring the tenth fails with `inventory bucket full`. Share native
capacity and occupied-slot accounting rather than retaining a gear-specific
constant for every bucket.

### 3. Inventory UI evaluates equip eligibility for the wrong location

**Medium priority; account inventory UI.**
`v2/internal/db/equip_eligibility.go:118` evaluates eligibility for an item's
current character and rejects vault items as not on a character. But
`v2/internal/accountservice/web/inventory-model.mjs:22` requires that current
`canEquip` value for an equip drop onto any destination. `inventory.js` disables
the corresponding action too, although `inventory-api.mjs` implements
transfer-then-equip.

A direct model invocation using the real vault eligibility contract permits
transfer and rejects equip-to-character. Cross-character class, level and
exotic restrictions likewise describe the source rather than the destination.
Evaluate destination eligibility explicitly, or defer that decision to the
authoritative mutation after transfer. The model test's synthetic vault items
inherit `canEquip: true`. The browser test transfers to a character and then
equips separately; neither verifies the combined vault-to-equip drop against
the real eligibility contract.

### 4. Generic quest advancement can overwrite another item

**Medium priority; occupied-key edge case.**
`v2/internal/db/quest_rewards.go:186` derives a successor key and grants the
successor without checking whether that key is occupied. The separate mission
advancement implementation checks precisely this condition at
`v2/internal/db/mission_quests.go:218`. The shared grant helper uses an upsert
and permits changing the kind/hash/bucket of an existing same-account item.

Reproduction: place a material at the deterministic successor key for quest
kind 38889, then complete the quest. The material becomes quest kind `0x97ea`.
This is a sandbox/import/migration or other inconsistent-state edge case, not
a claim that random key collisions are likely. Share collision-safe successor
creation and distinguish insert intent from update intent.

### 5. Character creation discards the resolved account for helmet preference

**Medium priority; normal account-scoped character creation.**
`v2/internal/db/store.go:848` resolves the account into `accountID`, but line
880 passes `input.AccountID` to `accountHelmetAppearanceTx`. The live BAP
caller relies on the scoped Store and omits that input field.

Reproduction: an account whose helmet preference is always-on creates a
character from a hide-in-social appearance, without explicitly supplying the
account ID. The new character keeps `wearHelmet=false`. Use the resolved ID.
The existing preference-inheritance test ends with a preference already
matching its source appearance, so it does not expose the missing application.

## Opaque payloads, rewriting and unresolved protocol behavior

### 6. Two large production hex payloads survived the previous cleanup

**Direct match for the requested literal cleanup; legacy diagnostic path.**
`internal/bap/inventory_acquisition.go:45` contains a 518-byte captured resource
payload and line 67 contains a 155-byte item body. They are concatenated string
constants, which escaped the earlier byte-array scan. A new AST scan evaluated
concatenated strings and constant references and found these two large hex
constants. Their diagnostic gating lowers operational priority, not the need
for a typed representation. Reconstruct the resource/item layouts, including
explicit unknown fields, and compare serialized output to the capture once.

The demo account history JSON also contains two 2,560-byte hex values, and the
offers JSON two 256-byte values. These are decoded enum-state arrays, not whole
opaque wire packets. Defaults plus named/sparse state overrides would be
clearer. The named 24-byte Demonware research key and documented opaque sealed
SignOn ticket are different categories and were not classified as payload
builders needing invented structures.

### 7. Live identity substitution still searches entire bitstreams

**Medium architectural risk; no accidental replacement reproduced.**
`v2/internal/bap/account_projection.go:13` replaces every bit-aligned occurrence
of captured account, character and fixture-alias keys throughout child bodies.
`created_loadout.go:94` independently scans 64-bit windows and may also rewrite
adjacent item-kind bits. `strike.go:12` and `tower_shared_state.go:115` do the
same for sensor identity; Restoration/Warmind use the strike helper at
`restoration.go:604`. `guardian_goal.go:56` searches for an 82-bit goal tuple.

These operations identify values, not schema fields. An unrelated field with
the same value can be changed, and overlapping searches complicate reasoning.
Use decoded record fields or validated schema field locations, sharing the
rewrite primitive between transitions. Preserve identity ownership and
sequence policy as explicit inputs. The strike identity test computes its
expected output with the same global replacement and cannot detect collateral
replacement.

### 8. The default bdDTLS decoder still contains a research search engine

**Medium priority; default v2 world listener, practical impact unverified.**
`v2/internal/stun/server.go:1013` builds candidate keys from security-secret
forms, suffixes, input arrangements, digest variants and HMAC variants.
Lines 1361–1439 try MAC input shapes and 30 IV formulas, score plaintext, and
permit a `legacy-fnv` fallback even with zero structural score.

A matching MAC is required: this is **not an authentication bypass**. The
problem is accepting authenticated ciphertext with a guessed IV/plaintext
interpretation in ordinary serving code. The strict capture decoder in
`v2/internal/stun/p2p_capture.go:14` documents proven MAC/IV/padding behavior,
but uses externally logged session keys, so it cannot simply replace live key
derivation. Recover that derivation, share the proven packet codec, and move
the broad candidate search behind explicit diagnostics.

### 9. Mission squad semantics remain duplicated and encounter-specific

**Medium RE/consolidation priority; not a demonstrated incorrect victory.**
`v2/internal/game/scripts/restoration.js:55` accepts state 4 as an activity
witness, then state 2 as cleared. Warmind defense repeats that model at
`warmind.js:156`, while its pipe squads accept either 3 or 4 at line 146.
`devils_lair.js:185` has separate refinery and other-scene branches, special
positive-population rules for the Walker/guards/adds, and state-4-only boss
handling. Its comments explicitly refer to trials G, X, W and Z.

The tests preserve useful independent reports and exercise stale sequences,
death cleanup, restart and lifetime ownership. They should not be dismissed
merely because the fixtures have trial names. But the production distinction
between mission/actor names still needs a native explanation: why does the
same squad report require different evidence? Recover the shared native state
and population semantics, then centralize observation/sequence/interruption
handling with explicit evidence-backed policy where actor types really differ.
Do not broaden acceptance merely to delete conditionals.

### 10. Several live mission effects explicitly encode reconstructed policy

**Medium preservation priority; live behavior, not optional probes.**

- `v2/internal/bap/devils_lair_blast_door.go:7` calls its opening state an
  empirical candidate whose retail script is not recovered.
- `devils_lair_hangar_door.go:7` borrows Warmind's opening state based on a
  shared prefab, without proof of the native Lair ending.
- `devils_lair_sepiks_reinforcements.go:23` chooses two reinforcement rounds
  with desired counts 1/1; `devils_lair_results.go:5` reconstructs an ending
  absent from the available native capture.
- `devils_lair_sepiks_initialization.go:8` still calls its guard counts
  "opt-in experiment annotations", but the ordinary owned encounter commands
  in `devils_lair_projection.go:276` use them. Boss routing at line 203 is
  explicitly inferred; the zero additional-member demand at line 201 follows
  trial AA's duplicate boss and the fixed-actor model observed for Walker.
  Document this as live reconstructed policy and establish which population
  rules belong to a shared fixed-actor/squad model.
- `devils_lair_checkpoint_scene.go:8` applies Blast's captured reload lifecycle
  to Refinery and Lair using reconstructed entry baselines. The comment
  correctly distinguishes this from recovered retail checkpoint selection;
  those reset semantics still need native confirmation.
- `v2/internal/game/scripts/warmind.js:104` and line 121 explicitly describe
  pipe-door and reinforcement prerequisites as observed ordering rather than
  recovered retail predicates. `devils_lair.js:142` does likewise for Walker
  arrival steps.
- `v2/internal/bap/guardian_scene.go:9` schedules intro effects using elapsed
  timings from one capture; `guardian_projection.go:13` selects rows by
  captured frame/context. Major progression still has input/acknowledgment
  gates, so this is not an entirely timer-driven mission.

Keep wire representation separate from authored mission policy. RE the native
conditions before calling these retail-faithful; playability alone does not
establish that. Named reconstructed policy is preferable to silently treating
an observed sequence as a protocol invariant.

## Duplicated implementations and policy

### 11. Both generations carry large copies of STUN and HTTP codecs

`internal/stun/server.go` and `v2/internal/stun/server.go` duplicate NAT/STUN,
Murmur/HMAC, IV generation, P-224 DER, CBC handling and plaintext scoring.
An AST comparison found many identical function bodies. Extract shared wire
and crypto operations while keeping listener policy, identity and metrics
separate.

`internal/http/server.go:250` and `v2/internal/http/server.go:324` independently
write the same 0x91-byte client-ticket layout using offsets and unnamed flag
and suffix bytes. Server-ticket encoding and auth-envelope parsing duplicate
too, along with content/fallback handlers. Use named ticket records and common
codecs; retain v2's authentication and session-key policy in its own layer.

BAP also retains duplicate equip/transfer/select/change request parsers in
the two `generated.go` files, protobuf field/varint walkers in legacy
`replay.go:9551` and v2 `packets.go:1343`, and selected-account big-integer and
bit replacement helpers. Share confirmed field decoding rather than copying
research fallback policy. The research-only mode-4/mode-16 activity builders
at `v2/internal/bap/packets.go:889` still describe 116/128-byte layouts through
offset writes and fixed local keys; mode 16 duplicates legacy
`internal/bap/server.go:6229`. Named records would make their unknown fields
and injected identities explicit even though they are not large byte literals.

### 12. Character appearance has several independent format implementations

`v2/internal/db/import_appearance.go` manually writes the 234-bit appearance;
`appearance_view.go` separately reads it; `appearance.go` extracts it from
request bit 27; `helmet.go:25` directly edits byte 29; BAP
`equipment_projection.go:281` has another schema walk. A shared appearance
value/codec should own ordering, biases, padding and helmet bits. Asset/hash
lookup belongs outside the wire codec.

### 13. Progression updates repeat transaction mechanics across reward paths

`v2/internal/db/bounties.go`, `activity_awards.go` and `mission_quests.go`
separately initialize baselines, read counters, add amounts, check overflow
and persist. Share that transactional operation, retaining different reward
amounts and receipt/policy rules. No current arithmetic error was reproduced.

### 14. Transition and mission policy has smaller opportunities for drift

`v2/internal/bap/shore.go:180` and `mothyards.go:60` separately rewrite source
setup, global activity state, membership revisions and peer tokens. Shore's
sequence rebase at line 284 and `tower_shared_state.go:99` use different
boundary comparisons. Establish lifecycle intent before unifying policy.

Devils' Lair stops combat accounting at mission completion; Restoration,
Warmind and Dark Within continue until postgame. The Dark Within test
explicitly expects countdown companion kills. This can be intentional
strike/story policy, but should be explicit rather than divergent copies of
the same event handler.

Transport liveness is also mission-specific: `guardian_scene.go:90` describes
a two-second empty-status response added after the Z/AA 20-second disconnects,
while `mission_liveness.go:7` separately schedules one-second responses for
admitted story/strike streams, optionally carrying the mission clock. Recover
the client's watchdog requirement and share stream ownership/admission and
cadence handling; keep the mission clock payload separate. There is no claim
that either current cadence fails, but a generic transport requirement should
not need another mission-specific workaround each time it is encountered.

Lower-priority duplication: main/activity BAP option wiring in
`v2/internal/app/server.go`, UI bucket/vault definitions versus investment
metadata, and DB class/race/gender normalization versus investment parsing.
Account-history and account-offers baseline behavior differs intentionally;
similar-looking code alone is not a reason to merge it.

## Sandbox and legacy research paths

### 15. Sandbox quest placement preserves a captured seven-slot window

`v2/internal/debugapi/server.go:1757` uses captured selected slots or searches
only 278–284, then falls back to 278. The native quest bucket has 32 slots.
The add path at line 1348 interprets an occupied slot as replacement, so a new
quest can replace another while later slots remain free. Use native allocation
and require explicit replacement intent.

Also, `v2/internal/bap/quest_update.go:18` has three definitions named
`Nothing Left but the Fall intermediate`; `KnownQuestKindByName` returns the
first exact or substring match. Sandbox reads/writes at debug API lines 1666
and 1905 therefore silently resolve ambiguous names. Require a unique name or
ID/hash. Packet-plan metadata also retains stale claims of missing typed
builders after the earlier cleanup.

### 16. Legacy replay contains trial chronology and permissive matching

These are opt-in legacy facilities, not default v2 gameplay defects:

- `internal/bap/activity_authority_rewrite.go:9` exposes many narrowly named
  Mars/Deltas/Oasis variants and rewrites captured bit offsets at lines 498,
  790 and 1712.
- `internal/bap/replay.go:27` names capture frame orders 38034/38040/38042;
  lines 87–217 store numerous deferred/promoted branches, and line 1200 begins
  an ordered synthetic/fallback chain. Later paths match exact body sizes and
  captured spans, notably lines 6230–6490, 8451–8590 and 10420–11190.
- At `replay.go:2850`, a post-0x25 compatibility predicate accepts a captured
  kind-0x15 body longer than the live body without comparing its contents.
  An unrelated short request could therefore match this replay accommodation;
  no practical mismatch was reproduced. Decode the selector/request identity.
- `internal/bap/server.go:1120` selects dozens of response modes, line 2579
  lists hundreds of push modes, and lines 2959–3890 repeat bootstrap plans
  differing by small variants. These experiments belong in declarative
  fixtures/research adapters around a canonical encoder.
- `internal/bap/selected_refs.go:22` and `server.go:6184` have handwritten
  MSB-first writers despite the shared `internal/bitstream` implementation.
  `demo_vault.go:392` has another direct MSB field writer/reader. Its large
  item/account/selected bodies already use typed templates, so those bodies
  are not additional unconverted hex blobs.

The explicitly enabled Venus peer sequence at `v2/internal/stun/server.go:55`
also retains five short probe templates, fixed tokens and captured delays,
including 1469 ms. The Oasis/Venus authority overrides, local sensor probes,
Moon runtime-item overlay and projector bisection modes are gated experiments.
Preserve their evidence, but isolate them from general protocol policy.

## Validation and coverage

One-off disposable SQLite tests reproduced findings 2, 4 and 5. A temporary
BAP registry test reproduced finding 1. A direct JavaScript model call
reproduced finding 3. The Go reproduction tests passed by asserting the
observed defective behavior; they were removed from package directories and
are not permanent regression tests. No production edits or full-suite run
were needed for this review.

The one-off Go runs were `TestCleanReviewOnce` (capacity and successor key),
`TestCleanReviewHelmetOnce`, and `TestCleanReviewPrepIsolationOnce`. Existing
tests were inspected for evidence quality as well as for coverage. Many large
legacy response expectations exercise explicit mode selection but reproduce
the builder's trial choices; they are not independent confirmation that the
chosen wire semantics are correct.

The [per-file coverage ledger](2026-09-21-clean-server-api-review-coverage.csv)
records paths, line counts, review methods and SHA-256 hashes. The scope is
tracked files under `internal/`, `v2/` and `cmd/`, plus the two inventory UI
test tools. All 332 ordinary implementation files and 276 test files received
full semantic reads: 168,660 lines combined. Literal/constant and exact-function
AST scans supplemented the reads. The ledger includes 653 files and 316,957
lines in total, including data, generated catalogs and documents.

Generated catalogs and captured fixtures require a distinction between
structural validation and independent verification against native behavior.
The two generated Go catalogs received AST/literal inspection; all JSON files
received structural and duplicate-key validation, with selected fixtures and
policy files also read in full. These checks do not independently establish
the meaning of every generated record or captured byte. The old implementation
plan was only partially read, and opaque ticket/key artifacts received metadata
inspection. Those limits are explicit in the ledger. The review did not
re-derive the entire game's investment and sensor catalogs from the client or
audit every repository tooling script, capture archive and historical note.
