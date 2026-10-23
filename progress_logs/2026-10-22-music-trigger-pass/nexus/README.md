# Nexus music reconstruction — 2026-10-22

Ordinary Director node306 now starts `a8608b10:F5:1` (`music01`, resource
`80fe1eec`) with allowed bit2 when the sixth earned arena guard admits Sekrion.
The existing second support gate changes the allowed argument to bit4 while
retaining the activation age. Corroborated terminal, accepted checkpoint wipe,
and committed departure from the arena stop the controller. Observation reset
and persisted VM reopening restore the earned branch without an intermediate
stop. The seven accepted narration emissions and all gameplay gates are unchanged.

This is a medium-confidence event reconstruction. [Timeline and ranked
alternatives](timeline-and-policy.json) preserves both ordinary recordings,
version limits, dense sampled windows, every music candidate, and earlier
competing peaks. The primary is uploader-labeled PS3 from July2016, with exact
patch unverified; the September2014 corroborating source has older Ghost and
possible encounter revisions. Full videos, audio and hash-addressed sampled
frames remain on the source host. Source clocks have origin0 and no runtime
clock registration.

| Passage | PS3 source ZkvKLTZVClw | Older source gzdev_Cok2g | Reconstruction |
| --- | --- | --- | --- |
| `238078903.wav`, bit2 | Support415.03–533.20s during the boss fight | Support770.39–785.23s during the boss fight | Earned boss allocation |
| `109140957.wav`, bit4 | Support592.85–627.66s; Sekrion alive at610s | Support1028.39–1034.15s near terminal | Existing final support gate |
| End | Alive610s, reward620s, Complete630s | Alive1020s, loot1030s, Complete1040s | Corroborated boss terminal |

Fingerprint offsets are extrapolated reference-zero positions, not onsets. The
first source also has bit4 candidate motifs as early as407–514s. Repetition and
shared phrases prevent a unique transition time; the first support gate is the
strongest alternative. Exact health fractions or support-wave arrivals were not
recovered from the frames. No server timer is fitted to these recordings.

[Raw Wwise89 verification](music-bank-verified.json.gz) joins authored allowed
bits to the correct big-endian bank tree. Primary event `70c84022` plays
`21181d8c` and sets State `d72f1b3f→6277173e`. Secondary `8abde21a` sets Switch
`a26a34dd→2f056c5d`, stops that tree with authored `DelayTime=20000`, and resets
State `d72f1b3f→37798a64`. Marker255 uses this existing lifecycle; the server
does not schedule bit8 or reproduce the bank delay. Native eligibility
`a8608b10:F58:20` and required State `556e3739→2ca33bdb` remain unresolved.
Intro/loading/ascent ownership is unchanged; bit1 is not newly scheduled.

The real registered runtime and production projector emit seven narration
records before, and those same seven plus music2/music4/stop after. On the
same381 observations, twelve reviewed positives and accepted playing coverage,
[feedback](feedback-after.json.gz) changes compatible-controller coverage from
6 to10 and missing from4 to0; two prelaunch positives remain outside coverage.
This establishes controller output only. Each observed music branch has an
update allowing its bit; the other update excludes a *new* selection of that
branch. All eight positive-music/update comparisons still have unknown audible
compatibility because native State, eligibility and selection occurrence are not
independently anchored. Timing remains ungraded.

The final focused run passes18 top-level tests and14 shared registration cases.
The new selected-writer test decodes actual publications and forces refresh for
negative checks. It covers withheld/stale guards, stale health, duplicates,
2→4 retained age, observation reset, persisted VM reopen, accepted wipe/retry
with a new activation age, and committed departure. The full runtime separately
checks terminal stop and Results. [Old-script control](old-script-control.log.gz)
fails the new music check while the unchanged three-Servitor/six-guard gameplay
test passes. No native/emulator or audible acceptance is claimed.

[Validation](validation.json) pins changed files, tested shared snapshot,
commands, hashes and the only extra tracked fixture needed beyond the minimal
Go tree: `captures/ps3/analysis/20261016-nexus-traversal/source-contract.json`
(117,103 bytes). No shared map entries, commit, push or RPCS3 run were needed.

The coordinator's same-epoch respawn review found a real lifecycle gap: both
accepted checkpoint cancellation and interrupted ordinary respawn could resume
the earned boss phase after its music had stopped. Both paths now restore the
earned mask. Unlike observer-only restoration, this follows an actual stop and
therefore earns a fresh activation age. The expanded writer check forces stale,
foreign, matching and duplicate cancellation/respawn publications. The
[pre-followup control](cancellation-control.log.gz) fails exactly at the accepted
cancellation remaining stopped; the repaired tree again passes all18 tests and
14 registration cases. Full-flow narration/music output is unchanged.
