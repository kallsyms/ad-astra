# Music trigger reconstruction worker contract

User asks for a best-effort music-only pass using visible objective progression,
enemy waves, interactions and travel to infer triggers. The previous audio pass
was too conservative where it required recovered native callbacks before making
an otherwise defensible reconstruction. Use GPT-6.1-Sol, xhigh. Own ONE assigned
ordinary Director strike at a time. Main coordinates/reviews shared integration.
No RPCS3, commit/push, credentials or unrelated cleanup in this offline pass.

Read AGENTS.md, the implementation skill and worker-prompt reference,
notes/mission-presentation.md and notes/video-encounter-reconstruction.md. Reuse
prior qualified guides, complete recordings, installed package exports, runtime
drivers and reports. Do not repeat full acquisition or the earlier VO pass.

Evidence roots:
- progress_logs/2026-10-22-audio-rollout/strikes/<kind>/
- progress_logs/2026-10-22-audio-rollout/assets/strikes/<kind>/
- progress_logs/2026-10-22-audio-rollout/strikes/inventory.json (source IDs,
  versions, ordinary nodes, exclusive files, initial package provenance)
- progress_logs/2026-10-22-audio-rollout/music-semantics/ (Wwise89 parser fix,
  allowed-choice masks, State/eligibility and stop/retained audio limitations)
- Remote a3950x:/tmp/d1-strike-audio-sources-20261022 contains videos/audio;
  source_context.py --source ID --times SECONDS ... samples precise frames.
- Remote a3950x:/tmp/d1-audio-rollout-20261022/strikes/<kind>/ contains media,
  banks, matcher data. Package view:
  /home/nickgregory/d1-nexus-population-20261016/packages .
- Current complete tested code seed:
  a3950x:/tmp/d1-strike-audio-integration-20261022 . Copy into your exclusive
  /tmp/d1-music-trigger-20261022-<kind> scratch; never edit the seed or peers.

Procedure:
1. Inventory ALL music controllers/policies currently implemented for this
   strike, plus matched passages and unresolved music from the previous pass.
2. For each distinct matched passage/transition, inspect sufficiently dense
   source frames before/after it. Record objective text/marker changes, actual
   interactions, wave arrivals, last witnessed enemies, boss phase/health,
   travel/room entry and completion. A fingerprint alignment offset is not a
   music onset. Distinguish first/last matching landmarks, heard passage span,
   loop/repeated passage and any actual transition evidence.
3. Compare independent recordings where available. Prefer event alignment over
   elapsed mission time: combat/travel speed differences can distinguish a wave
   or interaction boundary from a timer. Record event/cue intervals and gaps;
   do not fit a server delay to a single video or ignore conflicting footage.
4. Rank practical event hypotheses. A supported best-effort reconstruction is
   an acceptable implementation even if the retail callback is unrecovered.
   Explicitly state the chosen policy, confidence and strongest alternative.
   Do not stop merely because exact timing/State/causality lacks formal proof.
   Seek the smallest reliable existing earned mission event explaining footage.
   Separate an inferred gameplay trigger from uncertain media/command identity.
5. Join that policy to source-backed existing F5 controllers, masks/arguments or
   stop operations. Do not invent nonexistent bits, treat masks as ordinal, or
   duplicate native/cinematic audio. If multiple choices contain the same media,
   use gameplay context/authored predicates to choose a reasonable allowed
   policy. A global State uncertainty is a stated limitation, not automatically
   a reason to refuse a supported F5 activation. Truly unidentified command
   paths remain explicit gaps with the best ranked trigger hypothesis.
6. Implement defensible music-only changes in your exclusive script/definition/
   strike BAP files using existing typed helpers. Do not alter VO, enemies,
   objective gates, rewards or difficulty/quest policy. Music is retained state,
   not a once-only VO intent. Preserve active age across mask changes/refresh,
   qualify restart after wipe, and prevent old music leaking into later scenes.
   No experimental flags or replay constants. Coordinate shared changes first.
7. Exercise real registered logic, adapter/projector and selected writer where
   ordering matters. Test prerequisite withheld/delayed, duplicate/stale events,
   reentry/checkpoint and supported replacement connection/VM reopen. Force
   real publication for negative assertions. Use a removal/old-script control
   to demonstrate the check detects the defect while gameplay remains valid.
   Re-run audio feedback on the same reviewed coverage; report selection,
   media-compatibility and unresolved timing separately. Do not inflate a score
   by assigning synthetic driver time to the recording clock.
8. Report a concise per-strike music timeline/trigger table, source timestamps,
   chosen/inferred policies, implementation changes, tests and unresolved paths.
   A no-change result needs a completed event-based review, not just 'unknown
   native predicate' or 'few waveform matches'. Where identities are weak,
   inspect existing source-linked media/nearby passages before concluding.

Artifacts under progress_logs/2026-10-22-music-trigger-pass/<kind>/. Preserve old
reports; bulk media remains ignored/remote. Keep meaningful production tests;
archive report-only Go drivers as .go.txt. No per-strike test export env flags.
Shared files (strike_presentation.go, common scripts, central projectors/fixtures,
registries and notes) belong to root. Submit small reviewed proposals. New native
schema discoveries must be shared promptly. Ghidra needs a coordinator lease.
Co-located workers use distinct scratch paths and only stop their own processes.
