"""Run the exact read-only CLI against literal source assets and native image controls."""

import hashlib
import importlib.util
import json
from pathlib import Path
import struct
import sys
import tempfile
import types


HERE = Path(__file__).resolve().parent
REPO = HERE.parents[2]
sys.path.insert(0, str(REPO / "tools"))


def load(path, name):
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


old = load(HERE / "P36-readiness-cli-controls400.py", "source_image400")


class Image(old.Image):
    def make(self):
        super().make()
        self.timer_reads = 0
        self.put(0x01ABC8AC, 0x600E0000)
        self.put(0x600E0090, 144)
        registry = 0x60090000
        self.put(registry + 4, 1, 18, 0, 0xC588D132)
        self.controllers = {}
        self.assets = {}
        for bank, storage in ((1669, 0x67000000), (1664, 0x68000000)):
            table = 0x40100000 + bank * 64
            self.put(table + 0x10, storage)
            self.put(table + 0x30, 24, 0xFFFFFFFF)
        for ordinal, (index, tag) in enumerate(((14, 0x80D0BAF3), (15, 0x80D0BAF4), (17, 0x80D0BAF6))):
            component = 0x60100000 + ordinal * 0x2000
            sensor = component + 0x1000
            component_handle = 0x20000010 + ordinal * 2
            sensor_handle = component_handle + 1
            for handle, address in ((component_handle, component), (sensor_handle, sensor)):
                slot = 0x64000000 + (handle & 0x1FFF) * 24
                self.put(slot + 8, slot - address)
            self.put(registry + 0x510 + index * 28, component_handle, 0, 0x808026B9)
            self.put(component, tag, 404, 0x808028DA)
            self.put(component + 0x104, sensor_handle)
            marker, flags = ((0, 0x00010000) if index == 14 else
                             (0, 0x01000000) if index == 15 else (0, 0x02010000))
            self.put(component + 0x108, 1000, marker << 24, 0, 0, 0, 0, 0x811C9DC5, 0xFF00FFFF)
            self.put(component + 0x128, 0xFFFFFFFF, 0xFFFFFFFF, flags)
            self.put(sensor, 0xC588D132, 0x05000000 | index, 0xFFFFFFFF, 0x808029A1)
            self.put(sensor + 0x14, 0)
            self.put(sensor + 0x3C, 0xFFFFFFFF, 0)
            asset = 0x60110000 + ordinal * 0x1000
            slot = 0x67000000 + (tag & 0x1FFF) * 24
            self.put(slot + 8, slot - asset)
            raw = next((HERE / "P38-marker255-source615" / f"{tag:08x}").glob("*.bin")).read_bytes()
            self.bytes(asset, raw[:len(raw) // 4 * 4])
            self.controllers[index] = component
            self.assets[index] = asset
        child = 0x61002000
        self.child_slot = 0x62000000 + 7 * 24
        self.put(self.child_slot + 4, 0x12, self.child_slot - child)
        self.put(self.controllers[17] + 0x128, 0x222, 0x097AC007, 0x02010000)
        self.put(child, 0x80D0057F, 832, 0x80800610)
        self.put(child + 0x48, 1, 0x200)
        self.put(child + 0x200 + 0x5C, 0x100)
        self.trigger = child + 0x35C
        self.put(self.trigger + 8, 13000, 0x01000000, 0)
        self.put(child + 0x70, 1)
        self.put(child + 0x78, 0x400)
        self.put(child + 0x488, 0)
        self.put(child + 0x150, 0x00020000, 0x00000008)
        child_asset = 0x60120000
        slot = 0x68000000 + 0x57F * 24
        self.put(slot + 8, slot - child_asset)
        raw = next((HERE / "P38-marker255-liveness618/80d0057f").glob("*.bin")).read_bytes()
        self.bytes(child_asset, raw)
        for filename in ("P38-marker255-source615.json", "P38-trigger-domain-correction687.json"):
            for span in json.loads((HERE / filename).read_text())["native_spans"]:
                self.bytes(int(span["start"], 16), bytes.fromhex(span["raw_hex"]))
        if self.mode == "nonempty_source":
            self.put(self.controllers[17] + 0x120, 0x41D61614)
        elif self.mode == "wrong_controller":
            self.put(self.controllers[17], 0x80D0BAF4)
        elif self.mode == "wrong_prerequisite":
            self.put(self.assets[15] + 0x214, 0x0500000E)
        elif self.mode == "child_generation":
            self.put(self.child_slot + 4, 0x13)
        elif self.mode == "expired_trigger":
            self.put(self.trigger + 8, 0)
        elif self.mode == "cancelled_trigger":
            self.put(self.trigger + 0x10, 0x01000000)
        elif self.mode == "expiry_bypass_minus1":
            self.put(self.trigger + 8, 0xFFFFFFFF)
        elif self.mode == "other_negative":
            self.put(self.trigger + 8, 0xFFFFFFFE)
        elif self.mode == "trigger_shutdown2":
            self.put(self.trigger + 0xC, 0x02000000)
        elif self.mode == "latched_successor":
            self.put(self.controllers[15] + 0x130, 0x01010000)

    def read(self, kind, address):
        if address == self.trigger + 8:
            self.timer_reads += 1
            if self.mode == "natural_countdown":
                self.put(address, 13000 - self.timer_reads)
            elif self.mode == "late_owner_drift" and self.timer_reads == 1:
                self.put(0x60010054, self.guardian + 1)
        return super().read(kind, address)

    def read_many(self, requests):
        values = [self.read(kind, address) for kind, address in requests]
        if self.mode == "partial_vector" and requests[0][1] == self.controllers[17] + 0x108:
            return values[:-1]
        return values


def run_case(mode):
    image = Image(mode)
    fake = types.ModuleType("rpcs3ctl")
    fake.PineClient = lambda *args: image
    fake.ipc_socket_path = lambda port: Path("/not-a-live-socket")
    sys.modules["rpcs3ctl"] = fake
    helper = load(HERE / "P38-f5-stop-read688.py", "stop_read688")
    original = helper.load

    def dependencies(path, expected, name):
        module = original(path, expected, name)
        if name == "p12_read192":
            def guard(pid, start):
                assert (pid, start) == (123, 456)
                image.process_checks += 1
            module.process_guard = guard
        return module

    helper.load = dependencies
    utility = HERE / "P36-f5-readiness399.py"
    with tempfile.TemporaryDirectory(prefix="p38-read-control-") as tmp:
        output = Path(tmp) / "result.json"
        sys.argv = [str(HERE / "P38-f5-stop-read688.py"), "--pid", "123", "--start-ticks", "456",
                    "--guardian", hex(image.guardian), "--character", hex(image.character),
                    "--base-reader", str(old.BASE), "--binding-reader", str(old.BINDING),
                    "--utility-reader", str(utility), "--utility-sha256", hashlib.sha256(utility.read_bytes()).hexdigest(),
                    "--source", str(HERE / "P38-marker255-source615.json"),
                    "--liveness-source", str(HERE / "P38-trigger-domain-correction687.json"),
                    "--phase", "15-pending", "--output", str(output)]
        code = helper.main()
        result = json.loads(output.read_text())
    positive = mode in ("healthy", "natural_countdown", "expiry_bypass_minus1")
    assert (code == 0 and result["qualified"]) == positive, (mode, code, result)
    if positive:
        assert image.process_checks == 2 and result["bytes_read"] <= 32768
        assert result["controllers"]["17"]["trigger"]["trigger_phase"] == 1
        counters = result["controllers"]["17"]["trigger"]["before"]["counters"]
        assert counters == [-1, -1] if mode == "expiry_bypass_minus1" else min(counters) > 0
    else:
        assert result.get("error") or result.get("stage") == "complete", result
    print(json.dumps(dict(case=mode, passed=True, qualified=result["qualified"],
                          stage=result["stage"], error=result.get("error"), reads=len(image.reads))))


if __name__ == "__main__":
    for case in ("healthy", "natural_countdown", "expiry_bypass_minus1", "other_negative", "trigger_shutdown2", "foreign_character", "nonempty_source", "wrong_controller",
                 "wrong_prerequisite", "child_generation", "expired_trigger", "cancelled_trigger",
                 "latched_successor", "partial_vector", "late_owner_drift"):
        run_case(case)
