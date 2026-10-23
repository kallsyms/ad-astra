# Hangar Stakes226 — fresh second offline film review

No production, test or note change is selected. The three pre-decision questions
in [hypotheses.json](hypotheses.json) concern film identity/order, soundtrack and
actor ownership, and earned handoff/readmission. New source/viewing checks
corroborate the existing single-film policy and accepted C03 repair. They do not
add native audiovisual acceptance, soundtrack timing or playhead continuity.
The [prior report](../../2026-10-22-story-av-pass/hangar-stakes/README.md) and
historical automatic post-Cayde qualification retain their original scope.

[Source review](source-review.json) independently rehashes all nine complete
raw resources embedded in the unchanged fixture. It reparses the two
scenario-selected object tables and their joins against the prior full catalogue.
Node226 is `0f0a84cb/833234ad`, `cine_hangar:scenario_client`, scenario80c3e15f,
checksums `a3198561/d56dca6e`. Its raw phase array at0x3c contains only6859bd82.
Map2/state1 → entry80c3e163 → resource list80c3e168 → group0
`[80c3e169,80c4e00a]` owns F6 `0329a724:6:0`, config80c3e16b,
descriptor544/component80802286/authority8080254d. City Arrival and legacy
cinematic-category substitutions remain refused by the actual registration test.

The selected catalogue still has22 unique controllers and106 placement
occurrences: one F6,16 F12, and one each F15/F16/F17/F34/F39. Cold slices
0/8/16/17/24 contain the common21 sensors; only17 adds the film. There are no
standalone F1/F2/F5/F11/F40 producers. The retained full catalogue also contains
unselected duplicate movie object80c3f5a5; it is not a second selected film.
F59/F60 name/phase slots are not movie occurrences or lifetime ordinals. Visible
Amanda, Cayde, ships, dialogue/subtitles and score belong to film content; no
independent speech, music or combat producer is justified. No score decode,
fingerprint, acoustic identity score, clip timer or speech queue was added.

The bounded [viewing review](viewing-review.json) reuses zerohill's
[L3oovu93SGA complete Cayde recording](https://www.youtube.com/watch?v=L3oovu93SGA),
uploaded September16,2015 and explicitly labelled PS4. It is ordinary level26
gameplay with a level34 player and Tower/menu prefix, then the Hangar successor.
The label does not establish installed PS3 revision or native fidelity. The
other retained Shacknews recording ends without Hangar and is not a second
independent film reference. The [public Cayde transcript](https://www.ishtar-collective.net/transcripts/caydes-stash)
we rechecked stops at cache banter; it is not a Hangar timing/retirement oracle.

All58 retained overview frames from1111.110–1396.395 and34 new one-second
boundary frames1294–1316/1386–1396 were inspected across three contact sheets.
[Reused](reused-overview-manifest.json), [new](boundary-frame-manifest.json) and
[hash verification](frame-hash-verification.json) retain all92 frame files.
The video SHA256 matches the already accepted Cayde second-pass pin. This
sampled visual/subtitle review is not continuous listening. Complete video/PCM
remain on NAS; no video download, soundtrack extraction or whole-mission
fingerprint rerun occurred.

Results remains visible through1298, then dark/faded sky1299 becomes the bright
ship approach1300–1305 and hangar arrival1306–1316. The intervening overview
shows Amanda and Cayde discussing the modified drive and Eris's ship without a
gameplay HUD or new interaction requirement. Cayde's closeup1386–1387 precedes
the final hangar wide shot1388–1395;1396 is near black. The recording ends
there: it shows neither Orbit nor a Dreadnaught launch. Those nominal sample
times are not source PTS, native Started/Retired, player acknowledgements or
server-clock registration. The historical native Amanda/Cayde screenshot was
also inspected separately; no new RPCS3 trial occurred.

[Native recheck](native-review.json) verifies44 retained complete inner-body
hashes and independently rejoins selection/Current/F12/F6 order. It reuses the
[historical custom-server automatic226 evidence](../../../captures/ps3/analysis/20261011-cayde-stash-completed-status-exit-continuation/native-automatic-hangar-and-orbit/README.md),
not original retail replay. Normal Continue leads to selector387 for226;
Current17/Ordinal17/Kind0 is separate from F12 ContentOrdinal2. Ready-only480
precedes Started483/521. Playing529 → owned Started530 → owned Retired658 →
retired authority659 → terminal lifetime660 retains phase8/ordinal1/empty
phase/map−1, then natural Orbit without more input. The receipt preserves
zero Hangar awards and the original two Cayde awards/progression. Literal
native-field values remain separate from the prior reviewed semantic enum/
ordinal model; this pass adds no decoder or broader interpretation of the
retained Current refusals and copies no full outer/account/peer bytes.

The root-granted build lane ran a frozen three-test intake, then this bounded
cohort with owned Go temp, GOMAXPROCS2 and warm cache:

```sh
go test -json ./v2/internal/bap ./v2/internal/game \
  -run 'Test(HangarStakes|MissionCinematic|NativeCinematicResult|ScriptedDestinationCaptured)' \
  -count=1 -v -timeout=120s
go build -o /tmp/d1-mission-second-pass-20261023/hangar-stakes/d1-v2-server ./v2/cmd/d1-v2-server
```

[Checks](check-receipt.json) pass21 top-level tests/30 including subcases;
the intake's3 top-level/5 cases also pass. Tests use actual leased C03, selected
handlers, registered script/projector and successful writers. They cover cold
admission, two successive replacements and actual new F12 Started records,
Ready-only/foreign Current/player/movie/owner negatives, duplicate retirement,
failed whole-write/frozen retry, failed acknowledgement followed by another C03,
and completed-film restoration without replay. Existing captured cinematic-to-
playable and result whole-write checks run in the same bounded cohort. No new
lifecycle matrix, protocol helper or test was introduced.

[Fixed serving comparison](fixed-serving-comparison.json) proves every frozen
intake case passes in final, and all four fresh F12 acknowledgement witness
strings equal intake/final/priorv5 (two Hangar replacements plus the existing
second-Awoken-film case). These are invariant/witness comparisons, not a new
complete packet-output export or byte-for-byte writer equality claim. Three
of the prior four owned source leaves still match; shared story_generation
contains subsequent accepted changes in the immutable baseline, explicitly
distinguished from the earlier repair. The prior two damaging admission-prepass/
per-core-occurrence removal controls remain historical; they were not rerun for
this no-change decision. Current meaningful negative and failed-writer checks
actually ran. Neither those controls nor retained typed movie identity proves
native frame/audio continuity after reconnect.

Plain production build passes with SHA256
`6cb701c38bc4e011f5ac40b22ed91468dbaae974f1421242d4b604a88e4a33bd`;
compiler lane released. [Full delta](source-delta.json) verifies all3,820 files
equal the immutable strike-final seed with no additions, modifications,
removals or seed hardlinks. [Intake](intake-source-pins.json) and
[final pins](final-source-pins.json) agree, and22 local mission/shared film/
readmission/analysis files match the tested source. No changed-file bundle or
full repository archive is needed for this zero delta.

Exclusive scratch remains
`a3950x:/tmp/d1-mission-second-pass-20261023/hangar-stakes/source`; immutable
seed is `/tmp/d1-strike-second-pass-20261022/integration-final/source`.
Assigned NAS assets/media remain under
`/mnt/nas/srv/tmp/d1-mission-second-pass-20261023/{assets,media}/hangar-stakes`,
with original Cayde media reused in place. Scratch awaits root review. No
RPCS3, memory writes, client patches, account changes, commit or push occurred.
