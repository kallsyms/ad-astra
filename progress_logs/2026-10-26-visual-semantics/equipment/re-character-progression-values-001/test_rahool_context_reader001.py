"""Finite source-layout fixtures and refusal boundaries; no emulator required."""
import importlib.util
from pathlib import Path
import unittest

spec = importlib.util.spec_from_file_location("reader", Path(__file__).with_name("rahool_context_reader001.py"))
reader = importlib.util.module_from_spec(spec)
spec.loader.exec_module(reader)


class Fixture:
    def __init__(self, model=True, receiver=False):
        self.data = {}
        self.root, self.collection, self.array = 0x20000000, 0x20001000, 0x20002000
        self.handler, self.model, self.receiver = 0x20003000, 0x20004000, 0x20010000
        self.put(reader.HEAD, self.root + reader.SCREEN_NODE, self.root + reader.SCREEN_NODE)
        self.put(self.root + reader.SCREEN_NODE, reader.HEAD, reader.HEAD)
        self.object(self.root, reader.ROOT_DESCRIPTOR, 0)
        self.put(self.root + 0x34, self.collection)
        self.put(self.collection + 8, 0)
        self.put(self.collection + 0x4C, self.array)
        self.object(self.handler, reader.HANDLER_DESCRIPTOR, reader.HANDLER_NAME)
        entries = [self.handler]
        if model or receiver:
            self.object(self.model, reader.MODEL_DESCRIPTOR, 1)
            self.put(self.model + 0x84, 0x01000000)
            self.put(self.model + 0xB0, 1, 48, 0x447A0000, 0x453B8000)
        if model:
            entries.append(self.model)
        if receiver:
            self.object(self.receiver, reader.RECEIVER_DESCRIPTOR, 2)
            self.put(self.receiver + 0x50, self.model)
            entries.append(self.receiver)
        self.put(self.collection + 0x54, len(entries))
        self.put(self.array, *entries)

    def put(self, address, *values):
        self.data.update({address + index * 4: value for index, value in enumerate(values)})

    def object(self, address, descriptor, name):
        self.put(address, reader.VTABLES[descriptor])
        self.put(address + 8, descriptor)
        self.put(address + 0x14, name)
        uid = int(reader.DESCRIPTORS[descriptor], 16)
        self.put(descriptor + 8, uid >> 32, uid & 0xFFFFFFFF)

    def read_many(self, requests):
        if any(kind != "read32" for kind, _ in requests):
            raise AssertionError("read-only interface violated")
        return [self.data[address] for _, address in requests]

    def inspect(self):
        result = {}
        reader.inspect(reader.BoundedMemory(self.read_many, []), result)
        return result


class ContextTests(unittest.TestCase):
    def test_exact_model_values(self):
        result = Fixture().inspect()
        self.assertTrue(result["context_qualified"])
        self.assertFalse(result["numeric_widget_binding_qualified"])
        self.assertEqual(result["model_candidates"][0]["rank"], 1)

    def test_missing_model_is_scoped_context_only(self):
        result = Fixture(model=False).inspect()
        self.assertTrue(result["context_qualified"])
        self.assertEqual(result["model_candidates"], [])

    def test_exact_typechecked_receiver(self):
        result = Fixture(model=False, receiver=True).inspect()
        self.assertEqual(result["model_candidates"][0]["model"]["descriptor"], reader.MODEL_DESCRIPTOR)

    def test_nonfinite_numeric_value_is_preserved_as_raw(self):
        fixture = Fixture()
        fixture.put(fixture.model + 0xB8, 0x7FC00000)
        result = fixture.inspect()
        self.assertIsNone(result["model_candidates"][0]["numeric_floats"][0])

    def test_wrong_predecessor(self):
        fixture = Fixture()
        fixture.put(fixture.root + reader.SCREEN_NODE + 4, fixture.root)
        with self.assertRaisesRegex(RuntimeError, "predecessor"):
            fixture.inspect()

    def test_collection_extent(self):
        fixture = Fixture()
        fixture.put(fixture.collection + 0x54, 257)
        with self.assertRaisesRegex(RuntimeError, "extent"):
            fixture.inspect()

    def test_ambiguous_handler(self):
        fixture = Fixture(model=False)
        other = fixture.handler + 0x100
        fixture.object(other, reader.HANDLER_DESCRIPTOR, reader.HANDLER_NAME)
        fixture.put(fixture.array, fixture.handler, other)
        fixture.put(fixture.collection + 0x54, 2)
        with self.assertRaisesRegex(RuntimeError, "exactly one"):
            fixture.inspect()

    def test_wrong_receiver_model(self):
        fixture = Fixture(model=False, receiver=True)
        fixture.put(fixture.receiver + 0x50, fixture.handler)
        with self.assertRaisesRegex(RuntimeError, "typecheck"):
            fixture.inspect()

    def test_final_structural_recheck(self):
        fixture = Fixture()
        original = fixture.read_many
        count = 0

        def changing(requests):
            nonlocal count
            result = original(requests)
            if ("read32", reader.HEAD) in requests:
                count += 1
                if count > 1:
                    result[requests.index(("read32", reader.HEAD))] = reader.HEAD
            return result

        with self.assertRaisesRegex(RuntimeError, "final recheck"):
            reader.inspect(reader.BoundedMemory(changing, []), {})


if __name__ == "__main__":
    unittest.main()
