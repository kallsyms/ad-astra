# Devils’ Lair rewards (PS3 / Taken King)

## What the references establish

The original level-8 Devils’ Lair does **not** have a named exclusive weapon.
[Destinypedia's strike table](https://www.destinypedia.com/Strike) lists no
strike-specific loot for Sepiks Prime, separately listing Devil’s Dawn and
Sepiks Deposed Bond for the Rise of Iron Sepiks Perfected variant.
The [strike-specific loot list](https://www.destinygamewiki.com/wiki/Strike-Specific_Loot)
likewise assigns those items to Sepiks Perfected. Skeleton Keys/Strike Hoards
are later mechanics and must not be copied into this PS3 encounter.

Contemporaneous [September 2014 player reports](https://www.bungie.net/en/Forums/Post/69118501)
describe variable ordinary gear/engrams, including low-level rewards from a
repeated Devils’ Lair. Those are player observations, not an official loot table.
[The inventory reference](https://destinygamewiki.com/wiki/Inventory) also lists
activity completion as a source of engrams. Higher-level playlists, Nightfalls,
and their weekly bonuses have different reward rules. Neither those rules nor
community playlist samples establish the probabilities for this Director strike.
Sources checked 2026-09-20.

## Implemented preservation policy

`investment.DevilsLairRewards` delegates to the shared
`investment.OrdinaryStrikeRewards` policy with the preserved `devils-lair` hash
domain. Other ordinary strikes may explicitly use their own domain; this does
not establish their exclusive drop tables or weekly rewards. The policy selects
two pieces of direct gear: one weapon and
one class-matching armor item. The explicit base-game subset includes Cydonia,
Shingen, Psi Tempus, Jigoku and Nox Cantor; rare alternatives include Silvered
Hushwind, Galahad, Shingen-E and Acheron. Armor comes from Agema/Arihant,
Sinaa Jaguar/Cryptid, or Enigma Burn/Tengu Operant according to class. Definitions
and wire identities are checked against the PS3 catalog. This is a curated
substitute for the unknown general loot table, not evidence that each item has
been observed dropping from Sepiks. It excludes exotic, legendary, faction,
raid, quest and Rise of Iron exclusive rewards.

Both slots select uncommon gear below character level 20. At level 20 or above,
each independently has a 25% rare / 75% uncommon choice, uniform within that
slot's chosen pool. **Two guaranteed slots, pool membership, level cutoff and
probabilities are reconstruction tuning, not recovered Bungie values.** Direct
gear uses the existing package talent defaults; this does not reconstruct random
perk rolls, retail item-level scaling, engram decryption or Nightfall/playlist
reward tables. It does not grant endgame Light just because the player is 335.

A versioned hash of the server-generated instance ID, character ID and reward
slot varies choices across runs/characters while keeping pre-commit retries
stable. The first atomic activity award persists exact item identities. Every
later retry uses that receipt, including old XP-only receipts from before this
policy existed. Results display the staged items; inventory delivery remains
behind the existing Continue/return boundary, with reconnect recovery. Existing
2,200 XP/history credit is unchanged and remains idempotent.

## Encounter limitation

**Sepiks does not teleport in the current server implementation.** AC verified
movement and attacks, not teleportation. The authored teleport resources have
been located, but their activation flow/cadence is not implemented. Reward work
does not change that. See `devils-lair-runtime.md` and
`progress_logs/2026-09-20-sepiks-behavior-consumer-boundary.md`.
