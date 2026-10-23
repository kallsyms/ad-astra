# Sunless Cell ordinary288 music pass — 2026-10-22

The ordinary strike now requests installed `cue0` after both owned Rune
interactions earn the Asylum defense, releases it when the existing defense
finishes, and requests `cue1` when the owned pit-descent volume admits Darkblade.
These are best-effort event policies with lower confidence in the specific cue
assignment. Both recordings support distinct defense and descent anchors; their
music fingerprints remain too weak to establish exclusive WAV identities.

| Event | Primary ETfPdyxnD34 | Secondary aulT5TxiYuQ | Implemented music |
| --- | --- | --- | --- |
| Rune interactions | First hack280; second hack325 | Second Scan460/hack470; next objective490 | Both accepted interactions start cue0, no arguments |
| Taken defense/travel | Taken415–505; Track Darkblade520 | Defeat Taken600; sustained combat620–760; Crypts820 | Existing earned final wave clear releases cue0 |
| Pit descent | Enter Cell700; dropping705; Defeat Darkblade715; boss725 | Enter Cell1050; falling1055; Defeat Darkblade1065; boss1100 | Owned descent starts cue1, no arguments |
| Death, retry, departure | Lifecycle policy, not a recording timer | Lifecycle policy, not a recording timer | Release; retry requires the defense/descent to be earned again |

`822c64ec:5:14/15` have empty source parameter tables. Their banks are shared with
other activities, whose masks are **not** transferred. Exact secondary-event
joins in [cue0-verified.json.gz](cue0-verified.json.gz) and
[cue1-verified.json.gz](cue1-verified.json.gz) select the release switch, perform a
native20s delayed Stop, and reset the shared music-active State. The server uses
marker255 and preserves those native tails. Cleanup is published before a new
start; steady restoration retains activation age.

Nineteen focused top-level checks pass, including four new permanent music tests
and an archived full-route driver. Actual selected-writer tests cover withheld,
duplicate and stale prerequisites, separate stop/start S05 stages, both checkpoint
retries, departure, proven boss death, VM reopen, primary replacement and Sword289
isolation. The VO-completed old script and isolated music-removal controls still
reach Results but fail the music serving check. See
[validation.json](validation.json), [controls](controls/controls.json), and
[the report-only driver](full-mission-runtime_test.go.txt).

The feedback ledger preserves all576 density60 candidate peaks across24WAVs and
two recordings, including shuffled-time nulls; none receives supported identity
credit. Before/final/removal feedback consequently remains ungraded. This is an
implemented source-backed F5 request policy, not a claimed audible playback pass.
The89 distinct reviewed frame times, source hashes, ranked alternatives and
remaining State/branch uncertainties are in [analysis.md](analysis.md),
[hypotheses.json](hypotheses.json), and [catalogue-review.json](catalogue-review.json).

Ordinary288 was validated offline. Sword289 retains its separate initialization,
script policy and quest behavior; prior VO, waves, objectives and rewards remain
unchanged. Other ordinary aliases share code but do not acquire a new validation
claim. No RPCS3, live server, commit or push was used.

## Conditional F11 ownership addendum

The coordinator's subsequent full-family scan, without the earlier music-name
filter, found mission-owned `822c64ec:11:16 ms_pandora` (schema80803116). The
23-controller catalogue reviewed above contains F5 bindings only; it did not close
all playback owners. The F5 reconstruction and tests remain preserved evidence,
but production acceptance is conditional on this newly discovered F11 path.
Shared report-only extraction is investigating its selector/config/bank relation
to cue0/cue1 before any simultaneous owner is added. See
`../family11-full-inventory.json` and the sibling shared-f11-audio report.

## Final F11 replacement

The F11 ownership review and new media matches supersede the conditional F5
candidate. Final production uses only ms_pandora; the full F5 candidate snapshots
remain under f5-candidate/. See [f11/README.md](f11/README.md) and
[f11/validation.json](f11/validation.json) for the current implementation and exact
receipt. The original tests/report above remain historical evidence.
