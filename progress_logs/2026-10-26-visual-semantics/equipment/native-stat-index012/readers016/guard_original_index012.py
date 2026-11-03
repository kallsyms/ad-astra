"""Require actual complete World/item packets matching the prequalified producer."""
import argparse
import hashlib
import json
from pathlib import Path

from analyze_bap7b_capture import parse_bap7b_payload
from canonical_decoder012 import canonical_decoder
from decode_bap_schema_bits import BitReader

INPUTS = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment/publicslots001/server/stat-index012")
SERVER_EVIDENCE = Path("/mnt/nas/srv/tmp/d1-visual-semantics-20261026/equipment/native-stat-index012/runtime012/retry016")
ITEM_SHA = "9630c9dcfa101f301a535e9dfda982e89ff2881045ee0a7a81d50b8c06a6cf4c"
PROOF_SHA = "f3ef61a1216b3e17c183103dae956ba6491a225d698e85cfd53e2992847cc2ab"


class Reader(BitReader):
    def u(self, width):
        return self.read_uint(width)


def qualify(prefix, source, leg, proof, decoder):
    expected = proof["outputs"][leg]
    expected_rows = [dict(index=index, value=value) for index, value in expected["primary_pairs"]]
    if source["world_source"]["world_primary_stats"] != expected_rows:
        raise RuntimeError("native source differs from the exact independently decoded phase")
    worlds, items = [], []
    for line in prefix.splitlines():
        frame = json.loads(line)
        if frame.get("direction") != "server_to_client" or frame.get("id") != 123:
            continue
        rows = [(parent.parent_type, child.token, child.key, child.payload)
                for parent in parse_bap7b_payload(frame, bytes.fromhex(frame["payload_hex"]))
                for child in parent.children]
        for parent, token, key, body in rows:
            digest = hashlib.sha256(body).hexdigest()
            if parent == 4 and token == 0x0eb6ac38 and key == 0x60000019d4484597:
                if len(body) != 155 or digest != ITEM_SHA:
                    raise RuntimeError("held Marshal native item changed before measurement")
                items.append(dict(frame_order=frame["frame_order"], sha256=digest, bytes=len(body)))
            if parent != 0 or token != 0x30d274d2 or key != 0x200000000ef35ec8:
                continue
            reader = Reader(body)
            fields = decoder.read(reader, 0x808017fd)
            if not fields[3]["present"]:
                continue
            if digest != expected["sha256"] or len(body) != expected["bytes"]:
                raise RuntimeError("full original World differs from the exact checked phase")
            vector = fields[3]["value"][13]["value"]
            pairs = [[entry[0]["value"][0]["value"] - 128,
                      entry[0]["value"][1]["value"] - 0x80000000] for entry in vector]
            if pairs != expected["primary_pairs"]:
                raise RuntimeError("original World and qualified native vector differ")
            worlds.append(dict(frame_order=frame["frame_order"], sha256=digest, bytes=len(body), primary_pairs=pairs))
    if not worlds or not items:
        raise RuntimeError("complete original World and held item were not both observed")
    return dict(status="qualified_original_index_source_only", leg=leg, worlds=worlds, items=items,
                prefix_bytes=len(prefix), prefix_sha256=hashlib.sha256(prefix).hexdigest(),
                decoder="Exact canonical SHA reconstructed in RAM from approved runtime3patch manifest")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--phase", required=True, type=Path)
    parser.add_argument("--leg", required=True, choices=("A", "B", "A2"))
    args = parser.parse_args()
    active = json.loads((INPUTS / "active-phase.json").read_text())
    if active["phase"] != args.leg:
        raise RuntimeError("active owned fixture phase differs")
    trace = Path(active["trace"])
    if trace.resolve() != SERVER_EVIDENCE / ("phase-" + args.leg) / "server/traces/decrypted_bap.jsonl":
        raise RuntimeError("trace is outside the exact owned phase")
    source = json.loads((args.phase / "calibration/owned-before.json").read_text())
    raw = trace.read_bytes()
    prefix = raw[:raw.rfind(b"\n") + 1]
    with (args.phase / "calibration/original-prefix.jsonl").open("xb") as stream:
        stream.write(prefix)
    proof_bytes = Path(__file__).with_name("producer-native-proof013.json").read_bytes()
    if hashlib.sha256(proof_bytes).hexdigest() != PROOF_SHA:
        raise RuntimeError("qualified producer proof changed")
    proof = json.loads(proof_bytes)
    result = qualify(prefix, source, args.leg, proof, canonical_decoder())
    with (args.phase / "calibration/original-index-guard.json").open("x") as stream:
        stream.write(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"status": result["status"], "leg": args.leg, "worlds": len(result["worlds"])}))


if __name__ == "__main__":
    main()
