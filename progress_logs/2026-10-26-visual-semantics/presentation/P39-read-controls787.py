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
        self.put(0x01ABC8AC, 0x600E0000)
        self.put(0x600E0090, 64)
        registry = 0x60090000
        self.put(registry + 4, 1, 128, 0, 0x41D61614)
        self.put(registry + 0x510 + 45 * 28, 0x20000001, 0, 0x808026B9)
        self.source_tuple = registry + 0x510 + 104 * 28 + 12
        self.put(self.source_tuple, 0x20000003, 0, 0x12345678)
        self.put(0x60050000, 0x80CB88E4, 404, 0x808028DA)
        self.put(0x60050108, 0xFFFFFFFF, 0xFF000000, 0, 0, 0, 0, 0x811C9DC5, 0xFF00FFFF)
        self.put(0x60050128, 0xFFFFFFFF, 0xFFFFFFFF, 0)
        self.put(0x60060000, 0x41D61614, 0x0500002D, 0xFFFFFFFF, 0x808029A1)
        self.transform_address = 0x60070010
        self.bytes(self.transform_address, struct.pack(">8f", 1, 0, 0, 0, -560, -595, 40, 1))
        for span in json.loads((HERE / "P39-Source225-sensitive-candidate785.json").read_text())["native_spans"]:
            self.bytes(int(span["start"], 16), bytes.fromhex(span["raw_hex"]))
        if self.mode == "missing_tuple":
            self.put(self.source_tuple, 0xFFFFFFFF)
        elif self.mode == "wrong_world":
            self.put(0x600E0090, 144)
        elif self.mode == "outside_namespace":
            self.put(registry + 8, 104)
        elif self.mode == "nonfinite_transform":
            self.put(self.transform_address, 0x7FC00000)

    def read(self, kind, address):
        value = super().read(kind, address)
        if address == self.transform_address + 28 and not self.mutated:
            self.mutated = True
            if self.mode == "late_owner_drift":
                self.put(0x60010054, self.guardian + 1)
            elif self.mode == "transform_drift":
                self.put(self.transform_address, 0x40000000)
        return value

    def read_many(self, requests):
        values = [self.read(kind, address) for kind, address in requests]
        if self.mode == "partial_transform" and requests[0][1] == self.transform_address:
            return values[:-1]
        return values


def run_case(mode):
    image = Image(mode)
    fake = types.ModuleType("rpcs3ctl")
    fake.PineClient = lambda *args: image
    fake.ipc_socket_path = lambda port: Path("/not-a-live-socket")
    sys.modules["rpcs3ctl"] = fake
    helper = load(HERE / "P39-source-readiness786.py", "source_read786")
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
        sys.argv = [str(HERE / "P39-source-readiness786.py"), "--pid", "123", "--start-ticks", "456",
                    "--guardian", hex(image.guardian), "--character", hex(image.character),
                    "--base-reader", str(prior.BASE), "--binding-reader", str(prior.BINDING),
                    "--utility-reader", str(HERE / "P36-f5-readiness399.py"),
                    "--source", str(HERE / "P39-Source225-sensitive-candidate785.json"),
                    "--output", str(output)]
        code = helper.main()
        result = json.loads(output.read_text())
    assert (code == 0 and result["qualified"]) == (mode == "healthy"), (mode, code, result)
    if mode == "healthy":
        assert result["transform104"]["scalar_values"] == [1, 0, 0, 0, -560, -595, 40, 1]
        assert image.process_checks == 2 and result["bytes_read"] <= 32768
    else:
        assert result.get("error"), result
    print(json.dumps(dict(case=mode, passed=True, qualified=result["qualified"],
                          stage=result["stage"], error=result.get("error"), reads=len(image.reads))))


if __name__ == "__main__":
    for case in ("healthy", "wrong_world", "missing_tuple", "outside_namespace", "nonfinite_transform",
                 "partial_transform", "late_owner_drift", "transform_drift"):
        run_case(case)
