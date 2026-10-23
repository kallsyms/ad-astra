# Dust Palace music reconstruction — ordinary Director301

Ordinary Director301 now starts the source-linked introduction, Palace combat
and Cortex/Flayer music controllers from earned mission events. Existing VO,
combat quotas, interactions, doors, rewards and the separate Taken policy remain
unchanged. This is an event-based reconstruction, not recovered retail callback
or timing parity.

The previous [complete mission review](../../2026-10-22-audio-rollout/strikes/dust-palace/README.md)
is retained. This pass reuses its package extraction, raw Wwise89 tree checks,
volume joins, fingerprint/null results and two complete recordings. It adds
77 dense frames around the music contexts; [frame-manifest.json](frame-manifest.json)
retains paths/hashes and [reviews.json](reviews.json) records the visible events.
Frames are sampled observations, not continuous playback. Primary `5QarYOwCsmE`
is explicitly PS3 and visibly TTK-era, without an exact build proof. Secondary
`LY4brD02Xbc` is release-era PS4; it corroborates the ordinary route and boss
context, not exact installed PS3 selection policy.

| Event/context | Evidence on source clocks | Implemented music policy and strongest alternative |
| --- | --- | --- |
| First Hollows admission | Primary new mission/Hollows4s, Enter the Dust Palace10s; intro media `11daa8a7` landmarks40.797–52.663s. Reference-zero offset about−0.255s is not onset. | Start `cue_intro` at first route6 admission, without an invented mask. Moderate confidence; initial readiness or a nearby entry volume remains possible. A direct Palace checkpoint skips it. |
| Palace admission, before first deployment | Primary corridor60s, Palace/respawn restriction65–70s, Breach Door75s; cue1 main media `1e4c2ca0` landmarks77.299–85.426s; console82/85s, defense objective90s. Secondary Palace admission120s. | Start `cue1` allowed mask3 on Palace admission, retain it through the first three console sections/Overwatch. Stronger than console deployment: positive landmarks precede that interaction. A finer entry volume remains possible: the current scene/console-availability event is deliberately coarser than the apparent73s passage alignment. |
| Earned Cortex approach | Primary courtyard travel600–630s and combat645–670s; secondary approach680–690s, controls700s. No strong primary cue2 fingerprint. | Stop cue1, arm `cue2` mask1 when doors1–3 are earned and Cortex is admitted. This preparation/base selection is not counted as an independently added audible passage. Exact retail arming boundary remains uncertain. |
| Fourth deployment / Flayers activation | Secondary controls700s, Flayers objective710s; primary named Kolar680s and final fight through780s. Distinct cue2 media `00589a8f` matches secondary1013.226–1104.364s while Flayers remain alive through1130s. | Widen the same cue2 controller to allowed mask7 at qualified console4. Moderate confidence. A late-Flayer change is the strongest alternative, but the132 s segment repeats four times, so extrapolated reference zero1005.145s cannot establish such a change. No death ramp or fitted delay was invented. |
| Last distinct Flayer death | Primary final fight780s, Ghost788s, completion792s; secondary final Ghost subtitle1140s. | Stop all five inventoried music controllers. Reentry/refresh cannot revive the combat cue after completion. |

[music-source-bindings.json.gz](music-source-bindings.json.gz) retains all five
music controllers, full source definitions/config hashes, parameters/components,
active playlist paths and exact State actions. They are global primary F5
schema `808029a1` in registry `edfb1e57`: `cue1`0, `cue2`1, `cue_intro`2,
`seq_music_ascent`3 and duplicate `mss01_cue1_trigger._dialog_sequence`19.
The baseline had no active ordinary Dust music producer. Controller19 shares
cue1 root/event and cannot be distinguished by audio; this implementation uses
the parameterized cue1 controller and leaves its duplicate stopped.

Cue1 allowed bits1/2 map to Switch values `419c2c76`/`bed9fdf0`. Both reach the
same main media/timeline in distinct playlists, with different track State
instance IDs. Bit2 references authored volume `edfb1e57:58:43`, named
`tv_audio_firstflayer`, whose map0 bounds contain the first console/defense
positions; it is not the final Cortex arena. Mask3 therefore allows the native
volume-qualified higher choice while retaining bit1. The waveform does not
prove which choice was selected.

Cue2 allowed bits1/2/4 map to `419c2c76`/`bed9fdf0`/`bed9fdf1`. Bits2/4 reference
the same `edfb1e57:55:54` authored `courtyard` predicate. Mask7 allows the full
source-authored set at boss activation; native highest-eligible-allowed-bit
selection still decides. The secondary distinctive media belongs to bit4.
No independent native eligibility/state observation identifies the exact retail
mask or quantized transition.

Both cue1 and cue2 primary events Play their music Switch containers and set
State `d72f1b3f=6277173e`. Their secondary events set Switch
`a26a34dd=2f056c5d`, schedule an authored 20s Stop and reset
`d72f1b3f=37798a64`. The separate branch State `556e3739=2ca33bdb` remains
unresolved. The intro has a direct fixed playlist and authored 70s stop/5s fade
fields. These native playlist/transition fields are not server timers.
`seq_music_ascent` retains an unresolved `80800617` component and a 30s one-shot
to shared empty event `d9ead7e2`, without a complete audible path. Its most
plausible event hypothesis is ascent/travel, with completion also possible;
it remains an explicit unresolved path and is kept stopped.

New cues and qualified retries publish stops before their starts in separate
selected-account application stages. Cue2 mask widening and observation reopen
preserve its active marker/age. Pending accepted interruption retains music; checkpoint cancellation and same-epoch individual respawn therefore retain the active age as well. Checkpoint retry resets the earned encounter's
selection and explicitly restarts it; backtracking to an earlier room after
earning the Cortex stops the old music. A replacement primary constructor
receives the retained music selection and clock. This verifies server wire
behavior, not audible native acceptance of a delayed stop/restart.

Production tests exercise the registered301 definition, adapter/projector,
selected writer, typed authority and encoder. Cases cover stopped constructors,
readiness/admission, withheld prerequisites, wrong/stale/duplicate interactions,
all three doors and distinct Flayer deaths, refresh and mask age, completion,
checkpoint retry, stale pre-wipe input, earlier-room reentry, persisted VM reopen
and the actual replacement-primary constructor. Scene transitions use real native-shaped Started feedback through the registered input adapter, including committed earlier-room departure. Mid-route return before door3 keeps cue1 and never restarts the intro; later departure after door3 stays silent. The full walkthrough driver
[full-mission-runtime_test.go.txt](full-mission-runtime_test.go.txt) separately
exports actual emissions and nine gameplay checks via `t.Log`, with no test
export flag. Its synthetic step clock is never aligned to video time.

[qualified-music-bundle.json.gz](qualified-music-bundle.json.gz) adds only 18
possible primary Play/controller/media links to the earlier qualified voice
bundle, with bank/path provenance. Frozen asset exports are unchanged.
The same 283 observations now produce five compatible controller identities
(three music passages and two preserved Cayde observations), one pre-existing
missing Ghost line and 277 unscored/rejected identity observations. Cue1 producer
identity remains ambiguous; State, exact argument choice, causal trigger and
video timing remain unresolved. This is not a waveform playback score.

Validation commands, the removal-control result and exact owned source hashes
are retained in [validation.json](validation.json). Heavy media/build work stays
in exclusive remote scratch `/tmp/d1-music-trigger-20261022-dust-palace`, copied
from the coordinator's integration seed. No RPCS3, Ghidra, commit or push was used.
