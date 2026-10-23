# Evidence and policy

The preceding VO pass left the two mission music controllers without producers.
This pass follows the music-trigger worker contract: unrecovered original
callbacks and global States limit certainty, but do not preclude a bounded event
reconstruction. This report supplements the prior audio-rollout report without
changing its frozen bundle or supported VO decisions.

## Source and variant scope

Both complete recordings are TTK-era original-strike footage. Platform and exact
installed patch remain unverified. Intake paths, SHA256 hashes and source-clock
qualifications are copied in reviews.json; the durable source inventory remains
`progress_logs/2026-10-22-audio-rollout/strikes/inventory.json`. Neither source clock
is registered to the offline driver clock. Frame receipts under frames/ retain
source times, remote frame paths and hashes; bulk frames/media remain remote.

The installed ordinary narrative registry is822c64ec. Cue0 is F5:14, source
sequence816572e1/config81276ab0 (SHA256
8e2739d6c49581d5ee47226ba49bbcf395100518c9d5414cf00b7687fe346a53),
descriptor816572e3/bank816572e7. Cue1 is F5:15, sequence816572d8/config81276ab1
(SHA2562ec22663863b58fa7cf7a8decaa33451b913b601f3e4ab568466dec70476e6e5),
descriptor816572da/bank816572e8. Both mode2, duration0, global placements with
retained binding scopes, and no exported parameter tables. music-bundle.json.gz
preserves all source bindings/scopes, verified WAV hashes and conservative
media/action-role flags. These facts establish the command identity, not its
original gameplay callback or final audible playlist.

The catalogue has23 controllers versus16 narrative controllers. Its seven
additional bindings are alarms, wave announcement, chest pushback and three chant
aliases; there is no additional exported ambient/state-only music controller in
this scoped catalogue. The prior VO lane searched their six extra unique WAVs on
both recordings without supported positives. These remain unresolved dependencies,
not new ambient producers. Shared e7/e8 banks in Pits/SABER do not authorize their
controller-specific parameter tables or gameplay anchors in Sunless.

## Dense gameplay review

A total89 distinct source timestamps were reviewed across six windows. Primary
Rune-room samples250–445 show first hack active280, first-battery speech305,
second hack325, then combat and the first exit. Secondary390–530 independently
shows the second Scan prompt460, hack470 and Eliminate the Hive490. The recordings
have substantially different travel/combat durations. The selected server anchor
is the second distinct accepted interaction, never an elapsed offset or a guessed
number of seconds after the first battery.

Primary defense400–565 shows Taken combat415–505 and Track the Darkblade520,
followed by optional combat/travel and Hanging Crypts565. Secondary500–820 shows
Defeat the Taken600 and sustained Taken combat620–760 before the Crypts approach.
These samples distinguish defense from travel; they do not prove an exact retail
four-wave count or identify the last required kill. The existing finite wave
policy is unchanged. Its earned terminal is the smallest reliable event available
to release defense music.

Primary680–790 shows Enter the Cell700, dropping705, floor710, Defeat the
Darkblade715 and the boss725. Secondary1025–1110 shows Enter the Cell1050,
falling1055, floor1060, Defeat the Darkblade1065 and the boss1100. The owned authored
pit-descent binding already admitting the boss is a better anchor than Crypts
scene entry, corridor speech, elapsed travel time or the first sampled boss frame.
The exact original music onset is unrecovered.

## Audio feedback and alternatives

The original density30 scan had at most4 distinct landmarks per candidate. A fresh
source-linked density60 extraction searched all24 music references on both full
recordings, with12 peaks/reference and a one-second separation. It re-extracted
reference/query fingerprints under the stated parameters; no incompatible cache
was reused. ETfPdyxnD34 peaks reach6; aulT5TxiYuQ reaches7. Many are scattered,
several shuffled nulls reach5, and maxima occur across incompatible defense,
corridor and boss contexts. In particular primary145247605.wav has6 landmarks
769.67–788.48 in boss combat, while secondary21686554.wav has7 over544.44–657.98 in
the preceding defense; neither independently establishes a unique track or onset.
The reports retain every peak/null. reviews.json explicitly leaves all576 peaks
unresolved. No exact WAV, native branch or onset is promoted from the maximum.

Chosen policy: cue0 owns the interaction-earned defense; cue1 owns descent-earned
Darkblade. Event confidence is moderate, cue-to-phase confidence is lower. The
strongest alternative starts cue0 during Founts or earlier Rune combat and retains
it farther through travel. Another plausible policy starts cue1 in the preceding
Crypts corridor rather than at descent. Neither has a stronger exclusive waveform
join or recovered Sunless source predicate. The chosen two bounded earned anchors
avoid inventing masks, health escalation, a fixed timer or a new gameplay gate.
A later native capture could justify moving an anchor while retaining these same
source controllers.

## Native events and retained playback

Raw version89 big-endian HIRC/tree verification agrees with corrected wwiser XML.
Bank e7 SHA256a7a3730f354c5dcc64db1bea70b9bd9ca6753c5f0d16285dbf8e8484cac14f06:
primary5914cf71 performs Play30453954→01fd2283 and sets State
d72f1b3f→6277173e. Secondarya8a2afeb sets Switcha26a34dd→2f056c5d,
Stop380938864→01fd2283 with DelayTime20000, then State
d72f1b3f→37798a64. Bank e8 SHA256
27f25db00c7726a30dbbd1eee5ec141cfc019cd352749a2c1b2d98034aa0986c:
primary72912f72 performs Play686843124→36685d4d and the same active State;
secondarye20d26aa sets the same release switch, Stop736095750→36685d4d with
DelayTime20000, then the same reset State. These are each bank's actual actions,
not a pattern borrowed from another strike.

Both played trees also depend on State556e3739 and switch choices whose Sunless
producer is not recovered. An unplayed outer switch0762f779 retains unresolved
leaf65536; the actual Play actions target the separately verified trees. No server
State or mask is fabricated. A no-argument sequence request leaves its authored
client behavior intact. Consequently successful F5 publication does not establish
that any particular branch became eligible or audible.

The ordinary constructors explicitly adopt only cue0/cue1 as stopped. New starts
use marker0 without arguments. Music cleanup emits marker255 for both controllers
in a distinct command before the new start, protecting the shared State ordering.
The selected-writer test verifies separate ordered S05 application headers.
Same-mode observation restoration reasserts the active marker without a stop, so
activation age is retained. Accepted wipes release music; retries reset to Runes
or CellIntro and require the earned event again. Ordinary death without a
checkpoint wipe does not stop it. Proven terminal and scene departure release
music. Sword289 uses the unchanged base constructor and cannot emit these music
capabilities. No speech intent queue, boss wave, objective, reward or quest rule
is changed.

## Offline checks and limits

Four permanent tests exercise real registered logic, production adapters and the
selected writer. They force real refreshes for negative assertions; withheld,
duplicate, stale scene/observation epochs, invalid interaction revisions and
mismatched generations cannot earn music. Both checkpoint paths, retry, departure,
terminal witness order, VM reopen and primary replacement are covered. The
report-only full-route driver separately reaches Results in23 steps and checks six
earned gameplay milestones. It is archived as .go.txt; there is no production
export flag or synthetic-to-video clock mapping.

The controls replace only the exclusive remote scratch script. The VO-completed
baseline and music-removal mutant each reach Results while failing the selected
music assertion. The final source is restored and the focused19 top-level checks
pass, including existing ordinary/Sword, native Darkblade terminal/reward and VO
regressions. Frozen feedback has the same576 ungraded observations before/after
and in the removal control. This pass claims improved command coverage and tested
lifecycle behavior, with no audible identity/timing score increase. Combined-tree
CI and any future native playback trial belong to the coordinator.

## Subsequent full-family discovery

After the F5 pass, the coordinator's scan of every F11 binding found
822c64ec:11:16 ms_pandora. The earlier catalogue statement applies only to the
F5-only audio bundle and is not whole-mission ownership closure. The new source
path may supersede or drive the shared-bank F5 requests. The implementation is a
preserved conditional candidate; independent native/schema and static bank joins
must resolve ownership before adding an F11 producer or claiming final playback.
