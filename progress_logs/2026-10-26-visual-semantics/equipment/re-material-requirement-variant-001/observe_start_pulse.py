#!/usr/bin/env python3
"""Observe one standard FlowRunner pulse without editing the controller tool."""

import argparse
import ctypes
import hashlib
import json
import sys
import time
from pathlib import Path

sys.path.insert(0, "/run/tools")
if not Path("/run/tools/rpcs3ctl.py").exists():
    sys.path.insert(0, str(Path(__file__).resolve().parents[4] / "tools"))
import rpcs3ctl as control


def x11_pressed_keycodes():
    library = ctypes.CDLL("libX11.so.6")
    library.XOpenDisplay.argtypes = [ctypes.c_char_p]
    library.XOpenDisplay.restype = ctypes.c_void_p
    library.XQueryKeymap.argtypes = [ctypes.c_void_p, ctypes.POINTER(ctypes.c_ubyte)]
    library.XCloseDisplay.argtypes = [ctypes.c_void_p]
    display = library.XOpenDisplay(None)
    if not display:
        raise RuntimeError("owned X11 display unavailable")
    try:
        state = (ctypes.c_ubyte * 32)()
        if not library.XQueryKeymap(display, state):
            raise RuntimeError("X11 key-state query failed")
        return [key for key in range(256) if state[key // 8] & (1 << (key % 8))]
    finally:
        library.XCloseDisplay(display)


class ObservedClient(control.PineClient):
    def record(self, row):
        self.records.append(row)
        with self.journal.open("a") as stream:
            stream.write(json.dumps(row, sort_keys=True) + "\n")

    def d1_pad_set(self, **values):
        started = time.monotonic_ns()
        super().d1_pad_set(**values)
        acknowledged = time.monotonic_ns()
        row = {
            "set_started_monotonic_ns": started,
            "set_acknowledged_monotonic_ns": acknowledged,
            "set_requested": values,
            "expected_buttons": values.get("buttons", 0),
        }
        # Keep the standard press/finally path intact even if a diagnostic get
        # fails. The caller rejects the observation after the bounded flow.
        try:
            state = super().d1_pad_get(values.get("port", 0))
            row["overlay_readback"] = state
            row["mask_matches"] = state["buttons"] == row["expected_buttons"]
        except Exception as error:
            row["readback_error"] = str(error)
            row["mask_matches"] = False
        row["readback_finished_monotonic_ns"] = time.monotonic_ns()
        self.record(row)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--expected-pid", type=int, required=True)
    parser.add_argument("--case", type=Path, required=True)
    args = parser.parse_args()
    case = args.case.resolve()
    if not case.is_relative_to(Path("/run/evidence/cases")):
        raise SystemExit("only an owned trial case is allowed")
    if control.read_pid() != args.expected_pid:
        raise SystemExit("tracked owned RPCS3 PID differs")
    binary = Path(f"/proc/{args.expected_pid}/exe").resolve()
    if hashlib.sha256(binary.read_bytes()).hexdigest() != "fe2b034f1315a1bb62523b91cf4f9fd8d81fdee1e04b03eca78029840087a12a":
        raise SystemExit("exact qualified custom RPCS3 required")
    journal = case / "start-pad-readbacks.jsonl"
    journal.touch(exist_ok=False)
    client = ObservedClient(28012)
    client.journal, client.records = journal, []
    if client.status()["status"] != "running" or client.query_string("id") != "NPUB31202" or client.query_string("uuid") != "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a":
        raise SystemExit("exact running Destiny binding required")
    before = client.d1_pad_get(0)
    if before["buttons"] != 0:
        raise SystemExit("initial injected buttons are not neutral; no pulse sent")
    keys = x11_pressed_keycodes()
    (case / "pre-pulse-keyboard.json").write_text(json.dumps({
        "method": "read-only XQueryKeymap on the owned display",
        "pressed_keycodes": keys,
        "limit": "X11 state does not independently expose Qt or guest button state."}, indent=2) + "\n")
    if keys:
        raise SystemExit("physical X11 keys remain held; no pulse sent")
    (case / "pre-pulse-overlay.json").write_text(json.dumps(before, indent=2) + "\n")
    flow = case / "start-pulse-flow.json"
    document = {"name": "start-pulse-observer-008", "defaults": {
        "pad_clear_on_exit": False, "pad_neutral_ttl_ms": 30000}, "steps": [
        {"press": {"button": "start", "duration": 0.08, "preconnect": 0.2, "neutral_ttl_ms": 30000}},
        {"wait": 5}]}
    flow.open("x").write(json.dumps(document, indent=2) + "\n")
    output = case / "start-pulse-flow"
    if output.exists():
        raise SystemExit("pulse output already exists; inspect before retry")
    parsed = control.build_parser().parse_args([
        "flow", str(flow), "--full-screen", "--output-dir", str(output)])
    runner = control.FlowRunner(parsed, document)
    runner.pad_client = client
    control.screenshot(case / "pre-pulse.png", True, args.expected_pid, require_window=False)
    summary = runner.run()
    masks = [row["expected_buttons"] for row in client.records]
    valid = masks == [0, 16, 0] and all(row["mask_matches"] for row in client.records)
    report = {"configured_pulse_seconds": 0.08, "requested_masks": masks,
              "overlay_readbacks_match": valid, "flow": summary,
              "limit": "Overlay readback is not a guest-consumed button trace. Each observer query adds a measured round-trip before the unchanged FlowRunner sleep; actual pulse bounds are retained in the journal. No field publication is performed."}
    if len(client.records) == 3:
        pressed, neutral = client.records[1:]
        report["pulse_time_lower_bound_ms"] = (neutral["set_started_monotonic_ns"] - pressed["set_acknowledged_monotonic_ns"]) / 1e6
        report["pulse_time_upper_bound_ms"] = (neutral["set_acknowledged_monotonic_ns"] - pressed["set_started_monotonic_ns"]) / 1e6
    (case / "start-pulse-observer-result.json").write_text(json.dumps(report, indent=2) + "\n")
    print(json.dumps({key: value for key, value in report.items() if key != "flow"}))
    return 0 if valid else 2


if __name__ == "__main__":
    raise SystemExit(main())
