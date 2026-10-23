# City Arrival162 — October23 bounded film review

No production, test or note changes. All 3,820 source files still equal the
immutable strike-final seed. Four falsifiable content/handoff questions were
recorded before implementation in `hypotheses.json`; `outcomes.json` separates
corroboration, the failed raw-extraction attempt and remaining limits. This pass
adds no native playback, acoustic or playhead-continuity acceptance.

Read AGENTS, mission skill/worker prompt, second-pass contract, current City
section in `notes/guardian-intro.md`, presentation/reconstruction/native notes,
rollout retrospective, both October22 review lessons and the prior City report.
Existing current notes already preserve the applicable lifecycle and native
limits; no shared edit was needed.

## Source identity and film ownership

The complete current catalogue census agrees with the accepted installed-source
inventory and all retained provenance hashes: `city`, scenario `80c3e00a`, has
23 unique controllers across six scenes; `city_world`, `80c4e003`, has 21 across
four. City162 is `6eaf0959` / `cine_reveal`. Only City map3/state1/2 contributes
F6 `2fe7dbe6:6:0/1`, slices25/26: City/Traveler reveal, then Tower fly-in/welcome.
Both use authority `8080254d`. The separate `city_world` infrastructure supplies
no additional movie. Neither catalogue has F1/F2/F5/F11/F40 declarations.
Film characters do not create combat quotas, and no separate welcome/music
command is justified. Catalogue absence is not evidence of silence.

`audit-source.py` rechecks those complete catalogue/scene/provenance invariants
against the unchanged independent prior inventory. A bounded attempt to extract
only two scenario and two F6 configuration tags aborted in `tag_meta` with a Rust
foreign-exception error before writing any bytes. It was stopped without another
extraction route. `source-extract.log` and `source-extract-receipt.json` preserve
the exact command/tool hash/failure. The cause is unqualified; it is not a package
or production conclusion. **No fresh raw-byte verification is claimed for those
four tags.** `source-review.json` explicitly distinguishes reused accepted source
provenance from that failed attempt. No soundtrack decoder, cue timer or new
source policy was introduced.

## Qualified retained content boundaries

All 65 new samples/four contact sheets were reviewed, reusing existing media:

- SourceA `ZPjk3nulFu8`, complete2017 ordinary Destiny1 recording:944–960,
  980–999 and1080–1091 at1s. Retained parts start at180*N original seconds
  and are already1fps; no finer temporal resolution is claimed.
- SourceB `08xSOH_tZX4`, independent2020 edited transcript recording:670–689
  at1s. It qualifies film/subtitle order, not continuous gameplay cadence.

SourceA preserves reveal/fade, loading emblem948–954, second-film fly-in from955,
letterboxed welcome/terrace through997, loading from998, then visual Tower
onset1085 and playable TowerPlaza/HUD1086 onward. SourceB independently places
the welcome subtitles inside that second-film terrace scene before its fade.
The [2015 transcript](https://www.ishtar-collective.net/transcripts/a-guardian-rises)
was rechecked and agrees with the closing City/Tower welcome context. Exact
platform/client revision is unverified; installed PS3 source and original hardware
behavior retain priority over later videos and exclude D2 New Light conflation.

`viewing-frames.json` retains commands, source-video hashes and every frame hash;
`viewing-review.json` records qualification. These are nominal recording clocks,
not source PTS, native Current/C24/retirement or serving-time registration.
The long loading gap supplies no timer or successor override. Existing audio
assets remain available under prior receipts, but no fresh listening, waveform
identity/selection score or soundtrack extraction is claimed. Film-owned dialogue,
subtitles and score are not duplicated by F5/F11.

## Guardian successor, actual writer and fixed hardware oracles

The original PS3 `reassembled-city-arrival.jsonl` is already part of the immutable
seed, and its hash is unchanged. It supplies two Playing/Started2120 occurrences,
optional Ended1393 and owned Retired734; natural retirement does not require
Ended. The current policy keeps Guardian's ordinary Continue/City selection,
both films, final retirement/Countdown/unload and the client's Tower selection
separate. A stale City cannot claim Tower or replay Guardian combat/rewards.

Root granted a bounded build lane, released after compilation. From exclusive
`/tmp/d1-mission-second-pass-20261023/city-arrival/source`, with `GOMAXPROCS=2`,
warm `/home/nickgregory/.cache/go-build` and sibling `go-tmp`:

```sh
go test -tags offlineaudit ./v2/internal/bap \
  -run '^Test(City|OfflineCity(Entry|Phase|Result|Publication|Startup|Final))' \
  -count=1 -json
go build -o /tmp/d1-mission-second-pass-20261023/city-arrival/d1-v2-server ./v2/cmd/d1-v2-server
python3 /mnt/nas/srv/tmp/d1-mission-second-pass-20261023/assets/city-arrival/audit-source.py
```

All 17 top-level/40 total cases pass; focused run42.20s, plain build13.37s.
The same frozen test names and fixed-oracle diagnostic outputs equal the prior
completed run. The actual applied-load result window remains5/5 byte/context
exact without supplied dispatch. Explicit dispatch still gives phase
announcement5/5, final retirement3/3 and complete unload5/5. Immediate-clock
phase3/5, final retirement0/3 and unload4/5 remain the documented diagnostics.
Startup context/clock gaps and the entry event's unknown serial-seed qualification
remain unchanged; these results do not recover full retail scheduler timing.
`oracle-comparison.json` preserves complete diagnostic lines, original capture
hash and frozen log hash. No oracle was altered to pass.

Actual writer cases still require published admission, applied Current/load and
Ready+Started. A fully written phase1 load waits for its matching current C24;
C30/ordinary refresh, stale/future acknowledgements and unwritten load do not
start it. Duplicate acknowledgement retains activation age. Exact controller,
subject/player, Started witness and serial guards precede retirement receipts.
Frozen failure/replacement publication, pending Ended, once-only history41
whole-batch refresh and client-owned Tower handoff remain covered. No prepared
row is counted as successful output. The zero-input completion-edge inventory
remains excluded from acceptance, as in the prior cohort.

The prior three asserting removal controls remain historical evidence, not newly
rerun passes. The loadPending-only removal remains explicitly non-asserting
because other guards preserve the boundary. No new implementation changed, so
no mutation build or duplicate permanent test was needed.

Historical server-native P completion/Tower movement acceptance is reused with
its original custom-build, guarded travel/resume and combat/vitality assistance
limits; it was not rerun. It does not become new native playhead or audible
acceptance. `retained-boundary-pins.json` pins that proof separately from the
original hardware exchange and the video clocks.

## Exact handoff

`source-before.json.gz`/`source-final.json.gz` prove all 3,820 source files equal
the immutable seed; `mission.patch` and changed-file bundle are empty.
`handoff.json` pins compact report artifacts mirrored under the matching NAS
`assets/city-arrival/durable-report`. New frames/contacts remain under
`media/city-arrival`; original media, audio and capture artifacts remain intact.
No full repository archive, RPCS3, gameplay write, commit or push was performed.
Build scratch remains until root reviews/authorizes cleanup. Source extraction,
native scheduler, acoustic and playhead limits remain explicit. This is the
final assigned film; the worker remains available for integration questions.
