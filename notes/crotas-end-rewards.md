# Crota's End encounter rewards

The server awards the activity owner's earned Abyss, Bridge, Council and Finale
completions through the existing `ActivityAward` transaction and ordinary
investment projection. This does **not** implement fireteam-wide loot. Objective
activation, checkpoint reconstruction and Hall chest-door preservation award
nothing. The final encounter grant is separate from the results-screen mission
receipt, so returning to orbit cannot roll a second raid reward.

October8 native acceptance: an explicitly authorized1% Crota body precondition
followed by an ordinary Sword kill granted Swordbreaker and two Radiant Shards,
consumed the normal Finale weekly credit and cleared the checkpoint. The client
reached results and orbit; Swordbreaker was visible in character inventory at
220Attack. Persisted inventory/receipts/credits stayed identical after return.
Evidence: `captures/rpcs3/analysis/20261007-crota-review/crota-terminal-acceptance.json`.
The saved results reward tiles are empty: encounter grants are not included in
the separate mission-completion scoreboard reward vector. The October 15
[HUD audit](hud-presentation-audit.md) found no established retail requirement
to repeat these encounter drops in the results tiles. Treat this as an
unresolved presentation comparison, not a confirmed defect or missing inventory
grant. The same screenshot's zero kills despite 18 stored kills is a separate
historical discrepancy; completion now reasserts saved stats, but that later
change has no equivalent native screenshot acceptance.

The activity owner's optional chest uses now enter the same durable award path.
They require an owned native collectible interaction, its authored target and
object origin, the correct initialized scene, and an enabled chest controller.
This implementation still needs a native raid-chest acceptance run.

## Original-game evidence and reconstruction

The [March 2015 encounter table](https://www.bungie.net/en-us/Forums/Post/94633989)
and [January 2015 table and lockout notes](https://www.bungie.net/en/Forums/Post/84639600?page=4)
identify the following pools, independently of newer Age of Triumph/Destiny 2
variants. Catalog definitions supply actual item identities and class eligibility.

| Encounter | Normal equipment | Additional/different Hard equipment |
| --- | --- | --- |
| Abyss | Class gauntlets | Oversoul Edict also eligible |
| Bridge | Class chest or boots | Abyss Defiant also eligible |
| Council | Class item | Same shared reward credit |
| Crota | Class helmet, Black Hammer, Swordbreaker, Hunger of Crota, Light of the Abyss, Song of Ir Yût | Class helmet, Word of Crota, Fang of Ir Yût; excludes Normal special/heavy weapons |

Radiant Shards/Energy are eligible throughout. The implemented preservation
policy gives each credit **two of one Radiant material and one uniformly chosen
eligible equipment item**; optional chest policy gives materials only. Material
quantity, equipment guarantee and uniform probabilities are reconstructed tuning,
not recovered retail RNG. The historical sources also list exotic, cosmetic and
Crux outcomes. Their chances and conditions are not implemented; notably this
policy does not invent an exotic pool or bypass the reported first-Hard-clear
restriction on Crux. Normal helmet probability is not the original lower rate.

Equipment uses the character's level at the first award decision as its stored
`PowerLevel`/talent `ItemLevel`, matching the existing collectible and Cryptarch
grant convention. Materials have zero power. This is an explicit preservation
default: the catalog supplies identities and talent defaults, but the original
raid drop's Attack/Defense roll has not been recovered. It is not a claim that
character level equals retail raid Light. The receipt freezes this value;
deferred delivery does not recalculate it from the character's later level.

Abyss, Bridge and Crota have separate Normal and Hard weekly credits. A Hard-first
completion consumes both and makes two Hard-pool decisions. This follows the
explicit doubled-Hard statement in the March 2015 table, rather than interpreting
"Normal credit" as permission to grant Normal-exclusive special/heavy weapons in
Hard. Community descriptions differ; the original Bungie server's algorithm has
not been recovered. Council and each optional chest share a single credit across
difficulties, as the January table explicitly states.

The reset is Tuesday 09:00 UTC, also confirmed by
[Bungie's Destiny 1 support page](https://help.bungie.net/hc/en-us/articles/360049201951-Legacy-Support-for-Destiny-1-Activities)
and an [April 2015 Bungie forum answer](https://www.bungie.net/en/Forums/Post/117370138).
It does not move with the server's local timezone or daylight-saving time.

## Optional chest identity and placement

Both chest entities contain the same `808034a1` collectible component family as
the independently validated patrol chests. The existing event1504 decoder and
placement tolerance are reused. Abyss entity `8108e0db`, component `8108e106`,
has target `8b4df551`; Hall entity `8108e438`, component `8108e4a2`, has target
`8b4df550`. The component targets are at most-derived root+194.

The Abyss supplies seven paired chest/door controllers: `f72adf7f:4:16..22`
and `f72adf7f:4:9..15`. A launch/attempt-derived choice enables one pair.
The chosen candidate is persisted; reconnecting preserves it, while a new
checkpoint attempt can choose another room. This follows the
[February 2015 guide's wipe-based relocation](https://destinytracker.com/guides/13/crotas-end-guide)
and the [original chest guide's random room description](https://destinyraider.wordpress.com/crotas-end/chests/),
not later claims of a weekly fixed rotation. The original selection RNG remains
unrecovered. These object coordinates are not validated player landing points.

Hall's `d60047f1:4:3` controller places the chest at
`[-724.87665,817.83203,-1123.91602]`. Its saved/open door is separate from actual
chest use. Neither the door trigger nor arrival in the room dispatches a reward.
Each chest has one shared Normal/Hard weekly credit per character. The current
owner-only award architecture still limits whose interaction is accepted.
Compact source hashes, templates and all fifteen controller placements are in
`captures/ps3/analysis/20261007-encounter-workflow/raid-chests.json`.

## Durable delivery

`game.Command.IssuedAtUnixMilli` is assigned once when the accepted event's outbox
is persisted. The weekly award uses that timestamp, so delayed delivery cannot
convert an old encounter into next week's credit. Historical unstamped pending
commands are explicitly rejected when they have no existing award receipt;
there is no silent current-week fallback. Already committed receipts remain
replayable without an issue timestamp.

Under the character transaction lock, `weekly_award_claims` stores only the latest
claimed reset period per character/policy slot. Claims, loot decisions, generated
inventory and receipts commit together. Hard/Normal races, duplicate events and
old-period replay cannot claim an entitlement twice or rewind the period.
Locked-out completions also retain receipts, so retrying that completion after
reset does not make it newly eligible. Gear keys come from the existing durable
allocator; no capture item identities are used.

For full inventory, the grant attempt rolls back to a savepoint and retains the
immutable receipt plus an `activity_pending_stack_awards` delivery index in the
same claim transaction. The encounter can continue. Inventory refresh, character
login and ordinary inventory mutation retry delivery with the same grant helper;
freeing sufficient space delivers the retained bundle once. This is server-held
pending loot, not a native Postmaster UI implementation. A bundle waits until all
its contents fit; malformed loot or database errors are not treated as capacity.

Offline `d1-db-copy` includes the weekly claim watermark and pending delivery
index with the award receipts. Moving databases preserves both lockouts and
undelivered loot; it neither renews a credit nor strands its retained reward.

## Remaining validation and gaps

Party rewards require shared raid admission first. `activity.go` creates one
`activityInstance` per selected character; its four sockets are replication
roles, not players. `attachGeneratedMission` binds only that account's primary,
and reconnect requires the same admitted account/character. The multi-account
`towerInstance` admission path is restricted to Tower. Client participation
rosters can veto solo recovery but cannot admit raid peers; Patrol also has no
shared mission/cross-counting implementation (see `notes/patrol-missions.md`).
Furthermore, `ApplyActivityAward` requires the persisted instance owner to equal
the recipient account/character. A future shared encounter must supply durable,
server-admitted membership and freeze eligible recipients when completion is
earned, before adapting that ownership check and retrying per-character receipts.
Iterating reported fireteam keys or the four sockets would not establish valid
reward eligibility. No owner-check bypass has been added.

- Optional chest interaction-to-award hooks and Abyss placement selection are
  implemented from package data and the shared collectible protocol. Native
  visibility, door indication, actual pickup and inventory presentation remain
  unverified on a raid build containing this change.
- Party-wide eligibility and delivery are not implemented by the current
  owner-based activity award architecture.
- Finale native inventory delivery is accepted above; optional chest and
  other untested presentations remain separate. Static tests cover stored items,
  receipt replay after failed BAP publication, transaction rollback, concurrent
  claims/delivery, independent characters, difficulty ordering and reset edges.
