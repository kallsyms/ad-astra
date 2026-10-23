# A Stranger's Call181 — committed initial-defense rescan

The candidate returns a committed retry during the current initial defense to
the existing conflux phase. It retires first-defense demand, restores the exact
conflux interaction and waits for a real owned Deploy input before allocating
another first cohort. Both coast consoles remain earned. Cancellation,
ordinary primary replacement and later-wave recovery keep their existing
policy. The accepted removal of the pre-scan Vex requirement is preserved.

The [four questions](questions.json) preceded implementation. The
[hypothesis ledger](hypotheses.json) separates the correction from additional
source/capture corroboration and unresolved content. This is offline181 work;
heroic182 and native acceptance of the new retry are not claimed.

## Content evidence and policy boundary

New dense review of Trophygamers' retained recording shows Goblin combat,
death around615, “Darkness Consumed”619–623, respawn with the scan objective624,
another Ghost deployment641–643 and renewed Vex around659 seconds. Separate
2-second contexts575–615 keep the preceding initial Goblin combat visible.
These are sampled bins, not native event timestamps or encoded quota ordinals.
Applying this reset to the current initial defense is a bounded reconstruction;
the footage does not qualify the implementation's later-wave reset rules.

The independent cooperative recording shows down675–680 and teammate revival
680–682, then continued combat without a scan. A cancelled proposal or individual
revive therefore cannot take the new reset path. The old successful custom-server
run remains historical implementation evidence, distinct from these retail
recordings and this new static correction.

[Viewing coverage](viewing-coverage.json) records180 additional frames across
the solo retry, pre-death combat, cooperative revive, Academy speech and ending.
The original full recordings/audio/PCM remain pinned in the
[prior recording inventory](../../2026-10-22-story-av-pass/a-strangers-call/recordings.json).
New contacts and frames stay on NAS under
`/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/media/a-strangers-call/`.
No full recording, bank or fingerprint scan was repeated. Exact PS3/build parity
and the2014/2016 voice revision distinction remain explicit.

The renewed guide check also exposes a population limit: the
[Prima walkthrough](https://primagames.com/eguides/destiny-signature-series-strategy-guide/venus/a-strangers-call)
describes six waves and difficulty additions, while the
[2014 walkthrough](https://www.cheatcc.com/guides/destiny-guide-walkthrough/area-03-venus-26/story-11-a-stranger-s-call/)
emphasizes the three escalating enemy varieties. Its “total of three” wording
does not independently establish three quota waves. The initial visible cluster is
larger than the current small reconstruction. These facts raise a possible
underpopulation/staging gap; they do not map every body or guide wave label to
one installed F1 demand. No new numeric count or activation of the unresolved
central groups was guessed.

## Other questions answered

[Prerequisite review](prerequisite-review.json) independently re-reads eleven
exact configs; all hashes equal the earlier qualified exports. Headlands5
references F58:30 and tunnel15 references F58:36. Approach17, scan18, warning19
and ending22 have no config prerequisite rows. In particular, the separately
named F58:38 volume does not appear as17's native prerequisite. Its spatial
context still precedes scan18 and follows the existing tunnel15; neither broad
Academy admission nor held scan supplies a separately qualified noncompeting
activation. No new FIFO, timing rule or duplicate film audio was added.

The complete original second-console capture is also rechecked. Its distinct
F5:11/F5:12 activations are at native ticks2244/2316, about7.1seconds apart by
packet receipt. Every complete C06 strictly between them decodes: six records
of families1/12/3/4/2/1 and no F29. There is no later C12 interaction in that
bounded window. Other control traffic and unobserved upstream producers remain
possible; this does not recover a route callback or justify a7.2-second timer.
The unchanged original public scan-input regressions still pass.

The ending context shows22 before fade and the Stranger movie. The independent
F5 config does not guarantee a waiting period before native F6 admission. The
existing final-quota music release, film request, actual retirement, reward and
quest ownership remain unchanged; no synthetic speech completion was inserted.

The reused full census covers460 F1/F2 configuration rows and their alternatives.
The selected catalogue has330 distinct F1,65 F2,313 F5,2 F6 and no F11/F40.
The23 narrative controllers and17-bank/23-stream decoded cohort are unchanged.
Repeated configurations are not distinct demanded enemies. Exact counts,
the58 unresolved Academy configurations and397 shared/public alternatives remain
qualified gaps rather than an instruction to enable everything.

## Implementation and retained state

The new branch runs only after `beginCheckpointRetry` accepts a committed retry,
while phase is defense and wave is1. It resets conflux credit/current clears,
sets the existing conflux phase, retires the first cohort without allocating a
new generation, and uses the existing object/filter/token projection. The real
scan then restores normal wave1. No new phase or checkpoint insertion was added:
the cold Academy checkpoint already names entry phase3, the conflux phase.

Newly saved rescan state reopens at conflux and still requires the interaction.
Old active-defense snapshots retain their phase until a qualified committed
retry; ordinary observation restoration and actual primary replacement do not
turn into a rescan. Later waves retain earned earlier-wave progress because
their retail reset boundary remains unobserved.

The prior coast approach music flag is retired only on this committed initial
reset. Its F29:27/F58:28/29 coast eligibility is behind the Academy checkpoint;
it does not own a new retry occurrence there. Publication stays released until
the new scan earns combat music. This is phase/owner reconstruction, not a claim
that the video proves audible silence. Both earned coast interactions remain
intact. Existing one-shot narration policy also remains unchanged; repeated
audible scan narration after retry is not newly established.

The prior pending-cancellation music regression now first earns wave2, preserving
its later-wave age/restart invariant. The new test separately covers first-wave
cancellation; the existing real primary replacement test now explicitly asserts
first-wave defense/conflux credit is retained. Independent capture/audio
oracles were not altered.

## Original input, controls and validation

The new compact fixture promotes the exact62-byte native181 Conflux C12 body
at frame5546, SHA256
`e39045e5b827a9640cd39213a5de23e3da50d5da67cccbdba387b421c5978f09`.
Its source window matches the previously published33891-byte window hash and
the tracked [independent review](../../../captures/rpcs3/analysis/20261011-a-strangers-call-conflux-native/independent-review.json).
The body is unchanged: owner `2000000011f35ec8`, target `8c8d186c`.
This is original native client input from the earlier custom server, not retail
server output. The new test sends it through production `activity.input` after
the retained rescan state and successful selected-writer publication.

[Validation](validation.json) pins the following commands/results, all run with
root-granted build leases, `GOMAXPROCS=2`, owned Go temp and the warm cache:

```
go test ./v2/internal/game ./v2/internal/bap \
  -run 'TestAStrangersCall|TestVenusMarsRetailStranger|TestVenusMarsPresentationUsesInstalledControllersThroughActivityEffects' \
  -count=1 -json
go build -o /tmp/d1-mission-second-pass-20261023/a-strangers-call/d1-v2-server \
  ./v2/cmd/d1-v2-server
```

The [final log](final-tests.jsonl.gz) passes161 cases with zero failures; plain
server build exits0. The [frozen intake control](old-policy-final-tests.jsonl.gz)
fails because committed retry remains in defense with conflux already credited.
An [actual omission control](omitted-retirement-final-tests.jsonl.gz) reaches
the new phase but fails because first-wave demand remains positive. These
distinguish a changed phase field from actual publication of the correction.

The selected-writer case also exercises an earlier failed write, frozen retry,
wrong retry epoch, cancelled proposal, saved rescan/VM reopening and duplicate
original input. [Complete writer evidence](writer.json.gz) retains89 sequence
and175 population records. A failed write does not change the published cohort;
successful output holds demand at zero and enables the conflux; the exact native
input earns a new generation and fresh combat occurrence. No counter, enemy
health or mission completion was written as evidence.

The normal [runtime output](runtime.json) is exactly equal to the prior accepted
normal-flow output. The immutable434-observation audio ledger again yields four
compatible supported voices, three missing outputs, six unresolved music
bindings and421 unscored identities in the [evaluation](audio-evaluation.json.gz).
Those identity totals do not grade the new retry interaction boundary.

[Source pins](source-pins.json), [exact six-file delta](candidate.patch) and
[overlay/bundle proof](overlay-proof.json) reconstruct the tested source over
the immutable strike integration baseline. No full source snapshot was created.
Go formatting and scoped diff checks pass; build leases are released. No shared
source/notes, RPCS3, account, commit or push action was performed. Native gameplay
validation of this retry, complete retail demand and omitted speech producers
remain outstanding.
