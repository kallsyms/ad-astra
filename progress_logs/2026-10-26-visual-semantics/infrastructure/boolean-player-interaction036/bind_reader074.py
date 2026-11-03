"""Refresh the already-qualified pair identities before the frozen061 reader."""
import argparse
import hashlib
import json
from pathlib import Path
import struct
import sys

parser = argparse.ArgumentParser()
parser.add_argument("--expected-pid", type=int, required=True)
parser.add_argument("--output", type=Path, required=True)
parser.add_argument("--target-hardware-sha256", required=True)
parser.add_argument("--observer-hardware-sha256", required=True)
args = parser.parse_args()
for value in [args.target_hardware_sha256, args.observer_hardware_sha256]:
    if len(value) != 64 or any(c not in "0123456789abcdef" for c in value):
        raise SystemExit("fresh independently decoded hardware SHA256 required")
if args.output.exists():
    raise SystemExit("preserve existing binding")
sys.path[:0] = ["/run/tools", "/run/reader"]
from read_receiver074 import Reader, UUID, SOURCE_SHA, require
from rpcs3_assist_probe import process_identity
from rpcs3_memory import relocation_lifetime
from rpcs3_transition_state import verify_peer
from rpcs3ctl import PineClient

process = process_identity()
require(process[0] == args.expected_pid, "leased process changed")
verify_peer(28012, process[0])
client = PineClient(28012)
lifetime, _ = relocation_lifetime(client)
require(lifetime["process"] == process and lifetime["uuid"] == UUID,
        "leased native lifetime changed")
source_path = Path("/run/reader/finder-source074.json")
require(hashlib.sha256(source_path.read_bytes()).hexdigest() == SOURCE_SHA,
        "frozen source receipt changed")
reader = Reader(client)
for span in json.loads(source_path.read_text())["spans"]:
    raw = bytes.fromhex(span["raw_hex"])
    require(reader.words(int(span["start"], 16), len(raw) // 4) ==
            list(struct.unpack(">" + "I" * (len(raw) // 4), raw)),
            "native source changed")
binding = dict(
    process=process, observer_owner=lifetime["owner"],
    current_index=reader.u(reader.u(0x01A1DC80) + 0x110C),
    target=dict(character_key_hex="2000000021f35ec8",
                hardware_sha256=args.target_hardware_sha256),
    observer=dict(character_key_hex="2000000031f35ec8",
                  hardware_sha256=args.observer_hardware_sha256),
)
players = {role: reader.player(binding[role]) for role in ("target", "observer")}
reader.recheck()
relocation_lifetime(client, expected=lifetime)
verify_peer(28012, process[0])
require(process_identity() == process, "process changed during binding")
binding["logical_players"] = players
binding["reads"] = len(reader.reads)
binding["writes"] = 0
args.output.write_text(json.dumps(binding, indent=2) + "\n")
print(json.dumps(dict(process=process, current=binding["current_index"],
                     owner=binding["observer_owner"], players=players,
                     writes=0)))
