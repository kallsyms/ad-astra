# ItemOrder original-evidence review

The immutable archive is on a3950x at `/mnt/nas/srv/tmp/d1-visual-semantics-20261026/equipment/trial-009/reference-item-order-002`. Its manifest SHA256 is `c2eee327afff937f8643c967fed0ffe9b316ecaba6788516f3c5ce927e209ee4`. See `archive-verification-002.json` for the independent file verification. This document was added after sealing; it does not change the archived originals.

Use `phase-A/decrypted_bap.frozen.jsonl`, `phase-B/decrypted_bap.frozen.jsonl` and `phase-A2/decrypted_bap.frozen.jsonl`. The complete selected admissions are original frames 40, 64 and 44 respectively. They are server-to-client id 123 resources, child token `eb4b8439`, key `200000000ef35ec8`, and body length 12901 bytes. The same token/key also has sparse siblings; those are not complete selected snapshots.

From the repository, use the original `children` envelope reader in `equipment/inspect_equip_trace.py` and the independent exact-ELF reader in `tools/offline_schema_record.py`. The decoder's imports also need the repository's `tools` directory. The corresponding source files are copied into the archive's `source` directory for provenance. The original native source is the pristine ELF with SHA256 `c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8`; the qualified boot ELF has identical relevant schema bytes.

```python
Reader.u = Reader.uint
native = NativeSchemaReader(ElfImageClient(elf_path, 0x10000))
for row in original_jsonl_rows:
    if row.get("direction") != "server_to_client" or row.get("id") != 123:
        continue
    for parent, parent_key, sequence, flags, token, key, body in children(
        bytes.fromhex(row["payload_hex"])
    ):
        if (row["frame_order"] == wanted_frame
                and token == 0xEB4B8439
                and key == 0x200000000EF35EC8
                and len(body) == 12901):
            fields = native.read(Reader(body), 0x80801714)
            references = fields[3]["value"][1]["value"]
            header = fields[3]["value"][0]["value"] - 0x80000000
            khv_order = references[93][0]["value"][3]["value"] - 0x80000000
            trax_order = references[95][0]["value"][3]["value"] - 0x80000000
```

Schema `80801743` is the direct wrapper of `80801714`; it adds no wire field. A/B/A2 header values are all 59. The two orders are `(57,40)`, `(40,57)`, `(57,40)`. Compare the entire decoded body, rather than only those leaves: the sole A-to-B paths are `/3/value/1/value/93/0/value/3/value` and `/3/value/1/value/95/0/value/3/value`. Changed body bits are 17339, 17343, 17701 and 17705. The complete A2 body equals A; SHA256 is `c725adcf91b4ff2bb62d1374fee56ebd9856461127f8200337b0836b2284ea75`. B is `ac1ff8e839da51d363342481d3445a08cc3913729c0683673fee471d55edc436`.

The six readable original tooltips are:

| Phase | Khvostov 7G-02 | Trax Callum II |
| --- | --- | --- |
| A | `client/937-order2-A-Khv-correct/002-wait.png` | `client/938-order2-A-Trax-correct/002-wait.png` |
| B | `client/946-order2-B-Khv-hover/002-wait.png` | `phase-B/character-pair-flow/012-wait.png` |
| A2 | `phase-A2/character-pair-flow/012-wait.png` | `client/953-order2-A2-Trax-hover/002-wait.png` |

B and A2 have unobscured grids at `character-pair-flow/016-wait.png`. A's earlier `phase-A/character-pair-flow/004-wait.png` shows the drawer with the Marshal tooltip. A's later neutral movement stalled after both target tooltips had qualified; it is not an unobscured neutral control. Original unintended hovers and initial setup failure are preserved separately.

`background-publication-qualification.json` identifies the varying sparse selected fields 7 and 9/14, and compact activity field 4. No later selected reference field 3 overwrites the measured state. All other S7b child hash multisets match, but the complete streams, participation timing and counts do not. `local-account.updated_at` and four lifecycle tables change normally; all other semantic DB fields are held. The private DBs remain on the owned host. NextItemOrder's independent allocation role receives no visible acceptance from this control.
