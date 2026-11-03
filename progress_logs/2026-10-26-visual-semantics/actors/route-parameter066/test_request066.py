"""Actual Go echo and complete sibling checks, without a live publisher."""
import copy
import unittest
import request066 as request


class Controls(unittest.TestCase):
    def record(self):
        req = dict(action='publish', value=1)
        config = dict(character='200000000ef35ec8')
        before = dict(player={'character': 1}, effective={'character': 1}, lifetime={'phase': 0},
                      mission={'phase': 'vent'}, parent={'Generation': 8},
                      actor={'Generation': 9, 'Route': {'Operation': 0}, 'Commands': None})
        after = copy.deepcopy(before)
        after['actor']['Route']['Operation'] = 1
        result = dict(catalog='exclusion-zone', current={'Index': 144},
                      character_key=config['character'], before=before, requested=after, committed=after)
        row = dict(request=request.echo(req), request_sha256='hash', binary_sha256=request.BINARY,
                   source_digest=request.SOURCE, status='written', result=result)
        return req, config, row

    def test_full_go_echo_accepts_and_sparse_echo_refuses(self):
        req, config, row = self.record()
        request.validate(row, req, 'hash', config)
        row['request'] = req
        with self.assertRaisesRegex(RuntimeError, 'echo/source/binary'):
            request.validate(row, req, 'hash', config)

    def test_unrelated_authority_or_generation_change_refuses(self):
        req, config, row = self.record()
        row['result']['requested'] = copy.deepcopy(row['result']['requested'])
        row['result']['committed']['actor']['Generation'] = 10
        row['result']['requested']['actor']['Generation'] = 10
        with self.assertRaisesRegex(RuntimeError, 'sole typed'):
            request.validate(row, req, 'hash', config)

    def test_uncertain_receipt_is_not_written(self):
        req, config, row = self.record()
        row['status'] = 'planned'
        with self.assertRaisesRegex(RuntimeError, 'uncertain'):
            request.validate(row, req, 'hash', config)


if __name__ == '__main__':
    unittest.main()
