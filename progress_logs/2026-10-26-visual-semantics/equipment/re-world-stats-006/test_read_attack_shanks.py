"""Guard the concrete target description before any ordinary shot."""
import struct
import unittest

from read_attack_shanks import provider_values


def word(value):
    return struct.unpack(">I", struct.pack(">f", value))[0]


class TargetProviderTests(unittest.TestCase):
    def test_target_uses_positive_defense_then_base_fallback(self):
        words = [0] * 12
        words[4], words[5], words[8] = word(7), word(8), 0x00000206
        self.assertEqual(provider_values(words)["effective_target_rating"], 8)
        words[5] = word(0)
        self.assertEqual(provider_values(words)["effective_target_rating"], 7)

    def test_wrong_classification_or_unbounded_rating_refuses(self):
        for classification, rating in ((1, 8), (2, 0), (2, 101), (2, float("nan"))):
            words = [0] * 12
            words[4], words[5], words[8] = word(rating), word(rating), classification << 8
            with self.assertRaises(RuntimeError):
                provider_values(words)


if __name__ == "__main__":
    unittest.main()
