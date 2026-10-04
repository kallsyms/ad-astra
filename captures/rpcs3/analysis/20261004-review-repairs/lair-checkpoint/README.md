# Solo Lair checkpoint with shared Tower enabled

The final October 4 repair candidate passes an actual Refinery checkpoint
cycle with `-shared-tower` enabled. See [proof](proof.json), the exact
[start script](start.sh), and [fixture provenance](preflight.json). This checks
that the unrelated Tower configuration no longer disables solo strike recovery.
It is not a multiplayer strike or full-strike completion claim.

An actual held Ghost interaction activated wave1a. A supervised rifle burst
produced owned precision/primary kill1354. Player assistance was stopped and
original65/65/85/85 limits restored before actual enemy death1439. The visible
0:03 countdown became **The Darkness Consumed You / Restarting From Last
Checkpoint**, then playable Refinery entry. No Square or other respawn input
was sent during that cycle, and no ordinary respawn incident was received.

Complete native C15 decoding finds coalesced Extra2/Goal2 at1464. Goal advances
3→0 while Extra separately advances3→4→0. Both retained start ticks happen to
be9163 and the Goal reference byte is1; this trial does not establish unequal
ticks or another reference value. Source19 C20/C19, S18 and Current152 accompany
the reload. [The native results](native-decoded.json) and
[authority/mask chronology](checkpoint-wire.json) keep full decoding separate
from the existing reader's explicitly partial authority prefix.

Persisted checkpoint retry252 changes sceneEpoch1→2 and returns to barrier with
one kill, one primary, one precision and one death. The player owner changes
1945862856→1727758410, with original limits. After a second real Ghost
interaction at revision287, two groups contain ten fresh enemy owners, none
reused from before the reset. [Ownership evidence](ownership-and-assistance.json)
records the empty intermediate groups too. Membership alone does not establish
life; `fresh-enemies.png` visibly shows attacking enemies.

A second unassisted death occurred during the final observation/teardown.
The final DB retains two deaths and another automatic reset to epoch3. Only
the first complete visual countdown/recovered-player cycle and subsequent fresh
enemy check are claimed. [Filtered DB evidence](db-evidence.json) preserves
both deaths and resets; it does not discard the later event to improve the result.

The [22-row extract](wire.jsonl) retains unchanged selected-account bodies with
routing-token prefixes and outer contexts zeroed. It excludes authentication,
main, SignOn and Demonware traffic. Full and compact independent native combat,
C06 and C15 results agree, with no decoder failures. The existing offline audit
can recheck combat candidates and complete C15 phases:

```sh
python3 tools/audit_combat_checkpoint.py \
  --elf .d1/ps3-capture/EBOOT.1.24.elf \
  --output .d1/lair-checkpoint-recheck.json \
  captures/rpcs3/analysis/20261004-review-repairs/lair-checkpoint/wire.jsonl
```

Travel used measured guarded relocation and normal trigger/interaction inputs;
combat used bounded player vitality, supervised camera aiming and actual rifle
fire. An early visual-driver kill claim had no wire/DB credit and was rejected.
No enemy health, mission sensor, counter or progression was written. The source
and binary are the same final candidate used by the adjacent Guardian proof.
Earlier AC/AD full-strike/checkpoint evidence retains its original source and
scope. Existing rendering artifacts and unrecovered broader party/boss policies
remain separate limits.
