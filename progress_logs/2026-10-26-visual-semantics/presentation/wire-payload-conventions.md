# Record payload and hash conventions

2026-10-26 clarification. Existing raw evidence and the established decoder
hash behavior are preserved.

`tools/analyze_story_sensors.py:sensor_records` returns two representations of
the same meaningful record bits:

- `payload_hex` is MSB-first, left-aligned in whole bytes, with zero padding in
  the unused trailing bits. This is the representation consumed by `Bits`.
- `sha256` hashes the meaningful bit value as a right-aligned unsigned integer
  in `ceil(bits / 8)` big-endian bytes. It includes leading zero padding instead
  of trailing padding. It is consequently not generally the hash of
  `bytes.fromhex(payload_hex)`.

The F32 records here contain 2 wrapper bits before native schema 80802a1b:
authority reset, then authority present. Read these first. When authority is
present, invoke `NativeSchemaReader.read` at bit offset 2. Starting the native
schema at bit 0 instead interprets those wrapper bits as field-presence data.
These F32 controllers have no trailing sense schema; a complete decode ends at
the recorded meaningful bit count.

For marker case 005, each record has 2481 meaningful bits in 311 bytes, leaving
7 unused trailing bits in `payload_hex`. The isolated Kind change is raw
10 to 1, and the restored meaningful bits and left-aligned bytes are identical
to the original. Exact hashes of both representations and their source frames
are in `P01-marker-hash-clarification-005.json`.

Reproduce the established hash without changing the decoder:

```python
payload = bytes.fromhex(record["payload_hex"])
padding = len(payload) * 8 - record["bits"]
value = int.from_bytes(payload, "big") >> padding
right_aligned = value.to_bytes(len(payload), "big")
assert sha256(right_aligned).hexdigest() == record["sha256"]
left_aligned_sha256 = sha256(payload).hexdigest()
```

This convention applies to records extracted with the same established helper
in the Phase, timer and marker evidence. Whole selected-response/body hashes and
original image hashes use their actual byte representations as stated in each
artifact. Re-encoded retained authority in private probe receipts remains
separate from original S05 wire evidence.
