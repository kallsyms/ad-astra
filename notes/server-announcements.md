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

The main stream serves `Ad Astra` and Git commit subjects after the account's
last acknowledged revision. The current commit and reachable history are loaded
at startup from `-changelog-git-dir`; containers include a commit-only bare Git
repository at `/app/history.git`. Bodies respect both native string limits above
and end in `...` when truncated. Unknown prior revisions use recent history.

The first subsequent `0x20` persists the offered revision in
`account_announcements` and receives the empty response. Disconnection before
that request leaves the notice eligible for redelivery. State belongs to the
account, not a selected character; activity streams do not issue these notices.

The default template displays the supplied text with a red error icon and a
Circle/Dismiss prompt. Dismissal does **not** itself disconnect the client: the
live trial continued from character selection to orbit. A fresh reconnect with
the same revision suppressed the notice before and after character selection. See
`captures/rpcs3/analysis/20260915-login-changelog/notice.png`,
`captures/rpcs3/analysis/20260915-login-changelog/orbit-after-dismissal.png`, and
`progress_logs/2026-09-15-login-changelog.md` for verification and caveats.
