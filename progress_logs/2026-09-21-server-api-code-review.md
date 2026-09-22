# Server and API structural review — 2026-09-21

Reviewed working tree based on `a6688bb`. No implementation changes made.
Existing unrelated working-tree changes were preserved.

Scope: repository-wide static inventory of `cmd/`, `internal/`, `v2/cmd/`,
and `v2/internal/`, followed by manual review of candidate implementations,
callers, mission JavaScript, and API inventory adapters. The Go inventory
contains 301 non-test files and 94,283 lines, including generated catalogs.
This is a broad structural review with targeted manual tracing, not a claim
that every line or every runtime path has been verified. No emulator run or
test suite was performed. Findings distinguish directly visible behavior from
protocol hypotheses that require further RE and live validation.

Priorities below are remediation priorities: P1 is an observable code-path
inconsistency or progression risk; P2 is substantial architectural/protocol
debt; P3 is a smaller consolidation opportunity. They do not imply that every
research-only helper is reachable through the ordinary public API.

## Findings

### 1. P1 — A particular quest transition bypasses the general identity projection

References: `v2/internal/bap/quest_update.go:116`, `:195`, `:243`;
`v2/internal/bap/quest_update_captured.go:21`.

`BuildQuestUpdateBundle` tries the captured `0x98b9 -> 0x98ba` implementation
before the general implementation. The special branch recognizes one captured
slot/count/metadata combination, decodes the old complete bundle, and updates
the sequence and item keys. It never reads `input.ParentKeyHex`, and its
eligibility predicate does not constrain that field. The general path parses
and uses it. Thus otherwise supported input with a different parent key gets
different identity behavior solely because this particular quest shape matches.
The captured selected-character child key is also retained.

This is a concrete example of a one-case implementation diverging from the
common contract. Compose this transition through the same parent/reference/item
builders as other transitions. Preserve any genuinely unknown transition fields
as explicit bounded fields, with the original capture as a test fixture.
Verify non-default account identity and reference layout, not just the recorded
slot 278/count 101 case. This finding concerns the builder and its push/debug
consumers; it is not a claim that normal mission rewards all use this branch.

### 2. P1 — Warmind pipe encounters omit lifecycle handling used by its defense waves

References: `v2/internal/game/scripts/warmind.js:11`, `:40`, `:107`, `:136`,
`:156`; `v2/internal/game/scripts/restoration.js:56`, `:86`, `:108`.

Warmind's death handler marks interruption only when the current phase is in
`defenseWaves`. Pipe encounters run during `infiltrate_skywatch`, so they do not
get this protection. The pipe-room handler remembers state 4 and opens the door
on a later state 2; the second room remembers state 3/4 and starts reinforcements
when both squads report 2. Neither checks player interruption. Elsewhere these
scripts explicitly document that death cleanup can report squads as clear and
must not count as victory.

The code therefore permits the known cleanup pattern to advance pipe-room
progress. A live pipe-room death reproduction remains necessary to confirm the
client emits that pattern there. Centralize squad lifetime, sequence, presence,
clear, interruption, and respawn bookkeeping. Keep mission-specific choices
about acceptable presence states and required squads in the mission policy.

### 3. P2 — API eligibility fields do not share the mutation eligibility policy

References: `v2/internal/destinyapi/projection.go:136`, `:184`;
`v2/internal/destinyapi/item_state.go:23`; `v2/internal/db/api.go:74`;
`v2/internal/accountservice/web/inventory-model.mjs:20`;
`v2/internal/accountservice/web/inventory-api.mjs:29`, `:43`.

Fresh item projections set `canEquip` from the static definition and
`cannotEquipReason`/`transferStatus` to zero. Imported item projections can
retain provider-time eligibility values: the mutable overlay does not replace
these fields. The transaction checks current level, class, location, and exotic
equipment limits. The browser then adds its own partial eligibility checks and
replacement-item search.

A low-level character's item can consequently advertise `canEquip=true` while
the actual operation rejects it. Imported eligibility can become stale after
local changes. Extract a shared eligibility evaluator with explicit character
and inventory context; use it for projection and re-evaluate it inside the
transaction. Browser operation sequencing can stay separate, but should consume
current capability/reason data instead of rebuilding the policy.

### 4. P2 — Director routing compares serialized bytes despite an existing parser

References: `v2/internal/bap/server.go:5497`, `:5537`, `:5951`;
`v2/internal/bap/matchmaking.go:135`; `v2/internal/bap/warmind.go:4`;
`v2/internal/bap/restoration.go:16`; `v2/internal/bap/strike.go:37`.

Director routing identifies activities using `bytes.Equal` against handwritten
protobuf-like selection byte arrays. Matchmaking already decodes the same
selection into activity hash and kind with `directorActivityHash`. A selection
with the same fields in a different order can parse successfully in matchmaking
but miss the routing equality checks; a semantically recognized strike can be
rejected by the raw comparison at line 5497.

Use one typed selection parser and named activity definitions for both routing
and matchmaking. Preserve original bytes only where exact transcript comparison
is deliberately required. Decide explicitly how duplicate/unknown fields are
handled rather than treating serialization order as activity identity.

### 5. P2 — The selected-account matcher is a catalog of observed byte patterns

References: `v2/internal/bap/fixtures.go:1207`, `:1386`, `:1420`, `:1459`,
`:1668`; `internal/bap/replay.go` contains the older parallel replay machinery.

Names such as `selectedAccountKind06C0A00161124AWorldStateSiblingBody` encode
packet bytes rather than message meaning. The matcher enumerates three nearly
identical 57-byte bodies and a 182-byte body. Other matchers accept specific
body lengths/trailers; the large-kind-06 matcher accepts 900–960-byte bodies by
their first 128 bytes. These are hard-coded observations of coalescing and
field values, not a structural definition of equivalent requests.

This risks both rejecting valid changed records and treating distinct suffixes
as equivalent. Decode the record chain and compare the fields that actually
determine the response. Existing schema scanning and story/sensor readers are
the starting point. Unknown records should remain explicit unsupported/opaque
records; do not widen prefix matches to make another trial pass.

### 6. P2 — Guardian has a separate decoder for individual trial combinations

References: `v2/internal/bap/guardian_scene.go:93`, `:100`;
`v2/internal/bap/story_decode.go:33`, `:45`.

`decodeGuardianCombinedGhostState` explicitly names AB921, AA883, audit30, and
audit35. It recognizes four hard-coded auxiliary bit prefixes, skips their
sequence words, accepts at most two auxiliary records, then resumes the common
decoder. Matching at a record boundary is safer than arbitrary scanning, but
the accepted language still consists of these recorded combinations. The common
decoder now has schema-driven family 1 and 2 support.

Determine which optional fields still prevent the common decoder from accepting
these inputs. Add those shapes to the shared schema/record parser, retaining
the trial packets as regression fixtures. If the helper is now redundant,
remove it after proving the shared parser accepts the existing examples.

### 7. P2 — Venus peer preparation retains timing and packet-shape substitutes

References: `v2/internal/bap/server.go:4265`, `:4280`, `:4303`, `:4415`.

The fallback is triggered by a heartbeat body of exactly 1,311 bytes; a native
authority is identified by a literal 13-byte body and trailer. The implementation
waits up to two seconds for another TCP handler, and later publishes a prepared
world-state response after 1,200 ms using the stored request if the actual request
has not claimed it. Its comment explains that a previous 445 ms delay was too
short because a local run placed world authority 1.08 seconds ahead.

The code has useful race controls, but these timings still substitute for a
fully understood dependency/handshake model. Put peer preparation in an explicit
shared state machine keyed by account, activity, connection role, and generation.
Timeout should express a defined retry/failure policy; it should not silently
stand in for receipt of a prerequisite message. Preserve experimental fallback
behavior separately until the native protocol ordering is established.

### 8. P2 — Kilobyte capture payloads are embedded directly in implementation files

Representative literal locations and decoded literal sizes:

| File and line | Embedded literal |
| --- | ---: |
| `v2/internal/bap/tower_vendor.go:31` | 1,701 bytes |
| `v2/internal/bap/tower_vendor.go:69` | 645 bytes |
| `v2/internal/bap/tower_vendor.go:88` | 172 bytes |
| `v2/internal/bap/quest_progression.go:61` | 1,869 bytes |
| `v2/internal/bap/rahool_decryption.go:21` | 903-byte prefix plus 938 repeated words |
| `v2/internal/bap/quest_update_captured.go:28` | 863-byte prefix plus 933 repeated words |
| `v2/internal/bap/container_claim.go:20` | 530 bytes |
| `v2/internal/bap/item_received.go:29` | 518 bytes |

These are real capture provenance, but that does not make them structured
implementations. `strings.Repeat` compresses the literal without explaining the
underlying array. Several builders only decode the outer resource list and
patch a few identifiers/sequence fields, retaining captured inner state.

Move original bytes to small provenance-bearing fixture assets and implement
the understood inner layouts with shared structures/codecs. Moving bytes to a
file alone is not completion of this work. Preserve unknown subrecords with
explicit extent/schema information. Distinguish normal generated updates from
named research replay adapters; the ordinary API inventory push already provides
a better model than introducing another acquisition-specific bundle.

### 9. P2 — World UDP/STUN mixes transport with a particular Venus transcript

References: `v2/internal/stun/server.go:61`, `:69`, `:82`, `:89`, `:90`;
`internal/stun/server.go:56`.

The STUN package also owns Venus probe payloads, exact probe delays
(202/1400/267/267/267 ms), a 33 ms initial-data gap, and 196/242-byte bdConnection
state templates. Its comment explicitly sources the state from one local May 30
run. The package additionally contains a large candidate-key/IV exploration
implementation.

Separate STUN, Demonware/bdDTLS transport, bdConnection state encoding, and
research peer-transcript playback. Dynamic endpoint substitution is insufficient
to establish that the rest of a captured state packet is portable. The explicit
probe profiles reduce exposure but do not resolve the modeling/placement issue.

### 10. P2 — Legacy and v2 maintain independent copies of common protocol code

Byte-identical files at review time:

- `internal/demonware/{bytebuffer,crypto,record,session}.go` and their
  `v2/internal/demonware/` counterparts.
- `internal/wire/wire.go` and `v2/internal/wire/wire.go`.
- `internal/bap/schema_bits.go` and `v2/internal/bap/schema_bits.go`.

Additional identical function bodies occur in SignOn response construction,
manifest parsing, BAP crypto/resource framing, and substantial bdDTLS code.
Examples: `internal/bap/resource.go:36` / `v2/internal/bap/resource.go:171`,
`internal/manifest/manifest.go:34` / `v2/internal/manifest/manifest.go:34`,
`internal/stun/server.go:731` / `v2/internal/stun/server.go:1177`.

Extract shared codecs and cryptographic/framing primitives under a common
internal package, leaving legacy replay policy and v2 runtime policy separate.
A decoder correction should not require independent patches in two trees.
Sharing whole server implementations would be too broad; share their stable
protocol components first.

### 11. P2 — Combat XP policy is reconstructed independently inside BAP adapters

References: `v2/internal/bap/guardian_combat.go:5`;
`v2/internal/bap/mission_stats.go:265`;
`v2/internal/bap/cosmodrome_combat_xp.go:6`;
`v2/internal/bap/mission_xp.go:12`;
`v2/internal/game/builtin_definitions.go:20`;
`v2/internal/game/warmind_definition.go:13`;
`v2/internal/game/restoration_definition.go:10`.

Three classifiers turn incident-tag sets into XP with similar loops and
different hard-coded tables. Tag 658 yields 10 in Guardian and 20 in later
Cosmodrome stories; Warmind requires a tag combination for 55. Their comments
justify these policies by matching particular capture totals. Separate copies
of mission XP bounds live in BAP and game command definitions.

Preserve these discrepancies as evidence rather than flattening them into a
universal enemy-XP table. Decode incident properties in BAP, resolve reward
policy in investment/game using activity/difficulty/enemy context, and derive
validation bounds from the same policy. More RE is needed to explain whether
the differing rewards reflect enemy rank, level, activity modifiers, or another
field. Matching one aggregate total is not sufficient to choose that meaning.

### 12. P2 — Empirical door behavior is mixed with schema encoding and command projection

References: `v2/internal/bap/devils_lair_blast_door.go:7`, `:31`;
`v2/internal/bap/devils_lair_hangar_door.go:7`;
`v2/internal/bap/devils_lair_projection.go:252`.

Blast door opening uses a Warmind comparison to choose argument triplet
`[2,0,1]`; its comment says it is an empirical candidate with live verification
pending. Hangar opening borrows another Warmind state despite no complete retail
Lair timing proof. The projection attaches Blast opening to Walker completion.

These helpers already use `ObjectArgumentFields`, which is better than opaque
bytes. The unresolved issue is that argument interpretation, reusable object
operation encoding, and mission timing policy are still bundled together.
Recover the door operation/counter semantics and express the chosen mission
predicate in game policy. Keep an explicitly labeled experimental policy until
then; successful opening alone does not establish a reusable retail script.

### 13. P2 — Common lifecycle mechanisms are copied across missions

References: `v2/internal/bap/guardian_scene.go:154`;
`v2/internal/bap/mission_liveness.go:7`;
`v2/internal/bap/restoration_scan.go:15`;
`v2/internal/bap/warmind_scan.go:28`;
`v2/internal/game/scripts/{guardian,dark_within,restoration,warmind,devils_lair}.js`.

Guardian has its own sensed-traffic keepalive policy, introduced after Z/AA
timeouts, with a two-second cadence. The shared activity path has a separate
one-second policy and admission gates. Restoration and Warmind each implement
timer replacement, callback freshness, activity retirement, socket checks,
deadline rechecks, game dispatch, and outbox drain. All five scripts separately
maintain common kill/precision/death counters.

Consolidate transport liveness around actual successful sends, with explicit
admission requirements. Introduce a reusable persisted-deadline scheduler and
combat-stat reducer. Keep mission deadlines, required socket roles, and
mission-specific consequences as inputs. Do not simply choose one mission's
timer or cadence as universal without checking protocol requirements.

### 14. P2 — Guardian cinematic sequencing remains session-local BAP policy

References: `v2/internal/bap/guardian_scene.go:8`, `:21`, `:29`, `:59`;
`v2/internal/bap/guardian_combat.go:62`.

The light/weapon sequence consists of recorded relative times and named capture
effects, with state held in `Session` and advancement driven by incoming network
traffic. Dock reinforcement is another 4.3-second cue. Later mission scans use
persisted game state and deadline events instead. Both represent owned scripted
sequences, but with different lifetime/restart/delivery implementations.

Move Guardian sequence state and cue policy into the game runtime; use BAP for
acknowledgment decoding and effect serialization. Retain real acknowledgment
gates and pickup incidents. Cinematic delays can be legitimate content policy;
the concern is session-local ownership and unexplained capture timing, not the
mere existence of a timer.

### 15. P2 — Research bisections live inside the normal character projector

References: `v2/internal/bap/projector.go:1281`, `:1432`, `:1707`, `:1844`,
`:1964`, `:2428`; `internal/bap/activity_authority_rewrite.go:226`.

The projector contains Reef and World's Grave bisection modes, byte ranges such
as `3829To382D`, exact three-bit-entry experiments, captured reference-slot
families, and runtime-kind add-back lists. These are experiment coordinates,
not the semantics of Director eligibility or character progression.

Preserve the historical experiments and fixtures, but move their execution to
an explicit research projection component. Production projection should consume
stored progression, inventory and decoded schema fields. Rename only when the
meaning is established; replacing a byte-range name with a speculative semantic
name would hide the problem.

### 16. P3 — Generic schema encoding still requires mission-specific bit surgery

References: `v2/internal/bap/sensor_initialization.go:79`;
`v2/internal/bap/devils_lair_sepiks_initialization.go:127`, `:219`;
`v2/internal/bap/devils_lair_hangar_door.go:27`;
`v2/internal/bap/devils_lair_sepiks_reinforcements.go:61`.

`encodeSensorInitial` always emits a reset prefix. Several runtime-effect
builders call it and then clear `data[0] &^= 0x80`. Separately, the general
schema-8080065c holder encoder is named and placed under Sepiks although its
validation is schema-based and its wire evidence comes from Guardian.

Expose reset versus delta explicitly in the shared sensor record encoder, and
move bounded holder/filter codecs alongside other schema codecs. Mission code
should supply target, generation and arguments, not edit a serialized prefix.
Unknown scalar fields may retain numbered names.

### 17. P3 — API item resolution and progression views repeat policy with drift

References: `v2/internal/destinyapi/projection.go:90`, `:144`, `:116`, `:336`;
`v2/internal/destinyapi/definitions.go:19`; `v2/internal/db/api.go:58`.

The equipment view replaces a public hash whenever the raw kind resolves.
Inventory, definitions, and mutations use raw-kind fallback only when public
hash is zero. Inconsistent imported/stored identifiers can therefore be exposed
differently by two endpoints. This is a conditional inconsistency, not evidence
that current imports necessarily produce such a row.

Character percentage-to-next-level is also recomputed twice using untyped maps
and JSON marshal/unmarshal conversions. Extract one item-definition resolver
with an explicit conflict policy and one typed progression view. Keep transport
formatting in the API layer.

### 18. P3 — Research inventory mutations duplicate the normal persistence mechanics

References: `v2/internal/db/store.go:1231`, `:1267`;
`v2/internal/db/api.go:24`;
`v2/internal/debugapi/server.go:3204`, `:3224`.

Research `EquipItem`/`MoveItem` and normal `APIMutate` independently perform
equipment/container updates. The research paths intentionally accept broader
inputs, which is legitimate, but they also differ in secondary maintenance:
research equip does not recompute cached Light as normal equip does, and it can
reassign character/bucket without rebuilding references.

Separate permissive research authorization from shared transaction mechanics.
Both should preserve explicitly chosen storage invariants, or the research API
should clearly name an operation that intentionally breaks them. These helpers
are called by debug/sandbox code, not by normal native equip/vault handlers.

## Additional concrete consolidation candidates

- `v2/internal/bap/mission_stats.go:212` manually constructs the same single
  sensor envelope supplied by `mission_completion.go:409`.
- `v2/internal/bap/application_challenge.go:42` and `frame.go:90` independently
  implement the CBC/HMAC record envelope. Share the envelope primitive while
  preserving their different plaintext/padding and IV policies.
- `v2/internal/bap/mission_rewards.go:29` assumes every supported nested item
  is exactly 155 bytes/1,238 meaningful bits. A typed item encoder should return
  its meaningful bit extent; reward nesting should not infer it from one gear
  snapshot shape. This is a support limitation, not proof current rewards fail.
- `v2/cmd/d1-literal-audit/main.go` only inventories integer/float literals.
  It misses the large hex strings and repeated-word payloads above and labels
  all `_captured.go` literals as capture fixtures. Extend review tooling to
  inventory string/byte payloads and their actual uses; a naming classification
  must not exempt them from review.

## Things that should not be mechanically “cleaned up”

- Native equip/vault operations already call `db.APIMutate` from
  `v2/internal/bap/inventory_actions.go:26`; the public API calls it from
  `v2/internal/destinyapi/server.go`. That sharing should be retained.
- Package catalogs, named hashes, cryptographic constants, bounded schema
  widths, and unknown fields in typed structures are not intrinsically debt.
- Sepiks zero additional boss demand is supported by a fixed actor plus the
  analogous Walker pattern, in addition to the trial that produced two bosses
  (`devils_lair_sepiks_initialization.go:198`). The trial reference alone is not
  sufficient reason to call this an arbitrary workaround. Its ownership/count
  model belongs in common encounter support as that model becomes understood.
- Capture assets are useful independent evidence. Do not delete them or move
  arbitrary captured state into production constructors merely to remove a
  literal from source.

## Suggested remediation order

1. Fix the quest builder identity contract and verify pipe-room death semantics.
2. Unify API eligibility/definition resolution and decoded Director routing.
3. Consolidate stable codecs, sensor envelopes, liveness and deadline machinery.
4. Replace exact-byte compatibility branches through schema-driven decoding,
   using all existing capture variants as independent fixtures.
5. Isolate research projectors/transcripts and progressively replace their
   captured inner state with typed, evidence-supported models.

Runtime verification should use different account identities, reordered or
coalesced messages, death/respawn, delayed handshakes, and repeated activity
entry. Repeating only the original successful playthrough would not exercise
the assumptions identified here.
