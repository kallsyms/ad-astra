import json
import sqlite3
import struct
import sys
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
import generate_story_rewards as generator
from test_quest_rules import row


class StoryRewardsTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        self.manifest = self.root / 'manifest.sqlite'
        self.kinds = self.root / 'kinds.bin'
        self.kinds.write_bytes(b'synthetic mapping supplied by test')
        self.references = self.root / 'references.json'
        self.references.write_text('{"documentedChainRewards": []}')
        mapping = [(123, 0x972b), (1001, 0x972c), (1002, 0x972d),
                   (2000, 0x8318), (2001, 0x831c)]
        self.mapping = [dict(public_hash=h, raw_bap_kind=k, definition_tag=h)
                        for h, k in mapping]
        self.items = []
        for h, _ in mapping:
            item = dict(hash=h, itemName=str(h))
            if h in (123, 1001, 1002):
                item['values'] = {'2000': 0, '2001': 50}
                data = row()
                struct.pack_into('>I', data, 0x30, h)
                struct.pack_into('>I', data, 0xb8, 0)
                if h == 123:
                    item['setItemHashes'] = [1001, 1002]
                else:
                    item['questlineItemHash'] = 123
                    struct.pack_into('>I', data, 0x1c, 0)
                (self.root / f'{h:08x}_ref-80801806.bin').write_bytes(data)
            self.items.append(item)
        self.activities = [dict(hash=10, activityName='Mission', tier=1,
                                activityLevel=5, completionFlagHash=99, rewards=[])]
        offer = dict(categoryIndex=0, itemHash=2001, quantityPurchased=1,
                     requiredLevel=1, creationLevel=0, seedOverride=0,
                     currencies=[dict(itemHash=2000, quantity=1)])
        self.vendors = [dict(hash=30, summary=dict(vendorIdentifier='TEST', vendorName='Vendor'),
                             categories=[dict(categoryHash=31, categoryIndex=999,
                                              hideFromRegularPurchase=True)], sales=[offer])]
        for attr, value in [('CHAINS', (123,)), ('MISSIONS', ('Mission',)),
                            ('VENDORS', {'TEST': (0,)}), ('parse_active_kind_table', lambda _: self.mapping)]:
            p = patch.object(generator, attr, value)
            p.start()
            self.addCleanup(p.stop)

    def generate(self):
        with sqlite3.connect(self.manifest) as db:
            for table, data in [('DestinyInventoryItemDefinition', self.items),
                                ('DestinyActivityDefinition', self.activities),
                                ('DestinyVendorDefinition', self.vendors)]:
                db.execute(f'DROP TABLE IF EXISTS {table}')
                db.execute(f'CREATE TABLE {table} (json TEXT)')
                db.executemany(f'INSERT INTO {table} VALUES (?)', [(json.dumps(d),) for d in data])
        return generator.generate(self.manifest, self.kinds, self.root, self.references)

    def test_package_validation_and_vendor_array_index(self):
        result = self.generate()
        step = result['chains'][0]['steps'][0]
        self.assertEqual(step['successorHash'], 1002)
        self.assertEqual(step['declarations'][0]['declaredValue'], 0)
        self.assertEqual(result['vendorGroups'][0]['sourceCategoryIndex'], 0)
        self.assertEqual(result['vendorGroups'][0]['offers'][0]['quantity'], 1)

    def test_mismatched_package_generation_rejected(self):
        path = self.root / '000003e9_ref-80801806.bin'
        data = bytearray(path.read_bytes())
        struct.pack_into('>I', data, 0x30, 999)
        path.write_bytes(data)
        with self.assertRaisesRegex(ValueError, 'package/manifest mismatch'):
            self.generate()

    def test_parent_must_have_package_order(self):
        path = self.root / '0000007b_ref-80801806.bin'
        data = bytearray(path.read_bytes())
        struct.pack_into('>I', data, 0x1c, 0)
        path.write_bytes(data)
        with self.assertRaisesRegex(ValueError, 'missing package quest order'):
            self.generate()

    def test_missing_vendor_fails_instead_of_silent_partial_catalog(self):
        self.vendors = []
        with self.assertRaisesRegex(ValueError, 'missing selected vendor'):
            self.generate()


if __name__ == '__main__':
    unittest.main()
