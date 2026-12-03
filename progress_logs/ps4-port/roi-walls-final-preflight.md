# 2026-12-01: bounded Walls Rocketyard preflight

The parent assigned a read-only code/package/test audit while campaign retained
the sole controller. The checked frozen source is
`~/d1-ps4-lab/roi-campaign/walls-divide-recovery/src`, binary
`d8f621e20fced4837ac524faa93d5f6b64e5aab349d7c88117377c46028f5910`.
Its production `roi_campaign_walls.go` SHA256 is
`db3f5a2da65bf0be4356f0519761b07928be39fd2c4747dad185b6cac01f1456`,
matching the local file at audit time. No controller, process/service or
speculative production change was made.

The installed normal Rocketyard map14/state`f252d7fd` and its actual candidates
match the current source bindings:

| Stage | Registry/family/indices | Current finite demand | Source routing |
| --- | --- | --- | --- |
| Clear Hive | `9cf102d4`, F1 `7,8,5,6` | `[1]`, `[1,1]`, `[1,1]`, `[1,1]` | `obj_hive`, F3:3, selector1/attachment0 |
| Activate sensors | `9cf102d4`, F63:25 | current-revision `gl_sensor_grid` | config`817a9eb9`, class`808030de` |
| Eliminate Fallen | `9cf102d4`, F1 `19,21,22,23,24,10,11,12` | `[1]` each | `obj_fallen`, F3:4, selector1/attachment0 |

Every requested category has a nonempty primary candidate. Both chosen
selector/attachment pairs independently exist in the installed objective policy
tables. One requested member per authored category and first-policy routing are
the existing reconstructed normal policy, not extracted retail quantities.

Projection review found no missing transit-style prerequisite: after the
Rocketyard trigger, the four Hive squad witnesses gate `clear-hive`; its earned
receipt withdraws laser wall/blocker F4:0/1 and enables the sensor Ghost link.
The source player objectives are F32:15,18,21. Actual scan completion then
disables the link, requests the final Fallen quotas and sets screens F22:26
target1. Ordinary final completion requires all eight current final squad
proofs. A scan, partial quota or stale generation alone does not grant the
activity award.

The normal final scene has no F6 cinematic. The code's direct final-quota
completion therefore has no missing installed movie-retirement dependency in
this scoped review. Existing production terminal coverage checks normal
activity3220294246 award, owned Walls step581887669 claim once, source Saladin
successor2555403513, native Results and ordinary return. Earlier stage/quest
setup in that test is explicit offline scaffolding, not gameplay evidence.

Seven additional authored Fallen groups (F1:9 and13–18) are not requested by the
current finite policy. Their retail reinforcement scheduling remains
unverified; they are not completion witnesses waiting for an unrequested
cohort. This is a parity limit rather than a demonstrated current hardlock.
Actual native final-room spawning, combat, scan, gate withdrawal and Results
still require the operator's gameplay evidence.

The exact frozen-source test command was:

```sh
GOTOOLCHAIN=go1.26.11 go test ./v2/internal/bap \
  -run 'TestROICampaign(WallsTerminalCommitsOwnedQuestOnce|InstalledSceneClosures|ChapterAdaptersResolveAndConstructEveryScene)$' \
  -count=1
```

It passed in0.740s. This exercises every registered scene constructor/stage
projection plus the real outer native final F1 handler, stale/unexhausted
negatives, durable completion, duplicate receipt, owned quest and Results path.
No additional implementation change was justified by the audit. Findings and
the exact F1/gate/scan checkpoints were sent directly to campaign and parent
before final combat. Source hashes and compact independent package facts are
in `progress_logs/ps4-port/roi-walls-final-preflight.json`.

Follow-up source-only squad inspector handoff is retained in
`roi-walls-final-squad-bindings.json`. The source catalog's descriptor offset
`0x4d8` must not be mistaken for the runtime start: the actual default runtime
is`+0x70`, with header`{config,0,definitionView0x4d8,808005a7}`. The definition
reciprocally names`{config,0,defaultRuntimeView0x70,808007bc}`. Native runtime
class808007bc has1120bytes; definition808005a7 has120bytes, agreeing with these
source spans and the prior qualified GetSense(runtime+0x1ac) consumer. Campaign
caught my initial orientation label and received the corrected table before
any live inspector was run. Configtag/member/quota bindings in the original
preflight are unchanged; no live handles or weakref offsets are inferred.
