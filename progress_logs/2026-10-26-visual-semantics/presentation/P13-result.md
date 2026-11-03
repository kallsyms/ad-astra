# P13 — subclass reminder qualification, October 27

Root review 173 accepts the qualification as inconclusive. The canonical
`NewUserExperienceState.Entries` and `NewUserExperienceEntry.DefinitionHash`
visual cases remain **not-run**.

The unchanged solo Tower fixture displayed **Your Subclass**, instructing the
player to press Triangle to Upgrade. The actual Striker tooltip offered
**Triangle Details**. One ordinary Triangle entered the subclass editor, and
one Circle returned to Character with the banner absent. There was no node
purchase, XP change, field override or memory write.

The Triangle action ran at Unix 1793135020.2419195–1793135020.4677103; Circle ran
at 1793135076.438654–1793135076.6615262. Exact original screenshots, acquisition
brackets, hashes and trace identities are in `P13-qualification-result001.json`.
Its remote immutable bundle is
`epyc2:/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/trial-001/server/closed-nux-qual001/`.

Three original F39 authority records retain the same one-entry Tower state.
All 21 completely decoded C06 reports preceded the menu episode; no later
playable-world/report-flush boundary was qualified. Banner disappearance does
not establish an F39 acknowledgement or a field negative.

The concrete source follow-up decoded the full 8718-bit account-preference
bodies. The sole changed leaf is native 80801716 logical path0.1[0], an unsigned
word 2048→2064 (bit 0x10 added). C02bd514 carries exactly the resulting 1090-byte
stored body. Every other decoded setting, including helmet mode, is unchanged.
The server validates and persists that settings object independently of F39.
The bit's reader and meaning remain unresolved; timing alone does not identify
a subclass-reminder acknowledgement.

A bounded native pass recovered the constructor/global for the exact string
`new_user_experience_game_interface`, but its immediate code did not join the
banner label or setting bit. Partial Ghidra decompilations are retained as
limitations; exact raw windows provide the source evidence. No further runtime
is warranted without the reader or authored widget binding. See
`P13-settings-source-review001.json` and `P13-settings-source-artifacts001.json`.

Teardown left no RPCS3/private server process. Original launchers, normal DB,
profile config and stopped 172.30.235.10 endpoint were restored unchanged.
Bidirectional SQL EXCEPT checks found no change across 14 gameplay tables;
the disclosed preference-bit change exists only in the disposable trial DB.

## October 30 addendum — explicit Entries trial, root260

The exact `NewUserExperienceState.Entries` case is now **inconclusive** after
an executed fresh Tower trial. The private initializer delivered typed entries
`[7/empty, 1/cea2a020]`; whole packets and two coherent 712-byte native reads
agree on count2/cursor2. The pre-Tower interface had no active sequence after
ordinary editor acknowledgment. Post-admission native reads instead retained
a different active sequence, and the originals show Armsday and an unadorned
Character screen. Neither shows the intended Your Subclass banner.

The exact native source identifies command7 as queue clear, preserving the
active sequence, and command1 as a conditional start request. Those meanings
remain source-only. An active-sequence gate is a candidate explanation, with
no instrumented branch or exact text binding for the other sequence. All23
decoded C06 batches precede the later Character view; they do not qualify a
post-editor acknowledgment. `DefinitionHash` and all child/enum cases retain
their prior status.

The old own-name mismatch and AppleDouble build contamination were setup
failures before F39 delivery. The corrected trial reached Tower and ended its
owned emulator/server lifetime without cursor rollback or preference edits.
See [the closed result](P13-explicit-start003-result.json) and its linked
verified original archive. No further trial was started.

## October 31 addendum — distinct visible sequence, root267

Root267 accepts the exact `NewUserExperienceState.Entries` start/display path
observationally. The post-editor `[7,4]` control has no Sparrow prompt. A fresh
lifetime with `[7,4,1/bc9023a3]` displays **Sparrow Training** and its authored
Nav Mode instruction. Full native authorities, whole F39 packets and fresh
C03/membership joins agree with the exact selected sequence. The same emulator,
account and character were retained; the lifetimes, clocks and ordinary setup
remain disclosed cofactors. No Sparrow summon or progression action occurred.

The earlier Your Subclass attempts are useful negative controls, not discarded
passes: bit4 suppresses its first row, while clearing that bit permits an
automatic prompt even after an explicit abort. The distinct Sparrow sequence
has a separately qualified clear eligibility flag and is absent from the
default queue. Other command/child/enum cases remain held. See the
[compact accepted evidence](P13-entries-visible007-proposal.json).

## October 31 addendum — DefinitionHash selector, root269

Root269 accepts `NewUserExperienceEntry.DefinitionHash` observationally. The
sole hash change `bc9023a3` to `79e819a8` selects **Sparrow Training** versus
**Now in Nav Mode**. Complete coherent 712-byte native records differ only at
the four bytes of that hash; count3/cursor3 and all companions remain held.
Fresh C03/membership joins and resource generations qualify both lifetimes on
the same healthy emulator, account and character. No Nav Mode or vehicle input
was sent; the evidence qualifies authored content selection, not actual mode
or vehicle state. Content IDs remain separate from enum cases. See the
[selector result](P13-definition-hash-visible010-proposal.json).
