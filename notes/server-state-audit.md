# Server state ownership audit — September 15, 2026

This audit covers the active server (`v2/cmd/d1-v2-server`), its DB, game runtime,
API/account service, SignOn/content and STUN paths. The obsolete v1 server has
been removed. September 26 replacement removed runtime capture loaders and
automatic outbound alias/projection adapters; current generators now construct
owned identities, inventory, progression and activity state before serialization.
See `notes/capture-replacement-plan.md` for static closure and the remaining
remote acceptance/deployment checks.

## Findings and state owners

| Surface | Previous problem | Current source / disposition |
| --- | --- | --- |
| Account preferences | Captured display/controller settings; no persistence of C02bd | Account-owned 80801716 settings, presence-aware updates and native resource acknowledgement; new accounts run initial setup |
| Login roster | Repeated/account snapshots could restore captured members; stale selection keys selected an unrelated character | Owned DB characters on every roster request and account membership update; unknown selection keys fail |
| Character inventory | Demo had two DB weapons but twenty client-visible items; destination fixtures reinstalled captured gear | Full 80801732 codec and current DB resource generation, including empty memberships and all owned instances |
| Demo preservation | Implicit possessions/progress came from transport fixtures on each launch | Explicit offline-exported seed, materialized once with a persisted version; earned/deleted/moved state survives reconnect |
| Imported loadout | Temporary creation equipment filled missing import slots | All temporary starter instances removed before import; unsupported/missing exports are reported rather than represented by invented possessions |
| Item rolls / XP | Ordinary grants lacked persisted talents; borrowed full rows could reset rolls | Package-defined initial talents persisted at grant; imported/earned talents override them; same-kind retries preserve state |
| Equipment materials | Only item-instance overrides were emitted; definition defaults/locked palettes were missing | Manifest palettes joined through active channel/color catalogs, with stored overrides and equipped shader |
| Weapon gameplay stats | Captured weapon tables survived equipment changes; omitting them produced a 12-round Khvostov | Raw active-package base stats for each equipped weapon, stored Attack and passive indices from active talent selections; no captured player totals |
| Active abilities | World build reused the capture’s ability pattern IDs | Equipped item talent selections, native random property choices and package ability records synthesize the five active slots; alternate subclass is inventory |
| Equipped state | Only weapon keys overlaid on old equipment; other slots and visuals survived | All 20 selected keys and full world visual records rebuilt from equipped DB items, class and dyes; empty slots cleared |
| Shared inventory | Vault/currency projection ran only for imported accounts | Scoped account vault and currency references synthesized for every account, including before character selection |
| Postmaster | Queries exposed another character's Postmaster items | Character ownership enforced; only the vault is shared |
| Equip / vault actions | Captured init bundles and direction inferred by toggling current location | Validated DB mutations and inventory deltas; explicit June 9 deposit/withdraw selectors; current talent level requirement enforced |
| Character appearance | Missing data inherited the fixture's face | Persisted native customization; no foreign-face fallback; API reverses native selectors to public hashes |
| Level / Light / XP display | P0/P4 caches restored captured level, Light and display metadata | DB character level/Light, package-ranked progression and stored Grimoire; cached stat ID 0 independently updated |
| Progression | Sparse 37-entry declaration followed by 127 encoded entries; full captured XP survived | Exact declared count, runtime definition index and stored values/baselines; complete initialization rewritten in place |
| Director / history | Three-bit probes treated the following presence bit as value data; fresh characters had no initial eligibility | One persisted 2048-entry native history array with two value bits; new characters initialize known-false flags plus isolated initial-restoration eligibility; legacy probes use raw >> 1 |
| Reward persistence | Missing counters required a captured pre-award baseline; roster level could lag XP | Initialize from persisted character baseline/zero; award/claim transaction updates XP, level and native history together |
| Intro gun | Fixed captured item key and publication to unrelated main streams | Stable account/character-specific identity, owned delivery, durable one-time receipt and DB-built equipment publication |
| Legacy quest/vendor/package actions | Exact-capture sequences fabricated unrelated items and quest advancement | Normal gameplay no longer applies those mutations; unimplemented actions produce no inventory/reward changes. General vendor/decryption/quest-turn-in policy remains unsupported |
| Intro participation / Ghost acknowledgment | C02be replies depended on request ordinal; Ghost decoder required a combined record prefix | Decoded live participation phases ignore repeated movie reports and catch up skipped transient stages; independently framed Ghost auxiliary records are supported |
| Generated clocks / SignOn | Summary/ProfileGate and SignOn returned May timestamps and an expired session deadline | Live clock; SignOn expiry/lifetime agree with the issued DB credential |
| Character switching | Generic acknowledgment without cache invalidation; old init counters remained | Native P0/P2/P4 invalidation using current owned keys, fenced completion, reset character init counters and public cache; ownership is retained |
| Legacy activity adapters | Registry-wide launch/peer latches mixed accounts | State and lookups keyed by immutable account identity; character/launch changes reset relevant latches |
| Service locators | Captured dates and Bungie VM names described another service | Live connection identity; explicit configured override remains available |
| Activity-state report | 12d reused a foreign report and security/peer blocks | Live report, configured endpoint and local no-peer mode; foreign security state is not replayed. This is not a new external-world DTLS implementation |
| Demonware auth prototype | Shared fixed session key and fixed user ID | Fresh key per response, matching client/server tickets; verified RPCN numeric identity when authentication is enabled. The synthetic ticket format remains a prototype |
| API imports | Provider JSON continued to win over local mutable values | Local equipment, identity, levels, Light, customization, dyes, item talents, XP, lock/location/objectives overlaid; old emblem artwork clears on change, unimplemented aggregate stats are omitted; provider-only historical metadata retained |

## Implementation map

- Native item codec and complete owned inventory:
  `v2/internal/bap/item_state.go`, `stored_inventory.go`; explicit seed/migration
  in `v2/internal/investment/demo_inventory.json` and `v2/internal/db/demo_inventory.go`.
- Appearance, equipment, dyes and world build:
  `v2/internal/bap/appearance.go`, `equipment_projection.go`, `equipment_dyes.go`,
  `stored_metadata.go`; package talent interpretation in `v2/internal/investment/talents.go`.
- Quest/XP/history and rewards:
  `v2/internal/bap/resource_state.go`, `quest_persistence.go`,
  `v2/internal/db/progression_baseline.go`, `character_history.go`, `mission_item.go`.
- Account settings and character switching:
  `v2/internal/bap/settings.go`, `character_change.go`,
  `v2/internal/db/preferences.go`, `helmet.go`.
- Admission and session ownership:
  `v2/internal/bap/activity_participation.go`, `guardian.go`, `guardian_scene.go`,
  `account_projection.go`, `server.go` and `resource.go`.
- Clocks and authentication prototype:
  `v2/internal/bap/generated_clock.go`, `v2/internal/signon/signon.go`,
  `v2/internal/http/server.go`.
- Public API state: `v2/internal/destinyapi/projection.go`, `item_state.go`;
  import reference rebuilding in `v2/internal/db/import_references.go`.
- Removed unsafe gameplay mutations: `v2/internal/bap/server.go`, `bounties.go`,
  `quest_progression.go`, `rahool_decryption.go`; bounded unsupported responses
  are covered by the server integration tests.

## Optional state without an implementation

Unknown optional fields are omitted rather than attributed to the current player:

- Selected 80801714 fields 4, 9, 10, 12–16: acquisition notifications,
  timestamps, build/support records and ancillary arrays. Field 6 remains the
  activity-preparation adapter's responsibility; fields 8/11/17 are synthesized.
  Field7 is activity participation: full snapshots initialize its transform
  without a previous network session; live admission deltas belong to the adapter.
- World 808017fd build fields5/7/8/10/11: unimplemented aggregate modifiers
  and secondary selectors are omitted. Active abilities(4), owned equipment(6),
  stored-talent passive perk indices(9), Light(12), and equipped weapon base
  stat tables(13/14/15) are synthesized. Weapon values come from active package
  definitions, with Attack from the stored item; they are raw gameplay inputs,
  not the API's interpolated display bars. Additional talent-stat arithmetic
  and full character attribute aggregation remain unimplemented. The early
  empty/absent-vector trials were confounded by the admission decoder; the later
  live12-round Khvostov identifies a concrete regression from omitting weapon stats.
- Runtime item metadata and material-variant fields have initialized defaults;
  their full acquisition/notification semantics are not implemented. Public API
  lock/tracking flags have stored owners; this is not a claim of a complete
  native representation for every item flag.
- Account 808018c7 fields 4/7–25: optional timestamps, notifications and
  ancillary account data. Identity, roster, capacity/selection, persisted preferences (5) and shared
  inventory remain. This does not implement all features represented by those fields.

Omission is an initialization decision, not an assertion that the retail values
are zero. Existing raw captures remain the evidence for future implementations.
The API does not yet track live activity presence or accumulated local playtime;
its zero/unknown defaults and imported historical playtime/completion metadata
are not a reconstructed live activity ledger.

New gameplay features requiring these fields must introduce a state owner and
serializer, not restore a captured player snapshot.

## What remains capture-backed

BAP transport choreography, opaque preface/application-challenge material,
legacy destination admission adapters and named objective/encounter serializers
remain. Their live account keys, service tokens, peers, authority revisions,
sensor epochs and owned investment records are projected from the corresponding
session/instance/DB owners. The shared Tower/matchmaker and story runtime already
have live instance state. The Dark Within's deterministic two-item reward policy
is an explicitly documented demo policy persisted in receipts, not retail RNG.

Static content manifests, package catalogs, protocol schemas, definition hashes,
resource tokens and sensor identities are immutable definitions, not player
snapshots. Explicit sandbox/RE injection and the opt-in fake world UDP profiles
remain research tools. This audit does not claim every opaque wire field has
been reverse engineered or that every destination/quest is implemented.

## Verification and numeric inventory

See `progress_logs/2026-09-15-server-state-audit.md` for run history and limitations.
The full SQLite suite and staticcheck pass on the final build. The full
PostgreSQL suite passes with the owned weapon/talent projection; the subsequent
API snapshot-clearing changes pass focused tests and the final SQLite suite.
The BAP/DB race suite also passed before the final bounded Ghost decoder and
weapon-stat additions. These timings distinguish what each run exercised.

Live headless trials created an Awoken/female Warlock, persisted its appearance,
started the intro, crossed the Breach, acknowledged Ghost, and granted an owned
Khvostov. The route needed an extra four-second forward input at the boundary on
the slower a3950x host. Cold reconnect retained the gun with25 rounds; controller
fire reduced it to24. Native character switching then selected the separate
Titan, whose fresh owned bounty redeemed through the UI. A further full restart
showed0/16 bounties and identical claim receipt/reward counters, with no
cross-character inventory changes. Earlier trials verified account settings,
stored5/17/321 display values. The final candidate40 also loaded the Tower and
completed a native vault deposit/withdraw round trip, with the owned item and
all previously verified reward/receipt state unchanged afterward.
Small screenshots and sanitized evidence are in
[captures/rpcs3/analysis/20260915-state-audit](../captures/rpcs3/analysis/20260915-state-audit/README.md).

`go run ./v2/cmd/d1-literal-audit -output <file.csv>` enumerates every numeric
literal in non-test Go files beneath cmd/, internal/ and v2/, with file, line,
scope and a conservative classification. Zero/one and generated catalogs are
included, not silently excluded. It does not mislabel unknown offsets as enums.
Definition JSON and the two mission scripts contain definition/sensor constants;
they are not executable Go literals and are discussed separately in the catalog.

The checked-in inventory is [server-numeric-literals.csv](generated/server-numeric-literals.csv).
It contains18,479 occurrences, including historical replay tools and active code.
Classification is
syntactic, not a claim that every remaining literal has known semantics:

| Remaining class | Disposition |
| --- | --- |
| Identity class/race/gender, membership, API item categories/states, known protocol operations | Named constants/enums; standard HTTP statuses use `net/http` names |
| Definition hashes, item kinds, talent/perk indices, sensor identities | Catalog records retain their definition identity and provenance; supported hand-written bounty policy has named kinds/reward hashes |
| Replay fixture frame/context selectors and RE profiles | Evidence coordinates, not business enums; retained in the explicit adapters/tools |
| Bit widths, signed biases, byte offsets, array capacities and masks | Protocol layout arithmetic; unknown positions retain numeric offsets rather than invented semantic names |
| Limits, timing intervals and zero/one values | Local algorithm/configuration defaults; each occurrence remains in the CSV for follow-up |
| JSON catalogs and mission JavaScript | Generated immutable definitions and named mission sensor/effect rules, separate from mutable instance state; not Go AST literals |

The largest literal concentrations are the historical replay server, fixture
catalogs, protocol bitstream readers/writers and experimental bdDTLS code.
This inventory is intentionally broader than the set of unsafe replayed state.
