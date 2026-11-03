"""Materialized request references carry runtime class, not definition schema."""
import unittest
import test_typed_interfaces045 as BASE

UI = BASE.UI
BASE.BASE.BASE.READ = UI.module("taniks050", UI.HERE / "read_taniks_ui050.py")
original_adapt = BASE.adapt


def adapt(memory, binding):
    original_adapt(memory, binding)
    memory.put(0x60102100 + 0x68 + 20, 0x8080209B)
    return memory, binding


BASE.adapt = adapt
BASE.BASE.BASE.adapt = adapt


class RuntimeReferenceControls(BASE.TypedInterfaceControls):
    def test_definition_schema_cannot_replace_runtime_class(self):
        memory, binding = adapt(*BASE.BASE.BASE.CONTROLLER.controller_fixture())
        memory.put(0x60102100 + 0x68 + 20, 0x80802089)
        with self.assertRaisesRegex(ValueError, "request reference"):
            BASE.BASE.BASE.READ.sample(memory, binding, UI.LINKED, UI.HUD,
                                       UI.SOURCE040, UI.SOURCE041, {})

    def test_changed_word_still_refuses_and_retains_diagnostic(self):
        memory, binding = adapt(*BASE.BASE.BASE.CONTROLLER.controller_fixture())
        original = memory.read
        address = 0x01179D38
        def changed(operation, current):
            value = original(operation, current)
            if current == address and memory.calls[current] == 2:
                return value ^ 1
            return value
        memory.read = changed
        diagnostic = {}
        with self.assertRaisesRegex(ValueError, "changed during sample"):
            BASE.BASE.BASE.READ.sample(memory, binding, UI.LINKED, UI.HUD,
                                       UI.SOURCE040, UI.SOURCE041, diagnostic)
        self.assertEqual(diagnostic["recheck_failure"],
                         dict(operation="read32", address=address,
                              original=0x9FB9B3CC, current=0x9FB9B3CD))


if __name__ == "__main__":
    unittest.main()
