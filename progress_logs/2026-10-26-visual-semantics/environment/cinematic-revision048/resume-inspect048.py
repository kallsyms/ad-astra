"""Continue the frozen block after its sole completed read-only inspect.

The first invocation watched the wrong receipt filename. It consumed inspect,
but issued no field writes. Reuse its exact retained receipt without publishing
inspect again. All remaining publications and native checks are block048.py.
"""
import argparse
import hashlib
import json
from pathlib import Path
import sys

import block048

RECEIPT_SHA = '88ec8cf399842571307bc722f5786b9ca81eeafc8ba84eb434b8a3656ab33a35'
REQUEST_SHA = 'bd5b5bcb1b3655ac26d195eeb63268869e676abf8274518837358b7ddf3b61ab'


def validate_receipt(path, journal, request_path, session_id):
    blob = path.read_bytes()
    if hashlib.sha256(blob).hexdigest() != RECEIPT_SHA:
        raise RuntimeError('retained inspect receipt hash differs')
    receipt = json.loads(blob)
    rows = [json.loads(line) for line in journal.read_text().splitlines()]
    if rows != [receipt]:
        raise RuntimeError('current journal is not exactly the one retained inspect')
    request = receipt['request']
    # The server serializes omitted zero fields in its receipt. Reconstruct the
    # exact original request from the still-present request file instead.
    original = request_path.read_bytes()
    if hashlib.sha256(original).hexdigest() != REQUEST_SHA:
        raise RuntimeError('current request is not the consumed inspect bytes')
    sent = json.loads(original)
    if any(request[key] != value for key, value in sent.items()):
        raise RuntimeError('retained receipt and original request differ')
    if (receipt.get('case_id') != block048.PREFIX + 'inspect'
            or receipt.get('request_sha256') != REQUEST_SHA
            or receipt.get('source_digest') != block048.SOURCE
            or receipt.get('binary_sha256') != block048.BINARY
            or receipt.get('status') != 'observed'
            or request['expected_session_id'] != session_id
            or receipt['result']['baseline'] != dict(Movie=None, Filter=None)
            or receipt['result']['current']['Index'] != 8
            or receipt['result']['epoch'] != 0):
        raise RuntimeError('retained inspect scope/result differs')
    return receipt


def main():
    parser = argparse.ArgumentParser(add_help=False)
    parser.add_argument('--retained-inspect', type=Path, required=True)
    own, remaining = parser.parse_known_args()

    class ResumedBlock(block048.Block):
        def publish(self, action):
            if action != 'inspect':
                return super().publish(action)
            if self.used:
                raise RuntimeError('retained inspect already consumed by this entry')
            receipt = validate_receipt(own.retained_inspect, self.args.journal,
                                       self.args.request, self.args.session_id)
            self.ticks()
            self.activation = 0
            self.used.append('inspect-reused-without-publication')
            block048.save(self.root / 'inspect-receipt.json', receipt)
            self.log(dict(event='retained_inspect_reused_without_publication',
                          receipt_sha256=RECEIPT_SHA, request_sha256=REQUEST_SHA))
            return receipt

    block048.Block = ResumedBlock
    sys.argv = [sys.argv[0], *remaining]
    block048.main()


if __name__ == '__main__':
    main()
