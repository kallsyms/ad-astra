"""Exercise exact Source225 readiness against finite literal native-image failures."""
import importlib.util
import json
from pathlib import Path
import struct
import sys
import tempfile
import types

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parents[2] / "tools"))


def load(path, name):
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


prior = load(HERE / "P36-readiness-cli-controls400.py", "source_image400")


class Image(prior.Image):
    def make(self):
        super().make()
        registry = 0x60090000
        self.put(0x01ABC8AC, 0x600E0000)
        self.put(0x600E0090, 64)
        self.put(registry + 4, 1, 128, 0, 0x41D61614)
        self.put(registry + 0x510 + 45 * 28, 0x20000001, 0, 0x808026B9)
        self.put(registry + 0x510 + 104 * 28 + 12, 0x20000003, 0, 0x12345678)
        self.put(0x60050000, 0x80CB88E4, 404, 0x808028DA)
        self.put(0x60050108, 1000, 0, 0, 0, 0, 0, 0x41D61614, 0x2C000068)
        self.put(0x60050128, 0x222, 0x097AC005, 0x02010000)
        self.put(0x60060000, 0x41D61614, 0x0500002D, 0xFFFFFFFF, 0x808029A1)
        self.bytes(0x60070010, struct.pack(">8f", 1, 0, 0, 0, -560, -595, 40, 1))
        source = json.loads((HERE / "P39-one-shot-phase-source922.json").read_text())
        for span in source["native_spans"]:
            self.bytes(int(span["start"], 16), bytes.fromhex(span["raw_hex"]))
        child = 0x61000000
        self.put(child, 0x80CC07B0, 832, 0x80800610, 0, 0, 0x097AC005, 0xFFFFFFFF, 0x097B8006)
        self.entity_handle = 0x097B8006
        self.put(child + 0x1C, self.entity_handle)
        self.put(child + 0x58, 1, 0x200)
        self.put(child + 0x200 + 0x6C, 0x100)
        self.event = child + 0x36C
        self.put(self.event, 0, 0, 0, 0x01000000, 0xFFFFFFFF)
        self.put(child + 0x88, 1)
        self.put(0x01A21388, 0x0185FBF0)
        raw = next((HERE / "P39-source225-784").glob("80cc07b0*.bin")).read_bytes()
        asset = 0x600F0000
        slot = 0x65000000 + 0x7B0 * 24
        self.put(slot + 8, slot - asset)
        self.bytes(asset, raw)
        self.put(0x01A1D9E0 + 8, 0x63000000, 192, 1500)
        self.entity = 0x63000480
        self.put(self.entity, 0x12, 0, 0, self.entity_handle)
        self.put(self.entity + 0x7C, 5)
        self.bytes(self.entity + 0xA0, struct.pack(">4f", 0, 0, 0, 1))
        self.put(0x01A203E4, 0x63060000)
        self.link = 0x63060000 + (self.entity_handle & 0x1FFF) * 4
        self.put(self.link, 0xFFFFFFFF)
        self.descriptor = 0x600F1000
        self.put(0x40113B10, 0x67000000)
        self.put(0x40113B30, 24, 0xFFFFFFFF)
        descriptor_slot = 0x67000000 + 0x19CE * 24
        self.put(descriptor_slot + 8, descriptor_slot - self.descriptor)
        self.put(self.descriptor, 92, 0x445AB4F9, 0x811C9DC5)
        self.bytes(self.entity + 0xB0, struct.pack(">4f", -560, -595, 40, 1))
        self.put(0x01A1DB70 + 0xC, 96, 0x63050000)
        self.cache = 0x630501E0
        self.bytes(self.cache, struct.pack(">6f", -560, -595, 40, 0, 1, 0))
        if self.mode == "phase_not_started":
            self.put(self.event + 0xC, 0)
        elif self.mode == "phase_pending_delay":
            self.put(self.event + 0xC, 0x02000000)
        elif self.mode == "wrong_start_callback":
            self.put(0x0185FBF0, 0x005F9A18)
        elif self.mode == "uninitialized_optional_cache":
            self.put(self.cache + 12, 0xFFFFFFFF)
        elif self.mode == "foreign_entity_generation":
            self.put(self.entity + 0xC, self.entity_handle + 0x800000)
        elif self.mode == "unexpected_persistent_handle":
            self.put(self.event + 0x10, 17)
        elif self.mode == "foreign_descriptor_sentinel":
            self.put(self.descriptor + 8, 0x12345678)
        elif self.mode == "linked_transform_source":
            self.put(self.link, 0x097AC005)
        elif self.mode == "nonfinite_entity_input":
            self.put(self.entity + 0xA0, 0x7FC00000)
        elif self.mode == "foreign_Source":
            self.put(0x60050124, 0x2C000067)
        elif self.mode == "misaligned_source":
            self.put(registry + 0x510 + 104 * 28 + 16, 4)
        elif self.mode == "null_event_node":
            self.put(child + 0x200 + 0x6C, 0)

    def read(self, kind, address):
        value = super().read(kind, address)
        if address == self.entity + 0xBC and not self.mutated:
            self.mutated = True
            if self.mode == "emitter_generation_drift":
                self.put(self.entity + 0xC, self.entity_handle + 0x800000)
        return value


def run_case(mode):
    image = Image(mode)
    fake = types.ModuleType("rpcs3ctl")
    fake.PineClient = lambda *args: image
    fake.ipc_socket_path = lambda port: Path("/not-a-live-socket")
    sys.modules["rpcs3ctl"] = fake
    helper = load(HERE / "P39-source-readiness923.py", "source_read794")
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
    with tempfile.TemporaryDirectory(prefix="p39-read-control-") as tmp:
        output = Path(tmp) / "result.json"
        sys.argv = [str(HERE / "P39-source-readiness923.py"), "--pid", "123", "--start-ticks", "456",
                    "--guardian", hex(image.guardian), "--character", hex(image.character),
                    "--base-reader", str(prior.BASE), "--binding-reader", str(prior.BINDING),
                    "--utility-reader", str(HERE / "P36-f5-readiness399.py"),
                    "--source", str(HERE / "P39-one-shot-phase-source922.json"),
                    "--require-emitter", "--output", str(output)]
        code = helper.main()
        result = json.loads(output.read_text())
    assert (code == 0 and result["qualified"]) == (mode in ("healthy", "uninitialized_optional_cache")), (mode, code, {key:result.get(key) for key in ("stage","error","error_type")})
    if mode in ("healthy", "uninitialized_optional_cache"):
        assert result["emitter"]["world_position"] == [-560, -595, 40]
        assert image.process_checks == 2 and result["bytes_read"] <= 32768
    else:
        assert result.get("error"), result
    print(json.dumps(dict(case=mode, passed=True, qualified=result["qualified"],
                          stage=result["stage"], error=result.get("error"), reads=len(image.reads))))


if __name__ == "__main__":
    for case in ("healthy", "uninitialized_optional_cache", "phase_not_started", "phase_pending_delay",
                 "wrong_start_callback", "foreign_entity_generation", "unexpected_persistent_handle",
                 "foreign_descriptor_sentinel", "linked_transform_source", "nonfinite_entity_input", "foreign_Source",
                 "misaligned_source", "null_event_node", "emitter_generation_drift"):
        run_case(case)
