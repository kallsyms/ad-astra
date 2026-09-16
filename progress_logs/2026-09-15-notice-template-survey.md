# September 15: alternate server-notice layouts

User supplied the live login changelog screenshot and asked whether another
template or formatting can avoid its red warning/error presentation.

Read the updated announcement note and current `announcements.go`; it still
sends template field 4 = 0. Reused the previous static Ghidra receive/queue
analysis and examined all 443 dialog records in current UI globals
`80814001/80802ae1`. They reference only 11 distinct layouts; 408 use the same
default error layout. Nonzero field 4 chooses the dialog record, not the CUI
layout hash at that record's +4.

The strongest non-error candidate is dialog `0xd9b5fd1a`, whose localized title
is Silver Acquired and whose layout is `0x9ab25121`. Its body describes
Eververse currency availability. Maintenance notices `0xac0742d8` and
`0x19a059fa` share another layout, `0xfd940183`. Names come from exact-hash
joins against the already extracted readable English bank; visual appearance
and alternative-layout custom-text bindings were not tested.

Generated a temporary Go hash inventory from dialog IDs/layouts/text hashes,
then ran the existing `fnv-recover` tool against the existing QuickTag wordlist
with no combinatorial expansion. `alert_default` matches `0xabdd5fc3` exactly.
Do not overinterpret other hash preimages as authoritative names; the
`color_scope` match for `0xfd940183` has no independently established semantic
connection to its maintenance-dialog use.

Headless Ghidra string lookup also located `c_text_widget` at `0x01347398` but
gave no direct xrefs. No rich-text syntax was proven. An offline scan of the
readable English bank found no angle-bracket/brace markup examples. The live
screenshot independently confirms newline layout, and the prior native
decoder proves no separate message-level font/color/icon fields exist.

Current conclusions and candidate encoder line are in
`notes/server-announcements.md`. Reduced record/layout evidence is
`progress_logs/evidence/20260915-server-dialogs/template-survey.json`.
Temporary inventories, wordlist results and Ghidra output remain under
`.d1/runlogs/notice-templates-20260915/`. The reused Ghidra image's CA-only
patch provenance is
`progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json`;
the previous investigation already verified relevant code against pristine.

No server implementation/configuration change, emulator launch or packet send
was performed. The next useful test is a short custom title/body with field 4
set to `0xd9b5fd1a`, checking both appearance and continued login after dismissal.

## September 15 addendum: enumerate the non-default layouts

Followed the user's request to enumerate alternatives, correcting the ambiguous
35-record count. Static inspection resolved the previously unnamed layout
hashes via UI package root `80814000`, whose package entry type is `0x80`.
Earlier scans restricted to type `0x10` could not see this mapping.

Used existing `tag_meta` on a7950x against
`/dev/shm/d1-client-errors-packages`, extracting task-owned rows under
`/dev/shm/d1-notice-layouts-20260915`. Local working data is under
`.d1/runlogs/notice-templates-20260915/layout-rows/`. Followed screen +0x0c to
component data, component inheritance and bitmap wrappers. Six variants share
`80814050 → 80814053`; their only meaningful variant in the small component
payload is the illustrated bitmap reference. Unlike default `80aa28f8`, this
base lacks the named error-icon container/bitmap nodes. It retains title/body
and close-alert bindings through `80814050`.

Texture headers identify 820×330 linear ARGB8 images (1,082,400 bytes).
Decoded locally using Pillow and visually inspected: bronze lightning/wrench
crest, blue wrench emblem, two operations-center badge variants, and Postmaster
robot. The sixth texture is partially corrupt but shows portions of a blue
interior/equipment scene. Screen rows `80814089` (Silver) and `8081408a`
(unresolved seventh variant) are unreadable from package block 33; a pkg4 retry
returned identical unreadable data, so no appearance claim is made for them.

Updated `notes/server-announcements.md` with exact field-4 IDs and traversal.
Saved reduced metadata/hashes in `illustrated-templates.json`; no extracted
package payloads or full artwork were added to tracked evidence. No runtime
launch, server change or live alternate-template test was performed.
