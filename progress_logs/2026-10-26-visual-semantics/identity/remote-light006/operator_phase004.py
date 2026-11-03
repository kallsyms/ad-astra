#!/usr/bin/env python3
"""Operator-stepped recipient Light control; hover correction stays in the same phase."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import shlex
import subprocess
import sys
import time


def exclusive_json(path, value):
    with path.open("x") as file:
        json.dump(value, file, indent=2)
        file.write("\n")
        file.flush()
        os.fsync(file.fileno())


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--server-log", type=Path, required=True)
    parser.add_argument("--trace", type=Path, required=True)
    parser.add_argument("--control", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--qualification", type=Path, required=True)
    parser.add_argument("--tools", type=Path, required=True)
    parser.add_argument("--elf", type=Path, required=True)
    parser.add_argument("--check-inputs", action="store_true")
    parser.add_argument("--image-directory", default="/run/evidence/client/identity-remote-light006")
    parser.add_argument("--redraw-tooltip", action="store_true")
    parser.add_argument("--operator-stage", choices=("capture", "A8", "B42", "A2-8", "original-cleanup"))
    parser.add_argument("--operator-sample", choices=("A8", "B42", "A2-8", "original-cleanup"))
    args = parser.parse_args()
    if args.redraw_tooltip or bool(args.operator_stage) == bool(args.operator_sample):
        raise ValueError("one explicit operator action required; no timed redraw or unattended batch")
    qualification = json.loads(args.qualification.read_text())
    if qualification.get("surface") != "remote GAME hover" or qualification.get("visible_light") != 8:
        raise ValueError("fresh visually qualified remote Light8 hover required")
    if qualification.get("subject_character") != "200000000ef35ec8":
        raise ValueError("wrong qualified remote character")
    sys.path.insert(0, str(args.tools))
    from analyze_bap7b_capture import parse_bap7b_payload
    from offline_schema_record import NativeSchemaReader
    from resolve_bap7b_descriptors import ElfImageClient
    from verify_bubble_roundtrip import Bits

    if hashlib.sha256(args.elf.read_bytes()).hexdigest() != "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8":
        raise ValueError("unqualified pristine native ELF")
    native = NativeSchemaReader(ElfImageClient(args.elf, 0x10000))
    args.output.mkdir(exist_ok=True)
    journal = args.output / "batch-journal.jsonl"

    def record(event, **details):
        row = dict(event=event, at=time.time(), **details)
        with journal.open("a") as file:
            file.write(json.dumps(row) + "\n")
            file.flush()
            os.fsync(file.fileno())
        print(json.dumps(row), flush=True)

    sessions = {}
    for line in args.server_log.read_text().splitlines():
        if "v2 bap client connected" not in line:
            continue
        fields = dict(part.split("=", 1) for part in shlex.split(line) if "=" in part)
        host = fields.get("remote", "").split(":")[0]
        role = fields.get("role")
        if host in ("172.30.236.20", "172.30.236.21") and role in ("main", "activity"):
            key = (host, role)
            if key in sessions:
                raise ValueError("multiple fresh streams; no inferred primary session")
            sessions[key] = fields["session_id"]
    if len(sessions) != 4:
        raise ValueError("exact four fresh streams required")
    connections = [json.loads(line) for line in args.trace.read_text().splitlines()
                   if line and json.loads(line).get("kind") == "bap_connection"]
    indices = [index for index, row in enumerate(connections)
               if row["client"].split(":")[0] == "172.30.236.21" and row["server"].endswith(":10000")]
    if len(indices) != 1:
        raise ValueError("unique observer main trace connection required")
    observer_conn = indices[0]
    request_base = dict(baseline_id="remote-light006-baseline001",
                        subject_main=sessions[("172.30.236.20", "main")],
                        subject_activity=sessions[("172.30.236.20", "activity")],
                        observer_main=sessions[("172.30.236.21", "main")],
                        observer_activity=sessions[("172.30.236.21", "activity")],
                        account_key="4000000007bad13f", character_key="200000000ef35ec8")
    binding = dict(request=request_base, observer_conn=observer_conn, qualification=qualification)
    binding_path = args.output / "fresh-session-binding.json"
    if binding_path.exists():
        if json.loads(binding_path.read_text()) != binding:
            raise RuntimeError("fresh session binding changed; no inferred reconnect")
    else:
        exclusive_json(binding_path, binding)

    def trace_rows():
        result = []
        for line_number, line in enumerate(args.trace.read_bytes().splitlines(), 1):
            try:
                row = json.loads(line)
            except json.JSONDecodeError:
                continue  # Active writer may have an incomplete final line.
            row["original_line"] = line_number
            result.append(row)
        return result

    def compact_values(rows):
        result = []
        for row in rows:
            if (row.get("kind"), row.get("direction"), row.get("conn_index"), row.get("id")) != (
                    "bap_frame", "server_to_client", observer_conn, 123):
                continue
            for parent in parse_bap7b_payload({}, bytes.fromhex(row["payload_hex"])):
                if parent.parent_type != 2 or parent.parent_key != 0x4000000007BAD13F:
                    continue
                for child in parent.children:
                    if child.token != 0xE274E8AF or child.key != 0x200000000EF35EC8:
                        continue
                    fields = native.read(Bits(child.payload), 0x80801810)
                    display = fields[3]
                    if not display["present"] or not display["value"][1]["present"]:
                        continue
                    light = display["value"][1]["value"] ^ 0x80000000
                    result.append(dict(line=row["original_line"], frame_order=row["frame_order"],
                                       timestamp=row["frame_ts"], context=row["context"],
                                       light=light, body_hex=child.payload.hex(),
                                       payload_hex=row["payload_hex"]))
        return result

    def issue(stage, action, previous, desired=None):
        request = dict(request_base, case_id=f"remote-light006-{stage}", action=action,
                       expected_light=previous, deadline_unix_milli=int((time.time() + 10) * 1000))
        if desired is not None:
            request["light"] = desired
        exclusive_json(args.output / f"{stage}-request.json", request)
        temporary = args.control / f"request-{stage}.tmp"
        exclusive_json(temporary, request)
        os.replace(temporary, args.control / "request.json")
        directory = os.open(args.control, os.O_RDONLY | os.O_DIRECTORY)
        try:
            os.fsync(directory)
        finally:
            os.close(directory)
        record("request", stage=stage, request=request)
        deadline = time.monotonic() + 12
        terminal = None
        while time.monotonic() < deadline:
            receipts = [json.loads(line) for line in (args.control / "receipts.jsonl").read_text().splitlines()]
            matching = [row for row in receipts if row.get("case_id") == request["case_id"]]
            for row in matching:
                if row.get("status") in ("observed", "written", "rejected", "publication_error_state_may_be_uncertain"):
                    terminal = row
            if terminal is not None:
                exclusive_json(args.output / f"{stage}-receipts.json", matching)
                break
            time.sleep(0.05)
        if terminal is None or terminal["status"] not in ("observed", "written"):
            raise RuntimeError(f"{stage}: no qualified completed publication; no retry: {terminal}")
        record("completed", stage=stage, receipt=terminal)
        return terminal

    def capture(stage, desired, terminal):
        if args.redraw_tooltip:
            container = "d1-visual-semantics-shared-tower-20261026-presentation-client"
            for direction, name in ((1, "leave-to-blank"), (-1, "rehover-same-row")):
                at = time.time()
                subprocess.run(["docker", "exec", container, "python3", "/run/tools/rpcs3ctl.py",
                                "pad", "stick", "left", "--x", "0", "--y", str(direction),
                                "--duration", "0.35"], check=True, capture_output=True, timeout=5)
                record("ordinary_tooltip_redraw", stage=stage, action=name,
                       started=at, ended=time.time(), input=dict(x=0, y=direction, duration=0.35))
                if direction == 1:
                    time.sleep(0.2)
                    subprocess.run(["docker", "exec", container, "python3", "/run/tools/rpcs3ctl.py",
                                    "screenshot", f"{args.image_directory}/{stage}-blank.png", "--full-screen"],
                                   check=True, capture_output=True, timeout=12)
        time.sleep(0.8)
        image = f"{args.image_directory}/{stage}.png"
        started = time.time()
        subprocess.run(["docker", "exec", "d1-visual-semantics-shared-tower-20261026-presentation-client",
                        "python3", "/run/tools/rpcs3ctl.py", "screenshot", image, "--full-screen"],
                       check=True, capture_output=True, text=True, timeout=12)
        ended = time.time()
        rows = trace_rows()
        values = compact_values(rows)
        payload = terminal["result"]["payload_hex"]
        matches = [row for row in values if row["payload_hex"] == payload]
        if len(matches) != 1 or matches[0]["light"] != desired:
            raise RuntimeError("completed writer missing/ambiguous in original native trace")
        sent = matches[0]
        later = [row for row in values if row["frame_order"] > sent["frame_order"]
                 and row["timestamp"] <= ended and row["light"] != desired]
        exclusive_json(args.output / f"{stage}-wire-bracket.json", dict(
            screenshot=image, screenshot_start=started, screenshot_end=ended,
            actual_publication=sent, later_compact_values=later, all_compact_values=values))
        record("screenshot", stage=stage, desired=desired, image=image,
               frame_order=sent["frame_order"], later_overwrites=len(later))
        if later:
            raise RuntimeError("ordinary refresh superseded treatment; no insensitivity claim or retry")

    stages = {"capture": ("capture", 8, None), "A8": ("publish", 8, 8),
              "B42": ("publish", 8, 42), "A2-8": ("publish", 42, 8),
              "original-cleanup": ("restore", 8, None)}
    if args.operator_stage:
        action, previous, desired = stages[args.operator_stage]
        issue(args.operator_stage, action, previous, desired)
        return
    stage = args.operator_sample
    receipts = json.loads((args.output / f"{stage}-receipts.json").read_text())
    terminal, = [row for row in receipts if row.get("status") == "written"]
    desired = 42 if stage == "B42" else 8
    capture(stage, desired, terminal)


if __name__ == "__main__":
    main()
