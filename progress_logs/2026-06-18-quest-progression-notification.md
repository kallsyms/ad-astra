# 2026-06-18 Quest Progression Notification Surface

## Inputs

- Primary capture:
  `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`
- Primary run log:
  `captures/ps3/traffic/20260616-161919/LOG`
- Tracker:
  `notes/quests-cutscenes-inventory-npc-deliverables.md`

## Work Performed

- Rechecked the `16:27:16` "quest progression (nothing left but the fall)"
  log point with full BAP payloads.
- Decoded the selected-character p4 update at context `24`.
- Scanned the immediately following activity selected-account incident traffic
  for the new quest runtime keys and compact kind.
- Audited the current cleaned server branch for a safe push surface that does
  not reintroduce the reverted exploratory v2 mutation patch.
- Added `tools/extract_bap_push_hex.py` so captured server frames can be
  converted into `-bap-push-hex` entries deterministically.

## Evidence

- At `16:27:17.045`, the client sends generated request token `0x0388`:
  `038889802380007fffffff00`.
- At `16:27:17.073`, the server responds on the main BAP connection with:
  - p0 context `23`, sequence `0x4`, child
    `0x30d274d2/0x200000000ef35ec8` len `19`.
  - p4 context `24`, sequence `0x11`, child mutations:
    - tombstone `0x0eb6ac38/0x60000019d5b1808f`,
    - sparse update `0x0eb6ac38/0x60000019d42416a9` len `15`,
    - new runtime row `0x0eb6ac38/0x60000019d5a40af6` len `155`,
    - selected-character row `0xeb4b8439/0x200000000ef35ec8` len `4670`.
  - generated status `0x0b` for token `0x0388`.
- The new 155-byte runtime row decodes with compact kind `0x98b5` at
  `root.3`, embedded-key match `true`, and residual tail selector
  `0x1b3b`.
- The selected-character row decodes:
  - `root.0.3.0 = 62`;
  - `root.0.3.1[278] = kind 0x98b5, key
    0x60000019d5a40af6, entry.3 = 61`;
  - `root.0.4.2[8] = 8 / 59 / 0xb / 1`;
  - `root.0.4.2[9] = 9 / 6 / 4 / 2`;
  - `root.0.4.2[10] = 10 / 61 / 4`;
  - `root.0.8.1[3] = 2000/2000/2000`;
  - `root.0.8.1[5] = 5210/2000/2000`.
- At `16:27:17.579`, after the p4 mutation, the activity selected-account
  connection sends client kind `0x12` context `445` with body len `217`. That
  body contains compact kind `0x98b5` at body offset `0xcc`, but scans found no
  big- or little-endian occurrence of the new runtime key
  `0x60000019d5a40af6` or the sparse/tombstoned keys.
- At `16:27:18.045`, the server answers that activity report with
  selected-account kind `0x05`, body len `63`. The response does not contain
  the new runtime key or kind.
- The later logged `16:27:40` level-up/upgrade notification aligns with a
  different selected-account kind `0x05`, body len `74`, so do not conflate it
  with the quest-progression p4 mutation.

## Current Interpretation

The server-created quest progression state is the main BAP p4 resource-list
bundle, not an isolated selected-account notification packet. The activity
selected-account kind `0x12` immediately after the p4 update looks like a
client incident/acknowledgement that references the compact kind but not the
runtime row key.

For a live orbit notification test on the cleaned branch, the lowest-risk
server surface is the existing generic push mechanism:

- `-bap-push-mode hex`
- `-bap-push-trigger post-keepalive-N` or `post-generated-ack`
- `-bap-push-hex 0x7b:<resource-list-payload-hex>`

That can send a captured or generated p4 `0x7b` payload without reintroducing
the reverted exploratory fixture/range mutation system. The payload should be
the full progression bundle, not just a minimal selected-reference row, until
live UI proof shows which `root.0.4` and `root.0.8` fields are optional.

The Black Garden second-step demo is still blocked on the same data gap as the
add-quest demo: `0x80aa94b7` is the best package-side support-row candidate,
but the live `0x0eb6ac38` compact kind/body/tail selector for Black Garden has
not been proven.

## Live Push Verification

After reverting the exploratory v2 mutation branch from `main`, I tested the
captured progression bundle through the cleaned branch's existing generic BAP
push path.

The first RPCS3/server run,
`.d1/runlogs/quest-push-20260618-003509/`, used the correct local SignOn
certificate/ELF pair but omitted the retail content-config/base-manifest flags.
The client reached SignOn and then failed on `nightingale`, so this run only
validated that the cleaned EBOOT/server pair started.

The second run, `.d1/runlogs/quest-push-20260618-004130/`, included the content
flags but used `post-keepalive-4` and the older quest-page flow gate. The push
fired before the client reached orbit: server log lines show payload len
`4929`, sha256 prefix `b8ec9752276f1602`, followed by client BAP `0xab` and a
closed session. The final flow screenshot was still at `Verifying Content`, so
this was a timing/gating negative.

For the third run, `.d1/runlogs/quest-push-20260618-004836/`, I tightened both
quest-page flows to wait on the bottom-left `SET DESTINATION` prompt instead of
the older dark bottom-right menu region:

- `tools/input_examples/select_titan_quests_page.yml`
- `tools/input_examples/charselect_titan_quests_page.yml`

Both edited flows dry-run successfully. The live flow reached the Quest page in
orbit before the push; `flow-select-titan-quests/020-screenshot.png` shows the
Quest page with active `A Titan Rises` and `Legend of the Titan` entries.

The server command shape for the successful transport test was:

```sh
PUSH=$(python3 tools/extract_bap_push_hex.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --frame-order 1614 --bare)

.d1/bin/d1-server-current \
  -https-accept-cleartext \
  -cert .d1/certs/capture-local/signon-wildcard.crt \
  -key .d1/certs/capture-local/signon-wildcard.key \
  -signon-retail-content-config \
  -signon-retail-content-base-url http://127.0.0.1:8080/retail/v1 \
  -content-manifest-file captures/ps3/content/cdn-manifest-51273.pb \
  -stun 127.0.0.2:3478,127.0.0.2:3074,127.0.0.2:3075 \
  -lobby-tcp 127.0.0.1:3074 \
  -bap-replay-capture titan-light8 \
  -bap-replay-peer-udp-endpoint none \
  -bap-push-mode hex \
  -bap-push-trigger post-keepalive-45 \
  -bap-push-hex "$PUSH" \
  -bap-trace-jsonl .d1/runlogs/quest-push-20260618-004836/decrypted_bap.jsonl
```

At keepalive 45 the server sent the captured `Nothing Left...` p4 progression
bundle as server-to-client BAP `0x7b`: local frame order `144`, context `61`,
timestamp `00:57:06.066885`, payload len `4929`, sha256 prefix
`b8ec9752276f1602`. The client responded with BAP `0xab` at context `68`
around `00:57:06.353`, then the UI disconnected with `porpoise`;
`.d1/runlogs/quest-push-20260618-004836/022-after-push.png` captures the
error.

This is a useful negative result. The generic encrypted push path works in
orbit on the cleaned branch, but the captured `Nothing Left...` bundle is
state-invalid for the current Titan baseline and does not demonstrate a visible
quest progression notification. The next live notification proof needs a
state-coherent p4 bundle for a quest active on the selected character, or a
proven Black Garden runtime row plus selected-reference slot/metadata values.

## Live State-Coherent Sequence Rewrite

Follow-up run
`.d1/runlogs/quest-push-initial-975b-seq107-20260618/` tested the earlier
captured active-quest progression bundle from frame order `1280` instead of the
later frame-`1614` bundle. This is the first `0x0388` quest update in
`20260616-161919`:

- capture timestamp `16:26:11.623`, server-to-client BAP `0x7b`, context `21`;
- captured p4 sequence `0x0f`;
- tombstones runtime rows `0x60000019d4579597` and
  `0x60000019d45798ec` (`0x975b`, the initial selected active quest);
- updates objective/counter row `0x60000019d42416a9` with tuple
  `4210/1000/1000`;
- creates runtime rows `0x60000019d5b18090` (`0x8dbe`) and
  `0x60000019d5b1808f` (`0x98b4`, tail selector `0x1b33`);
- emits selected-character `0xeb4b8439` with slot `278`, kind `0x98b4`,
  key `0x60000019d5b1808f`, metadata `-,59,-`.

The live replay branch had already loaded p4 sequences `0x102..0x106`, so the
captured sequence `0x0f` was stale. I rewrote only the parent p4 sequence to
`0x107` and pushed the otherwise-captured frame at `post-keepalive-45`.

The server sent local BAP `0x7b` context `60`, trace frame order `144`, payload
len `5630`, sha256 prefix `5d336b12d019b904`. The emitted trace decodes as:

```text
ctx=60 seq=0x107 child=3 key=0x60000019d5b18090 len=155 kind=0x8dbe
ctx=60 seq=0x107 child=4 key=0x60000019d5b1808f len=155 kind=0x98b4 tail16=0x1b33
ctx=60 seq=0x107 selected slot=278 kind=0x98b4 key=0x60000019d5b1808f meta=-,59,-
```

UI proof:

- Before screenshot:
  `.d1/runlogs/quest-push-initial-975b-seq107-20260618/before-seq107-push.png`
  showed Quest page `2/32` with `A Titan Rises / Retrieve Your Ship` and
  `Legend of the Titan / Early Days`.
- After screenshot:
  `.d1/runlogs/quest-push-initial-975b-seq107-20260618/after-seq107-push.png`
  showed Quest page `2/32` with `Nothing Left but the Fall / Talk to Zavala`
  and `Legend of the Titan / Early Days`.
- The client stayed connected through keepalives after the push; the final
  disconnect in the server log coincides with manually stopping RPCS3/server,
  not an immediate `porpoise` rejection.

Conclusion: quest progression is a p4 resource-list update and the client will
apply it live in orbit when the bundle is state-coherent and the parent
resource sequence advances correctly. This closes the generic active-quest
progression proof. It does not close the Black Garden second-step proof because
the Black Garden active runtime row/selected-reference identity is still not
known.

## Repro Commands

- `python3 tools/diff_bap_capture.py timeline captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl --start 16:27:05 --end 16:27:30 --payloads`
- `python3 tools/decode_bap_schema_bits.py --handle 0x80801743 --jsonl captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl --context 24 --child-token 0xeb4b8439 --child-key 0x200000000ef35ec8 --max-depth 8 --array-entry-limit 20`
- `python3 tools/summarize_runtime_rows.py captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl --context 24 --show-hex`
- `python3 tools/extract_bap_push_hex.py captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl --frame-order 1614`
- `python3 tools/extract_bap_push_hex.py captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl --frame-order 1614 --bare`
- `python3 tools/extract_bap_push_hex.py captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl --frame-order 1280 --summary`
- `python3 tools/summarize_runtime_rows.py .d1/runlogs/quest-push-initial-975b-seq107-20260618/decrypted_bap.jsonl --kind 0x975b --kind 0x8dbe --kind 0x98b4 --show-hex`
- `python3 tools/summarize_selected_refs.py .d1/runlogs/quest-push-initial-975b-seq107-20260618/decrypted_bap.jsonl --raw-scan-runtime-keys`
- `uv run tools/rpcs3ctl.py flow tools/input_examples/select_titan_quests_page.yml --dry-run`
