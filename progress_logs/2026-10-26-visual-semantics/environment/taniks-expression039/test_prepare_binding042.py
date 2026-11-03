"""First binding uses exact selected F2 discovery, never an owner guess."""

import unittest

import prepare_binding042 as PREPARE
from test_controller042 import controller_fixture, READ, LINKED


class BindingControls(unittest.TestCase):
    def test_current_selected_F2_derives_full_target_and_held_hardware(self):
        memory, binding = controller_fixture()
        result = PREPARE.prepare(memory, binding["player"]["character_key_hex"], (975, 123),
                                 binding["player_owner"], 7, LINKED, READ)
        self.assertEqual(result["binding"]["target_owner"], binding["target_owner"])
        self.assertEqual(result["binding"]["player"], binding["player"])
        self.assertEqual(result["controller"]["generation"], 7)

    def test_missing_or_duplicate_selected_character_refuses(self):
        memory, binding = controller_fixture()
        with self.assertRaisesRegex(RuntimeError, "one logical"):
            PREPARE.prepare(memory, "0000000000000000", (975, 123), binding["player_owner"], 7, LINKED, READ)
        memory.put(0x60400000 + 0x1B0 + 0x18, int(binding["player"]["character_key_hex"], 16), 8)
        with self.assertRaisesRegex(RuntimeError, "one logical"):
            PREPARE.prepare(memory, binding["player"]["character_key_hex"], (975, 123), binding["player_owner"], 7, LINKED, READ)

    def test_foreign_body_or_published_generation_refuses(self):
        for owner, generation in [(0x77700003, 7), (0x77700002, 8)]:
            memory, binding = controller_fixture()
            with self.assertRaises(RuntimeError):
                PREPARE.prepare(memory, binding["player"]["character_key_hex"], (975, 123), owner, generation, LINKED, READ)


if __name__ == "__main__":
    unittest.main()
