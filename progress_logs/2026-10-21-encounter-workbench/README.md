# Iron Line offline evaluation workbench — 2026-10-21

Built a capture-grounded baseline for the proposed reconstruction/evaluation
loop. Future model evaluations use **GPT-6.1-Sol only**. This pass builds and
exercises the evaluator; it does not run another model trial or change serving
mission policy.

Open [the standalone comparison](index.html) for synchronized retail/candidate
controller lanes, positive versus zero-demand markers, input-linked candidate
evidence, presentation filtering, and the comparison table. Video A and B have
separate links and clocks. No capture-to-video temporal registration is claimed.

## Independent reference and scope

Original hardware recording:
`captures/ps3/traffic/20260730-222358/traffic.pcap`, SHA-256
`e01a0b16e1514e08bcdc49bf2489ea6610de65557fa6676a0ce5e2476277428a`.
Corrected BAP decryption SHA-256:
`34c0ed6b95161003f9125a467bb09faee10e79b7df38c8c731b3077ebc02b35c`.
This matches the earlier presentation review's pinned derivative. Recreate it
with `tools/ps3_decrypt_capture.py`, the same run's `https_flows.jsonl`, and
`--skip-demonware`. Decryption requires `cryptography`; keep generated sensitive
session material ignored. The old checked-in derivative is not substituted.

Ordinary Garden's Spire: activity `53ad8480`, type `648999f4`, scenario
`80d00058`, primary connection 24, Iron Line registry `db9e22b4`, scene 72.
The bounded reference covers frames 56734–58265. It contains 101 changed/initial
F1/F5 authority observations. Native schema extraction checks the complete F1
record extent, including its sensed-state tail; absent optional fields retain
their previous values. First observed state remains explicitly censored.

Replay begins at frame 57203, where retail requests wave 2. The input fixture
documents the premise that earlier mission objectives and the opening ambush
were earned. It restores that state and runs 510 original C06 packets through
the real Goja mission host, production squad generation/sequence admission,
sparse feedback mapping, mission effects and authority merge. Candidate quotas
come from candidate policy, **never the retail reference**. Native squad
consumption is not relabelled as an actor death.

There is no client or full session simulation. Only F1 feedback is dispatched;
other feedback, C12 incidents, fixed-actor death proofs, navigation, delayed
publication, resource leases and full mission completion remain outside this
prototype. F5 output is displayed, but native playback age and audible onset
are not scored. The startup initializer is not replayed. This is a declared
cutoff/domain experiment, not a claim of full wire or gameplay parity.

## Baseline findings

Serving revision `d93b5ec744ffb6f552d15bb2ca24fda57c712979`, with local
research/tooling work present. The source manifest pins relevant implementation
and tool files; the candidate result also records script/capability hashes.

| Controller | Retail request | Current candidate | Finding |
|---|---|---|---|
| `sq_wave_2_a` | `[2,2]` | `[2,2]` | Counts agree; cutoff imposes timing. |
| `sq_wave_2_b` | `[1,3]` | `[1,2]` | One fewer requested member. |
| `sq_wave_3_a` | `[2,2]` | `[2,2]` | Candidate requests 3.947 seconds earlier. |
| `sq_wave_3_b` | `[1,1,2]` | `[1,2,2]` | One extra requested member; same early phase. |
| `sq_miniboss` | `[1]` | `[1]` | Candidate requests 98.353 seconds earlier. |
| `sq_miniboss_backup` | `[1,1]` | `[1,1]` | Same premature grouping with wave 3. |
| `sq_miniboss_backup2` | No positive request in scope | `[1,1,1]` | Unobserved additional request. |

Retail wave 3 and miniboss requests are separated by 94.406 seconds in this
run. This is **not a recovered fixed delay**. Candidate command causality is
inspectable, but the exact retail producer still needs investigation against
preceding client events and native predicates.

At the last input the candidate remains in `ambush-3`: `sq_wave_3_b` and
`sq_miniboss_backup2` have not cleared. The former asks for more than the retail
feedback consumes; the latter has no corresponding positive retail activation.
This demonstrates a useful offline incompatibility. It does not prove the live
server universally deadlocks: its differently spawned enemies might supply
different feedback. No production count, timing or gate policy was changed.

## Reproduce

```sh
python3 tools/encounter_workbench.py extract-spire \
  --input /path/to/corrected/decrypted_bap.jsonl \
  --original-pcap captures/ps3/traffic/20260730-222358/traffic.pcap \
  --out /tmp/spire-workbench

go run ./v2/cmd/encounter-replay \
  -input /tmp/spire-workbench/replay.json > /tmp/spire-workbench/candidate.json

python3 tools/encounter_workbench.py compare \
  --reference /tmp/spire-workbench/retail.json \
  --candidate /tmp/spire-workbench/candidate.json \
  --out /tmp/spire-workbench
```

The checked-in bounded `replay.json` can be used directly without decrypting
the full capture. `-candidate path/to/script.js` runs an offline bare authored
script with the registered activity's shared helpers and command capabilities.
Changes to Go projection policy require building that candidate tree. There is
no runtime-server flag and no reward/account DB mutation.

## Validation

- Four Python behavioral tests: independent retail counts/order, sparse demand
  retention, exact record extent, distinct missing/extra/count findings,
  censored timing, repeated-state deduplication, and HTML data escaping.
- `go test ./v2/internal/missionexplore ./v2/cmd/encounter-replay` passed.
  The new replay check covers durable reopen, duplicate receipt handling,
  command clock preservation, backwards-clock rejection and cutoff evidence.
- Focused existing BAP Garden's Spire and squad generation tests passed.
- Duplicating every packet (1,020 packets) produced identical commands,
  projected observations and final state. All 404 duplicate squad records were
  rejected; the same 392 squad events were dispatched.
- Explicitly loading the existing bare script produces the same baseline as
  its embedded definition. The comparison and source hashes are reproducible.
- Standalone HTML rendered successfully in headless Chromium and was visually
  inspected. Bulk screenshot remains ignored. No RPCS3 trial was performed.

Local compilation initially failed for lack of disk; checks used an isolated
source copy on a3950x. The first remote BAP check lacked two research fixtures;
after copying those exact files, the focused check passed. These were test
environment failures, not mission fixes. No live emulator/server was touched.

## Next evaluation protocol

Give Sol video observations, available geometry/package evidence and candidate
source. Keep the reference extraction immutable and outside its working tree.
Require an evidence-linked prediction before running this evaluator: squad IDs,
candidate trigger predicates, timing intervals, alternatives and disconfirming
observations. Feed back separate demand, ordering, timing and coverage results;
do not collapse them into a score that rewards fabricated certainty.

Use one recording for refinement and the second as confirmation, preserving
their independent timing/occlusion limits. The prior second-video study cannot
prove every squad identity or portal transition. Expansion should admit more
original input kinds and independently grounded reachability constraints before
claiming causal or whole-mission coverage. Passing this bounded comparison alone
must not automatically promote a candidate into serving policy.
