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
