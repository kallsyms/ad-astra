#!/usr/bin/env python3
"""Compare the actual fresh grant publisher with an independent retail item."""
import hashlib
import json
from pathlib import Path
import sys

OWN = Path(__file__).resolve().parent
REPO = OWN.parents[3]
sys.path.insert(0, str(REPO / "tools"))
from analyze_bap7b_capture import parse_bap7b_payload
from decode_bap_schema_bits import BitReader
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient


def sha(data):
    return hashlib.sha256(data).hexdigest()


class Reader(BitReader):
    def u(self, width):
        return self.read_uint(width)


def main():
    raw = REPO / ".d1/runlogs/power-origin001/actual-producer003.json"
    producer = json.loads(raw.read_text())
    retail = json.loads((REPO / "v2/internal/bap/testdata/guardian-first-weapon-retail.json").read_text())
    expected = bytes.fromhex(retail["body_hex"])
    assert sha(expected) == retail["body_sha256"]
    image = ElfImageClient(REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf", 0x10000)
    assert sha(image.data) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    decoder = NativeSchemaReader(image)
    matches = []
    for publication in producer["successful_publications"]:
        payload = bytes.fromhex(publication["payload_hex"])
        for parent in parse_bap7b_payload({}, payload):
            for child in parent.children:
                if child.token != 0x0eb6ac38 or child.key != int(producer["fresh_weapon_key"], 16):
                    continue
                reader = Reader(child.payload)
                fields = decoder.read(reader, 0x80801732)
                bits = reader.nbit
                padding = len(child.payload) * 8 - bits
                assert padding == 2 and reader.u(padding) == 0
                assert fields[0]["value"] == child.key and fields[3]["value"] == 36366
                levels = [value["value"] - bias for value, bias in zip(
                    fields[2]["value"], [0x80000000, 0x80000000, 0x8000])]
                assert levels == [1, 1, 0]
                # Presence bit0 is held; replace only the following 64 key bits.
                shift = len(child.payload) * 8 - 65
                key_mask = ((1 << 64) - 1) << shift
                retail_key = 0x60000019d4579372
                normalized = ((int.from_bytes(child.payload, "big") & ~key_mask)
                              | retail_key << shift).to_bytes(len(child.payload), "big")
                assert normalized == expected
                matches.append(dict(token="0eb6ac38", schema="80801732", key=f"{child.key:016x}",
                                    parent_type=parent.parent_type, native_levels=levels,
                                    complete_body_hex=child.payload.hex(), body_sha256=sha(child.payload),
                                    body_bytes=len(child.payload), consumed_bits=bits, zero_padding_bits=padding,
                                    whole_publication_sha256=sha(payload), whole_publication_bytes=len(payload),
                                    identity_normalized_body_equals_retained_retail=True))
    assert len(matches) == 1
    item = next(value for value in producer["items_after"]
                if value["runtime_key_hex"] == producer["fresh_weapon_key"])
    assert item["power_level"] == 5
    result = dict(scope="Actual offline Guardian retry/delivery and ordinary main publisher; no live session claim",
                  source_execution="execution003.json", raw_synthetic_input_sha256=sha(raw.read_bytes()),
                  canonical_decoder_patch_manifest="progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json",
                  prior_fresh_levels=[5, 0, 0], corrected_fresh_levels=[1, 1, 0], stored_power_held=5,
                  retail_source=retail["source"], retail_frame=retail["frame"], retail_body_sha256=sha(expected),
                  actual_native=matches[0],
                  limits=["Capture-backed Guardian recipe only; arbitrary grants retain their prior policy",
                          "Installed pickup identifies the event/model, not an embedded creation recipe",
                          "No global Attack/Defense formula or required-level derivation"])
    (OWN / "native-proof003.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"complete_native_body_matches_retail_after_identity_normalization": True,
                      "levels": [1, 1, 0], "stored_power": 5}))


if __name__ == "__main__":
    main()
