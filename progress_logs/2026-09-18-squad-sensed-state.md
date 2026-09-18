# Restoration Archon sensed field7 — 2026-09-18

The bounded audit retains the existing mission policy. Native Restoration
reports raw field7=3 before4 for every Archon group; live P subsequently
observed the same transition without a policy change. Neither enemy visibility
nor raw3 alone establishes the raw4 witness currently required by the script.

| Sensor b41e2f1d:1:index | First raw3 frame / sequence | First raw4 frame / sequence |
| --- | --- | --- |
|2|4112 /9|4132 /12|
|4|4144 /4|4153 /5|
|6|4150 /5|4160 /10|
|8|4162 /5|4174 /7|

Riksis group2 later reports raw3 at4808/sequence34, then raw4 at4837/35;
it repeats raw3 at5021/40, then raw4 at5034/41. Raw3 therefore is not solely
an initial-spawn stage. The last raw2 reports in the examined3600..5340 window are5133/42 for
2,5224/50 for8,5269/44 for6,5315/43 for4, consistent with the existing
capture progression test's final supporting-group boundary5315.

## Exact producer, without enum-name inference

Sensed schema80800357, root0119225c, field7 is a mandatory type3 scalar at
object+19, width3 and bias1. The Go NativeFields map preserves raw wire bits;
raw3/4 correspond to logical2/3, not logical3/4.

Function20d668 loads squad runtime byte+1bc at20d700. Its priority branches
write runtime+121: mask04 sets logical3 at20d720/724; otherwise mask08 sets
logical2 at20d738/73c; otherwise mask02 sets logical1 at20d750/754; otherwise
logical0 is stored at20d75c. The returned sense buffer begins at runtime+108
(20d7d8), so +121 is exactly field7's +19. Thus raw4 and raw3 represent two
flag-derived outcomes, not a direct desired-member-count comparison here.
Upstream flag meanings were not recovered in this bounded pass. No enum names
such as spawning, partially populated, alert or active were assigned by RE.

Source capture, selected full-batch-decoded observations, descriptor and
instruction anchors are in
[`squad-sensed-field7.json`](mission-initialization-20260917-evidence/squad-sensed-field7.json).
Static inspection used `.d1/ps3-capture/EBOOT.1.24.elf`, SHA256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`,
with patch provenance
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`.
No live access, emulator controls or implementation/policy changes occurred.
The temporary Go extraction test was removed after retaining these receipts.
