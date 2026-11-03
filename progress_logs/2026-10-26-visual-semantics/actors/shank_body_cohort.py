#!/usr/bin/env python3
"""One bounded same-field Body observation/treatment/restore of eight Shanks."""
import argparse
import contextlib
import hashlib
import io
import json
from pathlib import Path
import runpy
import sys
import time

sys.path.insert(0, "/run/tools")
from rpcs3_assist_probe import player_snapshot, process_identity
from rpcs3_enemy_vitality import EnemyProbe, damage_contract, lower_body
from rpcs3_transition_state import verify_peer
from rpcs3ctl import PineClient

TAG_ROOT = Path("/run/evidence/source-tags/b6-shank")
UUID = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"


def require_restore_match(original, written, current, contract):
    if any(len(sample["words"]) != len(contract["offsets"])
           for sample in (original, written, current)):
        raise RuntimeError("restore pool vector extent differs")
    for field in ("pid", "starttime", "owner", "handle"):
        if original[field] != written[field] or current[field] != written[field]:
            raise RuntimeError(f"restore lifetime changed: {field}")
    # Resource compaction can change addresses, but never these full handles.
    for field in ("owner", "unit_handle", "definition"):
        if (original["target"][field] != written["target"][field]
                or current["target"][field] != written["target"][field]):
            raise RuntimeError(f"restore unit lifetime changed: {field}")
    indices = (contract["body"], contract["pools"] + contract["body"])
    for index, (old, changed) in enumerate(zip(original["words"], written["words"])):
        if index in indices:
            if old != 0x3F800000 or changed != 0x3F000000:
                raise RuntimeError("restore requires the exact full-to-half Body treatment")
        elif old != changed:
            raise RuntimeError("restore refuses changed non-Body pools")
    if current["words"] != written["words"]:
        raise RuntimeError("restore refuses intervening vitality changes")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("inspect", "lower", "restore"))
    parser.add_argument("--pid", required=True, type=int)
    parser.add_argument("--guardian", required=True, type=lambda s: int(s, 0))
    parser.add_argument("--baseline", type=Path)
    parser.add_argument("--remaining", type=float, default=.5)
    parser.add_argument("--output-dir", required=True, type=Path)
    args = parser.parse_args()
    if args.action == "lower" and args.remaining != .5:
        parser.error("this bounded cohort case permits only remaining fraction 0.5")
    if args.action != "inspect" and args.baseline is None:
        parser.error("mutation requires an exact prior manifest")
    args.output_dir.mkdir(parents=True, exist_ok=False)
    client = PineClient(28012)
    identity = process_identity()
    if identity[0] != args.pid:
        raise RuntimeError("wrong owned emulator")

    def context():
        verify_peer(28012, args.pid)
        if (process_identity() != identity or client.query_string("uuid") != UUID
                or client.status()["status"] != "running"):
            raise RuntimeError("emulator lifetime changed")
        outer = client.read("read32", 0x01ABC8AC)
        if client.read("read32", outer + 0x90) != 152:
            raise RuntimeError("actual Refinery Current 152 required")
        _, owner = player_snapshot(client, args.guardian)
        return {"time": time.time(), "pid": identity[0], "starttime": identity[1],
                "guardian": owner, "current": 152}

    context()
    roster = json.loads(Path("/run/evidence/tools/shank-controller-source-roster.json").read_text())["controllers"]
    contract = damage_contract(TAG_ROOT / "80cd0482_ref-80800734_type-10_subtype-00.bin",
                               TAG_ROOT / "80cd0489_ref-80800861_type-10_subtype-00.bin")
    prior = json.loads(args.baseline.read_text()) if args.baseline else None
    # JSON object keys are strings after the saved manifest is read. Compare
    # the serialized form without changing the integer offsets used by guards.
    saved_contract = json.loads(json.dumps(contract))
    if prior and (prior["contract"] != saved_contract or prior["context"]["pid"] != args.pid
                  or prior["context"]["starttime"] != identity[1]
                  or prior["context"]["guardian"] != args.guardian
                  or prior.get("status") != "complete" or len(prior["targets"]) != 8
                  or prior["action"] != ("inspect" if args.action == "lower" else "lower")):
        raise RuntimeError("prior manifest source/player/process differs")
    result = {"action": args.action, "context": context(), "contract": contract,
              "baseline_sha256": hashlib.sha256(args.baseline.read_bytes()).hexdigest() if args.baseline else None,
              "targets": {}, "scope": "Same-field cohort observation, not isolated actor-ID causality."}
    try:
        for index in sorted(roster, key=int):
            context()
            raw = args.output_dir / (index + "-binding.json")
            saved_argv = sys.argv
            try:
                sys.argv = ["fixed_actor_snapshot.py", "--registry", "4c63792c", "--index", index, "--output", str(raw)]
                with contextlib.redirect_stdout(io.StringIO()):
                    observed = runpy.run_path("/run/evidence/tools/fixed_actor_snapshot.py", run_name="__main__")["result"]
            finally:
                sys.argv = saved_argv
            if (observed["pid"] != args.pid or observed["resource_header_words"] != roster[index]["header"]
                    or observed["sensor"]["activity"] != 19 or observed["sensor"]["update_pending"]
                    or not observed["bound"] or "entity_owner" not in observed):
                raise RuntimeError("source-qualified Shank controller/binding differs")
            owner = int(observed["entity_owner"], 16)
            probe = EnemyProbe(client, 28012, args.pid, owner, contract)
            before = probe.read()
            row = {"binding": observed, "before": before, "writes": 0}
            result["targets"][index] = row
            if prior:
                previous = prior["targets"][index]
                for field in ("bound_actor_handle", "entity_owner", "resource_header_words"):
                    if observed[field] != previous["binding"][field]:
                        raise RuntimeError("cohort binding lifetime changed")
            if args.action == "lower":
                if before["words"] != previous["before"]["words"]:
                    raise RuntimeError("Body treatment baseline changed")
                for field in ("pid", "starttime", "owner", "handle"):
                    if before[field] != previous["before"][field]:
                        raise RuntimeError("Body treatment component lifetime changed")
                for field in ("owner", "unit_handle", "definition"):
                    if before["target"][field] != previous["before"]["target"][field]:
                        raise RuntimeError("Body treatment unit lifetime changed")
                if any(before["words"][i] != 0x3F800000
                       for i in (contract["body"], contract["pools"] + contract["body"])):
                    raise RuntimeError("Body treatment requires both original full-fraction copies")
                row["original"] = previous["before"]
                with (args.output_dir / (index + "-lower.jsonl")).open("x") as stream:
                    lower_body(client, probe, contract, args.remaining, stream)
                row["after"] = probe.read()
                row["writes"] = 2
            elif args.action == "restore":
                require_restore_match(previous["original"], previous["after"], before, contract)
                indices = (contract["body"], contract["pools"] + contract["body"])
                original = previous["original"]["words"]
                writes = [("write32", before["component"] + contract["offsets"][i], original[i]) for i in indices]
                context()
                with (args.output_dir / (index + "-restore.jsonl")).open("x") as stream:
                    stream.write(json.dumps({"status": "planned", "before": before,
                        "original": previous["original"], "writes": writes, "time": time.time()}) + "\n")
                    stream.flush()
                    client.write_many(writes)
                    probe.guard_process()
                    after = probe.read()
                    context()
                    if after["words"] != original:
                        raise RuntimeError("restore readback differs; no retry permitted")
                    stream.write(json.dumps({"status": "restored", "after": after, "time": time.time()}) + "\n")
                row["after"] = after
                row["writes"] = 2
            else:
                row["after"] = before
            context()
        if len({row["binding"]["entity_owner"] for row in result["targets"].values()}) != 8:
            raise RuntimeError("cohort does not have eight distinct full owners")
        result["status"] = "complete"
    except Exception as exc:
        result["status"] = "failed_no_automatic_retry"
        result["error"] = str(exc)
        raise
    finally:
        with (args.output_dir / "manifest.json").open("x") as stream:
            json.dump(result, stream, indent=2)
            stream.write("\n")
    print(json.dumps({"status": result["status"], "targets": len(result["targets"]),
                      "writes": sum(row["writes"] for row in result["targets"].values())}))


if __name__ == "__main__":
    main()
