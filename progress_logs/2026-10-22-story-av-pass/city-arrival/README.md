# City Arrival162 bounded cinematic audit —2026-10-22

Production is unchanged. The existing two-film City policy agrees with the scoped
installed source, original PS3 exchange and qualified closing recordings. One
mission-only actual-writer test adds the previously uncovered case of a fully
written second-scene load with no current acknowledgement yet. No F5/F11 cue,
spawn demand, soundtrack extraction, timer or successor override was added.
This is offline validation; no new RPCS3 acceptance is claimed.

## Source and presentation ownership

[The complete census](source-inventory.json) enumerates every family, without a
name filter: City scenario80c3e00a has23 unique controllers across6 scenes;
city_world scenario80c4e003 has21 across4. City has exactly two F6 controllers,
2fe7dbe6:6:0/1, authority8080254d, in map3/state1/2. Neither catalogue has F1/F2,
F5, F11 or F40. Each active film scene contributes one movie to the21 shared
controllers. Film characters and camera extras do not imply server spawn quotas.

[Source A](https://www.youtube.com/watch?v=ZPjk3nulFu8) is a complete2017 Destiny1
ordinary recording reused from the accepted Guardian intake. Fresh sampled
frames show reveal916–947s, loading948–954s, fly-in/terrace/welcome955–997s,
loading998–1084s and playable Tower at1086s.
[Source B](https://www.youtube.com/watch?v=08xSOH_tZX4) is an independent2020
edited transcript recording. It corroborates the two-film sequence and welcome
subtitles; it cannot establish continuous gameplay cadence or exact PS3 build.
The [2015 transcript](https://www.ishtar-collective.net/transcripts/a-guardian-rises)
places the welcome within the closing City/Tower scene. Installed1.24 source and
hardware behavior outrank later video versions. See [qualified review](source-review.json),
[A contact sheet](source-a-contact.jpg), [B contact sheet](source-b-contact.jpg)
and deterministic frame/hash/clock receipts. No video seconds are converted into
serving delays or native scene coordinates.

Fresh audio input is unavailable to this worker, and the earlier complete Sol09
review explicitly lacked audio. Original audio files remain available and hashed
in [media reuse](media-reuse-receipt.json). This audit claims subtitle/film and
native lifecycle ownership, not fresh listening, soundtrack identity or waveform
coverage. F6 remains separate from F5/F11 cue grading. Catalogue absence alone
is not evidence of silence. No mismatch justifies duplicating internal film audio.

## Actual lifecycle and independent oracles

The original [hardware exchange](../../../captures/ps3/analysis/guardian-intro/reassembled-city-arrival.jsonl)
contains two Playing transitions, both Started2120 witnesses, Ended1393 and
Retired734 feedback. Later initialization can repeat a retired record; it is not
another completion. Natural retirement without Ended remains covered separately.
The server preserves these boundaries:

- First film waits for published admission, applied Current/load and player
  Ready+Started. Readiness itself may precede load completion.
- Second film waits for its own actually written applied load and matching C24.
  C30/ordinary refresh, stale/future acknowledgement and unwritten load do not
  start it. Duplicate acknowledgement retains activation age.
- Owned Started/Retired feedback has exact controller, subject, nested player
  and increasing serial checks. Each whole-write retirement receipt releases
  the next phase; final Retired, Countdown and unload remain separate stages.
- Replacement/failure retry retains frozen occurrence bytes and age, rebinds
  actual load acknowledgement to the new manager and preserves pending Ended.
  History41 commits once through its independent whole-batch refresh before
  fly-in; no new combat reward is added. The ordinary Tower selection stays
  client-owned; stale City cannot claim Tower.

The original actual-handler/writer oracles remain unchanged. The applied-load
result window is5/5 exact without dispatch adjustment. Explicit supplied dispatch
matches phase announcement5/5, final retirement3/3 and unload5/5. Immediate
unload matches4/5 because of S05 clock; other startup clock/context limitations
remain documented in [current notes](../../../notes/guardian-intro.md#city-arrival).
Those diagnostics are not full retail scheduler parity. Historical native
[completion proof](../../../captures/rpcs3/analysis/20260917-guardian-city-arrival/p-completion-proof.json)
is reused with its original assists/build limits, not revalidated here.

## Validation and controls

[Final validation](validation.json):40 meaningful cases,17 top-level tests pass
against the isolated integration25 base and exact current City sources. The
new test writes phase1 load before any current C24, checks actual encoded F6
clock/one-shot behavior, and prohibits extra F5/F11 records. Existing writer,
replacement, history/reward, original-capture and unload cases remain green.
The optional zero-input completion-edge inventory is excluded from acceptance;
it was present but empty in the initial baseline run.

Three [removal controls](controls.json) fail at the intended assertions: early
start without current C24, advancement before retirement receipt, and retirement
without Started. Removing only the local loadPending guard is non-asserting
because other publication guards still preserve the boundary; no detection
credit is claimed for it. Every mutation was restored before the final cohort.

The only new code file is `v2/internal/bap/city_arrival_av_test.go`. All25 pinned
source/fixture files match the tested tree exactly; there is no shared lease or
production delta. Beyond the Go seed, the427KB original City capture above is
required for the offlineaudit cases. Bulk media remain on NAS. No commit/push or
new native run was performed.
