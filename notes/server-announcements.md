# Server-supplied dialogs (PS3 1.24)

Static RE on September 15, 2026 establishes a native **server-supplied title and
body** path. It uses main BAP `0x20 / 0x21`, already exchanged during login and
again after character selection. It does not require localized text to exist in
the packages. This is a dialog/notice facility; arbitrary marketing artwork or
the exact Destination Revealed presentation is **not established**.

The original findings were static RE. A subsequent September 15 headless RPCS3
trial verified the custom title/body, Circle dismissal, follow-up request and
continued character login into orbit. See the implementation and live evidence
below; the original static research remains in its chronological progress log.

## Wire definition

Client `0x20` has an empty body. Server `0x21` has the usual big-endian `00 c8`
success prefix followed by this protobuf-like message. Field names below are
research names, not recovered symbols.

| Field | Wire type | Meaning / limit |
| --- | --- | --- |
| 1 | Length-delimited UTF-8 | Optional body; native buffer 512 bytes, so at most 511 encoded bytes. Converted into a 270-element wide buffer, allowing 269 displayed BMP code units plus terminator. |
| 2 | Length-delimited UTF-8 | Optional title; native buffer 64 bytes, so at most 63 encoded bytes. Converted into a 256-element wide buffer. |
| 3 | Length-delimited UTF-8 | Optional 64-byte buffer; decoded, but not read by this dialog consumer. Meaning unknown; not evidence of an image URL. |
| 4 | Varint, native 32-bit | **Required** dialog-template hash. Zero selects the native default `0x015e6710`; nonzero supplies the hash directly. |

The existing server response `00 c8 20 00` is success plus `field 4 = 0`, with
no strings. With neither field 1 nor field 2 present, the display routine does
nothing. That is an empty announcement response, not just an unexplained
status acknowledgment.

The decoder's 19-byte field descriptors start at `0x013c4080`. Decoded object:

```text
+0x000  has_body       +0x001  char body[512]
+0x201  has_title      +0x202  char title[64]
+0x242  has_unknown    +0x243  char unknown[64]
+0x284  uint32 template_hash
sizeof = 0x288
```

Presence and string contents are distinct. The client tests presence bytes to
decide whether to invoke the UI. Use nonempty title and body for an initial
trial; omission/empty strings can leave packaged fallback text visible.
The native UTF-8 converter replaces non-BMP code points with `?`.

## Native chain and lifecycle

| Address | Role |
| --- | --- |
| `0x005b2c10` | Looks up an internal request ordinal in table `0x0189ade4`. Ordinal `0x19` selects object `0x01adb314`. This ordinal is **not wire BAP `0x19`**. |
| `0x005b2c28` | Installs that object's vtable, `0x013ed978`. Vtable `+8` returns request ID `0x20`; `+0x18` returns response ID `0x21`; `+0x2c` handles the response. |
| `0x0047bf9c` (body `+8`) | `0x21` codec: initializes the stream, decodes descriptor `0x013c4080`, returns decoded size `0x288`. Codec vtable `0x013ea368` identifies ID `0x21`. |
| `0x005b3054` (body `+8`) | Receives the decoded object; obtains the announcement manager through `0x002b1cb0(0x01ad61ec)` and passes the object to `0x0048b920` if the manager exists. |
| `0x0048b920` (body `+8`) | Tests the two string-presence bytes, converts their UTF-8 contents, selects default/explicit template, queues the dialog, saves its returned handle and sets pending state to 1. |
| `0x000bc22c` (body `+8`) | UTF-8 to native wide-character conversion, with output truncation/termination. |
| `0x00750540` | Initializes the dialog customization structure; title/body buffers are at `+0x200 / +0x400`. |
| `0x00748714` → `0x0074757c` | Queues a dialog using a packaged template and the supplied customization structure. The latter resolves UI-global dialog records at globals `+0x198`, and retains custom text. |
| `0x0048b860` (body `+8`) | Requests the next notice through `0x0047676c(0, 0x19, ...)`, subject to manager/connection readiness. |
| `0x00367c14` | World-controller entry callback calls that request helper. Retail captures independently place requests both before and after character selection. |
| `0x0048bac0` (body `+8`) | While pending, checks whether the saved UI handle remains active. When it disappears, clears pending state and requests the next notice if the manager/connection remain ready. |

Thus the server can return notices in sequence: reply with one message, wait
for the next `0x20`, then return another or the empty response. Do not serve the
same notice indefinitely on every request. There is no notice-ID/ack field in
this recovered response; server delivery policy needs session/account state.

Do not assume an unsolicited `0x21` or an outer `0xab` wrapper works. The proven
path is a response to the client's request. `0x005b3b18` uses a separate
13-entry application-message table for push lookup; discovering a response
handler does not establish push eligibility.

## Presentation and evidence limits

Template `0x015e6710` exists in current UI globals row `0x80814001`, class
`0x80802ae1`, from `ps3_ui_core_000a_5.pkg`. Its 32-byte dialog record is at
row offset `0x2ff0`, with layout hash `0xabdd5fc3`, title hash `0x1506fa65`, and
body hash `0x970b9274`. The readable patch-4 English bank identifies its
fallback as **Error / Zebra**. Both title and body must be supplied for a
neutral notice using this default. Layout and fallback behavior remain
packaged; selecting another existing template is possible, but its usability
and any template-specific behavior need a visual test.

This response has no image bytes, image URL consumed by the renderer, button
definitions, arbitrary layout data, or destination-unlock ID. It establishes
custom text, not equivalence to D2's illustrated promotional cards. This pass
does not prove that no other image-bearing feature exists anywhere in D1.

The `motd` JSON branch in `v2/internal/http/server.go` is a placeholder and is
not the mechanism identified here. `Session.handleStatus20` and its deferred
response paths now call `announcementPayload` for the account's login changelog.

An offline scan found **93 server `0x21` records across 24 JSONL exports** under
`captures/ps3/traffic/`, all `00c82000`. Exports can duplicate a session; this is
not 93 independent sessions. No nonempty retail example was found. In
`captures/ps3/traffic/20260609-154432/decrypted/decrypted_bap.jsonl`, client
`0x20` frame 144 precedes character-selection `0x0a/0x01f8` frame 152; requests
at frames 217, 2879 and 18437 follow it.

Derived descriptors, pristine-code comparisons, per-export counts and an
unsent sample payload are in
`progress_logs/evidence/20260915-server-dialogs/static-summary.json`.

## Original proposed dynamic trial

For the first post-selection `0x20` in an isolated session, preserve its context
and reply with `0x21` containing body `Test announcement.`, title `Server
notice`, and required template field 4 = 0:

```text
00c80a125465737420616e6e6f756e63656d656e742e120d536572766572206e6f746963652000
```

After dismissal, reply to the next request with `00c82000`. Observe appearance,
input dismissal, follow-up request, and continued gameplay; then compare
another packaged template if desired. Test body-only/title-only and UTF-8
limits separately. This short sample was constructed offline and **was not sent**;
the later live trial used the full generated changelog instead.

## Implemented login changelog

The main stream serves `Welcome to Ad Astra` using illustrated dialog
`0xbdd0284e` (flame, fist and wrench; labelled blue in the static extraction,
but orange in the headless RPCS3 trial). Accounts without an acknowledged
revision receive `Welcome Guardian.`, a blank line, then `Environment: Sandbox`
(or `Live`) and `Server commit: <eight hex digits>`. Returning accounts receive
the environment/commit stamp, a blank line, and new Git commit subjects under
`Changes:`. The environment follows the server's `-sandbox` flag. An unchanged
acknowledged revision remains silent. The current commit and reachable history
are loaded at startup from `-changelog-git-dir`; containers include a commit-only bare Git
repository at `/app/history.git`. Bodies respect both native string limits above
and end in `...` when truncated. Unknown prior revisions use recent history.

The first subsequent `0x20` persists the offered revision in
`account_announcements` and receives the empty response. Disconnection before
that request leaves the notice eligible for redelivery. State belongs to the
account, not a selected character; activity streams do not issue these notices.

The original default-template trial displayed the supplied text with a red error
icon and a Circle/Dismiss prompt. Dismissal does **not** itself disconnect the
client: the live trial continued from character selection to orbit. A fresh reconnect with
the same revision suppressed the notice before and after character selection. See
`captures/rpcs3/analysis/20260915-login-changelog/notice.png`,
`captures/rpcs3/analysis/20260915-login-changelog/orbit-after-dismissal.png`, and
`progress_logs/2026-09-15-login-changelog.md` for verification and caveats.

## Alternate templates: September 15 follow-up

The rendered changelog confirms that overriding the title/body does not remove
the default layout's red warning icon. At the time of this survey,
`announcementPayload` called `enc.Varint(4, 0)`. A nonzero field 4 selects a **dialog record ID**, whose
`+4` member selects the CUI layout. Do not send the layout hash itself in this
field unless it also has a corresponding dialog record.

The current UI-global table contains 443 dialog records but only 11 distinct
layout hashes. Of those, 408 use `0xabdd5fc3`, an exact FNV-1 dictionary match
for `alert_default`. Choosing a differently titled record within those 408
does not select a different layout.

Candidate records for a later visual comparison:

| Field-4 dialog ID | Packaged purpose | Layout hash | Assessment |
| --- | --- | --- | --- |
| `0xd9b5fd1a` | Silver Acquired | `0x9ab25121` | Best initial non-error candidate: a positive Eververse/currency notice with its own layout. Custom strings still enter the same dialog path; actual artwork, override bindings and dismissal need a live check. |
| `0xac0742d8` | Pardon Our Dust / maintenance notice | `0xfd940183` | Different layout, but likely still caution-themed; appearance untested. |
| `0x19a059fa` | Pardon Our Dust / terminal maintenance notice | `0xfd940183` | Same layout as the preceding candidate, so not another visual style. |

The label resolution uses exact hashes in the readable patch-4 English bank;
the record/layout mapping uses patch-5 UI globals. Reduced table evidence is
`progress_logs/evidence/20260915-server-dialogs/template-survey.json`.
The default record is at `0x2ff0`; Silver Acquired is at `0x5df0`.

For an isolated future trial, the existing encoder line can be changed to:

```go
enc.Varint(4, 0xd9b5fd1a) // dialog record, not layout 0x9ab25121
```

No such change or alternate-template live trial was made during this survey.
This identifies a test candidate, not a verified replacement screenshot.

Formatting is constrained separately: the message has no independent font,
color, icon, width or alignment fields. Those belong to the packaged layout.
Newlines render in the live changelog. No HTML/Markdown or bold/color escape
syntax has been established for these supplied strings; the examined English
bank did not supply examples of such markup. That absence is not proof against
every possible native text control sequence. Changing templates also does not
remove the 269-wide-character body conversion limit. Multiple notice pages,
using the already-proven dismissal/requery flow, could avoid truncating a long
changelog.

## Illustrated alternatives: package follow-up

The 35 records outside `alert_default` are **not 35 icon-free styles**. They
comprise 24 connection/error notices sharing `0x8537f196`, three maintenance
notices sharing `0xfd940183`, Silver Acquired, and seven records without
packaged title/body strings. Six of those seven resolve to an illustrated
layout whose base does not contain the default error-icon nodes.

| Field-4 dialog ID | Packaged illustration (visual identification) | Screen tag | Component data | Bitmap wrapper → texture header → pixels |
| --- | --- | --- | --- | --- |
| `0x9d5aab2d` | Bronze shield, fist holding lightning, wrench and numeral 7 | `80814011` | `80814038` | `8081405e → 8081407a → 80814082` |
| `0xbdd0284e` | Flame, fist and wrench (orange in native rendering) | `80814013` | `80814039` | `8081405f → 8081407b → 80814083` |
| `0xbed029b3` | Destiny Operations Center badge | `80814014` | `8081403a` | `80814060 → 8081407c → 80814084` |
| `0xcd58a6fc` | Blue equipment/interior scene; extraction partially corrupt, full illustration unidentified | `80814018` | `80814044` | `80814061 → 8081407d → 80814085` |
| `0xf1276fdd` | Postmaster robot illustration | `8081401b` | `80814047` | `80814062 → 8081407e → 80814086` |
| `0x72463bd9` | Another Destiny Operations Center badge variant | `808140a8` | `808140a9` | `808140aa → 808140ab → 808140ac` |

These labels describe extracted images, not recovered internal template names.
All six component definitions inherit `80814050`, which inherits base
`80814053` and button component `80aa2976`. The base's component list has
`title_text`, `description_text` and image/layout components, without the
`icon_container` / `icon_bitmap` present in default base `80aa28f8`.
`80814050` supplies the same `alert_data`, `alert_pipe`, description formatting
and close-alert bindings used by the default dialog, including `b_dismiss`.
This supports custom notice use without the red exclamation symbol. The
September 16 trial below verifies `0xbdd0284e`; actual text overrides, final
placement, dismissal and login continuation remain untested for the other
illustrated templates.

The package root `80814000` (type `0x80`, not `0x10`) resolves layout hashes to
CUI screens. Its 33-entry table begins at `0x50`, with 12-byte records; each
selected record here points to one selector/screen pair. The six dialog IDs
above equal their layout hashes and also exist in UI globals. Do not generalize
that equality to other dialog records.

The seventh unnamed record, `0xa3e14808`, maps to screen `8081408a`; Silver's
layout maps to `80814089`. Both screen payloads extracted from block 33 are
unreadable, so their artwork is unresolved. A patch-4-directory retry returned
the same unreadable bytes and did not resolve this. Silver is therefore no
longer the strongest supported candidate: `0xbed029b3` or `0x72463bd9` offers a
statically identified operations-notice illustration. No plain, illustration-free
replacement has been established.

Reduced traversal evidence is
`progress_logs/evidence/20260915-server-dialogs/illustrated-templates.json`.
Only static package inspection was performed; no server setting was changed.

## September 16 illustrated-template verification

Headless RPCS3 verified the selected `0xbdd0284e` dialog with both first-time
welcome text and a returning-account changelog. Custom title/body and blank-line
spacing render correctly, Circle dismisses, the next `0x20` acknowledges the
revision, and the session continues into orbit. The runtime illustration shows
an **orange** flame with fist/wrench and a blue top border; the earlier blue-flame
label described the offline extraction. No client graphics or asset changes were
made. Screenshots: `captures/rpcs3/analysis/20260916-welcome-notice/`.

The October 26 isolated native notice trial independently confirmed the orange
illustration while changing Title and Body separately, restoring each original
payload exactly. Its receipt is
`progress_logs/2026-10-26-visual-semantics/presentation/P07-announcement010-result.json`.
The source constant is now `announcementTemplateFlameFistWrench`, retaining the
same `0xbdd0284e` dialog ID. This corrects the artwork label; the trial held the
template fixed and does not establish a causal template-selection contrast.
The [root334 source/packet/original join](../progress_logs/2026-10-26-visual-semantics/presentation/P20-Announcement-Template-retained-observation001.json)
qualifies `AnnouncementStatus.Template` observationally for this one dialog ID:
native field4 selects its packaged record, layout and illustrated screen. No
other template value, isolated selector contrast or value above native32 bits
is covered.

## Operator broadcasts: September 16 RE and rejected long-poll trial

**An unsolicited arbitrary-title/body dialog is not established on PS3 1.24.**
The verified `0x20 → 0x21` path remains request/response. Do not implement
`wall` by sending an unsolicited `0x21`, wrapping it in `0xab`, or withholding
login replies. No working operator broadcast command was added in this pass.
This is a bounded negative finding, not proof that no other notification
facility exists anywhere in the client.

Headless Ghidra inspection resolved all 13 entries in the application-push table
at `0x0189ae64`. Constructor `0x005b3b84` installs their vtables. The registered
IDs are `0x06`, `0x08`, `0x09`, `0x14`, `0x1b`, `0x1c`, `0x2f`, `0x64`,
`0x7b`, `0x7c`, `0xa0`, `0xa1`, and `0x12d`. **`0x21` is absent.**
The outer push handler `0x005b376c` (body `+8`) also uses this descriptor
lookup before decoding and queueing the event; wrapping an unsupported response
ID does not turn it into a registered push. Normal response callback
`0x005b3054` belongs to the request descriptor, rather than this table.

Two candidate paths were examined further:

- `0x2f` invokes `0x005b3f98 → 0x004916c0`. Its apparent generic event queue
  is actually `network_bap_nat_punch_queue`, named by initializer `0x004914d0`.
  Consumer `0x00491810` performs the queued network action. It is not an
  announcement trigger.
- `0x1b` invokes `0x005b3f28 → 0x00336de8 → 0x00347834`. The last function
  sets world-controller byte `+0xdf60` and copies a **counted buffer** into
  `+0xdf61`, bounded to `0xff` bytes. The intermediate account state also has
  a buffer at `+0x288`. This matches the older profile-buffer findings in
  `notes/packet-structs/server-local-push-surfaces.md`; the copy is not evidence
  of arbitrary dialog text or a title/template field. No UI consumer was
  established, and no `0x1b` packet was sent experimentally.

An isolated headless RPCS3 trial tried retaining an empty announcement query
and answering it later when an operator invoked the CLI. This is **not true
push**, and it failed during login: client `0x20` context 7 was retained, the
subsequent `0x15` context 8 received `0x16`, and the client disconnected with
**Weasel** about 0.2 seconds after the announcement request. Restoring normal
announcement replies with the same emulator and DB reached character selection.
Both runs used the same destination IP; the baseline rules out the shared
initial NAT-probe warnings as a sufficient explanation for that difference.
This rejects holding the initial login query in this implementation. It does
not establish what would happen if a later, post-dismissal query were retained.
Reduced packet-order evidence is
`progress_logs/evidence/20260916-operator-dialogs/trial-summary.json`.

The prototype transport used a mode-0600 Unix socket inside a mode-0700,
server-user-owned directory, with a generic versioned command dispatcher and
`admin wall -title ... -body ...`. Its local transport and queue tests passed,
but the prototype was removed from production code because immediate delivery
was not demonstrated. A future operator interface should retain that private
local IPC design, report delivery honestly, and keep it off the public API.
Further work should locate a genuine native trigger/notification consumer or
explicitly offer a deferred notice on the next normal client query; the latter
cannot promise an immediate downtime warning to an idle in-world player.
