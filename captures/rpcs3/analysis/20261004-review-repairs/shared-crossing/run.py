#!/usr/bin/env python3
"""Extract or verify compact shared-Tower wire evidence without adding Go tests."""
import argparse
import collections
import hashlib
import json
import os
from pathlib import Path
import subprocess
import tempfile


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("trace", type=Path)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--extract", action="store_true", help="write allowlisted, token-redacted JSONL instead of a report")
    parser.add_argument("--require-roundtrip", type=int, action="append", default=[])
    parser.add_argument("--require-settled", action="store_true")
    parser.add_argument("--require-active", type=int, action="append", default=[])
    args = parser.parse_args()
    here = Path(__file__).resolve().parent
    root = next((p for p in here.parents if (p / "go.mod").is_file()), None)
    if root is None:
        parser.error("runner must live inside the repository containing the matching codecs")
    source = here / "verifier.go.txt"
    trace, output = args.trace.resolve(), args.output.resolve()
    if trace == output:
        parser.error("output must differ from input")
    output.parent.mkdir(parents=True, exist_ok=True)
    raw = trace.read_bytes()
    complete = raw if raw.endswith(b"\n") else raw[:raw.rfind(b"\n") + 1]
    with tempfile.TemporaryDirectory(prefix="d1-shared-wire-") as temporary:
        scratch = Path(temporary)
        snapshot = scratch / "input.jsonl"
        snapshot.write_bytes(complete)
        overlay = scratch / "overlay.json"
        overlay.write_text(json.dumps({"Replace": {str(root / "v2/internal/bap/offline_shared_room_verifier_test.go"): str(source)}}))
        env = dict(os.environ, SHARED_AUDIT_INPUT=str(snapshot), SHARED_AUDIT_OUTPUT=str(output))
        test = "TestOfflineSharedRoomCompact" if args.extract else "TestOfflineSharedRoomVerifier"
        subprocess.run(["go", "test", "-overlay", str(overlay), "./v2/internal/bap", "-run", "^" + test + "$", "-count=1"], cwd=root, env=env, check=True)
    def display(path):
        try:
            return str(path.relative_to(root))
        except ValueError:
            return path.name
    provenance = {
        "source_trace": display(trace),
        "source_sha256": hashlib.sha256(raw).hexdigest(),
        "complete_input_sha256": hashlib.sha256(complete).hexdigest(),
        "incomplete_tail_bytes_omitted": len(raw) - len(complete),
        "wrapper_sha256": digest(Path(__file__)),
        "verifier_sha256": digest(source),
        "serving_code_unchanged_by_verifier": True,
        "codec_sha256": {str(p.relative_to(root)): digest(p) for p in sorted((root / "v2/internal/bap").glob("*.go")) if not p.name.endswith("_test.go")},
    }
    if args.extract:
        manifest = {
            "format": "d1-shared-wire-extract-v1",
            "provenance": provenance,
            "output": display(output),
            "output_sha256": digest(output),
            "row_count": len(output.read_text().splitlines()),
            "transformation": "Selected-account envelopes and nested C03/S04 join service tokens are zeroed through typed serializers. Other retained fields are unchanged. Non-ownership/non-stream-start S05 rows and all non-allowlisted traffic are excluded.",
            "client_kinds": ["03", "0c", "0d", "0e", "15", "19", "1a", "20"],
            "server_kinds": ["04", "05", "0b", "17", "18", "1b", "2a"],
            "sensitivity": "No transport/authentication/SignOn/Demonware/main traffic. Retains activity hardware, account, character and session identities needed for admission/ownership proof.",
        }
        output.with_suffix(output.suffix + ".manifest.json").write_text(json.dumps(manifest, indent=2) + "\n")
        print(json.dumps({"extract": display(output), "rows": manifest["row_count"], "sha256": manifest["output_sha256"]}, indent=2))
        return 0
    report = json.loads(output.read_text())
    report["input"] = display(trace)
    report["provenance"] = provenance
    coverage = {}
    for peer in report["peers"]:
        visits = []
        for load in peer["loads"] or []:
            if not visits or visits[-1] != load["current"]:
                visits.append(load["current"])
        transitions = peer["transitions"] or []
        roundtrips = []
        for i in range(max(0, len(transitions) - 2)):
            triple = transitions[i:i + 3]
            if [event["current"] for event in triple] != [24, 16, 24]:
                continue
            legs = []
            for offset in (1, 2):
                transition = triple[offset]
                next_frame = transitions[i + offset + 1]["frame"] if i + offset + 1 < len(transitions) else float("inf")
                legs.append(any(load["current"] == transition["current"] and transition["frame"] <= load["frame"] < next_frame for load in peer["loads"] or []))
            roundtrips.append({"current_frames": [event["frame"] for event in triple], "state2_after_each_leg": legs})
        coverage[peer["connection"]] = {"current_visits": [event["current"] for event in transitions], "state2_visits": visits, "roundtrips": roundtrips, "hangar_roundtrip_loads_complete": any(all(trip["state2_after_each_leg"]) for trip in roundtrips)}
    report["coverage"] = coverage
    report["required_roundtrip_connections"] = args.require_roundtrip
    report["required_roundtrips_complete"] = all(coverage.get(conn, {}).get("hangar_roundtrip_loads_complete", False) for conn in args.require_roundtrip)
    report["require_settled"] = args.require_settled
    report["required_active_connections"] = args.require_active
    active = {peer["connection"] for peer in report["peers"] if peer["active"]}
    report["required_connections_active"] = all(conn in active for conn in args.require_active)
    report["wire_checks_and_requested_coverage_passed"] = report["checked_invariants_passed"] and report["required_roundtrips_complete"] and report["required_connections_active"] and (not args.require_settled or report["final_snapshot"]["settled"])
    output.write_text(json.dumps(report, indent=2) + "\n")
    print(json.dumps({"report": display(output), "invariants_passed": report["checked_invariants_passed"], "required_roundtrips_complete": report["required_roundtrips_complete"], "final_snapshot": report["final_snapshot"], "failures": dict(collections.Counter(f["kind"] for f in report["failures"] or [])), "limit": "Wire evidence only; rendering, controller response and continuous dwell require native evidence."}, indent=2))
    return 0 if report["wire_checks_and_requested_coverage_passed"] else 1


if __name__ == "__main__":
    raise SystemExit(main())
