# Per-player interaction-object token state

October 3's [incident research](server-workaround-research.md) joins these target
tokens to native `+40` of the 58-byte client event2805 payload. All22 reports in
four captures fit descriptor80802f35. Dark Within, Warmind and Restoration now
use the typed `DecodeGhostInteractionReport` decoder. Target validation remains
caller-specific: the paired Dark Within path binds the exact authored token,
while the legacy same-character paths do not yet check it explicitly.

The [retained Dark Within deployment](../progress_logs/2026-10-26-visual-semantics/actors/interaction-target-retained002/proposal002.json)
qualifies `InteractionIncident.Target` as the authored interaction token for the
observed door console. The prompt, actual report and raised shutter are joined;
the token is separate from both reporter and initiating-player identities.
The separate [Spinmetal report](../progress_logs/2026-10-26-visual-semantics/actors/collectible-target-retained003/proposal003.json)
qualifies `CollectibleIncident.Target` in its own native namespace. Distinct
nodes share its authored component token, so it is not a unique node or actor
identity. These observational roles do not establish isolated token causality,
the remaining report fields, reward credit or the whole collectible claim policy.

Interaction feedback's `Revision` is an accepted interaction-state cache,
not a count of player actions. Native `00c8261c` accepts a strictly newer supplied
sensed entry before a strictly newer authority entry; `00c8273c` emits the cached
revision. Real interaction can change `Active` and increments a separate receipt
word. The supplied sensed bank's upstream origin remains unqualified. The
[source contract](../progress_logs/2026-10-26-visual-semantics/actors/interaction-revision056/proposal001.json)
clarifies the name without adding a Revision visual result.

Native Restoration's authoritative player schema `808022a5` includes a counted
u32 list at `root.2.3`: child `80800646` → `8080419a` → `80804345`, capacity 8.
The authoritative object stores the count at `+0x48` and inline elements at
`+0x4c`. Native Hash predicates test membership in this counted identifier list.
At the qualified Lair Refinery console, removing `1c450a3d` removes **Deploy
Ghost** and restoring the exact list restores it. Same-token controls leave
the prompt and complete received cache unchanged. All four publications use
ordinary authority reset with sensed state absent; other player fields, the
filter/controller and pose remain held. Root review 177 accepted this narrow
causal result in the [trial receipt](../progress_logs/2026-10-26-visual-semantics/actors/player-tokens-result002.json).
This does not establish a general permission grant or every token's consumer.

The same console also qualifies the separate F33 player-set operation. Holding
the authored Hash predicate first, appending `PlayerFilterPredicate` with
Include0 keeps **Deploy Ghost** visible; changing only its operation to Exclude1
removes the prompt, and restoring0 returns it. The full F4 reference, F12 token
provider, solo player candidate and pose remain held. Native `002867f4` includes
or removes matching IDs from the ordered set; exclusion does not enumerate a
complement. The disclosed two-predicate setup and its measured restoration are
separate from restoring the authored Hash-only original. Root review179 accepted
this scoped [causal result](../progress_logs/2026-10-26-visual-semantics/identity/filter-operation-result002.json);
it does not establish other predicate classes, multiplayer policy or completed
interaction behavior.

The separate `PlayerSensorReferenceFilterPredicate.Player` selects one referenced
player. At the same Lair console, the authored Hash predicate and appended
Player-reference Exclude 1 stay fixed: canonical null retains **Deploy Ghost**,
the exact owned `4786c0e0:12:5` reference removes it, and null restoration returns
it. Full F4/F12 state, token, owner and measured pose remain held. Root review 193
accepted this scoped [causal result](../progress_logs/2026-10-26-visual-semantics/actors/player-reference-result001.json).
Null follows an empty lookup/no-op path, not wildcard matching. The diagnostic
predicate is removed in separate authored-state cleanup; this does not establish
other references, multiplayer policy or interaction acceptance.

Holding that exact owned reference, changing only its predicate Operation from
Include 0 to Exclude 1 removes **Deploy Ghost**; restoring Include 0 returns it.
The same-value Include control leaves the prompt unchanged. Root review 199
accepted this separate [field result](../progress_logs/2026-10-26-visual-semantics/actors/player-reference-operation-result001.json)
with the Hash predicate, full F4/F12 state, owner and measured pose held. It does
not extend the shared Operation enum to other predicate classes or establish
interaction acceptance.

The separate `HashFilterPredicate.Hash` input is also qualified at this console.
With the complete player token list `[1c450a3d]` held, the authored Hash control
retains **Deploy Ghost**, scalar Hash 0 removes it, and exact original restoration
returns it. Root review 203 accepted this [field result](../progress_logs/2026-10-26-visual-semantics/actors/hash-filter-token-result001.json).
Native `0028696c→00158110→00158358` tests counted identifier equality; zero has
no special branch and is simply absent from this exact provider list. The raw
predicate operation, F4/F12 state, source, owner and measured pose remain held.
This does not establish wildcard/null semantics, other token meanings, an
Operation enum, permissions or interaction completion. Rendering artifacts and
tutorial animation are excluded from the prompt result.

The Volume predicate has its own evaluator at `00286d48`: Include with
`Inside=true` enumerates cached occupants, while Exclude directly removes
existing candidates whose membership equals `Inside`. Its kind58 reference
uses the alternate source triplet and a physical contact cache. An unresolved
reference is a no-op; a resolved volume without a physical handle instead
returns false membership. These are [source contracts](../progress_logs/2026-10-26-visual-semantics/actors/volume-filter058/proposal001.json);
separate Operation and Volume visual results remain pending.

The separate `VolumeFilterPredicate.Inside` is qualified at Crota's Abyss
landing volume. With Player Include 0 followed by Volume Exclude 1 held,
Inside false retains **Shielded**, true removes it, and false restores it.
Root review 218 accepted this [field result](../progress_logs/2026-10-26-visual-semantics/actors/volume-inside-result004.json).
Native candidate and contact conversions independently yield the same owned
comparison key throughout; unrelated raw contacts can vary. Inside selects
membership truth, then Exclude subtracts the selected candidate. Include false
does not enumerate a universal outside set. This verifies displayed status
inclusion for one initialized volume, not damage immunity or multiplayer
behavior. The disclosed checkpoint, full authored cleanup and earlier partial
003 remain separate.

The holder's separate `Filter` selector is also qualified at the same Abyss
recipient. With the full F33/F12 state and absent `Targets` held, the original
filter reference retains **Shielded**, canonical null removes it, and restoring
the reference returns it. Root review 221 accepted this
[field result](../progress_logs/2026-10-26-visual-semantics/actors/holder-filter-result001.json).
Native `00c11ef0` falls back to the direct collection when the reference is
null; an absent collection selects no targets. The four original 92-bit updates
hold reset false and differ only in `Filter`. This tests displayed target
inclusion, with full authored cleanup, rather than damage protection or a
direct-target collection variant.

The separate `HolderSensorState.Targets` selector is qualified with canonical
null `Filter` held. The typed player collection, absent collection and restored
player collection show **Shielded**, remove it and restore it on the owned solo
player. Root review 225 accepted this
[field result](../progress_logs/2026-10-26-visual-semantics/equipment/eq-holder-targets-001-result.json).
The result covers the Targets union at this recipient; it does not independently
validate the AllPlayers name, multiplayer completeness or damage immunity. Full
F33/F12 state and the measured pose hold; separate cleanup restores the authored
holder. The B scene-rendering artifact is excluded.

`PlayerEffectFilterPredicate.Identifier` is also qualified at this recipient.
With the original Player/Volume prefix and a fixed appended Exclude predicate,
Identifier `0 → e40065e2 → 0` shows **Shielded**, removes it and restores it.
Root review 226 accepted the
[sealed field result](../progress_logs/2026-10-26-visual-semantics/actors/effect-identifier-result001.json).
Every complete owned eligible-component read contains `e40065e2` and excludes
zero. Independent Darkness sources, F24/F12 state and measured pose hold.
Appending the third predicate is disclosed setup; exact original two-predicate
cleanup is separate. This verifies matching selection, with no wildcard-zero,
Operation, effect-activation, immunity or multiplayer claim.

The separate `PlayerEffectFilterPredicate.Operation` input is now qualified
with Identifier `e40065e2` fixed. Include 0, Exclude 1 and Include 0 retain,
remove and restore the owned **Shielded** label while the original prefix and
independent Darkness source hold. [Root review 231](../progress_logs/2026-10-26-visual-semantics/actors/effect-operation-root-independent-review001.json)
accepted this [field result](../progress_logs/2026-10-26-visual-semantics/actors/effect-operation-result001.json).
The appended predicate is disclosed setup; exact original cleanup is separate.
This does not promote the shared Operation enum, other predicate types or new
Identifier/count semantics. The 40 qualified native sets and 50 post-baseline
pose brackets hold; NPC/radar and rendering changes are excluded.

The observed eligible ID removed and recreated with the label is `0d3c3fb0`
(source `80aabb23`); `74692c52` (source `8108e13b`) remains eligible. This
supersedes the earlier planning prediction that `74692c52` itself would
disappear. Its persistence does not disprove the installed modifier's historical
shielding association; a parent/grant relationship remains unqualified. The
[ID correction](../progress_logs/2026-10-26-visual-semantics/actors/effect-identifier-observed-ID-correction001.json)
preserves those distinct evidence levels. Scene/weapon artifacts and tutorial
animation are excluded from the label result.

`00158110` takes a native player row, distinct from the transform row. The
owned player mapping, CharacterKey and full unit handle join its source to
the exact F12 resource; provider `+0x180` contains the copied identifier list.
The [receiver-class correction](../progress_logs/2026-10-26-visual-semantics/actors/player-tokens-provider-source-correction003.json)
preserves the earlier wrong-receiver refusal. A valid resource handle alone
does not qualify the receiver class.

| Token | World object | Mission slot reference |
| --- | --- | --- |
| `6607d3fa` | `d7f68da0:4:52`, ship `obj_placement_m0_5_o1._object` | `1200a031:61:40` |
| `de0933db` | `d7f68da0:4:53`, network `obj_placement_m0_5_o2._object` | `1200a031:61:41` |

Both tokens occur at descriptor `+0x34` in their world object configuration and
mission slot-reference configuration. Exact tags, byte offsets, and source
hashes are preserved in
[`restoration-object-tokens.json`](../progress_logs/mission-player-state-20260917-evidence/restoration-object-tokens.json).
Token resolution must preserve scenario and placement scope, just like sensor
resolution; this does not justify one global registry for all activities.

After the ship scan, native main frame 2840 publishes `[de0933db]` to player
`4786c0e0:12:5`; world frame 2851 publishes the same list to
`eaaf16e2:12:0`. The corresponding earlier rows 2646/2654 carry an empty list.
All other decoded fields are unchanged within each stream. Main `root.4=0`
and world `root.4=-1`, so copying the entire main record into the world stream
would change unrelated state. The owner key also requires live identity
projection. These are per-player state updates, not an account unlock grant.

Trial J's main stream received the network token, while the inspected world
stream retained an empty list. Adding the missing mirrored state is an
experiment pending live confirmation; no successful fix is claimed here.

Static schema provenance: local `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
matching `output_sha256` in
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`
(TLS CA bundle only). Native wire provenance:
`captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`.


## Warmind lifecycle and reverse-order projection

Primary role1 uses `4786c0e0:12:5` for the owned player; primary rows also
contain unassigned slots 6–20. Public world roles2/3/4 use `eaaf16e2:12:0`.
Native player-token lifecycle (frame/body-byte count):

| Transition | Primary | World mirror | Tokens |
| --- | --- | --- | --- |
| Sparrow target | 55224/750 | role2 55228/51, later role3 55696/51 | `eaa339a4` |
| Sparrow complete | 55813/1030 | role3 55821/47 | empty |
| Both amplifiers | 56706/1139 | role4 56718/55 | `c9a2ca78,9742d95d` |
| First native scan | 57291/1184 | role4 57303/67 | `c9a2ca78` |
| Second native scan | 57910/1097 | role4 57915/63 | empty |
| Terminal target | 57976/766 | role4 57983/67 | `9df3a02e` |
| Terminal complete | 59164/702 | none in inspected post-terminal window | empty |

`9df3a02e` matches terminal `85639451:4:47`, config `80cb8a87`, and mission
alias `79d97fdd:61:49`, config `80cc3ae6`, at each descriptor+0x34.
The terminal target's 766-byte primary row is distinct from its same-frame
36-byte row; including one does not include the other. There is no observed
world clear row to invent after private Terrestrial ownership. Full token
changes through mission completion are in
[`warmind-lifecycle.json`](../progress_logs/mission-player-state-20260917-evidence/warmind-lifecycle.json).

Coast-first completion must retain ship token `9742d95d`; replacing only the
waypoint list while retaining native first-scan player token `c9a2ca78` would
leave the already-scanned coast object in player state. The reusable
`replacePlayerObjectTokens` helper changes only the counted token-list span,
using structural metadata to account for the preceding variable array. It
preserves owner identity and stream-specific fields. It accepts authoritative
updates only and rejects initial records with sensed observations, whose
separate envelope is outside this helper. Live C03 identity projection belongs
to the shared outgoing-state path; captured owner keys are not authoritative.

The adapter now publishes the amplifier and terminal rows above. Remaining
amplifier tokens and objective markers derive from owned scan state, while
object lifecycle updates follow the actual scanned endpoint. Tests compare
native primary/world bodies and reverse-order replacements. Sparrow world
mirrors remain omitted; live Sparrow completion worked without them. Its
role3 target update belongs to later Mothyards admission, not initial mission
startup before that stream exists. Live causality remains separate evidence.

## Restoration after the network interaction

Native role2 `3273/63` clears the world player's network-object token,
mirroring primary `3265/1070`. Native role2 `3403/107` contains exactly two
named records: network object `d7f68da0:4:53` keeps generation1/enabled=true,
with `8080279a` fields6/7/8=`[3,0,0.0]`; map marker `d7f68da0:4:2` changes
to generation6/disabled. The preceding selected network-object records were
3268 (`[1,0,0.1]`) and3311 (`[2,0,1.0]`). Field6=3 is an observed value,
not a proven “complete” enum. Preserve native command order: player clear
with network completion, final object/map-marker row after primary3325's
warp-drive objective publication. No live effect is asserted here.

Dock primary4158/1116 adds token `243999a0`, and5138/1108 clears it; both
were already projected. This token matches the family61 mission alias
`1200a031:61:46` named `obj_m0_5_loot._squad` in config `80cc3a28` at0x17c.
Therefore the token list is not restricted to family4 interaction terminals;
squad-target aliases also occur, and the client consumer semantics remain
unresolved. Dock `o_ultra_audio` activation4098 and deactivation4103 were
already projected; no additional named family4 lifecycle was found there
through mission results. Earlier map-marker pulses and an unrelated thorium
resource activation are not grounds for wholesale replay.

Compact audit:
[`restoration-post-network.json`](../progress_logs/mission-player-state-20260917-evidence/restoration-post-network.json).
`TestRestorationNativeNetworkWorldPlayerClear` and
`TestRestorationNativeNetworkFinalObjectState` validate the exact native records
independently of mission effect wiring.


## Ship-to-network sequence-start gap after negative trial K

K still failed the second interaction despite the mirrored token update;
the token omission is not established as the cause. A complete native scan
through frame3265 found no later ship-object52 update after2873, nor a later
cage0 update after2843. There is no missing ship triplet3 in this interval.

Primary2832/82 was omitted: it changes network objective `1200a031:32:4`
field0 to raw3/decoded2 and starts sequences `0de80b0d:5:7` (`seq_d_o2_s02`)
and `:5:9` (`seq_d_o2_s04`). Both sequence records carry first field1292,
second byte0, empty arguments and empty source reference. Native outer S05
clock is1293; similarly2652's sequence value1017 accompanies outer1018. The
first sequence field is consistent with an activation clock, not a state enum.
Sequence9 later receives `[-1,255]` in already-projected3265. Its omitted
start is a scoped state gap, with live causality pending. The fourth2832
record is a captured scoreboard and remains excluded by the mission filter.

Native2642→2840 spans about30.5s, and2823/2873 occur about27.57s/35.58s
after2642. Immediate command projection collapsed this spacing. Trial L still
failed after adding the omitted state; trial M succeeded with the owned ship
scan split into persisted lifecycle stages at28/30/36s. This establishes a
timing dependency for that trial, not that every native inter-packet delay is
required. See the Restoration progress log and durable M interaction evidence.

Concrete sequence-consumer RE independently establishes that field0 controls
elapsed playback and can reject expired starts. Newly emitted Restoration and
Warmind sequence effects now preserve their native one-tick activation age
against the final outgoing S05 clock. Catalog schema checks limit this to
family5/808029a1; older retained starts, stopped sequences, markers, arguments,
references, and admission snapshots remain unchanged. This repair does not
restart sequences whose marker was already applied.
Exact normalized fields and interval limits are in
[`restoration-sequence-gap.json`](../progress_logs/mission-player-state-20260917-evidence/restoration-sequence-gap.json).

## Generated sequence publication clocks (September 29)

The generated scripted primary publisher now resolves new sequence activation
against its final world publication sample, with a sparse gameplay clock in the
same application stage. A five-capture survey found32 new activations, all with
prior stopped authority and StartTick one tick before the containing S05; several
controllers share that sample. Updates with the same marker and no restart retain their start; a marker change
or explicit restart establishes a new sample. Whole-write retry and replacement
baselines preserve the typed state used by the transmitted records. All8,044 full
family5 records surveyed set authority reset; that full-state envelope is separate
from deciding whether playback restarts.

The independent Dark Within controller stage is byte-exact from the preceding
Playing authority and a declared pending controller stage. The complete Started
handler window still has later-objective/timer scheduling gaps and an unresolved
dispatch clock. Guardian/City integration is also open. See the
[scripted checkpoint](../captures/ps3/analysis/peer-parity-20260929/startup-scripted-checkpoint.json)
and [detailed scope](../progress_logs/2026-09-29-startup-publication-stages.md).

Same-world manager reinitialization now retains cumulative gameplay time through
an explicit pause/resume segment. Initial samples the application tick before its
publication; Playing resumes at its publication. Ordered whole-write receipts
prevent late old-segment samples from changing the newer offset. Actual Lair
checkpoint reset/resume preserves the scoreboard world and metadata through scene
reconstruction, frozen retry and typed statistics merge. The independent audit
chains both July 28 reinitializations and separately checks July 30: nine original
clock/reference fields and three complete sparse scoreboard records match at
declared simulation dispatch ticks. Full checkpoint windows remain unproved.
Guardian outro reward deltas omit the clock; they do not establish a generic
cinematic pause policy. See the
[pause checkpoint](../captures/ps3/analysis/peer-parity-20260929/gameplay-clock-pause-checkpoint.json)
and [clock evidence](../captures/ps3/analysis/peer-parity-20260929/gameplay-clock-lifecycle-evidence.json).

## Warmind amplifier closure stages

An audit after trial I's first amplifier succeeded but second prompt did not
produce another interaction found missing scoped world updates. Current effects
selected role4 ship57293/147 and coast57911/147, but omitted the following
object/cage closure rows. Times are relative to that endpoint's first world row.

| Endpoint | Initial row | Object/cage dynamic update | Cage disabled | Final object/cage update |
| --- | --- | --- | --- | --- |
| ship object44, cage1 |57293/147|57344/147 at+8.989s|57349/69 at+9.989s|57357/147 at+10.990s|
| coast object43, cage0 |57911/147|57973/147 at+9.007s|57981/69 at+9.811s|57991/147 at+10.803s|

All keys are `96268dc5`, family4. Object43/44 remains generation1/enabled
throughout; its dynamic schema `8080279a` fields6/7/8 change
`[1,0,0.1] → [2,0,1.0] → [3,0,0.0]`. Cage0/1 starts generation1/enabled
with triplet `[0,0,0]`; the first closure row changes its triplet to `[1,0,1]`,
then it becomes generation2/disabled and finally generation3/disabled.
The cage's triplet remains `[1,0,1]` in both disabled records. Every other bit
is unchanged in consecutive records of the same sensor, including object
filter references `96268dc5:33:61` (coast) and`:33:62` (ship).

No additional relevant object43/44 or cage0/1 rows occur in frames57000..58000.
All primary family5 sequence rows in this interval were already selected;
there is no analogous missing primary sequence row in this window. Resource
chest and thorium records are unrelated and are not candidates for replay.

Persisted endpoint-specific stages near9/10/11 seconds are a bounded trial
candidate consistent with both native runs. The packet timings do not prove
a universal duration or exclude a client-dependent prerequisite. No live
causality is claimed before that trial, and no state enum names are inferred
from the opaque triplet values. Evidence and exact timestamps:
[`warmind-amplifier-closure.json`](../progress_logs/mission-player-state-20260917-evidence/warmind-amplifier-closure.json).


## Warmind pipe-room door and terminal

The private scene binds `sq_fallen_piperoom01a` to `85639451:1:11`.
Native primary C06 frame58476 reports raw sensed field7=4 (sequence13),
then frame58514 reports2 (sequence18). Door `85639451:4:0`
(`o_basement_door01`) changes in primary58520/85, 0.478s after that clear:
generation1/enabled remains unchanged; dynamic `8080279a` fields6/7/8
change `[0,0,0] → [1,0,1]`. Squad12 is still state3 at58519 and reports2
only at58541, after the door update.

The implemented mission annotation opens this door once after the named
squad11's witnessed4→2 transition during `infiltrate_skywatch`, on the owned
primary role and with increasing sequence numbers. Its witness and emitted
command persist across reopening. This is a capture-supported mission policy,
not a recovered native script predicate. No squad12 condition, kill counter,
or meaning for optional squad field3 is inferred. The effect filters out the
captured scoreboard and retains only the door record.

The next terminal47 has no omitted amplifier-like cage closure at deployment:
its generation1/enabled `[0,0,0]` initial state persists until60661/100 changes
it to `[1,0,1]`, already selected by destroy-array. Array48 has an omitted
preparatory row58434/94 (`[1,0,0] → [2,1,0]`); whether that matters before
the selected final `[3,1,1]` at60654/114 is unresolved. No extra array row is
added on that evidence alone. Primary59104/73 stops dialog15 and starts
music23 with argument1 before the terminal interaction; selected59228/402
later retains that activation clock and changes argument to3. This missing
music start is not interpreted as a door or combat prerequisite.

Exact source rows and observed ordering are in
[`warmind-piperoom-terminal.json`](../progress_logs/mission-player-state-20260917-evidence/warmind-piperoom-terminal.json).

The October 3 [cross-capture object audit](combat-checkpoint-protocol.md)
shows the same triplet layout advancing its first integer through71, including
repeated identical float values and repeated fractional-value cycles. This
supports command/revision semantics over a small door-state enum. The native
consumer and the second integer's meaning remain unresolved.

### Pending publication and recipient disconnects

Frozen mission publications wait on the recipient connection lifetime as well
as the initiating operation. This matters for shared deadlines and fireteam
publications, whose operation can outlive one recipient. A disconnected
recipient returns `net.ErrClosed` and releases the activity serializer; it does
not acknowledge the queued bytes or discard the retained publication plan.
Validated replacement admission rebases pending batches onto its new writer.
The ordinary response writer already follows the same cancellation rule.
