# October9 UTC: bounded Heroic strike weekly reward plan

Review draft; no reward implementation or native variant trial is claimed.

Bungie's [Taken King launch patch notes](https://destiny.bungie.org/patchnotes/26)
explicitly specify10 Legendary Marks for three weekly Heroic completions per
account and one legendary engram per character. The archive labels September14;
the original launch notes were scheduled for September15,2015 at02:00 Pacific.
The original Bungie URL is `https://www.bungie.net/en/News/News?aid=13546`
(currently404). This corrects the earlier audit checkpoint's quantity uncertainty.
Bungie's [August20,2015 update](https://www.bungie.net/7/en/News/article/13414/7_Bungie-Weekly-Update---08202015)
specifies the shared200-Mark account balance cap. None of these amounts requires
inventing a Nightfall distribution.

The normalized installed parent/child proof is
`2026-10-09-strike-mode-audit-evidence/installed-reward-selectors.json`.
Heroic parent317/hash`cf3577bb` contains exactly these aliases:

| Node | Activity hash | Strike |
| --- | --- | --- |
|318|`440b2150`|Will of Crota|
|319|`96f423a5`|Fallen S.A.B.E.R.|
|320|`a9a7de7a`|Sunless Cell|
|321|`b47b3ff6`|Shield Brothers|
|322|`9ce51d2b`|Echo Chamber|
|323|`0961959c`|Taken Dust Palace|
|324|`823334e3`|Taken Cerberus Vae III|
|325|`13c299a2`|Taken Undying Mind|
|326|`8df84c41`|Shadow Thief|
|327|`7b8b5941`|Blighted Chalice|
|328|`8258ae75`|Taken Winter's Run|

Use these admitted activity hashes, with their existing mission kind binding,
as the investment policy. Do not infer Heroic eligibility from mission name,
level40, a modifier switch, or a quest alias. Ordinary299, playlist308, Nightfall
nodes and private quest289/292/297 are excluded. Pending encounter registration
still controls launch support; adding reward policy does not register a mission.

Currency identity is public hash2534352370/raw37340, account bucket2689798304,
shared account reference310. Existing quest rewards and account projection
already use this hash and200 cap. For the generic guaranteed legendary engram,
choose the supported installed primary-weapon input hash197430987/raw37715,
MaxStack1, tier5, bucket1498876634. Rahool17 sale88 and Reef37 sale80 consume this
exact identity. This is an explicit preservation choice of engram slot; the
retail Heroic slot distribution is absent from the installed selector resource.
Do not grant its proxy hash3494405080/raw37525, which is the Cryptarch output
proxy rather than the owned input. Validate this identity against both the API
kind registry and normalized authored Cryptarch sales at initialization.

`StackAward` is a quantity-to-item grant abstraction, not permission to create
stacked engrams. `grantStacksTx` does not merge definitions whose MaxStack is1;
it allocates a unique runtime item per unit through the normal item grant and
reference builders. `PurchaseEngram` requires an owned unlocked stack_count1
identity, consumes it once and issues a separate equipment instance. Existing
pending-stack receipts retain the item hash/quantity and queue only recoverable
inventory-capacity failures. Delivery allocates the item in one transaction and
removes its pending marker; it runs on login and inventory mutations. A focused
integration test must demonstrate the new guaranteed item is actually accepted
by Rahool, then confirm its consumed key is retired and retry does not mint a
second item.

Use the committed `activity.complete` command, whose trusted boss/mission policy
has already completed, as the weekly entitlement boundary. Boss item drops are
a separate retail placement policy; the launch notes' boss-drop statement does
not move the weekly completion allowance onto arbitrary kill notifications.
`game.Dispatch` already stamps IssuedAtUnixMilli before persisting the outbox.
Pass that timestamp through the completion drain into `ActivityAward`; no
client timestamp, fresh wall clock on retry, or `first_play` field may choose the
week. Timestamp-zero historical Heroic commands fail closed for a new weekly
decision. Existing committed receipts remain unchanged after deployment.

Reuse `DestinyWeeklyReset`: Tuesday09:00 UTC. An [April23,2015 firsthand reset answer](https://www.bungie.net/en/Forums/Post/117370138)
corroborates that exact boundary; current D1 support independently retains09:00
UTC, but its activity-reward text is explicitly PS4/XboxOne and must not define
PS3 mode rewards. Retain latest-period watermarks as the existing raid claims do.
A delayed older command never rewinds a counter after a newer week's claim; a
committed old receipt never becomes a fresh entitlement when retried next week.

Implement a bounded account weekly counter in a new generic transaction helper
and table, separate from character-scoped `weekly_award_claims`. One shared
policy slot, such as`ttk-heroic/marks/v1`, advances at most three times per reset
across every listed alias and every character on an account. Use an atomic
conditional insert/update under the outer transaction; record the claim index
and outcome in the immutable ActivityAward receipt. A separate character weekly
slot gates the engram once, reusing the existing weekly character claim helper.
Derive these bundles from the persisted instance's exact hash and mission kind
inside the completion award path; do not let a caller invent eligibility by
supplying an activity hash when the admitted instance lacks one.

The capped currency helper must serialize on the specific account currency row
before reading its balance, so simultaneous characters and quest grants cannot
lose updates. Reuse that helper in the existing quest-Mark path. Credited delta
is min(10,max(0,200-before)); a balance already above200 is preserved. The first
three eligible completions consume their allowances even at cap, since the
published policy counts completions; record requested10 and actual credited0..10
separately. Do not queue overflow Marks or restore a spent allowance later.
This cap-at-clear policy is explicit preservation behavior where the exact
retail excess-credit consumer remains unrecovered.

Commit account counter, character claim, capped balance, ordinary pending loot,
engram grant or retained overflow decision, history and final receipt together
inside `ApplyActivityAward`. Generalize its existing delivery separation:
`DeferItemsUntilReturn` governs explicitly staged Items, while StackAward uses
its existing immediate-or-queued path. Remove the blanket mixed-delivery guards
only after a focused regression proves reference rebuilding preserves pending
ordinary refs163/164 and their acquisition order. There is no Heroic-only
exception or third result-reference slot. Other ordinary/raid award behavior
must remain unchanged.

After commit, reuse `pushInventoryAndHistory` to project current account currency
and the earned engram through the ordinary owned inventory codec, including
reconnect/outbox retry. It must happen before any early return for already
returned ordinary loot; an interrupted publication cannot suppress a committed
bonus. The existing ordinary two-item results display remains its own receipt
presentation. An overflowed engram stays in the existing durable pending queue
until capacity becomes available, without reclaiming entitlement or rerolling.

Proposed ownership, subject to parent review: new investment exact-hash policy
and focused tests; new DB account weekly/capped-currency helper and tests;
`db/activity_awards.go`, `weekly_awards.go`, `quest_rewards.go`, `migrations.go`,
`copy.go`; narrow timestamp/publication integration in`bap/activity.go` and
`mission_completion.go` plus focused integration tests. Coordinate these shared
files with Moon/Mars first. `investment/strike_quest_policy.go` remains its lease.
No trial server or emulator needs a restart for this static implementation.

Required focused checks: all11 eligible hashes and representative ordinary,
Nightfall, private quest, unknown/mismatched identities; three account claims
across different characters/strikes and independent character engrams; exact
before/at reset boundary and delayed old-period work; balances0/195/200/imported
over-cap; simultaneous different-character claims on PostgreSQL as well as
SQLite; atomic rollback on an invalid item; retry after DB reopen and after
weekly rollover; full-bucket queued engram plus unchanged ordinary pending item
identity/order; reconnect projection and later exactly-once queue delivery;
actual Cryptarch consumption of the granted MaxStack1 item; offline DB copy
preserves the new counter and queued decision. Use the authorized exact remote
snapshot with bounded parallelism; no native Heroic/Nightfall/quest trials.
