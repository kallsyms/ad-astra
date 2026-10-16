# Fallen S.A.B.E.R. Warsat HUD audit — October 15, 2026

Audit only: retained images, original Destiny 1 retail footage and current
source were compared. No server change, emulator trial, credentials, commit or
push was used.

**Finding: Warsat countdown presentation is missing from the current factory
(medium severity, high confidence).** Original 2015 retail gameplay displays
`DEFEND THE WARSAT` and a decreasing countdown during combat. The current
factory initializes an inactive timer with `ShowTimer=false` and never changes
either for Warsat. Historical defense images also lack readable countdown
digits, but are not a current-source replay. The narrower percentage/count
accusation is **not demonstrated**: no inspected server image displays a raw
`205000` count, and no inspected retail frame establishes a `Guardians Linked`
caption for this strike.

## Retail reference

[Salvajee's original Taken King walkthrough](https://www.youtube.com/watch?v=y7S2USkdSrM)
was uploaded September 15, 2015. Public video metadata and bounded HLS samples
were inspected; this is original Destiny gameplay, not the Destiny 2 remake.
Exact platform/client patch was not independently established.

| Retained full frame | Visible presentation |
| --- | --- |
| [171s](../captures/rpcs3/analysis/20261015-hud-presentation-audit/saber/retail-2015-171s.jpg) / [video](https://www.youtube.com/watch?v=y7S2USkdSrM&t=171s) | Upper-left `DEFEND THE WARSAT`, countdown `2:32`; lower-center `Transmatting WARSAT` with a circular numeral too blurred to transcribe. No participant caption visible. |
| [251s](../captures/rpcs3/analysis/20261015-hud-presentation-audit/saber/retail-2015-251s.jpg) / [video](https://www.youtube.com/watch?v=y7S2USkdSrM&t=251s) | Same upper-left title, countdown `1:11`; no center Warsat indicator or participant caption visible at this sampled instant. |

The [September 18, 2015 Prima guide](https://primagames.com/news/destiny-taken-king-fallen-saber-strike-defend-warsat-destroy-saber-2)
independently describes remaining in the ring until progress reaches 100.
The [2015 walkthrough retained in the implementation notes](https://game.lhg100.com/Article/tvgame/allvideogametwo/201512/27447.html)
describes a 3:25 defense. Those guides establish the gameplay shape, not exact
HUD binding or participant-caption requirements. Full-frame hashes, nominal
sample times and extraction limits are in
[retail-provenance.json](../captures/rpcs3/analysis/20261015-hud-presentation-audit/saber/retail-provenance.json).

## Existing server images

These compact, unaltered full-frame JPEG conversions preserve the October 9
ordinary node285/level36 filter trial. Original PNG paths/hashes, trial binary
and patch-manifest provenance are in
[provenance.json](../captures/rpcs3/analysis/20261015-hud-presentation-audit/saber/provenance.json).

| Retained preview | Actual readable HUD |
| --- | --- |
| [Transmat](../captures/rpcs3/analysis/20261015-hud-presentation-audit/saber/transmat-77.jpg) | Lower-center circular `77`, `Transmatting WARSAT`; no percent sign, participant count or timer digits. |
| [Ghost prompt](../captures/rpcs3/analysis/20261015-hud-presentation-audit/saber/deploy-ghost.jpg) | Lower-center Square `Deploy Ghost`. Original SHA256 `31c27dc0…` exactly matches the prompt hash in the accepted native proof. |
| [Defense](../captures/rpcs3/analysis/20261015-hud-presentation-audit/saber/active-defense-tutorial.jpg) | Combat/damage visible; upper-left objective/countdown area blank; no readable center Warsat progress, participant count or timer. A persistent `Level Up` tutorial occupies the lower screen. |

The tutorial obstructs lower UI; it **does not cover** the retail upper-left
title/timer location. The empty upper-left image alone cannot exclude a normal
objective fade or a different presentation state. Likewise the tutorial is not
proof that a particular center indicator exists underneath it. Further inspected
original defense frames (`drive3/006.png`, `drive3/011.png` and
`fire-wave1-*/before.png` under the recorded local trial path) have the same
limitation; they are not additional durable acceptance artifacts.

[The October 9 native proof](../captures/rpcs3/analysis/20261009-saber-ghost-filter-build/native-proof.json)
establishes actual Ghost ACK, native ring counts0/1, three waves and earned
205000ms completion. It does not establish displayed units or a visible timer.
[The October 10 completion review](../captures/rpcs3/analysis/20261010-saber-completion/review.json)
checks four end-state images, results, rewards and Orbit across earned trials;
it does not certify Warsat-stage HUD parity.

## Source boundary and remaining check

`v2/internal/bap/fallen_saber.go:371–383` starts each selected objective from
`initialPlayerObjectiveState`, sets Phase3/waypoints, then sends Warsat
`Completed=clamp(downloadMilliseconds,0,205000)` and `Required=205000`.
`v2/internal/bap/player_objective_state.go:162–178` supplies the unchanged
inactive `Timer`, `ShowTimer=false`, null `ProgressSource`, zero `PlayerMask`
and zero `ObjectiveCount`. The inactive timer/visibility combination conflicts
with the demonstrated retail countdown. The millisecond denominator itself is
not a displayed-count defect: the qualified native null-source path computes
fractional progress from Completed/Required.

The current patrol fix cannot be copied as a strike HUD requirement. A fresh
typed static audit **does** join SABER spawner `3e36929d:4:121` to its authored
template `80cc25d6`, which exports GUID `d868ec81`, class `808026f4`, component
`80aa856a`, view888 and metadata `80aaaa6d`. The retained
[decoded join](../captures/rpcs3/analysis/20261015-hud-presentation-audit/saber/progress-interface-static.json)
records hashes and parser provenance. This supports availability of the same
progress interface; it does not establish correct native strike output after
binding, the intended participant caption, or capture-fraction pacing parity.
F32 `ObjectiveCount` is separately latched and is not the accepted patrol live
participant source; see `notes/mission-objective-markers.md` and
`notes/patrol-public-events.md`.

The smallest remaining native check is one ordinary Warsat Ghost activation
with the tutorial dismissed, followed by two in-ring frames several seconds
apart. Retain matching F32 timer/visibility/progress-source publication and
owned scene-clock/download state. This distinguishes title/countdown visibility
and center-progress behavior without replaying the whole strike. An ordinary
out/in crossing is only needed if participant or pause presentation is then
being evaluated. No implementation was prescribed or tested by this audit.
