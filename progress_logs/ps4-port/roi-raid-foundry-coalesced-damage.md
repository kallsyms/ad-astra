# Foundry coalesced native damage, 2026-12-02

The solo PS4 build 56578 trial legitimately charged all three Foundry stations
four times and depleted the original selective shield. The first ordinary
health decrease and a later report reached the frozen server's activity
journal. Several native decreases between them were present on the wire only.

| Original inbound frame | F2:50 sequence | Native body code | Siblings in original C06 | Frozen server result |
| --- | ---: | ---: | --- | --- |
| 4303 | 152 | 14 | F1:49 | Damage committed at revision 122 |
| 6181 | 153 | 13 | F2:56 and Guardian F12:4 | Guardian sequence 119 committed |
| 6669 | 159 | 12 | Guardian F12:4 | Guardian sequence 170 committed |
| 7482 | 167 | 11 | F2:66 and Guardian F12:4 | Guardian sequence 238 committed |
| 7977 | 177 | 10 | Guardian F12:4 | Boss damage absent from journal |
| 8708 | 178 | 9 | F1:52 | Damage committed at revision 480 |
| 9391 | 186 | 8 | F2:58 and Guardian F12:4 | Guardian sequence 434 committed |
| 9738 | 187 | 7 | F2:56 and Guardian F12:4 | Guardian sequence 460 committed |

The activity stayed in Current 168 and load epoch zero. The original C06 at
frame 176 acknowledged F2:50 generation one. Frame 3589, sequence 113 explicitly
reported shield zero. Each health delta above explicitly supplied fields 6, 8,
10 and 11. Field 10 reported a living allocation and field 0 was omitted after
that native acknowledgement. The presence of a player sibling, rather than the
boss record's index or an activity lease change, distinguished the lost inputs.

The PS4 selected-account boundary strips the extra native F12 assignment word
from the normalized request body and retains the original occurrence as
request-bound decoder metadata. The destination commit reads the normalized
format. Raid gameplay wrongly reread the same body as raw Orbis and discarded
mixed batches on decode failure. The raid binder and five encounter consumers
now use `decodeSelectedSense` to preserve the same record positions, native F2
fields and authenticated F12 metadata. Campaign and Wretched already decode the
normalized format. No change to actor generation, freshness or ownership
admission is needed.

`v2/internal/bap/roi_raid_foundry_damage_ingress_test.go` embeds only the original
schema bodies at frames 4303, 6181 and 6669. It removes the outer selected-account
envelope and asserts the original record indexes, sparse boss fields, sequences
and native Guardian assignment. The previous implementation fails at frame
6181. The shared implementation passes that regression and the raid suites.

A detached replay from the earlier immutable body-14 backup wrote the original
body 13 and 12 to the frozen script's journal at revisions 126 and 129. An
independent read-only backup of the active journal at revision 572 preserved the
already-committed body 9. On a private copy, the same native path then committed
original body 8 and 7 at revisions 575 and 578. Both replays ran the original
Orbis normalization, ordinary destination feedback and frozen gameplay reducer.
The actual live trial continued independently. These replays establish the
source of the missed decrements and preserve a reproducible terminal cutover
process once the original console produces the retreat-threshold getter.

## 2026-12-02 native retreat threshold and verified continuation

The original server committed standalone body 4 at revision 625 and standalone
body 3 at revision 670. Ordinary sniper fire then produced original frame 13417,
sequence 192, with living body code 2 and sibling Guardian F12 sequence 640.
The frozen server committed the Guardian and retained boss health at body 3.
The actual original body code 2 corresponds to 0.10714285714285714 and crosses
the Foundry retreat threshold while the actor is still alive.

A consistent read-only backup at revision 750 retained all existing gameplay
events. The private detached replay checked the original C03 against the
durable shield admission, read the original F2 generation acknowledgement and
current native player evidence, and processed the unchanged original frame 13417
through normalized admission and the original gameplay reducer. It committed
`roi.boss.damage` at revision 753, delivered retreat at 754 and delivered the
objective completion write arming source F29:222 at 755. The detached writer
completed both real protocol projections and emptied its outbox. Its output
was not delivered to the original client, which continued its existing trial.

The audited archive has 1,073 receipts, no pending commands, no raid award,
twelve existing station attributions and the current living-boss shield and
damage evidence. SQLite integrity and the copied archive hash passed. A separate
disposable copy opened the actual private manifest with the production store,
retained the original instance, armed the fresh native F29:222 and accepted an
encoded owned exit C12 into the Nest travel state. That final check exercised
the staged server adapter offline. Native movement through the fresh exit and
Nest combat remain separate milestones.
