# 2026-06-18 Quest State Analyzer

Added `tools/analyze_quest_state_refs.py` as a read-only wrapper over the
selected-character ref and runtime-row helpers. The tool reports:

- full selected-load quest-like refs from raw `eb4b8439` scans;
- generated `0x0388`/`0x0321` quest/update exchanges;
- `0x0eb6ac38` runtime row compact kind, tail selector, embedded-key match,
  and tombstones;
- the current short `0x60000019d42416a9` objective/progression tuple shape.

Verification:

```sh
python3 -m py_compile tools/analyze_quest_state_refs.py

python3 tools/analyze_quest_state_refs.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  captures/ps3/traffic/20260616-172247/decrypted/decrypted_bap.jsonl \
  --no-events

python3 tools/analyze_quest_state_refs.py \
  captures/ps3/traffic/20260616-161919/decrypted/decrypted_bap.jsonl \
  --no-snapshots
```

Snapshot comparison result:

- `20260616-161919` context `2`, seq `0x3`, has two quest-like full-load raw
  refs in the `0x9700..0x98ff` range:
  `0x975b/0x60000019d45798ec` with metadata `1,31,0`, and
  `0x9773/0x60000019d457a51a` with metadata `1,20,0`.
- `20260616-172247` context `2`, seq `0x1af`, has seven quest-like full-load
  raw refs in the same range:
  `0x98ba`, `0x9775`, `0x98c1`, `0x97c2`, `0x972c`, `0x98f3`, and `0x9887`.
  The bit positions are contiguous from `0xc60b` through `0xca49`, matching
  known sparse slots `278..284`.

Generated-event result from `20260616-161919`:

- The `16:27:17.045` `0x0388` request, request context `99`, response context
  `24`, reproduces the `Nothing Left but the Fall` progression bundle:
  tombstone `0x60000019d5b1808f`, objective tuple `5210/2000/2000` on
  `0x60000019d42416a9`, new runtime row `0x60000019d5a40af6` with compact
  kind `0x98b5` and tail `0x1b3b`, selected slot `278` metadata `-,61,-`, and
  selected-body counter tuple hits for `5210/2000/2000` and `2000/2000/2000`.
- The `17:14:04.663` `0x0388` request, request context `1080`, response
  context `697`, reproduces Xander quest accept: selected slot `282`, compact
  kind `0x972c`, key `0x60000019d5b18973`, metadata `1,92,-`, runtime tail
  `0x0d93`.
- The `17:15:57.878` `0x0388` request shows `0x98b9` is a transient slot-`278`
  quest-like row before `0x98ba`, not the slot-`283` `0x98f3` row.
