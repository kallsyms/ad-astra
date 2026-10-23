# Last Rites265 second offline pass — 2026-10-23

An earned early Lens checkpoint restart now replays the short source 3 cloak cue.
Fresh viewing shows it both on initial entry and after a fall/wipe; the prior
first-entry-only policy omitted the repeat. The existing committed retry event
owns this replay, after the shared native reload and fresh Ready/Started barrier.
A separately published stop 255 precedes start 0, because repeating marker 0 alone
retains playback age. No dialogue queue, delay, phase or population gate is added.

The final suite passes **228 cases / 57 top-level tests**, and the plain server
build passes. Old-policy and missing-stop controls fail the new encrypted-writer
assertion. The three-file code overlay and separately leased current-note patch
are pinned. No RPCS3, native gameplay acceptance, commit or push was performed.

## Content questions and evidence

[hypotheses.json](hypotheses.json) freezes four content questions before controls,
then adds the fifth replay question after fresh viewing and before implementation.
The scope remains normal node 265, selection `953d15fb/648999f4`, level 33,
scenario `8108e00b`. Carry/deposit, coffin, reconstructed180-second survival, fresh
F28 extraction, rewards and Results remain unchanged.

1. **Can stealth/detection now supply warning 6?** A deeper source join follows
   holder entity `810960a6` into component `810960c3` and periodic pattern
   `810960d0`. Its native 0.25s pattern decrements accumulator `fdd022c8` by 5,
   conditionally adds 20 and compares against 100/0 before threshold effects.
   Complete nested actions retain unresolved entity predicates and quota ranking;
   attached entities `81096104/05` lie outside this extracted definition cohort.
   This is a client-local status/effect path, not an authenticated server
   detection input, proximity radius or timer prescription. The six F40 bound
   targets likewise do not recover original task arguments/status/completion.
   Warning6 and failure scheduling remain gaps.
2. **Should funeral/Taken supply or clearance change?** Both dense contexts show
   funeral performers, essence/exposure and later Taken combat as separate
   boundaries; combat continues during incantation. Neither visibility nor
   multiplayer/off-camera activity identifies exact F1/F2 ownership or a refill
   budget. The refreshed [Prima guide](https://primagames.com/news/destiny-taken-king-last-rites-story-mission)
   corroborates survival until rescue, without an extermination requirement.
   All 77 population dispositions remain:22 used finite F1,35 unresolved F1 and20
   unresolved fixed F2. No actor population, quota or kill gate changes.
3. **Can incantation 23 or closing 25 safely acquire new producers?** Fresh
   native-width context corroborates incantation before teleport, rescue 24 after
   teleport, and closing 25 later during resident gameplay. The
   [Ishtar transcript](https://www.ishtar-collective.net/transcripts/last-rites)
   (recorded 2016-03-18) agrees on order. Complete prior sequence incoming references
   supply no new qualified reportable earlier event or finished-voice/queue
   owner. The current expiry can admit immediate F28; Results later stops the
   gameplay clock. These concrete conflicts remain; no timer/FIFO/coarming fix.
4. **Do music or film ownership change?** The complete scoped census remains
   50 F5, zero F6, one F11 and six F40. External loading voice and B's uploader endcard
   are separate from mission ownership. The three positive F11 observations
   retain real reference landmarks 388–521s, before ending 32's528.8536s stem trim;
   positive recording support is 1324–1428s during combat/incantation. Extrapolated
   reference-zero offsets 907/936s are not observed arrival/onset/activation.
   Choice16 stays supported.1/4/32 retain disclosed event/arrangement interpretation;
   2/8 remain unselected, State and the secondary45s Stop remain native-owned.
5. **Should early committed retry repeat source 3?** A946 and986 show the same
   source 3 subtitle, separated by fall974/wipe978/reentry. The source owns a 2.5s
   mode 0 primary action at zero delay; following source 4 at 990 and5 at 994 are
   separate controllers. The old repeat fingerprint remains candidate/unscored;
   this new visual/source evidence is recorded separately from the frozen ledger.
   Only the previously issued cloak cue is re-earned on a committed Lens/key
   retry. Cancelled wipe, ordinary observer return, duplicate retry, funeral/
   survival checkpoints and legacy journals lacking its cue/AV marker do not
   acquire early speech. Its native action/subtitle/audio ownership is unchanged.

[stealth-performance-source.json.gz](stealth-performance-source.json.gz) retains
complete selected controller/entity/component/pattern objects and source hashes;
[selected-voice-source.json.gz](selected-voice-source.json.gz) retains the exact
source 3 action and neighboring disputed cues. These bounded joins do not claim
universal absence of an indirect native producer. Source population scope is
57 unique F1/20 F2; raw inheritance can repeat a key. No scalar-only capture absence
or quota-consumption-as-death/refill conclusion is introduced.

## Fresh viewing and preserved oracles

The original complete video/audio/source/match bundles were reused. This review
inspected **111 frames / six windows / 12 contact sheets** at the retained video's
native 640×360, improving on the prior 320×180 contact context. All frame/contact
hashes were checked; [reviewed-frames.json.gz](reviewed-frames.json.gz) records
every path, time and qualification. This is sampled visual review, not continuous
playback or subjective listening. No full recording was downloaded, re-extracted
or fingerprinted again.

| Window | A media seconds | B media seconds |
| --- | --- | --- |
| Stealth |946–1006,4s step|142–198,4s step|
| Coffin/exposure |1220–1250,2s step|356–386,2s step|
| Incantation/rescue/closing |1400–1469,3s step|500–569,3s step|

A is [t0xarbgTlNw](https://www.youtube.com/watch?v=t0xarbgTlNw),2015-09-18,
1,671s, normal33/level40 solo qualification retained. Its other mission/Tower
prelude 0–810 is excluded. B is
[1ebh9uGcftk](https://www.youtube.com/watch?v=1ebh9uGcftk),2015-09-16,590s,
normal33 co-op level39/38. B's external endcard 569 is excluded and Results are
absent. Exact platform/build remain unproven. Media0 equals YouTube0; no
video/native/server clock registration exists. Original media receipts, reviews,
match/null decisions and reports are unchanged.

The [inventory reconciliation](inventory-reconciliation.json),
[music landmark receipt](music-landmark-recheck.json) and
[evidence review](evidence-review.json) retain broader source dispositions and
the distinction between source capability, visible bodies, live allocation,
native death reports, audible media and causal activation.

## Checks and exact handoff

The new [mission regression](../../../v2/internal/bap/last_rites_second_pass_test.go)
uses actual authenticated normal C03, Current/Ready/Started, collector/projection
and encrypted selected writer. The committed retry itself is an **explicit typed
checkpoint-boundary premise**, not a fabricated Last Rites reload packet. Shared
native barrier regressions are included in the focused run. Existing complete
coffin ACK bytes and original ownership/stale/duplicate guards are unchanged;
other generated requests retain their original known-schema fixture limits.
Earlier assisted native completion remains historical, without extension here.

The writer proof records one initial source 3 start, then a separately written
`[255,0]` replay with a fresh StartTick at the committed early retry. The actual
writer test fails against the immutable old policy. A marker-only candidate also
failed because age persisted; the final missing-stop control reproduces that
failure. The shared stop/start helper supplies staged native applications, with
no changed helper/interface. A separate control keeps the earned16 predicate but
publishes aliased word32; the original actual-writer assertion rejects it despite
the shared descriptor/bank. All control source was restored before final checks.

The unchanged 31-step contract driver is exactly equal to both current baseline
and prior candidate: 14 presentation emissions and 506 population records. The
existing complete actual-writer output is also exactly equal to current baseline
and prior output: 149 presentation records and 255 population records. These frozen
drivers omit retry; they do not score the new replay. Both unchanged evaluations
remain **11 compatible F5 / 11 missing F5 / three ungraded F11 / 350 weak/unmatched**.
The new event-relative replay proof carries the improvement independently.

[validation.json](validation.json) records exact commands, results, control
classification and fixed oracles. [final-source-pins.json](final-source-pins.json)
proves the immutable 3,820-file seed plus exactly three owned files matches all
3,821 tested files. The code [patch](changes.patch) and
[changed-file bundle](changed-files.tar.gz) contain only Last Rites Go/script
changes and the new focused test. Separate [docs.patch](docs.patch) /
[docs-pins.json](docs-pins.json) update the exact leased
[current note](../../../notes/last-rites-mission.md), preserving historical native
scope. Bulk media/source remain in the original NAS namespaces plus this pass's
`assets/last-rites` and `media/last-rites` directories.

All Go commands finished and the build lane was released. No emulator/server/
assist was started. Owned source/temp/binary remain pending root acceptance.
Detection/failure, fixed actors/performance routing, incantation/closing producers,
native State and audible timing parity remain explicit limits.
