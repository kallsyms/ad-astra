# Guardian death, recovery and automatic Tower arrival

The final October 4 repair candidate passed one continuous native Guardian
run: an actual enemy death, ordinary respawn, fresh encounter observations,
nine actual controller kills, ship departure, results/reward, both City movies,
and automatic playable Tower arrival. See [proof.json](proof.json) for the exact
source/binary and [db-evidence.json](db-evidence.json) for filtered persisted state.

The 40-row [wire extract](wire.jsonl) contains unchanged selected-account bodies
with routing tokens and outer contexts zeroed. It includes the death, cleanup,
respawn, fresh active/clear witnesses, all nine kills, departure/City movie
reports, two Tower load reports and final Tower traffic. Authentication and
unrelated main traffic are omitted. [The manifest](wire-manifest.json) records
the complete frozen source trace and ELF hashes; neither private artifacts nor
the game binary are included.

[Native decode results](native-decoded.json) were obtained from the ELF's schema
descriptors using the independent Python reader, without invoking the server's
Go decoder or mission classifier. Full and compact selected-row results agree,
with zero decoding failures. The death uniquely fits `80803021`: 1499 bits plus
five zero padding bits, with the owned character in the victim. All nine kills
have it in the attacker. C06 native field `+19` supplies the retained group
state. No producer meaning is invented for tags 2184/2185 or unknown actor fields.
The existing offline combat audit can recheck candidate identities:

```sh
python3 tools/audit_combat_checkpoint.py \
  --elf .d1/ps3-capture/EBOOT.1.24.elf \
  --output .d1/guardian-combat-recheck.json \
  captures/rpcs3/analysis/20261004-review-repairs/guardian-combat/wire.jsonl
```

This command audits combat candidates and C15 fields; the retained C06 and movie
results also used `NativeSchemaReader` against their native descriptors. The
one-off acceptance assertions were run and kept out of the serving test suite.

The earlier negative control is retained in
[the actual death/cleanup fixture](../../../../../v2/internal/bap/testdata/guardian-death-20261004.json).
Its old classifier missed death3557 and advanced to `ship` after teardown with
one kill and zero deaths. In this candidate, death2454 immediately records one
death; subsequent state2 teardown leaves every group uncleared and the phase
`dock_combat`. Ordinary respawn2622 still cannot credit stale state2. Each group
then supplies a fresh active4 witness before its eventual clear. The final
kill5059 and group8 clear5062 legitimately advance the phase.

Results visibly show nine kills, five precision kills, one death and the ship.
There is one mission-complete receipt, nine new kill awards and one unchanged
Khvostov identity. The rifle was legitimately earned in the preceding failed
candidate; this run verifies reuse without a duplicate grant, not another fresh
grant. Adjacent [first-weapon evidence](../guardian-first-weapon.json) records
that earlier grant.

[Arrival evidence](arrival.json) proves both City movie retirements, automatic
Tower Current24, an actor and over 60 seconds of fresh traffic, followed by
ordinary forward movement. C15 specifically reports Current24/state0 and later
requested0/state1. This proof does **not** substitute an unobserved C15state2.

Travel used guarded measured relocations and normal trigger-crossing input.
Bounded player vitality scaling/refresh was restored before the deliberate
death and reacquired after normal respawn. Combat used Luna fast/low, then
supervised guarded camera aiming and actual controller fire/melee. No enemy
health, mission sensor, completion counter or progression was written. Cinematic
skip/Continue inputs were ordinary controls. Player helpers stopped when the
cinematic changed ownership. Existing RPCS3 rendering artifacts remain.
