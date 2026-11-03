"""Source010 attachment extents and refusal boundaries; no guest access."""
import importlib.util
from pathlib import Path
import unittest


def load(name, filename):
    spec = importlib.util.spec_from_file_location(name, Path(__file__).with_name(filename))
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


reader = load("reader002", "rahool_context_reader002.py")
baseline = load("baseline_tests", "test_rahool_context_reader001.py")
baseline.reader = reader
ContextTests = baseline.ContextTests


class AttachmentFixture(baseline.Fixture):
    """Fixed independently derived native object extents and metadata."""

    def __init__(self):
        super().__init__(model=False)
        self.attachment, self.payload, self.wrapper = 0x20011000, 0x20012000, 0x20013000
        for pointer, size in [(self.handler, 92), (self.attachment, 104),
                              (self.payload, 552), (self.wrapper, 108)]:
            self.put(pointer, *([0] * (size // 4)))
        self.object(self.handler, reader.HANDLER_DESCRIPTOR, reader.HANDLER_NAME)
        self.object(self.attachment, reader.ATTACHMENT_DESCRIPTOR, reader.ATTACHMENT_NAME)
        self.object(self.wrapper, reader.VALUE_WRAPPER_DESCRIPTOR, 0)
        self.put(self.array, self.handler, self.attachment)
        self.put(self.collection + 0x54, 2)
        self.put(self.attachment + 0x54, self.handler)
        self.put(self.attachment + 0x5C, self.wrapper, 0x013FA708, self.attachment)
        self.put(self.handler + 0x54, self.payload)
        self.put(self.payload, 0x013FA600)
        # An unknown embedded value deliberately resembles an address. The
        # reader must preserve it without attempting to dereference it.
        self.put(self.payload + 0xC8, 0x70030000, 2, 3, 4, 0x7F000000)

    def inspect(self, read_many=None):
        result = {}
        memory = reader.BoundedMemory(read_many or self.read_many, [])
        reader.inspect(memory, result, attachment=True)
        return result


class AttachmentTests(unittest.TestCase):
    def test_full_extents_and_unknown_value_stay_diagnostic(self):
        result = AttachmentFixture().inspect()
        observation = result["vendor_attachment"]
        self.assertTrue(observation["attachment_structure_qualified"])
        self.assertEqual([item["size"] for item in observation["objects"]],
                         [104, 92, 552, 108])
        self.assertEqual(observation["payload_c8_value17_hex"],
                         "700300000000000200000003000000047f")
        self.assertFalse(observation["embedded_values_followed"])
        self.assertFalse(result["numeric_widget_binding_qualified"])

    def test_foreign_handler_refuses(self):
        fixture = AttachmentFixture()
        fixture.put(fixture.attachment + 0x54, fixture.root)
        with self.assertRaisesRegex(RuntimeError, "different vendor handler"):
            fixture.inspect()

    def test_wrong_payload_type_refuses(self):
        fixture = AttachmentFixture()
        fixture.put(fixture.payload, 0x013FA610)
        with self.assertRaisesRegex(RuntimeError, "payload.*vtable"):
            fixture.inspect()

    def test_wrong_private_wrapper_type_refuses(self):
        fixture = AttachmentFixture()
        fixture.object(fixture.wrapper, reader.HANDLER_DESCRIPTOR, 0)
        with self.assertRaisesRegex(RuntimeError, "wrapper.*class"):
            fixture.inspect()

    def test_empty_storage_is_scoped_without_following_null(self):
        fixture = AttachmentFixture()
        fixture.put(fixture.handler + 0x54, 0)
        fixture.put(fixture.attachment + 0x5C, 0)
        result = fixture.inspect()
        self.assertEqual(len(result["vendor_attachment"]["objects"]), 2)
        self.assertFalse(result["numeric_widget_binding_qualified"])

    def test_attachment_pointer_drift_refuses_final_recheck(self):
        fixture = AttachmentFixture()
        original = fixture.read_many
        location = fixture.attachment + 0x5C

        def changing(requests):
            values = original(requests)
            if len(requests) > 32 and ("read32", location) in requests:
                values[requests.index(("read32", location))] = 0
            return values

        with self.assertRaisesRegex(RuntimeError, "final recheck"):
            fixture.inspect(changing)


if __name__ == "__main__":
    unittest.main()
