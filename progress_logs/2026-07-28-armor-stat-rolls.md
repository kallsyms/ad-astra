# 2026-07-28 Armor Stat-Roll Investigation

## Question

Determine whether Destiny 1 armor Intellect/Discipline/Strength values are
fixed by the armor definition or rolled per item instance, identify whether the
private server already stores/projects those values, and read the values the
client renders from the current server inventory.

## Existing Server Model

The v2 database item model in `v2/internal/db/store.go` stores identity,
definition, placement, power, stack, and lock state. It has no
Intellect/Discipline/Strength fields and no generic item-stat map.
`item_plugs` exists as a separate socket/plug table.

The runtime inventory projector in `v2/internal/bap/projector.go` currently
writes only:

- the row presence bit;
- the 64-bit runtime item key;
- the compact raw item kind;
- for known quest items only, a quest tail selector.

It does not read `item_plugs` when building or rewriting `0x0eb6ac38` runtime
rows. Consequently the current server has no implementation that intentionally
controls armor stat rolls or stat-granting talent nodes.

## Definition/Instance Model

Bungie's historical API model separates generic item definitions from
per-instance item stats. Its D1 talent-grid structures also track the active
step on each node and expose stat bonuses for node steps. This supports two
distinct inputs to the displayed armor totals:

1. per-instance armor stat values constrained by the armor definition;
2. bonuses or redistribution from the instance's active talent-grid steps.

The exact Destiny 1 BAP representation used by this client/server protocol is
not yet mapped.

## Duplicate Runtime-Row Control

The durable June 16 inventory captures contain two instances of compact kind
`0x80e5`:

- public hash `0xddeb93f1`;
- investment row `0x80a60eb4`;
- runtime key `0x60000019d5a3ea3b`;
- runtime key `0x60000019d5aabddb`.

Comparing all observed 155-byte `0x0eb6ac38` bodies and normalizing only the
embedded runtime key produced one body group. The two instances are
byte-identical everywhere else, including the currently unresolved trailing
region. Selected-reference metadata varied across inventory snapshots, but
that metadata also changes with placement/selection history and is not an
identified stat source.

The existing schema decoder consumes `0x1be` bits of the 155-byte runtime row.
It reports `root.2 = [4, 4, 5]` and `root.3 = 0x80e5` for this item, then leaves
`0x31a` bits unresolved. The meaning of the three small `root.2` values is not
proven; the current evidence is more consistent with level/progression-like
state than a full armor roll.

## Live RPCS3 Render

Run directory:

`./.d1/runlogs/armor-stat-rolls-20260728/`

The v2 server was started with a fresh `tower-solo-gold` SQLite database and
the required local SignOn certificate, BAP, STUN, world UDP, and content
listeners. RPCS3 used the required custom build discovered by
`tools/rpcs3ctl.py`.

The baseline Tower fixture rendered:

- character level `2`, Light `8`;
- Intellect `0`;
- Discipline `0`;
- Strength `0`;
- equipped Scoutmail at `17 DEFENSE`;
- spare Lightmail at `5 DEFENSE`.

The server's last destination was then set to `moon`, RPCS3 was restarted from
scratch, and the captured Moon inventory fixture loaded. Compact kind `0x80e5`
resolved visibly as:

- `GATEWATCH TYPE 2`;
- `Chest Armor`;
- `Requires Level 4`;
- `23 DEFENSE`.

The inventory contained two visually matching Gatewatch Type 2 icons, matching
the duplicate runtime-row pair, while the character totals remained
Intellect/Discipline/Strength `0/0/0`. Durable screenshots:

- `captures/rpcs3/armor-stat-rolls/20260728/moon-character-screen.png`;
- `captures/rpcs3/armor-stat-rolls/20260728/gatewatch-type2-card.png`.

The item card's Details action did not advance while this under-level item was
hovered, so no claim is made about its talent-grid screen.

## Result

Armor stats should not be treated as fixed solely by armor name. Destiny 1's
logical item model permits per-instance armor stats and active node bonuses,
but the private server has not identified or implemented their wire fields.

The live Gatewatch pair is only a statless control: it confirms that the
current same-definition, same-runtime-body items expose the same available
definition/card values, but it cannot reveal where nonzero
Intellect/Discipline/Strength rolls live.

The next decisive capture must contain either:

- two instances of the same higher-level armor definition with different
  displayed rolls; or
- one armor instance captured immediately before and after a stat node or
  Twist Fate change.

That comparison must include the full `0x0eb6ac38` row, selected-character
references/state, and any accompanying talent-grid/resource children. Until
then, the exact bit/field mapping remains unconfirmed.

## Same-Day Follow-Up

The requested nonzero green-armor comparison was subsequently completed using
the June 26 World's Grave inventory. It confirms that the unresolved runtime
item tail carries active stat/perk node state and isolates body byte `0x40` as
a definition-relative Discipline/Strength node selector on Gwalior Type 0.
See `progress_logs/2026-07-28-armor-stat-bit-mapping.md` for the controlled
mutations and durable RPCS3 evidence.
