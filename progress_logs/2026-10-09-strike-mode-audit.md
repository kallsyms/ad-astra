# October9 UTC: installed PS3 strike mode-policy audit

The narrow Devils' Lair Nightfall solo-recovery defect is fixed. The wider mode
audit remains read-only: registering an alias and assigning MissionLevel do not
establish correct mode rewards or quest outcomes. Ordinary Director dynamic
acceptance belongs to the four trial owners; this report claims no new native
variant pass. October9 UTC corresponds to October8 evening in Los Angeles.

The fixed source snapshot began at revision
`e9d970bee63ca290030d7b745cd8e619c2b1cf07` plus the concurrent working tree.
The complete1265-file content manifest and compact before/after test summaries
are in `progress_logs/2026-10-09-strike-mode-audit-evidence/`.
Its manifest SHA256 is
`3c8e4e1ab90657c1bd0aaa5769f4f039928203a8154898db5978c5ea4b732981`.
`audit-provenance.json` identifies the exact reviewed policy files, remote copy,
fixture copies and validation limits. Counts below describe that snapshot;
Echo, S.A.B.E.R. and Chalice registration was already pending in the rollout
ledger, not a newly discovered regression.

The inventory's70 aliases comprise22 Strike-category nodes,30 playlist children
and18 Nightfall nodes. The22 includes Hunger Pangs' private quest node. Native
node/scenario/initializer identity comes from the manifest-verified installed
Activity-node table, SHA256
`9081ce0817fb51efaa5f6c8bcf2fa96bd2864e6768c704f043dc765c0c10ed48`.
Later public-manifest names/descriptions only corroborate exact installed hashes;
they do not establish the PS3 loot distribution or native scalar conversion.

| Named strike / authored scenario | Registered nodes in snapshot | Known pending nodes |
| --- | --- | --- |
| Devils' Lair `80cb80a8` |78,299,308 | — |
| Will of Crota `80cb8120` |79,279,300,309,318 | — |
| Fallen S.A.B.E.R. `80cb8512` | — |72,280,285,286,287,319 |
| Dust Palace original `80d000cb` |80,301,310 | — |
| Dust Palace Taken `80d0020a` |75,295,323 | — |
| Cerberus Vae III original `80d000f1` |81,302,311 | — |
| Cerberus Vae III Taken `80d00228` |76,296,324 | — |
| Undying Mind original `80d0013b` |82,303,312 | — |
| Undying Mind Taken `80d00248` |77,297,298,325 | — |
| Summoning Pits `80d4c07f` |83,304,313 | — |
| Shadow Thief `80d4c0bc` |84,284,305,314,326 | — |
| Nexus `80fe00bf` |85,306,315 | — |
| Winter's Run original `80fe00e1` |86,307,316 | — |
| Winter's Run Taken `80fe61a0` |88,328,337 | — |
| Echo Chamber `80fe014b` | — |89,283,294,322 |
| Blighted Chalice `80d54fdb` | — |87,327,335,336 |
| Sunless Cell `81270086` |73,281,288,289,290,320 | — |
| Shield Brothers `8127009f` |74,282,291,292,293,321 | — |

This is56 registered aliases,14 pending,14 names and18 authored scenarios.
Source: `captures/ps3/analysis/20261008-strike-inventory/activity-matrix.json`
and the snapshot's `v2/internal/bap/activity_definitions.go` plus builtin Lair299.

| Mode or policy | Appropriate behavior present | Deliberate limits / actionable gaps |
| --- | --- | --- |
| Installed alias admission | Exact registered selection binds immutable policy, scenario, entry metadata and completion flag. Unknown/unregistered selectors reject before activity mutation. | Metadata presence alone does not register an encounter. Ordinary UI selectors and higher-level quest nodes differ. No new claim that every quest prerequisite or rotating activity is available. |
| Authored difficulty and modifiers | Exact `80a585aa`/`80a585cf` initializer and ordered per-node overlays replace relevant defaults, preserving typed tier/AI enums, quest switches and time-trial fields. Clock/statistics initialize for each supported strike category. | These are fixed installed modifiers. Rotating Nightfall skull selection is unclaimed. Native descriptor rank/scalar values are not literal character level/Light. |
| Search policy | Registered ordinary/playlist nodes enter strike search; Nightfall and exact Hunger Pangs297 do not. Public-manifest `isMatchmade` is not used as authority for Nightfall. | Shared mission admission/peer replication and party-wide wipe are deliberately unsupported; admitted-solo recovery rejects an unknown or multiple-member roster. |
| New launch versus in-run checkpoint | Every installed strike's Director checkpoint pointer is zero. New launch receives a new instance; authored checkpoint handlers reset owned controllers, preserve routing and validate scene/epoch freshness. | No raid-style persisted Director checkpoint should be added. The generic4-second server wipe countdown is a reconstruction question, not a proven mode bug; installed30-second death wait is a separate authored variable. |
| Devils' Lair private recovery | Fixed node78 to clone its checkpoint policy and use admitted membership when the existing installed matchmaking decision excludes search. | Ordinary299 and playlist308 retain accepted search-roster behavior. Before-fix regression fails on valid solo without search; final focused tests pass. |
| Sunless sword289 | Exact hash `8529c59a` binds owned quest steps38716/38723/38730. Trusted named warden/boss deaths and30-second window credit the corresponding two objectives through durable outbox and quest receipt. | Native variant kill proof is not claimed. Objective identity/owned terminal reports, rather than quota depletion alone, authorize credit. |
| Shield shotgun292 | Exact hash `d51e1dca` binds owned quest38986 objectives3848368720/3848368721. Generation-bound terminal report and compact applied-hit shotgun classification gate each credit. | Loadout guessing is excluded; positive offline fixture is not a native shotgun demonstration. |
| Hunger Pangs297 | Private launch, Taken scenario, level40, Heroic overlay and Morgath encounter requirement exist. | Snapshot lacks trusted Morgath quest credit for owned raw38955/objective2970726348. Root assigned the narrow exact-hash fix to Moon/Mars, reusing existing credit/outbox/DB helpers. See the precise binding below. |
| S.A.B.E.R. quest286 | Installed Epic/time-trial overlays and planned quest alias exist. Existing `saber.complete` credits discovery raw39069. | Sleeper raw39032/objective1921936865 and Weapon Frame remain separate from that discovery step. Exact installed-hash quest binding/reward policy must be established; pending registration is already known. |
| Completion and rewards | Exact selected-hash history and immutable award receipt prevent retry rerolls. Ordinary world-gear fallback is documented as preservation tuning. Deferred item delivery/results reuse existing transaction machinery. | All mode aliases currently call the ordinary uncommon/rare pool. Heroic account weekly Marks/character first-clear engram, Nightfall distribution/weekly allowance, exclusive drops and playlist streak rewards lack dedicated policy. This is incomplete mode behavior, not proved retail reward parity. |
| XP/reputation | DB lookup uses exact admitted ActivityHash, intentionally without inheritance from the shared script name. | Only ordinary Lair299(2200), Pits304(2000), Nexus306(3600), Winter307(3600) have historical-guide XP fallback. Other hashes receive no activity XP policy. Strike completion adds no Vanguard reputation progression. Correct retail amounts are unrecovered. |

The checkpoint review checked common guarantees before considering retry bugs.
`checkpoint.go` creates stable `checkpoint/<deathID>/<epoch>` event IDs;
scene/sensor epochs and `game/runtime.go` durable event deduplication reject stale
replay. Differing JS retry guard styles therefore do not establish a defect.
The shared results adapter publishes native Countdown/Results lifetime state.
Static inspection did not establish an unconditional playlist return to Orbit;
parent/child continuation remains a separate transport investigation. Absence of
a server streak reward policy is established independently of that question.

Hunger Pangs' installed row297 at offset`0001228c` binds activity`f9988d64`,
category`f502dd07`, identifier`mars_portal_3_com01`, scenario`80d00248`,
completion flag`6d8c262f`, initializer`80a585cf` and overlays
`80a5ea3b`/`80a585ac`/`80a5ea3c`. The API item catalog joins raw38955 to
public quest-step hash951387322, questline2423052033 and objective2970726348.
The independent objective catalog gives target1/selector713. This is an
exact-hash plus owned-objective binding, not a guess from node number. Essence
raw37146/hash1008044808 is catalogued, but identity alone does not authorize a
repeatable item grant. Exported Director quest unlocks currently cover the
discovery quests39060/39066/39069, not the incomplete-objective producer for38955.

Dated Taken King policy establishes several differences without reconstructing
the entire server loot table. Bungie's
[August27,2015 update](https://www.bungie.net/7/en/News/article/13430/undefined)
removes Nightfall wipe-to-Orbit and the weekly XP/reputation buff, specifies a
30-second death penalty, and replaces the dedicated Weekly Heroic activity with
a level40 Heroic playlist. Exactly three weekly strike completions award Marks
per account; a character's first weekly Heroic clear guarantees one legendary
engram. The update does not state the Mark quantity or full loot distribution.

The archived official
[September8,2015 patch notes](https://destiny.bungie.org/patchnotes/24)
require boss participation for end loot and provide bonus loot/reputation for
remaining in the playlist. A
[September23 contemporary firsthand account](https://www.bungie.net/ps/Forums/Post/155461233?page=0&path=1&sort=0)
reports10 Marks on each of its first three Heroic completions; this supports the
quantity but is not an installed PS3 distribution consumer. The official
[October15,2015 update](https://www.bungie.net/7/en/News/article/13762)
announces stronger/more frequent legendary Nightfall loot. The archived official
[October20,2015 hotfix](https://destiny.bungie.org/patchnotes/30)
then specifies a50%→60% legendary reward chance and +10 base Attack/Defense,
adds Ghosts and removes Antiquated Runes. This historical patch is not proof
that the same distribution survived unchanged in installed1.24.

The archived official
[April12,2016 update](https://destiny.bungie.org/patchnotes/38)
distinguishes Heroic unique items up to335 from Nightfall rewards up to330,
increases strike reputation, makes Eververse drops supplemental to Nightfall
rewards, and adds Chalice/Taken Winter to both normal and Heroic playlists.
DBO preserves official authored patch text and its original Bungie URL; it is
an archive, not Bungie itself. These sources do not justify importing Rise of
Iron Skeleton Keys, D2 rewards or the Year1 Nightfall XP buff.

The installed reward selector/period/distribution/first-clear consumer remains
unrecovered at this checkpoint. `first_play` is a mission initializer and must
not be treated as loot eligibility. The verified Activity-node blob and durable
exports establish identities/modifiers, but current exports lack the required
reward consumer join. A bounded read-only RE pass follows under a root-granted
Ghidra lease; its evidence and result will be appended below.

The minimal staged reward plan is to introduce an investment-owned exact-alias
reward policy, separate ordinary repeat loot from independently gated Heroic
and Nightfall bundles, and keep `ApplyActivityAward` as the atomic mutation and
receipt boundary. Existing `WeeklyAward` claims are character-scoped, one claim
per slot, stack-only and incompatible with deferred items. Heroic needs an
account-scoped three-completion counter plus a separate character first-clear
claim; extend those transaction semantics instead of creating one flag per
strike or abusing three character claims. Capture the gated decision in the
immutable receipt, including empty/locked-out outcomes, before presentation.
Reuse existing overflow/deferred-delivery paths for proved item definitions.
Do not fill unknown pools, weights, item-level scaling or XP with guessed
Nightfall "better loot". Prove parent/child mode eligibility and period selection
before wiring allowances; a later stage can reconstruct distributions and
playlist streak continuation with separately versioned evidence.

The narrow Lair implementation touches only
`v2/internal/bap/installed_strikes.go`,
`v2/internal/bap/devils_lair_variants.go` and new
`v2/internal/bap/devils_lair_variant_checkpoint_test.go`.
The extracted helper preserves registration/catalog/mission/exact-selection
guards in the public matchmaking function. Factories need only the same
installed node/category decision during package initialization. The private
policy is cloned before changing Roster; ordinary policy is not mutated.
Regression tests use actual admitted membership: solo without search succeeds,
unknown/peer membership fails, and ordinary/playlist search-backed behavior is
retained. Existing Crota tests cover the shared identity/peer/reservation guard
matrix, so the new test does not duplicate it.

Validation used only the exclusive
`a7950x:/home/nickgregory/d1-mode-audit-20261009` scratch source snapshot,
`GOMAXPROCS=2` and `go test -p2`. No emulator/server/container controls were
used. The initial expanded selection lacked two historical test fixtures;
`test-fixtures-manifest.json` records exact copies of the2915-byte native
checkpoint fixture and June16 decrypted BAP JSONL. After those copies the
focused selection passed. The old private-roster behavior was recreated only
in the remote scratch, failed the solo-without-search case, then was restored
in a `finally` block. The final selection passed287 test events including
subtests, with every source/fixture hash verified before and source hash verified
after. `gofmt` and the three-file `git diff --check` passed locally. Full CI for
the final concurrent tree remains the coordinating agent's later check.

## October9 UTC addendum: bounded reward-selector RE

The read-only Ghidra pass completed and its lease was released. No import,
reanalysis or project save occurred; temporary decompiler metadata corrections
were discarded by headless readOnly mode. Native ELF provenance is
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.

`native-reward-selector-consumer.txt` and `native-reward-root-getters.txt` in
the audit evidence directory retain bounded independent PPC/decompiler proof.
Native`00c4bbcc` enumerates selected-node and second-node conditional selectors,
then category/global selectors. The caller's second-node role is not fully
traced, so it is not asserted to be a playlist parent in every call. Selector
conditions use the established80801776 postfix evaluator, not the initializer's
`first_play`. The28-byte definition getter`001cd208` calls resource getter
`001d1a28`, which reads investment root+1d4.

The current globals container`80a58000` names root`80a58001`/80801750. The root
is696 bytes, SHA256`ceedf8ac2e084ab103791cf37fcfd617c534c48aa706f99fafc9dc82a5be91df`.
Its+1d4 definition tag is`ffffffff` (absent); +204 names global selector table
`80a5806b`, whose count is zero. The category table`80a5f23b` has sentinel`ffff`
at strike row12's selector. Thus this installed selector consumer cannot yield
retail strike loot amounts, weights, item-level distributions or weekly grant
scope. Older base/same-index rows must not supply substitute Year1 values.
`reward-package-block-verification.json` validates five relevant tags against
five compressed blocks in the registered patch4 view, with zero SHA1 issues.
Normalized tag hashes/root fields and four parent catalogs are retained in
`installed-reward-selectors.json`; raw package data remains ignored.

Parent+0c arrays are playlist child distributions, not loot distributions.
Heroic parent317/hash`cf3577bb` has exactly11 children318..328. Its conditional
selectors include !flag0ec5 (selected-character source869/hash28d59a0f) and scalar
runtime31 compared with3/0/1/2. These observations corroborate distinct installed
eligibility machinery but do not themselves establish a balance-grant consumer.
Nightfall's selector condition uses !flag0ec6 (character source870/hash3bff9c50).
No counter/history override is authorized from these expressions alone.

A newly located official primary source resolves the exact Heroic quantity:
[Bungie's TTK launch patch notes](https://destiny.bungie.org/patchnotes/26)
list10 Legendary Marks three times per account each week and one legendary
engram per character. DBO's archive date is September14,2015; September8's
notes scheduled the final launch notes for September15 at02:00 Pacific. The
archived original URL is`https://www.bungie.net/en/News/News?aid=13546` (now404).
[Bungie's August20,2015 update](https://www.bungie.net/7/en/News/article/13414/7_Bungie-Weekly-Update---08202015)
independently specifies the200-Mark shared account balance cap. These are proved
published allowance semantics even though installed retail loot pools are absent.

The concrete proposed transaction/alias/reset/item-identity plan is
`progress_logs/2026-10-09-heroic-strike-weekly-plan.md`. It separates account
three-completion Marks from character first-clear engram, uses durable command
issued time, existing award receipts and inventory overflow delivery, and names
required concurrency/rollback/replay/decryption checks. Reward implementation
remains unassigned pending root review. No Nightfall distribution is invented.

### October 9 UTC, 03:41: bounded Heroic implementation accepted

The later scoped implementation now supplies the published 10 Marks for three
weekly account completions and first weekly character engram for the eleven
installed Heroic children. The implementation, preservation choices, exact
source/test manifests, SQLite/PostgreSQL results and owned teardown are in
`2026-10-09-heroic-strike-weekly-implementation.md`. This supersedes the earlier
Heroic allowance gap at this audit checkpoint. Retail Nightfall/streak/unique
loot distributions remain unrecovered; missing selector data does not establish
that those distributions are permanently lost. No native variant trial is claimed.
