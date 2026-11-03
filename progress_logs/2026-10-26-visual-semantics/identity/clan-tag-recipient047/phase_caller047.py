#!/usr/bin/env python3
"""Retained finite file transport for the disclosed ClanTag047 Phase9 fixture."""
import copy
import hashlib
import json
import os
from pathlib import Path
import time

PREFIX = 'ID-CLAN047-'
BASELINE = 'ID-CLAN047'
PROVENANCE = json.loads(Path('/run/server/provenance047.json').read_text())
BINARY_SHA = PROVENANCE['binary_sha256']
HELPER_SHA = PROVENANCE['source_digest']


class PublicationRefused(RuntimeError):
    def __init__(self, message, receipt=None):
        super().__init__(message)
        self.receipt = receipt


class PublicationUncertain(PublicationRefused):
    pass


class Transport:
    def __init__(self, root, request_path):
        self.root = Path(root)
        self.request_path = Path(request_path)
        self.journal = self.root / 'server/probe-receipts.jsonl'
        self.session = ''
        self.used = set()
        self.blocked = False
        self.deadline = None

    def log(self, value):
        with (self.root / 'commands.jsonl').open('a') as stream:
            stream.write(json.dumps(dict(time_unix=time.time(), monotonic=time.monotonic(), **value)) + '\n')

    def send(self, label, action, domain='lifetime', **extra):
        if self.blocked or label in self.used:
            raise PublicationRefused('blocked caller or already issued case; no replay')
        remaining = 9 if self.deadline is None else min(9, self.deadline - time.monotonic())
        if remaining < 0.5:
            raise PublicationRefused('original120-second bound has no request validity left')
        request = dict(case_id=PREFIX + label, action=action, scope='activity', domain=domain,
                       catalog='restoration', expected_session_id=self.session,
                       baseline_id=BASELINE, deadline_unix_milli=int((time.time() + remaining) * 1000))
        request.update(extra)
        if domain == 'lifetime':
            request.update(registry=0x4786C0E0, family=16, sensor_name='lifetime')
        blob = (json.dumps(request, indent=2) + '\n').encode()
        digest = hashlib.sha256(blob).hexdigest()
        request_file = self.root / 'requests' / (label + '.json')
        with request_file.open('xb') as stream:
            stream.write(blob)
        self.used.add(label)
        self.log(dict(event='request_planned', request=request, request_sha256=digest))
        pending = self.request_path.with_name(label + '.pending')
        started = time.monotonic()
        try:
            with pending.open('xb') as stream:
                stream.write(blob)
                stream.flush()
                os.fsync(stream.fileno())
            os.replace(pending, self.request_path)
            self.log(dict(event='request_published', case_id=request['case_id'], request_sha256=digest,
                          fsync_rename_seconds=time.monotonic() - started,
                          validity_remaining_seconds=request['deadline_unix_milli'] / 1000 - time.time()))
            receipt_deadline = time.monotonic() + remaining
            if self.deadline is not None:
                receipt_deadline = min(receipt_deadline, self.deadline)
            while time.monotonic() < receipt_deadline:
                if self.journal.exists():
                    for line in self.journal.read_text().splitlines():
                        try:
                            receipt = json.loads(line)
                        except json.JSONDecodeError:
                            continue
                        if receipt.get('case_id') != request['case_id'] or receipt.get('request_sha256') != digest:
                            continue
                        if receipt.get('binary_sha256') != BINARY_SHA or receipt.get('source_digest') != HELPER_SHA:
                            raise PublicationUncertain('private serving provenance differs', receipt)
                        if receipt.get('status') == 'planned':
                            continue
                        echoed = receipt.get('request', {})
                        if any(echoed.get(key) != value for key, value in request.items()):
                            raise PublicationUncertain('final receipt request echo differs', receipt)
                        with (self.root / 'requests' / (label + '.receipt.json')).open('x') as stream:
                            json.dump(receipt, stream, indent=2)
                            stream.write('\n')
                        wanted = 'observed' if action in ('inspect', 'capture') else 'written'
                        if receipt.get('status') != wanted:
                            if receipt.get('status') == 'rejected' and receipt.get('result') is None:
                                raise PublicationRefused('explicit guarded refusal; no replay', receipt)
                            raise PublicationUncertain('publication outcome is not a successful whole-write receipt', receipt)
                        result = receipt['result']
                        if not isinstance(result, dict) or not result.get('session_id'):
                            raise PublicationUncertain('successful receipt lacks exact session context', receipt)
                        if self.session and result['session_id'] != self.session:
                            raise PublicationUncertain('receipt changed the owning session', receipt)
                        self.session = result['session_id']
                        self.log(dict(event='acknowledged', case_id=request['case_id'], status=wanted))
                        return result
                time.sleep(0.05)
            raise PublicationUncertain('receipt deadline reached; no replay or compensation')
        except Exception:
            self.blocked = True
            raise

    def prepare(self, leg):
        from rpcs3_assist_probe import process_identity
        from read_phase047 import sample
        process = process_identity()
        before = sample(process, 3)
        scope = self.send('inspect', 'inspect')
        if scope['current']['Index'] != 56 or scope['epoch'] != 0 or scope['character_key'] != '200000000ef35ec8':
            raise PublicationRefused('initial Restoration owner/Current differs')
        original_id = PREFIX + 'capture-original'
        original = self.send('capture-original', 'capture', baseline_id=original_id)
        desired = json.loads((Path(__file__).parent / 'prepared-lifetime047.json').read_text())
        self.send('setup-playing3', 'setup', baseline_id=original_id, setup_state=desired)
        prepared_id = PREFIX + 'capture-prepared'
        prepared = self.send('capture-prepared', 'capture', baseline_id=prepared_id)
        if prepared['baseline'] != desired:
            raise PublicationRefused('normalization changed a held prepared lifetime field')
        self.send('eligible9', 'publish', baseline_id=prepared_id, field='/Phase', value=9)
        time.sleep(0.5)
        after = sample(process, 9)
        saved = dict(leg=leg, process=process, original_id=original_id, prepared_id=prepared_id,
                     original=original['baseline'], prepared=prepared['baseline'],
                     session_id=self.session, native_before=before, native_after=after,
                     no_Tag_treatment=True)
        (self.root / ('prepared-' + leg + '047.json')).write_text(json.dumps(saved, indent=2) + '\n')
        return saved

    def restore(self, leg):
        saved = json.loads((self.root / ('prepared-' + leg + '047.json')).read_text())
        self.session = saved['session_id']
        self.send('restore-playing3', 'publish', baseline_id=saved['prepared_id'], field='/Phase', value=3)
        return self.send('cleanup-original', 'restore', baseline_id=saved['original_id'])


def main():
    import argparse
    import sys
    root = Path('/run/evidence')
    bundle = Path(__file__).resolve().parent
    sys.path.insert(0, str(bundle))
    sys.path.insert(0, '/run/tools')
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('action', choices=('prepare', 'restore'))
    parser.add_argument('--leg', choices=('A', 'B', 'A2'), required=True)
    args = parser.parse_args()
    global PREFIX
    PREFIX = 'ID-CLAN047-' if args.leg == 'A' else 'ID-CLAN047-' + args.leg + '-'
    transport = Transport(root, Path('/run/server/clan047-probe-request.json'))
    result = transport.prepare(args.leg) if args.action == 'prepare' else transport.restore(args.leg)
    print(json.dumps({'action': args.action, 'leg': args.leg, 'session_id': transport.session,
                      'native_phase': result.get('native_after', {}).get('phase')}))


if __name__ == '__main__':
    main()
