"""Replay actual mutable state words while preserving index/style identity fences."""
import unittest
import test_runtime_reference050 as BASE

UI = BASE.UI
BASE.BASE.BASE.BASE.READ = UI.module("taniks052", UI.HERE / "read_taniks_ui052.py")
READER = BASE.BASE.BASE.BASE.READ


def fixture():
    memory, binding = BASE.adapt(*BASE.BASE.BASE.BASE.CONTROLLER.controller_fixture())
    memory.put(0x63000010, 14774419)  # Actual051 word00e17093.
    return memory, binding


def mutate_during_final_source_reread(memory, address, value, size):
    original = memory.read
    def changed(operation, current):
        result = original(operation, current)
        if current == 0x0137EE68 and memory.calls[current] == 2:
            memory.put(address, value, size)
        return result
    memory.read = changed


class LayoutStateControls(BASE.RuntimeReferenceControls):
    def test_actual_state_halfword_changes_are_observed_without_identity_claim(self):
        memory, binding = fixture()
        mutate_during_final_source_reread(memory, 0x63000012, 0x5093, 2)
        result = READER.sample(memory, binding, UI.LINKED, UI.HUD,
                               UI.SOURCE040, UI.SOURCE041, {})
        current = result["unit_UI_instance"]
        self.assertTrue(result["qualified"])
        self.assertEqual(current["layout_prefix"][4], 14774419)
        self.assertEqual(current["layout_index"], 225)
        self.assertEqual([current["layout_state_before"], current["layout_state_after"]],
                         [0x7093, 0x5093])

    def test_index_halfword_change_still_refuses(self):
        memory, binding = fixture()
        mutate_during_final_source_reread(memory, 0x63000010, 226, 2)
        with self.assertRaisesRegex(ValueError, "changed during sample"):
            READER.sample(memory, binding, UI.LINKED, UI.HUD,
                          UI.SOURCE040, UI.SOURCE041, {})

    def test_style_change_still_refuses(self):
        memory, binding = fixture()
        mutate_during_final_source_reread(memory, 0x63000014, 0xABCD1234, 4)
        with self.assertRaisesRegex(ValueError, "changed during sample"):
            READER.sample(memory, binding, UI.LINKED, UI.HUD,
                          UI.SOURCE040, UI.SOURCE041, {})


if __name__ == "__main__":
    unittest.main()
