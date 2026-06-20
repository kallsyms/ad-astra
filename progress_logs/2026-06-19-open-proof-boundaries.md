# 2026-06-19 Open Proof Boundary Audit

## Inputs

- Tracker:
  `notes/quests-cutscenes-inventory-npc-deliverables.md`
- Current research addenda:
  `progress_logs/2026-06-18-black-garden-package-runtime.md`
  `progress_logs/2026-06-18-inventory-selected-ref-seen.md`
  `progress_logs/2026-06-19-xander-kind05-static.md`

## Work Performed

- Rechecked the unchecked deliverables after restoring the research branch from
  the main revert work.
- Re-ran the Black Garden package/runtime support joins and parent-family
  bridge checks before this audit. They keep the readable package mapping and
  active selected-character runtime identity split.
- Reviewed the inventory acquisition/selected-reference diagnostics and the
  corpus seen-state scanner. They remain negative for a persistent shimmer bit
  or a hover-only seen-clear request.
- Reviewed the Xander selected-account row replay/mutation sequence and the
  current static kind-`0x05` descriptor findings. They remain a strong
  offer-path classifier, not a visible server toggle.

## Result

No deliverable checkbox was changed in this audit. The remaining open boxes are
not blocked by packet encoding mechanics; they are blocked by missing semantic
bridges:

- Black Garden needs either an active Black Garden capture or a package
  materialization bridge from readable/support rows to the selected-character
  runtime tuple. Direct `0x94b7` and package raw-kind pushes are now redundant
  negatives.
- Inventory shimmer needs a true newly acquired item hover/inspect capture, or
  a live server-side toggle that visibly changes a known item. Existing
  captures only prove acquisition bundles and `0x0193` equip/apply movement.
- Xander/NPC state needs captured-timing replay compatibility, a no-peer Xander
  comparator, or decoded kind-`0x05` descriptor/backing action-vector state.
  Existing row-window and scalar mutation replays were admitted but did not
  drive the visible selector path.

Updated the tracker with an `Open Proof Boundaries` section so the current
proof standard is visible before the long chronological notes.

## Continuation Rerun After Main Revert

After preserving the research WIP and returning `main` to the clean reverted
server baseline, restored the latest stash on
`research/quests-cutscenes-inventory-npc-20260618` and reran the concise proof
checks.

Black Garden/package-runtime reruns:

```sh
python3 tools/analyze_quest_definition_rows.py \
  .d1/quest-analysis .d1/runlogs \
  --tag 0x80a61334 --tag 0x80a61346 --tag 0x80a61769 \
  --tag 0x80a616cb --tag 0x80a5f178 --dedupe-tags \
  --kind-table-row .d1/quest-analysis/merged-index-tags/80a5f178_ref-80801933_type-10_subtype-00.bin \
  --traffic-root captures/ps3/traffic \
  --traffic-kind-min 0x8bf0 --traffic-kind-max 0x9900 \
  --target-u16 0x01da --target-u16 0x188f --target-u16 0x1d4c \
  --target-u16 0x94b7 --target-u16 0x98d4 \
  --target-u16 0x98ba --target-u16 0x98c1 --target-u16 0x98f3

python3 tools/analyze_quest_support_mapping.py \
  --traffic-root captures/ps3/traffic \
  --pkg-row-dir .d1/quest-analysis/active-parent-sameref-child-support-20260619 \
  --pkg-row-dir .d1/quest-analysis/black-garden-94a3-child-rows-20260618 \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80aa-20260619 \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80801b37-20260619 \
  --candidate-kind 0x94b7 --candidate-kind 0x98d4 \
  --candidate-kind 0x98ba --candidate-kind 0x98c1 --candidate-kind 0x98f3 \
  --kind-min 0x9400 --kind-max 0x9900 --length 155
```

Result:

- `0x80a616cb/ref=0x80803484` still resolves to title hash
  `0x8639835c = The Black Garden`.
- Black Garden definition rows `0x80a61334`, `0x80a61346`, and `0x80a61769`
  still map through the active kind table to raw kinds `0x8bf7`, `0x8c09`,
  and `0x9016`, all with zero selected refs and zero runtime rows.
- `0x94b7` still has only package support
  `0x80aa94b7/ref=0x80801b4c/len=0x25a/w0c=w70=0x01da/tail_candidate=0x188f`
  and no selected/runtime evidence.
- Observed active controls such as `0x98ba`, `0x98c1`, and `0x98f3` still
  retain selected refs/runtime rows and flat-parent `0x80aa9895` membership.
  `0x98d4` has flat-parent support membership but still no durable selected
  ref/runtime row.

Inventory rerun:

```sh
python3 tools/find_inventory_seen_candidates.py \
  captures/ps3/traffic --suspicious-only --token-summary
```

Result: across the 22 durable decrypted BAP captures, the scanner found
`created_selected=24`, `with_later_client_key_hits=10`, `suspicious=0`.
Generated-token totals in the item-family neighborhood remain
`0x0192=3`, `0x0193=17`, `0x0194=0`, and `0x0195=7` for this concise token
set. This continues to rule out a durable-corpus key-bearing hover/inspect
seen-clear packet.

Xander rerun:

```sh
python3 tools/analyze_xander_offer_state_delta.py \
  --traffic-root captures/ps3/traffic --only-focuses
```

Result: the durable corpus still has exactly one Xander `0x15/c802` selector,
in `captures/ps3/traffic/20260616-161919`, preceded by frame `79684` kind
`0x05`/len `62` (`sha=bedcd8fe`) and followed by the `1701`-byte offer-tail
materializer frame `79696` (`sha=8519d66a`). This keeps the NPC evidence as a
strong offer-path signature rather than a visible server-side toggle.

## Selected-Ref Corpus Scan Tightening

Added directory/multi-input support and `--only-hits` to
`tools/summarize_selected_refs.py` so selected-character ref scans can be
rerun over durable capture roots without printing every zero-hit selected row.

Verification:

```sh
python3 -m py_compile tools/summarize_selected_refs.py

python3 tools/summarize_selected_refs.py \
  captures/ps3/traffic \
  --kind 0x94b7 --kind 0x94b8 --kind 0x98b9 --kind 0x98d4 \
  --kind 0x98ba --kind 0x98c1 --kind 0x98f3 \
  --raw-scan-runtime-keys --only-hits

python3 tools/summarize_selected_refs.py \
  captures/ps3/traffic \
  --kind 0x8bf7 --kind 0x8c09 --kind 0x9016 \
  --kind 0x9270 --kind 0x9271 --kind 0x9272 \
  --kind 0x92c6 --kind 0x92c7 --kind 0x92c8 \
  --raw-scan-runtime-keys --only-hits
```

Result:

- The bridge/control scan only prints observed active controls:
  `0x98c1`, `0x98f3`, `0x98b9`, and `0x98ba` in
  `20260616-161919`, plus the later full-snapshot `0x98ba`, `0x98c1`,
  and `0x98f3` hits in `20260616-172247`.
- The Black Garden package/support candidates `0x94b7`, `0x94b8`, and
  `0x98d4` produce no selected-ref hits.
- The Black Garden definition/kind-table raw candidates `0x8bf7`,
  `0x8c09`, `0x9016`, `0x9270..0x9272`, and `0x92c6..0x92c8` also
  produce no selected-ref hits.

This makes the selected-reference absence directly reproducible from the
tracked capture root and keeps the Black Garden active runtime identity open.

## Clean Boot ELF And Stable Main Baseline Check

Rechecked the installed RPCS3 boot ELF after the exploratory server branch was
preserved in the research worktree and `main` was returned to the clean
reverted server baseline.

Commands:

```sh
shasum -a 256 "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"
python3 tools/analyze_item_action_dispatch.py --dump-table-cases
git -C /Users/nickgregory/dev/d1 status --short --branch
```

Result:

- The installed boot file hashes to
  `81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`,
  and `tools/analyze_item_action_dispatch.py` reports
  `ok: sha256 matches current default RPCS3 boot ELF`.
- The inventory/item-action static anchors still match the clean boot ELF:
  token loads, item action jump table entries, wrapper callsites,
  `cui::c_investment_item_widget` presentation helper anchors, and the
  `+0x50d0` local status-byte checks all verify.
- The extracted local analysis ELF
  `.d1/ps3-capture/EBOOT.1.24.elf` has a different hash, but it is not the
  installed boot file used by RPCS3.
- Root `main` is clean and remains at the reverted baseline:
  `## main...origin/main [ahead 3]`.

Interpretation: current instability should be treated as server/replay state
or emulator runtime behavior first. The booted game ELF is not showing the
accidental patch/modification signature that would explain freezes by itself.

## Clean Main No-Peer Tower Comparator Attempt

Ran a live no-peer Tower launch comparator using the clean reverted `main`
server binary while keeping the research wrapper only for orchestration
features that `main` does not yet have, especially `--stun-listen-ip`.

Server setup:

```sh
go build -o /Users/nickgregory/dev/d1/.d1/bin/d1-server-clean-main-20260619 ./cmd/d1-server

python3 /Users/nickgregory/dev/d1/.d1/research-quests-worktree/tools/ps3_custom_server_capture.py \
  --listen-ip 127.0.0.1 \
  --stun-listen-ip 127.0.0.2 \
  --out-dir /Users/nickgregory/dev/d1/.d1/runlogs/xander-nopeer-clean-comparator-20260619 \
  --no-timestamped-out-dir \
  --dns-port 1053 \
  --no-tcpdump \
  --server-bin /Users/nickgregory/dev/d1/.d1/bin/d1-server-clean-main-20260619 \
  --no-rebuild-server \
  --http-port 8080 \
  --https-port 8443 \
  --lobby-port 3074 \
  --bap-port 7501 \
  --activity-port 30001 \
  --replay-capture tower-solo-gold \
  --peer-udp-endpoint none \
  --activity-state-udp-endpoint none
```

Input/script notes:

- `uv run tools/rpcs3ctl.py flow
  tools/input_examples/select_titan_launch_tower.yml` reached character
  select but hung at the cursor-click stage.
- `uv run tools/rpcs3ctl.py flow
  tools/input_examples/from_charselect_titan_tower_launch_panel.yml` completed
  from character select and started the Tower launch from the launch panel.

Result:

- RPCS3 booted the installed clean `EBOOT.BIN` already verified above; no
  diagnostic ELF was used.
- Main BAP connected on `127.0.0.1:59364`.
- The launch path emitted the expected application-wrapper on main BAP:
  server message `0x11(application-wrapper)` at context `72`, with the
  activity endpoint rewritten to `127.0.0.1:30001`.
- Activity BAP then connected on `127.0.0.1:59410` using replay connection
  index `1` and terminal mode `minimal-poll-post15-state`.
- Activity selected-account replay advanced through contexts `4..12`, but
  the client disconnected after deferring context `12` kind `0x0e`.
- Screenshots
  `.d1/runlogs/xander-nopeer-clean-comparator-20260619/post-launch-30s.png`
  and `final-current.png` both show the client error code `porpoise`.

Interpretation: this is a useful clean-main negative, not a Tower/Xander proof.
It rules out the broad exploratory research server patch as the direct cause of
this specific post-launch failure, because the clean reverted server binary can
still reproduce the early activity selected-account disconnect. It also proves
the root input flow can reach Tower launch and activity BAP on clean main, but
the run does not reach stable Tower and does not exercise Xander. The NPC
visible-toggle deliverable remains open. The next useful branch is either
restoring the known Tower compatibility mode on top of the clean binary surface
or fixing the clean activity selected-account context-`12` disconnect.

## Clean Main Compatibility-Flags Tower Retry

Ran a second live Tower launch comparator using the same clean reverted
`main` server surface plus the selected-account compatibility profile that was
useful in prior Tower work. The research wrapper still only provided
orchestration and profile flag wiring; the server binary was rebuilt from root
`main`.

Server setup:

```sh
go build -o /Users/nickgregory/dev/d1/.d1/bin/d1-server-clean-main-compat-20260619 ./cmd/d1-server

python3 /Users/nickgregory/dev/d1/.d1/research-quests-worktree/tools/ps3_custom_server_capture.py \
  --listen-ip 127.0.0.1 \
  --stun-listen-ip 127.0.0.2 \
  --out-dir /Users/nickgregory/dev/d1/.d1/runlogs/xander-nopeer-clean-compatflags-20260619 \
  --no-timestamped-out-dir \
  --dns-port 1053 \
  --no-tcpdump \
  --server-bin /Users/nickgregory/dev/d1/.d1/bin/d1-server-clean-main-compat-20260619 \
  --no-rebuild-server \
  --http-port 8080 \
  --https-port 8443 \
  --lobby-port 3074 \
  --bap-port 7501 \
  --activity-port 30001 \
  --replay-capture tower-solo-gold \
  --peer-udp-endpoint none \
  --activity-state-udp-endpoint none \
  --compat-profile tower-20260605-flags
```

Input/script notes:

- `select_titan_launch_tower.yml` again reached character select but hung at
  the cursor wait/click stage.
- `from_charselect_titan_tower_launch_panel.yml` completed but returned to
  orbit with `SET DESTINATION` highlighted instead of the Tower launch panel.
- Manual remote-pad input then moved the orbit reticle to `SET DESTINATION`,
  opened the Director, selected the already highlighted Tower node, moved to
  `LAUNCH`, and pressed Cross from the visible hover state.

Result:

- RPCS3 still booted the installed clean `EBOOT.BIN`; no diagnostic ELF was
  used.
- Main BAP connected on `127.0.0.1:59533`; the replay profile printed
  `selected_account_allow_post_2f_poll_continuation=true`,
  `selected_account_allow_post_25_poll_continuation=true`,
  `selected_account_post_25_poll_status_only=true`,
  `selected_account_probe_mode=defer`, and captured-server-port policy.
- The UI path reached the Tower panel and launched. Checkpoints:
  `.d1/runlogs/xander-nopeer-clean-compatflags-20260619/manual-director-after-cross3.png`,
  `manual-tower-panel-after-select.png`, and `manual-launch-hover-1.png`.
- This profile did not emit an `application-wrapper` and did not open an
  activity BAP connection. The only BAP connection stayed on
  `127.0.0.1:59533`.
- After launch, the client sent `0x12` at context `174`, then a large `0xab`
  at context `175`. The server deferred that `0xab`, the client disconnected
  five seconds later, and
  `.d1/runlogs/xander-nopeer-clean-compatflags-20260619/manual-post-launch-20s.png`
  shows `porpoise`.

Interpretation: the compatibility flags change the failure boundary compared
with the no-profile run, but they still do not produce stable Tower or a
no-peer Xander comparator. This remains negative evidence for the current
clean-main live surface, not proof of any NPC visible-toggle state. The next
server-side question is why the compatibility profile remains on main BAP and
defers the post-launch `0xab` instead of producing the captured
`application-wrapper`/activity handoff.

## Xander Kind-0x05 Global Descriptor Rerun

Re-ran the Xander `sensor_auth_update` descriptor scan over the durable
capture root with the current ELF table decoder:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  --traffic-root captures/ps3/traffic \
  --kind 0x05 --body-len 62 \
  --summary-only --global-summary --decode-kind05-lookup \
  --elf .d1/ps3-capture/EBOOT.1.24.elf \
  --summary-word-offset 0x08 --summary-word-offset 0x24 \
  --summary-word-offset 0x28 --summary-word-offset 0x2c

python3 tools/analyze_selected_account_state_rows.py \
  --traffic-root captures/ps3/traffic \
  --kind 0x05 --body-len 62 --contains 20000082 \
  --show-words --decode-kind05-lookup \
  --elf .d1/ps3-capture/EBOOT.1.24.elf \
  --show-next-client --next-client-window 3 --next-client-kind 0x15 \
  --only-nonempty

python3 tools/analyze_selected_account_state_rows.py \
  --traffic-root captures/ps3/traffic \
  --kind 0x05 --body-len 62 --contains 2000008a \
  --show-words --decode-kind05-lookup \
  --elf .d1/ps3-capture/EBOOT.1.24.elf \
  --show-next-client --next-client-window 3 --next-client-kind 0x15 \
  --only-nonempty
```

Result:

- Across 22 durable decrypted BAP captures, there are 83 selected-account
  server `sensor_auth_update` rows with body len `62`.
- `body+0x24 = 0x20000082` appears only three times, all in
  `captures/ps3/traffic/20260616-161919` before the Xander interaction. The
  decoder resolves all three as table index `0x82`, first descriptor pair
  `0x00e3e54c/0x01891798`, schema field `actions`.
- The final two `0x20000082` rows are the tight pre-offer sequence:
  frame `79542` leads to an ordinary `0x0f` poll and then, 2225.2 ms later,
  the unique long `0x15/c802` selector; frame `79684` leads to the same
  `0x15/c802` selector 25.2 ms later.
- `body+0x24 = 0x2000008a` appears once, the post-accept same-spine control
  frame `84406`, resolving to index `0x8a` and byte-comparator descriptor
  pair `0x00e3ce00/0x01891798`.

This strengthens the Xander row classifier but does not prove a visible
server-side toggle. The remaining gap is still branch reachability or the
backing action-vector state consumed by the `actions` descriptor, not another
isolated `+0x24` mutation.

## Xander Comparator/Packed-Wire Boundary

Traced the Xander `0x82` comparator helper and added
`--decode-action-vector-wire` to
`tools/analyze_selected_account_state_rows.py`.

Commands:

```sh
r2 -q -a ppc -b 64 -e cfg.bigendian=true -e scr.color=false \
  -c 'pd 160 @ 0x00e3e318' -c q .d1/ps3-capture/EBOOT.1.24.elf

r2 -q -a ppc -b 64 -e cfg.bigendian=true -e scr.color=false \
  -c 'pd 80 @ 0x00253a94' \
  -c 'pd 80 @ 0x002539c8' \
  -c 'pd 80 @ 0x00253a60' \
  -c 'pd 100 @ 0x00277fd4' \
  -c q .d1/ps3-capture/EBOOT.1.24.elf

python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind 0x05 --body-len 62 \
  --frame-order 79358 --frame-order 79542 --frame-order 79684 \
  --decode-kind05-lookup --decode-action-vector-wire \
  --elf .d1/ps3-capture/EBOOT.1.24.elf \
  --show-next-client --next-client-window 3 \
  --show-words --max-word-offset 0x40

python3 tools/analyze_selected_account_state_rows.py \
  --traffic-root captures/ps3/traffic \
  --any-kind \
  --lookup-low 0x82 --lookup-low 0x8a --lookup-low 0x2a4 \
  --global-summary --summary-word-offset 0x24 \
  --decode-kind05-lookup --decode-action-vector-wire \
  --elf .d1/ps3-capture/EBOOT.1.24.elf
```

Result:

- `0x00e3e318` compares decoded action objects. It compares a leading byte,
  calls `0x00289e7c` on object `+0x02`, then resolves a nested descriptor and
  compares substate at object `+0x10`.
- The generated object is fed by helpers that copy live object `+0x54/+0x56`,
  extract bit 1 of `+0x58`, and build the nested vector descriptor. These are
  decoded action-object offsets, not selected-account wire offsets.
- The three Xander `0x20000082` rows still form a useful packed-wire ramp:
  `wire_b0_hi2=1/2/3`, `wire_b2d_hi=0xb/0xc/0xd`, and final payload
  `c210000020da0575fc810800000000029418000347e0` before `0x15/c802`.

This keeps the Xander proof boundary tight: the raw row bytes after
`body+0x24` are packed selector payload, while the visible branch depends on
decoded backing `actions.vectorConversion` state. Prior admitted live
mutations already copied those final raw payload words and failed to produce
the visible Xander selector, so the remaining proof should not be another
unchanged suffix replay.

## Inventory Item-Action Static Boundary Rerun

Re-ran the item-action dispatcher analyzer against the currently installed
RPCS3 boot EBOOT:

```sh
python3 -m py_compile tools/analyze_item_action_dispatch.py tools/find_inventory_seen_candidates.py
python3 tools/analyze_item_action_dispatch.py
```

Result:

- The installed boot EBOOT hash is
  `81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`,
  matching the analyzer's expected current v1.24 RPCS3 ELF.
- The dispatcher string at `0x0133ec0c` is still
  `cui::c_item_progression_reward_item_container`.
- Action code `5` still branches to the observed `0x0193` wrapper, and has an
  extra caller outside the table at `0x007755d4`.
- Action code `6` still branches to the adjacent `0x0194` wrapper, but
  `0x0194` has no caller outside the action table.
- Normalized wrapper grouping still places `0x0193` and `0x0194` together:
  both stage the same u64 runtime-key argument shape.
- Nearby investment/loot UI state tables decode as local byte enum/display
  stores, not generated request builders.

Interpretation: this keeps `0x0194` as a real item-key action branch with a
likely `0x0194 <runtime-key> 00` request shape, but it is still unobserved in
durable captures and lacks an ordinary hover/inspect caller. It is therefore a
boundary on the static lead, not a positive shimmer/seen-bit proof.

## Black Garden Support-Bridge Genericity Check

Rechecked the current extracted-row bridge from Black Garden package support
row `0x80aa94b7` into the active `0x80801b37` support band. The known bridge
still exists through rows such as `0x80aa94b8`, `0x80aac83d`,
`0x80aaa050/0x80aaa06b`, and `0x80aad7e5/0x80aad7e6`, but the bridge rows look
generic rather than uniquely Black Garden.

Commands:

```sh
python3 tools/analyze_quest_support_children.py \
  .d1/quest-analysis .d1/runlogs \
  --kind 0xa050 --kind 0xa06b --kind 0x94b8 --kind 0x94b7 \
  --kind 0x98b9 --kind 0x98d4 \
  --anchor 0x80aac83d --anchor 0x80aad7e5 \
  --anchor 0x80aad7e6 --anchor 0x80aa94b7 \
  --depth 1

python3 tools/analyze_quest_support_mapping.py \
  --traffic-root captures/ps3/traffic \
  --kind 0xa050 --kind 0xa06b \
  --kind 0x94b7 --kind 0x94b8 --kind 0x98b9 --kind 0x98d4 \
  --kind 0x98ba --kind 0x98c1 --kind 0x98f3 \
  --pkg-row-dir .d1/quest-analysis --pkg-row-dir .d1/runlogs \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618 \
  --parent-row-dir .d1/quest-analysis/support-parent-tables-20260618-more \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80aa-20260619 \
  --parent-row-dir .d1/quest-analysis/active-parent-sameref-80801b37-20260619

python3 tools/analyze_pkg_record_runtime_links.py \
  .d1/quest-analysis/support-parent-tables-20260618 \
  .d1/quest-analysis/support-parent-tables-20260618-more \
  --traffic-root captures/ps3/traffic \
  --target-tag 0x80aa94b7 --target-tag 0x80aa94b8 \
  --target-tag 0x80aa98b9 --target-tag 0x80aa98d4 \
  --target-tag 0x80aaa050 --target-tag 0x80aaa06b \
  --ignore-small-word-max 0xff --max-rows 3

python3 tools/scan_pkg_row_refs.py \
  .d1/quest-analysis .d1/runlogs \
  --target 0x80aac83d --target 0x80aad7e5 --target 0x80aad7e6 \
  --target 0x80aaa050 --target 0x80aaa06b \
  --target 0x80aa94b8 --target 0x80aa94b7 --max-offsets 200 |
  rg -o '0x80aac83d|0x80aad7e5|0x80aad7e6|0x80aaa050|0x80aaa06b|0x80aa94b8|0x80aa94b7' |
  sort | uniq -c
```

Result:

- `0x80aa94b7` still has only the package-local Black Garden support row:
  `ref=0x80801b4c`, length `0x25a`, `w0c=w70=0x01da`,
  tail candidate `0x188f`, and no durable selected/runtime rows.
- `0x80aa94b8` also has no durable selected/runtime rows. It references
  shared child `0x80aac83d` at `+0x60`.
- The active-band siblings `0x80aaa050` and `0x80aaa06b` are ordinary
  `0x80801b4c` support rows that reference shared `0x80aac83d` at `+0x64`
  and shared tiny children `0x80aad7e5/0x80aad7e6` at `+0x1c`; neither low-word
  `0xa050` nor `0xa06b` appears as a durable selected/runtime quest row.
- `0x80aa98b9`, `0x80aa98ba`, `0x80aa98c1`, and `0x80aa98f3` remain the only
  active evidence in this bridge neighborhood. `0x98d4` remains support-only
  in durable captures.
- The shared-row count from the scan is broad: `0x80aac83d` appears in `83`
  hit lines, and `0x80aad7e5`/`0x80aad7e6` appear in `42` each.

Interpretation: the graph path from `0x80aa94b7` into the active support band
is a broad package support-family relation. It does not expose a unique
Black-Garden-to-runtime materializer and does not justify another direct
`0x94b7`, `0x94b8`, `0x98d4`, `0xa050`, or `0xa06b` selected/runtime push
without a new semantic bridge or an active Black Garden capture.

## Main Revert And Boot ELF Stability Check

After the suspected bad server patch was preserved on an exploratory branch,
checked the current branch layout, RPCS3 discovery/status, and installed boot
target without starting or stopping the emulator.

Commands:

```sh
git branch --list main exploratory/bad-server-patch-snapshot-20260619 \
  research/quests-cutscenes-inventory-npc-20260618
git log --oneline --decorate -5 main
git log --oneline --decorate -3 exploratory/bad-server-patch-snapshot-20260619
python3 tools/rpcs3ctl.py discover
python3 tools/rpcs3ctl.py status
shasum -a 256 \
  "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN" \
  "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf" \
  "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.ca.manifestsig.netctl.8443signon.elf" \
  "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.elf"
```

Result:

- `main` points at commit `684ff92 Revert "WIP v2 destination research"`.
- The exploratory snapshot branch
  `exploratory/bad-server-patch-snapshot-20260619` points at research commit
  `7f25fa2 Record Black Garden 98d4 candidate constraints`.
- RPCS3 discovery reports the default Destiny target as
  `NPUB31202/USRDIR/EBOOT.BIN`.
- Final `tools/rpcs3ctl.py status` reports no RPCS3 process, no tracked PID,
  and PINE error `RPCS3 is not running`.
- Installed `EBOOT.BIN` hash is
  `81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`, byte
  identical to `EBOOT.1.24.signon8443.signedmanifest.elf`.
- `EBOOT.BIN` differs from the netctl/local-bootstrap patched family; the
  checked `EBOOT.1.24.ca.manifestsig.netctl.8443signon.elf` hash is
  `57b0afe3962325e9a7a132b6f8fde878d3962ad8e38936b5293b58548b0295a0`.
- The skill-noted marker-free `EBOOT.d1serverbase.elf` name is not present in
  this install, so the concrete baseline here is the installed
  `EBOOT.BIN`/`EBOOT.1.24.signon8443.signedmanifest.elf` pair.

Interpretation: the current default boot target is not one of the diagnostic
marker EBOOTs or the netctl/local-bootstrap variants, and no runtime RPCS3/PINE
state is active. The emulator binary itself is still the repo's expected custom
RPCS3 build from `.d1/rpcs3-src`, per the workspace setup; this check did not
silently switch to stock RPCS3.

## Post-Revert Live Surface Audit

Rechecked the currently available live mutation surfaces before starting a new
RPCS3 run.

Commands:

```sh
sed -n '1,240p' tools/mutate_selected_account_push.py
sed -n '1,340p' internal/bap/inventory_acquisition.go
sed -n '1,420p' internal/bap/quest_black_garden.go
sed -n '2790,2885p' internal/bap/server.go
python3 tools/rpcs3ctl.py discover
python3 tools/rpcs3ctl.py status
python3 tools/rpcs3ctl.py pad caps
```

Result:

- The current branch still has the narrow push modes
  `black-garden-quest-diagnostic`, `inventory-acquisition-diagnostic`,
  `inventory-acquisition-meta3-diagnostic`, and
  `inventory-gear-acquisition-diagnostic`.
- The broad v2 resource/range/list mutation hook remains absent after the main
  revert. Anything live now must use one of the narrow diagnostic modes or raw
  `--bap-push-hex`.
- RPCS3 was not running. `discover` pointed at the expected custom RPCS3 build
  and default Destiny install, `status` reported no process/tracked PID, and
  `pad caps` failed with connection refused because there was no PINE server.
- The Xander three-row pre-selector burst (`79358`, `79542`, `79684`) and the
  larger simple row-window/suffix injections have already been packet-admitted
  as negatives in earlier runlogs. Starting RPCS3 now to repeat those shapes
  would not produce a new proof boundary.

Interpretation: no live proof run was started from this audit. The useful next
live Xander path is captured-timing compatibility or an injection built from a
newly decoded `actions.vectorConversion` backing state, not another unchanged
selected-account row-window replay. The useful next inventory/Black Garden
paths likewise need new semantic data before another server push is worth
running.

## Narrow Push Delay List For Captured-Timing Probes

Added a small scheduler option for the next Xander captured-timing experiment:

- `d1-server -bap-push-delays <durations>` accepts comma-separated Go duration
  values used before push 2, push 3, and so on within a burst.
- Existing `-bap-push-delay` remains the fallback for unlisted later pushes and
  is unchanged for callers that do not pass the new flag.
- `tools/ps3_custom_server_capture.py --bap-push-delays ...` forwards the
  option to `d1-server`.
- The documented Xander three-row burst can now use
  `--bap-push-delays 2903ms,2200ms` to match the captured spacing from frame
  `79358` to `79542` to `79684`.

Verification:

```sh
gofmt -w internal/bap/server.go internal/bap/server_test.go cmd/d1-server/main.go
python3 -m py_compile tools/ps3_custom_server_capture.py
go test ./internal/bap -run 'TestParsePushDelayList|TestPushDelayBeforeIndexUsesListThenFallback|TestPushCadenceChunk|TestKnownPushModesAreBuildableAndDiscoverable|TestBuildHexPushModeComposesBuiltInsAndRawEntries' -count=1
go test ./...
```

Interpretation: this does not check the Xander visible-toggle box by itself.
It only removes a tooling gap for the next low-risk live run: the server can
now send the existing admitted three-row packet sequence with captured row
spacing, without restoring the broad reverted mutation hook.

## Black Garden Graph Provenance Rerun

Added `--show-paths` to `tools/analyze_pkg_row_graph.py` so indirect package
graph claims can name the exact extracted row files used by each hop.

Commands:

```sh
python3 -m py_compile tools/analyze_pkg_row_graph.py

python3 tools/analyze_pkg_row_graph.py \
  .d1/quest-analysis .d1/runlogs \
  --undirected --source 0x80aa94b7 \
  --target 0x80aa9895 --target 0x80aa98b9 \
  --target 0x80aa98d4 --target 0x80aa98ba \
  --target 0x80aa98c1 --target 0x80aa98f3 \
  --max-depth 8 --max-paths 2 --show-reachable-targets --show-paths

python3 tools/analyze_pkg_row_graph.py \
  .d1/quest-analysis .d1/runlogs \
  --source 0x80aa94b7 \
  --target 0x80aa9895 --target 0x80aa98b9 \
  --target 0x80aa98d4 --target 0x80aa98ba \
  --target 0x80aa98c1 --target 0x80aa98f3 \
  --max-depth 8 --max-paths 2 --show-reachable-targets --show-paths

python3 tools/analyze_pkg_row_graph.py \
  .d1/quest-analysis \
  --undirected --source 0x80aa94b7 \
  --target 0x80aa9895 --target 0x80aa98b9 \
  --target 0x80aa98d4 --target 0x80aa98ba \
  --target 0x80aa98c1 --target 0x80aa98f3 \
  --max-depth 8 --max-paths 2 --show-reachable-targets --show-paths
```

Results:

- The broad combined graph has `5337` rows. Directed reachability from
  `0x80aa94b7` to active support/parent targets is still zero through depth
  `8`.
- The same combined graph in undirected mode reproduces the old broad bridge,
  but the first two shortest paths both rely on reverse edges and ignored
  `.d1/runlogs` rows:
  `0x80aa94b7 -> reverse 0x80aa94a3 -> 0x80aa94b8 ->
  0x80aac83d -> reverse 0x80aaa050/0x80aaa06b ->
  0x80aad7e5/0x80aad7e6 -> reverse 0x80aa98b9/0x80aa98d4`.
  The provenance includes
  `.d1/runlogs/black-garden-jade-package-20260618/rows-merged`,
  `.d1/runlogs/black-garden-family-scan-20260619/8e07-children`, and
  `.d1/runlogs/destination-unlock/pkg-extract-98-family-children-20260617`.
- The curated `.d1/quest-analysis` graph has `3094` rows and still has zero
  undirected paths/reachable active targets through depth `8`.

Interpretation: this weakens the old graph bridge as runtime proof. It is
only a broad undirected support-neighborhood relationship, not a directed
package materialization path and not durable evidence for a Black Garden
selected-character tuple. No Black Garden checkbox should be checked from this
rerun.
