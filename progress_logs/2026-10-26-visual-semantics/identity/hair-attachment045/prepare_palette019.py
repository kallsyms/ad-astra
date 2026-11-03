"""Derive one immutable capture with only two source-qualified Hair1 literals changed."""
import gzip
import hashlib
import json
from pathlib import Path

import inspect_rrc_v6 as rrc


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/identity-hair-attachment045/evidence")
CAPTURE = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/identity/hair-rsx001/capture.rrc.gz")
PALETTES = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/identity/re-hair-material-001/hair-palette-data-extract-035")
BRIGHT = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/identity/hair-hover002/setup/max-contrast-source003/children/80a6f11f_ref-80801af4_type-10_subtype-00.bin")
BASE_SHA = "96093ace32e5006369e5304d056dcb31043a9c1cb6abbf1182d4dec26754ddb1"


def sha(data):
    return hashlib.sha256(data).hexdigest()


def encode_vector(canonical):
    assert len(canonical) == 16
    return b"".join(canonical[i + 2:i + 4] + canonical[i:i + 2] for i in range(0, 16, 4))


def main():
    destination = ROOT / "derived019"
    assert not destination.exists(), "Exclusive derivative required"
    compressed = CAPTURE.read_bytes()
    assert sha(compressed) == "5671e979bc6834b651feb7edbc4aeaa2436f3a8de68fea4580ac5f7c235b982f"
    data = gzip.decompress(compressed)
    assert len(data) <= rrc.MAX_BYTES
    parsed = rrc.parse(data)
    block = parsed["blocks"][5128]
    assert block == {"offset": 0x0dd6a1c0, "location": 0, "data_state": 5127}
    start, size = parsed["contents"][5127]
    assert start == 58054597 and size == 2016
    assert [key for key, row in parsed["blocks"].items() if row["data_state"] == 5127] == [5128]
    assert [i for i, (_, _, states) in enumerate(parsed["commands"]) if 5128 in states] == [7094]
    base_program = data[start:start + size]
    assert sha(base_program) == BASE_SHA
    assert base_program == ROOT.joinpath("probe017/program.fp").read_bytes()
    captured_treatment = ROOT.joinpath("program-H1B-2416.fp").read_bytes()
    assert sha(captured_treatment) == "1a50d77b08f3103beb15de5c9a2416592c2d096ca7713cb34904a28009fb827c"

    baseline_asset = PALETTES / "80a7361d_ref-80801af4_type-10_subtype-00.bin"
    captured_asset = PALETTES / "80a6eff9_ref-80801af4_type-10_subtype-00.bin"
    baseline = baseline_asset.read_bytes()
    captured = captured_asset.read_bytes()
    bright = BRIGHT.read_bytes()
    changed = bytearray(data)
    patches = []
    for slot, asset_offset in ((93, 0x80), (105, 0x90)):
        relative = slot * 16
        assert base_program[relative:relative + 16] == encode_vector(baseline[asset_offset:asset_offset + 16])
        assert captured_treatment[relative:relative + 16] == encode_vector(captured[asset_offset:asset_offset + 16])
        old = base_program[relative:relative + 16]
        new = encode_vector(bright[asset_offset:asset_offset + 16])
        changed[start + relative:start + relative + 16] = new
        patches.append({"literal_16B_index": slot, "serialized_offset": start + relative,
                        "bytes": 16, "old_raw": old.hex(), "new_raw": new.hex(),
                        "palette_canonical_BE": bright[asset_offset:asset_offset + 16].hex()})
    allowed = {i for row in patches for i in range(row["serialized_offset"], row["serialized_offset"] + 16)}
    differences = [i for i, (old, new) in enumerate(zip(data, changed)) if old != new]
    assert differences and all(i in allowed for i in differences)
    reparsed = rrc.parse(changed)
    assert reparsed == parsed, "Container structure or captured commands changed"
    program = bytes(changed[start:start + size])
    output = gzip.compress(changed, mtime=0)
    destination.mkdir()
    destination.joinpath("capture-Hair1-2476.rrc.gz").write_bytes(output)
    destination.joinpath("expected-program.fp").write_bytes(program)
    result = {
        "status": "Prepared immutable diagnostic derivative; not replayed",
        "base_capture": str(CAPTURE), "base_capture_sha256": sha(compressed),
        "derived_capture": str(destination / "capture-Hair1-2476.rrc.gz"),
        "derived_capture_sha256": sha(output), "derived_compressed_bytes": len(output),
        "base_program_sha256": BASE_SHA, "expected_program_sha256": sha(program),
        "target": {"command": 7094, "memory_state": 5128, "data_state": 5127,
                   "payload_start": start, "payload_bytes": size, "only_linked_command": True},
        "patches": patches, "replacement_extent_bytes": 32, "differing_bytes": len(differences),
        "all_other_uncompressed_bytes_identical": True,
        "encoding_checks": "Halfword transform matches both independently captured2413 and2416 literals against their installed palette assets.",
        "authored_treatment": {"selector": 2476, "source": str(BRIGHT), "sha256": sha(bright),
                               "route": "Prior hair-hover003-plan Human/Masculine row32 ordinal4 channel1; same legal selector was delivered in complete native H1B003."},
        "held": "All other captured program bytes, commands, registers, memory payloads, geometry, textures and addresses.",
        "acceptance_guard": "Compare selected-draw outputs only with matching pre-draw depth/stencil and colors in the measured region. No original-frame/compositor equivalence or appearance-field name promotion.",
        "scope": "Private replay input diagnostic. Only two literal vectors from authored palette2476 replace the already qualified palette2413 vectors; no whole2416 program or shader instruction substitution.",
    }
    destination.joinpath("manifest019.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({key: result[key] for key in ("status", "replacement_extent_bytes", "differing_bytes", "expected_program_sha256")}))


if __name__ == "__main__":
    main()
