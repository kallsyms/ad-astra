import sys
from pathlib import Path
from unittest import TestCase, main
from unittest.mock import Mock, patch
sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from decode_bap_schema_bits import Field, SCHEMA_LAYOUT_INLINE124, array_wrapper_for_schema, BitReader, read_scalar_array_element

class RosterSchemaArrays(TestCase):
    def test_present_s16_arrays_keep_per_element_presence(self):
        field = Field(0,4,True,0xffffffff,32768,16,0,0,0,0,0)
        for handle,n in [(0x808045c4,16),(0x8080599a,32)]:
            values={16:n,20:2,24:2,28:1}
            client=Mock();client.read.side_effect=lambda op,offset:values[offset]
            with patch('decode_bap_schema_bits.read_schema_header',return_value=(1,handle,n*2,n*2,n)):
                wrapper=array_wrapper_for_schema(client,0,SCHEMA_LAYOUT_INLINE124,[field])
            self.assertEqual(wrapper.capacity,n)
            # Present -1, absent, present +5. The absent entry consumes one bit.
            bits='1'+format(0x7fff,'016b')+'0'+'1'+format(0x8005,'016b')
            bits+='0'*(-len(bits)%8)
            r=BitReader(int(bits,2).to_bytes(len(bits)//8,'big'))
            self.assertEqual([read_scalar_array_element(r,wrapper.scalar_field) for _ in range(3)],[(True,0x7fff),(False,None),(True,0x8005)])
            self.assertEqual(r.nbit,35)

    def test_unknown_presence_wrapper_stays_unsupported(self):
        f=Field(0,4,True,0xffffffff,32768,16,0,0,0,0,0)
        client=Mock();client.read.side_effect=lambda op,offset:{16:16,20:2,24:2,28:1}[offset]
        with patch('decode_bap_schema_bits.read_schema_header',return_value=(1,0x80800000,32,32,16)):
            self.assertIsNone(array_wrapper_for_schema(client,0,SCHEMA_LAYOUT_INLINE124,[f]))

if __name__=='__main__':main()
