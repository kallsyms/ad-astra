"""Select five original capture reports; leave original traces and media alone."""

import hashlib
import json
import subprocess
from pathlib import Path


BASE = Path("progress_logs/2026-10-26-visual-semantics")
OUT = BASE / "infrastructure/capture-feedback-wrapper001"


def remote_json(host, program):
    output = subprocess.check_output(["ssh", host, "python3 -"], input=program.encode())
    return json.loads(output)


def main():
    historical = json.loads((BASE / "actors/warsat-capture-historical-native-join.json").read_text())
    packets = []
    for number in [499, 502, 564]:
        report = next(row for row in historical["c06"] if row["original_frame"]["frame_order"] == number)
        frame = report["original_frame"]
        target = next(row for row in report["records"]
                      if (row["key"], row["family"], row["index"]) == ("25211add", 4, 41))
        authority = max((row for row in historical["s05"]
                         if row["authority_present"] and row["original_frame"]["frame_order"] < number),
                        key=lambda row: row["original_frame"]["frame_order"])
        raw = bytes.fromhex(frame["payload_hex"])
        assert raw[21:].hex() == report["body_hex"]
        packets.append({
            "group": "historical164", "frame": number, "time": frame["frame_ts"],
            "packet_hex": raw.hex(), "packet_sha256": hashlib.sha256(raw).hexdigest(),
            "body_sha256": report["body_sha256"], "expected": target["capture"],
            "generation": 1, "sequence": target["sequence"],
            "authority": {"frame": authority["original_frame"]["frame_order"],
                          "capture": authority["capture"], "native_record": authority["record"]},
        })

    proof = remote_json("epyc2", r'''
import gzip,json
path='/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/ownerteam009-independent-review001/complete-C06-F12-proof001.json.gz'
proof=json.load(gzip.open(path,'rt'))
rows=[]
for number in [1090,1214]:
    report=next(row for row in proof['C06'] if row['frame']==number)
    target=next(row for row in proof['target_capture'] if row['frame']==number)
    authority=max((row for row in proof['capture_F4_authority'] if row['present'] and row['frame']<number),key=lambda row:row['frame'])
    rows.append({'frame':number,'packet_sha256':report['packet_sha256'],'expected':target['capture'],
                 'sequence':target['sequence'],'authority':{'frame':authority['frame'],
                 'native_record':authority['record'],'fields':authority['fields']}})
print(json.dumps({'packets':rows,'actual_team':proof['actual_team'],'character':proof['character']}))
''')
    originals = remote_json("a7950x", r'''
import json
path='/home/nickgregory/d1-visual-semantics-20261026/actors/moon-ownerteam007/runtime/evidence/server/traces-ownerteam009/decrypted_bap.jsonl'
rows=[]
for line in open(path):
    row=json.loads(line)
    if row.get('kind')=='bap_frame' and row['frame_order'] in [1090,1214]:
        rows.append({'frame':row['frame_order'],'time':row['frame_ts'],'packet_hex':row['payload_hex']})
print(json.dumps(rows))
''')
    for original in originals:
        row = next(row for row in proof["packets"] if row["frame"] == original["frame"])
        raw = bytes.fromhex(original["packet_hex"])
        assert hashlib.sha256(raw).hexdigest() == row["packet_sha256"]
        row.update(original, group="owner249", generation=1,
                   body_sha256=hashlib.sha256(raw[21:]).hexdigest())
        row["expected"]["hold_reset"] = bool(row["expected"]["hold_reset"])
        row["authority"]["capture"] = {
            "revision": 1, "reset_revision": 3, "hold_reset": False, "unknown_0c": 0,
            "filter": {"key": "25211add", "family": 33, "index": 222},
        }
        packets.append(row)

    fixture = {
        "id": "capture-feedback-wrapper001-fixture", "source": "25211add:F4:41",
        "character_key": proof["character"], "actual_team": proof["actual_team"],
        "packets": packets,
        "provenance": {
            "historical164": "actors/warsat-capture-historical-native-join.json",
            "owner249": "infrastructure/ownerteam009-completed-run-independent-review001.json",
            "original249trace": "a7950x:/home/nickgregory/d1-visual-semantics-20261026/actors/moon-ownerteam007/runtime/evidence/server/traces-ownerteam009/decrypted_bap.jsonl",
            "original249trace_inherited_sha256": "d5f57ae613df22460158a9366772498f890b007cebf0a1144e307723e0a3a7f7",
            "selected249packet_hashes_match_prior_complete_native_proof": True,
        },
        "fixture_scope": "Original complete C08 envelopes/C06 bodies unchanged. Minimal typed guard context reconstructed from prior independent F4/F12 decodes. Current parser/controller execution, not a historical full-session replay.",
    }
    path = OUT / "retained-fixture001.json"
    path.write_text(json.dumps(fixture, indent=2) + "\n")
    print(json.dumps({"path": str(path), "bytes": path.stat().st_size,
                      "sha256": hashlib.sha256(path.read_bytes()).hexdigest(), "packets": len(packets)}))


if __name__ == "__main__":
    main()
