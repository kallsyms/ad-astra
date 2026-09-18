# 2026-09-18: Refinery reused-squad sequence audit

Read-only review of current main9224b59 found no justified watermark/generation
change. Native reused sensors continue their sequences within the same scene
lifetime; they do not restart at1 when actor generation or squad demand changes.
The current `resetWitnesses` preserves that watermark and clears population
witnesses, consistent with the observed reuse. New scene/checkpoint epochs are
separately scoped and are outside this within-lifetime conclusion.

Source: July27 primary connection1, tracked
`captures/ps3/traffic/20260727-105633/traffic.pcap`. Fresh decoding through
`d1-sensor-inspect -conn 1 -key 4c63792c -variant 1 -history` accepted all5487
C06 batches without failure and matched4209 squad records. Compact evidence:
`progress_logs/devils-lair-20260918-evidence/refinery-reuse-sequences.json`.
The table uses changed-record history; unchanged sparse repeats are omitted by
the tool. There is no claim here of a fresh complete-state reconstruction.

All keys below are `4c63792c:1:<index>`. `f/s` means native frame/sequence.

| Stage/group | Before reuse f/s | First after reuse f/s | Fresh positive field3 with state3/4 f/s | Subsequent clear f/s |
| --- | --- | --- | --- | --- |
|3c /27 fallen01d|4962/79|7021/80|7071/118: count1/state3|7245/158|
|3c /32 fallen01e|4912/66|7027/67|7126/111: count1/state4|7212/133|
|3d /40 fallen02d|5986/139|7208/140|7265/163: count1/state4|7437/213|
|3d /41 fallen02e|5929/117|7212/118|7347/165: count1/state4|7479/226|
|3e /42 fallen03a|6821/112|7447/113|7522/152: count1/state4|none before leaving Refinery|
|3e /43 fallen03b|6989/148|7447/149|7491/170: count1/state3|none before leaving Refinery|
|3e /44 fallen03c|3183/3 (idle)|7489/4|7548/36: count1/state4|8378/256|

Sparse zero handling matters:27 at7245/157 supplies count0/state4, then
7245/158 supplies state2 without count.40 supplies count0 at7415/211 before
7437/213's sparse clear.44 supplies count0 at8373/255 before8378/256's sparse
clear. The current JS retains those explicit zeros. No decreasing sequences
were found in these seven groups' decoded changed-record histories.

## Authority generation versus sensed sequence

- Stage3c uses native7019/7025/7029/7040. Its eight fixed actor records
  (family2 indices28–31,33–36) carry actor generation2, versus generation1 in1c.
  The existing `TestDevilsLairProjectionNativeAuthority` checks all eight, with
  structurally stripped sensed state. This is not a sensed squad-sequence reset.
- Stage3d uses7205: squads40/41 field3 vectors change[1,3]→[2,6]. Stage3e's7445
  changes42/43[2,1]→[4,2];7485 activates44 with[0,2,2]. No field5 reset is
  supplied in those deltas. Current projection rows preserve these exact native
  vectors and routing/seed fields; this audit does not rename them as a new
  absolute population or generation counter.
- The game stage table intentionally gates3e on44. Native42/43 do not produce
  a clear before the barrier completion at8391. Requiring all three would be an
  unsupported stricter gate; current code already avoids it.

The input adapter preserves each decoded `r.Sequence` in both its event ID and
payload and adds `memberCount` only when field3 is present. JS records the
watermark for admitted named groups outside their current stage, then resets
witness/count on reuse. Each audited native reactivation subsequently provides
an explicit positive count in a state3/4 report, satisfying the current fresh
population requirement. No live-source edit or policy relaxation is needed.

Limits: this does not prove retail subwave predicates/timing; native activations
overlap more than the intentionally serial server policy. It does not establish
that every future client execution emits the same sparse field combinations.
A live missing positive report should be diagnosed from that trace rather than
by dropping the population/epoch/death safeguards.

No new ELF analysis, executable patch, code change, or live control occurred.
The existing authority decoder provenance is retained in the projection fixture
manifest and prior Refinery population notes.
