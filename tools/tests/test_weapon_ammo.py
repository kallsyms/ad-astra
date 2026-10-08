import json
from pathlib import Path
import sys
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import rpcs3_weapon_ammo as ammo


class Snapshot:
    """Compact independent native observation with simulated resource indirection."""
    def __init__(self):
        self.fixture = json.loads((Path(__file__).parent / "fixtures" /
                                   "owned-weapon-ammo.json").read_text())
        self.memory = {}
        self.owner = self.fixture["owner"]
        self.selector_handle = int(self.fixture["selector_handle"], 16)
        self.selector = int(self.fixture["selector"], 16)
        first = self.fixture["weapons"][0]
        table = int(first["entity_address"], 16) - (first["entity_owner"] & 8191) * 0xC0
        self.store(ammo.ENTITY_TABLE, [table, 0xC0])
        self.store(table + (self.owner & 8191) * 0xC0 + 12, [self.owner])
        self.component(self.selector_handle, self.selector,
                       [0x80A75112, 0x274, 0x808024B2, 0, 0xFFF40001,
                        self.selector_handle, 0xFFFFFFFF, self.owner])
        self.store(self.selector + 0x100, [0])
        for weapon in self.fixture["weapons"]:
            self.store(self.selector + 0x110 + weapon["slot"] * 12, [weapon["entity_owner"]])
            entity = int(weapon["entity_address"], 16)
            self.store(entity + 12, [weapon["entity_owner"]])
            self.store(entity + 0x78, [int(weapon["weapon_handle"], 16)])
            for prefix in ("weapon", "state", "magazine"):
                self.component(int(weapon[prefix + "_handle"], 16),
                               int(weapon[prefix + "_component"], 16),
                               [int(v, 16) for v in weapon[prefix + "_header"]])
            self.store(int(weapon["weapon_component"], 16) + 0x50,
                       [int(weapon["state_handle"], 16)])
            self.store(int(weapon["state_component"], 16) + 0x564,
                       [int(weapon["magazine_handle"], 16), int(weapon["magazine_offset"], 16)])
            for offset, value in weapon["magazine_fields"].items():
                self.store(int(weapon["magazine"], 16) + int(offset, 16), [int(value, 16)])

    def component(self, handle, address, header):
        self.store(0x01896D50, [0x60000000])
        self.store(0x60000000, [0x61000000])
        table = 0x61000000 + ((handle >> 13) & 1023) * 64
        self.store(table + 0x10, [0x62000000])
        self.store(table + 0x30, [24, 0xFFFFFFFF])
        slot = 0x62000000 + (handle & 8191) * 24
        self.store(slot + 8, [(slot - address) & 0xFFFFFFFF])
        self.store(address, header)

    def store(self, address, values):
        self.memory.update({address + i * 4: value for i, value in enumerate(values)})

    def read(self, kind, address):
        assert kind == "read32"
        return self.memory[address]

    def read_many(self, requests):
        return [self.read(kind, address) for kind, address in requests]

    def query_string(self, name):
        assert name == "uuid"
        return ammo.UUID

    def status(self):
        return {"status": "running"}


class WeaponAmmoTest(unittest.TestCase):
    def test_loaded_rocket_is_available_despite_zero_reserve(self):
        snapshot = Snapshot()
        observed = ammo.read_weapons(snapshot, snapshot.owner, snapshot.selector_handle)
        self.assertEqual([(w["loaded"], w["reserve"]) for w in observed["weapons"]],
                         [(72, 643), (3, 13), (1, 0)])
        self.assertEqual(observed["weapons"][2]["magazine_capacity"], 2)
        self.assertEqual(observed["weapons"][2]["total_capacity_stat"], 4)

    def test_reused_weapon_entity_and_foreign_component_are_rejected(self):
        for mutation, message in (("entity", "entity generation"),
                                  ("component", "component ownership")):
            with self.subTest(mutation=mutation):
                snapshot = Snapshot()
                weapon = snapshot.fixture["weapons"][2]
                if mutation == "entity":
                    address = int(weapon["entity_address"], 16) + 12
                else:
                    address = int(weapon["state_component"], 16) + 0x1C
                snapshot.store(address, [weapon["entity_owner"] ^ 0x2000])
                with self.assertRaisesRegex(RuntimeError, message):
                    ammo.read_weapons(snapshot, snapshot.owner, snapshot.selector_handle)

    def test_unexamined_magazine_parent_is_not_read_as_ammunition(self):
        snapshot = Snapshot()
        magazine = int(snapshot.fixture["weapons"][2]["magazine"], 16)
        snapshot.store(magazine + 12, [0])
        with self.assertRaisesRegex(RuntimeError, "magazine parent"):
            ammo.read_weapons(snapshot, snapshot.owner, snapshot.selector_handle)


if __name__ == "__main__":
    unittest.main()
