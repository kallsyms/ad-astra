# Combined story reconstruction worker contract

Use the existing Sol 6.1 xhigh worker. Implement and verify the one mission
assigned in coordination.json before taking another. Preserve unrelated and
prior uncommitted work. No RPCS3, commit, push or new gameplay trial in this pass.
The current request extends the completed offline strike workflow to story
missions, including enemy populations/schedules as well as presentation.

## Ownership and environment

- Own only your assigned mission script, definition, mission-specific BAP
  adapter/population/effect files and focused mission tests. Read neighboring
  implementations, but coordinate shared helpers and multi-mission files first.
  Add evidence under this pass's `<kind>/` directory. Record intake/final hashes.
- Root owns shared interfaces, content/controller maps, catalogues, common
  harnesses and shared tests, and integration. Ask for an explicit edit lease
  before changing a shared file. Suggest a narrow patch; do not work around the
  interface independently. Share new schema/source findings with affected peers.
- Six workers share a3950x. Make an isolated source scratch at
  `/tmp/d1-story-av-20261022/<kind>/source` from the immutable validated seed
  `/tmp/d1-story-av-seed-20261022`. Do not modify the seed or others' copies.
  Overlay your current owned files and requested shared updates. Use
  `GOMAXPROCS=4` for focused Go checks, not full repository checks per mission.
  Use the warm `GOCACHE=/home/nickgregory/.cache/go-build` and an owned local
  `GOTMPDIR=/tmp/d1-story-av-20261022/<kind>/go-tmp`. Cold caches on CIFS
  proved prohibitively slow. Root monitors disk headroom and removes only
  inactive generated cache entries when necessary; do not independently prune
  shared caches. Bulk assets remain on the NAS.
  A disk/link failure is infrastructure failure, never a passing behavior check.
- For assignments made after the 25-mission integration release, use
  `/tmp/d1-story-av-20261022/integration-25/source` as the validated source base.
  The earlier immutable seed remains historical evidence. Overlay current owned
  mission files and explicitly leased shared changes; do not import other active
  workers' unfinished changes. This release includes the source-qualified quota
  terminal opt-in and actual-owner public ambient takeover correction.
- Keep all new bulk videos, PCM/WAVs, frames and asset extracts on
  `/mnt/nas/srv/tmp/d1-story-av-20261022/{media,assets}/<kind>/` on a3950x.
  The Mac has only hundreds of MB free; do not download/build there. Remote
  system disk has limited headroom too. Reuse existing media/assets without
  copying or deleting them. Touch only owned processes and generated files.
- Ghidra is a serialized read-only resource. Ask root for the lease when source
  notes/code do not resolve a necessary semantic boundary. No client patches,
  gameplay memory writes, credentials or secrets are needed here.

## Reuse the current evidence and tools

Read AGENTS.md, the implement-destiny-missions skill and its worker prompt;
`notes/mission-presentation.md`, `notes/video-encounter-reconstruction.md`,
`notes/static-encounter-reconstruction.md`, `notes/encounter-native-semantics.md`,
and this pass’s `review-lessons.md` plus the strike/story rollout retrospective.
Use current notes before historical
logs, and qualify obsolete claims in early logs against later corrections.

Core reusable evidence:

- `progress_logs/2026-10-17-dialogue-darkness-audit/` inventories activity kinds,
  source identities and retail references. The October 17 presentation pass is
  a baseline, not a claim of video-confirmed playback.
- `progress_logs/2026-10-18-presentation-capture-regressions/` and
  `v2/internal/bap/testdata/retail-presentation/` pin actual retail behavior.
  Preserve and rerun relevant capture regressions. Custom-server captures are
  never retail ground truth. Track bounded input coverage and missing causes.
- `progress_logs/2026-10-21-model-video-comparison/complete-videos/` contains
  complete Guardian/Spire analyses; the Spire second-video and hill-climb logs
  preserve spatial/candidate corrections and controls. Use Sol outputs; do not
  launch another model comparison or treat old model narration as observation.
- `progress_logs/2026-10-22-audio-rollout/canary/` has the full Spire trial,
  including population/gate changes deliberately not previously promoted.
  Review those individually against current production before integrating.
- `progress_logs/2026-10-22-music-trigger-pass/` contains the final strike
  synthesis, independent review, native F11 contract, shared codec, audio-bank
  semantics and final exact-tree test receipt.
- `tools/encounter_audio_worker_prompt.md` is mandatory prompting guidance.
  Use the existing encounter workbench/replay/trial, source graph, volume,
  camera/render and audio tools. Extend them through shared ownership when
  necessary; do not build a parallel simulator or another matching pipeline.

Existing remote packages:
`/home/nickgregory/d1-nexus-population-20261016/packages`;
manifest report:
`/home/nickgregory/d1-destination-core-20260926/manifest-package-report.json`;
resolved presentation tags:
`/home/nickgregory/d1-presentation-pass-20261017/presentation_assets/complete-v2/tags`.
Earlier media and source helpers remain in
`/tmp/d1-strike-audio-sources-20261022`; F11 source extraction examples are in
`/tmp/d1-shared-f11-audio-20261022` and its durable report. Verify paths before
use. Use the archived scratch restoration receipts if an old path was moved.

## Combined mission workflow

1. **Establish the source contract.** Search version-appropriate guides,
   tutorials, walkthroughs and videos. Reuse qualified recordings; obtain a
   second independent playthrough where available. Verify mission/version,
   normal versus quest/alternate mode, source coverage, menus, deaths and
   camera gaps. Inspect actual frames and audio; do not label an unwatched
   recording as reviewed. Store full media/transcripts only in ignored remote
   research storage; retain compact hashes, event IDs and summaries in Git.
2. **Inventory all authored producers.** Resolve installed package revisions and
   blocks, scoped squads/actors, candidate alternatives, AI policies, placements,
   triggers, objectives, F5/F6/F11/F40 and other relevant event producers.
   Enumerate component families rather than music/audio names. Separate ordinary,
   quest/Taken/other variants and public prefab content. Each scoped enemy group
   needs a category: used, automatic/native, ambient, variant-only, unused or
   unresolved. Do not enable every catalogue group at once.
3. **Review the complete source recording.** Build an event/causal ledger of
   interactions, objective changes, enemy arrivals/clearance, wave intervals,
   deaths/retries, VO/subtitles and music changes. Use overlapping bounded
   chunks, then dense frames around uncertain boundaries. Event-relative
   comparisons between recordings distinguish progress from a timer; reference
   sample-zero and first fingerprint are not server activation times.
4. **Ground spatial matching.** Join visible entrances/landmarks and camera
   movement to the source-owned map, placement and squad candidates. Use the
   existing geometry/render/photo workflow iteratively where useful. Separate
   a witnessed portal crossing, first sighting, native allocation and exact
   squad identity. Hidden enemies or zero remaining quota do not prove a full
   kill. Do not turn a guessed landmark/door/coordinate into a prerequisite.
   Preserve independent map/client constraints when constructing test inputs.
5. **Join audio to actions.** Match subtitle identity/fuzzy text and extracted
   audio fingerprints; retain raw/null matches, evidence intervals and competing
   bindings. Review authored event/playlist/State semantics, including secondary
   ending actions. F11 complete masks, explicit zero release, same-descriptor
   retention and absence of a clock differ from F5. Extend source-qualified
   metadata through root; never invent choice bits or enable competing owners.
6. **Implement justified corrections.** Use existing mission helpers and typed
   state. Apply best-effort event anchors for adequately identified commands
   even when the exact retail callback is unknown. Prefer earned interaction,
   complete qualified cohort, existing phase or source-owned timer. Preserve
   native sequence delays, randomized alternatives and playlists. Do not fit
   unexplained video delays, remove unmatched existing behavior, claim a FIFO
   for independent VO controllers, or introduce one-off development flags.
   A missing current adapter anchor is not itself a reason to leave identified
   speech or music unimplemented. Inspect source volumes/monitors, startup and
   earned scene transitions; add a narrowly qualified input when supported.
   For each remaining identified gap, explain the actual competing producers,
   geometry or sequencing conflict that prevents a reasonable best-effort anchor.
7. **Run actual behavior and iterate.** Execute registered mission logic,
   adapters, actual projector and selected writer, plus existing offline
   capture/workbench feedback when available. Preserve an immutable intake and
   removal/misordering controls that demonstrate a real contradiction. Keep
   completion/rewards/quest progression separate from presentation scores.
   A hand-written effect list, updated constant or an empty unrefreshed outbox
   is not evidence of behavior. The ground-truth evaluator stays immutable;
   request a reviewed correction for an actual harness defect.
8. **Cover recovery and negative cases.** Check withheld/stale/duplicate inputs,
   generation changes, constructor/admission, actual refresh/replacement,
   departure, accepted wipe versus cancellation, retry and completion. Never
   admit a locked-room input merely because the script expects it. Retain
   music age where the family carries it; F11 has no playback clock. Distinguish
   fresh/retained intro and current-earned/historical ending. Preserve VO's
   one-shot ownership. Exact presentation additions may legitimately coexist
   with gameplay events; do not suppress arbitrary prefixes to pass a test.

## Completion handoff

Return a compact per-mission report with reviewed recording coverage, source
identities, group/wave inventory and proposed event timeline; changes or a
justified no-change outcome; actual before/after/control feedback; source hashes,
exact focused commands/results; full gameplay and lifecycle boundary tested;
remaining alternatives/unsupported branches; and shared lessons. Do not claim
full retail parity or audible/native acceptance from static publication tests.
Do not stop at an inventory when a supported correction can be implemented.
Root reviews and integrates, then assigns the next mission from the full ledger.
Before creating the next scratch copy, archive the closed owned source workspace
to the NAS bulk root with a manifest/hash receipt and verify restoration contents;
remove only that regenerable scratch after root accepts the handoff. Keep media
and source evidence in place. Do not accumulate 39 full build copies on /tmp.
