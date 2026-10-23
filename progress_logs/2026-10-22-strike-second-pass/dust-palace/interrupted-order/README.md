# Dust Palace: retirement during a pending checkpoint

This additive review repairs a distinct order missed by the initial accepted
tests. A required Flayer can report its current published generation retired at
body0 **after** a classified checkpoint proposal holds gameplay. The selected
core accepts that native C06, but the interrupted script intentionally rejects
ordinary actor updates. The former post-input qualifier required a changed JS
sequence and therefore missed the retirement. The original accepted result and
its archive/cleanup receipt remain unchanged.

| Order | Before | Final result |
| --- | --- | --- |
| Pending proposal → native Solar retirement → cancel → duplicate report → Resume/Started | Core accepts G1/sequence30046; JS retains living sequence30043/body13. Solar stays unavailable at G1. Living twin passes. | The first resume renews only unavailable Solar to G2. Earned Arc, living Void, F1 parent and cue2 age are preserved. |
| Same held retirement → Resume/Started before explicit cancellation | The first shared candidate still lost proof at Dust's old `interrupted` guard. Retired twin fails; living twin passes. | Save the durable intent during an exact modern pending proposal before common reset clears proof. Existing projector still gates current publication/readiness and Started. |
| Same packet: accepted body0/nonretired then retired/body omitted | A final-core-sequence-only collector would drop the earlier body delta. | Merge both committed record/index occurrences in packet order, within the same generation. Held active actor and kill/phase state do not change. |
| G1 recovery published G2 → G2 retires during a second hold | The old G1 request may remain issued because held active actor ACK did not run. | Independently published G2 proof supersedes that exact-life guard. Repeated reset does not create a third renewal of the same proof. |

[The intake summary](intake-summary.json), [complete initial output](intake.jsonl.gz)
and full [living](writer-retired-false.json.gz)/[retired](writer-retired-true.json.gz)
writer exports preserve the original failure. An exact duplicate did not replay
the core's accepted state. A generated fresh later retired getter alone still
left G1; another resume then renewed G2. That intervention is not a guarantee
that the client retransmits an unchanged retirement and is unnecessary after
the repair.

The [shared mechanism and consumer contract](../../shared-actor-availability/README.md)
centralize strict published-life qualification and passive storage. Dust opts in
only its three ordinary Flayers. The accessor keeps old independently qualified
journals as a fallback, while newer passive living or new-generation proof wins.
Dust stops producing new legacy retirement receipts; its existing ACK and saved
receipt handler remain. Passive input never grants kills, advances phase or
changes active actor admission. Taken, music, VO, counts and native delays are
unchanged.

The classified proposal uses the existing modern checkpoint event contract.
Actor data goes through native-schema decoding, whole-batch core admission,
the existing committed collector, registered script/projector and selected
writer. `checkpoint_session.go` explicitly leaves ordinary C06 handling active
during its countdown. F2 schema `808005d9` has a mandatory retirement bit; the
review's proposed absent-retirement packet was disproved and caused no parser
change. No packet-loss or native retransmission assumption supplies the fix.

[Final validation](validation.json) passes **139 tests/subtests across 32
top-level tests**, plus both package results, and a plain production server build.
The [complete final cohort](candidate-v4.jsonl.gz) includes the original accepted
Dust/Taken, gate, checkpoint, frozen-writer, twice-C03, fresh terminal and
rewards/Results regressions, plus the new passive/sparse/scope/legacy checks.
The final [living](candidate-writer-retired-false.json.gz) and
[retired](candidate-writer-retired-true.json.gz) exports retain complete output.

Two discriminating controls remain separate. [Removing passive opt-in](passive-omission-receipt.json)
while the weaker new legacy producer stays disabled passes the living branch
and fails the retired branch, then restores the source exactly. The
[old Dust guard control](resume-before-cancel-counterexample.jsonl.gz) likewise
passes living and fails direct-resume retirement. Staged generations, a foreign
join and unrelated failed output cannot manufacture passive proof or recovery.
The unrelated-output test checks its retained frozen write directly; it does
not assume an input must error when that manual write has no game outbox item.

[Final source pins](final-source-pins.json) agree with the current review tree and
the full **3,804-file** tested manifest. The [new NAS archive receipt](snapshot-receipt.json)
pins the additive source archive and final build. The shared seven files remain
identical to the released successor. Independent read-only review approved the
mechanism and final Dust guard; root owns other consumer integrations and the
coherent full suite. Owned source/go-tmp remain until follow-up acceptance and
actual extraction/hash verification. No RPCS3, commit or push was used.
