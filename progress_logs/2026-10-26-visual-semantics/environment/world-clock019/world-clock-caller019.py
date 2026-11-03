#!/usr/bin/env python3
"""Finite private file transport and disclosed Results setup for019."""
import copy
import hashlib
import json
import os
from pathlib import Path
import time

PREFIX = 'ENV-WORLD-CLOCK019-'
BASELINE = 'ENV-WORLD-CLOCK019'
BINARY_SHA = '940cb1abdd9fcc53840eff8e1c81b58eeb25da9e6c260e2bc14bff0c7f11cb73'
HELPER_SHA = 'af4ed3d6016760f1c8f0db4425581c86f67d71697577b322ae6098593c4800a9'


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

    def send(self, label, action, domain='world_interval', **extra):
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

    def prepare_results(self):
        scope = self.send('inspect-life', 'inspect', 'lifetime')
        if scope['current']['Index'] != 56 or scope['epoch'] != 0 or scope['character_key'] != '200000000ef35ec8':
            raise PublicationRefused('initial Restoration owner/Current differs')
        if '4786c0e0:17:2' in scope['states']:
            raise PublicationRefused('fixture already owns a countdown')
        original_id = PREFIX + 'original-life'
        original = self.send('capture-original-life', 'capture', 'lifetime', baseline_id=original_id)
        desired = dict(Phase=3, Unknown01=0, Unknown02=False, PhaseIndex=3, PhaseHash=0x811C9DC5,
                       MapBubble=7, Parameters=[dict(Key=0x6620573F, Value=dict(Boolean=True))],
                       Unknown4C4=0, SpawnOverrideSlice=-1, SpawnPointName=0x811C9DC5,
                       Unknown4D0=False, Unknown4D4=0, Unknown4D8=-1,
                       Source=dict(Registry=0x811C9DC5, Family=-1, Index=-1), Unknown4E4=0x811C9DC5, Unknown4E8=None)
        self.send('setup-playing3', 'setup', 'lifetime', baseline_id=original_id, setup_state=desired)
        prepared_id = PREFIX + 'prepared-life'
        prepared = self.send('capture-prepared-life', 'capture', 'lifetime', baseline_id=prepared_id)
        comparison = copy.deepcopy(prepared['baseline'])
        if comparison.get('Unknown4E8') == []:
            comparison['Unknown4E8'] = None
        if comparison != desired:
            raise PublicationRefused('prepared lifetime changed a held field')
        self.send('setup-results7', 'publish', 'lifetime', baseline_id=prepared_id, field='/Phase', value=7)
        saved = dict(original_id=original_id, original=original['baseline'], prepared_id=prepared_id,
                     prepared=prepared['baseline'], session_id=self.session)
        (self.root / 'prepared-results019.json').write_text(json.dumps(saved, indent=2) + '\n')
        return saved

    def restore_lifetime(self, saved):
        if self.session != saved['session_id']:
            raise PublicationRefused('lifetime cleanup does not own the captured session')
        self.send('cleanup-playing3', 'publish', 'lifetime', baseline_id=saved['prepared_id'], field='/Phase', value=3)
        return self.send('cleanup-original-life', 'restore', 'lifetime', baseline_id=saved['original_id'])
