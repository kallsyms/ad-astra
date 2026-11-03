"""Prepare exact Hair2 replay inputs, state guards and one conditional literal derivative."""
import gzip
import hashlib
import json
from pathlib import Path

import inspect_rrc_v6 as rrc
import qualify_hair_draw001 as qualifier


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/identity-hair2-attachment046/evidence")
SOURCE = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/identity")
CAPTURE = SOURCE / "hair-rsx001/capture.rrc.gz"
PALETTES = SOURCE / "re-hair-material-001/hair-palette-data-extract-035"
METHODS = [0x200, 0x204, 0x208, 0x210, 0x214, 0x218, 0x220,
           0x324, 0x328, 0x32c, 0x330, 0x334, 0x338, 0x348,
           0x34c, 0x350, 0x354, 0x358, 0x370, 0x380, 0x8c0, 0x8c4,
           0xa6c, 0xa70, 0xa74, 0x1830, 0x1834, 0x183c, 0x1d60]


def sha(data):
    return hashlib.sha256(data).hexdigest()


def encoded(canonical):
    assert len(canonical) == 16
    return b"".join(canonical[i + 2:i + 4] + canonical[i:i + 2] for i in range(0, 16, 4))


def program(parsed, data, state):
    start, size = parsed["contents"][parsed["blocks"][state]["data_state"]]
    return start, data[start:start + size]


def main():
    assert not ROOT.joinpath("inputs002.json").exists()
    raw = CAPTURE.read_bytes()
    assert sha(raw) == "5671e979bc6834b651feb7edbc4aeaa2436f3a8de68fea4580ac5f7c235b982f"
    data = gzip.decompress(raw)
    assert len(data) <= rrc.MAX_BYTES
    parsed = rrc.parse(data)
    registers, _, _, _ = qualifier.reconstruct(parsed, 10284)
    start, baseline = program(parsed, data, 5268)
    assert len(baseline) == 1040
    assert sha(baseline) == "62abe78600471d93d7999c1448745983901c2dd6c5c2f18371cdb6072602b9c1"
    assert parsed["blocks"][5268] == {"offset": 0x0dde7f80, "location": 0, "data_state": 5267}
    assert [key for key, row in parsed["blocks"].items() if row["data_state"] == 5267] == [5268]
    applications = [i for i, (_, _, states) in enumerate(parsed["commands"]) if 5268 in states]
    assert applications == [10284, 10513]

    assert registers[0x8e4 // 4] == 0x0dde7f81
    assert registers[0x1ff0 // 4] == 0x4187
    assert all(registers[method // 4] == 0 for method in (0x328, 0x348, 0x380, 0xa70))
    assert registers[0x1830 // 4] == 0x405 and registers[0x183c // 4] == 1

    # Independently captured native 2417 input validates the same encoding.
    with gzip.open(SOURCE / "hair-hover002/B/attempt002/capture.rrc.gz", "rb") as source:
        captured_data = source.read(rrc.MAX_BYTES + 1)
    assert len(captured_data) <= rrc.MAX_BYTES
    captured = rrc.parse(captured_data)
    assert 5269 in captured["commands"][11111][2]
    _, actual_2417 = program(captured, captured_data, 5269)
    assert len(actual_2417) == 1040
    palette_paths = {
        2414: PALETTES / "80a72ece_ref-80801af4_type-10_subtype-00.bin",
        2417: PALETTES / "80a6f813_ref-80801af4_type-10_subtype-00.bin",
        2486: SOURCE / "hair-hover002/setup/max-contrast-source003/children/80a6bfd5_ref-80801af4_type-10_subtype-00.bin",
    }
    palettes = {key: path.read_bytes() for key, path in palette_paths.items()}
    assert baseline[272:288] == encoded(palettes[2414][0x80:0x90])
    assert actual_2417[272:288] == encoded(palettes[2417][0x80:0x90])
    replacement = encoded(palettes[2486][0x80:0x90])
    changed = bytearray(data)
    changed[start + 272:start + 288] = replacement
    assert rrc.parse(changed) == parsed
    differences = [i for i, (a, b) in enumerate(zip(data, changed)) if a != b]
    assert differences and all(start + 272 <= i < start + 288 for i in differences)
    derived = gzip.compress(changed, mtime=0)
    target = ROOT / "derived002"
    target.mkdir()
    target.joinpath("capture-palette2486.rrc.gz").write_bytes(derived)
    target.joinpath("baseline-program.fp").write_bytes(baseline)
    target.joinpath("expected-program.fp").write_bytes(changed[start:start + 1040])
    result = {
        "status": "CPU inputs prepared; treatment conditional on a readable native baseline",
        "target_command": 10284, "memory_state": 5268, "data_state": 5267,
        "shared_program_applications": applications,
        "selected_readback_is_first_application": True,
        "later_draw10513_also_receives_changed_literal": True,
        "amendment": "Root approved the exact shared-program boundary after the initial unique-command refusal. Readback selects only10284; capture iteration and held preconditions must be recorded. No full-frame attribution.",
        "base_capture": str(CAPTURE), "base_capture_sha256": sha(raw),
        "derived_capture": str(target / "capture-palette2486.rrc.gz"), "derived_capture_sha256": sha(derived),
        "baseline_program_sha256": sha(baseline), "treatment_program_sha256": sha(changed[start:start + 1040]),
        "program_bytes": 1040, "literal_index16B": 17,
        "patch": {"serialized_offset": start + 272, "extent_bytes": 16,
                  "old_raw": baseline[272:288].hex(), "new_raw": replacement.hex(),
                  "differing_bytes": len(differences)},
        "all_other_uncompressed_bytes_identical": True,
        "expected_state": {hex(method): registers[method // 4] for method in METHODS},
        "palette_sources": [{"selector": key, "source": str(palette_paths[key]), "asset_sha256": sha(value),
                             "canonical_vector": value[0x80:0x90].hex(), "vector_sha256": sha(value[0x80:0x90])}
                            for key, value in palettes.items()],
        "ROP": "Both stencil faces disabled, depth writes disabled, depth test on, back cull. No Hair1 bit2 requirement inherited.",
        "scope": "One literal-only native render diagnostic; no live 2486 field publication or final-screen equivalence.",
    }
    ROOT.joinpath("inputs002.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({key: result[key] for key in ("status", "baseline_program_sha256", "treatment_program_sha256", "patch")}))


if __name__ == "__main__":
    main()
