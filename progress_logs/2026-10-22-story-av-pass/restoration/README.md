# Restoration163 — offline combined review

The candidate moves the existing scan/readiness VO (`0de80b0d:5:15/16`),
music cue1 mask3 and network reset to the owned network target acknowledgment.
Objectives, Darkness timing, ship-scan policy, populations and rewards retain
their existing producers. The complete story source and recordings were
reviewed; the new executable presentation comparison is the bounded network
segment, not a continuous full-mission client run. No RPCS3, commit or push.

Original3262 earns the network interaction;3265 starts VO10. Original3313
acknowledges network `d7f68da0:4:53`, revision2/target1;3317 starts15/16/music3,
then the network resets to revision3/target0. Native005bc0a4 reports **retained
targets and revisions**, not interpolation completion. The implementation calls
this `restoration.network.target-acknowledged` and emits
`encounter.activate/restoration_network_target_acknowledged` once. It compares
the fresh, committed report with the exact published object lifetime/targets,
admitted primary and auxiliary Current56, readiness and load epoch. It adds no
timer, speech queue assumption or physical-completion claim.

The shared published-authority lookup previously inspected only role1. Its
reviewed fix matches the exact session/core/resource join across roles, then
uses only that role's successful write receipts. Ambiguous owners/plans fail
closed; annotation fallback uses the same role's prior baseline. See
[shared-role-authority-validation.json](shared-role-authority-validation.json).
Unrelated pending primary or auxiliary output does not discard a valid network
acknowledgment: it enters the durable script outbox, then delivery resumes after
the earlier frozen plan. An unwritten network target remains ineligible.

| Comparison | Three F5 outputs before acknowledgment | Three F5 outputs after acknowledgment |
| --- | ---: | ---: |
| Exact intake producer overlay | 3 | 0 |
| Candidate | 0 | 3 |
| Acknowledged effect removed | 0 | 0 |

The immutable original fixture and assertions reject the intake overlay for
premature publication and reject effect removal for missing the positive3317
publication. Refresh and actual new-primary admission retain the earned
StartTicks; missing cold authority does not fabricate the three outputs.
Failed network publication, failed presentation publication, stale/duplicate
reports, wrong lifetime/revision/placement and pending-output recovery are
covered. Both control scripts restore and hash-check exact candidate bytes.

The final focused command passed **257 tests/subtests,51 top-level tests** across
Restoration and the relevant shared publication/lifetime cohort:

```sh
cd /tmp/d1-story-av-20261022/restoration/source
GOCACHE=/home/nickgregory/.cache/go-build \
GOTMPDIR=/tmp/d1-story-av-20261022/restoration/go-tmp GOMAXPROCS=4 \
go test -json ./v2/internal/game ./v2/internal/bap \
  -run 'TestRestoration|TestEarthMoonRetailStartupSeparatesLandingPresentation/restoration|TestEarthMoonRetailRestoration|TestStoryPrivateLoadingExplicitAndCoalesced|TestStoryPublished|TestAuthoredStrikeCapture|TestCommittedObjectCapture|TestCheckpointObjectLifetime' \
  -count=1 -v
```

[final-focused-v2.jsonl](final-focused-v2.jsonl) retains the exact run. The
unchanged original startup regression preserves Playing→landing **25 native
ticks**, and original ship/network interaction tests retain their distinct
primary/world ownership. Existing complete hardware-script progression reaches
the last supporting clear at5315, after Riksis5133; separate production
population/projector tests cover original Dock demands, fixed actors, received
generations, optional BODY10/6 refills, interruption, replacement and once-only
completion. These are complementary executable contracts, not new native
audibility, complete camera coverage or an end-to-end retail gameplay claim.
No tagged `offlineaudit` test was selected by this command.

The source contract uses scenario80cb802b and primary registry0de80b0d. The
full catalogue contains518F5,105F28,46F29 and noF6/F11/F40. All20 primary mission
F5 controllers were inspected, including empty actions and shared alternatives.
The source closure has440 scoped F1 rows,385 unique identities and379 unique
squad definitions; all4465 extracted tags passed package-block verification.
[squad-wave-inventory.json.gz](squad-wave-inventory.json.gz) accounts for every
group:6 used,26 ambient context,114 public-event/patrol variants,226 outside the
ordinary route and13 unresolved candidates. These are accounting categories,
not inferred native callbacks or a claim that other-map groups never activate.

The private Dock contract remains two initial dynamic groups5/6, Riksis and
three fixed supports, plus two earned support refills. Unallocated Dock
alternatives stay explicit. Shared-world ambush30/46 now have concrete own
monitor→demand brackets; [ambush-followup.json](ambush-followup.json) preserves
their source filters, volumes, timers, prior/current generations and category
counts. Root owns that separate shared scheduler follow-up. The reviewed
`public_ambient_policy.go` allowlist and the separate legacy
`ambientSquadName` fallback are distinct. No mission network/Dock anchor was
substituted for these proximity events.

| Source | Reviewed coverage and limits |
| --- | --- |
| [A: fW_Tv15wsK8](https://www.youtube.com/watch?v=fW_Tv15wsK8),1212s | Complete source sampled every25s,49 frames;37 additional dense boundary frames. Mission roughly78–1000s, inventory menus around385–405, Tower afterward. |
| [B:3p0SfIg7M8I](https://www.youtube.com/watch?v=3p0SfIg7M8I),694s | Independent2014 route/combat;28 broad and25 dense frames. Mission roughly60–510s, subsequent Tower cinematic separate; older voice/version limits waveform comparisons. |
| [C:Wu_eneMlUIs](https://www.youtube.com/watch?v=Wu_eneMlUIs),167s | Edited dialogue film,17 broad and13 dense frames. Supports speech identity/order, not continuous travel or wave cadence. |

Also reviewed the [Ishtar transcript](https://www.ishtar-collective.net/transcripts/restoration)
and [Prima guide](https://primagames.com/eguides/destiny-signature-series-strategy-guide/earth/restoration).
Both full playthroughs show the wreck→network→Dock→initial defenders→Riksis and
supports→terminal flow. They differ substantially in travel, combat and menus.
Dense A260–288/B230–255/C100–114 shows the separate return line before leaving
the network. Dense Dock and terminal contexts corroborate the phase ordering;
exact squad identity/clearance comes from package and hardware constraints.
Off-camera opponents, exact entrances and every intermediate kill are not
resolved by sampled frames. Authored geometry is not a safe landing or a
camera registration.

All88 banks and136 stream tags were extracted/decoded, normalizing to134
reference identities. Three complete query WAVs were scanned against every
reference; raw peaks, shuffled-time nulls and unmatched results remain in the
ledger. Direct VO event→Play→Sound paths were independently checked against
raw bank field bytes. Shared controller/action alternatives remain present.
[audio-ledger-v2.json.gz](audio-ledger-v2.json.gz) contains1005 observations,
13 reviewed supported identities/occurrences and their original source clocks.
The bounded trusted coverage excludes earlier map speech and other mission
stages; it is an external evaluator input, not candidate-declared coverage.

| Frozen network audio feedback | Intake | Candidate | Effect removed |
| --- | ---: | ---: | ---: |
| Compatible VO observations | 3 | 3 | 1 |
| Possible music binding, action role unresolved | 3 | 3 | 0 |
| Missing compatible VO observations | 1 | 1 | 3 |
| Outside bounded runtime coverage | 6 | 6 | 6 |

The candidate earns a causal ordering correction, **no audio-identity score
gain**. No synthetic test time is graded against recording time. Music's
unverified action/media role stays unknown; the removal result's three music
observations likewise become unknown rather than falsely scored absent.
[music-review.json](music-review.json) pins four authored allowed bits1/2/4/8,
their native eligibility references, primary Play/State and secondary
Switch/Stop/State actions. Original mask3→7→15 updates retain StartTick2044;
the candidate preserves this family5 retention contract and native mode2
arming. Release delay, exact selected bank branch, required State and audible
ending are not inferred from mask values or fingerprint offsets. Ascent has
no declared streamed media here; no fallback producer was invented.

One positive gap remains: original3304 starts F5:11 `seq_d_o2_s06`, and A has
16 distributed matching landmarks at280.64–284.10s. F5:14 shares its media,
while original output distinguishes11. There is no intervening C12 or F5
sensed completion;3294 is an unrelated thorium pickup. Network target echoes
at3274/3313 do not identify speech completion. The preceding sequence's
authored6.027s duration is not evidence of a server continuation timer.
Consequently neither simultaneous new speech nor a fitted delay was added.
The existing28/30/36s ship-scan stages also remain explicitly empirical policy.

Provenance and reproduction inputs are pinned in `validation.json`,
`final-source-hashes.json`, `artifact-hashes.json`, `recording-sources.json.gz`,
`source-integrity-complete.json.gz`, the independent test fixture and
`selection-context.json`. The latter joins ordinary activityb9fccac3/type648999f4
from the already corrected original1885 selection fixture; the newer raw
network derivative does not itself recover that selection. Both keep the
original pcap hash. Original captures and patch manifests are unchanged.
The reused target/revision interpretation is documented in
`notes/combat-checkpoint-protocol.md`; this task used no new ELF or client patch.
The reused capture-CA native evidence is identified by
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.

Bulk media, raw tags/banks, full subtitle text, PCM and frame samples remain on
`a3950x:/mnt/nas/srv/tmp/d1-story-av-20261022/{media,assets}/restoration/`.
The source scratch is regenerable from the immutable seed plus the exact
overlay; `source-archive-receipt.json` pins its verified NAS archive. The prior
accepted Guardian source archive was reverified before removing only its
regenerable scratch; see the separate Guardian cleanup receipt. Parent review
and combined exact-tree integration remain separate from this offline handoff.
