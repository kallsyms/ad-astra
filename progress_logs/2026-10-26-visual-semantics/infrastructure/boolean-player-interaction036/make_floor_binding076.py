"""Join a fresh074 observer binding to its actual076 primary connection."""
import argparse
import json
from pathlib import Path
import sys
import time

TOOLS = Path(__file__).resolve().parents[4] / "tools"
sys.path.insert(0, str(TOOLS))
from rpcs3_mission_route import latest_selection
from rpcs3_visual_drive import primary_activity_connection
from verify_bubble_roundtrip import read_activity_sessions

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("native_binding", type=Path)
parser.add_argument("trace", type=Path)
parser.add_argument("output", type=Path)
args = parser.parse_args()
assert not args.output.exists(), "preserve existing binding"
native = json.loads(args.native_binding.read_text())
assert native["current_index"] == 64 and native["writes"] == 0
assert native["logical_players"]["observer"]["reference_hex"] == "2000000031f35ec8"
assert native["logical_players"]["observer"]["avatar"] != 0xFFFFFFFF
selection, selected_at = latest_selection(args.trace)
assert selection == "08c295f3cf0b10f4b3a6a406"
sessions = read_activity_sessions(args.trace, decode_sensor_state=False)
connection = primary_activity_connection(sessions, selected_at)
connections = [json.loads(line) for line in args.trace.read_text().splitlines()
               if line.startswith('{"kind":"bap_connection"')]
assert connections[connection]["client"].rsplit(":", 1)[0] == "172.31.176.21"
session = sessions[connection]
assert session["transitions"][-1]["index"] == 64
assert 0 <= time.time() - session["last_client"] < 10
assert not any(e["client"] and e["kind"] == 14 for e in session["events"])
binding = dict(container="9f5b84edd76ebb28c3566a913a3d91b038149250b520a3ce0c763ce831d10b42",
               connection=connection, admission_token=session["admission_token"],
               lifetime=dict(process=native["process"], owner=native["observer_owner"],
                             uuid="PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"))
args.output.write_text(json.dumps(binding, indent=2) + "\n")
print(json.dumps(dict(connection=connection, current=64, binding_created=True)))
