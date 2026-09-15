"""Package metadata regressions without requiring a game dump in CI."""
import json
import sys
from pathlib import Path
from unittest import TestCase, main
sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from decode_bap_schema_bits import Field, SCHEMA_LAYOUT_INLINE124, array_wrapper_for_schema, BitReader, read_scalar_array_element
from unittest.mock import Mock, patch

ROOT = Path(__file__).resolve().parents[2]

class ImportCatalogs(TestCase):
    def test_bucket_layout_is_bounded_and_disjoint_per_owner(self):
        data = json.loads((ROOT / 'v2/internal/investment/import_buckets.json').read_text())
        used = set()
        for d in data['buckets']:
            for slot in range(d['start'], d['start'] + d['capacity']):
                self.assertNotIn((d['shared'], slot), used)
                used.add((d['shared'], slot))
                self.assertLess(slot, 326 if d['shared'] else 320)
        by_hash = {d['hash']: d for d in data['buckets']}
        self.assertNotIn(3159615086, by_hash)  # item hashes aren't bucket hashes
        self.assertEqual(by_hash[2689798308]['start'], 308)
        self.assertEqual(by_hash[4046403665]['start'], 200)
        self.assertEqual(by_hash[1801258597]['start'], 278)

    def test_character_progressions_are_package_order_not_public_array_order(self):
        d = json.loads((ROOT / 'v2/internal/investment/import_progressions.json').read_text())['progressions']
        self.assertEqual([p['slot'] for p in d], list(range(37)))
        self.assertEqual(d[3]['hash'], 3298204156)
        self.assertEqual(d[5]['hash'], 1716568313)
        self.assertEqual(d[17]['hash'], 3233510749)

    def test_account_u64_array_presence(self):
        field = Field(0,6,True,0xffffffff,0,64,0,0,0,0,0)
        for handle,capacity in [(0x808019c6,2),(0x808047c9,128)]:
            client=Mock();client.read.side_effect=lambda op,offset:{16:capacity,20:8,24:8,28:2}[offset]
            with patch('decode_bap_schema_bits.read_schema_header',return_value=(1,handle,capacity*8,capacity*8,capacity*2)):
                w=array_wrapper_for_schema(client,0,SCHEMA_LAYOUT_INLINE124,[field])
            self.assertEqual(w.capacity,capacity)
            bits='1'+format(0x0123456789abcdef,'064b')+'0'
            bits+='0'*(-len(bits)%8)
            r=BitReader(int(bits,2).to_bytes(len(bits)//8,'big'))
            self.assertEqual(read_scalar_array_element(r,w.scalar_field),(True,0x0123456789abcdef))
            self.assertEqual(read_scalar_array_element(r,w.scalar_field),(False,None))
            self.assertEqual(r.nbit,66)

if __name__=='__main__':main()
