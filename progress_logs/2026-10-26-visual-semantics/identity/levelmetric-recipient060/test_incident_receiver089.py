"""New receiver-chain controls over the retained selected-player fixture."""

import copy
from types import SimpleNamespace
import unittest

import read_binding001 as binding
import read_incident_receiver089 as observer
from test_guard001 import NativeFixture


class Image(NativeFixture):
    def __init__(self):
        super().__init__()
        self.container = 0x50004000
        self.receiver = 0x50008000
        self.words.update(observer.CODE)
        self.words.update({
            observer.WRAPPER: observer.WRAPPER_VTABLE,
            observer.WRAPPER + 4: self.container,
            self.container + 4: observer.LISTENER_VTABLE,
            self.container + 0xC: self.receiver,
            self.receiver: observer.RECEIVER_VTABLE,
            self.receiver + 0x44E4: 1,
        })

    def query_string(self, name):
        return {"id": "NPUB31202", "game-version": "01.24",
                "uuid": binding.UUID}[name]

    def status(self):
        return {"status": "running"}


def run(image):
    args = SimpleNamespace(pid=123, start_ticks=456,
                           character=image.character, guardian=image.guardian)
    base = SimpleNamespace(UUID=binding.UUID, process_guard=lambda pid, ticks: None)
    result = {}
    observer.snapshot(image, args, base, binding, result)
    return result


class ReceiverTests(unittest.TestCase):
    def test_distinct_container_and_receiver(self):
        image = Image()
        result = run(image)
        self.assertTrue(result["qualified"])
        self.assertEqual(result["container"], image.container)
        self.assertEqual(result["receiver"], image.receiver)
        self.assertNotEqual(result["container"], result["receiver"])
        self.assertLess(result["receiver_bytes_read"], 256)
        self.assertLess(result["selected_binding_bytes_read"], 4096)

    def test_wrong_intermediate_or_receiver_type_refuses(self):
        original = Image()
        for address in (original.container + 4, original.receiver):
            image = copy.deepcopy(original)
            image.words[address] ^= 4
            with self.subTest(address=hex(address)), self.assertRaises(ValueError):
                run(image)

    def test_uninitialized_receiver_refuses(self):
        image = Image()
        image.words[image.receiver + 0x44E4] = 0
        with self.assertRaisesRegex(ValueError, "not initialized"):
            run(image)

    def test_changed_wrapper_pointer_refuses(self):
        image = Image()
        original = image.read_many
        count = 0

        def changed(requests):
            nonlocal count
            if any(address == observer.WRAPPER + 4 for _, address in requests):
                count += 1
                if count == 2:
                    image.words[observer.WRAPPER + 4] += 4
            return original(requests)

        image.read_many = changed
        with self.assertRaisesRegex(ValueError, "changed during"):
            run(image)

    def test_selected_owner_change_refuses(self):
        image = Image()
        original = image.read_many

        def changed(requests):
            if any(address == observer.WRAPPER for _, address in requests):
                player = binding.snapshot(image, image.character, image.guardian)
                image.words[player["metadata_row"] + 0x54] ^= 1
            return original(requests)

        image.read_many = changed
        with self.assertRaisesRegex(ValueError, "guardian differs"):
            run(image)


if __name__ == "__main__":
    unittest.main()
