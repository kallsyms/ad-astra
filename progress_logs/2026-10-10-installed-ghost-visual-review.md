# 2026-10-10: independent installed Ghost visual review

The SABER owner traced the absent Ghost-use child to a concrete equipment
compatibility mismatch: the selected Crimson Shell uses public-manifest pattern
149, while the installed PS3 Ghost metadata table `80a5f22d` has 142 entries.
The shared `equipmentRecordForItem` copied the public visual indices directly
into both roster and gameplay equipment, checking only signed 16-bit range.
The public catalog generator joins installed compact kinds to public item hashes,
but imports visual indices from the later public manifest without an installed
table translation. This is evidence for the Ghost compatibility fix; it does
not establish that every other visual family is incompatible.

Independent reads joined the active kind table to the actual installed item
definitions. Crimson `91c7` / public `523184150` selects `80a62817`, whose
declared `80801706` payload starts at `0x8c`. Its signed halfword at payload
`+0x38` is 137. The same field gives Generalist 0, Khvostov 19 and Marshal 5,
matching the retained hardware controls. The source layout and controls support
the mapping, while the direct native accessor join remains incomplete. The
owner's `002a4dac` export instead selected an alternate `80803484` view and is
excluded from proof of this field.

The bounded catalog audit found exactly three Ghost patterns outside the
installed 142-entry table. A separately verified two-tag extraction grounds the
other two installed definitions: Sugary `91c8` / public `523184151` selects
`80a62818` and field 138, versus public pattern 150; Consumed `95b3` / public
`3606232300` selects `80a62c03` and field 139, versus public pattern 151. Their
public identities, relative component pointers, declared 72-byte component
extents, zero reserved halfwords and selected metadata-row bounds all agree.
The manifest-selected extraction checked two tags in two compressed blocks with
no integrity issues. Exact definition bodies, kind records, metadata rows and
compressed-block provenance are retained in
`captures/ps3/analysis/20261010-installed-ghost-visual-review/additional-active-ghosts.json`
(SHA256 `1f827b494a8f6fcf34f9ce3aced3c2bf56dd8814c17ca775069281f6fa9c8c81`).

An earlier hand-joined Crimson tag `80a63417` was wrong: it is a string-table
resource. The active kind table selects `80a62817`. Both were extracted from
the manifest-selected `_0131_4` view, so this incident does not prove patch
generation mixing. The general requirement to use the definition generation
that matches the active kind table still applies.

Earth owns the four production/test leaves for the approved three-item installed
mapping. The independent lane made no source, profile, DB, emulator or controller
changes. The mapping must preserve item identity, instance key, dyes and public
API metadata, reject a conflicting stored public hash, and leave default vehicle
previews unchanged. Native applied Ghost creation and actual Scan remain separate
acceptance checks after the source and wire regressions pass.

The first focused owner run stopped on a new test assertion that compared the
resolved dyes with only the item's explicit override. Existing behavior also
applies the locked Ghost palette. All three public definitions carry locked dye
channel hash `4023194814` and dye hash `2610800871`; the installed customization
catalog maps them to channel 15 / color 8853. The correct preserved result for
the test's channel 2 / color 9 override therefore contains both pairs. The owner
was asked to retain the failed receipt and correct the test, without changing
production dye resolution.

The final source freeze was independently accepted for guarded native validation:
source manifest `617a345535aabc132d8452e7994c834722110fd7e8eab0a0b409ab66de90dbe1`,
overlay `cbde8d5b5d52f13cd88303ec0e6564b0947c8e297d03d9a3968217ad57a6c9c1`,
and binary `940b45782e5274d576fb2c981a32ee176d1792aa43c2f44b118d881ee5f23e59`.
All 5,886 source entries matched the immutable manifest, and the actual content
diff against accepted `b888` is exactly the five declared leaves. The final
focused run has nine test pass events; full BAP/game/investment has 3,364, with
no failures or skips. Relevant-package pinned staticcheck 0.8.1, all-source Go
formatting and the binary build passed. The independently checked negative
control replaces only the producer with the accepted parent leaf; unchanged
roster/gameplay assertions fail because it emits 149 instead of 137. The review
receipt is `captures/rpcs3/analysis/20261010-installed-ghost-pattern-build/review.json`
(SHA256 `55154bfc8ca1c6c2d92d80b0d34ab558f71a3d54590af862eeda388fd208f2e3`).
Corrected native template/child creation, actual Scan and hatch passage remain
separate owner validation; no full CI, PostgreSQL, UI or gameplay pass is claimed.
