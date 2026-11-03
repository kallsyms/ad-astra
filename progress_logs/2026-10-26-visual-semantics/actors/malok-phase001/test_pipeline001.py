"""Exercise the complete caller with filesystem receipts and opaque tool output.

The tool adapter below is synthetic. It tests supervision and refusal behavior;
only the framing test uses a retained original S05, not a live scalar endpoint.
"""

import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import threading
import time
import unittest
from unittest.mock import patch



HERE = Path(__file__).resolve().parent
REPO = next((path for path in HERE.parents if (path / "tools").is_dir()), HERE)
TOOLS = Path(__import__("os").environ.get("MALOK_TOOLS", REPO / "tools"))
sys.path.insert(0, str(TOOLS))
ORIGINAL = Path(__import__("os").environ.get("MALOK_FRAMING_FIXTURE", REPO / "captures/rpcs3/analysis/20261010-saber-carry-native/independent-intro-kills-and-boss-publication.json"))


def retained_body():
    raw = ORIGINAL.read_bytes()
    if hashlib.sha256(raw).hexdigest() != "6c8d4f5402502908c73d067c7183404bd253e0599ffea3099f1d2d3e09bd41a2":
        raise AssertionError("retained original differs")
    row = json.loads(raw)["ordered_boss_argument_publications"][0]
    body = bytes.fromhex(row["body_hex"])
    if hashlib.sha256(body).hexdigest() != row["body_sha256"]:
        raise AssertionError("retained body differs")
    return body


def envelope(body):
    return bytes(9) + (5).to_bytes(4, "big") + len(body).to_bytes(4, "big") + body


class Pipeline:
    """Small external-tool adapter; the caller still performs real file I/O."""

    def __init__(self, root, proof, mode, stdout, stderr):
        self.root, self.proof, self.mode = root, proof, mode
        self.samples = root / "evidence/scalar-offline/samples.jsonl"
        self.done = threading.Event()
        self.seen = []
        self.value = 0
        self.error = None
        self.thread = threading.Thread(target=self.run, daemon=True)
        stdout.write(b"opaque command output, deliberately not JSON\n")
        stderr.write(b"opaque diagnostic output\n")
        self.thread.start()

    def poll(self):
        return 0 if self.done.is_set() else None

    def wait(self, timeout=None):
        if not self.done.wait(timeout):
            raise subprocess.TimeoutExpired("owned synthetic sampler", timeout)
        if self.error:
            raise AssertionError("pipeline fixture failed") from self.error
        return 0

    def append(self, path, row):
        with path.open("a") as output:
            output.write(json.dumps(row) + "\n")

    def frame(self, sequence):
        # Change only the 32-bit sequence in this framing fixture. Payload
        # semantics are independently checked by the producer/native tests.
        bits = "".join(f"{byte:08b}" for byte in retained_body())
        assert bits[8] == "0"
        bits = bits[:9] + f"{sequence:032b}" + bits[41:]
        # Only synthetic recipient metadata is retargeted for this CLI tool
        # adapter. Original authority payload bodies are tested separately.
        source = f"{0xD420FC29:032b}{3:07b}{32768 + 56:016b}"
        target = f"{0x41A5545B:032b}{3:07b}{32768 + 6:016b}"
        assert bits.count(source) == 1
        bits = bits.replace(source, target)
        body = bytes(int(bits[i:i + 8], 2) for i in range(0, len(bits), 8))
        return dict(kind="bap_frame", direction="server_to_client", conn_index=1,
                    id=9, frame_order=sequence, frame_ts=time.time(),
                    payload_hex=envelope(body).hex())

    def run(self):
        try:
            self.samples.touch()
            while not self.samples.with_suffix(".stop").exists():
                request_path = self.root / "probe/request.json"
                if request_path.exists():
                    raw = request_path.read_bytes()
                    request = json.loads(raw)
                    label = request["case_id"]
                    if label not in self.seen:
                        self.seen.append(label)
                        action = request["action"]
                        mutating = action in ("publish", "restore")
                        status = "written" if mutating else "observed"
                        if label.endswith("-one") and self.mode == "uncertain":
                            status = "publication_error_state_may_be_uncertain"
                        if label.endswith("-cleanup-restore") and self.mode == "uncertain_cleanup":
                            status = "publication_error_state_may_be_uncertain"
                        result = {}
                        if mutating and status == "written":
                            self.value = request["value"][0]["Values"][0] if action == "publish" else 0
                            frame = self.frame(len(self.seen))
                            if label.endswith("-one") and self.mode == "late":
                                frame["frame_ts"] -= 1
                            self.append(Path(self.proof["trace_path"]), frame)
                            if label.endswith("-one") and self.mode in ("duplicate", "uncertain_cleanup", "stale"):
                                self.append(Path(self.proof["trace_path"]), frame)
                            result = dict(epoch=0, sensor_sequence_after=len(self.seen))
                        receipt = dict(case_id=label, request_sha256=hashlib.sha256(raw).hexdigest(),
                                       binary_sha256=self.proof["binary_sha256"],
                                       source_digest=self.proof["source_digest"], status=status, result=result)
                        self.append(self.root / "probe/receipts.jsonl", receipt)
                        if label.endswith("-one") and self.mode == "stale":
                            break
                now = time.time()
                self.append(self.samples, dict(status="sample", value=self.value,
                                              read_start_unix=now, read_end_unix=now))
                time.sleep(.002)
        except BaseException as error:
            self.error = error
        finally:
            self.done.set()

