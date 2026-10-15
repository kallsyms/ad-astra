# October14 quest transaction implementation and validation

This DB lane implements normal owned quest acquisition, zero-reward automatic
step replacement, exact vendor turn-ins, purchases and factual objective credit.
Investment owns source-qualified catalog entries and BAP owns the native
producer/publication boundaries. No commit, push or emulator launch was made
by this lane.

## Transaction contracts

Account locks precede character locks. PostgreSQL takes an account row write
lock so serializable retries use a fresh snapshot. Every operation validates
account/character ownership, exact step definitions and policy versions, and
retains once receipts. Imported authoritatively completed parents cannot earn
new rewards. Current-state reconciliation handles only supported automatic
steps and conditions; explicit NPC steps and mission-context XP remain separate.

Actual source events freeze their original owned set, including EMPTY decisions,
in the source transaction. Late acquisition cannot recast an old bounty,
activity result, combat incident, vendor visit or purchase. Native cinematic
results prepare the immutable producer/payload/owned decision before transport
and commit only after the real whole write. Exact retry reads the retained
receipt and BAP publishes current inventory/history/scalars, including retired
runtime keys, rather than resurrecting an old reward.

Known native scalar baselines receive exact source stage assignments. Existing
or imported nil baselines remain unknown: a valid quest transition commits but
its scalar overlay is deferred. Newly created server characters use the
source-qualified zero baseline. Scoped flags use the recovered active identity
map; unresolved predicates stay unknown through AND/OR/NOT. Unmapped legacy
completion flags remain evidence and never invent a write.

## Frozen NPC/Dread build

The normal interim binary is SHA256
`51fc83bd05baa05c9135860005b7966ba85340a90100bba15f3dff85fe360719`, built
from manifest `16ed930aa586ab345467599a5a480a7febd248f15f7243692272af1973f2daf4`
(1842 source/fixture files). It contains 67 executable acquisitions and excludes
the later physical-loot/talent delta. It remains immutable while native owners
validate NPC and Dread workflows.

Staticcheck0.8.1 across ./... passed with the qualified Go1.26.3 toolchain.
Current affected-package focus4 and final Dread focus5 passed. Earlier complete
DB SQLite and PostgreSQL runs passed before the last catalog/migration delta;
those earlier runs are not exact final-manifest full-suite evidence. Initial
failures and controls remain in the capped check directory on a3950x.

## Separate physical-loot and talent follow-up

A qualified Venus Vandal kill allocates a source-shaped physical Shiplink slot
bound to its actual native nonce, admitted lifetime and original owned quest
key/definition/version. It never credits the pickup objective. Actual0259
pickup consumes that allocation once, adds4 up to100 on the original still
active step, and grants no persistent Shiplink inventory row. Mutable objective
revision changes do not invalidate other pending drops. Replacement or
abandon/reacquisition prevents old-drop credit. Capacity64 and exhausted signed
allocation IDs retain a no-drop source decision without rolling back combat.
Consumed slots remain explicit cleared publications; IDs never wrap or reuse.
Deterministic drops, canonical variant and quantity are documented preservation
policies, not recovered retail RNG.

Six deterministic free Super-node purchases require the matching owned subclass
class/grid/progression and actual itemXP0>=10000. They apply all declared ability
bindings in source order, including Sunsinger slot0 augment bindings, and
preserve XP, rolls and other nodes. Actual native request identity retains
success or insufficient-XP refusal. Path availability uses the earned source
XP prerequisite before purchase; it does not acquire a node or fabricate kills.
Its first-offer threshold remains an explicit preservation reconstruction.

Positive authorized base XP is mirrored1:1 into all three counters of the exact
currently equipped subclass in the original activity/bounty/contextual quest
award transaction. The receipt fixes that item and delta across retries and
later equipment changes. Repeated canonical level-slot entries aggregate once;
duplicate display progressions do not multiply item XP. Overflow rolls back
both character and subclass effects. Normal alternate-subclass equip now
canonicalizes the internal class_ability alias into one subclass equipment slot,
demoting old equipped aliases without changing inventory identity or XP.

Source contracts:

- `captures/ps3/analysis/20261014-story-quest-progression-base-dark-howl/talent-node-upgrade-contract.json`
- `captures/ps3/analysis/20261014-story-quest-progression-base-dark-howl/earned-subclass-xp-contract.json`
- `captures/ps3/analysis/20261014-scattered-pack-loot-producer/source-contract.json`

Focused DB talent/XP/loot checks passed, including all six nodes, native source
identity boundaries, A-to-B equip with stable old-award target and fresh new-award
target, concurrent requests, original-key/no-late-credit, capacity and restart.
The BAP follow-up focus passed the real hardware pickup/create/clear fixtures,
native upgrade transport retry, current item XP and sparse loot publication.
Full follow-up DB SQLite passed (16.354s); PostgreSQL and coherent final source
checks are in progress. These are implementation/fixture checks, not native
acceptance for the follow-up workflows.

## Owned build-cache headroom preservation

With all Go jobs idle and explicit user authorization, the existing verified
old-cache workflow archived72 recognized Go cache files older than48h to NAS
before unlinking them. It verified each payload SHA/size/metadata and the restore
descriptor, preserved all84565 nonselected files, and freed8620896256 bytes.
No source, toolchain, module cache, DB, active build or runtime data was removed.
The durable receipt is
`captures/ps3/analysis/20261014-go-cache-old48-quest-headroom/receipt.json`
(SHA256 `04eca5da1b05a05bfe2eb2aaf8862ddf57ef917b642dd038a0901a7e382881f2`).
NAS archive and restore paths/hashes are retained there; this was one bounded
cleanup, not a recurring deletion policy.

## Final follow-up check addendum

Full DB PostgreSQL passed (191.300s) after full SQLite. The affected suite
passed DB/investment/game/destinyapi/debugapi; BAP had one stale Dreadnaught
assertion expecting the old completed38916 item to remain active. The approved
test-only migration asserts its completed once receipt, retired old item and
zero38917 successor using the existing mission helper. Its focused recheck
passed. The two independently reproduced baseline groups remain explicitly
excluded: InstalledStrikesStartFromGeneratedAdmission and
RegisteredStoryInitialLifetimeUsesDeclaredScene. No broad rerun is claimed.

The added durable-copy regression passed SQLite and PostgreSQL-to-SQLite: it
preserves native talent once decisions, pending/consumed world allocations and
pickup receipts, allows pending original pickups, and prevents duplicate kills
or consumed pickups from reapplying. The actual0259 success completion fixtures
5348/5356 also passed with the required full zero nonce. A subsequent source
review identified the generic rejection reply as too short; the source worker
owns the narrow typed denial fix before final binary freeze.

The owned temporary PostgreSQL17 container was stopped and removed after its
checks. Its exact ID/owner label was rechecked first; no peer container or
runtime was touched. Original capped check receipts and stdout/stderr, including
initial failed attempts, are retained as deterministic compressed JSON under
`captures/ps3/analysis/20261014-quest-progression-db-checks/`.

The final shared denial delta passed its approved combined native-request focus,
then staticcheck0.8.1 across ./... and one normal Go1.26.3 server build. All1501
Go files in the frozen source were formatted. Binary SHA256
`08a56899859ee3a018af6af4caaa7f980bc0a1ec54c35dddd01bdc44d50095f3`
(154790771bytes) uses full snapshot manifest
`7365256f3f83b2426ddfb53d2a3562e1bf209f538f5ffda73fa6a9de04d704aa`.
The full snapshot manifest includes existing capture corpus as well as source.
The normal build has no development flags. Original52 capped check receipts,
source manifests, formatting/toolchain report and build release are durable in
`captures/ps3/analysis/20261014-quest-progression-db-checks/`.
The two known baseline exclusions and focused-only stale-test repair remain
explicit in the build release. Source/build checks do not claim native
acceptance. Root subsequently assigned separate stopped epyc2 peer111 to this
lane for native earned-XP/talent validation; accepted213 and live110 stay
protected.

### Post-build semantic bounty XP correction

Native workflow7 preparation exposed that a bounty's source reward declares
Experience in display progression slot3, while the new subclass mirror selected
canonical character-level slot5. Fresh bounty Experience now credits both
existing CharacterXPProgressions and mirrors its semantic amount once to the
current owned equipped subclass. Reputation remains in its declared slot17.
Existing receipt retries retain their original chosen item and award. A bounded
review confirmed activity rewards already use their paired display/canonical
entries without doubling the subclass mirror; contextual quest XP already uses
one source-owned award.

The actual ClaimBounty behavior regression exercises the installed Invincible
2500Experience reward, a real equipped subclass row, the9999→12499 threshold,
both character XP slots and level boundary, zero-counter Path acquisition, and
retry after equipping another subclass. The native claim publisher test checks
the resulting current subclass XP rather than assuming the demo seed's displayed
container is an authoritative equipment row. Initial failed fixture assertions
are retained alongside the successful focused runs.

The narrow four-file snapshot passed focused DB/BAP checks,
staticcheck0.8.1 across ./..., and a normal Go1.26.3 server build. Binary SHA256
`84c8a0b0ab91b606d1987ff1ee1a36677c0ac59ad3b5ffec99bfab469dbb58b0`
uses full source manifest
`1f4913d3fd1f9bb884fe0c2ecf7723fb4f1ce00ddc7ad0910af1b3ffeb37a1e8`.
Only bounties.go changed in production; the other three changed files are
behavior tests. Nine original capped check receipts/stdout/stderr and the full
manifest are durable under
`captures/ps3/analysis/20261014-quest-bounty-semantic-xp-checks/`.
The earlier full SQLite/PostgreSQL results apply to08a before this narrow delta.

Native111 subsequently received one genuine0192 Invincible claim. Its persisted
receipt records Striker XP[9999,3500,12119]→[12499,6000,14619], both character XP
slots9000→11500 and level4, and one zero-counter38849 Path acquisition. The client
immediately displayed Path of the Striker. Its card remained level3 until earned
re-login, exposing a separate missing bounty world/card publication join now
owned by the reviewer. Native Super purchase remains a separate acceptance
boundary: a green ring and notification plus are not purchase proof.

## Native talent prerequisite correction (2026-10-15 UTC)

Actual111 earned itemXP12499 still could not buy Fist20. A read-only native
grid/UI observation and independently redecoded installed activation rows
identified the source derivative error: the old extractor read the property
header eight bytes before the activation structure and checked the wrong
required-set field. Corrected source policy covers all30 deterministic free
grenade/jump/Super nodes. The DB now requires every explicit prerequisite and
any acquired member of the exact required set for a fresh unacquired purchase;
normal denied request identities remain denied after later eligibility. Retained
receipts and the separate XP-based Path reconstruction remain unchanged.

Capped a395 integrated investment/DB/BAP focus passes, including the independently
pinned six-grid source fixture, six canonical chains, all18 grenade alternatives,
exact900/5000/10000XP0 boundaries, immutable denial/reconnect, ownership/concurrent
purchases, durable copy, and normal native request/current-publication tests.
The same targeted DB behavior passes PostgreSQL17 in an owned disposable tmpfs
container, removed after checks. A separate omission control removed only the
new DB prerequisite branch and failed24 missing-prerequisite invariants.
Compact commands/resource samples/stdout/source pins are preserved in
`captures/ps3/analysis/20261014-talent-prerequisite-runtime-checks/receipt.json`
(SHA1458eb89). Final combined normal build and actual111 purchases are pending
the independently owned ambient-combat dispatch delta; no native earned replay
or source-policy permission gate is introduced.

The combined final source subsequently passed focused investment/DB/BAP checks
(including the exact ambient connection journal), staticcheck0.8.1 across./...,
all1512 Go formatting and one normal server build. Full9673-file manifest
f28e022d stayed unchanged through checks; binary609e60f7 was released to native6
and installed only on owned111. Final build packet receipt is d067fdc4; original
1458 focus receipt remains separately preserved as focus-receipt.json.

Workflow7 then completed actual native15→0→20 purchases, with exactly three
matching v2 receipts and blue acquired nodes/current native item state. The
original2500 bounty and zero-counter Path remained unchanged. Native final
packet c3a547ac and stopped snapshot6c054c2b preserve the proof; owned111 client
and server are stopped, protected accepted213 state unchanged. No native
prerequisites or quest counters were granted to work around the discovered bug.
