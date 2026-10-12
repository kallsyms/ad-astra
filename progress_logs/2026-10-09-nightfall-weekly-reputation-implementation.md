# Nightfall weekly Vanguard reputation implementation

The bounded implementation now grants the independently published500 Vanguard
reputation component on each character's first eligible Nightfall completion
per week. Source and excluded reward scope are in
`2026-10-09-nightfall-weekly-reputation-plan.md` and
`2026-10-09-strike-mode-audit-evidence/nightfall-reputation-policy.json`.
No native Heroic, Nightfall, quest or playlist trial is claimed.

The exact18 installed Nightfall child hashes are admitted with their mission
kind. Every alias shares one character claim slot,
`ttk-nightfall/vanguard-reputation/v1`. The generic weekly bundle now supports
optional typed progression awards alongside existing item bundles. An empty
or invalid progression bundle is rejected even after its weekly slot is
locked out. This requires no migration, fake inventory item, new claim table
or inferred loot rate.

The admitted persisted launch and matching pending `activity.complete`
command establish eligibility. The command's committed timestamp determines
Tuesday09:00 UTC reset membership. Zero-time historical commands receive no
new bonus; existing receipts win before policy and prevent deployment backfill.
The latest-period watermark rejects older delayed work. Reputation, claim,
ordinary rewards and receipt commit or roll back together under the existing
character mutation lock. Retries across reopen or a later week retain the
original entitlement. All three native Vanguard accumulation windows advance
from their persisted values through the existing progression grant helper.

The shared completion path had a publication gap: weekly inventory projection
preceded the delivered-loot early return, while progression projection followed
it. The new generic weekly completion helper publishes current committed
progression state before that return whenever a typed weekly progression
bundle is present. It uses the existing owned resource keys and selected
progression codec. An old receipt still records its500 grant; a retry reads
current DB values and cannot restore earlier reputation. No XP world-card
baseline is introduced for the separate reputation projection.

## Exact validation and freeze

The new isolated a3950x source starts from the fully checked5573-file parent
manifest `dae3c9e47bf33b79b5901c6de52eda98b0fbefadb36f39a8731d9e3c2f454b36`.
The copy preserved the repository symlink and verified every parent hash
before the12-file overlay. The merged5582-file manifest is
`af43d84d052bc9914675c509372a12791611b3df8dcbb6b14cbf5f61cc23f1f4`;
all files were reverified before and after checks. Ten Go production/test
leaves and the plan/source fixture remain frozen and match the local tree.
The durable overlay and validation are
`2026-10-09-strike-mode-audit-evidence/nightfall-source-overlay-manifest.json`
and `2026-10-09-strike-mode-audit-evidence/nightfall-validation.json`.

Seven new source/test files cover the Nightfall investment policy, DB
completion integration, typed weekly progression behavior and encoded BAP
completion retry. Three existing production leaves have narrow changes:
`db/weekly_awards.go`, `db/activity_awards.go` and `bap/mission_completion.go`.
Earlier dirty source in those files was preserved through the parent manifest.

Focused SQLite investment/DB/BAP checks passed26 test/subtest events. Pinned
staticcheck0.8.1 passed for all three relevant packages. The complete
investment/DB/BAP SQLite suites passed2185 test/subtest events. PostgreSQL
focused Nightfall, typed progression, weekly raid, reset and Heroic completion
regressions passed47 events. No failures remain. The checks cover all18 child
hashes and registered mission kinds, excluded aliases and invalid caller
eligibility, committed timestamp and weekly boundaries, shared alias and
independent character lockouts, rollback and progression overflow, concurrent
claims, reopen/retry and delayed older-week work.

The encoded completion test deliberately fails the initial progression write,
then retries the persisted outbox. After ordinary loot delivery it grants25
additional reputation, fails another progression publication and retries the
old completion. Decoded native fields are625/725/825, preserving the original
100/200/300 baseline plus500 and the later25. The immutable completion receipt
continues to contain only the original500 decision.

Checks used Go1.26.3, `GOMAXPROCS=2`, `-p2`, nice15 and ionice3. PostgreSQL
used the workflow image `postgres:17-alpine` with0.5 CPU,384MiB, a new private
network, random loopback port and disposable local credentials. Container,
anonymous volume, network and credential file were removed. Formatting and
the owned local diff check passed. This overlay is outside the earlier full
CI snapshot; a future integrated tree needs its own CI checks. No push,
emulator control, native state write or live database mutation occurred.

Base strike reputation, playlist streak rates and retained-chain admission,
Nightfall loot distributions, exclusive drops and rotating skull policy remain
separate gaps. The published weekly reputation component does not establish
those policies or blanket mode completion.
