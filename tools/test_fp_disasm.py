"""Independent packed-field cases from native RSXFragmentProgram.h unions."""
import unittest

from fp_disasm import decode_src, src_str


class FragmentSourceLayoutTest(unittest.TestCase):
    def test_src0_execution_predicate_is_not_absolute(self):
        self.assertEqual(decode_src(0x00040000, 0)["abs"], 0)
        self.assertEqual(decode_src(0x20000000, 0)["abs"], 1)

    def test_later_operands_use_their_own_absolute_bit(self):
        for operand in (1, 2):
            self.assertEqual(decode_src(0x00040000, operand)["abs"], 1)
            self.assertEqual(decode_src(0x20000000, operand)["abs"], 0)

    def test_only_src2_has_indexed_input_address(self):
        for operand in (0, 1):
            source = decode_src(0x40280001, operand)
            self.assertEqual(source["use_index"], 0)
            self.assertEqual(source["addr_reg"], 0)
            self.assertEqual(src_str(source, {"src_attr": 4}), "TEX0.xxxx")
        source = decode_src(0x40280001, 2)
        self.assertEqual(source["use_index"], 1)
        self.assertEqual(source["addr_reg"], 5)
        self.assertEqual(src_str(source, {"src_attr": 4}), "TEX5.xxxx")

    def test_unknown_operand_refused(self):
        with self.assertRaises(ValueError):
            decode_src(0, 3)


if __name__ == "__main__":
    unittest.main()
