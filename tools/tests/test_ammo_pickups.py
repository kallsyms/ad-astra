import sys
from pathlib import Path
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import rpcs3_ammo_pickups as ammo


class Snapshot:
    """Small guest-memory fixture with separate indirection and owner tables."""
    def __init__(self):
        self.memory = {}
        self.store(ammo.AMMO_INTERFACE_REGISTRY, [0x8080225B])
        self.store(ammo.AMMO_GLOBAL_POINTER, [0x60157F20])
        self.store(0x60157F20, [0, 0, 1, 0x2003])
        self.store(ammo.AMMO_POOL, [0x6036A890, 0, 0x6033A480, 0x18, 8192,
                                    0x11B5, 4, 0x18, 0xFFFFFFFF, 0xFFFFFFFF])
        # Slot3 resolves backward to a separately allocated component body.
        self.store(0x6033A4D0, [0x33A4C8])
        self.store(0x60000000, [0x80ABCDEF, 0x100, 0, 0, 0, 0x2003, 0, 0x4002])
        self.store(0x600001C8, [2, 0x3E800000, 0, 0xFFFFFFFF])
        self.store(ammo.ENTITY_TABLE, [0x61000000, 0xC0])
        self.store(0x61000180, [0, 0x18020, 0, 0x4002])
        self.store(0x61000210, [0x3F800000, 0x40000000, 0x40400000])

    def store(self, address, values):
        self.memory.update({address + i * 4: value for i, value in enumerate(values)})

    def read_many(self, requests):
        assert all(kind == "read32" for kind, _ in requests)
        return [self.memory[address] for _, address in requests]

    def query_string(self, name):
        assert name == "uuid"
        return ammo.UUID

    def status(self):
        return {"status": "running"}


class AmmoPickupsTest(unittest.TestCase):
    def test_indirect_pickup_keeps_slot_amount_and_owned_position(self):
        result = ammo.read_pickups(Snapshot())
        self.assertTrue(result["stable"])
        pickup, = result["pickups"]
        self.assertEqual(pickup["ammo_type"], "heavy")
        self.assertEqual(pickup["remaining_fraction"], 0.25)
        self.assertEqual(pickup["position"], [1, 2, 3])
        self.assertEqual(pickup["component_address"], 0x60000000)

    def test_no_drops_is_distinct_from_a_stale_owner(self):
        empty = Snapshot()
        empty.store(0x60157F20, [0, 0, 0, 0xFFFFFFFF])
        self.assertEqual(ammo.read_pickups(empty)["pickups"], [])
        stale = Snapshot()
        stale.store(0x6100018C, [0x6002])  # Reused same entity index, new generation.
        with self.assertRaisesRegex(RuntimeError, "entity generation"):
            ammo.read_pickups(stale)

    def test_component_reuse_and_list_cycles_are_not_reported_as_drops(self):
        stale = Snapshot()
        stale.store(0x60000014, [0x4003])
        with self.assertRaisesRegex(RuntimeError, "component generation"):
            ammo.read_pickups(stale)
        cycle = Snapshot()
        cycle.store(0x600001D4, [0x2003])
        with self.assertRaisesRegex(RuntimeError, "list cycle"):
            ammo.read_pickups(cycle)


if __name__ == "__main__":
    unittest.main()
