# Nightfall weekly reputation and remaining mode reward policy

Bungie's December 8, 2015 update 2.1.0, edited December 10, specifies 500
Vanguard reputation on each character's first weekly Nightfall completion.
The [archived Bungie-authored patch notes](https://destiny.bungie.org/patchnotes/32)
retain that exact quantity and scope; their original Bungie link,
`https://www.bungie.net/en/News/News?aid=14094`, now returns404. This independently
published weekly component can be implemented without inventing strike base
reputation or a Nightfall loot distribution. The coordinator authorized that
narrow implementation after reviewing this finding. Implementation validation
and review are recorded separately when complete; this plan makes no native
variant acceptance claim.

The installed parent71/hash `6841edf8` has exactly18 Nightfall children in
`2026-10-09-strike-mode-audit-evidence/installed-reward-selectors.json`.
The policy admits those exact hashes with their mission kind, including both
ordinary and Taken identities where installed. It excludes the parent itself,
ordinary Director, Heroic, Vanguard/Legacy playlist, Hunger Pangs, sword and
shotgun quest identities. Mission registration still controls whether an alias
can launch. Level, modifiers and a shared mission script cannot create reward
eligibility. A focused BAP check independently joins every installed child to
its registered mission kind.

The installed Vanguard progression is public hash3233510749, runtime130,
character slot17, name `faction_fotc_vanguard`. Its existing persistence and
codec advance all three native accumulation windows from the character's
persisted baseline. This grant creates no currency, item, loot roll, account
allowance or faction-pool substitute. The source contract is
`2026-10-09-strike-mode-audit-evidence/nightfall-reputation-policy.json`.

## Transaction and publication policy

All Nightfall aliases share one character claim slot,
`ttk-nightfall/vanguard-reputation/v1`. Extend the existing typed weekly bundle
with optional progression awards, permitting item-only, progression-only and
mixed bundles. An empty bundle or invalid progression fails; a lockout cannot
conceal an invalid amount/slot. Reuse the character mutation lock, weekly
watermark and outer immutable ActivityAward receipt. No schema migration or
new claim table is required.

The persisted admitted activity and matching pending `activity.complete`
command determine eligibility. Its committed `IssuedAtUnixMilli` determines
the Tuesday09:00 UTC reset period. Caller wall time, replay time and a merely
supplied activity hash cannot select a new entitlement. Historical zero-time
commands complete normally without this new bonus. A committed receipt wins
before policy processing; deploying the feature must not backfill old receipts.
An older delayed command cannot rewind a newer weekly watermark. Claim,
progression, ordinary rewards and receipt commit or roll back together.

Completion publication must read current committed progression values before
the existing ordinary-loot-delivered early return. The inventory-only weekly
publication was insufficient for a new typed progression. Use the established
selected-character progression codec and owned resource keys; keep the grant
receipt's original500 decision, while retry projection reads the newer DB state.
No field, timer or wire layout is guessed. Initial and post-delivery transport
failures retain an exactly-once grant and permit another publication attempt.

Required focused checks cover the independent installed18-child fixture and
mission-kind join; unknown/ordinary/Heroic/quest/wrong-kind/caller-only aliases;
missing and zero-time commands; shared alias lockout and independent characters;
the instant before/at weekly reset; stale older-week work; atomic invalid item
and invalid/overflowing progression rollback; concurrent same-character claims;
reopen/retry without timestamp replacement; mixed item/progression bundles;
and real encoded initial/post-delivery publication failure followed by current
state projection. SQLite and PostgreSQL must both exercise the transaction
checks in an isolated exact-source snapshot. No emulator or live DB changes are
needed for this implementation.

## Remaining reward scope

Bungie's [September 8, 2015 notes](https://destiny.bungie.org/patchnotes/24)
establish boss-fight participation for end loot and bonus loot/reputation for
players automatically recycling within a strike playlist without returning
to Orbit. They do not specify the streak's rates, cap or bonus distribution.
Current launch state lacks a trusted retained playlist chain. A sequence of
fresh Director launches is not evidence of retail continuation. A future
streak policy needs persisted parent/session/character continuity, an earned
completion handoff, duplicate/outbox retry protection and an Orbit reset.
Reconnect and playlist-change behavior must be explicit preservation choices
unless recovered. Do not infer a numeric streak multiplier from selector6 or
the child-selection weight1.0 in installed metadata.

Bungie's [April 12, 2016 notes](https://destiny.bungie.org/patchnotes/38)
raise strike-completion reputation without giving a numeric base rate. The
same update distinguishes Nightfall rewards reaching330 Light, unique Heroic
strike items reaching335, and legendary engrams capped at310. A guaranteed
legendary engram therefore cannot stand in for the unknown Nightfall equipment
table. Eververse drops, when received, supplement the normal Nightfall reward;
the notes do not publish their probability or identity distribution. This
weekly reputation grant supplies none of those unknown loot rules.

The existing Heroic10-Mark account allowance and per-character legendary
engram policy remain independently reviewed. Its chosen primary engram slot
is explicit preservation behavior. General strike base reputation, playlist
streaks, mode-specific XP, Nightfall normal/supplemental loot and exclusive drop
weights still need a recovered contract or separately reviewed versioned
preservation policy. None is silently introduced by this implementation.
