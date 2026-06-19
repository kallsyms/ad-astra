# 2026-06-18 Tower Xander Selected-Account Pass

## Inputs

- Primary capture:
  `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`
- Primary run log:
  `captures/ps3/traffic/20260616-161919/LOG`
- Tracker:
  `notes/quests-cutscenes-inventory-npc-deliverables.md`

## Work Performed

- Extracted the BAP timeline from `17:12:55` through `17:14:12`, keeping main
  BAP and activity selected-account connection indices.
- Grouped the Xander `0x15` selected-account request with the following
  selected-account response burst.
- Searched for the accepted quest compact kind `0x972c` in selected-account
  traffic before and after accept.
- Compared the Xander pre-accept selected-account `0x0b` response shape against
  nearby vendor/materializer responses.

## Evidence

- The logged `17:13:12 talk to xander 99-40` time sits inside continued
  activity selected-account traffic on connection `20`, mostly row-kind `0x05`
  sensor/auth updates and keepalive requests.
- The concrete Xander vendor/query packet sequence starts earlier:
  - `17:13:04.286` C>S selected-account `0x08` request kind `0x15`
    (`client_authoritative_data_update`), context `89`, body len `23`,
    trailer `00010450`.
  - Request body:
    `00000010a803a2c815ff00000000c80200000000000000`.
  - `17:13:04.448` S>C selected-account `0x09` row kind `0x0b`
    (`replicate_membership`), context `223`, body len `1701`, sha prefix
    `8519d66a79`.
  - `17:13:04.753` C>S selected-account `0x08` request kind `0x24`
    (`membership_acknowledgement`), context `90`, body `00000010`, trailer
    `0000018b`.
  - `17:13:04.761` S>C row kinds `0x01`, `0x02`, and `0x05`.
- The token `a803a2c8` in the `0x15` body is not Xander-specific. It appears in
  multiple Tower/vendor interactions, including requests at `17:11:03.728`,
  `17:12:04.491`, `17:13:04.286`, and `17:14:21.563`.
- The Xander pre-accept `0x0b` body is distinct from nearby 1691-byte
  materializer rows:
  - It is 1701 bytes.
  - It starts `800000c58000000105401d1640aff800`.
  - It ends `030000000040000811c9dc50`.
  - Nearby same-family vendor/materializer rows commonly end with
    `0c0000000100002047277140`.
- The main quest accept happens later:
  - `17:14:04.663` main BAP C>S generated request `0x0388`, payload
    `038887800180007fffffff00`.
  - `17:14:04.689` main BAP S>C `0x7b` p4 push creates/links the Xander
    selected-character runtime row `0x60000019d5b18973` with compact kind
    `0x972c`.
- Immediately after the accept, selected-account traffic reports an incident:
  - `17:14:05.165` C>S selected-account request kind `0x12` (`incident`),
    context `125`, body len `217`.
  - Body offset `0xcc` contains suffix `972ca45b014bd30ea6c7b9dcd6`.
  - That exact suffix appears only once in the primary capture.

## Current Interpretation

The Xander active quest row is created by the main BAP `0x0388` exchange, not
by the pre-accept Tower selected-account stream. The selected-account `0x12`
incident containing `0x972c` is post-accept reporting involving that quest row,
not the pre-accept "has quest" affordance.

The visible Tower marker before interaction is probably part of selected-account
sensor/world state that is already streaming before `17:13:04`, while the
vendor open/query path is anchored by the `0x15 -> 0x0b -> 0x24` sequence. The
exact marker bit or row remains unresolved. The next useful pass is to compare
same-NPC/nearby sensor rows before and after accept, or capture an equivalent
Tower visit after the quest is already accepted so the visible marker is absent.

## Addendum: In-Capture Pre/Post Xander Comparison

Follow-up selected-account parsing found a stronger same-target comparison
inside the primary capture.

- The ordinary `a803a2c8` target/query form is a 13-byte selected-account
  `0x15` request. Examples include:
  - `17:11:03.728`, body `00000011a803a2c815ff000000`, trailer `00c40940`,
    response `0x0b` len `1691`, head `800000ac0000000105401d1640aff800`,
    tail `000000000c0000000100002047277140`.
  - `17:12:04.491`, body `00000011a803a2c815ff000000`, trailer `00c40940`,
    response `0x0b` len `1691`, head `800000ba0000000105401d1640aff800`,
    tail `000000000c0000000100002047277140`.
  - `17:14:21.563`, after Xander accept, body
    `00000010a803a2c815ff000000`, trailer `00c40940`, response `0x0b`
    len `1691`, sha `a5eb3ce0`, head
    `800000d20000000105401d1640aff800`, tail
    `000000000c0000000100002047277140`.
- The logged Xander quest-offer interaction at `17:13:04.286` is the only
  selected-account message in the primary capture containing the suffix
  `0000c802000000000000`. It is a 23-byte `0x15` request:
  `00000010a803a2c815ff00000000c80200000000000000`, trailer `00010450`.
- The corresponding response at `17:13:04.448` is `0x0b` len `1701`, sha
  `8519d66a`, head `800000c58000000105401d1640aff800`, tail
  `00000000030000000040000811c9dc50`.
- The exact `0000c802000000000000` byte sequence appears only once across all
  selected-account request/response bodies and trailers in the primary capture.

Interpretation: the `c802` suffix is the best current
quest-offer/affordance-selector candidate for Xander. It is client-to-server,
so it is not the original overhead marker bit by itself; it is evidence that
the client had already entered a quest-offer state and selected the offer
variant. The practical server-side control target is now clearer: mutate or
replay the selected-account state/response so the client chooses the 23-byte
query path, then verify whether the Tower/vendor UI shows the quest marker.

The later Zavala/Ikora note shows the same post-mutation incident pattern as
Xander accept. Main `0x0388` responses around `17:15:51..17:16:00` create or
reference selected-character compact kinds `0x97c2`, `0x9775`, `0x98b9`, and
`0x9887`; selected-account `0x12` incident bodies then carry matching compact
kind suffixes. In particular, `17:16:00.247` creates selected slot `284`, kind
`0x9887`, key `0x60000019d5b17f56`, metadata `1/99/-`, and
`17:16:00.781` sends a matching `0x9887` incident. This supports treating
selected-account `0x12` as post-mutation reporting rather than the pre-visible
NPC-marker source.

## Addendum: Same-Token Vendor Row Diff

- Re-filtered selected-account `0x09` responses by the Xander activity service
  token `0000f1376a2e088e` to avoid comparing repeated context ids from other
  BAP connections.
- On that token, same-family vendor/materializer rows around Xander are:
  - `17:12:04.656`, ctx `72`, kind `0x0b`, len `1691`, sha `f1d6ce92`,
    head `800000ba0000000105401d1640aff800`, tail
    `0c0000000100002047277140`.
  - `17:13:04.448`, ctx `223`, kind `0x0b`, len `1701`, sha `8519d66a`,
    head `800000c58000000105401d1640aff800`, tail
    `030000000040000811c9dc50`.
  - `17:14:21.757`, ctx `31`, kind `0x0b`, len `1691`, sha `a5eb3ce0`,
    head `800000d20000000105401d1640aff800`, tail
    `0c0000000100002047277140`.
- Byte-level comparison:
  - The ordinary pre/post rows (`17:12:04.656` vs `17:14:21.757`) have
    sequence-match ratio `0.988` and the same terminal tail.
  - The Xander offer row shares a central `0x60e`-byte block with both ordinary
    rows but differs in the early selector/header area and replaces the
    ordinary tail with `030000000040000811c9dc50`.

Updated interpretation: the 1701-byte `0x0b` body is now the concrete
vendor-offer replay/mutation target. The still-unresolved part is earlier in
the Tower selected-account state: what makes the client display the overhead
quest marker and choose the 23-byte `0x15` offer selector before it receives
that `0x0b` response.

## Addendum: Selected-Character Exclusion And Offer-Tail Family

Follow-up checks narrowed what the Xander marker is not.

- Selected-character/resource pushes before the Xander accept do occur, but the
  relevant selected-character reference deltas are not Xander quest state:
  - `17:12:34.963`, ctx `687`, `eb4b8439` len `6`: no
    `root.0.3.1` entries.
  - `17:12:38.299`, ctx `688`, `eb4b8439` len `230`: one slot `21`
    tombstone/clear-looking entry, kind `0x7fff`, metadata `0/0/-`.
  - `17:12:47.245`, ctx `690`, `eb4b8439` len `4389`: slot `74`, kind
    `0x8149`, key `0x60000019d5b179f9`, metadata `-/91/-`, matching the
    nearby Rahool decrypt/reward activity rather than Xander.
  - `17:13:05.079`, ctx `691`, `eb4b8439` len `44`: no
    `root.0.3.1` entries after the Xander offer row opens.
  - `17:14:04.689`, ctx `697`: the first Xander active quest reference,
    slot `282`, kind `0x972c`, key `0x60000019d5b18973`, metadata `1/92/-`,
    created by the main `0x0388` accept response.
- This rules out the pre-accept visible Tower marker as an already-installed
  selected-character active-quest row. The selected-character Xander row starts
  at accept time, not at the earlier overhead/offer affordance time.
- The selected-account row immediately before the unique Xander offer selector
  is a generic-looking kind `0x05` state row:
  - `17:13:04.261`, ctx `222`, len `62`, sha `bedcd8fe`, body head
    `0000001a3eb1986286c0a00bc000000f0d081270000000ff`.
  - Exact scans did not find `a803a2c8`, `0000c802000000000000`,
    `0x972c`, or `0x60000019d5b18973` in this server row.
- The Xander offer response tail
  `030000000040000811c9dc50` is not Xander-specific. It appears on other
  selected-account kind `0x0b` materializer rows in the same capture, including
  rows around mission/reward/vendor-like transitions at `16:32:16`,
  `16:38:05`, `16:39:28`, `16:43:09`, `16:46:05`, `16:47:50`,
  `16:52:05`, `16:55:39`, `16:56:11`, and `17:07:44`.
- Byte alignment of ordinary same-target rows against the Xander offer row:
  - Ordinary rows before/after Xander (`17:12:04.656` and `17:14:21.757`)
    are both 1691-byte rows ending `0c0000000100002047277140`.
  - The Xander row is 1701 bytes, shares the same central `0x60e`-byte block
    shifted earlier by `0x1f`, uses a different header prefix, and ends with
    the generic offer/materializer tail above.

Updated interpretation: the Tower overhead marker/offer affordance is now
separated from both selected-character active quest state and the post-selector
vendor materializer. The visible affordance likely lives in earlier
selected-account Tower/world state, while the server-control experiment should
target two layers separately:

1. replay/mutate the generic offer-materializer branch to force the vendor UI
   offer panel once the client has selected it, and
2. isolate the earlier selected-account/world row that causes the client to
   choose the 23-byte `0x15` offer selector instead of the ordinary 13-byte
   same-target query.

## Addendum: Offer-Tail Selector Family Aggregation

- Aggregated every selected-account `0x09` kind `0x0b` materializer in
  `20260616-161919` ending in offer tail
  `030000000040000811c9dc50` versus ordinary tail
  `0c0000000100002047277140`.
- There are 11 offer-tail rows and 80 ordinary-tail rows. Every offer-tail row
  had a preceding selected-account `0x15` selector in the same connection
  within 1.2 seconds; 14 of 80 ordinary-tail rows did not.
- Offer-tail selectors are dominated by long `0x15` bodies:
  - 5x len `22`, trailer `00000048`, suffix
    `fffffffea802000000000000`.
  - 3x len `33`, trailer `00010048`, suffix
    `fffffea80200000000000000`.
  - 1x len `22`, trailer `00000000`, suffix
    `000000619034000000000000`.
  - 1x len `23`, trailer `00010450`, suffix
    `000000c80200000000000000` (Xander).
  - 1x len `13`, trailer `30c40560` (the `16:39:28` outlier).
- Ordinary-tail rows are dominated by 2-byte and 13-byte selectors and normal
  trailers (`0000a180`, `00c40940`, `0000a160`, `20c40d60`,
  `fffea120`, `30c40560`).

Interpretation: Xander's unique `c802` suffix is a target-specific long
offer-selector in the same branch family as other offer-tail materializers, not
a standalone NPC-marker bit. The practical server-control target for vendor UI
is more precise: reproduce the long `0x15` selector branch and matching
offer-tail `0x0b`; the overhead marker still requires isolating the earlier
selected-account/world state that caused the client to choose that branch.

## Addendum: Pre-Selector World-State Candidate

Added `tools/analyze_selected_account_offers.py` to summarize selected-account
`0x15` request branches, immediate same-connection server rows before the
request, and the following selected-account `0x0b` materializer.

Whole-capture aggregation found 359 selected-account `0x15` branches. With the
default 1.2 second response window, 9 branches reached the offer-tail
materializer (`030000000040000811c9dc50`), 64 reached ordinary-tail
materializers (`0c0000000100002047277140`), 278 reached other `0x0b` rows, and
8 had no `0x0b` response in the window. Xander remains the only branch with
body len `23`, trailer `00010450`, and suffix
`000000c80200000000000000`.

Focused on `17:13:00..17:13:05`, there is exactly one `0x15` branch:

- `17:13:04.286`, conn `20`, ctx `89`, client selected-account `0x08`
  kind `0x15`, body len `23`, trailer `00010450`, suffix
  `000000c80200000000000000`.
- Its immediate server-side predecessor is `17:13:04.261`, conn `20`,
  ctx `222`, selected-account `0x09` kind `0x05`, body len `62`, sha
  `bedcd8fe`.
- That predecessor body is:
  `0000001a3eb1986286c0a00bc000000f0d081270000000ff1986286c0e009800000158d120000082c210000020da0575fc810800000000029418000347e0`.
- The following materializer is `17:13:04.448`, conn `20`, ctx `223`, kind
  `0x0b`, len `1701`, sha `8519d66a`, tail
  `030000000040000811c9dc50`.

## Addendum: Materializer Diff Tool

Added `tools/analyze_selected_account_materializers.py` to list and compare
selected-account `0x09` kind `0x0b` materializer rows. The focused Xander
comparison used:

```sh
python3 tools/analyze_selected_account_materializers.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --frame-order 74812 --frame-order 79696 --frame-order 84695 \
  --focus-frame-order 79696 \
  --control-frame-order 74812 --control-frame-order 84695 \
  --preview-bytes 24 --show-words --word-diff \
  --word-diff-limit 0x40 --min-block 0x80 --max-blocks 8
```

Evidence:

- `17:12:04.656`, frame `74812`, ctx `72`, len `1691`, sha `f1d6ce92`,
  class `ordinary-tail`, starts
  `800000ba0000000105401d1640aff800000006204a000000`, ends
  `0c0000000100002047277140`.
- `17:13:04.448`, frame `79696`, ctx `223`, len `1701`, sha `8519d66a`,
  class `offer-tail`, starts
  `800000c58000000105401d1640aff8000000064010000000`, ends
  `030000000040000811c9dc50`.
- `17:14:21.757`, frame `84695`, ctx `31`, len `1691`, sha `a5eb3ce0`,
  class `ordinary-tail`, starts
  `800000d20000000105401d1640aff800000006204a000000`, ends
  `0c0000000100002047277140`.
- The Xander focus row has sequence-match ratio `0.960` against frame `74812`
  and `0.958` against frame `84695`. In both comparisons, the largest shared
  block starts at focus offset `0x61` and control offset `0x80`, length
  `0x60e`, so the shared center is shifted `-31` bytes in the offer row.
- Early word differences are consistent against both controls:
  ordinary rows have `+0x10=0x00000620`, `+0x14=0x4a000000`,
  `+0x1c=0x60000000`; the Xander offer row has
  `+0x10=0x00000640`, `+0x14=0x10000000`, `+0x1c=0x00082280`.
- Filtering all materializers by the offer tail
  `030000000040000811c9dc50` found 11 rows in the primary capture. Xander is
  the only one in the same `05401d16/40aff800` target family and is still the
  only materializer paired with the `c802` selector.

Interpretation: the Xander materializer is a full branch variant, not an
ordinary same-target row with only the terminal tail changed. The most useful
second-layer live probe is to inject/replay the complete frame-`79696`
materializer, or to build a controlled mutation that preserves the early
offer-header words and shifted body layout. A tail-only mutation is unlikely to
be a good state-coherent test.

The `17:13:04.261` row is one of three nearby 62-byte
`86c0a00*` state rows:

- `17:12:59.158`, ctx `209`, subtype word `86c0a008`, tail
  `0800000000029418000344d0`.
- `17:13:02.061`, ctx `214`, subtype word `86c0a00b`, tail
  `080000000002941800034670`.
- `17:13:04.261`, ctx `222`, subtype word `86c0a00b`, tail
  `0800000000029418000347e0`.

The shared subtype `86c0a00b` appears only six times in server selected-account
rows in the primary capture:

- `16:43:21.029`, conn `8`, ctx `159`, kind `0x05`, len `40`.
- `17:09:45.861`, conn `18`, ctx `6`, kind `0x05`, len `11383`, offset
  `0xd55`.
- `17:09:59.559`, conn `18`, ctx `42`, kind `0x05`, len `11383`, offset
  `0xd55`.
- `17:12:27.060`, conn `20`, ctx `174`, kind `0x05`, len `59`.
- `17:13:02.061`, conn `20`, ctx `214`, kind `0x05`, len `62`.
- `17:13:04.261`, conn `20`, ctx `222`, kind `0x05`, len `62`.

The exact row tail `029418000347e0` appears only in the `17:13:04.261` row.
The server-to-client selected-account stream never contains the Xander client
selector bytes `0000c802000000000000`; it contains `a803a2c8` only once, in an
ordinary `17:10:09.454` materializer. This makes `c802` a client-derived
branch choice from local selected-account/world state rather than a verbatim
server field.

Updated control target: first replay or mutate the kind `0x05`
`86c0a00b` state row before interaction and verify whether the client chooses
the 23-byte `c802` `0x15` selector and/or displays the overhead affordance.
Then pair it with the captured 1701-byte offer-tail `0x0b` response to prove
the vendor offer panel path.

## Repro Commands

- `python3 tools/analyze_selected_account_offers.py captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl --summary-only`
- `python3 tools/analyze_selected_account_offers.py captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl --start 17:13:00 --end 17:13:05 --all --lookback-seconds 6.0 --lookahead-seconds 2.0`
- `python3 tools/analyze_selected_account_offers.py captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl --start 17:11:00 --end 17:14:30 --focus-suffix 0000c802000000000000`

## Addendum: Concrete Xander Probe Frames

- Extracted the exact pre-selector server state row from frame order `79684`:

  ```sh
  python3 tools/extract_bap_push_hex.py \
    captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
    --frame-order 79684 --id 0x09
  ```

  Output:

  ```text
  -bap-push-mode hex -bap-push-hex 0x9:010000f1376a2e088e000000050000003e0000001a3eb1986286c0a00bc000000f0d081270000000ff1986286c0e009800000158d120000082c210000020da0575fc810800000000029418000347e0
  ```

- Extracted the following materializer from frame order `79696`:

  ```sh
  python3 tools/extract_bap_push_hex.py \
    captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
    --frame-order 79696 --id 0x09
  ```

  This is the selected-account `0x0b` len `1701` offer-tail row. It is too
  large to inline repeatedly; use `--bare` into a shell variable for live runs.
- Counted same-connection activity selected-account request indices:
  - frame `79679`, `17:13:04.185`, BAP `0x08` kind `0x0f`, outer ctx `88`,
    is connection-20 BAP `0x08` index `87`.
  - frame `79687`, `17:13:04.286`, BAP `0x08` kind `0x15`, outer ctx `89`,
    is index `88` and carries the unique Xander `c802` selector.
  - frame `79719`, `17:13:04.753`, BAP `0x08` kind `0x24`, outer ctx `90`,
    is index `89`.
- Therefore the packet-only state-row probe is:

  ```sh
  XANDER_STATE=$(
    python3 tools/extract_bap_push_hex.py \
      captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
      --frame-order 79684 --id 0x09 --bare
  )
  sudo python3 tools/ps3_custom_server_capture.py \
    --listen-ip <server-ip> \
    --interface <ps3-facing-interface> \
    --ps3-ip <ps3-or-rpcs3-ip> \
    --bap-push-hex "$XANDER_STATE" \
    --bap-push-trigger post-id-0x08-87
  ```

- Expected proof signal: after this injected kind-`0x05` state row, the client
  should choose a long selected-account `0x15` offer selector matching the
  `c802` branch, or visibly expose the overhead/vendor quest affordance. If it
  does not, the marker requires an earlier/larger Tower selected-account world
  state set, not this immediate predecessor alone.
- A second-stage materializer probe can append the frame-`79696` `0x0b` row
  with `--bap-push-cadence per-trigger` and trigger it after
  `post-id-0x08-88`, but this only proves the vendor offer panel branch once
  the client already chooses the long `0x15` selector.

## Addendum: Live RPCS3 Probe Attempts

Added `tools/input_examples/orbit_launch_tower.yml` as a deterministic
orbit-to-Tower launch flow that avoids cursor detection. The flow starts from
orbit, presses `SET DESTINATION`, selects Tower, launches, and captures staged
screenshots under `.d1/runlogs`; `rpcs3ctl.py flow --output-dir` also records
the helper's numbered per-step screenshots under the supplied run directory.

First live run:

- Run directory:
  `.d1/runlogs/xander-state-probe-20260618-020319/`
- Server used `tower-solo-gold`, activity selected-account continuation
  flags, `-bap-push-mode hex`, captured frame-`79684` state-row payload, and
  `-bap-push-trigger post-id-0x08-87`.
- RPCS3 reached orbit and the new flow reached the Tower launch/fly-in path.
  Screenshots in `orbit-flow/` show Tower launch selected and then the travel
  scene.
- The push did not send. The activity connection in this replay path reached
  only 59 BAP `0x08` client requests before reset/disconnect, so the
  capture-side index `87` was never reached.
- Counting live activity `0x08` requests showed the analogous kind `0x25`
  request at line `52`, outer context `54`, frame order `302`, payload head
  `25000005`. The following run should therefore use
  `-bap-push-trigger post-id-0x08-52`, not the capture-side
  `post-id-0x08-87`.
- The selected-account service token in the captured push row also needs to be
  live-rewritten. In this first run the live activity token was
  `0000f1376a2dc728`, while the captured row used `0000f1376a2e088e`.
- The session ended with the client removed from the activity world
  (`baboon` screenshot captured as `after-activity-reset.png`), and server
  summary reported `pushes_sent="" push_index=0 push_count=0`.

Second live run:

- Run directory:
  `.d1/runlogs/xander-state-probe-live-token-20260618-021302/`
- Server used the token-rewritten payload
  `0x9:010000f1376a2dc728000000050000003e0000001a3eb1986286c0a00bc000000f0d081270000000ff1986286c0e009800000158d120000082c210000020da0575fc810800000000029418000347e0`
  and `-bap-push-trigger post-id-0x08-52`.
- The corrected trigger was not exercised. The client rendered character
  select with Titan highlighted and continued main-connection BAP keepalives,
  but remote-pad Cross, the known analog-plus-double-Cross select sequence, and
  keyboard-mapped `tap cross` all failed to transition into orbit.
- The run trace contains only connection `0`; no activity connection was
  opened, no selected-account `0x08` trigger point occurred, and no push was
  sent.

Updated next step: restart from a clean title/session and first prove
character selection is accepting input before running the corrected
`post-id-0x08-52` Xander state-row probe. The proof signal remains either a
client `0x08` long `0x15` selector carrying the `c802` suffix, or visible
Tower/vendor quest affordance change after the injected kind-`0x05` state row.

## Addendum: Static Push Token Rewrite Hook

- Added a generic disabled-by-default server option:
  `-bap-push-rewrite-selected-account-token`.
- The hook applies only to static BAP `0x09` push payloads, including
  `-bap-push-mode hex` entries. At send time it takes the captured
  selected-account envelope token from `payload[1:9]` and rewrites that token,
  plus the matching body-token suffix variant, to the live selected-account
  service token learned from the current activity replay connection.
- `tools/ps3_custom_server_capture.py` now exposes the same control as
  `--bap-push-rewrite-selected-account-token`, so the next Xander first-layer
  probe no longer needs a manually edited payload:

  ```sh
  XANDER_STATE=$(
    python3 tools/extract_bap_push_hex.py \
      captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
      --frame-order 79684 --id 0x09 --bare
  )
  sudo python3 tools/ps3_custom_server_capture.py \
    --listen-ip <server-ip> \
    --interface <ps3-facing-interface> \
    --ps3-ip <ps3-or-rpcs3-ip> \
    --bap-push-hex "$XANDER_STATE" \
    --bap-push-rewrite-selected-account-token \
    --bap-push-trigger post-id-0x08-52
  ```

- This is still not a live proof of the Xander affordance bit. It removes the
  packet-preparation blocker found in the first live run and makes the next
  corrected trigger probe deterministic once character selection/input is
  working again.

## Addendum: State-Row Sequence Narrowing

Added `tools/analyze_selected_account_state_rows.py` to summarize
selected-account server `0x09` rows by kind, body length, contained bytes,
clock window, tail, and 32-bit word offset. This is a focused companion to the
offer analyzer for testing whether an earlier Tower/world-state row causes the
client to choose the Xander `0x15`/`c802` selector.

Broad scan for the candidate word:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --contains 86c0a00b --show-words --diff-by-offset --tail-len 14
```

Result summary:

- 6 selected-account kind-`0x05` server rows contain bytes `86c0a00b`.
- Length groups are one len-`40`, one len-`59`, two len-`62`, and two large
  len-`11383` Tower-state snapshots.
- Four of the six have `word@0x08 = 0x86c0a00b`; the two large snapshots only
  contain that byte sequence elsewhere in the body.

The focused `17:12:58..17:13:05` 62-byte comparison is:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:12:58 --end 17:13:05 --body-len 62 \
  --show-words --diff-by-offset --tail-len 14
```

Key rows:

- `17:12:59.158`, frame `79358`, ctx `209`, sha `bca79e42`:
  `w08=0x86c0a008`, `w0c=0x4000000f`, `w10=0x0d082270`,
  `w14=0x0000007f`, `w28=0x42100000`, `w2c=0x20ba0575`,
  tail `fc810800000000029418000344d0`.
- `17:13:02.061`, frame `79542`, ctx `214`, sha `5bca814b`:
  `w08=0x86c0a00b`, `w0c=0xc000000f`, `w10=0x0d082270`,
  `w14=0x000000fb`, `w28=0x82100000`, `w2c=0x20ca0575`,
  tail `fc81080000000002941800034670`.
- `17:13:04.261`, frame `79684`, ctx `222`, sha `bedcd8fe`:
  `w08=0x86c0a00b`, `w0c=0xc000000f`, `w10=0x0d081270`,
  `w14=0x000000ff`, `w28=0xc2100000`, `w2c=0x20da0575`,
  tail `fc810800000000029418000347e0`.

Stable words across those three rows are `w00=0x0000001a`,
`w18=0x1986286c`, `w1c=0x0e009800`, `w20=0x000158d1`,
`w24=0x20000082`, `w30=0xfc810800`, `w34=0x00000002`, and
`w38=0x94180003`.

Whole-capture len-`62` summary:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --body-len 62 --summary-only
```

This found 45 selected-account kind-`0x05` len-`62` rows. `word@0x08`
distribution is dominated by `0x7a01e000` and `0xf2042000` with 15 each;
`0x86c0a00b` appears exactly twice, both immediately before Xander.

Interpretation update: the single frame-`79684` row remains the narrowest
first-layer injection target, but `86c0a00b` by itself is not enough to call an
NPC marker. If the single-row `post-id-0x08-52` token-rewritten live probe does
not make the client choose the `c802` selector, replay the three-row
presequence (`79358`, `79542`, `79684`) as a comma-separated `--bap-push-hex`
burst on the same live trigger. The server's default `burst` cadence sends all
entries on the first matching trigger; `per-trigger` would intentionally send
only one entry per matching request.

## Addendum: Wrapper STUN Split And Three-Row Live Admission Probe

The first wrapper-managed rerun
`.d1/runlogs/xander-state-probe-wrapper-post24-short15-20260618/` failed before
BAP with `marionberry`. SignOn and content manifest requests succeeded, but the
wrapper had bound d1-server STUN/NAT listeners on `127.0.0.1` while the RPCS3
local host-IP replacement sent Demonware STUN traffic to `127.0.0.2`. Corrected
runs appended `-stun 127.0.0.2:3478,127.0.0.2:3074,127.0.0.2:3075`; the
wrapper now has `--stun-listen-ip` so this no longer needs raw
`--server-arg=-stun` overrides.

Corrected wrapper runs used the three nearby Xander kind-`0x05` state rows as a
single burst, with selected-account token rewriting enabled:

- frame `79358`, tail `029418000344d0`;
- frame `79542`, tail `02941800034670`;
- frame `79684`, tail `029418000347e0`.

Run `.d1/runlogs/xander-state-probe-wrapper-stun2-post24-short15-20260618/`
used `--bap-push-trigger post-id-0x08-52`. It reached the activity
selected-account path and the post-`0x24`/short-`0x15` continuation, but
`post-id-0x08-52` did not fire before the activity BAP reset. This proves the
trigger suffix counts live client `0x08` requests on that connection, not the
captured frame/event index.

Run `.d1/runlogs/xander-state-probe-wrapper-stun2-post24-short15-push43-20260618/`
used `post-id-0x08-43`. The server built the three-row push plan, but it fired
after the terminal response boundary and the write failed with a broken pipe.
In this flow the live request index is effectively two behind the
selected-account outer context (`post-id-0x08-43` landed around context `45`),
so that trigger is too late for packet admission.

Run `.d1/runlogs/xander-state-probe-wrapper-stun2-post24-short15-push40-20260618/`
used `post-id-0x08-40`. This fired at selected-account context `42`, before
the teardown:

- line `439`: push plan built for all three selected-account `0x09` rows;
- lines `440..442`: all three rows sent, with the captured
  `0000f1376a2e088e` service token rewritten to the live
  `0000f1376a2dc728` token;
- line `497`: session summary reports
  `pushes_sent="#1:bap=0x9(selected-account)/len=79 #2:bap=0x9(selected-account)/len=79 #3:bap=0x9(selected-account)/len=79"`,
  `push_index=3`, and `push_count=3`.

The post-push client continued selected-account polling through context `53`
and then disconnected; the screenshot
`.d1/runlogs/xander-state-probe-wrapper-stun2-post24-short15-push40-20260618/current-tail-check.png`
shows the ship/loading scene, not the Tower or a Xander UI. Treat this as a
successful packet-admission/token-rewrite proof for the three-row state burst,
but not as a proof that those rows alone create the visible Xander
quest-available affordance. The next protocol step is to either pair this
admitted burst with the frame-`79696` `0x0b` offer materializer after the
client's next relevant selector, or replay a larger pre-Xander selected-account
world-state window before lowering confidence in the row set.

## Addendum: Corrected Post-52 Probe Reached Activity But Not Trigger

Run directory: `.d1/runlogs/xander-state-probe-post52-20260618-032957/`.

Built `.d1/bin/d1-server-current` from the current worktree and ran the local
server with `tower-solo-gold`, activity endpoint `127.0.0.1:30001`,
`-bap-push-mode hex`, frame-`79684` push,
`-bap-push-rewrite-selected-account-token`, and
`-bap-push-trigger post-id-0x08-52`.

RPCS3/PINE showed Destiny `NPUB31202` / version `01.24` running on the custom
RPCS3 build. The initial single Cross at character select stalled, but
`tools/input_examples/from_charselect_titan_tower_launch_panel.yml` recovered
the flow; the flow summary was `status: ok`, and the main connection emitted
selected-character `0x02be` at context `58`.

The activity selected-account connection opened, but this strict local profile
disconnected after only 11 selected-account `0x08` requests. The last request
was outer context `13`, selected-account kind `0x0e`, so request index `52` was
never reached. Server summary: `pushes_sent=""`, `push_index=0`,
`push_count=0`. Final screenshot `final-screen.png` shows `porpoise`.

Trace checks:

- no `0000c802000000000000` selected-account offer selector.
- no frame-`79684` tail `029418000347e0`, because the push never sent.
- `86c0a00b` appears twice only inside existing large selected-account state
  payloads.

Interpretation: the corrected trigger was configured with live token rewriting
and the input blocker is resolved, but this strict command did not reproduce
the earlier 52/59-request Tower activity branch. Next live proof should rerun
with the older activity selected-account continuation flags/profile that
reaches request 52+, or intentionally lower the trigger for a
row-admission-only probe while treating it as non-analogous to the captured
Xander pre-selector timing.

## Addendum: Title-Aware Compatibility Probe Reached 35 Requests

Invalid run directory:
`.d1/runlogs/xander-state-probe-compat-20260618-continue1/`.

This run used the older selected-account continuation flags and the
frame-`79684` token-rewritten push configuration, but it launched
`tools/input_examples/from_charselect_titan_tower_launch_panel.yml` while the
game was still at the title screen. The flow reached character select and timed
out before orbit. It is useful only as an input-script boundary: the
`from_charselect` Tower flow assumes the game is already at character select.

Valid run directory:
`.d1/runlogs/xander-state-probe-compat-titleflow-20260618/`.

This run rebuilt `.d1/bin/d1-server-current`, started RPCS3 through
`tools/rpcs3ctl.py`, and ran `tower-solo-gold` with activity endpoint
`127.0.0.1:30001`, peer UDP disabled, `-bap-push-mode hex`, the frame-`79684`
`0x09` kind-`0x05` row, `-bap-push-rewrite-selected-account-token`, and
`-bap-push-trigger post-id-0x08-52`. It also enabled the older compatibility
flags for pre-activity launch records, selected-account probe deferral,
post-probe `0x25`/`0x15` promotion, post-`0x2f` and post-`0x25` poll
continuation, and post-`0x25` status-only responses.

The title-aware flow
`tools/input_examples/select_titan_tower_launch_panel.yml` completed with
`status: ok`: it selected the Titan, reached orbit, opened the Tower launch
panel, and started travel. The activity selected-account connection opened on
conn index `1`, and the server rewrote the captured selected-account service
token to the live token `0000f1376a2dc728`.

Trace recount:

- selected-account `0x08` requests on activity conn `1`: `35`.
- Last repeated poll before reset: contexts `27..36`, selected-account kind
  `0x0f`, deferred at the preserved responding `0x24` branch.
- Final activity request: outer context `37`, selected-account kind `0x15`,
  declared len `3`, body `000000`, trailer `00ee0000`.
- Server response to that final request: selected-account `0x09`, kind `0x05`,
  payload len `23`, body len `6`, body head `000000001580`.
- Client reset the activity BAP connection immediately afterward; final screen
  was `porpoise`.

Trace checks found no `0000c802000000000000` Xander offer selector and no
frame-`79684` tail `029418000347e0`. Server summary reports
`pushes_sent=""`, `push_index=0`, `push_count=0`. The `post-id-0x08-52`
trigger never fired, so this is not a negative proof for the candidate Xander
state row. It does show that the compatibility flags improve this branch from
the strict-profile 11 selected-account requests to 35, but still do not reach
the captured-analogous trigger.

Next options:

- Continue selected-account replay compatibility around the context-`37`
  kind-`0x15` len-`3` branch so the activity stream can progress beyond 35
  requests and reach `post-id-0x08-52`.
- Or lower the trigger for a row-admission-only probe, while explicitly
  treating that result as non-analogous to the captured Xander pre-selector
  timing.

## Addendum: Release-24 And Terminal-15 Boundary Probes

Run directories:

- `.d1/runlogs/xander-state-probe-release24-20260618/`
- `.d1/runlogs/xander-state-probe-release24-ns15-20260618/`
- `.d1/runlogs/xander-state-probe-release24-ns15-skip2f-20260618/`
- `.d1/runlogs/xander-state-probe-release24-ns15-terminal2-20260618/`

The first release-24 run used `tower-solo-gold`, activity endpoint
`127.0.0.1:30001`, the frame-`79684` selected-account push, token rewriting,
and trigger `post-id-0x08-52`. It kept the older selected-account continuation
flags and added
`-bap-replay-activity-selected-account-release-responding-24-after-polls 10`.
The activity selected-account connection reached 45 client `0x08` requests.
The release fired at activity context `35`, after ten deferred polls, and then
hit a new boundary: selected-account kind `0x2f`, declared body len `36`, body
`0000000000024e900000043000001210000001f00001d9f0000e933008e58980003bef00`,
trailer `00454780`, followed by repeated `0x0f` polls and a short kind-`0x15`
with declared body len `3`, body `000000`, trailer `00ee0000`. The push did
not fire; the trace has no frame-`79684` tail `029418000347e0` and no Xander
offer selector `0000c802000000000000`. Final screenshot
`final-after-release24.png` shows `porpoise`.

The second run added
`-bap-replay-activity-selected-account-release-nonstatus-15-to-live-after-polls 4`.
It again reached 45 selected-account `0x08` requests, released the responding
`0x24` branch after ten polls, then deferred through the preserved non-status
`0x15` branch and reached the same `0x2f`/short-`0x15` boundary. The push
still did not fire, and the final screenshot `final-after-release24-ns15.png`
shows `porpoise`.

The third run added replay support for skipping captured no-response kind
`0x2f` before a terminal short-`0x15` branch. It reached the Tower launch panel
but the input flow stopped there; a direct `python3 tools/rpcs3ctl.py tap cross`
started travel. The activity stream still answered the final live short-`0x15`
with the minimal `0x05`/len-`6` response, then ended at `porpoise`. Offline
capture review showed why: the relevant captured terminal-looking branches in
`captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl` use
declared body len `2`, body `0000`, not the live declared body len `3`, body
`000000`. Captured event `146` is selected-account kind `0x15`, declared body
len `2`, body `0000`, trailer `0000a140`, followed by server rows
`0x05`/len-`45`, `0x0b`/len-`18`, `0x01`/len-`302`, and `0x02`/len-`5`.

The final run added a terminal-branch-only compatibility rule for small zero
bodies: captured/live selected-account short-`0x15` bodies with len `1..3` are
compatible only when both bodies are all zero and the captured branch is already
classified by `selectedAccountPost25PollTerminal15Branch`. This is intentionally
not a generic short-`0x15` rule, because the same capture also has status
branches with declared body len `2`, body `0000`. The first implementation was
too broad and broke
`TestCaptureReplaySelectedAccountPost25Short15SkipsRespondingStatusToTerminalBranch`;
the fixed version gates the small-zero compatibility on terminal-burst
classification.

The terminal2 live run did not exercise the new `0x2f`/small-zero terminal
path: after the responding-`0x24` release fired at activity context `34`, the
next live request was immediately short kind `0x15`, declared body len `3`,
body `000000`, trailer `00ee0000`, and the server answered the minimal
`0x05`/len-`6` response. Activity selected-account count reached only 35 before
the reset. Server summary still showed `pushes_sent=""`, `push_index=0`,
`push_count=0`, and final screenshot `current-after-boundary.png` shows
`porpoise`.

Code update:

- `internal/bap/replay.go` now treats kind `0x2f` as skippable in the
  terminal-short release paths.
- The new `selectedAccountSmallZeroBodyPayloadsCompatible` helper is applied
  only for terminal-burst branches, not ordinary status branches.
- `internal/bap/replay_test.go` adds
  `TestCaptureReplaySelectedAccountShort15ReleaseSkipsNoResponse2FBeforeTerminalBranch`
  to cover a captured no-response `0x2f` followed by captured terminal
  short-`0x15` len `2`/body `0000` and live terminal short-`0x15` len
  `3`/body `000000`.

Verification:

```sh
go test ./internal/bap
```

passed after the terminal-burst gate was added.

Current interpretation: the frame-`79684` Xander state-row candidate is still
concrete but unproven live. None of these runs sent the candidate push, so
there is still no negative proof for the row. The remaining blocker is
selected-account replay compatibility before a captured-analogous
`post-id-0x08-52` trigger is reachable. The next protocol-faithful probe should
handle the immediate short-`0x15` after the responding-`0x24` release without
falling back to the minimal status response, then rerun the frame-`79358`,
`79542`, `79684` pre-selector burst before testing the frame-`79696`
materializer. A lowered-trigger row-admission probe is still possible, but it
should be labeled non-analogous to the captured Xander timing.

## Addendum: Post-24 Immediate Short-15 Replay Support

Code update:

- `internal/bap/replay.go` now remembers the capture event index immediately
  after the selected-account responding-`0x24` branch is released to live
  polling.
- If the next live selected-account request is a terminal-style short kind
  `0x15`, the replay session can now consume the captured post-`0x24`
  continuation instead of answering with the minimal status row. The path is
  guarded to the exact release point, status-only post-`0x25` continuation
  mode, short all-zero live body, and no full selected-account continuation.
- The scanner skips captured terminal-short-compatible no-response/status rows
  before matching the captured `0x15` response and rewriting it to the live
  request context.
- `internal/bap/replay_test.go` adds
  `TestCaptureReplaySelectedAccountPost24ReleaseShort15UsesCapturedContinuation`,
  covering the live len-`3` all-zero short `0x15` after a responding-`0x24`
  release and a captured continuation separated by skippable selected-account
  rows.

Verification:

```sh
go test ./internal/bap
```

passed.

Live rerun directory:
`.d1/runlogs/xander-state-probe-post24-short15-20260618/`.

This rerun used the frame-`79684` selected-account push, token rewriting,
trigger `post-id-0x08-52`, selected-account release-24/release-15
compatibility flags, and the new post-`0x24` short-`0x15` replay path. The
first direct attempt used the local `d1-local` certificate and failed TLS with
`unknown certificate`, so it was discarded. The second direct attempt used the
trusted capture-CA leaf certificate from
`.d1/runlogs/rpcs3-live-cert/leaf-certs/`; SignOn and the retail content
manifest succeeded, but the client stopped at `marionberry` before opening any
BAP connection. RPCS3 DNS/connect events for the valid direct attempt show
connections only to DNS, HTTPS SignOn, and HTTP content; there were no
connections to the configured BAP listeners on `10000` or `30001`.

This is not a Xander or selected-account replay result. The new replay branch
was never exercised. The likely immediate problem is a direct-server launch
environment mismatch versus the wrapper-managed DNS/cert/server setup, or a
SignOn response difference from prior successful runs.

Next probe:

- Rerun the same Xander test through the wrapper-managed path, or compare the
  direct SignOn response against a previous successful wrapper run before using
  the direct server command again.
- Once BAP opens and selected-account request 52+ is reachable, reuse the
  frame-`79358`, `79542`, `79684` pre-selector burst, then test the frame
  `79696` `0x0b`/len-`1701` materializer.

## Addendum: Early Materializer Pairing Probe

Live rerun directory:
`.d1/runlogs/xander-state-materializer-pertrigger-20260618/`.

This wrapper-managed run used `--stun-listen-ip 127.0.0.2`,
`tools/input_examples/select_titan_tower_launch_panel.yml`, trigger
`post-id-0x08-from-40`, cadence `per-trigger`, and token rewriting. The push
bundle was:

- frame `79358`, selected-account `0x05`/len-`62`, tail
  `029418000344d0`
- frame `79542`, selected-account `0x05`/len-`62`, tail
  `02941800034670`
- frame `79684`, selected-account `0x05`/len-`62`, tail
  `029418000347e0`
- frame `79696`, selected-account `0x0b`, BAP payload len `1718`, materializer
  body len `1701`, tail `030000000040000811c9dc50`

The activity selected-account stream built the four-packet plan at
`07:29:49.118` and sent all four token-rewritten packets. The session summary
for remote `127.0.0.1:56484` reports:

```text
pushes_sent="#1:bap=0x9(selected-account)/len=79 #2:bap=0x9(selected-account)/len=79 #3:bap=0x9(selected-account)/len=79 #4:bap=0x9(selected-account)/len=1718" push_index=4 push_count=4
```

This proves the early-trigger packet path can admit both the three-row
pre-selector burst and the frame-`79696` materializer. It does not prove the
visible Tower/Xander affordance. The latest screenshot,
`.d1/runlogs/xander-state-materializer-pertrigger-20260618/current-after-wait.png`,
still shows ship/loading. Immediately after the push burst the activity stream
disconnected, and the following character/login stream emitted `0xab`
application-wrapper payloads before disconnecting.

Interpretation: this is a negative result for the specific one-off early
materializer timing/shape as visible proof, but not a negative for
selected-account world state generally. The next useful Xander probe is either
a larger selected-account world-state window before the Xander selector, or a
captured-timing replay path that reaches the real `post-id-0x08-52+` region
before injecting the same rows.

## Addendum: Focused 16-Row Pre-Selector Window Probe

Updated `tools/extract_bap_push_hex.py` so it can extract ordered push bundles
by connection index, clock window, selected-account response kind, and
comma-joined output:

```sh
python3 tools/extract_bap_push_hex.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:12:58.6 --end 17:13:04.3 \
  --conn-index 20 --id 0x09 --selected-account-kind 0x05 --join
```

That command returns 16 selected-account `0x09`/kind-`0x05` rows from the
focused pre-Xander window. It includes the prior three-row candidates:

- frame `79358`, tail `029418000344d0`;
- frame `79542`, tail `02941800034670`;
- frame `79684`, tail `029418000347e0`.

Live run directory:
`.d1/runlogs/xander-state-window16-pertrigger-20260618/`.

This wrapper-managed RPCS3 run used `--stun-listen-ip 127.0.0.2`,
`tools/input_examples/select_titan_tower_launch_panel.yml`, trigger
`post-id-0x08-from-40`, cadence `per-trigger`, and selected-account token
rewriting. The flow summary completed with `status: ok`; screenshots show
orbit/ship travel, not Tower or vendor UI.

The activity selected-account stream built the 16-packet push plan at
`07:46:01.652` and sent all 16 token-rewritten rows before teardown. The
session summary for remote `127.0.0.1:56721` reports:

```text
pushes_sent="#1:bap=0x9(selected-account)/len=57 #2:bap=0x9(selected-account)/len=76 #3:bap=0x9(selected-account)/len=79 #4:bap=0x9(selected-account)/len=57 #5:bap=0x9(selected-account)/len=62 #6:bap=0x9(selected-account)/len=57 #7:bap=0x9(selected-account)/len=76 #8:bap=0x9(selected-account)/len=79 #9:bap=0x9(selected-account)/len=91 #10:bap=0x9(selected-account)/len=57 #11:bap=0x9(selected-account)/len=57 #12:bap=0x9(selected-account)/len=71 #13:bap=0x9(selected-account)/len=76 #14:bap=0x9(selected-account)/len=83 #15:bap=0x9(selected-account)/len=64 #16:bap=0x9(selected-account)/len=79" push_index=16 push_count=16
```

Post-push checks:

- no selected-account request body contained the Xander
  `0000c802000000000000` selector;
- the activity stream continued repeated kind-`0x0f` polls through context
  `67`, then sent only a short kind-`0x15` body `000000` with trailer
  `00ee0000`;
- the main connection later emitted `0xab` application-wrapper/report payloads
  and disconnected;
- the latest screenshots remained in orbit/ship/loading, so there is no
  visible Xander affordance proof.

Interpretation: the focused 16-row world-state window is packet-admitted and
reproducible, but it is still not sufficient at this early replay timing to
make the client choose the Xander `c802` offer branch or show a Tower/vendor
quest affordance. The next useful Xander tests are either a larger/earlier
selected-account world-state slice, or a capture-faithful replay path that
reaches the real captured selector timing before injecting the same window and
frame-`79696` materializer.

## Addendum: Broader Pre-Xander Slice Audit

Added `--summary` to `tools/extract_bap_push_hex.py` so multi-frame replay
windows can be checked without dumping the full `-bap-push-hex` string. The
new mode prints total payload bytes, selected-account shape counts, and ordered
frame metadata.

The exact same-connection lookback printed by
`tools/analyze_selected_account_offers.py --start 17:09:40 --end 17:13:05
--all --lookback-seconds 8.0 --focus-suffix 0000c802000000000000` shows that
the captured Xander `0x15`/`c802` selector is preceded by 17 selected-account
kind-`0x05` rows, not the 16 rows in the already-tested
`17:12:58.6..17:13:04.3` bundle. The missing row is frame `79226`, ctx `206`,
time `17:12:56.953`, kind `0x05`, body len `80`, tail
`00000000a5060000d0d0`.

Summary command:

```sh
python3 tools/extract_bap_push_hex.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:12:56.9 --end 17:13:04.3 \
  --conn-index 20 --id 0x09 --selected-account-kind 0x05 --summary
```

Result:

- 17 selected-account `0x09`/kind-`0x05` rows, total payload bytes `1218`.
- Shape counts: five len-`40`, three len-`59`, three len-`62`, and one each
  len `45/47/54/66/74/80`.
- The known tails `029418000344d0`, `02941800034670`, and `029418000347e0`
  are still the three 62-byte rows inside this stricter lookback.

Broader connection-20 audit:

```sh
python3 tools/extract_bap_push_hex.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:12:23.6 --end 17:13:04.3 \
  --conn-index 20 --id 0x09 --summary
```

Result:

- 84 selected-account server rows, total payload bytes `18813`.
- This window starts at frame `77188`, ctx `139`, a kind-`0x0b` len-`1722`
  row, and includes the selected-account setup/materializer burst through
  `17:12:25.764`.
- It includes one kind-`0x05` len-`1597` state row at frame `77206`, ctx
  `144`, plus large kind-`0x0b` materializers of body len `1705`, `1706`,
  `1722`, and `1776`, and `0x17`/`0x18` rows of body len `1538`.
- Filtering this same window to kind `0x05` gives 61 rows, total payload bytes
  `5719`, including all 17 strict-lookback rows.

Separate `86c0a00b` scan across `17:09:40..17:13:05` found five server
kind-`0x05` rows containing that byte sequence: two large len-`11383` rows on
the earlier connection `18` at `17:09:45.861` and `17:09:59.559`, a
conn-`20` len-`59` row at `17:12:27.060`, and the two immediate Xander
len-`62` rows at `17:13:02.061` and `17:13:04.261`. The huge snapshot rows
are not on the same selected-account connection as Xander, so they are useful
for pattern comparison but not a direct conn-`20` replay slice.

Interpretation update: the admitted 16-row probe is now scoped more narrowly
as a negative for the late `17:12:58.6..17:13:04.3` kind-`0x05` window at
early replay timing. It did not include the full captured 8-second lookback,
and it did not include the earlier conn-`20` setup/materializer burst. The next
offline-defined live probes are therefore:

1. replay the strict 17-row kind-`0x05` lookback, preferably at a
   capture-faithful post-`0x08` index if replay compatibility reaches it; and
2. if that still fails, replay a broader conn-`20` slice starting
   `17:12:23.6`, first as the 61 kind-`0x05` rows and then, if needed, as all
   84 selected-account `0x09` rows including the large setup/materializer
   responses.

## Addendum: Strict 17-Row Pre-Selector Window Probe

Live run directory:
`.d1/runlogs/xander-state-window17-pertrigger-20260618/`.

This wrapper-managed run used the default RPCS3 Destiny boot target
`%RPCS3_GAMEID%:NPUB31202` on the custom RPCS3 build, with no marker-specific
EBOOT selected. The first wrapper attempt failed while binding privileged DNS
port `53`; the valid run used `--dns-port 1053`, `--stun-listen-ip 127.0.0.2`,
`--activity-state-udp-endpoint none`, `--compat-profile tower-20260605-flags`,
trigger `post-id-0x08-from-40`, cadence `per-trigger`, and
`--bap-push-rewrite-selected-account-token`.

The exact push bundle came from:

```sh
python3 tools/extract_bap_push_hex.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:12:56.9 --end 17:13:04.3 \
  --conn-index 20 --id 0x09 --selected-account-kind 0x05 --join
```

The corresponding summary command reports 17 selected-account `0x09`/kind
`0x05` rows and `1218` total payload bytes. This run therefore included the
previously omitted strict-lookback first row:

- `17:12:56.953`, frame `79226`, ctx `206`, payload len `97`, body len `80`,
  tail `00000000a5060000d0d0`.

The deterministic input flow
`tools/input_examples/select_titan_tower_launch_panel.yml` completed with
`status: ok`; the flow's final checkpoint
`.d1/runlogs/xander-state-window17-pertrigger-20260618/flow-select-titan-tower/036-screenshot.png`
shows the normal ship/loading scene.

The activity selected-account stream sent the whole 17-row plan. The push lines
are `421`, `429`, `436`, `441`, `445`, `453`, `457`, `465`, `469`, `473`,
`481`, `486`, `494`, `498`, `502`, `510`, and `514` in `d1-server.log`. Every
push has `selected_account_token_rewritten=true`; the payload lengths are:

```text
97, 57, 76, 79, 57, 62, 57, 76, 79, 91, 57, 57, 71, 76, 83, 64, 79
```

The activity session summary at log line `570` reports:

```text
pushes_sent="#1:bap=0x9(selected-account)/len=97 #2:bap=0x9(selected-account)/len=57 #3:bap=0x9(selected-account)/len=76 #4:bap=0x9(selected-account)/len=79 #5:bap=0x9(selected-account)/len=57 #6:bap=0x9(selected-account)/len=62 #7:bap=0x9(selected-account)/len=57 #8:bap=0x9(selected-account)/len=76 #9:bap=0x9(selected-account)/len=79 #10:bap=0x9(selected-account)/len=91 #11:bap=0x9(selected-account)/len=57 #12:bap=0x9(selected-account)/len=57 #13:bap=0x9(selected-account)/len=71 #14:bap=0x9(selected-account)/len=76 #15:bap=0x9(selected-account)/len=83 #16:bap=0x9(selected-account)/len=64 #17:bap=0x9(selected-account)/len=79" push_index=17 push_count=17
```

Post-push checks:

- targeted search found no selected-account request carrying
  `0000c802000000000000`;
- after the injected rows, the activity stream continued kind `0x0f` polling
  through context `68`, then sent only the terminal short kind `0x15`, body
  `000000`, trailer `00ee0000`;
- the main connection later emitted application-wrapper/report payloads and
  disconnected;
- the latest screenshot `.d1/screenshots/rpcs3-20260618-084957.png` shows
  `porpoise`, not Tower or a vendor UI.

Interpretation: the exact strict 17-row kind-`0x05` pre-Xander lookback is now
packet-admitted with live token rewrite, but it is still a negative for
visible Xander affordance proof at this early replay timing. The next useful
live probes are the already-defined broader conn-`20` slices: first the 61
kind-`0x05` rows from `17:12:23.6..17:13:04.3`, then all 84 selected-account
`0x09` rows from the same window if needed. A captured-timing path that reaches
the real `post-id-0x08-52+` selector region remains the cleaner control if
selected-account replay compatibility can be improved.

## Addendum: Broader 61-Row Kind-0x05 Burst Probe

Live run directory:
`.d1/runlogs/xander-state-window61-burst-20260618/`.

This wrapper-managed run tested the broader connection-20 kind-`0x05`
selected-account state slice from `17:12:23.6..17:13:04.3`, while still
excluding the non-`0x05` setup/materializer rows. It used the same corrected
local RPCS3 wrapper shape as the strict 17-row run: DNS on port `1053`,
`--stun-listen-ip 127.0.0.2`, `--activity-state-udp-endpoint none`,
`--compat-profile tower-20260605-flags`, selected-account token rewriting, and
trigger `post-id-0x08-from-40`. The push cadence was `burst` with
`--bap-push-delay 20ms` so the 61-row packet-admission test would finish before
the activity selected-account stream tore down.

The extracted bundle summary was:

```sh
python3 tools/extract_bap_push_hex.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:12:23.6 --end 17:13:04.3 \
  --conn-index 20 --id 0x09 --selected-account-kind 0x05 --summary
```

Result:

- 61 selected-account `0x09`/kind-`0x05` rows, total payload bytes `5719`.
- Shape counts included the large setup/state row at frame `77206`
  (`payload_len=1614`, body len `1597`), two payload len `39` rows, fifteen
  len `57` rows, and the full strict 17-row lookback through frame `79684`.
- The first row was `17:12:23.860`, frame `77206`, ctx `144`, tail
  `003bcd8858060000cbb0`; the last row was `17:13:04.261`, frame `79684`,
  ctx `222`, tail `000000029418000347e0`.

The deterministic flow
`tools/input_examples/select_titan_tower_launch_panel.yml` completed with
`status: ok`. The flow's final checkpoint
`.d1/runlogs/xander-state-window61-burst-20260618/flow-select-titan-tower/036-screenshot.png`
shows the normal ship/loading scene.

The activity selected-account stream built a 61-packet push plan at
`09:00:01.621` and sent all 61 token-rewritten rows. The session summary for
remote `127.0.0.1:58011` reports:

```text
push_index=61 push_count=61
```

The sent payload lengths were the expected ordered kind-`0x05` sequence:

```text
1614, 57, 82, 57, 76, 103, 57, 112, 57, 76, 61, 70, 76, 57, 116, 57, 62, 61, 62, 61, 62, 60, 61, 60, 57, 79, 61, 57, 62, 39, 39, 155, 61, 62, 57, 61, 60, 57, 61, 62, 61, 61, 62, 70, 97, 57, 76, 79, 57, 62, 57, 76, 79, 91, 57, 57, 71, 76, 83, 64, 79
```

Post-push checks:

- no selected-account request body contained
  `0000c802000000000000`;
- after the burst, the live activity stream sent a kind `0x2f`, several large
  kind `0x25` bodies, repeated kind `0x0f` polls, and finally only the
  terminal short kind `0x15`, body `000000`, trailer `00ee0000`;
- the activity stream disconnected and the final flow checkpoint remained in
  ship/loading rather than Tower or a vendor UI.

Interpretation: the broader 61-row kind-`0x05` connection-20 state slice is
also packet-admitted with live token rewrite, but it is still a negative for
making the client choose the unique Xander `c802` offer selector or exposing a
visible Xander quest affordance at this early replay timing. The next defined
Xander live probe is the full 84-row selected-account `0x09` slice from the
same `17:12:23.6..17:13:04.3` window, including the large non-`0x05`
setup/materializer rows. A captured-timing replay path that reaches the real
`post-id-0x08-52+` selector region remains the cleaner control if replay
compatibility can be improved.

## Addendum: Full 84-Row Burst Probe Partial Admission

Live run directory:
`.d1/runlogs/xander-state-window84-burst-20260618/`.

This wrapper-managed run attempted the full connection-20 selected-account
`0x09` response slice from `17:12:23.6..17:13:04.3`, including both the 61
kind-`0x05` rows already tested and the non-`0x05` setup/materializer rows.
The extraction command was:

```sh
python3 tools/extract_bap_push_hex.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:12:23.6 --end 17:13:04.3 \
  --conn-index 20 --id 0x09 --summary
```

Result:

- 84 selected-account `0x09` rows, total payload bytes `18813`.
- The bundle includes 61 kind-`0x05` rows plus setup/materializer rows:
  kind `0x01`, `0x02`, `0x0b`, `0x17`, `0x18`, `0x1b`, `0x1d`, and `0x2a`.
- The first row is `17:12:23.656`, frame `77188`, ctx `139`, kind `0x0b`,
  payload len `1739`; the last row is `17:13:04.261`, frame `79684`,
  ctx `222`, kind `0x05`, payload len `79`.

The live run used the same corrected wrapper shape as the 61-row test, with
selected-account token rewriting, trigger `post-id-0x08-from-40`, burst cadence,
and `--bap-push-delay 20ms`. The deterministic input flow
`tools/input_examples/select_titan_tower_launch_panel.yml` completed with
`status: ok`.

At `09:10:03.868`, the server built the 84-packet push plan. It sent only the
first 30 token-rewritten rows before the selected-account connection reset:

```text
1739, 19, 209, 21, 19, 1614, 131, 1723, 1722, 19, 319, 22, 57, 34, 19, 218, 21, 82, 1793, 57, 39, 319, 22, 76, 21, 103, 57, 1555, 112, 1555
```

Packet 31 was the next payload-len-`1555` row, captured at frame `77364`,
ctx `169`, kind `0x18`. The write failed with:

```text
write tcp 127.0.0.1:30001->127.0.0.1:58184: write: broken pipe
```

The client then reset the connection. The session summary lists the first 30
sent rows and `push_count=84`; `rg -c "bap push sent"` also reports `30`.

Post-push checks found no selected-account request containing
`0000c802000000000000`. The final screenshot
`.d1/runlogs/xander-state-window84-burst-20260618/current-after-push-window.png`
shows `porpoise`.

Interpretation: this is a partial packet-admission boundary for the unpaced
all-84 burst, not a semantic negative for the full selected-account slice. The
next useful all-84 test should either pace the rows substantially, split the
bundle at the captured frame groups, or use a replay-compatibility path that
reaches the captured `post-id-0x08-52+` selector timing before injecting.

## Addendum: Paced All-84 Follow-up Runs

Live run directories:

- `.d1/runlogs/xander-state-window84-paced150-20260618/`
- `.d1/runlogs/xander-state-window84-paced150-from27-20260618/`

Both runs reused the same extracted full connection-20 selected-account bundle
from `17:12:23.6..17:13:04.3`:

```sh
python3 tools/extract_bap_push_hex.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:12:23.6 --end 17:13:04.3 \
  --conn-index 20 --id 0x09 --summary
```

The bundle remains:

- 84 selected-account `0x09` rows, total payload bytes `18813`.
- 61 kind-`0x05` rows plus non-`0x05` setup/materializer rows of kinds
  `0x01`, `0x02`, `0x0b`, `0x17`, `0x18`, `0x1b`, `0x1d`, and `0x2a`.
- First row: `17:12:23.656`, frame `77188`, ctx `139`, kind `0x0b`,
  payload len `1739`.
- Last row: `17:13:04.261`, frame `79684`, ctx `222`, kind `0x05`,
  payload len `79`.

The first paced run used the same wrapper shape as the prior all-84 burst but
changed the push delay to `150ms`:

```text
trigger=post-id-0x08-from-40
cadence=burst
delay=150ms
```

The deterministic flow
`tools/input_examples/select_titan_tower_launch_panel.yml` completed with
`status: ok`, and its last checkpoint showed the usual ship/loading scene.
After waiting, the screenshot
`.d1/runlogs/xander-state-window84-paced150-20260618/current-after-context-wait.png`
showed the activity fly-in/loading scene with rendering artifacts.

This run is not a valid semantic test of the 84-row packet set. The
selected-account activity stream reached context `27`, then stalled on the
preserved `0x24` branch before the `post-id-0x08-from-40` trigger. No push plan
was built and no push rows were sent:

```text
remote=127.0.0.1:58366 id=8 name=selected-account-request context=27
pushes_sent="" push_count=0
```

The second paced run lowered only the trigger:

```text
trigger=post-id-0x08-from-27
cadence=burst
delay=150ms
```

The deterministic flow again completed with `status: ok`. The post-wait
screenshot
`.d1/runlogs/xander-state-window84-paced150-from27-20260618/current-after-activity-wait.png`
showed `porpoise`.

At `09:28:50.473`, the selected-account activity stream built the full
84-packet plan for remote `127.0.0.1:58446`. The plan started with the same
length sequence as the earlier all-84 burst:

```text
1739, 19, 209, 21, 19, 1614, 131, 1723, 1722, 19, 319, 22, 57, 34, 19, 218, 21, 82, ...
```

The server sent exactly 17 token-rewritten rows before the client reset. The
sent rows were:

```text
1739, 19, 209, 21, 19, 1614, 131, 1723, 1722, 19, 319, 22, 57, 34, 19, 218, 21
```

The next row would have been packet 18, the captured frame `77275`, ctx `156`,
kind-`0x05`, payload-len-`82` row:

```text
17:12:24.657 frame_order=77275 conn=20 ctx=156 id=0x9 server_to_client payload_len=82 kind=0x05
```

The write failed at server sequence `42`:

```text
time=2026-06-18T09:28:53.163-07:00 level=WARN msg="bap push write failed" remote=127.0.0.1:58446 bap_id=9 app_id=0 seq=42 err="write tcp 127.0.0.1:30001->127.0.0.1:58446: write: broken pipe"
```

The same timestamp shows the client continuing through selected-account
contexts `30..38`, then resetting the connection:

```text
time=2026-06-18T09:28:53.163-07:00 level=WARN msg="bap client read failed" remote=127.0.0.1:58446 err="read tcp 127.0.0.1:30001->127.0.0.1:58446: read: connection reset by peer"
```

The activity session summary lists the first 17 sent rows and the original
plan size:

```text
pushes_sent="#1:bap=0x9(selected-account)/len=1739 ... #17:bap=0x9(selected-account)/len=21"
push_count=84
```

`rg -c "bap push sent"` reports `17` for this run. A selected-account request
search found no `0000c802000000000000` Xander selector in either paced run.

Interpretation: the lowered-trigger paced run avoided the pre-injection stall
and proved the 84-row plan can be built and token-rewritten at the activity
selected-account stream, but a simple 150ms paced burst still does not admit
the full packet set. It failed even earlier than the 20ms `from-40` burst,
which sent 30 of 84 rows before resetting on packet 31. Treat this as another
partial-admission boundary, not as evidence that the Xander state is unrelated
to the all-84 slice. The next useful probe is a split/chunked replay of the
bundle, a suffix/post-prefix isolation test, or a captured-timing path that
reaches the real `post-id-0x08-52+` selector region before injection.

## Addendum: Per-trigger All-84 Split Controls

Live run directories:

- `.d1/runlogs/xander-state-window84-pertrigger-from40-20260618/`
- `.d1/runlogs/xander-state-window84-pertrigger-from27-20260618/`

Both runs reused the same 84 selected-account `0x09` rows from connection 20
at `17:12:23.6..17:13:04.3`, with live selected-account token rewrite and
`--bap-push-cadence per-trigger`. This cadence emits only one queued row after
each matching client selected-account `0x08` request, so it is a split-control
for the previous burst and paced write-admission failures.

The `from-40` run used:

```text
trigger=post-id-0x08-from-40
cadence=per-trigger
```

The deterministic Tower launch flow completed with `status: ok`. The
post-wait screenshot
`.d1/runlogs/xander-state-window84-pertrigger-from40-20260618/current-after-activity-wait.png`
showed the black loading screen/spinner.

At `09:39:53.033`, the selected-account activity stream built the full
84-packet plan for remote `127.0.0.1:58618`. The first push fired after live
selected-account context `42`; the branch then supplied contexts `42..58`.
The terminal row was the short kind-`0x15` selected-account request at context
`58`:

```text
selected_account_request_kind=21 selected_account_declared_len=15
selected_account_body_head=00000000ee01400811c9dc57ffffff
selected_account_trailer=f5200900
```

The server sent exactly 17 token-rewritten rows and then the client
disconnected normally from that activity session. There was no push write
failure, no client read failure, and no Xander selector search hit:

```text
pushes_sent="#1:bap=0x9(selected-account)/len=1739 ... #17:bap=0x9(selected-account)/len=21"
push_index=17 push_count=84
rg -c "bap push sent" .../xander-state-window84-pertrigger-from40-20260618/d1-server.log
17
```

The `from-27` run lowered only the trigger:

```text
trigger=post-id-0x08-from-27
cadence=per-trigger
```

The deterministic flow again completed with `status: ok`. The post-wait
screenshot
`.d1/runlogs/xander-state-window84-pertrigger-from27-20260618/current-after-activity-wait.png`
showed `porpoise`.

At `09:45:24.575`, the selected-account activity stream built the same full
84-packet plan for remote `127.0.0.1:58669`. The first push fired after live
selected-account context `29`; the branch then supplied contexts `29..45`.
The terminal row was again the short kind-`0x15` selected-account request,
this time at context `45`:

```text
selected_account_request_kind=21 selected_account_declared_len=15
selected_account_body_head=00000000ee01400811c9dc57ffffff
selected_account_trailer=f5200900
```

This run also sent exactly the first 17 token-rewritten rows and stopped before
packet 18 could be emitted:

```text
pushes_sent="#1:bap=0x9(selected-account)/len=1739 ... #17:bap=0x9(selected-account)/len=21"
push_index=17 push_count=84
rg -c "bap push sent" .../xander-state-window84-pertrigger-from27-20260618/d1-server.log
17
```

Searching both per-trigger logs found no `bap push write failed`, no
`bap client read failed`, and no selected-account request containing the
unique Xander offer selector `0000c802000000000000`.

Interpretation: one-row-per-request split cadence removes the broken-pipe
boundary seen in the paced and burst all-84 attempts, but it still does not
exercise packet 18. The live replay branch provides only 17 post-trigger
selected-account request opportunities before the terminal short `0x15` path.
The all-84 blocker is now replay-branch opportunity/timing, not just socket
write admission. The next useful test should be early multi-row chunks, suffix
isolation, or replay compatibility work that keeps or restores the captured
selected-account request stream beyond the terminal short `0x15`.

## Addendum: Packet-18 Suffix Isolation

Live run directory:

- `.d1/runlogs/xander-state-window84-suffix15-pertrigger-from27-20260618/`

This run isolated the prior packet-18 boundary without changing server code.
The pushed bundle was extracted with:

```sh
python3 tools/extract_bap_push_hex.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:12:24.65 --end 17:12:34.0 \
  --conn-index 20 --id 0x09 --max-count 20 --join
```

Because frame `77275` carries multiple selected-account rows at the same
timestamp, this starts at old all-84 packet 15 rather than exactly packet 18.
That is still a useful suffix control: old packet 18 is pushed as row 4.

The wrapper used live selected-account token rewrite, trigger
`post-id-0x08-from-27`, and cadence `per-trigger`. The first attempt to run
`select_titan_tower_launch_panel.yml` wedged in the review-screenshot helper
around macOS window-bound capture, while the game itself remained responsive.
From the stable orbit `SET DESTINATION` screen, rerunning
`tools/input_examples/orbit_launch_tower.yml --full-screen` completed with
`status: ok` and avoided the window-bound screenshot path.

The plan built at `09:57:46.429` for remote `127.0.0.1:58826` with
`push_count=20`:

```text
#1 len=19  old all-84 #15
#2 len=218 old all-84 #16
#3 len=21  old all-84 #17
#4 len=82  old all-84 #18, frame 77275 ctx 156 kind 0x05
#5 len=1793
#14 len=1555
#16 len=1555
#17 len=1555
#20 len=61
```

The server sent the complete suffix:

```text
pushes_sent="#1:bap=0x9(selected-account)/len=19 ... #20:bap=0x9(selected-account)/len=61"
push_index=20 push_count=20
rg -c "bap push sent" .d1/runlogs/xander-state-window84-suffix15-pertrigger-from27-20260618/d1-server.log
20
```

There was no `bap push write failed` line and no selected-account request
containing the unique Xander selector `0000c802000000000000`. The activity
connection reset after all 20 rows were sent:

```text
time=2026-06-18T09:58:30.751-07:00 level=WARN msg="bap client read failed" remote=127.0.0.1:58826 err="read tcp 127.0.0.1:30001->127.0.0.1:58826: read: connection reset by peer"
```

Screenshots:

- `.d1/runlogs/xander-state-window84-suffix15-pertrigger-from27-20260618/current-after-suffix-run.png`
  shows the ship/loading scene with rendering artifacts before reset.
- `.d1/runlogs/xander-state-window84-suffix15-pertrigger-from27-20260618/current-after-reset.png`
  shows `porpoise`.

Interpretation: the old packet-18 row is not individually toxic. The prior
paced all-84 failure at packet 18 was a bundle/branch/timing boundary, not a
specific rejection of frame `77275` ctx `156`. Since this suffix also included
the next large kind-`0x0b` row and both large kind-`0x18` rows before
resetting only after the full 20 rows were sent, the next useful isolation
tests should move to later suffix windows or attack the replay branch
divergence directly.

## Addendum: Ordinal Summary And Next Suffix Target

Extended `tools/extract_bap_push_hex.py --summary` so each matched frame is
printed with an ordinal (`#001`, `#002`, ...). This avoids hand-counting when
planning suffix probes from the 84-row Xander selected-account slice.

Re-ran the full window summary:

```sh
python3 tools/extract_bap_push_hex.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:12:23.6 --end 17:13:04.3 \
  --conn-index 20 --id 0x09 --summary
```

Key ordinal boundaries:

- `#001..#017`: the prefix that per-trigger all-84 sent before terminal
  short-`0x15` branch shutdown.
- `#015..#034`: the valid suffix-15 run admitted this range completely,
  including old packet `#018` (`frame 77275`, ctx `156`, kind `0x05`, payload
  len `82`) and the large `0x0b`/`0x17`/`0x18` setup rows through `#031`.
- `#035..#057`: next useful suffix isolation window; not covered by the valid
  suffix-15 run and avoids the giant setup/materializer rows.
- `#058..#084`: late focused kind-`0x05` window that includes the strict
  17-row Xander pre-selector lookback at `#068..#084`.

Prepared the next suffix target:

```sh
python3 tools/extract_bap_push_hex.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:12:27.0 --end 17:12:45.7 \
  --conn-index 20 --id 0x09 --summary
```

This window returns 23 selected-account `0x09` rows, all kind `0x05`, with
`1537` total payload bytes. It starts at captured all-84 row `#035`
(`17:12:27.060`, frame `77440`, ctx `173`) and ends at row `#057`
(`17:12:45.649`, frame `78540`, ctx `195`). The corresponding live probe
should use the same window with `--join`, selected-account token rewriting,
`--bap-push-trigger post-id-0x08-from-27`, and
`--bap-push-cadence per-trigger`. The earlier suffix-35 attempt is invalid
because it never built or sent a push plan, so it does not count against this
target.

## Addendum: Chunked Push Cadence For Split All-84 Replay

Added a server push cadence `chunk:<n>`. It sends up to `n` remaining generic
push-plan rows each time the configured trigger fires. Existing cadences stay
unchanged:

- `burst`: send the remaining plan at the first trigger.
- `per-trigger`: send one remaining row per trigger.
- `repeat-burst`: resend the full plan on each trigger cycle.

This is intended for the next Xander all-84 selected-account replay. Prior
controls showed that one large burst can reset the client and one row per
trigger can be too slow to recreate the captured pre-selector timing. Chunking
lets the live run send bounded groups across selected-account `0x08` polls,
with optional `-bap-push-delay` inside each group.

The next concrete command shape is:

```sh
XANDER_ALL84=$(
  python3 tools/extract_bap_push_hex.py \
    captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
    --start 17:12:23.6 --end 17:13:04.3 \
    --conn-index 20 --id 0x09 --join --bare
)

--bap-push-hex "$XANDER_ALL84" \
--bap-push-rewrite-selected-account-token \
--bap-push-trigger post-id-0x08-from-27 \
--bap-push-cadence chunk:5 \
--bap-push-delay 50ms
```

Verification:

```sh
go test ./internal/bap
```

`TestPushCadenceChunk` covers a five-push plan with `chunk:2`, verifying that
the server sends `2`, then `2`, then `1` pushes across three keepalive triggers
and marks the push plan complete.

## Addendum: Chunked All-84 Live Follow-Up

Two setup mistakes invalidated the first chunked all-84 attempts. Run
`.d1/runlogs/xander-state-window84-chunk5-20260618/` used
`select_titan_tower_launch_panel.yml`, which stops at the Tower launch panel and
never presses Launch, so no activity selected-account connection opened and no
push trigger could fire. Run
`.d1/runlogs/xander-state-window84-chunk5-fulllaunch-20260618/` used a
one-command temporary assignment:
`XANDER_ALL84=$(...) python3 ... --bap-push-hex "$XANDER_ALL84"`. The shell
expanded `"$XANDER_ALL84"` before the temporary assignment was in scope, so the
wrapper launched `d1-server` with `-bap-push-mode off`.

The corrected two-step run is
`.d1/runlogs/xander-state-window84-chunk5-twostep-20260618/`. It first ran
`tools/input_examples/select_titan_tower_launch_panel.yml`, then
`tools/input_examples/press_tower_launch.yml`; both flow summaries completed
with `status: ok`. The second flow's screenshots show normal ship flight at
5 seconds and continued flight with visible rendering corruption at 25 seconds.

Server-side evidence:

- The activity selected-account BAP connection opened on
  `127.0.0.1:59842`, and the push plan built at
  `post-id-0x08-from-27`.
- The plan contained all 84 selected-account `0x09` rows from the
  `17:12:23.6..17:13:04.3` connection-20 slice.
- The server logged 22 token-rewritten push frames, sequence `25..46`, before
  the next write failed at sequence `47` with `broken pipe`.
- The activity session summary reports the 22 pushed rows but leaves
  `push_index=20 push_count=84` because the failing five-row chunk was not
  committed as complete.
- A targeted search still found no client request containing the unique Xander
  offer selector `0000c802000000000000`.

Interpretation: `chunk:5` does cross the earlier 17-row per-trigger boundary
and also gets beyond the prior simple paced failure around old packet `#18`.
It is still not a full semantic replay of the all-84 Tower state slice. The
next useful probe should isolate the boundary immediately after the committed
first 20 rows, or run smaller chunks around rows `#21..#24` before returning to
the prepared suffix `#35..#57` window.

## Addendum: Exact Chunked Boundary Rows

Added 1-based match-index slicing to `tools/extract_bap_push_hex.py` so the
ordered all-84 selected-account window can be cut deterministically without
shell filtering. The extractor now accepts `--match-index-start` and
`--match-index-end` after the normal filters; `--summary` preserves the
original match ordinals.

The precise boundary command is:

```sh
python3 tools/extract_bap_push_hex.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:12:23.6 --end 17:13:04.3 \
  --conn-index 20 --id 0x09 \
  --match-index-start 21 --match-index-end 25 --summary
```

It identifies the five-row chunk after the first 20 committed rows:

- `#021`: `17:12:25.050`, frame `77304`, ctx `159`, kind `0x0b`, payload
  len `39`, body len `22`, tail `00040000000000000000`.
- `#022`: same frame, ctx `160`, kind `0x01`, payload len `319`, body len
  `302`, tail `80808080808080808080`.
- `#023`: same frame, ctx `161`, kind `0x02`, payload len `22`, body len
  `5`, tail `a164000000`.
- `#024`: same frame, ctx `162`, kind `0x05`, payload len `76`, body len
  `59`, tail `0000000a5060000cbe00`.
- `#025`: `17:12:25.364`, frame `77324`, ctx `163`, kind `0x1d`, payload len
  `21`, body len `4`, tail `80000010`.

Cross-checking the live run log shows sequence `45` wrote row `#021` and
sequence `46` wrote row `#022`; sequence `47` failed with `broken pipe` before
the server could log the next push. Therefore the immediate write/admission
boundary is row `#023`, not the old paced-run packet `#018`. The next live
probe should isolate row `#023` alone or rows `#023..#025` with a later/lower
stress cadence before retrying larger chunks.

Verification:

```sh
python3 -m py_compile tools/extract_bap_push_hex.py
python3 tools/extract_bap_push_hex.py ... --match-index-start 23 --match-index-end 23 --summary
```

## Addendum: Row 23 Solo Live Probe

Ran the immediate boundary-row probe in
`.d1/runlogs/xander-state-window84-row23-solo-20260618/`. The wrapper used the
same Tower/RPCS3 shape as the valid chunked run, but the injected push list was
only all-84 match row `#023`:

```sh
python3 tools/extract_bap_push_hex.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:12:23.6 --end 17:13:04.3 \
  --conn-index 20 --id 0x09 \
  --match-index-start 23 --match-index-end 23 --join --bare
```

The selected row is kind `0x02`, body len `5`, tail `a164000000`.

Operational notes:

- The first `select_titan_tower_launch_panel.yml` attempt reached orbit but
  blocked in the flow helper's window-bound review screenshot path. Use
  `--full-screen` for these RPCS3 flows when running headless/no-GUI.
- The follow-up `orbit_launch_tower.yml --full-screen` completed, but ended on
  the Solar System director because the visible cursor was on Earth rather
  than the Tower node. Manual pad movement opened the Tower panel and then
  moved the cursor into the highlighted `LAUNCH` button before pressing Cross.

Server evidence:

- Activity selected-account BAP connection opened on `127.0.0.1:60263`.
- At `11:25:09.424`, after live selected-account request context `29`, the
  server built `push_count=1` and sent one token-rewritten `0x09`
  selected-account push:
  `payload_head=010000f1376a2dc72800000002000000`,
  `payload_tail=2dc7280000000200000005a164000000`.
- There was no broken pipe while sending the solo row. The activity connection
  stayed alive through more selected-account polls and then reset by peer at
  `11:25:30.075`.
- The activity session summary records
  `pushes_sent="#1:bap=0x9(selected-account)/len=22" push_index=1
  push_count=1`.
- The final screenshot
  `.d1/runlogs/xander-state-window84-row23-solo-20260618/current-post-push.png`
  shows a `porpoise` "connection to Destiny character servers has been lost"
  error.

Interpretation: row `#023` is not the transport/write crash by itself. It can
be sent cleanly as a solo post-`0x08` push, but it is not sufficient to produce
a stable Tower/Xander state and the client eventually porpoises. The next
boundary probe should send rows `#023..#025` together, then compare whether
row `#024`/`#025` changes the post-push selected-account poll pattern or moves
the failure earlier.

## Addendum: Rows 23 Through 25 Live Probe

Ran the follow-up immediate boundary mini-bundle in
`.d1/runlogs/xander-state-window84-row23-25-20260618/`. The selected rows were
cut deterministically from the same all-84 pre-Xander connection-20 slice:

```sh
python3 tools/extract_bap_push_hex.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:12:23.6 --end 17:13:04.3 \
  --conn-index 20 --id 0x09 \
  --match-index-start 23 --match-index-end 25 --summary
```

Extractor summary:

- `#023`: `17:12:25.050`, frame `77304`, ctx `161`, kind `0x02`,
  payload len `22`, body len `5`, tail `a164000000`.
- `#024`: same frame, ctx `162`, kind `0x05`, payload len `76`, body len
  `59`, tail `0000000a5060000cbe00`.
- `#025`: `17:12:25.364`, frame `77324`, ctx `163`, kind `0x1d`, payload
  len `21`, body len `4`, tail `80000010`.

The live wrapper used `--bap-push-trigger post-id-0x08-from-27`,
`--bap-push-cadence burst`, and selected-account token rewrite. The initial
Tower automation reached the launch panel but left the cursor off the
`LAUNCH` button, so the final launch action was done by nudging the left stick
onto the button and pressing Cross.

Server evidence:

- Activity selected-account BAP connection opened on `127.0.0.1:60648`.
- At `11:51:27.897`, after live selected-account request context `29`, the
  server built `push_count=3`:
  `#1:bap=0x9(selected-account)/len=22`,
  `#2:bap=0x9(selected-account)/len=76`,
  `#3:bap=0x9(selected-account)/len=21`.
- At `11:51:27.900`, the server sent all three token-rewritten pushes,
  sequences `25..27`, with payload tails
  `2dc7280000000200000005a164000000`,
  `15d7f20420000000000a5060000cbe00`, and
  `6a2dc7280000001d0000000480000010`.
- There was no write-side broken pipe. The activity session summary records
  `pushes_sent="#1:bap=0x9(selected-account)/len=22
  #2:bap=0x9(selected-account)/len=76
  #3:bap=0x9(selected-account)/len=21" push_index=3 push_count=3`.
- After the pushes, the selected-account branch continued with ordinary
  kind-`0x0f` polls through contexts `32..41`, then sent the short terminal
  kind-`0x15` request at context `42` with body `000000` and trailer
  `00ee0000`.
- A targeted log search found no client request containing the unique Xander
  offer selector `0000c802000000000000`.
- The final screenshots
  `.d1/runlogs/xander-state-window84-row23-25-20260618/current-post-push-wait.png`
  and
  `.d1/runlogs/xander-state-window84-row23-25-20260618/current-final-before-stop.png`
  show the `porpoise` "connection to Destiny character servers has been lost"
  error.

Interpretation: rows `#023..#025` are admitted together and are not the
remaining write/admission boundary. They still do not make the client choose
the captured Xander `c802` offer branch or produce a stable Tower/Xander
visible state at this early replay timing. The next useful probes should move
to later suffix windows from the all-84 slice, or solve the replay timing path
so the live selected-account stream reaches the captured
`post-id-0x08-52+` selector region.

## Addendum: Suffix Rows 35 Through 57 Live Probe

Ran the prepared mid-window suffix isolation probe in
`.d1/runlogs/xander-state-window84-suffix35-57-pertrigger-20260618/`. The rows
were cut deterministically from the all-84 connection-20 selected-account
window:

```sh
python3 tools/extract_bap_push_hex.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:12:23.6 --end 17:13:04.3 \
  --conn-index 20 --id 0x09 \
  --match-index-start 35 --match-index-end 57 --summary
```

The selected window contains 23 server-to-client `0x09` rows, all
selected-account response kind `0x05`, with `1537` total payload bytes. It
starts at all-84 row `#035` (`17:12:27.060`, frame `77440`, ctx `173`, payload
len `70`, tail `00000029418000330900`) and ends at row `#057`
(`17:12:45.649`, frame `78540`, ctx `195`, payload len `62`, tail
`00000052830000678600`).

The live wrapper used `--bap-push-trigger post-id-0x08-from-27`,
`--bap-push-cadence per-trigger`, and selected-account token rewrite. The
initial character-select automation stalled in the screenshot step, so the
Titan was selected with `tools/rpcs3ctl.py cursor click` plus Cross; the
orbit-to-Tower launch then used `tools/input_examples/orbit_launch_tower.yml
--full-screen`.

Server evidence:

- Activity selected-account BAP connection opened on `127.0.0.1:60967`.
- At `12:07:20.275`, after live selected-account request context `29`, the
  server built `push_count=23`.
- The server sent all 23 token-rewritten selected-account `0x09` pushes,
  sequences `25..47`. The first payload tail was
  `575fc810800000000029418000330900`; the last was
  `aebf9021000000000052830000678600`.
- The selected-account session summary records all rows in `pushes_sent` with
  `push_index=23 push_count=23`.
- A targeted log search found no client request containing the unique Xander
  offer selector `0000c802000000000000`.
- The final screenshot
  `.d1/runlogs/xander-state-window84-suffix35-57-pertrigger-20260618/current-final-before-stop.png`
  shows the `porpoise` "connection to Destiny character servers has been lost"
  error.

Interpretation: rows `#035..#057` are admissible as a complete mid-window
suffix, but they still do not make the client choose the captured Xander
`c802` offer branch or produce a stable Tower/Xander visible state at early
replay timing. The remaining untested suffix from the all-84 slice is
`#058..#084`, which includes the strict 17-row Xander pre-selector lookback;
otherwise the next path is captured-timing replay compatibility rather than
more repeats of already admitted windows.

## Addendum: Suffix Rows 58 Through 84 Live Probe

Ran the final late-window suffix isolation probe in
`.d1/runlogs/xander-state-window84-suffix58-84-pertrigger-20260618/`. The rows
were cut deterministically from the same all-84 connection-20 selected-account
window:

```sh
python3 tools/extract_bap_push_hex.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:12:23.6 --end 17:13:04.3 \
  --conn-index 20 --id 0x09 \
  --match-index-start 58 --match-index-end 84 --summary
```

Extractor summary:

- `matches=27`, `total_payload_bytes=1830`.
- All rows are server-to-client BAP `0x09` selected-account rows with
  selected-account response kind `0x05`.
- The selected window starts at all-84 row `#058` (`17:12:46.151`, frame
  `78572`, ctx `196`, payload len `57`, tail
  `000000014a0c00019e40`) and ends at row `#084` (`17:13:04.261`, frame
  `79684`, ctx `222`, payload len `79`, tail
  `000000029418000347e0`).
- The strict captured Xander pre-selector lookback is contained inside this
  suffix as rows `#068..#084` from `17:12:56.9..17:13:04.3`.

The live wrapper used `--bap-push-trigger post-id-0x08-from-27`,
`--bap-push-cadence per-trigger`, and selected-account token rewrite. Character
selection again needed manual intervention after the screenshot-guided flow
stalled, but the orbit-to-Tower launch used
`tools/input_examples/orbit_launch_tower.yml --full-screen`.

Server evidence:

- Activity selected-account BAP connection opened on `127.0.0.1:61342`.
- At `12:29:55.944`, after live selected-account request context `29`, the
  server built `push_count=27` with payload lens
  `57,61,60,57,61,62,61,61,62,70,97,57,76,79,57,62,57,76,79,91,57,57,71,76,83,64,79`.
- The server sent all 27 token-rewritten selected-account `0x09` pushes,
  sequences `25..51`. The first payload tail was
  `02bafe408400000000014a0c00019e40`; the last was
  `0575fc810800000000029418000347e0`.
- The selected-account session summary records all rows in `pushes_sent` with
  `push_index=27 push_count=27`.
- During the push stream the client sent a selected-account kind `0x2f` request
  at context `44`; after the pushes it continued through ordinary polls, then
  sent the terminal short kind `0x15` request at context `72` with body
  `000000` and trailer `00ee0000`.
- A targeted log search found no client request containing the unique Xander
  offer selector `0000c802000000000000`.
- The final screenshot
  `.d1/runlogs/xander-state-window84-suffix58-84-pertrigger-20260618/current-final-before-stop.png`
  shows the `porpoise` "connection to Destiny character servers has been lost"
  error.

Interpretation: rows `#058..#084` are admissible as a complete late suffix,
including the strict 17-row pre-Xander lookback and the final frame-`79684`
candidate row. They still do not make the client choose the captured Xander
`c802` offer branch or produce a stable Tower/Xander visible state at early
replay timing. Simple suffix isolation has now covered the practical row bands
around the all-84 slice (`#015..#034`, `#023`, `#023..#025`, `#035..#057`,
and `#058..#084`); the next Xander path should be captured-timing replay
compatibility or a true Tower world-state decode.

## Addendum: Compact Offer-Branch Classifier

Extended `tools/analyze_selected_account_offers.py` with `--table` and
`--only-response-class` so the selector, immediate predecessor, and following
materializer fingerprints can be compared without the full verbose branch dump.

Repro command:

```sh
python3 tools/analyze_selected_account_offers.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --lookback-seconds 8 --lookahead-seconds 1.5 \
  --focus-suffix 0000c802000000000000 \
  --only-response-class offer-tail --table
```

Primary capture result:

- Whole capture has 359 selected-account `0x15` branches; 9 are paired with
  offer-tail `0x0b` materializers.
- Xander is the only offer-tail branch with request len `23`, trailer
  `00010450`, and suffix `000000c80200000000000000`.
- Xander's immediate predecessor is frame `79684`, ctx `222`, kind `0x05`,
  len `62`, sha `bedcd8fe`, `word@0x08 = 0x86c0a00b`,
  `word@0x0c = 0xc000000f`, tail `000000029418000347e0`.
- Xander's following materializer is frame `79696`, ctx `223`, len `1701`,
  sha `8519d66a`, with header words `0x800000c5`, `0x80000001`,
  `0x05401d16`, `0x40aff800` and offer tail
  `030000000040000811c9dc50`.
- Other offer-tail branches use the repeated `a802` selector families and
  materializer target headers `0xaa00408e/0x4ee2bfff` or
  `0xac00811c/0x9dc57fff`; they do not share the Xander `c802` selector or
  the Xander `05401d16/40aff800` materializer family.

Interpretation: this makes the Xander branch a deterministic three-layer
classifier: pre-selector state row `79684`, client-chosen `c802` selector
`79687`, and offer materializer `79696`. It still does not identify the
original Tower overhead marker bit or prove server-side visible control.
The next useful path is captured-timing replay compatibility or decoding the
Tower world-state row class well enough to mutate the `86c0a00b` state
instead of replaying static suffix windows.

## Addendum: State Row To Next Client Branch

Extended `tools/analyze_selected_account_state_rows.py` with
`--show-next-client` and `--next-client-window` so candidate server state rows
can be tied to the following same-connection selected-account client request.

Broad `86c0a00b` scan:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --contains 86c0a00b --show-next-client --next-client-window 1.0 \
  --tail-len 14
```

Relevant results:

- `17:12:27.060`, frame `77440`, len `59`, `w08=0x86c0a00b`, is followed
  840.1 ms later by client kind `0x0f`, not an offer selector.
- `17:13:02.061`, frame `79542`, len `62`, sha `5bca814b`,
  `w08=0x86c0a00b`, tail `fc81080000000002941800034670`, is followed
  24.5 ms later by client kind `0x0f`, not an offer selector.
- `17:13:04.261`, frame `79684`, len `62`, sha `bedcd8fe`,
  `w08=0x86c0a00b`, tail `fc810800000000029418000347e0`, is followed
  25.2 ms later by the unique Xander offer selector: client kind `0x15`,
  body len `23`, trailer `00010450`, suffix
  `000000c80200000000000000`.

Strict pre-Xander lookback:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:12:56.9 --end 17:13:04.3 --kind 0x05 \
  --show-next-client --next-client-window 0.5 --tail-len 14
```

That window contains 17 kind-`0x05` rows. Only three have a same-connection
client request within 500 ms:

- frame `79413` -> `0x0f` poll after 30.8 ms;
- frame `79542` -> `0x0f` poll after 24.5 ms;
- frame `79684` -> `0x15/c802` Xander offer selector after 25.2 ms.

Interpretation: `86c0a00b` by itself is not the Xander affordance bit. The
final `bedcd8fe` row is still the best immediate pre-selector candidate, but
the earlier same-subtype row proves that the row class alone is insufficient.
The discriminating fields among the two adjacent 62-byte rows are the rolling
counter/time words and small deltas around offsets `0x10`, `0x14`, `0x28`,
`0x2c`, and the final tail. A future mutation test should target those fields
or replay captured timing/state coherently, not simply replay any
`86c0a00b` row.

## Addendum: Next-Selector Filter And Post-Accept Boundary

Extended `tools/analyze_selected_account_state_rows.py` with
`--next-client-kind` so `--show-next-client` can skip intervening keepalive or
incident requests and report the next branch selector of a specific kind.

Focused command:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind 0x05 --contains 86c0a00b \
  --show-next-client --next-client-kind 0x15 --next-client-window 3 \
  --show-words --max-word-offset 0x50
```

Result:

- The unrelated `16:43:21.029` `86c0a00b` row is followed 6.4 ms later by a
  non-Xander `0x15` body len `12`, suffix `000000baa80102393b8affff`.
- The earlier Xander-adjacent `17:13:02.061` row, frame `79542`, len `62`,
  sha `5bca814b`, is followed 2225.2 ms later by the unique Xander
  `0x15/c802` selector.
- The immediate Xander-adjacent `17:13:04.261` row, frame `79684`, len `62`,
  sha `bedcd8fe`, is followed 25.2 ms later by the same unique Xander
  `0x15/c802` selector.

Strict three-row pre-selector comparison:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind 0x05 --start 17:12:55 --end 17:13:05 --body-len 62 \
  --show-next-client --next-client-kind 0x15 --next-client-window 3 \
  --show-words --max-word-offset 0x50 --diff-by-offset
```

The rows are:

- `79358`: `w08=0x86c0a008`, `w0c=0x4000000f`,
  tail `029418000344d0`, no following `0x15` within 3 seconds.
- `79542`: `w08=0x86c0a00b`, `w0c=0xc000000f`,
  tail `02941800034670`, followed by `0x15/c802`.
- `79684`: `w08=0x86c0a00b`, `w0c=0xc000000f`,
  tail `029418000347e0`, followed immediately by `0x15/c802`.

The two `86c0a00b` rows differ from each other at the rolling/time-like words
`+0x04`, `+0x10`, `+0x14`, `+0x28`, `+0x2c`, and the final halfword. The
common spine `1986286c 0e009800 000158d1 ... fc810800 00000002
94180003` is shared by the branch-form rows.

Post-accept boundary command:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind 0x05 --start 17:14:15 --end 17:14:23 --body-len 62 \
  --show-next-client --next-client-kind 0x15 --next-client-window 5 \
  --show-words --max-word-offset 0x50
```

Result:

- The only 62-byte post-accept row in that window is frame `84406`, ctx `19`,
  sha `4245c4d6`.
- It keeps the branch-form body spine but has `w08=0x86c0a007`, tail
  `029418000375b0`.
- The next same-connection `0x15` within 5 seconds is the ordinary 13-byte
  same-target selector `000010a803a2c815ff000000`, not `c802`.
- A focused `--contains 86c0a00b` scan over the same post-accept window finds
  zero rows.

Interpretation: within the primary capture, the best row-level Xander offer
boundary is now `79542 -> 79684 -> c802` before accept versus `84406 ->
ordinary a803a2c8` after accept. This strengthens the selected-account/world
state model and narrows the candidate fields, but it still is not a visible
server-control proof. The remaining work is captured-timing replay
compatibility or field-level state decoding/mutation of this row class.

## Addendum: Exact Pre/Post Boundary Diff Helper

Added a repeated `--frame-order` filter to
`tools/analyze_selected_account_state_rows.py` so non-contiguous selected-
account state rows can be compared in one run. This avoids stitching the
pre-Xander and post-accept windows by hand.

Verification:

```sh
python3 -m py_compile tools/analyze_selected_account_state_rows.py
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind 0x05 \
  --frame-order 79542 --frame-order 79684 --frame-order 84406 \
  --show-next-client --next-client-kind 0x15 --next-client-window 5 \
  --show-words --max-word-offset 0x50 --diff-by-offset
```

Result:

- Frame `79542` (`17:13:02.061`) and frame `79684` (`17:13:04.261`) are the
  two pre-offer 62-byte rows with `w08=0x86c0a00b`. Both are followed by the
  unique Xander `0x15/c802` selector when the next same-connection kind `0x15`
  is filtered; frame `79684` is the immediate 25.2 ms predecessor.
- Frame `84406` (`17:14:17.560`) is the post-accept 62-byte counterpart with
  the same body spine but `w08=0x86c0a007`; the next kind `0x15` is the
  ordinary 13-byte same-target selector, not `c802`.
- Exact differing fields across `79542 | 79684 | 84406`:
  `+0x08 = 86c0a00b | 86c0a00b | 86c0a007`,
  `+0x24 = 20000082 | 20000082 | 2000008a`,
  `+0x28 = 82100000 | c2100000 | 02100000`,
  `+0x2c = 20ca0575 | 20da0575 | 22aa0575`, and final halfword
  `4670 | 47e0 | 75b0`, with rolling/time-like changes at `+0x04`,
  `+0x10`, and `+0x14`.

Interpretation: this is the cleanest mutation target set for the Xander
selected-account/world-state row class. It still does not identify the Tower
overhead marker as a single bit or prove server-side visible toggling, but it
turns the next proof into a field-level row mutation instead of another static
suffix replay.

## Addendum: Byte-Level Boundary Diff

Extended `tools/analyze_selected_account_state_rows.py` with `--diff-by-byte`
and `--max-byte-offset` so the Xander before/after row comparison reports the
actual changing bytes and bit masks, not only 32-bit word groups.

Verification:

```sh
python3 -m py_compile tools/analyze_selected_account_state_rows.py
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind 0x05 \
  --frame-order 79542 --frame-order 79684 --frame-order 84406 \
  --show-next-client --next-client-kind 0x15 --next-client-window 5 \
  --show-words --max-word-offset 0x40 \
  --diff-by-offset --diff-by-byte --max-byte-offset 0x40
```

Focused result for the candidate state byte:

```text
+0x0b mask=0x0c 0x0b | 0x0b | 0x07
```

The two pre-offer rows keep `body[0x0b] = 0x0b` and both lead to the unique
Xander `0x15/c802` selector; the post-accept counterpart has
`body[0x0b] = 0x07` and leads to the ordinary 13-byte `a803a2c8` selector.
The other non-rolling candidate bytes are:

```text
+0x27 mask=0x08 0x82 | 0x82 | 0x8a
+0x28 mask=0xc0 0x82 | 0xc2 | 0x02
+0x2c mask=0x02 0x20 | 0x20 | 0x22
+0x2d mask=0x70 0xca | 0xda | 0xaa
```

Offsets `+0x04`, `+0x05`, `+0x12`, `+0x17`, and the final two bytes still look
rolling/time-like in this comparison. The practical next mutation should start
with the branch-state byte at `+0x0b` and the stable status/flag region around
`+0x24..0x2d`, while preserving the row spine and live selected-account token.
This is a stronger field-level candidate, not a completed visible Xander
toggle proof.

## Addendum: Focused Xander Delta Comparator

Added `tools/analyze_xander_offer_state_delta.py` so the Xander first-layer
state target is reproducible from one command instead of combining the generic
offer and state-row analyzers by hand.

Verification:

```sh
python3 -m py_compile tools/analyze_xander_offer_state_delta.py
python3 tools/analyze_xander_offer_state_delta.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl
```

Result:

- Exactly one focus selector was found:
  `17:13:04.286`, selected-account `0x08` kind `0x15`, body len `23`,
  trailer `00010450`, suffix `000000c80200000000000000`.
- Its immediate predecessor is frame `79684`, selected-account `0x09`
  kind `0x05`, body len `62`, sha `bedcd8fe`, `w08=0x86c0a00b`,
  `w0c=0xc000000f`, tail `029418000347e0`.
- The closest same-class control row is frame `79542`, also kind `0x05`,
  body len `62`, sha `5bca814b`, `w08=0x86c0a00b`,
  `w0c=0xc000000f`, tail `02941800034670`.
- The following materializer is frame `79696`, selected-account `0x09`
  kind `0x0b`, body len `1701`, sha `8519d66a`, tail
  `030000000040000811c9dc50`.
- The same-class word deltas are limited to `+0x04`, `+0x10`, `+0x14`,
  `+0x28`, `+0x2c`, and the final halfword. Byte deltas are `+0x04`,
  `+0x05`, `+0x12`, `+0x17`, `+0x28`, `+0x2d`, `+0x3c`, and `+0x3d`.

Interpretation: this helper does not change the current verdict. It makes the
next NPC-state mutation target concrete and reproducible, but the deliverable
remains open until a live server-side toggle produces the visible Tower/vendor
UI effect.

## Addendum: Selected-Account Field Mutator

Added `tools/mutate_selected_account_push.py` so Xander/NPC field-level probes
can be generated from captured selected-account frames without hand-editing
long payload hex. The script mutates body-relative bytes, halfwords, or words
and emits a `0x<ID>:<payload>` entry accepted by `d1-server -bap-push-hex`.

Verification:

```sh
python3 -m py_compile tools/mutate_selected_account_push.py
python3 tools/mutate_selected_account_push.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --frame-order 84406 \
  --copy-from-frame-order 79684 \
  --selected-account-kind 0x05 \
  --copy-word 0x08 --copy-word 0x24 --copy-word 0x28 --copy-word 0x2c
```

The concrete Xander candidate uses the post-accept same-spine control row
frame `84406` as the base and copies only status/branch-looking words from the
immediate pre-offer row frame `79684`:

```text
base:    17:14:17.560 frame_order=84406 ctx=19 kind=0x05 body_len=62
source:  17:13:04.261 frame_order=79684 ctx=222 kind=0x05 body_len=62
copied +0x08/4: 0x86c0a007 -> 0x86c0a00b
copied +0x24/4: 0x2000008a -> 0x20000082
copied +0x28/4: 0x02100000 -> 0xc2100000
copied +0x2c/4: 0x22aa0575 -> 0x20da0575
```

This changes exactly five body bytes:

```text
+0x0b: 0x07 -> 0x0b
+0x27: 0x8a -> 0x82
+0x28: 0x02 -> 0xc2
+0x2c: 0x22 -> 0x20
+0x2d: 0xaa -> 0xda
```

The resulting push entry is:

```text
0x9:010000f1376a2e088e000000050000003e0000001bad31986286c0a00bc000000f0d082270000000df1986286c0e009800000158d120000082c210000020da0575fc810800000000029418000375b0
```

Interpretation: this is the narrowest current Xander server-side toggle
candidate. It preserves the post-accept row's envelope, counter-like early
fields, and rolling tail while restoring the pre-offer branch/status fields.
It has not yet been live-tested; the NPC deliverables remain open until a
token-rewritten push of this row produces the visible Xander quest affordance
or makes the client emit the unique `0x15/c802` selector.

## Addendum: Invalid Mutated-Row Live Setup

Attempted a no-RSP live probe in
`.d1/runlogs/xander-state-mutated-postaccept-fields-20260618/` with the
mutated post-accept row candidate from the previous addendum.

Setup details:

- `.d1/bin/d1-server-current` was not modified. It is still the clean
  main-built binary, but it does not support
  `-bap-push-rewrite-selected-account-token`.
- Built a separate research binary for this probe:
  `.d1/bin/d1-server-research-xander`.
- `go test ./internal/bap` passed before the run.
- The first wrapper attempt used the wrong DNS/port settings and failed before
  useful traffic. The second wrapper attempt accidentally used the unmutated
  post-accept row and was stopped before RPCS3 was launched. The corrected
  wrapper then used the mutated payload:

  ```text
  0x9:010000f1376a2e088e000000050000003e0000001bad31986286c0a00bc000000f0d082270000000df1986286c0e009800000158d120000082c210000020da0575fc810800000000029418000375b0
  ```

The corrected run started Destiny, reached character select/orbit, and ran:

```sh
uv run tools/rpcs3ctl.py flow \
  tools/input_examples/select_titan_tower_launch_panel.yml \
  --output-dir .d1/runlogs/xander-state-mutated-postaccept-fields-20260618/flow-select-titan-tower
uv run tools/rpcs3ctl.py flow \
  tools/input_examples/orbit_launch_tower.yml \
  --output-dir .d1/runlogs/xander-state-mutated-postaccept-fields-20260618/flow-orbit-launch-tower
```

The second flow reported `status: ok`, but it did not actually leave orbit.
The 45-second post-launch checkpoint
`.d1/runlogs/xander-state-mutated-postaccept-fields-20260618/flow-orbit-launch-tower/035-screenshot.png`
still shows the orbit screen with `SET DESTINATION`.

Server evidence:

- Only the main BAP connection opened.
- No activity selected-account connection opened.
- The BAP session summary ended with `pushes_sent=""`, `push_index=0`, and
  `push_count=0`.
- No `0000c802000000000000` Xander selector was observed.

Interpretation: this is an invalid setup run, not a negative result for the
mutated Xander row. The client and server stayed stable enough to return to
orbit and keep main BAP keepalives flowing, but the Tower launch automation did
not enter the activity selected-account stream, so the configured push trigger
never fired.

## Addendum: Validated Mutated-Row Activity Push Rerun

Reran the mutated post-accept field candidate in
`.d1/runlogs/xander-state-mutated-postaccept-fields-rerun-20260618/` with the
separate research server binary `.d1/bin/d1-server-research-xander`, keeping
the clean main-built `.d1/bin/d1-server-current` untouched.

Wrapper shape:

```sh
python3 tools/ps3_custom_server_capture.py \
  --listen-ip 127.0.0.1 \
  --stun-listen-ip 127.0.0.2 \
  --out-dir .d1/runlogs/xander-state-mutated-postaccept-fields-rerun-20260618 \
  --no-timestamped-out-dir \
  --dns-port 1053 \
  --no-tcpdump \
  --server-bin .d1/bin/d1-server-research-xander \
  --no-rebuild-server \
  --http-port 8080 \
  --https-port 8443 \
  --lobby-port 3074 \
  --bap-port 7501 \
  --activity-port 30001 \
  --replay-capture tower-solo-gold \
  --peer-udp-endpoint none \
  --activity-state-udp-endpoint none \
  --compat-profile tower-20260605-flags \
  --bap-push-hex '0x9:010000f1376a2e088e000000050000003e0000001bad31986286c0a00bc000000f0d082270000000df1986286c0e009800000158d120000082c210000020da0575fc810800000000029418000375b0' \
  --bap-push-trigger post-id-0x08-from-27 \
  --bap-push-cadence burst \
  --bap-push-rewrite-selected-account-token \
  --activity-selected-account-terminal minimal-poll-post15-state
```

Input automation result:

- `tools/input_examples/select_titan_orbit.yml` failed at its character-select
  `wait_image` checkpoint because the flow helper could not capture the RPCS3
  window bounds during a black loading screen. The later screenshot
  `current-after-title-flow-fail.png` showed character select, so this was a
  tooling/window-bound failure rather than a game-state failure.
- `tools/input_examples/charselect_titan_orbit.yml` then completed from
  character select to orbit. The flow summary reported `status: ok`; the orbit
  prompt matched `repeat-02be-after-first-fallback.png` with
  `similarity=0.924259`.
- The existing `tools/input_examples/orbit_launch_tower.yml` attempt reached
  orbit and captured the start checkpoint, then stalled while cursor-clicking
  `SET DESTINATION`. Manual pad input showed the deterministic replacement:
  `pad stick left --x -0.8 --y 0.6 --duration 0.7` landed on
  `SET DESTINATION` (`after-setdest-nudge1.png`), Cross opened the Director,
  another Cross opened the Tower panel, and the calibrated launch-button
  sequence reached `tower-launch-button-before-press.png`.
- Pressing Cross on the Tower Launch button opened the activity stream; after
  the server-side push and later disconnect, the screen showed `porpoise`
  (`current-after-porpoise.png`).

Server evidence:

```text
time=2026-06-18T15:49:12.570-07:00 level=INFO msg="bap push plan built" remote=127.0.0.1:65516 mode=hex push_count=1 plan="#1:bap=0x9(selected-account)/len=79" payloads="#1:0x9(selected-account)/len=79/sha256_8=a672931bff3fb1e2/head=010000f1376a2e088e00000005000000/tail=0575fc810800000000029418000375b0"
time=2026-06-18T15:49:12.570-07:00 level=INFO msg="bap push sent" remote=127.0.0.1:65516 mode=hex trigger=post-id-0x08-from-27 bap_id=9 bap_name=selected-account seq=25 payload_len=79 payload_sha256_8=7c2d61e5188f7b82 payload_head=010000f1376a2dc72800000005000000 payload_tail=0575fc810800000000029418000375b0 selected_account_token_rewritten=true
time=2026-06-18T15:49:33.221-07:00 level=INFO msg="bap session summary" remote=127.0.0.1:65516 pushes_sent="#1:bap=0x9(selected-account)/len=79" push_index=1 push_count=1
```

The activity selected-account sequence around the push was:

- contexts `23`, `24`, `26`, and `27`: repeated kind `0x0f` deferred polls at
  the preserved responding-`0x24` branch.
- context `28`: kind `0x15`, body len `2`, trailer `0000a1a0`, answered with
  the captured short kind-`0x05` response.
- context `29`: kind `0x0f` deferred poll; the mutated row push fired
  immediately after this request.
- context `30`: large kind `0x25` request, deferred.
- contexts `31..40`: repeated kind `0x0f` deferred polls.
- context `41`: terminal short kind `0x15`, body len `3`, trailer
  `00ee0000`, answered with the captured short kind-`0x05` response, then the
  selected-account client disconnected.

Interpretation: this run is now a valid live push-delivery test for the
minimal mutated post-accept row candidate. The captured selected-account token
`0000f1376a2e088e` was rewritten to the live activity token
`0000f1376a2dc728`, and the activity session summary confirms the push was
sent exactly once. It still did not produce the Xander `0x15/c802` selector or
a visible Tower/Xander quest affordance, and the client ended at `porpoise`.
Treat it as a negative for this specific row mutation as delivered/paced here,
not as a negative for all selected-account world-state candidates.

Follow-up script maintenance:

- Updated `tools/input_examples/orbit_launch_tower.yml` to remove the stalled
  cursor-click step and use the calibrated `SET DESTINATION` stick nudge plus
  the already-tested Tower launch-button calibration.
- Added `tools/input_examples/select_titan_orbit.yml` and
  `tools/input_examples/charselect_titan_orbit.yml` to split title-to-orbit and
  character-select-to-orbit setup for future reruns.

Verification:

```sh
uv run tools/rpcs3ctl.py flow tools/input_examples/orbit_launch_tower.yml --dry-run
uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_orbit.yml --dry-run
uv run tools/rpcs3ctl.py flow tools/input_examples/charselect_titan_orbit.yml --dry-run
```

## Addendum: Static Kind-0x05 Handler Narrowing

Ghidra MCP decompilation of the selected-account kind-`0x05` handler at
`0x00276300` was stale/misclassified as an OPD-like stub, so I inspected the
current ELF bytes directly with the local Capstone install under `.d1/pydeps`.
The relevant regions match byte-for-byte across:

- `.d1/ps3-capture/EBOOT.1.24.elf`
- `/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN`
- `/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf`

Region hashes:

```text
0x27625c+0x140 fd692b8ca1ce8a7f
0x275ddc+0x0b0 ce00c5c01aadad97
0x276128+0x060 f477170edff5ee1d
0x1896d50+0x100 f11e54e10c70fd73
0x1868590+0x100 4b8ebb38d58525c8
```

The handler starts at `0x0027625c`, gets the decoded row pointer through
`0x001e4ad0`, and consumes `row+0x24`:

```text
002762ac: lwz      r4, 0x24(r30)
002762b0: cmpwi    r4, -1
...
00276314: lwz      r4, 0x24(r30)
00276320: stw      r4, 0x70(r1)
...
00276338: lwz      r4, 0x24(r30)
0027633c: srawi    r5, r4, 0xd
00276340: clrlwi   r4, r4, 0x13
```

The low 13 bits become the local index, and the shifted high bits select the
descriptor group. For the focused Xander boundary:

```text
0x20000082 -> low13=0x82 group=0
0x2000008a -> low13=0x8a group=0
```

Interpretation: this static path supports the dynamic diff but narrows it. The
best first-layer field target is now the kind-`0x05` row word at body offset
`+0x24`, especially the low-index byte difference `0x82 -> 0x8a`. The adjacent
`+0x28/+0x2c` words are still correlated in the capture, but this handler
does not visibly consume them in the initial lookup path.

## Addendum: Reproducible Kind-0x05 Lookup Decode

Extended `tools/analyze_selected_account_state_rows.py` with
`--decode-kind05-lookup`. It applies the current-ELF kind-`0x05` handler's
`body+0x24` split:

- `index = raw & 0x1fff`
- `shifted = srawi(raw, 13)`
- `group = shifted & ((shifted >> 18) | 0x3ff)`
- `table_off = group << 6`

Verification:

```sh
python3 -m py_compile tools/analyze_selected_account_state_rows.py
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind 0x05 \
  --frame-order 79542 --frame-order 79684 --frame-order 84406 \
  --show-next-client --next-client-kind 0x15 --next-client-window 5 \
  --show-words --max-word-offset 0x50 \
  --diff-by-offset --diff-by-byte --max-byte-offset 0x50 \
  --decode-kind05-lookup
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind 0x05 --body-len 62 --summary-only --decode-kind05-lookup
```

Focused Xander result:

```text
frame 79542: raw=0x20000082 group=0 index=0x82 -> long 0x15/c802 after 2225.2 ms
frame 79684: raw=0x20000082 group=0 index=0x82 -> long 0x15/c802 after 25.2 ms
frame 84406: raw=0x2000008a group=0 index=0x8a -> ordinary 13-byte 0x15 after 4002.2 ms
```

Full primary-capture summary for len-62 kind-`0x05` rows:

```text
raw=0x20000082/group=0/index=0x82: 3 rows
raw=0x2000008a/group=0/index=0x8a: 1 row
```

The three `index=0x82` rows are `79358`, `79542`, and `79684`; only the final
two are the immediate Xander pre-offer rows that lead to the long
`0x15/c802` branch. Interpretation: `body+0x24` is a better first mutation
target than the earlier broad `+0x24..+0x2d` bundle, but it is not by itself a
completed visible NPC-affordance proof.

## Addendum: One-Word Xander Mutation Candidate

Generated the narrower post-accept Xander-family mutation that copies only the
current-ELF kind-`0x05` lookup word at body offset `+0x24` from pre-offer
frame `79684` into post-accept same-spine frame `84406`:

```sh
python3 -m py_compile tools/mutate_selected_account_push.py
python3 tools/mutate_selected_account_push.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --frame-order 84406 \
  --copy-from-frame-order 79684 \
  --direction server_to_client \
  --id 0x09 \
  --selected-account-kind 0x05 \
  --copy-word 0x24
```

Result:

```text
copied +0x24/4: 0x2000008a -> 0x20000082
body_diffs:
  +0x27: 0x8a -> 0x82 xor=0x08
words:
  +0x24: 0x2000008a -> 0x20000082
```

Push entry:

```text
0x9:010000f1376a2e088e000000050000003e0000001bad31986286c0a007c000000f0d082270000000df1986286c0e009800000158d1200000820210000022aa0575fc810800000000029418000375b0
```

Interpretation: this is the next live Xander/NPC probe candidate. It preserves
the post-accept row envelope, `w08=0x86c0a007`, `+0x28/+0x2c`, and rolling
tail, while changing only the lookup index from post-accept `0x8a` to
pre-offer `0x82`. A successful proof still requires live delivery plus the
client choosing the `0x15/c802` offer branch or showing a visible Xander
affordance.

## Addendum: One-Word Xander Mutation Live Negative

Ran the `body+0x24` one-word candidate live without RSP/GDB probes:

```sh
go build -o .d1/bin/d1-server-research-xander ./cmd/d1-server
python3 tools/ps3_custom_server_capture.py \
  --listen-ip 127.0.0.1 \
  --stun-listen-ip 127.0.0.2 \
  --out-dir .d1/runlogs/xander-state-mutated-postaccept-index24-20260618 \
  --no-timestamped-out-dir \
  --dns-port 1053 \
  --no-tcpdump \
  --server-bin .d1/bin/d1-server-research-xander \
  --no-rebuild-server \
  --http-port 8080 \
  --https-port 8443 \
  --lobby-port 3074 \
  --bap-port 7501 \
  --activity-port 30001 \
  --replay-capture tower-solo-gold \
  --peer-udp-endpoint none \
  --activity-state-udp-endpoint none \
  --compat-profile tower-20260605-flags \
  --bap-push-hex '0x9:010000f1376a2e088e000000050000003e0000001bad31986286c0a007c000000f0d082270000000df1986286c0e009800000158d1200000820210000022aa0575fc810800000000029418000375b0' \
  --bap-push-trigger post-id-0x08-from-27 \
  --bap-push-cadence burst \
  --bap-push-rewrite-selected-account-token \
  --activity-selected-account-terminal minimal-poll-post15-state
```

Flow/checkpoints:

- `tools/input_examples/select_titan_orbit.yml` reached orbit; final screenshot
  was
  `.d1/runlogs/xander-state-mutated-postaccept-index24-20260618/flow-select-titan-orbit/012-screenshot.png`.
- `tools/input_examples/orbit_launch_tower.yml` failed at step 7 because the
  cursor missed `SET DESTINATION`; failure screenshot was
  `.d1/runlogs/xander-state-mutated-postaccept-index24-20260618/flow-orbit-launch-tower/007-wait_image-failure.png`.
- Manual recovery opened Director, selected Tower, and launched. Useful
  screenshots are
  `.d1/runlogs/xander-state-mutated-postaccept-index24-20260618/manual-nudge1.png`,
  `.d1/runlogs/xander-state-mutated-postaccept-index24-20260618/after-open-director-manual.png`,
  `.d1/runlogs/xander-state-mutated-postaccept-index24-20260618/after-tower-selected-manual.png`,
  and
  `.d1/runlogs/xander-state-mutated-postaccept-index24-20260618/after-real-launch-50s.png`.

Server evidence:

- Activity selected-account BAP connection opened on `127.0.0.1:50317`.
- Live selected-account token was `0000f1376a2dc728`; the wrapper had
  `--bap-push-rewrite-selected-account-token`, so the captured token in the
  one-word push was rewritten for the live activity session.
- Session summary recorded the push exactly once:
  `pushes_sent="#1:bap=0x9(selected-account)/len=79"`, `push_index=1`,
  `push_count=1`.
- The client continued through repeated kind-`0x0f` deferred poll requests and
  then the ordinary short terminal path:
  `selected_account_request_kind=21`, body `000000`, trailer `00ee0000`.
- The response to that terminal path was kind `0x05`, body head
  `000000001580`, matching the ordinary short branch.
- Targeted search found no Xander offer selector:

```sh
rg -n "plaintext_hex=.*0000c802000000000000" \
  .d1/runlogs/xander-state-mutated-postaccept-index24-20260618/d1-server.log
```

Interpretation: the one-word `body+0x24` lookup-index flip
`0x2000008a -> 0x20000082` is not sufficient, as delivered and paced here, to
make the client choose the captured Xander `0x15/c802` offer branch or show a
visible Tower/Xander quest affordance. This does not rule out the correlated
`+0x28/+0x2c` fields, the following materializer row, captured timing, or a
larger selected-account state window.

## Addendum: Expanded Post-Accept Xander Mutation Candidate

Rechecked all len-62 selected-account kind-`0x05` rows in
`captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl` with
`--decode-kind05-lookup --show-next-client --next-client-kind 0x15`. The
`w08=0x86c0a00b` / lookup `0x20000082` class appears only twice in the capture
(frames `79542` and `79684`), and both rows are followed by the unique long
`0x15/c802` Xander selector. The earlier frame `79358` also has lookup
`0x20000082`, but its row class is `w08=0x86c0a008` / `w0c=0x4000000f`, and
it has no same-window `0x15` branch.

Direct comparison of the captured pre-offer row `79684` against the
post-accept row `84406` used for mutation shows additional status-looking
differences that the prior field mutation did not copy:

```text
+0x08: 0x86c0a007 -> 0x86c0a00b
+0x10: 0x0d082270 -> 0x0d081270
+0x14: 0x000000df -> 0x000000ff
+0x24: 0x2000008a -> 0x20000082
+0x28: 0x02100000 -> 0xc2100000
+0x2c: 0x22aa0575 -> 0x20da0575
```

Generated next-candidate command:

```sh
python3 tools/mutate_selected_account_push.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --frame-order 84406 \
  --copy-from-frame-order 79684 \
  --direction server_to_client \
  --id 0x09 \
  --selected-account-kind 0x05 \
  --copy-word 0x08 --copy-word 0x10 --copy-word 0x14 \
  --copy-word 0x24 --copy-word 0x28 --copy-word 0x2c
```

The resulting push entry is:

```text
0x9:010000f1376a2e088e000000050000003e0000001bad31986286c0a00bc000000f0d081270000000ff1986286c0e009800000158d120000082c210000020da0575fc810800000000029418000375b0
```

Interpretation: this is now the next focused live Xander/NPC affordance
candidate. It adds `+0x10/+0x14` to the already-tested
`+0x08/+0x24/+0x28/+0x2c` field set, but still preserves the post-accept row
envelope and rolling tail. It remains unproven until a live run shows either
the `0000c802000000000000` selector or visible Tower/Xander affordance state.

## Addendum: Expanded Post-Accept Xander Mutation Live Negative

The first expanded-field attempt
`.d1/runlogs/xander-state-mutated-expanded-fields-20260619/` is invalid as a
semantic test. It reached the Tower Launch panel, but the cursor was not on the
Launch button for the first press. After manual recovery and a delayed launch,
the client hit `porpoise` without opening the activity selected-account
connection; the server summary had `push_count=0`.

The fresh rerun
`.d1/runlogs/xander-state-mutated-expanded-fields-fresh-20260618-182632/`
validly exercised the expanded candidate:

- Server wrapper used the expanded `-bap-push-hex` from the previous addendum,
  `--bap-push-trigger post-id-0x08-from-27`, `--bap-push-cadence burst`,
  `--bap-push-rewrite-selected-account-token`, and
  `--activity-selected-account-terminal minimal-poll-post15-state`.
- `uv run tools/rpcs3ctl.py flow
  tools/input_examples/select_titan_tower_pre_launch_press.yml --output-dir
  .d1/runlogs/xander-state-mutated-expanded-fields-fresh-20260618-182632/flow-pre-launch`
  completed successfully. The final review screenshot
  `.d1/runlogs/xander-state-mutated-expanded-fields-fresh-20260618-182632/flow-pre-launch/034-screenshot.png`
  shows the cursor on the Tower `LAUNCH` button.
- Manual `cross` from that state launched the activity. The final screenshot
  `.d1/runlogs/xander-state-mutated-expanded-fields-fresh-20260618-182632/after-launch-60s.png`
  shows `porpoise`.

Server evidence:

- Main BAP connection opened at `18:28:46.902` as remote `127.0.0.1:52360`.
- Activity selected-account BAP connection opened at `18:31:21.191` as remote
  `127.0.0.1:52378`.
- The activity selected-account session summary recorded exactly one pushed
  selected-account row:
  `pushes_sent="#1:bap=0x9(selected-account)/len=79"`,
  `push_index=1`, `push_count=1`.
- The live activity token was rewritten to `0000f1376a2dc728`.
- The client continued with ordinary repeated kind-`0x0f` polls, then the
  short terminal kind-`0x15` request at context `41`:
  `selected_account_request_kind=21`, declared len `3`, body `000000`,
  trailer `00ee0000`.
- A targeted search found no Xander selector:

```sh
rg -n "0000c802000000000000" \
  .d1/runlogs/xander-state-mutated-expanded-fields-fresh-20260618-182632/d1-server.log
```

Interpretation: copying words `+0x08`, `+0x10`, `+0x14`, `+0x24`, `+0x28`,
and `+0x2c` from pre-offer frame `79684` into post-accept frame `84406` is not
sufficient, as delivered and paced here, to make the client choose the unique
Xander `0x15/c802` offer branch or show a visible Tower/Xander affordance. It
also reproduces the same post-push `porpoise` pattern seen in the narrower
field-level probes, so further Xander work should switch from this
post-accept-row mutation family to captured-timing replay compatibility,
materializer sequencing, or decoding the selected-account world-state row
semantics.

## Addendum: Same-Shape Pre-Selector Row Narrowing

Re-ran the selected-account row analyzer over the exact row class that precedes
the unique Xander selector:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind 0x05 \
  --contains 86c0a00bc000000f \
  --show-next-client \
  --next-client-window 0.2 \
  --decode-kind05-lookup \
  --show-words \
  --max-word-offset 0x44
```

This finds only four same-`w08/w0c` rows in the primary capture, and only two
with the exact Xander pre-selector `len=62` shape and lookup
`body+0x24 = 0x20000082`:

```text
17:13:02.061 frame 79542 ctx 214 sha 5bca814b
  next client: +24.5 ms kind 0x0f poll
  w04=0x33319862 w10=0x0d082270 w14=0x000000fb
  w24=0x20000082 w28=0x82100000 w2c=0x20ca0575 tail=0x4670

17:13:04.261 frame 79684 ctx 222 sha bedcd8fe
  next client: +25.2 ms kind 0x15 body_len 23 trailer 00010450
  suffix 000000c80200000000000000
  w04=0x3eb19862 w10=0x0d081270 w14=0x000000ff
  w24=0x20000082 w28=0xc2100000 w2c=0x20da0575 tail=0x47e0
```

The same-class delta is therefore:

```text
+0x04: 0x33319862 -> 0x3eb19862
+0x10: 0x0d082270 -> 0x0d081270
+0x14: 0x000000fb -> 0x000000ff
+0x28: 0x82100000 -> 0xc2100000
+0x2c: 0x20ca0575 -> 0x20da0575
+0x3c: 0x4670     -> 0x47e0
```

`+0x04` and `+0x3c` continue to behave like rolling/order fields across the
selected-account stream, so the non-counter discriminants left by this
in-capture pair are `+0x10`, `+0x14`, `+0x28`, and `+0x2c`. The already-run
expanded post-accept live mutation copied `+0x10`, `+0x14`, `+0x28`, and
`+0x2c` from frame `79684` (plus the class/lookup words) into the post-accept
base row and still did not produce `0x15/c802`. Treat this as a tighter
offline row/field candidate and a negative for the current late-injection
mutation family, not as a completed NPC affordance toggle proof.

## Addendum: Corpus Check For The Xander Pre-Selector Row Class

Updated `tools/analyze_selected_account_state_rows.py` with `--traffic-root`,
then checked whether the exact Xander pre-selector row class appears anywhere
else in the durable decrypted BAP corpus:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  --traffic-root captures/ps3/traffic \
  --kind 0x05 \
  --body-len 62 \
  --contains 86c0a00b \
  --summary-only \
  --decode-kind05-lookup
```

Result: only `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`
contains matching rows. That capture has exactly two rows after the filters,
both with `w08=0x86c0a00b` and `body+0x24=0x20000082`
(`group=0,index=0x82`). Every other recursive `decrypted_bap.jsonl` under
`captures/ps3/traffic` reports zero matching len-62 selected-account kind
`0x05` rows.

Interpretation: the `86c0a00b`/`0x20000082` pre-selector class is now a
corpus-unique Xander-state signature in the tracked captures, not just a local
same-window curiosity. It still is not the completed Tower affordance bit:
the prior live injections admitted the candidate rows but did not make the
client emit the unique `0x15/c802` selector or show visible Xander state.

## Addendum: Offer Table Predecessor Columns

Extended `tools/analyze_selected_account_offers.py --table` to include the
immediate predecessor row delta in milliseconds, word offsets `+0x08..+0x38`,
and a 14-byte tail. The summary output also now includes predecessor
`w08`, `w0c`, `w24`, and tail in the response-class aggregate.

Verification:

```sh
python3 -m py_compile tools/analyze_selected_account_offers.py
python3 tools/analyze_selected_account_offers.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --table \
  --focus-suffix 0000c802000000000000 \
  --only-response-class offer-tail
```

The rerun keeps the same semantic result but makes it easier to audit from one
TSV row. Xander is still the only offer-tail branch with request len `23`,
trailer `00010450`, and suffix `000000c80200000000000000`. Its predecessor is
`17:13:04.261`, frame `79684`, ctx `222`, kind `0x05`, len `62`, sha
`bedcd8fe`, only `25.2 ms` before the request, with
`w08=0x86c0a00b`, `w0c=0xc000000f`, `w10=0x0d081270`,
`w14=0x000000ff`, `w24=0x20000082`, `w28=0xc2100000`,
`w2c=0x20da0575`, and tail `fc810800000000029418000347e0`.

The eight non-Xander offer-tail branches do not share that predecessor shape:
their immediate predecessors are short kind-`0x02`/kind-`0x05` rows or
unrelated longer state rows, and their materializers use the other target
families already documented (`aa00408e/4ee2bfff` or
`ac00811c/9dc57fff`). This strengthens frame `79684` as the row-level Xander
offer boundary, but it is still not a visible NPC-affordance toggle proof.

## Addendum: Focused Xander Analyzer Corpus Mode

Extended `tools/analyze_xander_offer_state_delta.py` so it accepts multiple
JSONL files or `--traffic-root`, and so it can print all same-class state rows
with the following client selected-account branch. This folds the prior
one-off corpus and same-shape checks into the Xander-focused tool.

Verification:

```sh
python3 -m py_compile tools/analyze_xander_offer_state_delta.py
python3 tools/analyze_xander_offer_state_delta.py \
  --traffic-root captures/ps3/traffic \
  --max-diff-offset 0x40
python3 tools/analyze_xander_offer_state_delta.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --class-word-offset 0x08 --class-word-offset 0x0c \
  --class-word-offset 0x24 \
  --same-class-report --same-class-next-window 0.5 \
  --max-diff-offset 0x40
```

The recursive run finds the Xander selector suffix
`000000c80200000000000000` only in
`captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`. The
focus is still:

```text
request:        17:13:04.286 fo=79687 kind=0x15 suffix=000000c80200000000000000
previous_state: 17:13:04.261 fo=79684 kind=0x05 len=62 sha=bedcd8fe
materializer:   17:13:04.448 fo=79696 kind=0x0b len=1701 sha=8519d66a
```

With class offsets `+0x08`, `+0x0c`, and `+0x24`, the same-class report has
exactly two rows:

```text
17:13:02.061 fo=79542 sha=5bca814b w10=0x0d082270 w14=0x000000fb w28=0x82100000 w2c=0x20ca0575 next_client=0x0f poll
17:13:04.261 fo=79684 sha=bedcd8fe w10=0x0d081270 w14=0x000000ff w28=0xc2100000 w2c=0x20da0575 next_client=0x15/c802 selector
```

Interpretation is unchanged but easier to reproduce: frame `79684` remains the
best row-level Xander offer boundary, while frame `79542` is the same-class
negative control. The branch split is now concentrated in the same word/byte
delta already documented (`+0x10`, `+0x14`, `+0x28`, `+0x2c`, with `+0x04`
and tail behaving like rolling/order fields). This does not complete the NPC
affordance toggle deliverable because live field mutations and simple replay
bundles still have not produced the visible Xander state.

## Addendum: Kind-0x05 Static Table Decode

Extended `tools/analyze_selected_account_state_rows.py --decode-kind05-lookup`
with optional `--elf`, so the existing `body+0x24` split can also resolve the
current-ELF pointer-table entry used by the handler. This uses the shared
selected-account pointer-table region at `0x01898168`.

Verification:

```sh
python3 -m py_compile tools/analyze_selected_account_state_rows.py
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind 0x05 \
  --frame-order 79542 --frame-order 79684 --frame-order 84406 \
  --show-next-client --next-client-kind 0x15 --next-client-window 5 \
  --show-words --max-word-offset 0x50 \
  --diff-by-offset --diff-by-byte --max-byte-offset 0x50 \
  --decode-kind05-lookup \
  --elf "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"
python3 tools/analyze_selected_account_state_rows.py \
  --traffic-root captures/ps3/traffic \
  --kind 0x05 --body-len 62 --contains 20000082 \
  --summary-only --decode-kind05-lookup \
  --elf "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"
```

Focused result:

```text
frame 79542: raw=0x20000082 index=0x82 static=0x01898370 -> 0x01850ee0 first_entry=0x00e3e54c/0x01891798 -> long 0x15/c802 after 2225.2 ms
frame 79684: raw=0x20000082 index=0x82 static=0x01898370 -> 0x01850ee0 first_entry=0x00e3e54c/0x01891798 -> long 0x15/c802 after 25.2 ms
frame 84406: raw=0x2000008a index=0x8a static=0x01898390 -> 0x01850f20 first_entry=0x00e3ce00/0x01891798 -> ordinary 13-byte 0x15 after 4002.2 ms
```

Recursive corpus result: across decrypted BAP captures under
`captures/ps3/traffic`, `--body-len 62 --contains 20000082` finds matching
selected-account kind-`0x05` rows only in
`captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`, and
only the same three pre-Xander rows. This tightens the row descriptor evidence
for the Xander offer path, but the visible NPC affordance/toggle deliverable
remains open because the one-word and packet-bundle live probes have not
produced the visible Xander state.

## Addendum: Kind-0x05 Descriptor Table Slice

Extended `tools/analyze_selected_account_state_rows.py` with
`--dump-kind05-static-range START[:END]`. It can print current-ELF static
selected-account pointer-table entries without requiring a decrypted JSONL
input, which makes the Xander `index=0x82` and post-accept `index=0x8a` slots
easier to inspect in context.

Verification:

```sh
python3 -m py_compile tools/analyze_selected_account_state_rows.py
python3 tools/analyze_selected_account_state_rows.py \
  --elf "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN" \
  --dump-kind05-static-range 0x00:0x38
python3 tools/analyze_selected_account_state_rows.py \
  --elf "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN" \
  --dump-kind05-static-range 0x7c:0x90
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind 0x05 \
  --frame-order 79542 --frame-order 79684 --frame-order 84406 \
  --decode-kind05-lookup \
  --elf "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN" \
  --summary-only
```

The `0x00:0x38` control range confirms the base is the selected-account
pointer-table region documented elsewhere: indices `0x00..0x30` are the known
kind-name strings from `entity_slots_allocated` through
`refresh_inspirations`, indices `0x31..0x33` are null, and helper/descriptor
vectors begin at `index=0x34`.

Pointer-table slice around the Xander boundary:

```text
index=0x7c ptr=0x01850eb0 first_entry=0x00e3e120/0x01891798
index=0x7d ptr=0x01850eb8 first_entry=0x00e3e214/0x01891798
index=0x7e ptr=0x01850ec0 first_entry=0x0007ddb0/0x01891798
index=0x7f ptr=0x01850ec8 first_entry=0x0007ddb0/0x01891798
index=0x80 ptr=0x01850ed0 first_entry=0x00e3e2dc/0x01891798
index=0x81 ptr=0x01850ed8 first_entry=0x00e3d790/0x01891798
index=0x82 ptr=0x01850ee0 first_entry=0x00e3e54c/0x01891798
index=0x83 ptr=0x01850ee8 first_entry=0x00e3e62c/0x01891798
index=0x84 ptr=0x01850ef0 first_entry=0x00e3d8dc/0x01891798
index=0x85 ptr=0x01850ef8 first_entry=0x00e3d910/0x01891798
index=0x86 ptr=0x01850f00 first_entry=0x00e3d948/0x01891798
index=0x87 ptr=0x01850f08 first_entry=0x00e3e71c/0x01891798
index=0x88 ptr=0x01850f10 first_entry=0x00e3cd74/0x01891798
index=0x89 ptr=0x01850f18 first_entry=0x00e3cdb8/0x01891798
index=0x8a ptr=0x01850f20 first_entry=0x00e3ce00/0x01891798
index=0x8b ptr=0x01850f28 first_entry=0x00e3ce1c/0x01891798
index=0x8c ptr=0x01850f30 first_entry=0x00e3ce40/0x01891798
index=0x8d ptr=0x01850f38 first_entry=0x000dfa98/0x01891798
index=0x8e ptr=0x01850f40 first_entry=0x001da944/0x01891798
index=0x8f ptr=0x01850f48 first_entry=0x00e3ce00/0x01891798
index=0x90 ptr=0x01850f50 first_entry=0x00e3ce64/0x01891798
```

The focused capture lookup still reports:

```text
2 kind05_lookup24=raw=0x20000082:group=0x0:index=0x82:static=table[0x82]@0x01898370=0x01850ee0:first_entry=0x00e3e54c/0x01891798
1 kind05_lookup24=raw=0x2000008a:group=0x0:index=0x8a:static=table[0x8a]@0x01898390=0x01850f20:first_entry=0x00e3ce00/0x01891798
```

Ghidra decompilation of the first descriptor functions in the current
`EBOOT.1.24.elf` clarifies the table role:

- `0x00e3e54c` and nearby `0x00e3e62c` are thunks into `FUN_010a2198`, which
  currently decompiles as an empty return.
- `0x00e3ce00`, `0x00e3ce1c`, and `0x00e3ce40` are byte, signed-char, and
  short comparator helpers.
- The second descriptor word is the same `0x01891798` across these table
  entries.

Interpretation: `body+0x24` is selecting a descriptor/comparator vector. It is
still the strongest first-layer Xander offer-path discriminator, but this table
slice weakens the idea that the field is a direct "NPC has quest" bit. Since
both the one-word live mutation and expanded post-accept mutation were
negative as delivered, further proof should focus on how the selected-account
world-state machine builds/uses this descriptor choice, or on captured-timing
replay that reaches the Xander branch, not on repeating isolated field flips.

## Addendum: Sensor-Auth Row Label And Adjacent Sensor Check

Updated `tools/analyze_selected_account_state_rows.py` so `--elf` also prints
the selected-account kind name from the same pointer table at `0x01898168`.
This ties the Xander row class to the client's own message names instead of
only the numeric kind.

Verification:

```sh
python3 -m py_compile tools/analyze_selected_account_state_rows.py
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind 0x05 \
  --frame-order 79542 --frame-order 79684 --frame-order 84406 \
  --summary-only --decode-kind05-lookup \
  --elf "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:12:56.9 --end 17:13:05 --kind 0x06
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:12:56.9 --end 17:13:05 --kind 0x07
```

Focused result:

```text
selected-account server kind=0x05 name=sensor_auth_update rows=3
2 kind05_lookup24=raw=0x20000082 ... index=0x82 ... first_entry=0x00e3e54c/0x01891798
1 kind05_lookup24=raw=0x2000008a ... index=0x8a ... first_entry=0x00e3ce00/0x01891798
```

The immediate Xander branch window has zero selected-account server
`sensor_sense_update` (`0x06`) rows and zero `sensor_message` (`0x07`) rows.
All adjacent state rows in the useful `17:12:56.9..17:13:05` slice are
`sensor_auth_update` (`0x05`) rows.

Static follow-up also confirms the helper at `0x002767e0` is a simple
selected-account kind-name lookup over `0x01898168`, while the broader
`0x0027673c` path passes the `body+0x24` descriptor key into the generic
schema/descriptor walker at `0x00278b90`. That makes the Xander state row a
sensor-auth/schema descriptor transition, not a decoded one-bit NPC marker.

Current interpretation: the strongest offline Xander affordance signature is
now "sensor_auth_update row with class `0x86c0a00b`, lookup index `0x82`, and
the `+0x10/+0x14/+0x28/+0x2c` focus-row deltas." It remains an offline
signature only: live late-injection mutations and simple packet-window replays
have not produced the visible Xander quest affordance or the unique
`0x15/c802` selector.

## Addendum: Descriptor Schema Field Annotation

Updated `tools/analyze_selected_account_state_rows.py` so `--elf` output also
decodes the first schema field behind the descriptor pair's second pointer.
This makes the Xander `index=0x82` versus post-accept `index=0x8a` static
lookup easier to audit without manual hex dumps.

Verification:

```sh
python3 -m py_compile tools/analyze_selected_account_state_rows.py
python3 tools/analyze_selected_account_state_rows.py \
  --elf "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN" \
  --dump-kind05-static-range 0x7c:0x90
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind 0x05 \
  --frame-order 79542 --frame-order 79684 --frame-order 84406 \
  --summary-only --decode-kind05-lookup \
  --elf "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"
```

Focused result:

```text
index=0x82 entry_va=0x01898370 ptr=0x01850ee0 first_entry=0x00e3e54c/0x01891798 schema0=kind=0x16140000:offset=0x3c:name=actions
index=0x8a entry_va=0x01898390 ptr=0x01850f20 first_entry=0x00e3ce00/0x01891798 schema0=kind=0x16140000:offset=0x3c:name=actions
```

Interpretation: both the pre-Xander descriptor index `0x82` and the
post-accept ordinary descriptor index `0x8a` point into the same `actions`
schema field at offset `0x3c`; the discriminating static difference is the
first descriptor routine (`0x00e3e54c` custom/empty-return family versus
`0x00e3ce00` byte-comparator family), not a different schema-field name. This
keeps `body+0x24` classified as descriptor selection for sensor/action state,
not a direct NPC quest-available bit.

## Addendum: Xander Window UDP Branch Context

Checked the raw pcap around the logged Xander interaction because live local
selected-account injections were negative despite matching the captured BAP row
shape.

Command:

```sh
/opt/homebrew/bin/tshark -r captures/ps3/traffic/20260616-161919/traffic.pcap \
  -Y 'udp && frame.time >= "2026-06-16 17:12:50" && frame.time <= "2026-06-16 17:14:30"' \
  -T fields -e ip.src -e udp.srcport -e ip.dst -e udp.dstport |
  sort | uniq -c | sort -nr | head -n 40
```

Top flows in the Xander window:

```text
2731 192.168.1.195 3074 -> 73.66.82.134 3074
2617 73.66.82.134 3074 -> 192.168.1.195 3074
  58 192.168.1.195 1001 -> 3.237.246.205 3074
  16 192.168.1.195 3074 -> 68.38.108.158 3074
  16 192.168.1.195 3074 -> 10.0.0.29 3074
```

Additional tcpdump tail checks show the PS3 sending UDP from source port
`1001` to `3.237.246.205:3074` at `17:14:21.698847` and
`17:14:22.232246`, near the post-accept ordinary same-target branch.

Interpretation: `20260616-161919` is not a clean BAP-only or no-peer Tower
capture during the Xander interaction. The selected-account `0x15/c802`
selector and the `0x05` pre-selector rows are still real BAP evidence, but
local no-peer replay negatives should be treated as branch/context negatives,
not as proof that those rows are unrelated to the visible Xander affordance.
The marker may depend on peer/world UDP state or on a Tower branch that the
current local replay does not reproduce.

Next proof paths:

- capture a no-peer Tower/Xander visit and compare whether the selected-account
  `0x05 -> 0x15/c802 -> 0x0b` branch still appears,
- preserve/replay the peer/world branch enough to make the local client enter
  the same Tower state before injecting candidate BAP rows, or
- build a direct comparator across peerful and no-peer Tower captures before
  treating simple selected-account row injections as semantic negatives.

## Addendum: Exact Xander Pre-Selector Signature Recheck

Reran the focused selected-account classifiers after the peer/window caveat to
separate the strongest offline signature from the still-open live toggle proof.

Offer branch table:

```sh
python3 tools/analyze_selected_account_offers.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --table \
  --focus-suffix 0000c802000000000000 \
  --only-response-class offer-tail
```

The Xander branch remains the only `0x15/c802` offer selector in the primary
capture:

```text
17:13:04.286 req fo=79687 kind=0x15 len=23 trailer=00010450 suffix=000000c80200000000000000
  prev fo=79684 kind=0x05 len=62 sha=bedcd8fe w08=0x86c0a00b w0c=0xc000000f w24=0x20000082 tail14=fc810800000000029418000347e0
  response fo=79696 kind=0x0b len=1701 sha=8519d66a head=05401d16/40aff800 tail=030000000040000811c9dc50
```

State-row and descriptor check:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind 0x05 \
  --frame-order 79542 --frame-order 79684 --frame-order 84406 \
  --summary-only --show-words --decode-kind05-lookup \
  --show-next-client --next-client-window 3 --next-client-kind 0x15 \
  --elf "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"
```

Focused result:

```text
rows=3 len=62
word@0x08: 2x 0x86c0a00b, 1x 0x86c0a007
body+0x24:
  2x raw=0x20000082 index=0x82 -> table[0x82] first_entry=0x00e3e54c/0x01891798 schema0=actions
  1x raw=0x2000008a index=0x8a -> table[0x8a] first_entry=0x00e3ce00/0x01891798 schema0=actions
```

The narrow delta helper still shows why the final row matters:

```sh
python3 tools/analyze_xander_offer_state_delta.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --same-class-report --max-diff-offset 0
```

The prior same-class row `79542` shares `w08=0x86c0a00b`,
`w0c=0xc000000f`, and descriptor index `0x82`, but its next same-connection
client branch is an ordinary `0x0f` poll after `24.5 ms`. The focus row
`79684` differs at `+0x04`, `+0x10`, `+0x14`, `+0x28`, `+0x2c`, and
`+0x3c..0x3d`; its next client branch is the long `0x15/c802` selector after
`25.2 ms`.

Exact-tail corpus scan:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  --traffic-root captures/ps3/traffic \
  --kind 0x05 --body-len 62 \
  --contains 029418000347e0 \
  --summary-only --decode-kind05-lookup \
  --elf "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"
```

Only `captures/ps3/traffic/20260616-161919` reports one row:

```text
len=62, w08=0x86c0a00b, kind05_lookup24=raw=0x20000082 index=0x82
```

Interpretation: the final `sensor_auth_update` row `79684` is the best current
selected-account signature for the Xander offer/quest branch. It is exact
within the durable corpus when the tail `029418000347e0` is included, and it
is followed immediately by the unique long Xander selector. Prior live
selected-account injections did not produce the visible Tower affordance in
the local no-peer branch, so this remains an offline offer-state signature,
not a completed server-side NPC quest-marker toggle.

## Addendum: Final Pre-Offer Field Combination Is Corpus-Unique

Ran a stricter field-combination scan for the final pre-offer Xander
`sensor_auth_update` row rather than only the tail or descriptor index. The
target bytes cover the stable same-target/action spine and the final-row
status fields:

```text
86c0a00b c000000f 0d081270 000000ff 1986286c 0e009800
000158d1 20000082 c2100000 20da0575
```

Corpus command:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  --traffic-root captures/ps3/traffic \
  --kind 0x05 --body-len 62 \
  --contains 86c0a00bc000000f0d081270000000ff1986286c0e009800000158d120000082c210000020da0575 \
  --show-next-client --next-client-window 3 --next-client-kind 0x15 \
  --decode-kind05-lookup --summary-only \
  --elf "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"
```

Only `captures/ps3/traffic/20260616-161919` reports a hit, and it reports one
row. Focused command:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind 0x05 --body-len 62 \
  --contains 86c0a00bc000000f0d081270000000ff1986286c0e009800000158d120000082c210000020da0575 \
  --show-next-client --next-client-window 3 --next-client-kind 0x15 \
  --decode-kind05-lookup \
  --elf "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"
```

Focused result:

```text
17:13:04.261 frame_order=79684 conn=20 ctx=222 len=62 sha=bedcd8fe
w08=0x86c0a00b w0c=0xc000000f
next_client=+25.2ms:fo79687:ctx89:kind=0x15:body_len=23:trailer=00010450:suffix=000000c80200000000000000
kind05_lookup24=raw=0x20000082:index=0x82:static=table[0x82]...schema0=actions
```

Diffing the two pre-offer rows against the post-accept ordinary row:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind 0x05 \
  --frame-order 79542 --frame-order 79684 --frame-order 84406 \
  --show-words --diff-by-byte --diff-by-offset \
  --decode-kind05-lookup \
  --show-next-client --next-client-window 3 --next-client-kind 0x15 \
  --elf "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"
```

Key byte/word split:

```text
+0x08: 0x86c0a00b | 0x86c0a00b | 0x86c0a007
+0x24: 0x20000082 | 0x20000082 | 0x2000008a
+0x28: 0x82100000 | 0xc2100000 | 0x02100000
+0x2c: 0x20ca0575 | 0x20da0575 | 0x22aa0575
+0x3c: 0x4670     | 0x47e0     | 0x75b0
```

Interpretation: the offline signature is now stricter than a tail-only match.
The `79542 -> 79684 -> 0x15/c802` sequence is the best current selected-account
offer-state model. `+0x08` and descriptor field `+0x24` separate pre-offer
from post-accept ordinary state; `+0x28/+0x2c/+0x3c` are correlated late-state
fields that make the final row corpus-unique. This still does not complete the
NPC deliverable because no server-side injection has produced a visible
Xander affordance in the local replay branch.

## Addendum: Immediate Branch Check For The Index-0x82 Sequence

Rechecked the three body-len-62 `sensor_auth_update` rows with descriptor
index `0x82` without filtering the next client request to `0x15`:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind 0x05 --body-len 62 --contains 20000082 \
  --show-next-client --next-client-window 0.5 \
  --show-words --max-word-offset 0x50 --decode-kind05-lookup
```

Immediate branch result:

```text
17:12:59.158 fo=79358 ctx=209 w08=0x86c0a008 w0c=0x4000000f next_client=-
17:13:02.061 fo=79542 ctx=214 w08=0x86c0a00b w0c=0xc000000f next_client=+24.5ms kind=0x0f
17:13:04.261 fo=79684 ctx=222 w08=0x86c0a00b w0c=0xc000000f next_client=+25.2ms kind=0x15 suffix=000000c80200000000000000
```

If the next-client scan filters only for `0x15` and uses a multi-second
window, row `79542` also appears to lead to the final Xander selector because
the same selector happens 2.225 seconds later. The immediate unfiltered check
keeps the branch boundary stricter: `79542` is same-class pre-offer context,
but only `79684` directly precedes the long Xander offer selector. The
late-state field changes `+0x10`, `+0x14`, `+0x28`, `+0x2c`, and tail
`+0x3c..0x3d` remain the best current reducer from same-class context to the
final pre-selector state.

## Addendum: Concise Xander Focus Corpus Recheck

Added `--only-focuses` to `tools/analyze_xander_offer_state_delta.py` so root
corpus scans suppress zero-match captures while preserving the existing focus
matching logic.

Verification:

```sh
python3 -m py_compile tools/analyze_xander_offer_state_delta.py

python3 tools/analyze_xander_offer_state_delta.py \
  --traffic-root captures/ps3/traffic \
  --only-focuses \
  --same-class-report --same-class-next-window 0.5 \
  --max-diff-offset 0x50

find captures/ps3/traffic -maxdepth 2 -type f \
  \( -name LOG -o -name '*.log' -o -name '*.txt' \) -print0 |
  xargs -0 rg -n "Xander|xander"
```

Current result:

```text
captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl: selector_suffix=000000c80200000000000000 focuses=1

request:          17:13:04.286 fo=79687 kind=0x15 suffix=000000c80200000000000000
previous_state:   17:13:04.261 fo=79684 kind=0x05 len=62 sha=bedcd8fe tail=...029418000347e0
same_class_control: 17:13:02.061 fo=79542 kind=0x05 len=62 sha=5bca814b tail=...02941800034670
following_materializer: 17:13:04.448 fo=79696 kind=0x0b len=1701 sha=8519d66a tail=030000000040000811c9dc50

same_class_rows:
  fo=79542 -> next_client +24.5ms kind=0x0f suffix=00
  fo=79684 -> next_client +25.2ms kind=0x15 suffix=000000c80200000000000000
```

The durable LOG search still finds Xander only in
`captures/ps3/traffic/20260616-161919/LOG` at
`17:13:12 talk to xander 99-40`. No current durable capture provides a
no-peer Xander comparator. This keeps the Xander row sequence as a precise
offline offer-path signature, not a checked visible Tower marker/toggle.

## Addendum: Corpus Materializer Family Filter

Extended `tools/analyze_selected_account_materializers.py` with directory and
corpus inputs:

- positional directories and `--traffic-root` expand to canonical
  `decrypted/decrypted_bap.jsonl` files;
- `--only-family WORD/WORD` filters by materializer body words `+0x08/+0x0c`;
- `--only-nonempty` suppresses captures with no matching materializer rows.

Verification:

```sh
python3 -m py_compile tools/analyze_selected_account_materializers.py

python3 tools/analyze_selected_account_materializers.py \
  --traffic-root captures/ps3/traffic \
  --only-family 0x05401d16/0x40aff800 \
  --family-summary --summary-only --only-nonempty

python3 tools/analyze_selected_account_materializers.py \
  --traffic-root captures/ps3/traffic \
  --only-family 0x05401d16/0x40aff800 \
  --tail-class offer-tail \
  --family-summary --summary-only --only-nonempty

python3 tools/analyze_selected_account_materializers.py \
  --traffic-root captures/ps3/traffic \
  --tail-class offer-tail \
  --family-summary --summary-only --only-nonempty
```

Corpus result for Xander's same-target family:

```text
20260601-195044: family=0x05401d16/0x40aff800 count=1 classes=other-tail:1
20260616-161919: family=0x05401d16/0x40aff800 count=4 classes=offer-tail:1,ordinary-tail:3
```

Adding `--tail-class offer-tail` leaves only:

```text
captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl:
family=0x05401d16/0x40aff800 count=1 classes=offer-tail:1
  17:13:04.448/fo79696/ctx223 len=1701 sha=8519d66a
  w10=0x00000640 w14=0x10000000 w1c=0x00082280
  prev_client kind=0x15 body_len=23 suffix=000000c80200000000000000
```

The broader offer-tail corpus pass still finds other offer materializer
families, including `0xaa00408e/0x4ee2bfff` and
`0xac00811c/0x9dc57fff`, but none share Xander's same-target family. This
strengthens the second-layer Xander offer-path signature: the Xander
materializer is not only a generic offer-tail row, it is the only offer-tail
row in the `0x05401d16/0x40aff800` materializer family across current durable
captures. It still does not complete the visible Tower marker/toggle
deliverable, because live local injections have not made the client show the
Xander affordance.

## Addendum: Final Pre-Selector Marker Row Identified

Reproduced the corpus and frame-level selected-account checks:

```sh
python3 tools/analyze_selected_account_offers.py \
  --traffic-root captures/ps3/traffic \
  --focus-suffix 000000c80200000000000000 \
  --family-summary --only-response-class offer-tail --aggregate

python3 tools/analyze_selected_account_state_rows.py \
  --traffic-root captures/ps3/traffic \
  --kind 0x05 --body-len 62 --contains 20000082 \
  --show-next-client --next-client-kind 0x15 --next-client-window 5 \
  --show-words --max-word-offset 0x40 --decode-kind05-lookup \
  --only-nonempty

python3 tools/analyze_selected_account_state_rows.py \
  --traffic-root captures/ps3/traffic \
  --kind 0x05 --body-len 62 --contains 20da0575 \
  --show-next-client --next-client-kind 0x15 --next-client-window 5 \
  --show-words --max-word-offset 0x40 --decode-kind05-lookup \
  --only-nonempty
```

Current result:

- Xander's `0x15/c802` offer selector remains a unique durable offer branch:
  request len `23`, trailer `00010450`, suffix
  `000000c80200000000000000`, followed by `0x0b` materializer frame `79696`.
- The immediate server-side predecessor is selected-account `0x09` kind `0x05`
  len `62` frame `79684` at `17:13:04.261`, sha `bedcd8fe`.
- That row has `body+0x24 = 0x20000082`, decoded as kind-`0x05` descriptor
  index `0x82`; `body+0x28 = 0xc2100000`; `body+0x2c = 0x20da0575`; and tail
  `9418000347e0`.
- There are three durable `0x20000082` rows, all in
  `20260616-161919`. Filtering by `0x20da0575` or tail `9418000347e0`
  isolates only frame `79684`.

Interpretation: the Xander selected-account marker row is now identified
well enough for the tracker: the row that marks the final interaction/offer
affordance is frame `79684`, with descriptor index `0x82` and the final
`0x20da0575`/`9418000347e0` state. The remaining open work is server-side
control: replaying or mutating this state so the client visibly shows the
Tower/vendor affordance on demand.
