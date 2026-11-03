"""Fixed F2 actor ownership and distinct family4 weak-path regressions."""
import importlib.util
import json
from pathlib import Path
import unittest

HERE = Path(__file__).resolve().parent

def load(name, path):
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module

reader = load("passenger217", HERE / "read_passenger217.py")
old = load("controls101", HERE / "test_passenger101.py")
SOURCE = json.loads((HERE / "source216.json").read_text())

class Fixture(old.Fixture):
    def __init__(self, attached=True, preactivation=False):
        super().__init__(attached)
        self.actor_rows = {}
        self.actor_handles = {4: 0x12340004, 6: 0x12340006}
        # Independently reviewed route071 fixture: actor pool01a1e168,
        # stride28e0, full token+2c and separate engine owner+30.
        self.memory.words(0x01A1E168, [0x66000000, 0x28E0])
        for index in (4, 6):
            handle = self.actor_handles[index]
            body = self.components[index]
            actor = 0x66000000 + (handle & 8191) * 0x28E0
            self.actor_rows[index] = actor
            self.memory.put(body + 0x174, reader.ABSENT if preactivation else handle)
            self.memory.put(body + 0x108, 3)
            self.memory.put(body + 0x14C, 0, 1)
            self.memory.words(actor + 0x2C, [handle, self.owners[index]])
            # Actual204 diagnostic pair:0/0 with native counter3669000874.
            # Family2 must never consume this unrelated weak field.
            self.weak(body + 0x2E0, 0, 3669000874)
            self.memory.words(body + 0x2E0, [0, 0])
        if preactivation:
            null = [0, 0x811C9DC5, 0xFF00FFFF]
            self.memory.words(self.authority, null)
            self.memory.words(self.components[21] + 0x108, null)
        for address, value in SOURCE["code_words"].items():
            self.memory.put(int(address, 16), value)

    def sample(self):
        return reader.sample(self.memory, lambda _: {"process": [11,22], "character": "200000000ef35ec8"}, SOURCE)

class Controls(unittest.TestCase):
    def test_canonical_family_dispatch_is_not_shared(self):
        import sys
        sys.path.insert(0, str(HERE.parents[3] / "tools"))
        from analyze_selected_account_state_rows import load_elf_lookup
        image = load_elf_lookup(HERE.parents[3] / ".d1/ps3-capture/EBOOT.1.24.ca.elf")
        self.assertEqual(image.read_u32(0x012DE8BC + 2*4), 0x00211048)
        self.assertEqual(image.read_u32(0x012DE8BC + 4*4), 0x00210A7C)
        self.assertEqual(image.read_u32(0x00255BA8), 0x80840174)
        self.assertEqual(image.read_u32(0x002141F8), 0x309F02E0)

    def test_family2_uses_full_actor_not_family4_weak_pair(self):
        fixture = Fixture()
        original = fixture.memory.read_many
        forbidden = {fixture.components[i] + offset for i in (4,6) for offset in (0x2E0,0x2E4)}
        def guarded(operations):
            self.assertFalse(any(address in forbidden for _,address in operations))
            return original(operations)
        fixture.memory.read_many = guarded
        result = fixture.sample()
        self.assertTrue(result["qualified"], result)
        self.assertTrue(result["engine_parent_matches_carrier"])
        self.assertEqual([x["actor_handle"] for x in result["f2_actor_attempts"]], [0x12340004,0x12340006])
        self.assertNotIn("weak_attempts", result)

    def test_family4_still_requires_its_full_weak_counter(self):
        fixture = Fixture()
        address = 0x60400000
        fixture.weak(address, fixture.owners[4], 9)
        diagnostic = {}
        self.assertEqual(reader.weak(reader.Read(fixture.memory), address, diagnostic), fixture.owners[4])
        fixture.memory.put(address, 10)
        with self.assertRaisesRegex(RuntimeError, "counter differs"):
            reader.weak(reader.Read(fixture.memory), address, {})

    def test_preallocation_actor_absence_has_no_parent_claim(self):
        result = Fixture(preactivation=True).sample()
        self.assertTrue(result["qualified"], result)
        self.assertNotIn("engine_parent_matches_carrier", result)
        self.assertTrue(all(r["entity_absent"] for r in result["actors"].values()))

    def test_active_actor_absence_refuses(self):
        fixture = Fixture()
        fixture.memory.put(fixture.components[4]+0x174, reader.ABSENT)
        self.assertIn("active F2 actor is absent", fixture.sample()["error"])

    def test_stale_full_actor_generation_refuses(self):
        fixture = Fixture()
        fixture.memory.put(fixture.actor_rows[4]+0x2C, 0x12342004)
        self.assertIn("full actor generation", fixture.sample()["error"])

    def test_actor_engine_owner_is_distinct_from_actor_token(self):
        result = Fixture().sample()
        self.assertTrue(result["qualified"], result)
        row = result["f2_actor_attempts"][0]
        self.assertNotEqual(row["actor_handle"], row["entity_owner"])
        self.assertEqual(result["actors"]["4"]["entity"]["owner"], row["entity_owner"])

    def test_requested_reference_is_not_actual_parent(self):
        fixture = Fixture()
        fixture.memory.put(fixture.owner_rows[fixture.owners[4]]+0x2C, fixture.owners[6]+1)
        result = fixture.sample()
        self.assertTrue(result["qualified"], result)
        self.assertFalse(result["engine_parent_matches_carrier"])

    def test_late_actor_replacement_fails_final_fence(self):
        fixture = Fixture()
        original = fixture.memory.read_many
        seen = 0
        def replace(operations):
            nonlocal seen
            result = original(operations)
            if operations == [("read32", fixture.components[4]+0xA18), ("read32", fixture.components[4]+0xA1C)]:
                seen += 1
                if seen == 2:
                    fixture.memory.put(fixture.actor_rows[4]+0x2C, 0x12342004)
            return result
        fixture.memory.read_many = replace
        self.assertIn("lifetime bracket", fixture.sample()["error"])

    def test_engine_owner_and_retirement_are_still_required(self):
        for offset,value in ((12,0x00800010),(4,2)):
            fixture = Fixture()
            fixture.memory.put(fixture.owner_rows[fixture.owners[4]]+offset,value)
            self.assertFalse(fixture.sample()["qualified"])

    def test_retired_controller_refuses(self):
        fixture = Fixture()
        fixture.memory.put(fixture.components[4]+0x14C,1,1)
        self.assertIn("controller is retired",fixture.sample()["error"])

if __name__ == "__main__":
    unittest.main()
