#!/usr/bin/env python3
"""Join three closed native roster palette controls and their restored inputs."""

import hashlib
import json
import sqlite3
import sys
from pathlib import Path


ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/equipment")
sys.path.insert(0, str(ROOT))
from collect_scalar_case import differences


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def visual_rows(path):
    connection = sqlite3.connect("file:" + str(path) + "?mode=ro&immutable=1", uri=True)
    rows = [list(row) for row in connection.execute("SELECT item_id,state_json FROM item_visual_state ORDER BY item_id")]
    connection.close()
    return [{"key": key, "state": json.loads(value)} for key, value in rows]


def main():
    case = ROOT / "evidence/cases/eq-item-dye-roster-001"
    setup = json.loads((case / "setup-receipt.json").read_text())
    phases = []
    hover_labels = {"A": "864-roster-dye-A-Titan-hover", "B": "867-roster-dye-B-Titan-hover",
                    "A2": "870-roster-dye-A2-Titan-hover"}
    for name in ("A", "B", "A2"):
        folder = case / name
        native = json.loads((folder / "native-roster-evidence.json").read_text())
        log = (folder / "RPCS3.log").read_text(errors="replace")
        status = json.loads((folder / "native-status.json").read_text())
        if status["pine"]["uuid"] != "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a":
            raise RuntimeError("supported original native UUID required")
        required = ["PPU Decoder: Recompiler (LLVM)", "SPU Decoder: Recompiler (LLVM)",
                    "Renderer initialized on device 'NVIDIA GeForce RTX 3060 Ti'", "Backend: Null"]
        if any(value not in log for value in required):
            raise RuntimeError("exact native renderer/compiler/audio preflight missing")
        image = folder / hover_labels[name] / "002-wait.png"
        card = native["card"]
        phases.append({"phase": name, "request": native["request"],
                       "trace": {"path": name + "/traces/decrypted_bap.jsonl",
                                 "sha256": native["trace_sha256"], "bytes": native["trace_bytes"]},
                       "card": {key: value for key, value in card.items()
                                if key not in ("body_hex", "native_encoded_fields")},
                       "closed_table_hashes": native["closed_table_hashes"],
                       "visual_rows": visual_rows(folder / "closed.sqlite"),
                       "config_sha256": digest(folder / "config.yml"),
                       "native_pid": status["tracked_pid"],
                       "executable": (folder / "native-executable.txt").read_text().strip(),
                       "qualified_runtime_lines": [line for line in log.splitlines()
                                                   if any(value in line for value in required)],
                       "screenshot": {"path": str(image.relative_to(case)), "sha256": digest(image)}})
    cards = [json.loads((case / name / "native-roster-evidence.json").read_text())["card"]
             for name in ("A", "B", "A2")]
    changed = differences(cards[0]["native_encoded_fields"], cards[1]["native_encoded_fields"])
    expected = [{"path": "/4/value/6/value/3/0/value/5/value/0/0/value/1/value",
                 "before": 33335, "after": 36573}]
    if changed != expected or cards[0]["body_sha256"] != cards[2]["body_sha256"]:
        raise RuntimeError("one Color change and complete native card restoration required")
    table_changes = []
    for before, after in zip(phases, phases[1:]):
        names = [name for name, value in before["closed_table_hashes"].items()
                 if value != after["closed_table_hashes"][name]]
        if set(names) != {"activity_sessions", "item_visual_state", "login_session_keys", "login_sessions", "resource_sequences"}:
            raise RuntimeError("unexpected closed DB semantic table change")
        table_changes.append({"before": before["phase"], "after": after["phase"], "names": names})
    if phases[0]["visual_rows"] != phases[2]["visual_rows"]:
        raise RuntimeError("complete visual input restoration required")
    result = {"experiment_id": "eq-item-dye-roster-001", "method": "Original native00ce request/card, pristine ELF descriptor decode and exact isolated DB/JSON controls",
              "setup": setup, "phases": phases, "native_full_card_A_to_B": changed,
              "native_full_card_A2_equals_A": True,
              "visual_rows_A_to_B": differences(phases[0]["visual_rows"], phases[1]["visual_rows"]),
              "visual_rows_A2_equals_A": True, "closed_db_changed_tables": table_changes,
              "all_other_closed_tables_held": True,
              "input_clone_changed_tables": [name for name, value in setup["phases"][0]["table_hashes"].items()
                                             if value != setup["phases"][1]["table_hashes"][name]],
              "restoration": json.loads((case / "restoration-receipt.json").read_text()),
              "actual_config_held": len({phase["config_sha256"] for phase in phases}) == 1,
              "decoder_source": {"path": "inspect_roster_dye_phase.py", "sha256": digest(ROOT / "inspect_roster_dye_phase.py")},
              "collector_source": {"path": "collect_roster_dye_case.py", "sha256": digest(Path(__file__))}}
    (case / "roster-dye-evidence.json").write_text(json.dumps(result, indent=2) + "\n")
    print(json.dumps({"native_full_card_A_to_B": changed,
                      "native_full_card_A2_equals_A": True,
                      "visual_rows_A_to_B": result["visual_rows_A_to_B"],
                      "original_baseline": result["restoration"]["original_db_untouched_sha256"],
                      "screenshots": [phase["screenshot"] for phase in phases]}, indent=2))


if __name__ == "__main__":
    main()
