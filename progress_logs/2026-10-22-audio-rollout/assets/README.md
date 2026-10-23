# Offline audio asset rollout, October 22

This cohort joins source-qualified PS3 sequence/controller metadata to actual
soundbanks, WEM payloads and decoded reference audio. It supplies offline evidence
for the full Garden's Spire repair canary and fourteen ordinary strike kinds.
It does not establish whole-mission audible parity or any server trigger.

## Ready evidence

- [Garden's Spire bundle](gardens-spire-mission.json.gz): 46 non-null controllers,
  39 sequences, 25 banks and 41 decoded streams. This includes primary registry
  `3d68033c` and the two source-bound Iron Line announcement contexts. Full text
  remains in ignored worker input; the durable bundle has subtitle digests.
- Garden [video A](gardens-spire-matches-a.json.gz) and
  [video B](gardens-spire-matches-b.json.gz) each scan all 41 references. These
  extend the October 21 six-descriptor/23-stream feasibility trial. Preserve
  distributed support and shuffled-time controls; peaks are unreviewed candidates.
- Every `strikes/<kind>/` contains `mission-bundle.json.gz`,
  `catalog-bundle.json.gz`, `mission-matches.json.gz` and `scan-receipt.json`.
  The mission scope follows every supported non-null sequence in the selected
  primary registry, beyond the 53 previously configured cue bindings. Catalogue
  fallback retains shared/public controller scopes. Null sequence bindings are
  still documented in the [intake inventory](../strikes/inventory.json).
- [Strike summary](strikes/summary.json) pins bundle hashes and source IDs;
  [shared media](strikes/shared-media.json) reverses waveform IDs to every
  selected mission/controller/tag alias. Secondary recordings use
  `strikes/<kind>/recordings/<source-id>/` with their own scan receipt. The [secondary summary](secondary-scan-summary.json)
  retains 15 completed additional recordings across 13 strikes; the unstaged
  Shadow Thief alternative remains an intake limitation.
- [Source intake](../strikes/inventory.json) owns recording, platform, voice,
  version, branch and clock qualifications. An ordinary strike label or video
  upload date does not resolve those questions.

| Strike | Non-null F5 controllers | Banks | Stream tags | WAV references |
| --- | ---: | ---: | ---: | ---: |
| blighted-chalice | 7 | 28 | 28 | 23 |
| cerberus-vae-iii | 12 | 6 | 14 | 14 |
| devils-lair | 34 | 19 | 39 | 39 |
| dust-palace | 20 | 7 | 29 | 29 |
| echo-chamber | 11 | 26 | 26 | 23 |
| fallen-saber | 45 | 61 | 81 | 75 |
| nexus | 12 | 12 | 18 | 18 |
| shadow-thief | 15 | 25 | 39 | 34 |
| shield-brothers | 18 | 39 | 59 | 52 |
| summoning-pits | 16 | 16 | 37 | 37 |
| sunless-cell | 16 | 34 | 56 | 53 |
| undying-mind | 14 | 5 | 18 | 18 |
| will-of-crota | 24 | 31 | 44 | 41 |
| winters-run | 18 | 18 | 20 | 19 |

## Extraction and joins

The strike catalogue union contains 317 sequence resources, 410 descriptors,
404 distinct banks and 651 streamed package tags. All 1,451 requested payloads
passed 1,348 compressed-block SHA1 checks against manifest
`71b93e17069eeaa6288da7ceb4abc12a295fe5dea887dd33d8de1a875d3203c0`.
The 651 tags decode to 579 unique Wwise waveform IDs; all aliases have equal
payload and decoded WAV hashes. Bundles merge a basename only with equal,
non-null decoded hash and media ID, retaining every `media_tags[]`, `payloads[]`,
controller source tag and provenance entry. Conflicting or unverified aliases
are rejected. The independent [corpus review](../review/corpus-join-smoke.json)
smoke-builds all 28 mission/catalogue ledger joins.

The version89 banks contain BKHD/HIRC chunks and, in 401 cases, STID. No selected
bank contains DIDX/DATA embedded media. Every descriptor primary ID resolves to
an actual CAkEvent, and every declared stream media ID occurs as a bank source
ID; see [bank joins](bank-join-validation.json). This establishes identity and
membership. It does not establish which primary or secondary event can reach a
stream. In particular, the alarm bank includes a secondary release sound. All
reference/controller occurrences retain `media_event_role_unresolved: true`.

The ascent descriptor `80ac2a1f` points to the 70-byte bank `80ac2625`, containing
two empty events and no sound objects/actions/stream list. This is a declared
empty event bank in the installed PS3 cohort, rather than a missing extraction.
The auxiliary descriptor field at +1c remains unresolved. English primary and
alternate subtitle roles remain source triples, not a recovered selection rule.

Receipts, payload inventories, decode reports and compact bank objects are
retained under [Garden evidence](gardens-spire-mission/receipt.json.gz) and
[strike evidence](strikes-all/receipt.json.gz). The
[toolchain/media report](toolchain-and-media-validation.json) pins the owned
extractor/compression libraries and vgmstream r2117 decoder. The extractor and
libraries were copied to owned scratch before running; shared extractor caches
were not mutated. All 404 strike banks parse with the isolated
[big-endian wwiser correction](../music-semantics/README.md), with no skipped or
error XML region. This does not close global init buses, native argument
eligibility, alternate speech selection or complete audio policy.

## Fingerprints and reproduction

The [reference index](fingerprint-index.json.gz) describes 579 cached waveforms
and 434,880 landmarks. Reuse verifies waveform SHA256, cached-array SHA256,
audfprint Python source hashes, preprocessing-wrapper source hashes, density,
11025-Hz sample rate and frame hop. The [cache controls](cache-controls.json)
show exact reference-result equality on all fourteen primary scans after adding
the stronger code guard, plus rejection of changed density, old preprocessing
code, changed waveform and changed cached array. Zero-landmark references remain
explicit in the toolchain report; no fingerprint is not proof of absent playback.

Bulk inputs remain on the authorized research host under
`/tmp/d1-audio-rollout-20261022/`. Full-text source bundles, raw banks, streams,
WAVs, arrays, full XML, query audio and source videos remain ignored. Compact
receipts and waveform/source hashes are durable; that scratch is a reproducible
cache. The complete manifest-selected package view was
`/home/nickgregory/d1-nexus-population-20261016/packages`; stale removed tower
symlinks were not used. Generic commands and their scope limits are documented
in [tools/README.md](../../../tools/README.md#sequence-audio-subtitles-and-visual-effect-dependencies).

Primary scans cover the selected registry's declared streams; all catalogue
ambience was not scanned without a specific unresolved passage. Matching only
back-projects reference sample zero. Audio support, audible onset, subtitle
visibility, sequence age, primary/secondary event direction, and server
activation remain separate observations. Client-owned beat/segment transitions
must not become invented server delays. No emulator or production mission change
was used to prepare this evidence.
