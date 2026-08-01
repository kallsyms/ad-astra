# 2026-07-26 Destination terminal-step and Ikora marker probes

## Goals

1. Recheck the working theory that Director destination availability follows
   completed/late campaign quest state.
2. Add the requested late or finale rows together and see whether all
   destinations become navigable.
3. Add `FRUIT OF THE GARDEN / Talk to Ikora` (step 10) alone and check for the
   alternating green/purple quest marker nearly straight ahead after loading
   the Tower.

The run root was ignored local state under
`.d1/runlogs/quest-destination-terminal-20260726/`. Only the three decisive
screenshots were copied to tracked `captures/rpcs3/` paths.

## Starting model

Prior notes already contained both positive and negative live controls:

- A coherent `The Dark Beyond` (`0x98c1`) quest runtime row plus matching
  selected reference unlocks the Moon.
- `A Stranger's Call` (`0x98dc`) unlocks Venus.
- A later `The World's Grave` (`0x98c3`) row by itself does not unlock the
  Moon.
- Regicide (`0x980e`) renders as a quest but does not unlock destinations.
- The full post-Dark-Beyond Moon Director/LZ state additionally requires the
  opaque selected-character `0x8150` and `0x8158` rows.

Those findings made "quest progression controls destinations" plausible only
in the narrow sense of specific gate/progression state. They did not establish
that adding arbitrary late or completed-looking quest rows unlocks their
destinations.

## Public hashes and active wire kinds

The official Destiny 1 manifest cache was version
`88857.20.11.05.1145-2`. Public hashes were resolved through the current active
kind table with:

```sh
python3 tools/item_kind_catalog.py \
  --lookup-public-hash <hash> \
  --kind-table-row .d1/quest-analysis/active-kind-table-80a5f241/80a5f241_ref-80801933_type-10_subtype-00.bin \
  --json
```

The combined pre-login fixture used:

| Requested line/step | Public hash | Active kind | Tail/support selector | Selected slot | Runtime key |
| --- | --- | --- | --- | --- | --- |
| `AGAINST THE HIVE / Chamber of Night` | `0x986ee4a7` | `0x98c5` | `0x1bc3` (inferred from the adjacent captured Against-the-Hive sequence) | 278 | `0x60000019d457b198` |
| `FRUIT OF THE GARDEN / Eye of a Gate Lord` | `0x077b61ac` | `0x98e0` | `0x1d8b` | 279 | `0x60000019d457b199` |
| `FRUIT OF THE GARDEN / The Black Garden` | `0x46a22710` | `0x98e6` | `0x1d8b` | 280 | `0x60000019d457b19a` |
| `THE DARK BELOW / The Wakening` | `0x12d665fe` | `0x98af` | `0x0000` (unknown) | 281 | `0x60000019d457b19b` |
| `HOUSE OF WOLVES / Queen's Ransom` | `0xfc66feb3` | `0x98d8` | `0x0000` (unknown) | 282 | `0x60000019d457b19d` |
| `ORYX / King's Fall` quest step proxy | `0x0ece2ad8` | `0x9864` | `0x0000` (unknown) | 283 | `0x60000019d457b19e` |
| `THE TAKEN KING / Regicide` | `0x3b110443` | `0x980e` | `0x0000` (unknown) | 284 | `0x60000019d457b19c` |

The official manifest classifies `Skolas's Revenge` (`0x8aa7cde7`) as an
activity, not an inventory quest step, so it cannot be inserted directly
through `/debug/quests`. `Queen's Ransom`, the campaign's final mission quest
row, was the closest actual House of Wolves quest substitute. The requested
`Oryx` label likewise did not identify an insertable quest-inventory row;
`King's Fall` was used as an explicit quest-step proxy. These substitutions and
the unknown zero tails limit conclusions about those individual rows, but they
do not weaken the combined test's primary conclusion that mere late-quest row
presence is not a universal unlock.

`FRUIT OF THE GARDEN / Talk to Ikora` resolved separately as:

| Public hash | Active kind | Tail | Selected slot | Runtime key |
| --- | --- | --- | --- | --- |
| `0xaaf54adb` | `0x98e5` | `0x1d8b` | 280 | `0x60000019d457b198` |

## Director A/B

Both runs used fresh `tower-solo-gold` SQLite state and inserted debug quest
rows before login.

Baseline:

- zero persisted debug selected-item references;
- selected-character init `0x7b`, context `2`, frame order `136`, payload
  length `23905`;
- Director displayed only Tower and Earth.

Combined:

- seven persisted debug selected references at slots `278..284`;
- selected-reference count `97` and metadata `(1,96,0)` on every added row;
- selected-character init `0x7b`, context `2`, frame order `62`, payload length
  `25479`;
- all seven runtime keys above occur in the decrypted BAP trace;
- Director still displayed only Tower and Earth. Moon, Venus, Mars, Reef, and
  the Dreadnaught were absent.

Durable screenshots:

- baseline:
  `captures/rpcs3/destinations/20260726-terminal-quest-probe/baseline-director.png`
- combined:
  `captures/rpcs3/destinations/20260726-terminal-quest-probe/combined-terminal-steps-director.png`

The overlay immediately above Tower differs between the two frames. It is not
a destination node; this test does not assign a cause to that overlay
difference. The destination node population itself is identical.

### Director conclusion

The broad theory is false: adding late or finale active quest rows does not
unlock all destinations. The refined model is that the client evaluates
specific gate quest rows together with coherent supporting progression state.
Earlier positive controls identify `The Dark Beyond` and `A Stranger's Call`
as gate rows; this combined negative shows their later questline rows are not
substitutes. The correctly tailed Fruit-of-the-Garden Eye/Black-Garden rows
were also negative, which is stronger than the rows whose support tails remain
unknown.

## Ikora Tower result

The Ikora-only database contained one coherent active quest row:

- `FRUIT OF THE GARDEN / Talk to Ikora (step 10)`;
- public hash `0xaaf54adb`;
- active kind `0x98e5`;
- support tail `0x1d8b`;
- selected slot `280`, selected-reference count `91`, metadata `(1,90,0)`;
- runtime key `0x60000019d457b198`.

The selected-character init was sent at frame order `80`, context `2`, payload
length `24321`, and contains the runtime key. The Director remained
Earth+Tower, as expected.

After the Tower loaded far enough to show the HUD, a clear green quest diamond
was visible nearly straight ahead, centered around screen coordinate
`x=619,y=449`:

`captures/rpcs3/quests/20260726-ikora-step10/talk-to-ikora-green-marker.png`

The existing stable Tower Plaza screenshot from the same `tower-solo-gold`
family, without the injected Ikora row, has no centered marker:

`captures/rpcs3/graphics/20260624-whitepoint-haze-fix-VERIFIED/tower-plaza-fog-removed-1.png`

This comparison confirms the presence effect, although it is not a same-build,
same-day Tower A/B: the fresh no-Ikora control on the current custom RPCS3
build hit an RSX fault before reaching the HUD.

The marker's green/purple alternation was not confirmed. Immediately after the
valid green frame, RPCS3 paused with the current custom build's known RSX/SPU
failure (`Unimplemented FP CAL instruction` plus SPU faults). Six nominal
one-second marker captures were therefore byte-identical paused frames. A
second RPCS3 attempt exited at character select after remote-pad input stopped
responding, so it supplied no additional Tower evidence.

### NPC-state conclusion

For this case, an active selected-character talk-to-NPC quest step is
sufficient to make the client render the Tower world-space quest marker. This
is an active objective/turn-in affordance, not evidence that the separate
vendor path has offered a brand-new quest. The existing Xander
selected-account/action-vector offer-path investigation therefore remains a
different open problem.

## Runtime and provenance

- Server: v2 `tower-solo-gold`, fresh database per variant.
- RPCS3: required custom local build, reported version `0.0.41-19545`.
- Boot target: installed `EBOOT.BIN`, byte-identical to
  `EBOOT.1.24.signon8443.signedmanifest.elf`.
- EBOOT SHA-256:
  `81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`.
- Patch provenance:
  `progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json`.

The emulator and the exact v2 server process used by the final Ikora session
were stopped after the experiments; the local BAP/HTTPS listener ports were
clear.

## Verification

- `go test ./v2/internal/bap ./v2/internal/debugapi`
- `go test ./...`
- `git diff --check`
- byte comparison of each tracked screenshot against its ignored run source
- JSON parse of the tracked EBOOT patch manifest
- final `tools/rpcs3ctl.py status`: RPCS3 not running
- final listener check: no process listening on TCP
  `8080`, `8443`, `10000`, or `30001`

## 2026-07-27 addendum: purple Ikora phase confirmed

The earlier interpretation of the green frame was incomplete. Green is the
ordinary vendor-icon phase and is not sufficient by itself to identify a quest
notification. The decisive signal is the same marker strobing to purple.

A fresh run was started from stopped RPCS3 and server processes under
`.d1/runlogs/ikora-purple-confirm-20260727/`. The v2 server used a new
`tower-solo-gold` database, and before client login it contained exactly one
quest row:

- `FRUIT OF THE GARDEN / Talk to Ikora (step 10)`;
- public hash `0xaaf54adb`;
- active kind `0x98e5`;
- support tail `0x1d8b`;
- selected slot `280`, selected-reference count `91`, metadata `(1,90,0)`;
- runtime key `0x60000019d457b198`.

The required custom RPCS3 build `0.0.41-19545` was restarted from scratch and
the client reached the Titan orbit/Tower route. During the live run, the same
Ikora marker was visually confirmed strobing from green to purple. This closes
the semantic proof boundary left open by the 2026-07-26 green-only capture:
the active selected-character `Talk to Ikora` quest step controls Ikora's
Tower quest indicator, and the purple phase is the quest-specific evidence.
The result remains scoped to the active objective/turn-in path; it does not
identify the separate selected-account path that offers a brand-new quest.
