# Tower F40 command controls — 2026-10-26

The existing Tower Current24 controller `8cc31436:40:55`, catalog name
`vendor_performance_sensor_cryptarch`, received seven guarded typed S05
publications in trial `tower-f40-004`. Visual meaning remains **inconclusive**.
No native retained F40 command pointer or binding from this controller to the
rendered Rahool actor was qualified. An unchanged visible idle therefore does
not establish that either field lacks a visual effect.

The starting DB was an unchanged SQLite backup of the stopped Tower v3
fixture, with Brightness4 and Language-based subtitles preserved. The private
adapter required the exact session, core/generation, Current24, occurrence,
epoch, readiness and publication owner. It used the existing selected-account
writer and publication receipt. Its scoped tests included the real batch to
`writeMessages` path and changed-Current refusal before transport. Source and
binary hashes are in [the binding](tower-f40-004-trial-binding.json); no
production API or flag was added.

The live native catalog contained this exact F40 sensor and authority
`80800556`. The original typed Task3843912701, State3583924631, Generation1,
Arguments[] record matched the original reset S05. The controlled updates were:

| Case | Command | Actual frame | Record bits |
| --- | --- | ---: | ---: |
| A0 | unchanged Generation1 | 932 | 103 |
| B2 | Generation2 | 952 | 103 |
| A1 | original Generation1 resent | 973 | 103 |
| C2 | Generation2 repeated | 993 | 103 |
| A2 | original Generation1 resent | 1013 | 103 |
| D | Command absent, Arguments[] retained | 1035 | 7 |
| A3 | original command resent | 1058 | 103 |

The Generation1/2 records differ only at record bits 97 and 98. Full update
envelopes also have ordinary sequence/context differences. A null command is
the optional-field omission control; it is not a demonstrated command-clear
operation. Resending Generation1 after Generation2 is not proof that native
generation acceptance or graph state reverted.

[The wire/control proof](tower-f40-wire-controls.json) records exact payloads,
timestamps and video launch brackets. Three native/actor samples per case plus
three untouched samples retain one player address, physics owner, root,
actual camera pose/mode, selected-account receiver, seed, instance identity and
controller offsets across all 24 samples. Each block has a silent 15-second clip.
The [contact sheet](tower-f40-contact.jpg) shows clip seconds 1, 7, 13 for the
untouched control and all seven treatments. Rahool remains visible with idle
variation, while substantial intermittent raster artifacts also occur in the
untouched block. These frames provide no clear reversible response attributable
to the changed command field. They do not exclude a brief or subtle response
between sampled frames; the complete clips remain remote.

[Evidence hashes](tower-f40-evidence-hashes.json) retain the raw trace, full
samples, publications and videos. The closed independent raw trace is
`epyc2:/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/tower-f40-004/server/closed-evidence/decrypted_bap.jsonl`,
1,100,987 bytes, SHA256
`1a271fdb98c488f67957ee0a917fe76f841718c2c06d91a8a03b34e2013cd3a1`.
The [stopped receipt](tower-f40-004-closed-receipt.json) records its consistent
DB and private configuration snapshots. The request override was archived and
removed, and no world-time override was present. Only the owned client/server
were stopped. Originals remain preserved for review.

Scope: Generation1/2 and Command present/absent have an actual but inconclusive
trial. Other Generation values, Task/State alternatives, nonempty argument
pairs, argument omission and other F40 graph contexts remain not-run. This
trial does not validate the broader performance family or its catalog label.

## Root review addendum — 2026-10-26

Root independently hash-verified all 25 frozen original artifacts, decoded all
seven actual S05 treatments with schema80800556, and reviewed the contact sheet.
The exact wire controls were confirmed. Both field results remain inconclusive
under review IDs `root-environment-f40-generation-004` and
`root-environment-f40-command-004`; no visual field meaning was accepted.
