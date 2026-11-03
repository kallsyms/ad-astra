"""Read an existing Tower trace prefix; no runtime control or added native read."""

import hashlib
import json
from pathlib import Path
import shlex
import subprocess
import sys

REPO = Path(__file__).resolve().parents[4]
HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(REPO / "tools"))

from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits, authority


def value(fields, offset):
    field = next(field for field in fields if field["offset"] == offset)
    assert field["present"]
    return field["value"]


def main():
    trace = "/home/nickgregory/d1-visual-semantics-20261026/equipment/bounty-rank006/A/evidence/server/traces/decrypted_bap.jsonl"
    remote = r'''
import hashlib,json
p=__TRACE__
with open(p,"rb") as f: raw=f.read(2000000)
assert len(raw)<2000000,"bounded trace prefix exceeded"
raw=raw[:raw.rfind(b"\n")+1]
selected={};c15=[]
for line in raw.splitlines():
 d=json.loads(line)
 if d.get("kind")!="bap_frame" or d.get("id") not in (8,9):continue
 p=bytes.fromhex(d["payload_hex"])
 if len(p)<17 or (d["id"]==9 and p[0]!=1):continue
 k=int.from_bytes(p[9:13],"big");n=int.from_bytes(p[13:17],"big")
 wanted=(d["direction"],d["id"],k)
 if wanted not in [("server_to_client",9,1),("client_to_server",8,17),("client_to_server",8,21)]:continue
 assert len(p)==17+n+(4 if d["id"]==8 else 0),"incomplete selected envelope"
 name="S01" if k==1 else "C11" if k==17 else "C15"
 start=21 if d["id"]==8 else 17
 row={"frame_order":d["frame_order"],"frame_ts":d["frame_ts"],"conn_index":d["conn_index"],"body_hex":p[start:start+n].hex(),"request_unknown_header_hex":p[17:21].hex() if d["id"]==8 else None,"payload_sha256":hashlib.sha256(p).hexdigest()}
 if name=="C15":
  if len(c15)<12:c15.append(row)
  continue
 if name=="C11" and int.from_bytes(p[25:29],"big")-0x80000000!=3:continue
 selected.setdefault(name,row)
assert set(selected)=={"S01","C11"} and c15,list(selected)
print(json.dumps({"trace_prefix_bytes":len(raw),"trace_prefix_sha256":hashlib.sha256(raw).hexdigest(),"selected":selected,"C15_candidates":c15}))
'''.replace("__TRACE__", repr(trace))
    retained = json.loads(subprocess.check_output(
        ["ssh", "a7950x", "python3 -c " + shlex.quote(remote)], text=True))
    elf = REPO / ".d1/ps3-capture/EBOOT.1.24.ca.elf"
    elf_hash = hashlib.sha256(elf.read_bytes()).hexdigest()
    assert elf_hash == "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8"
    native = NativeSchemaReader(ElfImageClient(elf, 0x10000))
    body = bytes.fromhex(retained["selected"]["S01"]["body_hex"])
    bits = Bits(body)
    decoded = native.read(bits, 0x80800B8F)
    consumed = bits.pos
    padding = len(body) * 8 - consumed
    assert 0 <= padding < 8 and bits.u(padding) == 0
    states = [value(entry, "1") - 128 for entry in value(decoded, "14")]
    tail = value(decoded, "60")
    activity = value(tail, "5c8") - 0x8000
    identifier_bytes = value(value(tail, "5d0"), "0")
    identifier = bytes(value(entry, "1") ^ 0x80 for entry in identifier_bytes).rstrip(b"\0").decode("ascii")
    count = value(decoded, "10") - 0x80000000
    insertion = value(decoded, "54") - 1
    checksum = value(decoded, "5c")
    assert (count, insertion, checksum, activity, identifier) == (5, 24, 0xDF967705, 1, "city_tower_default1")
    assert states == [0] * 5 + [-1] * 59
    refresh = bytes.fromhex(retained["selected"]["C11"]["body_hex"])
    assert len(refresh) == 8
    revision = int.from_bytes(refresh[:4], "big")
    loaded_map = int.from_bytes(refresh[4:], "big") - 0x80000000
    assert loaded_map == 3
    current = None
    candidate_summary = []
    for candidate in retained.pop("C15_candidates"):
        parsed = authority(bytes.fromhex(candidate["body_hex"]), allow_unparsed_tail=True)
        candidate_summary.append({"frame": candidate["frame_order"], "authority_prefix": parsed})
        if current is None and parsed.get("current", {}).get("ordinal") == 24:
            current = parsed
            retained["selected"]["C15"] = candidate
    assert current is not None
    result = {
        "id": "ordinary-bounty-tower-baseline008", "host": "a7950x", "trace": trace,
        **retained, "canonical_ELF_sha256": elf_hash,
        "complete_S01_native_decode": {"schema": "80800b8f", "consumed_bits": consumed,
            "zero_padding_bits": padding, "BubbleCount": count, "InsertionPoint": insertion,
            "ResourceChecksum": f"{checksum:08x}", "ActivityIndex": activity,
            "ActivityIdentifier": identifier, "BubbleStates": states},
        "complete_C11": {"MembershipRevision": revision, "loaded_resource_map": loaded_map},
        "C15_authority_prefix": current,
        "bounded_C15_prefixes_examined": candidate_summary,
        "scope": "Existing ordinary emitted baseline only. C15 tail is explicitly unparsed. No applied BubbleStates cache, native map-selection branch, movement, treatment or visible effect is inferred; equipment retains sole runtime ownership."
    }
    output = HERE / "bounty-tower-baseline008.json"
    with output.open("x") as stream:
        json.dump(result, stream, indent=2)
        stream.write("\n")
    print(json.dumps({"status": "PASS", "output": str(output), "native_S01_bits": consumed,
                      "BubbleCount": count, "loaded_resource_map": loaded_map, "Current": 24}))


if __name__ == "__main__":
    main()
