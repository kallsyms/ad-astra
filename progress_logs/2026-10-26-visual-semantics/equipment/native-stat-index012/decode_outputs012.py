#!/usr/bin/env python3
"""Decode private producer outputs with the pinned native descriptor reader."""
import hashlib
import json
from pathlib import Path
import re
import sys

OWN = Path(__file__).resolve().parent
sys.path.insert(0, str(OWN.parent / "power-origin001"))
import decode_creation003 as common


def differences(before, after, path=""):
    if type(before) is not type(after):
        return [{"path": path, "before": before, "after": after}]
    if isinstance(before, dict):
        assert before.keys() == after.keys()
        return [row for key in before for row in differences(before[key], after[key], f"{path}/{key}")]
    if isinstance(before, list):
        assert len(before) == len(after)
        return [row for index in range(len(before))
                for row in differences(before[index], after[index], f"{path}/{index}")]
    return [] if before == after else [{"path": path, "before": before, "after": after}]


def main():
    receipt = json.loads((OWN / "execution013.json").read_text())
    assert receipt["compile_exit_code"] == receipt["test_exit_code"] == 0
    log = (OWN / "focused013.log").read_text()
    bodies = {}
    for match in re.finditer(r"VISUAL_STAT_INDEX_BODY (original|A2|A|B) ([0-9a-f]+)$", log, re.M):
        assert match[1] not in bodies
        bodies[match[1]] = bytes.fromhex(match[2])
    assert set(bodies) == {"original", "A", "B", "A2"}
    assert common.sha(bodies["original"]) == "9fb7649c6dcda3df7a51d27c8e7ae83a93af43b9d1d8791bc3dc00607128d4a9"
    image = common.ElfImageClient(common.REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf", 0x10000)
    assert common.sha(image.data) == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    decoder = common.NativeSchemaReader(image)
    fields, records = {}, {}
    for leg, body in bodies.items():
        reader = common.Reader(body)
        fields[leg] = decoder.read(reader, 0x808017fd)
        padding = len(body) * 8 - reader.nbit
        assert 0 <= padding <= 7 and reader.u(padding) == 0
        vector = fields[leg][3]["value"][13]["value"]
        assert len(vector) == 16
        pairs = [[entry[0]["value"][0]["value"] - 128,
                  entry[0]["value"][1]["value"] - 0x80000000] for entry in vector]
        want_index = -1 if leg == "B" else 11
        assert pairs[0] == [want_index, 2 if leg == "original" else 100]
        assert sum(index == 11 for index, _ in pairs) == (0 if leg == "B" else 1)
        records[leg] = {"bytes": len(body), "sha256": common.sha(body),
                        "decoded_bits": reader.nbit - padding, "zero_padding_bits": padding,
                        "primary_pairs": pairs}
    index_path = "/3/value/13/value/0/0/value/0/value"
    value_path = "/3/value/13/value/0/0/value/1/value"
    assert differences(fields["original"], fields["A"]) == [
        {"path": value_path, "before": 0x80000002, "after": 0x80000064}]
    assert differences(fields["A"], fields["B"]) == [
        {"path": index_path, "before": 139, "after": 127}]
    assert bodies["A"] == bodies["A2"]
    result = {"status": "offline-producer-qualified-no-live-effect-claim",
              "field": "NativeStat.Index", "outputs": records,
              "A_to_B": differences(fields["A"], fields["B"]),
              "A2_complete_body_restores_A": True, "Value100_held": True,
              "other15_entries_and_all_other_World_fields_held": True,
              "source_fixture_to_A": "Only the established diagnostic Value2-to100 preparation; held in A/B/A2.",
              "test_log_sha256": hashlib.sha256(log.encode()).hexdigest(),
              "canonical_decoder_manifest": "progress_logs/patch_manifests/ps3-capture/EBOOT.1.24.ca.elf.patches.json",
              "limits": ["Actual whole-write/native-cache/ordinary-hit/original evidence remains required",
                         "Matched fresh fixture lifetimes are not an in-place same-actor ABA"]}
    (OWN / "producer-native-proof013.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"sole_native_delta": result["A_to_B"], "Value100_held": True,
                      "A2_complete_body_restores_A": True}))


if __name__ == "__main__":
    main()
