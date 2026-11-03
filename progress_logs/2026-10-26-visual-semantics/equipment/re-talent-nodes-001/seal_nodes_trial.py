"""Seal the closed Nodes editor comparison without altering its originals."""

import collections
import hashlib
import json
from pathlib import Path


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
BASE = ROOT / "evidence/cases/eq-talent-nodes-001"
LABELS = ("A-recovery001", "B", "A2")


def digest(data):
    return hashlib.sha256(data).hexdigest()


def differences(left, right, path=""):
    if type(left) is not type(right):
        return [{"path": path, "A": left, "B": right}]
    if isinstance(left, dict):
        result = []
        for key in sorted(left.keys() | right.keys()):
            result.extend(differences(left.get(key), right.get(key), path + "/" + key))
        return result
    if isinstance(left, list):
        if len(left) != len(right):
            return [{"path": path, "A": left, "B": right}]
        result = []
        for index, (a, b) in enumerate(zip(left, right)):
            result.extend(differences(a, b, path + "/" + str(index)))
        return result
    return [] if left == right else [{"path": path, "A": left, "B": right}]


def main():
    result = {"phase_labels": list(LABELS), "native_comparison": {}, "phases": {}}
    for family in ("item", "world", "selected"):
        bodies = [(BASE / label / "native-final" / (family + ".body.bin")).read_bytes() for label in LABELS]
        decoded = [json.loads((BASE / label / "native-final" / (family + ".native.json")).read_text()) for label in LABELS]
        delta = differences(decoded[0], decoded[1])
        assert bodies[0] == bodies[2], family
        if family == "item":
            assert delta == [{"path": "/4/value/3/value/16/0/value", "A": 1, "B": 0}], delta
        else:
            assert bodies[0] == bodies[1] and not delta, family
        bits = [index * 8 + bit for index, (a, b) in enumerate(zip(bodies[0], bodies[1]))
                for bit in range(8) if (a ^ b) & (1 << (7 - bit))]
        result["native_comparison"][family] = {
            "bytes": [len(body) for body in bodies], "sha256": [digest(body) for body in bodies],
            "A_B_native_differences": delta, "A_B_changed_bits_MSB0": bits,
            "A2_full_body_equals_A": True,
        }
    for label in LABELS:
        case = BASE / label
        prep = json.loads((case / "preparation-receipt.json").read_text())
        closed = json.loads((case / "closed-state-receipt.json").read_text())
        restore = json.loads((case / "restoration-receipt.json").read_text())
        trace = (case / "traces/decrypted_bap.jsonl").read_bytes()
        assert digest(trace) == closed["trace_sha256"]
        client = collections.Counter()
        for line in trace.splitlines():
            frame = json.loads(line)
            if frame.get("direction") == "client_to_server":
                client[(frame.get("id"), frame.get("payload_hex", "")[:4])] += 1
        # Generated native equip, purchase and switch requests use id 0x0a.
        assert not any(client[(10, token)] for token in ("0193", "0321", "0322")), client
        result["phases"][label] = {
            "node16": prep["node16"], "source_db_sha256": prep["source_db_sha256"],
            "sole_input_delta": prep["sole_input_delta"], "changed_preparation_tables": prep["changed_tables"],
            "original_native": json.loads((case / "native-final/receipt.json").read_text())["full_originals"],
            "closed_receipt": closed, "restoration_receipt": restore,
            "client_record_counts": [{"id": key[0], "payload_prefix": key[1], "count": count}
                                     for key, count in sorted(client.items())],
            "no_generated_equip_purchase_switch_requests": True,
        }
    result["scope"] = (
        "The same received Nodes[16] byte changes the named Pulse editor prompt and node presentation. "
        "This does not by itself validate an acquired-count interpretation, legal mutual-exclusion state, "
        "selected ability, gameplay effect, purchase or switch enforcement. Normal session/account/counter "
        "differences are retained; complete DB and stream equality is not claimed."
    )
    with (BASE / "native-comparison.json").open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    files = []
    for path in sorted(BASE.rglob("*")):
        assert not path.is_symlink(), path
        if not path.is_file() or "__pycache__" in path.parts:
            continue
        data = path.read_bytes()
        files.append({"path": str(path.relative_to(BASE)), "bytes": len(data), "sha256": digest(data)})
    manifest = {"version": 1, "files": files, "count": len(files), "bytes": sum(row["bytes"] for row in files)}
    encoded = (json.dumps(manifest, indent=2) + "\n").encode()
    with (BASE / "manifest.json").open("xb") as stream:
        stream.write(encoded)
    print(json.dumps({"manifest_sha256": digest(encoded), "count": manifest["count"], "bytes": manifest["bytes"],
                      "native_comparison": result["native_comparison"]}, indent=2))


if __name__ == "__main__":
    main()
