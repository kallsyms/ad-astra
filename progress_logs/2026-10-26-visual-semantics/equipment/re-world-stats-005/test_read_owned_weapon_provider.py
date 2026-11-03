"""Guard checks for the narrowly bound, read-only provider observation."""

import unittest

from read_owned_weapon_provider import PRIMARY, read_fields, verify_guards


class Memory:
    def __init__(self):
        self.values = {}

    def put(self, address, values):
        self.values.update({address + i * 4: value for i, value in enumerate(values)})

    def read_many(self, requests):
        return [self.values[address] for operation, address in requests
                if operation == "read32"]


class BoundProviderTests(unittest.TestCase):
    def setUp(self):
        self.client = Memory()
        self.provider, self.item, self.state = 0x60001000, 0x60002000, 0x60003000
        self.owner, self.provider_handle, self.item_handle, self.state_handle = 11, 21, 22, 23
        for address, definition, schema, handle in (
            (self.provider, 0x80AABD1D, 0x80802202, self.provider_handle),
            (self.item, 0x80AA2C93, 0x808023CD, self.item_handle),
            (self.state, 0x80A6A09D, 0x80AAB32B, self.state_handle),
        ):
            self.client.put(address, [definition, 0, schema, 0, 0, handle, 0, self.owner])
        self.reference = [0x80802207, 100, self.state_handle, 0, 0x80AAB32A]
        self.client.put(self.item + 0x38, [PRIMARY >> 32, PRIMARY & 0xFFFFFFFF])
        self.client.put(self.item + 0x338, [0x38D1B717])
        self.client.put(self.state + 0x3BC, [0])
        self.client.put(self.state + 0x844, self.reference)
        self.client.put(self.provider + 0x80, [20])
        self.client.put(self.provider + 0x94, [1, *self.reference, *([0] * 32)])
        self.client.put(self.provider + 0x4C, [0] * 7 + [0x38D1B717] + [0] * 4)
        self.client.put(self.provider + 0x7C, [0x01000000])

    def read(self):
        return read_fields(self.client, self.provider, self.item, self.state, self.owner,
                           self.provider_handle, self.item_handle, self.state_handle)

    def test_exact_bound_reference_and_readbacks(self):
        result, guards = self.read()
        self.assertEqual(result["provider_base_method_references"], [self.reference])
        self.assertTrue(result["item_and_provider_rating_equal"])
        verify_guards(self.client, guards)
        self.client.values[self.provider + 0x14] += 1
        with self.assertRaisesRegex(RuntimeError, "generation changed"):
            verify_guards(self.client, guards)

    def test_runtime_class_cannot_replace_definition_schema(self):
        self.client.values[self.provider + 8] = 0x8080279B
        with self.assertRaisesRegex(RuntimeError, "definition/owner/generation"):
            self.read()

    def test_same_asset_with_another_item_key_refuses(self):
        self.client.values[self.item + 0x3C] += 1
        with self.assertRaisesRegex(RuntimeError, "key differs"):
            self.read()

    def test_another_method_target_refuses(self):
        self.client.values[self.provider + 0x94 + 12] += 1
        with self.assertRaisesRegex(RuntimeError, "uniquely bind"):
            self.read()

    def test_out_of_bound_method_count_refuses(self):
        self.client.values[self.provider + 0x94] = 3
        with self.assertRaisesRegex(RuntimeError, "method count"):
            self.read()


if __name__ == "__main__":
    unittest.main()
