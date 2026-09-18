# 2026-09-18: Refinery raw3 presence witness

Trial F genuinely killed the first ten Refinery enemies with no deaths, but
stage1a remained stuck. The script required raw sensed field7=4 before accepting
2 as clear. Squad `4c63792c:1:24` (`sq_objective_fallen01a`) instead reported
1→3→2 without any raw4, while squad25 reported1→3→4→2.

The exact changed-state frame/timestamp/sequence receipt is in
[`refinery-f-presence.json`](devils-lair-20260918-evidence/refinery-f-presence.json).
F squad24: frame775/sequence1/raw1,1060/47/raw3,1623/155/raw2.
Squad25:775/1/raw1,1058/45/raw3,1097/64/raw4,1340/118/raw2.
The primary stream decoded without failures. The single failure in the
all-connection pass was an earlier connection2 batch294 (`too many sensed
records`), before the private squad state sequence. This is not a lost primary
raw4 report or a witness observed only before stage activation.

July27 hardware squad24 reported frame3167/1/raw1,4183/14/raw3,
4237/37/raw4,4403/81/raw2. Raw3 is thus also native, although this capture
includes the extra4. The earlier static producer finding remains bounded:
raw3/logical2 and raw4/logical3 are derived from distinct runtime flag outcomes;
no enum name such as alive, alert, or spawning has been recovered. See
[the producer receipt](2026-09-18-squad-sensed-state.md).

## Change and limits

Only Refinery encounter groups now accept raw3 **or** raw4 as a fresh presence
witness, followed by a newer raw2 to clear. This is mission policy supported by
F's actual combat and native raw3 reports, not recovered retail script code.
It changes no Walker/Sepiks gate, event ownership, phase/scene/epoch admission,
sequence watermark, initial-clear rejection, reused-group reset, or death
interruption rule. Reports while dead cannot establish a witness. A raw3 report
also reopens a saved completed group just as raw4 already did.

No cumulative kill threshold, timer, synthetic clear, or stored-state migration
was added. Old F's absent historical witness is not retroactively invented;
the parent will validate on a fresh G run.

## Validation

New exact-F sequence test fails with the old gate (`stage=1a want1b`) and passes
with the change. Additional tests reject pre-stage, wrong-scene, wrong-epoch,
stale, and during-death raw3 witnesses; each still requires a fresh admitted3
and later2. Walker3→2 remains incomplete. All existing Devils Lair game tests
pass in the isolated worktree. No live inputs or memory reads/writes were used
for this trace audit. Source hardware is the tracked July27 traffic pcap;
`d1-sensor-inspect -key 4c63792c -variant 1 -index 24 -native-field 7 -history`
provided structural decoding and explicit frame ordering.
