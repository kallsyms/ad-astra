#!/usr/bin/env python3
"""Source-modeled CPU fixtures only; never native/gameplay evidence."""

import copy
import json
from pathlib import Path
import struct
import sys
import tempfile
import types
import unittest
from unittest import mock

import read_monitor185 as monitor


FILE_IMAGE = monitor.Image
OWN_CHARACTER = 0x2000000000000101
OTHER_CHARACTER = 0x2000000000000202
OWN = 0x00400003
OTHER = 0x00800007
SOURCE = 0x00C0000B


class Memory:
    def __init__(self):
        self.bytes = {}
        self.counts = {}
        self.mutate = None

    def put(self, address, value, width=4):
        self.bytes.update({address + index: byte for index, byte in enumerate(
            value.to_bytes(width, "big"))})

    def zero(self, address, size):
        self.bytes.update({address + index: 0 for index in range(size)})

    def words(self, address, values):
        for index, value in enumerate(values):
            self.put(address + index * 4, value)

    def read_many(self, requests):
        values = []
        for operation, address in requests:
            width = int(operation[4:]) // 8
            key = (operation, address)
            self.counts[key] = self.counts.get(key, 0) + 1
            if self.mutate:
                self.mutate(self, key, self.counts[key])
            values.append(int.from_bytes(bytes(self.bytes[address + index]
                                               for index in range(width)), "big"))
        return values

    def read(self, operation, address):
        return self.read_many([(operation, address)])[0]

    def query_string(self, kind):
        return {"uuid": monitor.UUID, "id": "NPUB31202", "game-version": "01.24"}[kind]

    def status(self):
        return dict(status="running")


class FakeImage:
    def __init__(self):
        self.contents = {0x00120000: 0x38630080,
                         0x00120004: 0x4E800020,
                         0x00120008: 0x60000000,
                         0x0011001C: 0x00110100,
                         0x00110100: 0x00120000,
                         0x00110104: 0x018F0000,
                         0x00100000: 0x4E800020}
        proof = json.loads(Path(__file__).with_name("native-source185.json").read_text())
        for span in proof["critical_windows"]:
            raw = bytes.fromhex(span["raw_hex"])
            address = int(span["start"], 16)
            values = struct.unpack(">" + "I" * (len(raw) // 4), raw)
            self.contents.update({address + index * 4: value
                                  for index, value in enumerate(values)})

    def words(self, address, count):
        return [self.contents[address + index * 4] for index in range(count)]

    def verify_critical(self, read):
        monitor.identity_require(read.word(0x00100000) == 0x4E800020,
                                 "fixture critical-image word differs")
        FILE_IMAGE.verify_critical(self, read)


class Fixture:
    """Explicit BE records from source layouts, with non-local bits5 and12.

    Two native rows occupy indices1 and4, not local indices0/1. Source row+4c
    intentionally reverses the bit assignments relative to Filter row+44.
    This is a stronger positive than a fixture that accidentally aliases them.
    """

    def __init__(self, inside=(OWN,)):
        self.memory = Memory()
        self.image = FakeImage()
        self.next_address = 0x64000000
        self.next_pool = 0x62000000
        self.banks = {}
        self.objects = {}
        self.memory.words(0x01896D50, [0x00200000])
        self.memory.words(0x00200000, [0x00300000])
        for address, value in self.image.contents.items():
            self.memory.put(address, value)
        self.engine = 0x61000000
        self.memory.words(0x01A1D9E8, [self.engine, 0xC0, 32])
        for handle in (OWN, OTHER, SOURCE):
            row = self.engine_row(handle)
            self.memory.zero(row, 0xC0)
            self.memory.put(row + 0x0C, handle)
            self.memory.put(row + 8, 8, 1)
            self.memory.words(row + 0x2C, [monitor.INVALID] * 3)
        self.player_pool = 0x61100000
        mapping, descriptor, bitmap_descriptor, bitmap = [self.allocate(0x100)
                                                         for _ in range(4)]
        self.memory.put(0x01A1D714, mapping)
        self.memory.words(mapping + 8, [monitor.INVALID] * 20)
        self.memory.put(mapping + 8 + 4, OWN)
        self.memory.put(mapping + 8 + 4 * 4, OTHER)
        self.memory.words(0x01A1D720, [descriptor, 0, self.player_pool, 0x1B0, 20])
        self.memory.words(descriptor, [self.player_pool, 0, bitmap_descriptor, 0, 0x1B0])
        self.memory.put(bitmap_descriptor + 8, bitmap)
        self.bitmap = bitmap
        self.memory.put(bitmap, (1 << 1) | (1 << 4))
        self.player_rows = {}
        for index, character, guardian, bit44, bit4c in [
                (1, OWN_CHARACTER, OWN, 5, 12),
                (4, OTHER_CHARACTER, OTHER, 12, 5)]:
            row = self.player_pool + index * 0x1B0
            self.memory.zero(row, 0x1B0)
            self.memory.put(row + 0x18, character, 8)
            self.memory.put(row + 0x30, 0x123456789ABCDEF0, 8)
            self.memory.put(row + 0x44, bit44)
            self.memory.put(row + 0x4C, bit4c)
            self.memory.put(row + 0x54, guardian)
            self.player_rows[guardian] = row
        #Native registry metadata, one exact Moon key span and three live refs.
        self.registry = self.allocate(0x7000)
        self.memory.put(0x01A1DEC0, 1, 2)
        self.memory.words(0x01917100, [0x100, 0, 0x100])
        self.memory.put(0x01917330, self.registry)
        self.context_handle = 0x00002010
        context = self.add_resource(self.context_handle, 0xC00)
        self.memory.put(context + 0xB70, 0)
        self.q_address = context + 0xB70
        self.memory.put(self.registry + 4, 1)
        self.memory.words(self.registry + 8,
                          [300, 0, monitor.REGISTRY, self.context_handle, 0])
        self.metadata = self.allocate(0x1000)
        self.memory.words(0x01A1D588, [self.metadata, 0x20])
        self.bindings = {}
        configurations = [
            (221, 28, 0x80D5E35C, 0x160, 0x808005B9, 0x808005C3, 0x808006EB),
            (222, 33, 0x80D5E328, 0x2E4, 0x8080069E, monitor.INVALID, 0x80800750),
            (41, 4, 0x80D5E3BC, 0x334, 0x808007DD, 0x80800387, 0x808007D9)]
        for ordinal, (index, family, tag, offset, schema, sense, auth) in enumerate(configurations):
            handle, sensor_handle = 0x00004020 + ordinal, 0x00006030 + ordinal
            body = self.add_resource(handle, 0x500)
            sensor = self.add_resource(sensor_handle, 0x80)
            self.memory.words(body, [tag, offset, schema])
            self.memory.put(body + 0x10, ordinal)
            self.memory.put(self.metadata + ordinal * 0x20 + 0x14, handle)
            self.memory.put(body + 0x104, sensor_handle)
            self.memory.words(sensor, [monitor.REGISTRY, (family << 24) | index, sense, auth])
            self.memory.put(sensor + 0x3C, 1 if family != 33 else monitor.INVALID)
            self.memory.words(self.registry + 0x510 + 28 * index, [handle, 0, 0])
            self.bindings[index] = dict(body=body, sensor=sensor, handle=handle)
        definition = self.add_resource(0x80D5E35C, 0x300)
        self.memory.words(definition + 0x1A4, [monitor.REGISTRY, 0x04000029])
        monitor_body = self.bindings[221]["body"]
        self.memory.words(monitor_body + 0x108, [monitor.REGISTRY, 0x210000DE, 17])
        self.memory.words(monitor_body + 0x114, [0x01000000, 1, 17, 0])
        filter_body = self.bindings[222]["body"]
        self.memory.put(filter_body + 0x110, 1)
        self.memory.put(filter_body + 0x120, 0x808008F2)
        self.memory.put(0x018DEFC8, 0x01AAD580)
        self.memory.put(0x01AAD580, 0x808008F2)
        self.memory.put(0x01852698, 0x002868D8)
        predicate_registry = self.allocate(0x100)
        self.memory.put(0x01AA4858, predicate_registry)
        self.memory.words(predicate_registry, [1, 0x808008F2, 0x01852698])
        source_body = self.bindings[41]["body"]
        self.memory.put(source_body + 0x2E4, SOURCE)
        self.memory.put(source_body + 0x1F0, 2)
        self.memory.put(source_body + 0x1F4, 1, 1)
        #The exact service getter uses source-modeled addi r3,r3,0x80;blr.
        service = self.allocate(0x400)
        self.memory.put(0x01897C80, service)
        self.memory.put(service, 0x00110000)
        self.mode_table = service + 0x80
        self.memory.put(self.mode_table, 0)
        self.memory.put(0x01A1DF00, 0xAABBCCDD)
        world = self.allocate(0x100)
        self.memory.put(0x018F0B70, world)
        self.memory.put(world, 8)
        #Source interface hash query: one matching entry with no activation bit.
        self.memory.put(0x018DEF50, 0x01AACF20)
        interface_handle = 0x80800101
        interface = self.add_resource(interface_handle, 0x100)
        self.memory.put(interface + 4, 0x80801234)
        self.memory.put(0x01AACF20, interface_handle)
        asset = self.add_resource(0x80800102, 0x400)
        table = asset + 0x1C
        self.memory.words(table, [0, 8, 0x20, 0, 0x100])
        for index in range(8):
            self.memory.words(table + 0x38 + index * 8, [0, 0])
        #Independent recorded PPC arithmetic:88813574→88a31539→da2db1b9
        #→da2b60d4, so bucket4. Do not call the reader's hash implementation.
        key, slot = 0x80801234, 4
        self.query_table = table
        self.memory.put(table + 0x38 + slot * 8, key)
        self.memory.put(table + 0x38 + slot * 8 + 4, 0, 2)
        self.memory.put(table + 0x38 + slot * 8 + 6, 1, 2)
        physical = self.add_resource(0x00008040, 0x100)
        self.physical = physical
        self.node_data = self.allocate(0x1000)
        self.memory.words(0x01A21CB8, [self.node_data, 0x20])
        self.memory.put(0x01A21CD4, monitor.INVALID)
        self.make_node(0x0000A001, SOURCE, 0x80800102, 0x00008040)
        self.memory.put(self.engine_row(SOURCE) + 0x3C, 0x0000A001)
        self.make_node(0x0000A002, OWN, 0, 0)
        self.make_node(0x0000A003, OTHER, 0, 0)
        self.contact_pool = self.allocate(0x100)
        self.memory.words(0x01A204A8, [self.contact_pool, 4])
        self.memory.words(self.contact_pool, [0x0000A002, 0x0000A003])
        self.raw_contacts = {}
        for index, owner in enumerate((OWN, OTHER)):
            contact = self.allocate(0x20)
            self.memory.put(contact + 0x0C, index << 16)
            self.raw_contacts[owner] = contact
        self.contacts = self.allocate(0x100)
        self.contact_data = self.allocate(0x100)
        self.memory.put(physical + 0x28, self.contacts)
        self.set_inside(inside)

    def allocate(self, size):
        address = self.next_address
        self.next_address += (size + 0xFF) & ~0xFF
        self.memory.zero(address, size)
        return address

    def add_resource(self, handle, size):
        shifted = monitor.signed(handle) >> 13
        bank = shifted & (((shifted & monitor.INVALID) >> 18) | 0x3FF)
        if bank not in self.banks:
            pool = self.next_pool
            self.next_pool += 0x20000
            self.banks[bank] = pool
            descriptor = 0x00300000 + bank * 64
            self.memory.put(descriptor + 0x10, pool)
            self.memory.words(descriptor + 0x30, [16, monitor.INVALID])
        address = self.allocate(size)
        slot = self.banks[bank] + (handle & 0x1FFF) * 16
        self.memory.put(slot + 8, (slot - address) & monitor.INVALID)
        self.objects[handle] = address
        return address

    def engine_row(self, handle):
        return self.engine + (handle & 0x1FFF) * 0xC0

    def make_node(self, handle, owner, asset, physical):
        body = self.add_resource(handle, 0x100)
        self.memory.words(body, [0, asset, 0])
        self.memory.put(body + 0x14, physical)
        self.memory.put(body + 0x1C, owner)
        slot = self.node_data + (handle & 0x1FFF) * 0x20
        self.memory.put(slot + 8, (slot - body) & monitor.INVALID)
        self.memory.put(slot + 0x14, monitor.INVALID)

    def set_inside(self, owners):
        self.memory.words(self.contacts + 0x14, [self.contact_data, len(owners)])
        self.memory.words(self.contact_data, [self.raw_contacts[owner] for owner in owners])

    def context(self):
        return dict(pid=101, start_ticks=202, guardian=OWN, current=8, uuid=monitor.UUID)

    def run(self, sticky=None):
        diagnostic = {}
        try:
            result = monitor.qualify(self.memory, self.image, self.context,
                (OWN_CHARACTER, OTHER_CHARACTER), diagnostic, sticky)
        finally:
            self.last = diagnostic
        return result


class MonitorTests(unittest.TestCase):
    def test_partial_full_and_restoration_with_distinct_bit_fields(self):
        expected = [((), False, False, 0), ((OWN,), True, False, 1),
                    ((OWN, OTHER), True, True, 2), ((OWN,), True, False, 1),
                    ((), False, False, 0)]
        fixture, sticky = Fixture(()), {}
        for inside, any_match, all_match, count in expected:
            with self.subTest(inside=inside):
                fixture.set_inside(inside)
                result = fixture.run(sticky)
                self.assertEqual(result["predicted"], dict(AnyMatched=any_match,
                    AllMatched=all_match, MatchedCount=count))
                self.assertEqual(result["M"], (1 << 5) | (1 << 12))
                self.assertFalse(result["cached_sense_is_fresh_wire_proof"])
                if inside == (OWN,):
                    self.assertEqual(result["S"], 1 << 12)  #Source+4c, not Filter+44.

    def test_restriction_excludes_remote_even_with_two_rows(self):
        fixture = Fixture()
        fixture.memory.put(fixture.player_rows[OTHER] + 0x30, 0x100, 8)
        with self.assertRaisesRegex(monitor.Refused, "exactly the two eligible"):
            fixture.run()
        self.assertIn("players", fixture.last)

    def test_nonzero_context_bypasses_restriction_exactly(self):
        fixture = Fixture()
        fixture.memory.put(fixture.player_rows[OTHER] + 0x30, 0x100, 8)
        fixture.memory.put(fixture.q_address, 1)
        self.assertTrue(fixture.run()["qualified"])

    def test_native_absent_context_retains_minus_one_bypass(self):
        fixture = Fixture()
        fixture.memory.put(fixture.player_rows[OTHER] + 0x30, 0x100, 8)
        fixture.memory.put(fixture.registry + 0x14, monitor.INVALID)
        fixture.run()
        self.assertEqual(fixture.last["effective_mask"]["Q"], monitor.INVALID)

    def test_remote_same_slot_new_generation_is_fatal(self):
        fixture = Fixture()
        address = fixture.engine_row(OTHER) + 0x0C
        def replace(memory, key, count):
            if key == ("read32", address) and count == 2:
                memory.put(address, OTHER + 0x400000)
        fixture.memory.mutate = replace
        with self.assertRaises(monitor.IdentityChanged):
            fixture.run()
        self.assertFalse(fixture.last["qualified"])

    def test_late_source_replacement_is_fatal_despite_contact_noise(self):
        fixture = Fixture()
        address = fixture.bindings[41]["body"] + 0x2E4
        def replace(memory, key, count):
            if key == ("read32", address) and count == 2:
                memory.put(address, SOURCE + 0x400000)
                memory.put(fixture.contacts + 0x18, 0)
        fixture.memory.mutate = replace
        with self.assertRaises(monitor.IdentityChanged):
            fixture.run()
        self.assertTrue(any(row["kind"] == "identity" for row in fixture.last["changes"]))

    def test_contact_backing_change_discards_then_settles_without_owner_relaxation(self):
        fixture = Fixture()
        replacement = fixture.allocate(0x100)
        fixture.memory.put(replacement, fixture.raw_contacts[OWN])
        address = fixture.contacts + 0x14
        def move(memory, key, count):
            if key == ("read32", address) and count == 2:
                memory.put(address, replacement)
        fixture.memory.mutate = move
        sticky = {}
        with self.assertRaises(monitor.Unsettled):
            fixture.run(sticky)
        first = copy.deepcopy(fixture.last)
        fixture.memory.mutate = None
        self.assertTrue(fixture.run(sticky)["qualified"])
        self.assertEqual(first["changes"][0]["before"], fixture.contact_data)
        self.assertEqual(first["changes"][0]["after"], replacement)

    def test_source_generation_change_between_dynamic_retries_is_fatal(self):
        fixture = Fixture()
        sticky = {}
        fixture.run(sticky)
        fixture.memory.put(fixture.bindings[41]["body"] + 0x1F0, 3)
        with self.assertRaisesRegex(monitor.IdentityChanged, "source-owner-generation"):
            fixture.run(sticky)

    def test_alternate_source_context_conversion_refuses(self):
        fixture = Fixture()
        fixture.memory.put(fixture.mode_table, 1)
        fixture.memory.words(fixture.mode_table + 4, [0xAABBCCDD, 8, 0x01000000])
        with self.assertRaisesRegex(monitor.Refused, "alternate virtual conversion"):
            fixture.run()

    def test_actual_context_getter_code_mismatch_refuses(self):
        fixture = Fixture()
        fixture.memory.put(0x00120000, 0x48000000)
        with self.assertRaisesRegex(monitor.Refused, "getter code differs"):
            fixture.run()

    def test_unsupported_exact_image_getter_does_not_execute(self):
        fixture = Fixture()
        fixture.memory.put(0x00120000, 0x48000000)
        fixture.image.contents[0x00120000] = 0x48000000
        with self.assertRaisesRegex(monitor.Refused, "supported exact-image forms"):
            fixture.run()

    def test_exact_image_addic_pointer_getter_uses_same_bounded_address(self):
        fixture = Fixture()
        fixture.memory.put(0x00120000, 0x30630080)
        fixture.image.contents[0x00120000] = 0x30630080
        self.assertTrue(fixture.run()["qualified"])
        self.assertEqual(fixture.last["source_context_getter"]["result"], fixture.mode_table)

    def test_actual_four_instruction_global_getter(self):
        fixture = Fixture((OWN, OTHER))
        fixture.memory.put(0x00110100, 0x0057C174)
        fixture.image.contents[0x00110100] = 0x0057C174
        fixture.memory.put(0x01ACC260, fixture.mode_table)
        self.assertTrue(fixture.run()["qualified"])
        getter = fixture.last["source_context_getter"]
        self.assertEqual(getter["code"], 0x0057C174)
        self.assertEqual(getter["words"], [0x3C6001AD, 0x3063C25C, 0x80630004, 0x4E800020])
        self.assertEqual(getter["result"], fixture.mode_table)

    def test_actual_four_instruction_getter_modified_return_refuses(self):
        fixture = Fixture()
        fixture.memory.put(0x0057C180, 0x48000000)
        with self.assertRaisesRegex(monitor.IdentityChanged, "critical native code"):
            fixture.run()

    def test_source_slw_raw_high_words_preserve_independent_assignments(self):
        fixture = Fixture((OWN, OTHER))
        fixture.memory.put(fixture.player_rows[OWN]+0x4C, 0xEC70000C)
        fixture.memory.put(fixture.player_rows[OTHER]+0x4C, 0xEC710005)
        output = fixture.run()
        self.assertEqual(output["predicted"], dict(AnyMatched=True,AllMatched=True,MatchedCount=2))
        self.assertEqual(fixture.last["players"]["own"]["source_word4c"], 0xEC70000C)
        self.assertEqual(fixture.last["participant_source_masks"], [1 << 12,1 << 5])

    def test_source_slw_hardware_boundaries(self):
        for operand, expected in [(0,1),(31,0x80000000),(32,0),(63,0),(64,1),
                                  (0xEC700000,1),(0xEC710001,2),(0xFFFFFFFF,0)]:
            with self.subTest(operand=hex(operand)):
                self.assertEqual(monitor.slw_one(operand),expected)
        for operand in (-1,1 << 32,None):
            with self.subTest(operand=operand):
                with self.assertRaises(monitor.Refused):
                    monitor.slw_one(operand)

    def test_unowned_remote_character_is_not_physical_pair(self):
        fixture = Fixture()
        fixture.memory.put(fixture.player_rows[OTHER]+0x54,monitor.INVALID)
        mapping = fixture.memory.read('read32',0x01A1D714)
        fixture.memory.put(mapping+8+4*4,monitor.INVALID)
        fixture.memory.put(fixture.player_rows[OTHER]+0x4C,0xEC710001)
        with self.assertRaisesRegex(monitor.IdentityChanged,"owned/remote guardian"):
            fixture.run()

    def test_prior046_refuses_the_actual_raw_source_operand(self):
        import test_monitor046 as old
        fixture = old.Fixture()
        fixture.memory.put(fixture.player_rows[old.OWN]+0x4C,0xEC700000)
        with self.assertRaisesRegex(old.monitor.Refused,"Source bit outside"):
            fixture.run()

    def test_source_and_filter_bit_domain_alias_is_detected(self):
        fixture = Fixture()
        fixture.memory.put(fixture.player_rows[OTHER] + 0x4C, 12)
        with self.assertRaisesRegex(monitor.Refused, "independently cover"):
            fixture.run()

    def test_contact_kind_refusal_retains_exact_tuple(self):
        fixture = Fixture()
        pointer = fixture.raw_contacts[OWN]
        fixture.memory.put(pointer + 0x0C, 0x00000100)
        with self.assertRaisesRegex(monitor.Refused, "contact kind/reserved index"):
            fixture.run()
        self.assertEqual(fixture.last["contacts"]["converted"][0],
                         dict(contact=pointer, packed=0x100, kind=1, index=0))

    def test_contact_count_cap_precedes_raw_dereference(self):
        fixture = Fixture()
        fixture.memory.put(fixture.contacts + 0x18, 65)
        with self.assertRaisesRegex(monitor.Refused, "supported64"):
            fixture.run()

    def test_full_source_family_guard(self):
        fixture = Fixture()
        definition = fixture.objects[0x80D5E35C]
        fixture.memory.put(definition + 0x1A8, 0x3A000029)
        with self.assertRaisesRegex(monitor.IdentityChanged, "exact F4:41"):
            fixture.run()

    def test_current_or_peer_tail_change_is_fatal(self):
        fixture = Fixture()
        count = 0
        def context():
            nonlocal count
            count += 1
            return dict(fixture.context(), current=8 if count == 1 else 24)
        diagnostic = {}
        with self.assertRaisesRegex(monitor.IdentityChanged, "context changed"):
            monitor.qualify(fixture.memory, fixture.image, context,
                            (OWN_CHARACTER, OTHER_CHARACTER), diagnostic)

    def test_component_full_token_mismatch_is_fatal(self):
        fixture = Fixture()
        fixture.memory.put(fixture.metadata + 0x14, 0x10004020)
        with self.assertRaisesRegex(monitor.IdentityChanged, "full resource generation"):
            fixture.run()

    def test_source_graph_cycle_is_not_absence(self):
        fixture = Fixture()
        fixture.memory.put(fixture.engine_row(OWN) + 0x30, OWN)
        with self.assertRaisesRegex(monitor.Refused, "cycle/depth"):
            fixture.run()

    def test_source_conversion_uses_inactive_owner_mapping_too(self):
        fixture = Fixture()
        inactive = 0x01000008
        row = fixture.engine_row(inactive)
        fixture.memory.zero(row, 0xC0)
        fixture.memory.put(row + 0x0C, inactive)
        fixture.memory.put(row + 8, 8, 1)
        fixture.memory.words(row + 0x2C, [monitor.INVALID] * 3)
        mapping = fixture.memory.read_many([("read32", 0x01A1D714)])[0]
        fixture.memory.put(mapping + 8 + 6 * 4, inactive)
        fixture.memory.put(fixture.player_pool + 6 * 0x1B0 + 0x4C, 9)
        node = fixture.objects[0x0000A002]
        fixture.memory.put(node + 0x1C, inactive)
        result = fixture.run()
        self.assertEqual(result["S"], 1 << 9)
        self.assertEqual(result["predicted"]["MatchedCount"], 0)

    def test_unknown_registered_player_operation_refuses(self):
        fixture = Fixture()
        fixture.memory.put(fixture.bindings[222]["body"] + 0x130, 1, 1)
        with self.assertRaisesRegex(monitor.Refused, "Player Include0"):
            fixture.run()

    def test_image_word_refusal_happens_before_source_dereference(self):
        fixture = Fixture()
        fixture.memory.put(0x00100000, 0)
        with self.assertRaises(monitor.IdentityChanged):
            fixture.run()
        self.assertNotIn("namespace", fixture.last)

    def test_read_budget_is_enforced(self):
        fixture = Fixture()
        reader = monitor.Reads(fixture.memory, {})
        reader.count = monitor.MAX_READS
        with self.assertRaisesRegex(monitor.Refused, "budget exceeded"):
            reader.word(0x00100000)

    def test_complete_source_code_guards_fit_the_read_budget(self):
        fixture = Fixture((OWN, OTHER))
        fixture.run()
        self.assertLess(fixture.last["read_count"], monitor.MAX_READS)
        proof = json.loads(Path(__file__).with_name("native-source185.json").read_text())
        self.assertEqual(sum(row["bytes"] for row in proof["critical_windows"]), 6452)

    def test_late_remote_replacement_after_dynamic_tail_still_fails_owner_fence(self):
        fixture = Fixture()
        address = fixture.contacts + 0x18
        def replace(memory, key, count):
            if key == ("read32", address) and count == 2:
                memory.put(fixture.engine_row(OTHER) + 0x0C, OTHER + 0x400000)
        fixture.memory.mutate = replace
        with self.assertRaises(monitor.IdentityChanged):
            fixture.run()
        self.assertEqual(fixture.last["entity_guard_refusals"][-1]["phase"], "final")

    def test_legal_nonretired_flag_change_is_coherence_not_identity(self):
        fixture = Fixture()
        address = fixture.engine_row(OTHER) + 4
        def change(memory, key, count):
            if key == ("read32", address) and count == 2:
                memory.put(address, 4)
        fixture.memory.mutate = change
        with self.assertRaises(monitor.Unsettled):
            fixture.run()
        self.assertNotIn("entity_guard_refusals", fixture.last)

    def test_late_retirement_wins_over_contact_coherence(self):
        fixture = Fixture()
        address = fixture.contacts + 0x18
        def retire(memory, key, count):
            if key == ("read32", address) and count == 2:
                memory.put(address, 0)
                memory.put(fixture.engine_row(OTHER) + 4, 2)
        fixture.memory.mutate = retire
        with self.assertRaises(monitor.IdentityChanged):
            fixture.run()
        self.assertEqual(fixture.last["entity_guard_refusals"][-1]["flags"], 2)

    def test_tail_coherence_cannot_override_fatal_owner_replacement(self):
        fixture = Fixture()
        address = fixture.contacts + 0x18
        def replace(memory, key, count):
            if key == ("read32", address) and count == 2:
                memory.put(fixture.engine_row(OTHER) + 0x0C, OTHER + 0x400000)
        fixture.memory.mutate = replace
        calls = 0
        def context():
            nonlocal calls
            calls += 1
            if calls > 1:
                raise monitor.Unsettled("same-owner pose read raced")
            return fixture.context()
        with self.assertRaises(monitor.IdentityChanged):
            monitor.qualify(fixture.memory, fixture.image, context,
                            (OWN_CHARACTER, OTHER_CHARACTER), {})

    def test_interface_hash_collision_uses_native_linear_probe(self):
        fixture = Fixture()
        first = fixture.query_table + 0x38 + 4 * 8
        fixture.memory.words(first, [0x12345678, 0x00008000])
        fixture.memory.words(first + 8, [0x80801234, 1])
        self.assertTrue(fixture.run()["qualified"])

    def test_source_interface_query_does_not_apply_other_modes_activation_filter(self):
        fixture = Fixture()
        entry = fixture.query_table + 0x120
        fixture.memory.put(entry, 0xFFFFFFFF)
        self.assertTrue(fixture.run()["qualified"])
        self.assertFalse(fixture.last["source_component_nodes"][0]["query_activation_filter"])

    def test_native_code_operand_change_is_fatal(self):
        fixture = Fixture()
        proof = json.loads(Path(__file__).with_name("native-source185.json").read_text())
        span = next(row for row in proof["critical_windows"]
                    if row["label"] == "filter_entity_set_to_player44")
        address = int(span["start"], 16)
        fixture.memory.put(address, fixture.image.contents[address] ^ 1)
        with self.assertRaisesRegex(monitor.IdentityChanged, "critical native code"):
            fixture.run()


class FileImageControls(unittest.TestCase):
    def test_existing_shared_mapper_checks_exact_recorded_target_compatible_code(self):
        repository = Path(__file__).resolve().parents[4]
        sys.path.insert(0, str(repository / "tools"))
        image = monitor.Image(repository / ".d1/ps3-capture/EBOOT.1.24.ca.elf",
            "c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8")
        fixture = Fixture()
        read = monitor.Reads(fixture.memory, {})
        image.verify_critical(read)
        read.finish()

    def test_wrong_actual_file_hash_refuses(self):
        repository = Path(__file__).resolve().parents[4]
        sys.path.insert(0, str(repository / "tools"))
        with self.assertRaisesRegex(monitor.Refused, "image hash differs"):
            monitor.Image(repository / ".d1/ps3-capture/EBOOT.1.24.ca.elf", "0" * 64)


class CLIScopeControls(unittest.TestCase):
    """Exercise the complete argument→scope→reader path, not a decoder alone."""

    def modules(self, fixture):
        assist = types.ModuleType("rpcs3_assist_probe")
        assist.AssistReadRace = type("AssistReadRace", (RuntimeError,), {})
        assist.process_identity = lambda: (101, 202)
        assist.player_snapshot = lambda client: ({}, OWN)
        transition = types.ModuleType("rpcs3_transition_state")
        transition.verify_peer = mock.Mock()
        control = types.ModuleType("rpcs3ctl")
        control.PineClient = lambda port: fixture.memory
        return dict(rpcs3_assist_probe=assist, rpcs3_transition_state=transition,
                    rpcs3ctl=control)

    def invoke(self, fixture, output, extra=()):
        world = fixture.allocate(0x100)
        fixture.memory.put(0x01ABC8AC, world)
        fixture.memory.put(world + 0x90, 8)
        arguments = ["--tools", "/not-a-live-tools-directory", "--pid", "101",
            "--start-ticks", "202", "--character", hex(OWN_CHARACTER),
            "--other-character", hex(OTHER_CHARACTER), "--image-elf", "fixture.elf",
            "--image-sha256", "a" * 64, "--output", str(output), *extra]
        with mock.patch.dict(sys.modules, self.modules(fixture)), \
                mock.patch.object(monitor, "Image", return_value=fixture.image):
            return monitor.main(arguments)

    def test_complete_cli_holds_actual_arguments_and_rejects_foreign_character(self):
        with tempfile.TemporaryDirectory() as directory:
            fixture = Fixture()
            good = Path(directory) / "good.json"
            self.assertEqual(self.invoke(fixture, good), 0)
            baseline = json.loads(good.read_text())
            self.assertTrue(baseline["qualified"])
            self.assertEqual(baseline["anchors"]["players"][1]["character"], OTHER_CHARACTER)
            foreign = Path(directory) / "foreign.json"
            self.assertEqual(self.invoke(Fixture(), foreign,
                ["--other-character", hex(OTHER_CHARACTER + 1)]), 2)
            result = json.loads(foreign.read_text())
            self.assertFalse(result["qualified"])
            self.assertEqual(result["attempts"][0]["refusal"]["type"], "IdentityChanged")
            self.assertEqual(len(result["attempts"]), 1)

    def test_complete_cli_rejects_foreign_process_before_guest_scope_reads(self):
        with tempfile.TemporaryDirectory() as directory:
            fixture = Fixture()
            output = Path(directory) / "foreign-process.json"
            self.assertEqual(self.invoke(fixture, output, ["--pid", "999"]), 2)
            result = json.loads(output.read_text())
            self.assertFalse(result["qualified"])
            self.assertEqual(result["attempts"][0]["read_count"], 0)
            self.assertEqual(result["attempts"][0]["refusal"]["type"], "IdentityChanged")

    def test_complete_cli_rejects_unqualified_baseline_before_client_creation(self):
        with tempfile.TemporaryDirectory() as directory:
            baseline = Path(directory) / "unqualified.json"
            baseline.write_text(json.dumps(dict(qualified=False, anchors={})))
            output = Path(directory) / "refused.json"
            self.assertEqual(self.invoke(Fixture(), output, ["--expect", str(baseline)]), 2)
            result = json.loads(output.read_text())
            self.assertEqual(result["phase"], "image-or-client-preflight")
            self.assertFalse(result["qualified"])


if __name__ == "__main__":
    unittest.main()
