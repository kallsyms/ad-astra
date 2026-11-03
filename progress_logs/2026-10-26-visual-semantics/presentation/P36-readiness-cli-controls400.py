"""Exercise the exact399 CLI on a source-derived, read-only native image."""
import importlib.util
import json
from pathlib import Path
import struct
import sys
import tempfile
import types

REPO = Path(__file__).resolve().parents[3]
HERE = Path(__file__).resolve().parent
SOURCE = HERE / "P36-f5-arguments-sensitive-pair357.json"
BASE = HERE / "P12-direct-wrapper-read192.py"
BINDING = HERE.parent / "identity/levelmetric-recipient060/read_binding001.py"
sys.path.insert(0, str(REPO / "tools"))


def load(path, name):
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


class Image:
    def __init__(self, mode):
        self.mode = mode
        self.words = {}
        self.reads = []
        self.uuid = "PPU-16bfd19e9cba9a54ef537362c565c6b22e70b07a"
        self.mutated = False
        self.process_checks = 0
        self.code = json.loads(SOURCE.read_text())
        self.make()

    def put(self, address, *words):
        for index, word in enumerate(words):
            self.words[address + 4 * index] = word & 0xFFFFFFFF

    def key(self, address, key):
        self.put(address, key >> 32, key & 0xFFFFFFFF)

    def bytes(self, address, data):
        assert len(data) % 4 == 0
        self.put(address, *struct.unpack(">" + "I" * (len(data) // 4), data))

    def make(self):
        self.guardian = 0x30000042
        self.character = 0x200000010EF35EC8
        owner = 0x60010000
        self.put(0x01897C44, 0x01AB9D7C)
        self.put(0x01AB9D7C, 0x013E7CF0)
        self.put(0x013E7CF0 + 0x98, 0x01853EC8)
        self.put(0x01853EC8, 0x002FBA10)
        self.put(0x01B294F0, 0x60020000)
        self.put(0x600200CC, 0)
        for off, word in zip((0, 8, 12, 16, 24, 28, 32, 48),
                             (0x60030000, owner, 0x1B0, 20, 4, 0x1B0, 255, 0x11)):
            self.put(0x01A1D720 + off, word)
        self.put(0x60030008, 0x60030100)
        self.put(0x60030108, 0x60030200)
        self.put(0x60030200, 1)
        self.put(owner + 4, 1)
        self.key(owner + 0x18, self.character)
        self.put(owner + 0x4C, 0, 0x20000005, self.guardian)
        self.put(0x01896D50, 0x40000000)
        self.put(0x40000000, 0x40100000)
        # Exact package-bank buckets for these literal handles; no production resolver used.
        for bank, storage in ((0, 0x64000000), (1632, 0x65000000), (1633, 0x66000000)):
            table = 0x40100000 + bank * 64
            self.put(table + 0x10, storage)
            self.put(table + 0x30, 24, 0xFFFFFFFF)
        for index, address in ((1, 0x60050000), (2, 0x60060000), (3, 0x60070000),
                               (4, 0x60071000), (5, 0x60080000)):
            slot = 0x64000000 + index * 24
            self.put(slot + 8, slot - address)
        for storage, index, address in ((0x66000000, 0x1A8F, 0x600A0000),
                                        (0x65000000, 0x304, 0x600B0000)):
            slot = storage + index * 24
            self.put(slot + 8, slot - address)
        f12 = 0x60080000
        for off, word in ((4, 0x27C), (8, 0x8080295E), (0x14, 0x80802236),
                          (0x1C, 0x20000005), (0x130, 0x00822000),
                          (0x134, 0x20000005), (0x138, 0x1B8)):
            self.put(f12 + off, word)
        self.key(f12 + 0x180, self.character)
        self.put(f12 + 0x1B8 + 0x34, 0x41200000)
        binding = load(BINDING, "image_binding060")
        for address, word in binding.CODE.items():
            self.put(address, word)
        for span in self.code["native_spans"]:
            self.bytes(int(span["start"], 16), bytes.fromhex(span["raw_hex"]))
        self.put(0x01A1DEC0, 0x00030000)
        self.put(0x01917100, 0x1000, 0, 0x80)
        self.put(0x019182B0, 0x60090000)
        reg = 0x60090000
        self.put(reg + 4, 1, 31, 0, 0x8BD80DBE)
        self.put(reg + 0x510 + 14 * 28, 0x20000001, 0, 0x808026B9)
        self.put(reg + 0x510 + 22 * 28 + 12, 0x20000003, 0, 0)
        self.put(reg + 0x510 + 23 * 28 + 12, 0x20000004, 0, 0)
        f5 = 0x60050000
        self.put(f5, 0x80CC3A8F, 404, 0x808028DA)
        self.put(f5 + 0x104, 0x20000002)
        self.put(f5 + 0x108, 1000, 0, 1, 3, 0, 0, 0x811C9DC5, 0xFF00FFFF)
        self.put(f5 + 0x128, 0x00000222, 0x097AC005)
        self.put(f5 + 0x138, 1, 3, 0x01000000)
        sensor = 0x60060000
        self.put(sensor, 0x8BD80DBE, 0x0500000E, 0xFFFFFFFF, 0x808029A1)
        self.put(sensor + 0x14, 0)
        self.put(sensor + 0x3C, 0xFFFFFFFF, 0)
        self.put(0x600A0000, 763)
        span = next(row for row in self.code["selected_asset_spans"] if row["tag"] == "80cc3a8f")
        self.bytes(0x600A0000 + span["offset"], bytes.fromhex(span["raw_hex"]))
        self.put(0x60070000, 0x11111111, 0x22222222, 1)
        self.put(0x60071000, 0x33333333, 0x44444444, 1)
        # Independent full-token fixture: counter0x12/pool0x3d6/index5 ->097ac005.
        for off, word in zip((8, 12, 16, 24, 28, 32, 36, 48),
                             (0x62000000, 24, 8192, 4, 24, 0xFFFFFFFF, 0xFFFFFFFF, 0x3D6)):
            self.put(0x01A21CB0 + off, word)
        self.put(0x62000078 + 4, 0x12, 0x01000078)
        child = 0x61000000
        self.put(child, 0x80CC0304, 864, 0x80800610)
        self.put(child + 0x58, 1, 0x200)
        self.put(child + 0x200 + 0x6C, 0x100)
        self.event = child + 0x200 + 0x6C + 0x100
        self.put(self.event + 0x10, 7, 1, 0x40)
        self.value_address = self.event + 0x40 + 0x28
        self.put(self.value_address, 0x419C2C76)
        asset = 0x600B0000
        self.put(asset, 1612)
        self.put(asset + 860, 0x80800610)
        definition = asset + 864
        self.put(definition + 0xC0, 1, 0x10)
        self.put(definition + 0x10 + 0xD4, 0x124)
        shot = asset + 0x568
        self.put(shot - 4, 0x80801F00)
        self.put(shot + 0x1C, 0x02000000, 0x80CC0305)
        self.put(shot + 0x2C, 1, 0x18)
        self.put(asset + 0x5C0, 0xA26A34DD)
        self.put(0x01B27FE8, 0x600C0000)
        self.put(0x01B28210, 0x600D0000)
        self.put(0x600C0348, 0)
        self.put(0x600C03D8, 4)
        values = [-565., -580., 40., 0., 0., 0., 0., 0., 0., 0., 1., 0., 0., 0., 0., 1.]
        self.bytes(0x600D0460, struct.pack(">16f", *values))
        if self.mode == "outside_volume":
            self.put(0x60071008, 0)
        elif self.mode == "raw_shift32":
            self.put(owner + 0x4C, 32)
        elif self.mode == "foreign_character":
            self.key(owner + 0x18, self.character + 1)
        elif self.mode == "nonempty_source":
            self.put(f5 + 0x120, 0x41D61614)
        elif self.mode == "inactive_audio":
            self.put(self.event + 0x10, 0xFFFFFFFF)
        elif self.mode == "different_parameter":
            self.put(self.value_address, 0x4C66E1F7)

    def read(self, kind, address):
        assert kind == "read32", kind
        self.reads.append(address)
        value = self.words[address]
        if address == self.value_address and not self.mutated:
            self.mutated = True
            if self.mode == "child_generation_drift":
                self.put(0x6200007C, 0x13)
            elif self.mode == "late_owner_drift":
                self.put(0x60010054, self.guardian + 1)
        return value

    def read_many(self, requests):
        values = [self.read(kind, address) for kind, address in requests]
        if self.mode == "partial_vector" and requests[0][1] == 0x60050108:
            return values[:-1]
        return values

    def query_string(self, name):
        return {"id": "NPUB31202", "game-version": "01.24", "uuid": self.uuid}[name]

    def status(self):
        return {"status": "running"}

    def write(self, *args):
        raise AssertionError("readiness helper attempted a write")


def run_case(mode):
    image = Image(mode)
    fake = types.ModuleType("rpcs3ctl")
    fake.PineClient = lambda *args: image
    fake.ipc_socket_path = lambda port: Path("/not-a-live-socket")
    sys.modules["rpcs3ctl"] = fake
    helper = load(HERE / "P36-f5-readiness399.py", "readiness399")
    original = helper.load_module
    def dependencies(path, expected, name):
        module = original(path, expected, name)
        if name == "p12_read192":
            def guard(pid, start):
                assert (pid, start) == (123, 456)
                image.process_checks += 1
            module.process_guard = guard
        return module
    helper.load_module = dependencies
    with tempfile.TemporaryDirectory(prefix="p36-readiness-image-") as tmp:
        output = Path(tmp) / "result.json"
        sys.argv = [str(HERE / "P36-f5-readiness399.py"), "--pid", "123", "--start-ticks", "456",
                    "--guardian", hex(image.guardian), "--character", hex(image.character),
                    "--base-reader", str(BASE), "--binding-reader", str(BINDING),
                    "--source", str(SOURCE), "--expected-mask", "3", "--output", str(output)]
        code = helper.main()
        result = json.loads(output.read_text())
    assert (code == 0 and result["qualified"]) == (mode == "healthy"), (mode, code, result)
    if mode in ("outside_volume", "raw_shift32"):
        assert result["stage"] == "complete" and "error" not in result, result
    elif mode != "healthy":
        assert result.get("error"), result
    if mode == "healthy":
        assert image.process_checks == 2 and result["bytes_read"] <= 32768
        assert result["audio"]["value_hash"] == 0x419C2C76
    print(json.dumps(dict(case=mode, passed=True, qualified=result["qualified"],
                          stage=result["stage"], error=result.get("error"), reads=len(image.reads))))


if __name__ == "__main__":
    for mode in ("healthy", "outside_volume", "raw_shift32", "foreign_character", "nonempty_source", "inactive_audio",
                 "different_parameter", "partial_vector", "child_generation_drift", "late_owner_drift"):
        run_case(mode)
