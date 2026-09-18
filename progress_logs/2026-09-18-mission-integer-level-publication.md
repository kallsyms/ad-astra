# Conditional mission integer-level publication — September 18, 2026

This corrects an unsupported addition in the earlier mission-level publisher:
ordinary XP updates no longer repeat integer root3.0. Real level crossings still
publish it. The current persisted rank is compared with the integer rank from
this main connection's last **successfully written** p0 character state, scoped
by actual parent and character resource keys. Initial full state supplies the
baseline; database current rank is not substituted for prior client state.

The observer runs after the complete transport write succeeds. Failed writes do
not mark a crossing delivered, and the next publication retry still includes
its integer. Later successfully written full initializations replace the cache
entry, including reuse of the same wire identity. Sparse fractional-only packets
leave it unchanged. Unknown baselines fail explicitly. Existing monotonic
resource sequences, committed-award idempotency and current-DB retry values are
retained. No profile or live process was modified during implementation.

## Native policy evidence

June16 `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`:

| Main frame | Integer3.0 | Fractional3.1/2 | Interpretation |
| --- | --- | --- | --- |
| 1613 | 3 | 3.042 | Initial Restoration rank |
| 3165 | absent | 3.046 | Ordinary combat XP |
| 5331 | absent | 3.312 | Quest XP, no rank crossing |
| 5340 | absent | 3.672 | Mission XP, no rank crossing |
| 47604→48638 | absent→4 | 3.999→4.0025005 | Actual Dark Within combat crossing |
| 60759→60771 | absent→5 | 4.996667→5.5257144 | Actual Warmind completion crossing |

The Restoration3.312/3.672 examples never crossed a level and cannot justify
omitting integer updates at genuine crossings. The earlier unconditional
integer refresh also had no native basis at ordinary awards. Both mistakes
are avoided by tracking actual successful publication.

## T observation and causality limit

T first kill is primary1412 at1789723118.054094. Outgoing main1414 at
1789723118.069618 contains integer14, fractional14.8845558 and display fraction
.8845556, with central stored Grimoire120/emblem826. Other build fields,
including Light and equipment, are absent. Its complete25-byte child body is
`1c0000007505b89c9282dc4e48000cfd89c8f3000000f1833a`.
There was no rank crossing. Death incident1470 is1789723139.704468,21.650374s
after the kill. The owner's post-death old component read failed its identity
checks because the allocation was freed/reused; it cannot prove a prior
vitality reset. No concrete integer-field consumer side effect was established.
**This is native-pattern correction, not a demonstrated vitality/death fix.**
A live first-kill comparison of valid current player limits remains the owner's
next diagnostic step.

The baseline reader was separately checked read-only against actual initial
T frame49 (1616-byte body, rank14) and M frame39 (1616-byte body, rank40), both
at parent4000000007bad13f/character200000000ef35ec8. No live files were changed.

Tests cover byte-exact native3165 sparse output, native initial/full packet and
true crossings, missing-baseline rejection, scoped identities, replaced initial
state, a failed crossing transport followed by successful retry, same-rank
omission after success, central projection preserving absence, and newer XP
winning over an old receipt. Synthetic completion/quest tests now publish an
initial world rank before exercising their isolated award paths. Full BAP tests
passed17.162s; focused checks passed after additional scope assertions.

The local installed staticcheck0.4.7 crashed on the current Go toolchain; the
repository's staticcheck0.8.1 reported only the existing Warmind capitalized
error at warmind_initialization.go127 (already corrected separately on main).
No new finding was reported. This audit used the Go wire decoder and did not
perform new client/ELF analysis.
