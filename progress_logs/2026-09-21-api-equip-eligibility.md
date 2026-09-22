# API equipment eligibility — 2026-09-21

Follow-up to review finding 3 and the shared-codec cleanup. Equipment projection
and `APIMutate` now share the individual eligibility checks in
`v2/internal/db/equip_eligibility.go`: resolved definition, current talent level
requirement, character class, ownership and inventory location. Both use the
same exotic-loadout evaluator.

`canEquip` describes a single equip on the item's current character. Vault and
postmaster items cannot be equipped directly. Projection simulates replacing
the current bucket; mutation validates the final transactional loadout. This
preserves multi-item exotic swaps regardless of request order and excludes
exotic class items from the existing exotic armor limit.

The mutable overlay always replaces imported `canEquip` and
`cannotEquipReason`. Database/decoding failures advertise unavailable eligibility
rather than retaining an imported success. The UI's replacement-item selection
uses the returned capability instead of recalculating class/level eligibility.
Authentication, request identity, duplicate-slot validation and transaction
rollback remain mutation responsibilities. Transfer eligibility/destination
capacity are separate from this equipment fix.

The reason flags follow Bungie's
[EquipFailureReason documentation](https://bungie-net.github.io/multi/schema_Destiny-EquipFailureReason.html),
using the D1 `ItemNotOnCharacter` meaning of bit 16 (the current documentation
notes its later rename).

Validation: focused database/API regressions and ten inventory model tests pass.
Tests cover stale imported eligibility, changed level requirements, wrong class,
vault/postmaster placement, unknown definitions, exotic conflicts, same-slot
replacement, valid atomic swaps and invalid-batch rollback. Full Go tests,
workflow-pinned staticcheck v0.8.1, gofmt and diff checks also pass. PostgreSQL
and browser validation remain unavailable for the local setup/download reasons
recorded in `2026-09-21-shared-codecs-and-structural-routing.md`. No emulator run,
commit, push or deployment was performed.
