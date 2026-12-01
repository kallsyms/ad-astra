# December 1, 2026 — Rise of Iron access preflight

The retained private lab on the approved `epyc2` host was inspected before a
Rise of Iron Director trial. The installation is CUSA00219 01.33, build
`56578.17.04.12.1251.evil`. The retained baseline is described in
`notes/ps4-port.md` and `progress_logs/2026-12-01-ps4-port.md`.

## Access boundary

No Rise of Iron entitlement is established by the supplied inputs:

* The retained private shadNet database has zero rows in `entitlement`.
* The playable `cosmowalk` profile has an empty `licenses` directory and no
  `addcont` directory. Its `General.addon_install_dir` is empty, which selects
  the profile's default `addcont` directory.
* The supplied game tree contains one `param.sfo`, belonging to the base
  application. No `.rif` license archive was found in the lab tree.
* The retained native log enumerates only `0xE0000001` (full SKU) and
  `0xE0000002` (paid tier). The signed `sku_config.txt` was opened by the
  native SKU manager, which reported version 2 and
  `north_america_digital`. The retail SKU validation path remains enabled.
* Installed package data includes the expansion's geometry, Director and
  activity resources; this alone does not establish an expansion license.
  The existing authenticated Guardian is a level-one Hunter without earned
  Rise of Iron campaign progression.

Accordingly, no expansion offer was created, no license-only add-on was
fabricated, and no native entitlement check was changed. A licensed Director
playthrough remains blocked pending a genuine entitlement input and a normally
qualified character. A prepared starting fixture would not demonstrate earned
campaign prerequisites.

The current emulator's normal app-content loader supports two local inputs:

1. A legitimately supplied installed add-on under the configured add-on root
   and title directory. It reads the add-on's `sce_sys/param.sfo`, obtains the
   entitlement label from `CONTENT_ID`, and reads the associated entitlement
   key from its original `sce_sys/license.info` or `sce_sys/license.dat`.
2. The legitimate service's paired `.idx` and `.rif` files in that profile's
   `licenses` directory. The base service comes from the application's
   `CONTENT_ID`; additional services use its `SERVICE_ID_ADDCONT_ADD_*` fields.

Use the emulator's normal installation/import workflow for original material;
do not synthesize SFOs, license rows or keys. The trial wrapper mounts the game
read-only at `/game` and its individual profile at `/trial`, so any supplied
inputs must be exposed through the selected profile or an explicit read-only
mount and the ordinary configured add-on path. Private license material stays
outside Git. shadNet also has an operator entitlement API, but its empty table
does not prove a purchased license and no operator grant was made here.

## Base-game control trial

A separate `roi-access` trial was prepared from a consistent SQLite backup of
the retained authenticated database, using `server/d1-v2-inworld`, the same
startup profile and pinned verifying catalog adapter. The source database and
account entitlements were left intact. Bulk logs and screenshots remain in
the private lab. This trial is for independent base-game admission and bounded
assist verification; it is not Rise of Iron acceptance.

The Hunter authenticated, selected A Guardian Rises, settled playable slice 112
and moved under ordinary controller input. The guarded read-only position sample
changed from `(376.95,-958.50,9.848)` to `(377.9725,-957.5576,9.9635)`. The
controller/memory lease then passed exclusively to the assists worker. Its
bounded vitality trial restored the original values afterward. This is a
base-game input/assist boundary, not combat, quest or expansion acceptance.

## Source-derived quest work

The subsequent offline lane extracted the original parent, thirteen ordered
children, objective master table, scalar source map and three vendors. Source
SHA-256 values and native identities are retained in
`v2/internal/investment/roi_campaign_quest.json`. It recovered the non-contiguous
700-to-900 parent stage transition and actual native dialog tuples rather than
using public vendor sales positions. The separate Kovik's Sin source contract
is `v2/internal/investment/roi_campaign_quest_kovik.json`.

The main extension uses shared persistent quest acquisition, original activity
facts, native vendor decisions and once-only claim receipts. It keeps platform
offer state intact. Qualified Orbis scalar state has its own full native vector;
an absent imported vector is not replaced with PS3 slots or guessed zeroes.
The quest-only completion receipt permits the normal exact RoI missions and
ordinary Wretched Eye to complete without inventing an XP amount or requiring
ownership of a quest.

Independent contemporary sources place the sword at the end of The Iron Tomb's
final cinematic. The initial community quest page incorrectly suggested the
final Tyra step supplied it. The installed Tyra child only declares one actual
SIVA Cache Key. The source-based implementation now keeps those transactions
separate. The public item defines both level52/320 and level54/340 variants;
using the lower declared variant is a disclosed preservation default. The
native perk-grid path still requires its own qualification.

The complete investment and DB suites passed remotely after the initial
extension (0.382s and 20.539s). Subsequent focused tests cover the separate
Wretched Eye owned/unowned completion paths. Test fixtures run the full ordered
chain, but explicitly prepare the three brazier counters; they do not establish
native torch gameplay. Additional overflow/retrieval checks are recorded with
the final integration validation.

The ordinary Temple node is398/public2319702946, not383:383 is the Efrideet
cinematic. The placed-sensor closure reached zero missing tags and recovered
all five tables/137 slots/144 associations. Its three actual torch controllers,
per-template components, local transforms and typed dependency graph are in
`progress_logs/ps4-port/iron-temple-contract.json`. The exact native use-target,
world-composed use-point and social activation/interaction bridge remain open.
No three arbitrary events were substituted for those producers.

Current source model, reward citations, native namespaces and remaining
playability requirements are in `notes/ps4-quests.md`.

## Lessons for the next native run

* A package or visible Director region does not establish licensed access.
  Inspect the account's real entitlement inputs before preparing a high-level
  character, and preserve the native access checks.
* Do not transplant compact item, objective, vendor or scalar numbers between
  builds. The normal Temple node and the nearby cinematic node are different
  activities despite sharing the public display name.
* Native placed sensor slots establish identity; their inherited interaction
  consumers and use-point transforms still need their own source join. A
  persistence-only counter fixture must not stand in for that join.
* Full inventory must preserve a guaranteed reward and completion, with an
  independently scoped retrieval path and retry behavior. It is not a reason
  to silently skip the sword or rerun a claimed award.

## 2026-12-01 subsequent ceremony, overflow and Temple integration

The mission worker separated Tomb's genuine escape/black-screen terminal from
the actual sword ceremony. The installed separate `cinematic_peace` is native
382/public2839046506. Tomb now commits only its earned quest claim. The film's
native prepared-result decision captures that original claim, and its ordinary
whole-write result commit delivers one sword after actual F6 retirement. Early
preparation freezes an empty set; new film instances and duplicate commits
retain the once-only delivery decision. The shared serving test independently
exercised actual F6 retirement, failed native result transport, exact retry and
the final native sword ResourceList publication.

The guaranteed item now falls back to the existing Postmaster only when carried
heavy capacity is full. Completion and the same allocated UUID survive; full
retrieval rolls back without moving it, and whole-item PullFromPostmaster checks
account/character ownership, amount, capacity and retry identity. The five
investment/DB/API/observability/account-service suites passed before the final
ceremony extension (0.328s/20.977s/2.522s/0.662s/3.838s). Later focused main,
Kovik, ceremony and overflow DB tests passed with the corrected film boundary.

The normal Temple social definition and native C03/scene constructor passed
offline serving tests. Its three placed interaction components were joined to
the native generic interaction class using the original 88-byte bindings.
The new adapter only accepts fresh committed F4 active getter state under its
exact delivered inactive generation/revision, on the current admitted primary.
Its DB transaction records distinct slots9/10/11 for the owned quest step and
restores those explicit states from receipts. Direct counters/reconciliation
cannot retire this step. The former counter-only test fixture was replaced by
typed producer fixtures, with repeated-controller and source-negative controls.
Normal social admission/constructor, source slots and interaction negative tests
passed together with the native films (0.717s). This is offline protocol/state
validation; no licensed Temple scene, held use, NPC UI or lit-fire visual was
observed. Source NPC F1/F2 pairs22/23,24/25,26/27 are known; their real population
and AI activation remain open. No arbitrary C12 target or device-channel value
was manufactured to close that gap.

The assists worker's independent base Tower control timed out before any native
player C06. Read-only inspection of its immutable trace found C03x1, C0fx85,
C11x2, C13x1, C15x5, C24x4, C25x8 and C2fx3. Original installed Tower closure
qualifies PRV24.24/hash1ad5e415 as city_tower_default1 map3/state0, entry80c7a023,
not a guessed filler slice. All five native Tower states are private and its
common registry/slots match current social admission. The small contract is
`progress_logs/ps4-port/tower-admission-contract.json`. No insertion/common patch
was justified. The assists worker retained sole live controls throughout.

The same immutable Tower trace did contain one typed activity-player event:
shared incident2426, activity3743955707, scenario hash59ad083e, the FNV-1 of
`city_tower`. The latest shared event producer uses the installed symbol
`city_tower_default1` (545aec79). The retained timeout therefore predates and
does not validate that changed event producer. This observation alone does not
establish which field the native entry consumer requires; the common/native
scenario and entry-condition source review remains independent.

The final owned package pass after the ceremony/Temple extension was investment
0.329s, DB21.521s, DestinyAPI2.673s, observability0.770s and account-service3.984s.
The combined BAP Temple/native-vendor/Walls/film/earned-Peace cohort passed1.440s.
Pinned staticcheckv0.8.1 passed these six affected packages. Native vendor tests
send the ordinary sign-biased0388 bytes for122/4,121/9 and120/11, reject changed
NPC/event/action/validsale0, and retry the same committed decision after a failed
Orbis inventory write. An early test incorrectly expected the seed character to
have only one quest; its independent Escape the Cosmodrome was preserved, and
the corrected assertion requires exactly the expected RoI successor instead.
These checks do not replace the coordinating agent's full exact-tree validation.
The exact combined BAP cohort then passed ten repetitions in9.414s, including
all three native NPC tuples, Temple admission/negative controls, Walls and the
earned Peace transport failure/retry boundary.
