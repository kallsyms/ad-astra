# Devils' Lair retail comparison

This review uses the original hardware captures
`captures/ps3/traffic/20260727-105633/traffic.pcap` and
`captures/ps3/traffic/20260729-221514/traffic.pcap`. The existing minimized
`captures/ps3/analysis/20260918-devils-lair/encounter-effects.jsonl` preserves
the July 27 record identities below; the complete original streams are the
oracle for additional updates and surrounding inputs. October private-server
traces are not an independent oracle.

## Scope of the current policy

| Controller | July 27 primary frame | Current script boundary | Qualification |
| --- | ---: | --- | --- |
| `music_intro01` | 1361 | Opening ready / reach Refinery objective | Two production command sites address the same marker; refresh must retain activation age. |
| `s01_xx40` | 3262 | Owned Refinery trash trigger | Original incident and owner checks can be exercised through the real adapter. |
| `s01_xx40`, marker 255 | 3615 | Missing | Retail explicitly stops the controller; native one-shot expiry is a separate matter. |
| `s01_xx45` | 4093 | Missing | Captured fresh dialogue start; exact producer is unresolved. |
| `cue1`, argument 1 | 4142 | Completed barrier console interaction | Requires both owned interaction incidents and matching completed Ghost object sense. |
| `s01_xx50` | 4154 | Currently the same console completion command | Separate retail publication; causal feedback and native activation age require comparison. |
| `s01_xx60` | 5174 | Wave 1 completion | Current subwave policy is a conservative population-clear reconstruction. |
| `m02_alarm`, marker 0 | 5181 | Missing | Captured spatial start with source `3c3ec728:44:55`, not null source. |
| `cue1`, argument 2, and `s01_xx70` | 5187 | Missing | Captured retained music-parameter update plus a fresh dialogue start; producer remains unresolved. |
| `s01_xx80` | 6178 | Wave 2 completion | Current subwave policy is a conservative population-clear reconstruction. |
| `cue1`, argument 4 | 6187 | Missing | Captured retained music-parameter update; producer remains unresolved. |
| `s01_xx90` | 8391 | Wave 3 completion | Original boundary must be checked independently of the reconstructed stage table. |
| `m02_alarm`, marker 255 | 8400 | Currently wave 3 completion | Preserve source `3c3ec728:44:55` and explicit empty arguments. |
| `cue1`, marker 255, argument 4 | 8412 | Reach Blast objective | Preserve the captured stop argument. |
| `s01_x100` | 8813 | Blast scene arrival | Scene admission and local feedback remain distinct from the earlier approach trigger. |
| `s01_x120` | Not established by these captures | First admitted Lair arrival | Installed-source-supported addition; no retail arrival trigger/timing claim. |
| `s01_x130` | Not established by these captures | Proven Sepiks completion | Installed-source-supported addition; no retail ending trigger/timing claim. |

The first row has two command sites, making nine existing F5 start sites in
production. The complete July 27 primary epoch-0 inventory has 11 fresh starts,
two retained-argument updates and three stops. Three fresh starts, both updates
and the `s01_xx40` stop are missing from current production. The table also
includes the two October 17 source-supported additions. Incomplete late
capture coverage cannot establish that an arrival or ending cue never occurs.

The complete original July 27 inventory independently establishes two omitted
music-parameter updates: frame 5187 (outer sequence 6745) retains `cue1`'s
StartTick 4974 and marker 0 while changing its argument to `[2]`; frame 6187
(outer 8661) retains the same activation while changing the argument to `[4]`.
The latter is not argument 3. Current code leaves argument 1 active through
both later waves. These updates must change the live parameter without
restarting the music. The first update also starts `s01_xx70`, index 16,
at StartTick 6744. This dialogue is absent from the current effects table.
Their exact milestone/input placement remains unresolved.

The full ordered inventory also establishes `s01_xx45` at frame 4093, outer
4803, StartTick 4802, marker 0, no arguments and null source; and the
`s01_xx40` stop at 3615. The intervening complete output at frame 5181,
`s0:c1:f5181:i519:o140986:r0`, starts `m02_alarm` at outer 6726, StartTick
6725, marker 0, no arguments, with source `3c3ec728:44:55`. This is a fresh
spatial activation, preceding the music update and `s01_xx70` at 5187.
The original global inventory IDs for the other two observations are
`s28:c1:f4093:i355:o114605:r0` and `s28:c1:f3615:i269:o99796:r2` in
`progress_logs/2026-10-18-retail-presentation-captures/ordered-f5-observations.json.gz`.

The independent fixtures now live at
`v2/internal/bap/testdata/retail-presentation/devils-lair-brackets.json` and
`devils-lair-startup-brackets.json`. They preserve complete original S05
outputs and original selected requests, hashes and immutable compound-frame
record IDs. The corrected complete original identifies primary frame 2384's
player/local feedback as C06/index 74; the legacy curated frame-only fixture
resolves a different C15/index 73 in that compound frame. Executable cases use
the corrected immutable identities.

## Timing questions, not timer constants

For the opening boundary, July 29 primary input 1954 reports player
`4786c0e0:12:5`, sequence 1, content ordinal 20, Ready true and Started false.
Input 2069 reports the same player and ordinal, sequence 2, with Started true.
The former is a meaningful before-boundary control; intro start 2078 follows
the latter. These are original inputs, not synthesized Started values.

July 29 supplies a separate startup and refresh control. Primary frame 2078
starts `music_intro01` with epoch 0, outer sequence 404, StartTick 403, marker
0, argument `[0]`, and null source. The Refinery admission snapshot at primary
frame 2396 has outer sequence 760 and stream-start true, while retaining
StartTick 403, marker 0, the same argument and source. Scene refresh therefore
must not restart the opening music. Both records are present in the existing
durable startup and Refinery transition extracts.

In the existing minimized original, `cue1` at frame 4142 and `s01_xx50` at
4154 arrive 3.297153 seconds apart. Frame 8391's `s01_xx90`, frame 8400's
alarm stop, and frame 8412's music stop arrive 1.800513 and 3.100764 seconds
apart. Current policy collapses these respective publications into a single
script dispatch. These are packet-receipt intervals, not recovered delays.
The complete original input brackets and preceding retained authority still
need qualification before changing production policy. An independent decode of
the minimized original records confirms that the two starts are fresh
activations, rather than delayed observations of an earlier start:

| Frame | Controller | S05 epoch / sequence | F5 StartTick / marker |
| --- | --- | --- | --- |
| 4142 | `cue1` | 0 / 4975 | 4974 / 0 |
| 4154 | `s01_xx50` | 0 / 5005 | 5004 / 0 |
| 8391 | `s01_xx90` | 0 / 12317 | 12316 / 0 |
| 8400 | `m02_alarm` | 0 / 12337 | -1 / 255 |
| 8412 | `cue1` | 0 / 12367 | -1 / 255 |

The native clock separates these starts by 30 ticks, and the final start/stop
publications by 20 then 30 ticks. At the activity's 100 ms tick interval, those
are 3, 2 and 3 seconds. This establishes the ordering discrepancy without
recovering its causal predicate. It does not justify a timer implementation.

Installed sequence roots `80cb9dd6` (`s01_xx50`) and `80cb9dde`
(`s01_xx90`) have zero authored trigger and event delay. Their audio event
durations are about 2.017 and 2.112 seconds. This does not recover a server
completion callback or justify turning either packet interval into a timer.

## Retirement acknowledgements do not recover all producers

The original full S05 authority qualifies these later C06 reports as
acknowledgements of requested object retirement. Family-4 `State` is the
generation, and its `Enabled` field is HasLiveEntity; neither is an animation
endpoint enum. Disabled authority and the same reported generation establish
the acknowledgement, not a kill or physical interpolation completion.

There is a useful earlier negative in the same final episode: frame 8393
still enables cage generation 1, while frame 8395 reports no live entity for
the orb and, in a later C06 record in that frame, the cylinder at generation
1. The alarm does not stop there. Only frame 8397 requests disabled generation
2 and frame 8399 acknowledges that generation. HasLiveEntity false alone
would therefore accept an earlier, unqualified report.

| Published retirement | Matching original report | Following cue change | Receipt gap after report |
| --- | --- | --- | ---: |
| 5176: laserweb 0 generation 4; behaviours 13/14 generation 2 | 5178: matching generations, no live entities | 5187: music argument 2 and `s01_xx70` | 4.110255 s |
| 6180: laserweb 1 generation 4; behaviours 15/16/17 generation 2 | 6182: matching generations, no live entities | 6187: music argument 4 | 1.712088 s |
| 8397: cage orb/cylinder generation 2 | 8399: matching generations, no live entities | 8400: alarm stop | 0.066703 s |
| 8400: laserweb generations 5/5/4 and matching disabled behaviours | 8402: matching generations, no live entities | 8412: music stop | 2.667551 s |

The first pair has the intervening alarm-start S05 at 5181. The other cue changes are the
next observed S05, but two still have substantial extra delay. All original
C08 kinds in those windows were inspected: no hidden allocation/free request
or performance/sequence completion feedback establishes that extra delay.
Keepalives and a heartbeat do not acquire mission semantics. These episodes
support a retirement-acknowledgement ordering constraint, but do not establish
one immediate-ack producer that reproduces every transition. No production
timer or acknowledgement gate was added from this incomplete causal model.

## Executable coverage

`v2/internal/bap/devils_lair_retail_presentation_test.go` uses the real
registered JavaScript runtime, mission input adapter, projector and writer.
The shared loader validates every expected F5 record against its complete
original S05 and raw-record hash.

- `TestDevilsLairRetailOpeningAndSnapshotRetainMusicAge` feeds original
  Ready-only 1954 and Started 2069. It checks absence before Started, the
  captured music identity/marker/arguments/source, a fresh native activation
  sample, retention across both opening command sites, duplicate input and
  a later snapshot. The snapshot is in the same serving world; the complete
  original Refinery admission handshake is an explicit test gap.
- `TestDevilsLairRetailTrashTriggerPublishesVoiceOnce` feeds the unchanged
  original owned 2665 request at 3257 through the actual adapter. A bounded
  preceding admitted-Refinery cutoff is declared, and the original C15 is
  only a timestamp/cutoff anchor. The same bytes on the wrong source must do
  nothing; the primary source must publish exactly original 3262's voice
  controller. Duplicate input and refresh retain the activation.

Both cases watch music and dialogue controllers together, including missing
`s01_xx70` and the two source-only late additions. Unexpected co-dispatch is
not filtered out. Both passed together on the isolated a3950x source copy
(`go test ./v2/internal/bap -run '^TestDevilsLairRetail' -count=1 -v`, 1.396 s).
This is bounded startup/trigger coverage, not a retail full-strike or late
presentation timing pass. No native launch was performed for this work.
