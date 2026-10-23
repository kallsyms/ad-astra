# Shield Brothers audio feedback repair — 2026-10-22

The ordinary strike now requests four previously missing narration controllers
at source-qualified route boundaries. The tank announcement waits for the
authored tank reveal trigger instead of Hold scene admission. Tank spawning,
combat, doors, scan interaction, retreats, completion and rewards retain their
existing producers. The shotgun quest remains separate.

| Cue | Installed controller | New owned boundary |
| --- | --- | --- |
| Tracking | `d1edbe7a:5:4`, `seq_hss_ovr_020_40` | Hold entry, `db5602f1:29:25` |
| Tank reveal | existing `d1edbe7a:5:5` | Tank volume, `db5602f1:29:28` |
| Bridge | `d1edbe7a:5:7`, `seq_hss_ovr_020_65` | Deck entry, `db5602f1:29:29` |
| Core approach | `d1edbe7a:5:10`, `seq_hss_ovr_030_10` | `ce021118:29:63`, `pt_enter_crux` |
| Munitions | `d1edbe7a:5:11`, `seq_hss_ovr_040_10` | Narthex entry, `db5602f1:29:31` |

These associations reconstruct the server policy from installed trigger sources,
dialogue identity and visual route context. They are not recovered retail server
code. [Trigger evidence](trigger-source.json) pins configuration hashes, source
arrays and manifest integrity. The coordinator integrated the four exact
[shared map entries](shared-map-entries.json) and shared fixture rows.

Two independent recordings support 17 audible asset observations. The final
registered runtime emits compatible controllers for 16; the remaining observed
bridge-clear line has an unresolved producer outside trusted coverage. The
baseline emitted compatible controllers for 11 and missed five. These figures
grade controller compatibility, not timing or audible client playback.

The full declared driver traverses 27 steps through Results. Four new focused
tests and existing Shield/native vehicle/checkpoint/source-registration tests
pass. Reinstating the old scene-entry announcement fails the real projection
negative check. Removing the bridge cue retains gameplay progression but loses
both recordings' bridge-output compatibility. See [analysis](analysis.md),
[hypotheses](hypotheses.json), [validation](validation.json) and
[controls](controls/controls.json).

Both source-linked music banks (20 streams), and all nine additional catalogue
references, were searched in both recordings. No music identity was promoted to
supported evidence. Music selection, native state producers, bridge-clear
dialogue and optional reminders remain open; unmatched fingerprints do not prove
absent playback. [Music review](music-review.json) retains the candidates and
controls.

Final evidence: [audio ledger](audio-ledger-final.json.gz),
[runtime](runtime-final.json.gz), [feedback](feedback-final.json.gz),
[baseline feedback](feedback-before-durable.json.gz),
[bridge-removal feedback](feedback-bridge-removed-durable.json.gz).
Earlier files remain as dated trial history. Raw media, subtitle text and frames
remain ignored on the remote host. No RPCS3 or new native gameplay trial ran.
