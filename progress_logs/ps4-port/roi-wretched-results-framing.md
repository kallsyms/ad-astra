# 2026-12-02 — PS4 Wretched Eye Results reward framing

The completed [Wretched Eye trial](roi-wretched-kovik-native.md) showed empty
player tables on both Results tabs and on reopening Previous Mission Summary.
The same run stored one award, staged two owned items and transferred both to
the backpack on Continue. The activity trace still contains the correct
statistics and Results transition. SHA-256 of the original activity trace is
`084005f590037c1be71cd39f3128bfa0450bed103c6118bc613ab677be35dcb8`.

| Orbis 56578 trace | Frame | Record | Observation |
| --- | ---: | --- | --- |
| Wretched Eye | 5971 | `4786c0e0:15:0`, 783 bits | 27 kills and 23 deaths. The sparse update leaves the character key and rewards untouched. |
| Wretched Eye | 5977 | `4786c0e0:15:0`, 656 bits | Two reward entries. The native descriptor reads only 460 bits before encountering a misaligned tail. |
| Wretched Eye | 6101 | `4786c0e0:16:3` | Results lifetime published after the countdown. |
| Download Complete | 5420 | `4786c0e0:15:0`, 783 bits | The same sparse statistics shape delivers 34 kills and 14 deaths. |
| Download Complete | 5425 | `4786c0e0:15:0`, 20 bits | The present-empty reward vector contains no item wrappers. |
| Download Complete | 5477 | `4786c0e0:16:3` | Results lifetime published. The native page displayed the statistics. |

The exact Download trace digest is in the
[positive native completion receipt](roi-download-native-completion.json).
The [PS3 June 16 hardware reward record](../../captures/ps3/analysis/20260912-mission-reconciliation/reward-record.json)
supplies the independent three-field control.

The build 56578 executable (ELF SHA-256
`672f03411c0503dfbcda804cbb9fb27cdd9a8d73a8bcb71bf0c4f688073b0833`)
declares four mandatory fields in tagged reward wrapper `808019a8` at
descriptor anchor `013b0b88`. Native offsets `+0`, `+b8`, `+bc` and `+c0`
carry nested `80801732`, biased quantity32, biased kind16 and raw32,
respectively. The earlier encoder serialized the first three fields.
Native `01171b50` calls the wrapper copy `01171e00` at each of four slots
starting at `+138`, `+200`, `+2c8` and `+390`. At `01171fd0` and `01171fd6`
that copy reads and writes each wrapper's `+c0`. The scoreboard initializer
`010d7050` stores `811c9dc5` at `+1f8`, `+2c0`, `+388` and `+450`, exactly
`+c0` within those four slots. The field's rendering meaning is unresolved.

Inserting only those two native defaults at original record bit offsets 333
and 651 gives a 720-bit offline reconstruction. The executable schema
consumes all 720 bits, retaining quantities 1 and 1 and native item indices
2278 and 128 in both each wrapper and its nested snapshot. The original
MSB-aligned record SHA-256 is
`450363732eb4c209574d29f4dc5f7771b34bab59d989d7866b38048ce24bca97`.
The reconstructed record SHA-256 is
`4400dd1e1a24d787c60ab3adfc3e39c3c71ba944dab27fa377b32e05a67e34a5`.

The Orbis serializer now emits the native default for every item wrapper.
The test passes the complete F15 through the serving build conversion and
checks empty, one-item and two-item cases, including player statistics, native
item identities and kind indices, the configuration field and the clock. The
PS3 hardware reward fixture still matches byte for byte. Native rendering
with the corrected frame remains to be observed.

## 2026-12-02 — Native presentation from the earned Wretched Eye result

The original Wretched Eye client and server were stopped. A separate native
client profile, server, and disposable database on `a7950x` restored the same
Hunter's already-earned postgame snapshot at revision 5424. The exact source
database SHA-256 was
`2ae328e9f37bd97bb6765f7da5a9a83e6755b75eb68e9f00aac718ec0707c3e7`.
The canonical state SHA-256 was
`22d3878414e49c49f17cd7905cc11ae3ca9d1314655748be0fbff6898956751f`.
The Hunter selected Wretched Eye through the ordinary Director and made a
fresh solo admission, with a new native lease, Current observation and Ready.
The private presentation helper deferred the two pending deliveries during
sign-in so the original reservations stayed in place. It used the earned
27 kills, 23 deaths, zero precision kills and 13,095-tick clock. This
admission used zero controller combat, memory writes, new completions or
new awards.

The first presentation sent the corrected 720-bit sparse reward record
byte-for-byte after the fresh admission. Activity Rewards displayed the
player name with zero statistics and placeholder reward tiles. The private
helper had gone from Ready to the end sequence before sending Playing.

The next fresh admission sent Playing and a normal Countdown, and published
a complete, player-keyed F15 using the corrected item serializer. This
isolated the earned data on a fresh native scoreboard. These frames come
from activity trace SHA-256
`9f39e0984d7089c453fcd3fedec057700aa8146c3af33eb94a095efe24be69b7`.

| Frame | Native observation |
| ---: | --- |
| 186 | C15 Current observation `128/128/4b0070d2` |
| 193, 226 | F16 Ready and Playing |
| 243 | F15 sparse statistics, byte-identical to original frame 5971 |
| 247 | F16 Countdown |
| 248 | Complete keyed F15 consumed all 1696 bits, preserved 27 kills and 23 deaths, and carried both wrappers with `811c9dc5`. Payload SHA-256 `266d2b0bee8d9c40972b25786b750db4df3265285abe523073d259b4e7da7b89` |
| 281 | F16 Results |

Activity Rewards displayed 27 kills, zero assists, zero precision kills and
two populated item tiles. An early Mission Summary capture displayed the
title and 21:49 with a temporarily blank table. A capture 34 seconds later
showed the player row and both featured panels. Its original PNG SHA-256 is
`5ade4681fc871fcc6514332c46e1fe057945bd61864293d31eee37f8e7eaf0e3`.

A further fresh solo admission used the ordinary sparse reward writer. A
separate F15 clock update retained the exact earned time and referenced the
new world. The subsequent item record matched the 720-bit reconstruction
byte for byte. The private helper used the same genuine Playing and Countdown
sequence and retained the same source and award. The Docker server binary
SHA-256 was `e07274d309bb1814c4a4098c799d867743a129a3730b4b37f2790ac6c2385027`.
The activity trace SHA-256 was
`aa3d41ea4657a281065728fd61eac6dccb7e2138487a4c0c823a62bdd2ecb669`.

| Frame | Native observation |
| ---: | --- |
| 200 | C15 Current observation `128/128/4b0070d2` |
| 207, 240 | F16 Ready and Playing |
| 256 | F15 original 783-bit statistics, 27 kills and 23 deaths |
| 260 | F16 Countdown |
| 261 | F15 clock delta, 13,095 ticks |
| 262 | Ordinary sparse F15, 720/720 bits, item indices 2278 and 128 with both native defaults |
| 297 | F16 Results |

Both native tabs populated after settling. Activity Rewards displayed 27
kills, zero assists and zero precision kills. The two hover cards identified
[Cydonia-AR3](roi-wretched-native-results-corrected-cydonia.jpg) and
[Sinaa Jaguar 2.1](roi-wretched-native-results-corrected-sinaa.jpg).
[Mission Summary](roi-wretched-native-results-corrected-summary.jpg)
rendered the title, 21:49, a player row with 27 kills and zero assists,
precision kills and orbs, plus the 0% Precision Kill Ratio and 0 Orbs featured
panels. Moving the controller cursor moved the circular overlay with it.

After clean client and server shutdown in both trials, the state digest and revision still
matched. All original instance events, receipts, award records, pending
items and membership records compared equal. The database passed SQLite
`quick_check`. It held one original `mission-complete` award with receipt
SHA-256 `c1744003c1a4bb77e27ad69233bb7d914c740daa72f8611d61904534783013f6`
and the two original item reservations in slots 163 and 164.
