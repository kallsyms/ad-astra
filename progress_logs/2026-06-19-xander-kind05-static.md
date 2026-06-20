# 2026-06-19 Xander Kind-0x05 Descriptor Static Check

## Inputs

- Tracker:
  `notes/quests-cutscenes-inventory-npc-deliverables.md`
- Primary capture:
  `captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl`
- Current clean v1.24 ELF used for static lookup:
  `.d1/ps3-capture/EBOOT.1.24.elf`

## Work Performed

- Re-ran the selected-account kind-`0x05` Xander window analysis with static
  table lookup enabled.
- Dumped the current-ELF pointer-table region around the pre-offer
  `body+0x24` index `0x82` and the post-accept index `0x8a`.
- Disassembled the first descriptor/comparator functions for the relevant
  table entries with radare2 color disabled.

## Evidence

Focused Xander state rows:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind 0x05 --body-len 62 \
  --start 17:12:56.0 --end 17:14:23.0 \
  --show-words --diff-by-offset --decode-kind05-lookup \
  --elf .d1/ps3-capture/EBOOT.1.24.elf
```

Key result:

- Pre-offer rows `79358`, `79542`, and `79684` carry
  `body+0x24 = 0x20000082`, which decodes to group `0`, index `0x82`,
  table slot `0x01898370 -> 0x01850ee0`.
- Post-accept same-spine row `84406` carries
  `body+0x24 = 0x2000008a`, which decodes to group `0`, index `0x8a`,
  table slot `0x01898390 -> 0x01850f20`.
- The immediate pre-offer row `79684` is still the strongest timing candidate:
  the unique long `0x15/c802` selector follows 25.2 ms later.

Static pointer-table dump:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  --elf .d1/ps3-capture/EBOOT.1.24.elf \
  --dump-kind05-static-range 0x70:0x95
```

Relevant rows:

```text
index=0x82 entry_va=0x01898370 ptr=0x01850ee0 first_entry=0x00e3e54c/0x01891798
index=0x83 entry_va=0x01898374 ptr=0x01850ee8 first_entry=0x00e3e62c/0x01891798
index=0x8a entry_va=0x01898390 ptr=0x01850f20 first_entry=0x00e3ce00/0x01891798
index=0x8b entry_va=0x01898394 ptr=0x01850f28 first_entry=0x00e3ce1c/0x01891798
index=0x8c entry_va=0x01898398 ptr=0x01850f30 first_entry=0x00e3ce40/0x01891798
```

Descriptor/comparator disassembly:

```sh
r2 -q -a ppc -b 64 -e cfg.bigendian=true -e scr.color=false \
  -c 'pd 36 @ 0x00e3e54c' -c q .d1/ps3-capture/EBOOT.1.24.elf
r2 -q -a ppc -b 64 -e cfg.bigendian=true -e scr.color=false \
  -c 'pd 36 @ 0x00e3e62c' -c q .d1/ps3-capture/EBOOT.1.24.elf
r2 -q -a ppc -b 64 -e cfg.bigendian=true -e scr.color=false \
  -c 'pd 28 @ 0x00e3ce00' -c q .d1/ps3-capture/EBOOT.1.24.elf
```

The pre-offer index `0x82` first-entry routine at `0x00e3e54c` is not a plain
byte/word comparator. Its early setup builds a descriptor-like buffer with
embedded immediate `0x1f4`:

```text
0x00e3e55c li r5, -2
0x00e3e568 li r6, 0x1f4
0x00e3e57c rlwimi r4, r6, 4, 0xe, 0x1b
0x00e3e5b0 addic r3, r1, 0x78
0x00e3e5b8 li r5, 0x40
0x00e3e5bc bl 0x9a746c
```

The adjacent index `0x83` routine at `0x00e3e62c` has the same shape with
immediate `0x800` and a larger zeroed temporary:

```text
0x00e3e648 li r6, 0x800
0x00e3e65c rlwimi r4, r6, 4, 0xe, 0x1b
0x00e3e690 addic r3, r1, 0x78
0x00e3e698 li r5, 0x100
0x00e3e69c bl 0x9a746c
```

By contrast, post-accept index `0x8a` points into the simple comparator run.
`0x00e3ce00` compares two unsigned bytes at the supplied pointers and returns
a boolean-like result; `0x00e3ce1c` is the signed-byte variant and
`0x00e3ce40` is the signed-halfword variant.

```text
0x00e3ce00 lbz r3, 0(r3)
0x00e3ce04 lbz r4, 0(r4)
0x00e3ce08 subfc r3, r4, r3
0x00e3ce0c cntlzw r3, r3
0x00e3ce14 xori r3, r3, 1
0x00e3ce18 blr
```

## Interpretation

`body+0x24` on selected-account kind `0x05` is better described as a
descriptor/comparator index than as a direct NPC quest-marker bit. The
pre-Xander `index=0x82` branch selects a custom descriptor routine with
immediate `0x1f4`; the post-accept ordinary branch selects a byte-comparator
routine family at `index=0x8a`. This explains why the one-word live
`0x8a -> 0x82` mutation was accepted but did not by itself make the client
choose the `0x15/c802` Xander offer selector: it changes the descriptor class
without reconstructing the selected-account state machine inputs that feed that
descriptor.

The next useful NPC path is not another isolated `body+0x24` flip. It should
either follow the custom descriptor routine inputs for index `0x82`, improve
captured-timing replay enough to reach the real Xander selected-account branch,
or capture another NPC affordance transition with the same static decoder in
hand.

## Addendum: Offer-Tail Uniqueness And 17:16 Check

I rechecked the Tower selected-account offer branches around Xander and the
later run-log note that a quest appeared from Ikora after Zavala/Titan upgrade
activity.

Commands:

```sh
python3 tools/analyze_selected_account_offers.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:10:00 --end 17:18:45 \
  --table --only-response-class offer-tail \
  --focus-suffix 000000c80200000000000000

python3 tools/analyze_xander_offer_state_delta.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --same-class-report --same-class-next-window 0.5

python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind 0x06 --start 17:15:30 --end 17:17:00 \
  --show-words --show-next-client --next-client-window 0.5

python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind 0x07 --start 17:15:30 --end 17:17:00 \
  --show-words --show-next-client --next-client-window 0.5
```

Result:

- The focused Tower window has exactly one `offer-tail` branch. It is the
  known Xander request at `17:13:04.286`, frame `79687`, body suffix
  `000000c80200000000000000`, previous kind-`0x05` state row
  frame `79684`/sha `bedcd8fe`, and materializer frame `79696`/sha
  `8519d66a`.
- The same-shape comparison remains two rows: frame `79542` leads 24.5 ms
  later to an ordinary `0x0f` poll, while frame `79684` leads 25.2 ms later
  to the long `0x15/c802` selector.
- The later `17:15:30..17:17:00` selected-account window has zero server
  `sensor_sense_update` (`0x06`) rows and zero server `sensor_message`
  (`0x07`) rows.

Interpretation: this strengthens the claim that the visible Xander path is a
selected-account `sensor_auth_update` state transition that makes the client
derive the `0x15/c802` offer selector locally. The 17:16 Ikora/Zavala clue did
not expose a second comparable offer-tail or sensor-message transition in the
existing capture. The open deliverable remains open because this still is not a
decoded general NPC quest-marker bit and not a live server-side visible toggle.

## Addendum: Index 0x82 Descriptor Routine Shape

I disassembled the custom descriptor routines and their immediate callees:

```sh
r2 -q -a ppc -b 64 -e cfg.bigendian=true -e scr.color=false \
  -c 'pd 80 @ 0x00e3e54c' -c q .d1/ps3-capture/EBOOT.1.24.elf
r2 -q -a ppc -b 64 -e cfg.bigendian=true -e scr.color=false \
  -c 'pd 90 @ 0x00e3e318' -c q .d1/ps3-capture/EBOOT.1.24.elf
r2 -q -a ppc -b 64 -e cfg.bigendian=true -e scr.color=false \
  -c 'pd 50 @ 0x00253a94' -c q .d1/ps3-capture/EBOOT.1.24.elf
r2 -q -a ppc -b 64 -e cfg.bigendian=true -e scr.color=false \
  -c 'pd 50 @ 0x002539c8' -c q .d1/ps3-capture/EBOOT.1.24.elf
r2 -q -a ppc -b 64 -e cfg.bigendian=true -e scr.color=false \
  -c 'pd 60 @ 0x00253a60' -c q .d1/ps3-capture/EBOOT.1.24.elf
r2 -q -a ppc -b 64 -e cfg.bigendian=true -e scr.color=false \
  -c 'pd 120 @ 0x00e3e3f0' -c q .d1/ps3-capture/EBOOT.1.24.elf
r2 -q -a ppc -b 64 -e cfg.bigendian=true -e scr.color=false \
  -c 'pd 80 @ 0x002783e8' -c q .d1/ps3-capture/EBOOT.1.24.elf
r2 -q -a ppc -b 64 -e cfg.bigendian=true -e scr.color=false \
  -c 'pd 80 @ 0x00e33690' -c q .d1/ps3-capture/EBOOT.1.24.elf
```

Key static facts:

- `0x00e3e54c` is not a plain scalar comparator. It constructs a temporary
  descriptor span on the stack. The span encodes constant `0x1f4`, points at a
  zeroed `0x40`-byte temporary, then extracts fields from the current object
  before comparing.
- The extraction helpers show the tuple source:
  `0x00253a94` copies object byte `+0x54` and halfword `+0x56`;
  `0x002539c8` returns bit 1 of object byte `+0x58`;
  `0x00253a60` maps signed byte `+0x54` through a global descriptor table.
- `0x00e3e318` first compares the small tuple (`byte 0` plus the
  byte/halfword pair at tuple `+0x02`) using `0x00289e7c`. Only after that
  tuple matches does it resolve a nested descriptor table entry and call the
  vector/descriptor comparison path at `0x002783e8`/`0x00e33690`.
- `0x00e33690` iterates descriptor/vector rows, dispatching per-row comparator
  functions from a table rather than comparing one scalar. This matches the
  earlier schema resolution that both index `0x82` and `0x8a` are for the
  `actions` field.

Interpretation: the selected-account payload's `body+0x24 = 0x20000082` should
be treated as a selector for an action-object descriptor graph. The failed live
mutations that copied `+0x24` and adjacent scalar words into a post-accept row
were likely missing the materialized action-vector/backing state that the
client-side descriptor graph expects. The next useful Xander control path is
to trace or replay that backing action-vector state, not to keep flipping the
same raw index.

## Addendum: Materializer Family Timeline

I extended `tools/analyze_selected_account_materializers.py` with
`--family-summary`, which groups selected-account kind-`0x0b` materializers by
body words `+0x08/+0x0c` and prints the preceding same-connection
selected-account client request.

Commands:

```sh
python3 tools/analyze_selected_account_materializers.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:10:00 --end 17:14:30 \
  --family-summary --summary-only --family-min-count 1

python3 tools/analyze_selected_account_materializers.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --tail-class offer-tail \
  --family-summary --summary-only --family-min-count 1

python3 tools/analyze_selected_account_materializers.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:10:00 --end 17:14:30 --contains 05401d16 \
  --family-summary --summary-only --family-min-count 1
```

Focused result for family `0x05401d16/0x40aff800`:

```text
17:11:03.856 fo70391 ordinary-tail len=1691
  prev kind=0x15 body_len=13 suffix=000011a803a2c815ff000000
  w10=0x00000620 w14=0x4a000000 w1c=0x60000000
17:12:04.656 fo74812 ordinary-tail len=1691
  prev kind=0x06 body_len=43 suffix=000000000600000800000040
  w10=0x00000620 w14=0x4a000000 w1c=0x60000000
17:13:04.448 fo79696 offer-tail len=1701
  prev kind=0x15 body_len=23 suffix=000000c80200000000000000
  w10=0x00000640 w14=0x10000000 w1c=0x00082280
17:14:21.757 fo84695 ordinary-tail len=1691
  prev kind=0x06 body_len=43 suffix=000000000600000800000050
  w10=0x00000620 w14=0x4a000000 w1c=0x60000000
```

The full offer-tail grouping also shows Xander is the only offer-tail row in
this capture with family `0x05401d16/0x40aff800`. The common families
`0xaa00408e/0x4ee2bfff` and `0xac00811c/0x9dc57fff` each have several
offer-tail instances with different selectors and request kinds.

Interpretation: this makes the second-layer vendor-offer target sharper. The
same Xander family appears as ordinary materializers before and after the
quest-offer interaction; the `17:13:04` row is the one that flips to the
offer-tail template and changes the early header. This supports using the full
family/header/tail materializer as a second-layer replay target, not a
tail-only mutation. It still does not decode or toggle the original overhead
NPC marker because the decisive `c802` selector is client-derived before the
materializer response.

## Addendum: Offer Branches With Descriptor Decode Across Corpus

Extended `tools/analyze_selected_account_offers.py` so it can scan multiple
JSONLs or `--traffic-root`, and so `--elf` appends the same kind-`0x05`
`body+0x24` descriptor decode used by
`tools/analyze_selected_account_state_rows.py`.

Focused Xander command:

```sh
python3 tools/analyze_selected_account_offers.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:10:00 --end 17:18:45 \
  --table --only-response-class offer-tail \
  --elf .d1/ps3-capture/EBOOT.1.24.elf
```

The single focused row is still:

```text
17:13:04.286 req_len=23 trailer=00010450 suffix=000000c80200000000000000
  prev fo79684 kind=0x05 len=62 sha=bedcd8fe
  prev_w08=0x86c0a00b prev_w0c=0xc000000f prev_w24=0x20000082
  kind05_lookup24=raw=0x20000082:group=0:index=0x82
  static=table[0x82]@0x01898370=0x01850ee0
  first_entry=0x00e3e54c/0x01891798
  schema0=kind=0x16140000:offset=0x3c:name=actions
  response fo79696 kind=0x0b len=1701 sha=8519d66a
  response family w08/w0c=0x05401d16/0x40aff800
```

Corpus command:

```sh
python3 tools/analyze_selected_account_offers.py \
  --traffic-root captures/ps3/traffic \
  --table --only-response-class offer-tail \
  --elf .d1/ps3-capture/EBOOT.1.24.elf
```

Relevant corpus result:

- Older Tower capture `20260601-195044` has one offer-tail branch. Its request
  is a 33-byte `0000000200408e4ee2bfffff` selector, and the immediate
  predecessor is kind `0x05`, len `45`, descriptor raw `0x00005283`
  (`group=0x2,index=0x1283`) with no resolved static entry.
- Primary capture `20260616-161919` has nine offer-tail branches in the
  decrypted corpus scan. Eight are non-Xander offer families such as
  `aa00408e/4ee2bfff` and `ac00811c/9dc57fff`; their immediate predecessors
  are mixed short/long kind rows and do not use the `index=0x82 actions`
  descriptor.
- Xander remains the only offer-tail branch with request suffix
  `000000c80200000000000000`, materializer family
  `0x05401d16/0x40aff800`, and immediate kind-`0x05`, len-`62`,
  `body+0x24 = 0x20000082` resolving to `actions` descriptor index `0x82`.

Interpretation: this upgrades the Xander row from a same-window lead to a
corpus-discriminating branch signature for that specific offer path. It still
does not identify a general NPC overhead-marker bit: other offer-tail branches
exist, but they are selected by different request suffixes and different
predecessor shapes. The next useful NPC work remains either decoding the
action-vector backing state for descriptor index `0x82` or reaching captured
Tower timing so the client can derive the `0x15/c802` selector naturally.

## Addendum: Comparator Gap Audit

I rechecked the tracked capture logs and the decrypted BAP corpus for another
Xander/no-peer comparator before planning further live probes.

Commands:

```sh
rg -n -i 'xander|bounty|quest|vendor|tower|sterling|ikora|zavala' \
  captures/ps3/traffic/*/LOG \
  captures/ps3/traffic/*/*.log \
  captures/ps3/traffic/*/*.jsonl

python3 tools/analyze_selected_account_offers.py \
  --traffic-root captures/ps3/traffic \
  --table --only-response-class offer-tail \
  --elf .d1/ps3-capture/EBOOT.1.24.elf

python3 tools/analyze_xander_offer_state_delta.py \
  --traffic-root captures/ps3/traffic \
  --same-class-report --same-class-next-window 0.5
```

Result:

- The durable `LOG` files only mention Xander in
  `captures/ps3/traffic/20260616-161919/LOG`.
- The exact Xander selector suffix
  `000000c80200000000000000` appears as a focused branch only in
  `20260616-161919`.
- The broader corpus does contain other `offer-tail` materializer branches,
  including `20260601-195044` and eight non-Xander branches in the primary
  capture, but none combine Xander's selector suffix, materializer family
  `0x05401d16/0x40aff800`, and immediate kind-`0x05`/len-62
  `0x20000082` predecessor.
- The same-class Xander predecessor report still has only the two rows on
  connection 20: frame `79542` leads to an ordinary `0x0f` poll, and frame
  `79684` leads 25.2 ms later to the `0x15/c802` selector.

Interpretation: the existing tracked corpus cannot close the NPC visible-toggle
deliverable with a no-peer before/after comparator. The next useful proof path
is a new comparator capture, a replay branch that reaches the captured
`post-id-0x08-52+` timing, or isolation of the first unsent full-lookback row
around row `#023` from the 84-row conn-20 pre-Xander slice.

## Addendum: Grouped Offer-Tail Family Summary

Added `--family-summary` to `tools/analyze_selected_account_offers.py`. It
groups selected-account `0x15` branches by response class, request
suffix/trailer, immediate predecessor signature, and `0x0b` materializer
family so the Xander branch can be checked without reading a full TSV table.

Verification:

```sh
python3 -m py_compile tools/analyze_selected_account_offers.py

python3 tools/analyze_selected_account_offers.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:10:00 --end 17:18:45 \
  --family-summary --only-response-class offer-tail \
  --focus-suffix 000000c80200000000000000 \
  --elf "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"

python3 tools/analyze_selected_account_offers.py \
  --traffic-root captures/ps3/traffic \
  --family-summary --only-response-class offer-tail \
  --focus-suffix 000000c80200000000000000 \
  --elf "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"
```

Focused result:

```text
count=1 class=offer-tail req_len=23 trailer=00010450
  suffix=000000c80200000000000000 focus=yes example=17:13:04.286/fo79687
  prev=fo79684:ctx222:kind=0x05:len=62:sha=bedcd8fe:
    w08=0x86c0a00b:w0c=0xc000000f:w24=0x20000082:
    kind05_lookup24=...index=0x82...schema0=...name=actions:
    tail=fc810800000000029418000347e0
  response=fo79696:ctx223:len=1701:sha=8519d66a:
    family=0x05401d16/0x40aff800:
    tail=030000000040000811c9dc50
```

The corpus summary still finds the older `20260601-195044` offer-tail branch
and eight non-Xander offer-tail groups in the primary capture, but none share
the combined Xander selector, predecessor descriptor, and materializer family.

Interpretation: this makes the offline Xander offer-path signature easier to
reproduce and compare. It does not close the visible NPC toggle deliverable:
the unique signature still begins after the client has derived the long
`0x15/c802` selector, and live selected-account injections have not yet made
the current replay branch produce that selector or a visible Xander marker.

## Addendum: Focused Occurrence Counts For Final Xander Row

Extended `tools/analyze_xander_offer_state_delta.py` with
`--occurrence-report`. It counts the immediate pre-selector row words, exact
tail, client selector suffix, and following materializer anchors inside a
chosen selected-account clock window.

Verification:

```sh
python3 -m py_compile tools/analyze_xander_offer_state_delta.py

python3 tools/analyze_xander_offer_state_delta.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --occurrence-report \
  --occurrence-start 17:10:00 --occurrence-end 17:14:30 \
  --only-focuses
```

Focused results:

- `previous_w08=86c0a00b` appears three times in the Tower window, so it is
  still too broad by itself.
- `previous_w24=20000082` appears three times, exactly the same
  descriptor-index `0x82/actions` pre-Xander sequence already identified.
- `previous_w28=c2100000` appears twice; the second hit is a later kind-`0x05`
  row that does not produce the Xander selector.
- `previous_w2c=20da0575`, `previous_tail12=0800000000029418000347e0`, and
  `previous_tail6=9418000347e0` each appear exactly once: the immediate
  pre-selector frame `79684`.
- `request_selector_suffix=000000c80200000000000000` also appears exactly
  once: the Xander client `0x15` selector at frame `79687`.
- The following `0x0b` materializer family words `05401d16/40aff800` appear
  four times in ordinary/offer materializers, but the Xander offer header
  anchors `response_w10=00000640`, `response_w1c=00082280`, and
  `response_tail12=030000000040000811c9dc50` each appear exactly once.

Interpretation: the packet-side Xander offer-state signature is now stricter
than the earlier `86c0a00b`/descriptor-index lead. The best row-level marker
for the client deriving the Xander offer selector is the immediate
`sensor_auth_update` frame `79684`, especially `+0x2c=0x20da0575` plus the
rolling tail `029418000347e0`, followed by the unique `0x15/c802` selector
and unique same-family offer materializer. This still does not close the
visible NPC affordance toggle deliverable because live no-peer injections have
not made the client render or select that branch.

## Addendum: Corpus-Level Kind-`0x05` Field Counts

Extended `tools/analyze_selected_account_state_rows.py` with:

- `--global-summary` to aggregate matching selected-account rows across all
  input captures;
- repeated `--summary-word-offset` to group arbitrary body words in summaries;
- `--only-nonempty` to suppress empty per-capture blocks during focused row
  listings.

Verification:

```sh
python3 -m py_compile tools/analyze_selected_account_state_rows.py

python3 tools/analyze_selected_account_state_rows.py \
  --traffic-root captures/ps3/traffic \
  --kind 0x05 --body-len 62 \
  --global-summary \
  --summary-word-offset 0x08 --summary-word-offset 0x24 \
  --summary-word-offset 0x28 --summary-word-offset 0x2c \
  --decode-kind05-lookup --summary-only \
  --elf "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"

python3 tools/analyze_selected_account_state_rows.py \
  --traffic-root captures/ps3/traffic \
  --kind 0x05 --body-len 62 --contains 20000082 \
  --show-next-client --next-client-window 0.5 \
  --decode-kind05-lookup --show-words --max-word-offset 0x40 \
  --only-nonempty \
  --elf "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"

python3 tools/analyze_selected_account_state_rows.py \
  --traffic-root captures/ps3/traffic \
  --kind 0x05 --body-len 62 --contains 9418000347e0 \
  --global-summary \
  --summary-word-offset 0x08 --summary-word-offset 0x24 \
  --summary-word-offset 0x28 --summary-word-offset 0x2c \
  --decode-kind05-lookup --summary-only \
  --elf "/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"
```

Corpus summary for all len-62 `sensor_auth_update` rows:

```text
GLOBAL: selected-account server kind=0x05 name=sensor_auth_update captures=22 rows=83
word@0x24 groups:
    3 0x20000082
kind05 lookup@0x24 groups:
    3 kind05_lookup24=raw=0x20000082:...:index=0x82:...:schema0=...:name=actions
```

The three descriptor-index rows are all in the Xander capture:

```text
17:12:59.158 fo=79358 w08=0x86c0a008 w24=0x20000082 w28=0x42100000 w2c=0x20ba0575 tail=...344d0 next_client=-
17:13:02.061 fo=79542 w08=0x86c0a00b w24=0x20000082 w28=0x82100000 w2c=0x20ca0575 tail=...34670 next_client=+24.5ms kind=0x0f
17:13:04.261 fo=79684 w08=0x86c0a00b w24=0x20000082 w28=0xc2100000 w2c=0x20da0575 tail=...347e0 next_client=+25.2ms kind=0x15 suffix=000000c80200000000000000
```

Filtering the whole durable corpus by final-row tail `9418000347e0` leaves one
row:

```text
GLOBAL: selected-account server kind=0x05 name=sensor_auth_update captures=22 rows=1
word@0x08 groups:
    1 0x86c0a00b
word@0x24 groups:
    1 0x20000082
word@0x28 groups:
    1 0xc2100000
word@0x2c groups:
    1 0x20da0575
```

Interpretation: `body+0x24 = 0x20000082` is a three-row Xander-branch
descriptor class, not the final marker by itself. The final pre-selector row
is corpus-unique in current durable captures when keyed by its late-state word
`+0x2c = 0x20da0575` or rolling tail `029418000347e0`, and it is the only one
that immediately leads to the long `0x15/c802` selector. This is a stronger
NPC offer-path classifier, but still not a checked visible Tower marker/toggle;
live replay has not yet reconstructed the backing action/vector state needed
for the client to derive that branch in the local no-peer path.

## Addendum: Package-Side Xander Constant Scan

I checked whether the distinctive Xander pre-selector constants are directly
visible in extracted package rows or quest-definition-shaped package payloads.
This was intended to decide whether the NPC marker should be chased through
package readable rows, like the quest-title work, or through runtime
selected-account/action-vector state.

Extracted row scan:

```sh
python3 tools/scan_pkg_row_refs.py \
  .d1/quest-analysis .d1/runlogs \
  --target 0x20da0575 --target 0x20ca0575 --target 0x20ba0575 \
  --target 0x02941800 --target 0x94180003 --target 0x000347e0 \
  --max-offsets 20
```

Result:

```text
scanned_files=8905 targets=6 hit_files=0
```

I also ran Docker/Oodle package-wide exact-word scans over the merged package
set, saving the CSV outputs under
`.d1/runlogs/xander-package-wide-scan-20260619/`.

For the large type-`0x05`, subtype-`0x01`, size-`0x20000` entries:

```text
word        csv_lines  actual_hits
000347e0    1          0
02941800    1          0
20ba0575    1          0
20ca0575    1          0
20da0575    6          5
94180003    3          2
c2100000  267        266
82100000 95953      95952
42100000  133        132
```

The `0x20da0575` hits are all little-endian fragments at the same offset in
large type-`0x05` blobs:

```text
0x808c93b9 pkg=0x0064 index=0x13b9 offset=0x1d375
0x8092e7c3 pkg=0x0097 index=0x07c3 offset=0x1d375
0x80ce9b63 pkg=0x0274 index=0x1b63 offset=0x1d375
0x81012310 pkg=0x0409 index=0x0310 offset=0x1d375
0x812a0632 pkg=0x0550 index=0x0632 offset=0x1d375
```

For the Black-Garden-style definition slice, type `0x10`, size `400..800`:

```text
word        csv_lines  actual_hits
000347e0    1          0
02941800    1          0
20ba0575    1          0
20ca0575    1          0
20da0575    1          0
94180003    1          0
c2100000  121        120
82100000   16         15
42100000  298        297
```

Interpretation: the distinctive Xander constants do not appear in the current
extracted package row corpus or in quest-definition-sized type-`0x10` payloads.
The few large type-`0x05` hits look like broad binary fragments, especially
because the adjacent Xander ramp/tail constants are absent or extremely common.
This keeps Xander classified as selected-account/action-vector runtime state,
not a readable package-definition mapping problem.

## Addendum: Local Runlog Xander Selector Sweep

Rechecked whether any ignored live runlog naturally reached the exact Xander
offer selector branch.

Commands:

```sh
find .d1/runlogs -name decrypted_bap.jsonl | wc -l
rg -l "000000c80200000000000000" .d1/runlogs --glob 'decrypted_bap.jsonl'
rg -l "000000c80200000000000000" captures/ps3/traffic --glob 'decrypted_bap.jsonl'
```

Results:

```text
506
# local runlogs: no matches
captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl
```

I also re-ran the selected-account offer family summary over durable captures:

```sh
python3 tools/analyze_selected_account_offers.py \
  --traffic-root captures/ps3/traffic \
  --focus-suffix 000000c80200000000000000 \
  --family-summary --only-response-class offer-tail
```

That reproduces the known result: the focused `c802` branch appears once, at
`20260616-161919` frame order `79687`, preceded by the kind-`0x05` row
`79684` and followed by the `0x0b` materializer `79696`.

Interpretation: the local Xander live probes did not make the client emit the
captured `0x15/c802` selector. Their visible-negative results therefore remain
branch-reachability negatives, not proof that the NPC affordance bit is absent
from the candidate state rows. The current strongest packet-side Xander marker
is still the selected-account state-machine transition ending in row `79684`
and client selector `79687`; the general visible NPC marker/toggle remains
unproven.

## Addendum: Aggregate Offer-Family Mode

Added `--aggregate` to `tools/analyze_selected_account_offers.py` so broad
corpus checks can merge selected-account `0x15` branches into one report
instead of printing one report per `decrypted_bap.jsonl`. The family-summary
example now labels the capture directory, which matters once multiple paths are
combined.

Verification:

```sh
python3 -m py_compile tools/analyze_selected_account_offers.py

python3 tools/analyze_selected_account_offers.py \
  --traffic-root captures/ps3/traffic \
  --focus-suffix 000000c80200000000000000 \
  --family-summary --only-response-class offer-tail --aggregate

python3 tools/analyze_selected_account_offers.py \
  --traffic-root .d1/runlogs \
  --focus-suffix 000000c80200000000000000 \
  --family-summary --only-response-class offer-tail --aggregate
```

Durable corpus result:

```text
AGGREGATE paths=22 paths_with_branches=15 selected-account 0x15 branches=608
...
count=1 class=offer-tail req_len=23 trailer=00010450
suffix=000000c80200000000000000 focus=yes
example=20260616-161919:17:13:04.286/fo79687
  prev=fo79684:ctx222:kind=0x05:len=62:sha=bedcd8fe:
  w08=0x86c0a00b:w0c=0xc000000f:w24=0x20000082:
  kind05_lookup24=raw=0x20000082:group=0x0:index=0x82:table_off=0x0:
  tail=fc810800000000029418000347e0
  response=fo79696:ctx223:len=1701:sha=8519d66a:
  family=0x05401d16/0x40aff800:tail=030000000040000811c9dc50
```

Local runlog result:

```text
AGGREGATE paths=506 paths_with_branches=127 selected-account 0x15 branches=916
branch_family_summary:
  -
```

Interpretation: the broad durable corpus still has exactly one focused
Xander `c802` offer-tail family, and it is the known hardware interaction in
`20260616-161919`. The ignored local runlogs contain many selected-account
`0x15` branches, but no offer-tail materializer branches under the same
default branch window, so the prior visible-negative Xander probes did not
exercise the captured offer materializer path.

## Addendum: Solo Tower Baseline Materializer Constraint

Checked whether the current no-peer Tower replay baseline naturally contains
the same Xander materializer family. This matters because a passive load-time
substitution can only prove a visible toggle if the replay already exercises a
compatible branch.

Commands:

```sh
python3 tools/analyze_selected_account_materializers.py \
  captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl \
  --family-summary --summary-only --family-min-count 1 --only-nonempty

python3 tools/analyze_selected_account_materializers.py \
  captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl \
  --only-family 0x05401d16/0x40aff800 --only-nonempty

python3 tools/analyze_selected_account_materializers.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --tail-class offer-tail --family-summary --summary-only \
  --family-min-count 1 --only-nonempty
```

Results:

```text
# 20260608-231701/tower-solo-gold
captures_scanned=1 rows=11 matched_rows=11
# no 0x05401d16/0x40aff800 family entries

# focused Xander-family filter on 20260608-231701
no captures matched selected-account 0x0b materializer filters

# 20260616-161919 offer-tail rows
family 0x05401d16/0x40aff800 count=1
example=20260616-161919:17:13:04.448/fo79696 len=1701 sha=8519d66a
prev_client=fo79687 kind=0x15 len=23 suffix=000000c80200000000000000
```

Interpretation: `tower-solo-gold` does not contain an ordinary same-family
Xander materializer row that can be swapped during passive Tower load. The
only durable Xander-family `offer-tail` row is still the peerful
`20260616-161919` interaction chain. The next visible NPC proof should
therefore trigger an actual Xander/vendor interaction or substitute the
materializer in response to a matching live selected-account request; another
early load-time push against the solo baseline is a branch-reachability
negative by construction.

## Addendum: Descriptor Routine Classifier In Analyzer

Extended `tools/analyze_selected_account_state_rows.py` so
`--decode-kind05-lookup` and `--dump-kind05-static-range` classify the first
descriptor routine for selected-account kind-`0x05` table entries. This makes
the Xander `actions` split reproducible without manually re-running radare2.

Verification:

```sh
python3 -m py_compile \
  tools/analyze_selected_account_state_rows.py \
  tools/analyze_selected_account_offers.py \
  tools/analyze_xander_offer_state_delta.py

python3 tools/analyze_selected_account_state_rows.py \
  --elf .d1/ps3-capture/EBOOT.1.24.elf \
  --dump-kind05-static-range 0x82:0x8c

python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind 0x05 --body-len 62 --contains 20000082 \
  --show-next-client --next-client-window 3 --next-client-kind 0x15 \
  --decode-kind05-lookup --elf .d1/ps3-capture/EBOOT.1.24.elf \
  --show-words --max-word-offset 0x40

python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind 0x05 --body-len 62 --contains 2000008a \
  --show-next-client --next-client-window 5 --next-client-kind 0x15 \
  --decode-kind05-lookup --elf .d1/ps3-capture/EBOOT.1.24.elf \
  --show-words --max-word-offset 0x40
```

Result:

- Static range `0x82:0x8c` now labels:
  - `index=0x82 -> 0x00e3e54c/0x01891798`, schema `actions`,
    `schema_hint=actions@0x3c,targetPlatform@0x48,vectorConversion@0x54`,
    and `descriptor_fn=custom_action_vector_span_0x1f4`.
  - `index=0x83 -> 0x00e3e62c/0x01891798`, schema `actions`,
    the same schema hint, and
    `descriptor_fn=custom_action_vector_span_0x800`.
  - `index=0x8a -> 0x00e3ce00/0x01891798`, schema `actions`,
    `descriptor_fn=u8_nonzero_diff`.
  - `index=0x8b -> 0x00e3ce1c/0x01891798`, schema `actions`,
    `descriptor_fn=s8_nonzero_diff`.
  - `index=0x8c -> 0x00e3ce40/0x01891798`, schema `actions`,
    `descriptor_fn=s16_nonzero_diff`.
- The three pre-Xander `0x20000082` rows now print
  `descriptor_fn=custom_action_vector_span_0x1f4:vectorConversion_tuple=+0x54,+0x56,+0x58.bit1`;
  the final row `79684` still leads to the unique `0x15/c802` selector after
  `25.2 ms`.
- The post-accept `0x2000008a` row now prints
  `descriptor_fn=u8_nonzero_diff` and leads to the ordinary short
  `0x15/a803a2c8...` branch after `4002.2 ms`.

Interpretation: the static split is now tool-supported. The Xander pre-offer
state selects a custom action-vector descriptor for the same `actions` schema,
and the tool output now carries the statically confirmed `vectorConversion`
source tuple consumed by that descriptor. The post-accept row selects a simple
byte comparator. This strengthens the model that the missing live proof is
backing action-vector/state-machine materialization, not a one-bit NPC marker
in `body+0x24`.

## Addendum: Actions Schema Hint For Vector Conversion

Rechecked the second descriptor pointer `0x01891798` as static descriptor
metadata rather than as a BAP bitstream root. Its leading records name:

```text
0x00: actions@0x3c
+0x18: targetPlatform@0x48
+0x30: vectorConversion@0x54
```

The string/table block under `0x012c5f40` also resolves the related names
`SlotFlags`, `TriangleFormat`, `vectorSize`, `slotId`, `slotStart`, `flags`,
`stride`, `elementsLayout`, `slots`, `numSlots`, and `triangleFormat`.

The analyzer now prints the hint directly:

```text
schema_hint=actions@0x3c,targetPlatform@0x48,vectorConversion@0x54
descriptor_fn=custom_action_vector_span_0x1f4:vectorConversion_tuple=+0x54,+0x56,+0x58.bit1
```

Interpretation: this names the field family behind the Xander comparator. The
custom `0x82` descriptor consumes the `actions.vectorConversion` tuple, while
the post-accept `0x8a` path uses the simple byte comparator for the same
`actions` schema. The open proof is now sharper: live control needs the
materialized `actions.vectorConversion`/vector state that makes the client
derive the `0x15/c802` selector, not another raw `body+0x24` or adjacent
scalar mutation.

## Addendum: VectorConversion Companion Table Entries

Focused the static scan on writes to the `actions.vectorConversion` tuple. The
broad `+0x54/+0x56/+0x58` store scan is noisy across the whole ELF, but the
cluster at `0x00253800..0x002539f8` is specific to the tuple consumed by the
Xander comparator:

- `0x00253800`: default-initializes `vectorConversion` with byte `0`, halfword
  `-1`, flag byte `0`, and clears the 0x54-byte span.
- `0x0025383c`: sets the conversion byte from an input byte, resets the
  halfword to `-1`, and clears the flag byte.
- `0x0025388c` and `0x002538d0`: copy the tuple and optional trailing
  vector/span data from another `vectorConversion` object.
- `0x00253944`: compares conversion byte, 0x54-byte span, and halfword.
- `0x002539c8`/`0x002539d4`: get and set bit 1 of byte `+0x58`.
- `0x00253a60` maps the signed conversion byte through the global descriptor
  table; `0x00253a94` copies byte `+0x54` and halfword `+0x56`.

The table references for companion routines map back into the same
selected-account kind-`0x05` lookup table:

```text
index=0x1a8 -> 0x00e456d4/0x01891798 build_action_vectorConversion_from_input_flag0
index=0x1d2 -> 0x00e46594/0x01891798 build_action_vectorConversion_from_input_flag1
index=0x2a4 -> 0x00e48e58/0x01891798 copy_action_vectorConversion_then_dispatch
index=0x2f8 -> 0x00e4945c/0x01891798 resolve_action_vectorConversion_then_compare_span
```

Direct callers were zero for those routines; each has a single big-endian
pointer hit in the descriptor table (`0x01851808`, `0x01851958`,
`0x01851fd0`, or `0x01852278`). This means they are descriptor-table entries,
not ordinary code paths reached by direct branch.

`tools/analyze_selected_account_state_rows.py --dump-kind05-static-range` now
prints those labels directly. Interpretation: the missing Xander proof has
shifted from "which raw row word?" to "which selected-account action descriptor
entry and materialized `vectorConversion` span cause the client to choose
`0x15/c802`?" The likely live control surface is a compatible descriptor-table
materialization path keyed by indices like `0x1a8/0x1d2/0x2a4/0x2f8`, not more
single-word mutation of the `0x82` comparator selector.

## Addendum: Durable Corpus Selector Scan For VectorConversion Indices

Extended `tools/analyze_selected_account_state_rows.py` with `--any-kind` and
repeated `--lookup-low` filters so the selected-account corpus scan for
descriptor low-index hits is reproducible from the repo tool.

Commands:

```sh
python3 -m py_compile tools/analyze_selected_account_state_rows.py

python3 tools/analyze_selected_account_state_rows.py \
  --traffic-root captures/ps3/traffic \
  --any-kind \
  --lookup-low 0x82 --lookup-low 0x8a \
  --lookup-low 0x1a8 --lookup-low 0x1d2 \
  --lookup-low 0x2a4 --lookup-low 0x2f8 \
  --global-summary --summary-word-offset 0x24 \
  --decode-kind05-lookup \
  --elf .d1/ps3-capture/EBOOT.1.24.elf

python3 tools/analyze_selected_account_state_rows.py \
  --traffic-root captures/ps3/traffic \
  --any-kind \
  --lookup-low 0x82 --lookup-low 0x8a \
  --lookup-low 0x1a8 --lookup-low 0x1d2 \
  --lookup-low 0x2a4 --lookup-low 0x2f8 \
  --only-nonempty --show-next-client --next-client-window 3 \
  --decode-kind05-lookup \
  --elf .d1/ps3-capture/EBOOT.1.24.elf \
  --show-words --max-word-offset 0x28
```

Result:

- Across 22 durable captures, only six selected-account server rows match
  those target low indices at `body+0x24`, and all six are kind `0x05`
  (`sensor_auth_update`).
- `raw=0x20000082` appears three times, all in the known pre-Xander burst in
  `captures/ps3/traffic/20260616-161919`: frames `79358`, `79542`, and
  `79684`. The final row `79684` still leads 25.2 ms later to the unique
  `0x15/c802` Xander selector.
- `raw=0x2000008a` appears once, as the post-accept same-spine control row
  frame `84406` in `20260616-161919`.
- `raw=0x00000082` appears once as an earlier ordinary 40-byte row in
  `20260616-161919`, frame `66871`, followed by a normal kind-`0x0f` poll
  after 1028.1 ms.
- The only companion-selector wire hit is `raw=0x000022a4` in
  `captures/ps3/traffic/20260604-192525`, frame `2898`, kind `0x05`,
  len `40`, followed by an ordinary kind-`0x0f` poll after 1816.0 ms. Static
  decode maps it to
  `descriptor_fn=copy_action_vectorConversion_then_dispatch`.
- There are no `body+0x24` hits for companion indices `0x1a8`, `0x1d2`, or
  `0x2f8` in the durable selected-account corpus.

Interpretation: the durable packet corpus provides one ordinary wire selector
for the `0x2a4` vectorConversion copy/dispatch descriptor and the known Xander
`0x82` comparator burst, but it does not show the build/resolve companion
indices on the wire. This narrows the next NPC proof path without closing the
visible-toggle deliverable: `0x2a4` is useful as a control for compatible
descriptor selector encoding, not evidence that a replayed row will create a
visible Xander affordance.

## Addendum: 0x2a4 Surrounding Packet Context

Checked the original `20260604-192525` window around the lone durable
`0x2a4` wire hit:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260604-192525/decrypted/decrypted_bap.jsonl \
  --any-kind --start 19:27:30 --end 19:27:50 \
  --show-next-client --next-client-window 3 \
  --decode-kind05-lookup \
  --elf .d1/ps3-capture/EBOOT.1.24.elf \
  --show-words --max-word-offset 0x30 --only-nonempty

python3 tools/analyze_selected_account_offers.py \
  captures/ps3/traffic/20260604-192525/decrypted/decrypted_bap.jsonl \
  --start 19:27:30 --end 19:27:50 --table

python3 tools/analyze_selected_account_state_rows.py \
  --elf .d1/ps3-capture/EBOOT.1.24.elf \
  --dump-kind05-static-range 0x28c:0x2b4
```

Key result:

- The `0x2a4` row is frame `2898` at `19:27:40.556`, kind `0x05`, len `40`,
  with `w08=0x86c0a004`, `w0c=0x4000000f`,
  `body+0x20=0x0000a506`, and `body+0x24=0x000022a4`.
- It sits between ordinary same-shape kind-`0x05` len-40 rows:
  frame `2869` has `body+0x24=0x0000228c`, and frame `2937` has
  `body+0x24=0x000022b4`. All three decode to the same `actions` schema
  metadata family.
- The next same-connection client request after the `0x2a4` row is an ordinary
  kind-`0x0f` poll after 1816.0 ms; no special offer selector follows.
- The selected-account `0x15` branch requests in this 20-second window occur
  before the `0x2a4` row and are ordinary/other-tail branches, not Xander-like
  offer-tail selectors.
- Static range `0x28c:0x2b4` is a dense `actions` descriptor band. The current
  analyzer only names `0x2a4` specifically as
  `copy_action_vectorConversion_then_dispatch`; adjacent entries currently
  remain unnamed `actions` descriptor routines.

Interpretation: the lone `0x2a4` wire hit is not a direct branch trigger in
this capture. It is still valuable because it shows the `group=1`/low-index
wire encoding for an `actions.vectorConversion` companion descriptor, but it
should be treated as an ordinary selected-account state update until a matching
Xander/vendor branch is produced.

## Addendum: Adjacent Descriptor Helper Labels

Updated `tools/analyze_selected_account_state_rows.py` to classify the generic
descriptor helper routines that surround the lone durable `0x2a4`
wire-selector hit. The static dump is still run the same way:

```sh
python3 -m py_compile tools/analyze_selected_account_state_rows.py

python3 tools/analyze_selected_account_state_rows.py \
  --elf .d1/ps3-capture/EBOOT.1.24.elf \
  --dump-kind05-static-range 0x28c:0x2b4

python3 tools/analyze_selected_account_state_rows.py \
  --traffic-root captures/ps3/traffic \
  --elf .d1/ps3-capture/EBOOT.1.24.elf \
  --lookup-low 0x28c --lookup-low 0x2a4 --lookup-low 0x2b4 \
  --decode-kind05-lookup --show-words --max-word-offset 0x40 \
  --only-nonempty
```

Result:

- `index=0x28c` now prints `descriptor_fn=copy_f64`.
- `index=0x2a4` remains
  `descriptor_fn=copy_action_vectorConversion_then_dispatch`.
- `index=0x2b4` now prints `descriptor_fn=copy_u64`.
- The original wire context remains unchanged: the three matching rows are all
  kind `0x05`, len `40`, in `20260604-192525`, followed by ordinary client
  polling rather than a vendor/Xander branch selector.

Interpretation: this closes a small static ambiguity in the surrounding
`actions.vectorConversion` descriptor band. It does not close the visible NPC
toggle proof; the `0x2a4` row is still a compatible descriptor-family encoding
control, not evidence that a row replay creates the Xander affordance.

## Addendum: Xander 0x82 Ramp And Unique 0xc802 Branch

Re-ran the focused Xander row diff and durable offer-branch scan:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind 0x05 \
  --frame-order 79358 --frame-order 79542 \
  --frame-order 79684 --frame-order 84406 \
  --show-next-client --next-client-window 3 \
  --decode-kind05-lookup \
  --elf .d1/ps3-capture/EBOOT.1.24.elf \
  --show-words --max-word-offset 0x50 \
  --diff-by-offset --diff-by-byte --max-byte-offset 0x50

python3 tools/analyze_selected_account_state_rows.py \
  --traffic-root captures/ps3/traffic \
  --kind 0x05 --body-len 62 --lookup-low 0x82 \
  --show-next-client --next-client-window 3 \
  --decode-kind05-lookup \
  --elf .d1/ps3-capture/EBOOT.1.24.elf \
  --show-words --max-word-offset 0x40 --only-nonempty

python3 tools/analyze_selected_account_offers.py \
  --traffic-root captures/ps3/traffic --table | rg 'c802'
```

Results:

- The `0xc802` selected-account branch tail appears exactly once across the
  durable capture root. It is the known Xander interaction at
  `2026-06-16 17:13:04.286`, frame `79687`.
- Across durable captures, kind-`0x05`, len-62 rows with
  `body+0x24 = 0x20000082` appear only in the three pre-Xander rows:
  frames `79358`, `79542`, and `79684`.
- The three rows form a short ramp rather than a one-bit marker:

  ```text
  frame 79358: w28=0x42100000 w2c=0x20ba0575 tail=...344d0 next=0x0f poll
  frame 79542: w28=0x82100000 w2c=0x20ca0575 tail=...34670 next=0x0f poll
  frame 79684: w28=0xc2100000 w2c=0x20da0575 tail=...347e0 next=0x15/c802
  ```

- The post-accept same-spine control at frame `84406` uses
  `body+0x24 = 0x2000008a`, which decodes to the same `actions` schema but
  `descriptor_fn=u8_nonzero_diff`, not the custom vector span comparator.

Interpretation: the visible Xander affordance/interaction is tied to the
final `0x20000082` action-vector comparator state and timing, not to a static
NPC quest-available bit in `body+0x24`. This strengthens the need for either a
captured-timing replay that the client accepts, a no-peer Xander comparator, or
decoding/injecting the backing `actions.vectorConversion` materialized state.
The server-side visible toggle proof remains open.

## Addendum: Captured-Spacing Three-Row Live Negative

I reran the narrow three-row Xander pre-selector burst after verifying the
installed RPCS3 game binary was still the current local-server v1.24 EBOOT, not
a marker-hooked ELF. The installed RPCS3 boot target
`/Users/nickgregory/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN`
has SHA-256
`81d64ef78f00cb3346afef16068c6dadb52600b842df04b4ccaece7f1eadee1c`; the
clean local analysis ELF `.d1/ps3-capture/EBOOT.1.24.elf` has SHA-256
`c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`.

First I checked the earlier run
`.d1/runlogs/xander-state-three-row-captured-delays-dns53-https8443-20260619/`.
It used `post-id-0x08-from-40`, but the activity selected-account stream ended
at context `35`, logged `push_count=0`, and therefore did not exercise the
planned packet replay. Treat that run as invalid/non-exercising for the
captured-spacing question.

The corrected run used:

```sh
sudo python3 tools/ps3_custom_server_capture.py \
  --listen-ip 127.0.0.1 \
  --stun-listen-ip 127.0.0.2 \
  --https-port 8443 \
  --no-tcpdump \
  --out-dir .d1/runlogs/xander-state-three-row-captured-delays-from27-20260619-092056 \
  --no-timestamped-out-dir \
  --activity-state-udp-endpoint none \
  --compat-profile tower-20260605-flags \
  --bap-push-hex "<79358 ctx 209, 79542, 79684 selected-account rows>" \
  --bap-push-rewrite-selected-account-token \
  --bap-push-trigger post-id-0x08-from-27 \
  --bap-push-delays 2903ms,2200ms
```

The deterministic launch flow was:

```sh
uv run tools/rpcs3ctl.py flow \
  tools/input_examples/select_titan_tower_launch_panel.yml \
  --output-dir .d1/runlogs/xander-state-three-row-captured-delays-from27-flow-select-titan-tower-20260619-092056
```

The flow summary reports `status: ok`. The final scripted screenshot
`036-screenshot.png` reached the launch/loading path; the later current-state
screenshot
`.d1/runlogs/xander-state-three-row-captured-delays-from27-current-20260619-092056.png`
shows the expected `porpoise` character-server loss after the activity stream
closed.

Important extraction caveat: frame order `79358` contains two selected-account
rows. The row used here is context `209`, payload len `79`, body len `62`, tail
`...029418000344d0`; the shorter context `208` row is not part of the
three-row Xander ramp.

Evidence from
`.d1/runlogs/xander-state-three-row-captured-delays-from27-20260619-092056/d1-server.log`:

- Line `373` built a three-packet plan on activity remote
  `127.0.0.1:56091`: all three entries were BAP `0x09` selected-account frames
  with payload len `79`.
- Lines `374`, `379`, and `380` sent the three rows at
  `09:26:04.814`, `09:26:07.722`, and `09:26:09.928` with trigger
  `post-id-0x08-from-27`, live token head `010000f1376a2dc728`, and
  `selected_account_token_rewritten=true`.
- The row tails were the captured ramp tails `...0344d0`, `...034670`, and
  `...0347e0`.
- Line `440` shows the later decoded selected-account client request was the
  ordinary short kind `0x15`: declared len `3`, body `000000`, trailer
  `00ee0000`. The decoded Xander `0x15/c802` selector did not appear on this
  activity branch.
- Line `443` summarizes `push_index=3`, `push_count=3`, and all three
  `pushes_sent` entries. The main connection summary at line `463` has
  `push_count=0`, as expected because the push target was the activity
  selected-account stream.

Interpretation: captured-spacing replay compatibility for the three Xander
pre-selector rows is now a real exercised negative. The rows are packet-admitted
with live selected-account token rewriting and captured inter-row timing, but
they are still insufficient to make the client choose the Xander offer branch
or show a visible Tower/vendor affordance. The NPC-state deliverable remains
open; the next useful path is a no-peer Xander comparator or decoding and
injecting the backing `actions.vectorConversion`/vector state.

## Addendum: Concise Same-Family Materializer Diff

Updated `tools/analyze_selected_account_materializers.py` so an explicit
`--focus-frame-order` plus one or more `--control-frame-order` values prints
only those selected rows before the comparisons. The previous behavior still
works for broad scans, but focused frame diffs no longer dump hundreds of
unrelated materializers.

Verification:

```sh
python3 -m py_compile tools/analyze_selected_account_materializers.py

python3 tools/analyze_selected_account_materializers.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --focus-frame-order 79696 \
  --control-frame-order 70391 \
  --control-frame-order 74812 \
  --control-frame-order 84695 \
  --word-diff --word-diff-limit 0x180 \
  --min-block 24 --max-blocks 12 --preview-bytes 48
```

Focused result:

- The output now prints the Xander materializer `79696` plus the three
  same-family ordinary controls `70391`, `74812`, and `84695`.
- Xander remains the only same-family `offer-tail` row:
  `family=0x05401d16/0x40aff800`, len `1701`, sha `8519d66a`.
- The ordinary controls are len `1691` and use the ordinary header shape
  `w10=0x00000620`, `w14=0x4a000000`, `w1c=0x60000000`.
- The Xander offer materializer changes that header to `w10=0x00000640`,
  `w14=0x10000000`, and `w1c=0x00082280`, and ends in the generic offer tail
  `030000000040000811c9dc50`.
- Pairwise diff against each ordinary control finds the long shared body only
  as a shifted matching block: `focus+0x0061` aligns to `control+0x0080` for
  `0x60e` bytes, a `-31` byte shift.

Interpretation: this makes the second-layer Xander materializer boundary
cleaner. The offer materializer is not a passive Tower-load marker and not a
simple same-target tail swap; it is a branch-specific response after the client
has already emitted the unique `0x15/c802` selector. The NPC visible-toggle
deliverable remains open and still needs either a no-peer Xander comparator,
captured-timing replay compatibility that reaches the selector branch, or
decoded/injected `actions.vectorConversion` backing state.

## Addendum: Xander Descriptor Comparator Label

Disassembled the current installed RPCS3 boot ELF around the Xander
`actions.vectorConversion` descriptor routine and refreshed the static
classifier in `tools/analyze_selected_account_state_rows.py`.

Commands:

```sh
r2 -q -e scr.color=false -c 'pd 140 @ 0x00e3e54c' -c q \
  "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"

r2 -q -e scr.color=false -c 'pd 100 @ 0x00e3ce00' -c q \
  "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"

r2 -q -e scr.color=false -c 'pd 120 @ 0x00e48e58' -c q \
  "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"

r2 -q -e scr.color=false -c 'pxw 0x80 @ 0x01891798' -c q \
  "$HOME/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.BIN"

python3 -m py_compile tools/analyze_selected_account_state_rows.py

python3 tools/analyze_selected_account_state_rows.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind 0x05 --body-len 62 \
  --frame-order 79358 --frame-order 79542 --frame-order 79684 \
  --show-next-client --next-client-window 3 \
  --decode-kind05-lookup --elf .d1/ps3-capture/EBOOT.1.24.elf \
  --show-words --max-word-offset 0x40
```

Results:

- Static schema row `0x01891798` still labels the descriptor body as
  `actions@0x3c`, `targetPlatform@0x48`, and `vectorConversion@0x54`.
- Routine `0x00e3e54c` constructs a local comparison object for span `0x1f4`,
  calls helpers `0x253a94`, `0x2539c8`, `0x253a60`, and `0x277fd4`, stages a
  generated byte/u16/u16 tuple on the stack, then compares it with the
  expected descriptor data through `0x00e3e318`.
- The focused Xander rows now print:
  `descriptor_fn=build_compare_action_vectorConversion_span_0x1f4:generated_tuple=byte,u16,u16:compare_helper=0x00e3e318`.
- Companion descriptor `0x2a4` remains a copy/dispatch control, and post-accept
  `0x8a` remains a simple `u8_nonzero_diff` comparator. Across durable
  captures, the checked descriptor-family corpus still has six rows total:
  three pre-Xander `0x20000082`, one post-accept `0x2000008a`, one ordinary
  `0x000022a4`, and one short `0x00000082`.

Interpretation: the Xander pre-selector field is more clearly a generated
action-vector comparator, not a passive Tower-load quest marker or direct
wire-field copy. This helps define the next proof path: decode or reproduce
the backing action/vector state that makes the comparator true in the local
branch, rather than replaying unchanged selected-account rows again.

## Addendum: Comparator Argument Flow And Packed Wire Boundary

I traced the compare helper and the local builder helpers that feed the Xander
`0x82` descriptor:

```sh
r2 -q -a ppc -b 64 -e cfg.bigendian=true -e scr.color=false \
  -c 'pd 160 @ 0x00e3e318' -c q .d1/ps3-capture/EBOOT.1.24.elf

r2 -q -a ppc -b 64 -e cfg.bigendian=true -e scr.color=false \
  -c 'pd 80 @ 0x00253a94' \
  -c 'pd 80 @ 0x002539c8' \
  -c 'pd 80 @ 0x00253a60' \
  -c 'pd 100 @ 0x00277fd4' \
  -c q .d1/ps3-capture/EBOOT.1.24.elf
```

Static result:

- `0x00e3e318` compares decoded action objects, not the selected-account row's
  raw bytes. It first compares byte `+0`, then calls `0x00289e7c` on the data
  at decoded object `+0x02`, and only then resolves a nested descriptor before
  comparing substate at decoded object `+0x10`.
- Builder helper `0x00253a94` copies the live object's `+0x54` byte and
  `+0x56` halfword into the generated comparison object.
- Builder helper `0x002539c8` extracts bit 1 from object byte `+0x58`.
- Builder helpers `0x00253a60` and `0x00277fd4` feed the nested
  descriptor/vector comparison path.

I then added `--decode-action-vector-wire` to
`tools/analyze_selected_account_state_rows.py` to make the raw wire boundary
explicit:

```sh
python3 -m py_compile tools/analyze_selected_account_state_rows.py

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

Focused Xander wire result:

```text
frame 79358 after_selector=4210000020ba0575fc810800000000029418000344d0 wire_b0_hi2=0x1 wire_b2d_hi=0xb next=0x0f
frame 79542 after_selector=8210000020ca0575fc81080000000002941800034670 wire_b0_hi2=0x2 wire_b2d_hi=0xc next=0x0f
frame 79684 after_selector=c210000020da0575fc810800000000029418000347e0 wire_b0_hi2=0x3 wire_b2d_hi=0xd next=0x15/c802
```

Corpus result: the durable root still has six matching low-index rows in this
descriptor family: the three pre-Xander `0x20000082` rows, one short
`0x00000082` row, one post-accept `0x2000008a` row, and one ordinary
`0x000022a4` row. No additional durable `0x82`/`0x8a`/`0x2a4` row explains
the visible Xander branch.

Interpretation: the bytes after `body+0x24` are useful packed wire evidence,
but they are not the decoded tuple consumed by the comparator helper. Prior
live mutations already copied the final raw payload words (`+0x28`,
`+0x2c`, tail words, and adjacent suffix bytes) into admitted rows and still
did not make the client choose `0x15/c802`. The next checkable proof needs
decoded backing `actions.vectorConversion` state or a no-peer comparator, not
another raw suffix replay.

## Addendum: Descriptor-Family Branch Outcome Summary

Extended `tools/analyze_selected_account_state_rows.py` with
`--lookup-branch-summary`. The option groups matching selected-account state
rows by decoded `body+0x24` lookup and by the next same-connection
selected-account client request. This turns the Xander descriptor-family
corpus check into a compact branch-outcome report.

Verification:

```sh
python3 -m py_compile tools/analyze_selected_account_state_rows.py

python3 tools/analyze_selected_account_state_rows.py \
  --traffic-root captures/ps3/traffic \
  --any-kind \
  --lookup-low 0x82 --lookup-low 0x8a \
  --lookup-low 0x1a8 --lookup-low 0x1d2 \
  --lookup-low 0x2a4 --lookup-low 0x2f8 \
  --global-summary --summary-word-offset 0x24 \
  --decode-kind05-lookup --decode-action-vector-wire \
  --lookup-branch-summary --next-client-window 3 \
  --elf .d1/ps3-capture/EBOOT.1.24.elf
```

Focused durable-corpus result:

- Six rows match the checked descriptor lows, all selected-account kind `0x05`.
- `raw=0x20000082`, descriptor
  `build_compare_action_vectorConversion_span_0x1f4`, appears three times:
  frames `79358` and `79542` lead to ordinary `0x0f` polls; frame `79684`
  leads to the unique long `0x15/c802` Xander selector.
- `raw=0x00000082` appears once and leads to an ordinary `0x0f` poll.
- `raw=0x000022a4`, descriptor `copy_action_vectorConversion_then_dispatch`,
  appears once and leads to an ordinary `0x0f` poll.
- `raw=0x2000008a`, descriptor `u8_nonzero_diff`, appears once after accept
  and leads to a `0x12` report.
- There are still zero durable wire rows for companion descriptor lows
  `0x1a8`, `0x1d2`, or `0x2f8`.

Interpretation: the final pre-Xander `0x20000082` row is now the only durable
row in this `actions.vectorConversion` descriptor family that branches to
`0x15/c802`. The companion `0x2a4` row remains a descriptor-encoding control
rather than a branch trigger. This strengthens the offline Xander affordance
signature, but it still is not a live visible-toggle proof because replaying
the captured state rows has not made the client derive the Xander selector.

## Addendum: Reproducible VectorConversion Static Dump

Added `--dump-vectorconversion-static` to
`tools/analyze_selected_account_state_rows.py` so the Xander
`actions.vectorConversion` helper cluster and descriptor-table entries can be
audited without manually copying radare2 snippets.

Verification:

```sh
python3 -m py_compile tools/analyze_selected_account_state_rows.py

python3 tools/analyze_selected_account_state_rows.py \
  --elf .d1/ps3-capture/EBOOT.1.24.elf \
  --dump-vectorconversion-static --static-ref-limit 8
```

Key output:

- `0x00253800` (`init_default`) has three direct callers and two BE32 data
  references; it initializes conversion byte `0`, halfword `-1`, flag byte
  `0`, and clears the span.
- `0x0025383c` (`set_conversion_byte`) has eleven direct callers; it sets the
  conversion byte, resets halfword `-1`, and clears the flag byte.
- `0x002539c8` (`get_flag_bit1`) and `0x00253a94`
  (`copy_byte_halfword_tuple`) remain broad helpers with 69 and 68 direct
  callers respectively; broad use is expected and keeps them unsuitable as a
  standalone Xander marker.
- The selected-account descriptor entries all resolve through the same
  `actions@0x3c,targetPlatform@0x48,vectorConversion@0x54` schema family:
  `0x82` Xander compare span `0x1f4`, `0x83` compare span `0x800`,
  `0x1a8`/`0x1d2` flag-input builders, `0x2a4` copy/dispatch, and
  `0x2f8` resolve/compare.

This does not close the NPC visible-toggle deliverable. It does make the next
proof path stricter and reproducible: an actual toggle needs a live branch or
an injected decoded action-vector state, not another raw selected-account row
suffix replay.

## Addendum: Expanded VectorConversion Descriptor-Family Corpus Scan

Reran the durable selected-account descriptor scan with `0x83` included so the
neighboring `build_compare_action_vectorConversion_span_0x800` rows are not
silently excluded:

```sh
python3 tools/analyze_selected_account_state_rows.py \
  --traffic-root captures/ps3/traffic \
  --any-kind \
  --global-summary \
  --summary-word-offset 0x24 --summary-word-offset 0x28 --summary-word-offset 0x2c \
  --decode-kind05-lookup --decode-action-vector-wire \
  --lookup-branch-summary --next-client-window 10 \
  --lookup-low 0x82 --lookup-low 0x83 \
  --lookup-low 0x1a8 --lookup-low 0x1d2 \
  --lookup-low 0x2a4 --lookup-low 0x2f8 \
  --elf /Users/nickgregory/dev/d1/.d1/ps3-capture/EBOOT.1.24.elf
```

Result:

- The broader scan finds 18 rows across 22 durable captures, still all
  selected-account kind `0x05`.
- The added rows are `0x83` compare-span rows, including grouped raw values
  such as `0xd7b20083`, `0xe186c083`, `0x00000083`, and `0x18000083`.
  They decode to `build_compare_action_vectorConversion_span_0x800`, not to
  the Xander `0x1f4` comparator.
- The Xander-specific `0x82` result is unchanged: three
  `raw=0x20000082` rows, with only final frame `79684` branching to the long
  `0x15/c802` selector.
- The only wire `0x2a4` row still branches to an ordinary `0x0f` poll, and
  no durable wire row uses companion producer/resolve lows `0x1a8`, `0x1d2`,
  or `0x2f8`.

Interpretation: vectorConversion descriptor-family traffic is broader than
the Xander rows, but the broader family does not produce the Xander branch.
This narrows the missing proof to the final `0x82` row's decoded backing
state or a no-peer branch comparator, not merely the presence of another
vectorConversion descriptor selector on the wire.

Also retuned `tools/input_examples/orbit_launch_tower.yml` with the extra
final launch-button nudge that matched the manually successful recovery path.
The flow now parses as a 27-step dry run:

```sh
uv run tools/rpcs3ctl.py flow tools/input_examples/orbit_launch_tower.yml --dry-run
```

RPCS3 was not running during this edit, so this is a script-parse and
calibration update only; it still needs a live screenshot-verified run before
being treated as a fully validated Tower-launch flow.

## Addendum: Xander No-Peer Comparator Recheck

Rechecked whether the existing hardware Xander interaction could serve as the
requested no-peer comparator. It cannot: the same `17:12:50..17:14:30`
window around the Xander selector is still peer/world UDP heavy.

Command:

```sh
tshark -r captures/ps3/traffic/20260616-161919/traffic.pcap \
  -Y 'frame.time >= "2026-06-16 17:12:50" && frame.time <= "2026-06-16 17:14:30" && udp' \
  -T fields -E separator=/t \
  -e ip.src -e udp.srcport -e ip.dst -e udp.dstport |
  awk -F '\t' '{print $1":"$2" -> "$3":"$4}' |
  sort | uniq -c | sort -nr | head -30
```

Focused result:

```text
2731 192.168.1.195:3074 -> 73.66.82.134:3074
2617 73.66.82.134:3074 -> 192.168.1.195:3074
  58 192.168.1.195:1001 -> 3.237.246.205:3074
  16 192.168.1.195:3074 -> 68.38.108.158:3074
  16 192.168.1.195:3074 -> 10.0.0.29:3074
```

Interpretation: the existing Xander capture remains valid BAP evidence for
the selected-account branch signature, but it is not a no-peer Tower/Xander
comparator. The visible NPC-toggle proof still needs either a new no-peer
Xander interaction capture, a peer-compatible replay branch, or direct decoded
`actions.vectorConversion` state injection.

## Addendum: Pre-Branch State Window Rerun

Reran the focused selected-account state window around the three
`0x20000082` Xander-family rows:

```sh
python3 tools/analyze_selected_account_state_rows.py captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --any-kind --start 17:12:54 --end 17:13:05 \
  --show-next-client --next-client-window 1 \
  --decode-kind05-lookup --decode-action-vector-wire \
  --elf /Users/nickgregory/dev/d1/.d1/ps3-capture/EBOOT.1.24.elf \
  --show-words --max-word-offset 0x40

python3 tools/analyze_selected_account_state_rows.py captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --kind 0x05 --body-len 62 \
  --frame-order 79358 --frame-order 79542 --frame-order 79684 \
  --diff-by-byte --max-byte-offset 0x40 \
  --show-next-client --next-client-window 1 \
  --decode-kind05-lookup --decode-action-vector-wire \
  --elf /Users/nickgregory/dev/d1/.d1/ps3-capture/EBOOT.1.24.elf
```

Result:

- The final pre-Xander row is still frame `79684`, ctx `222`,
  `raw=0x20000082`; it is the only one followed by the long `0x15/c802`
  selector.
- The preceding `0x20000082` rows, frames `79358` and `79542`, lead to
  ordinary `0x0f` polls.
- Byte-level differences among those rows stay concentrated in local
  sequence/state bytes (`+0x04`, `+0x05`, `+0x12`, `+0x17`) and packed
  action-vector bytes (`+0x28`, `+0x2d`, `+0x3c`, `+0x3d`):
  `42100000`/`20ba`/`344d0`, `82100000`/`20ca`/`34670`, and
  `c2100000`/`20da`/`347e0`.
- Immediately preceding rows include ordinary kind-`0x05` state updates and
  no durable companion wire row for descriptor lows `0x1a8`, `0x1d2`, or
  `0x2f8`.

Also reran the materializer family summary:

```sh
python3 tools/analyze_selected_account_materializers.py captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:10:00 --end 17:15:00 \
  --family-summary --family-min-count 1 --previous-client-window 1
```

For family `0x05401d16/0x40aff800`, ordinary rows use `w10=0x620`,
`w14=0x4a000000`, and `w1c=0x60000000`; the Xander offer materializer at
frame `79696` uses `w10=0x640`, `w14=0x10000000`, and `w1c=0x00082280`, and
is preceded by the long `0x15/c802`.

Interpretation: the missing ingredient remains decoded
`actions.vectorConversion` backing state. The durable BAP corpus does not
expose an earlier companion producer row that can be replayed as a simple
visible NPC-toggle proof.

## Addendum: Selected-Account Burst Branch Grouping

Added `tools/analyze_selected_account_bursts.py` to group selected-account
server rows by the next same-connection selected-account client request. This
keeps branch outcome attached to the response burst that preceded it instead
of reading isolated state rows.

Focused Xander command:

```sh
python3 tools/analyze_selected_account_bursts.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --start 17:12:54 --end 17:13:05 \
  --lookup-low 0x82 \
  --elf /Users/nickgregory/dev/d1/.d1/ps3-capture/EBOOT.1.24.elf
```

Result:

- Phase 1: frame `79358`, `raw=0x20000082`, `b0=0x42`,
  `b2d_hi=0xb`, tail `0x44d0`, followed by ordinary kind `0x0f`.
- Phase 2: frame `79542`, `raw=0x20000082`, `b0=0x82`,
  `b2d_hi=0xc`, tail `0x4670`, followed by ordinary kind `0x0f`.
- Phase 3: frame `79684`, `raw=0x20000082`, `b0=0xc2`,
  `b2d_hi=0xd`, tail `0x47e0`, followed 25.2 ms later by the unique long
  kind `0x15` request with suffix `000000c80200000000000000`.

The unfiltered focused window shows the frame `79620..79645` entity/action
updates are a separate seven-row burst that leads to another ordinary `0x0f`
poll. The final `0x82` phase is therefore not simply "the last row in a large
surrounding burst"; it is its own short pre-branch response immediately before
the Xander selector.

Corpus check:

```sh
python3 tools/analyze_selected_account_bursts.py \
  --traffic-root captures/ps3/traffic \
  --lookup-low 0x82 --only-nonempty --branch-kind 0x15 \
  --elf /Users/nickgregory/dev/d1/.d1/ps3-capture/EBOOT.1.24.elf
```

This prints exactly one burst across the durable traffic root: the known
`20260616-161919` frame `79684 -> 79687` Xander branch.

Interpretation: burst grouping makes the strongest packet-side Xander
classifier simpler and harder to misread: `index=0x82` alone is not enough,
but the third action-vector ramp phase immediately before `0x15/c802` is
unique in the durable corpus. It still does not close the visible NPC-toggle
deliverable, because prior live raw-row and field-mutation probes did not make
the client derive that selector.
