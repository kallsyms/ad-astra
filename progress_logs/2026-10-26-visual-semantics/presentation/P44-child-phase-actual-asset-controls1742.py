"""Literal exact0 child fixtures through real Read/resource/pool-generation helpers."""
import hashlib
import importlib.util
import json
from pathlib import Path
import struct
import sys

ROOT = Path(__file__).resolve().parent
sys.path.insert(0, str(ROOT.parents[2] / 'tools'))


def load(name, path):
    spec = importlib.util.spec_from_file_location(name, path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


reader = load('landing1732', ROOT / 'P44-child-phase-read1732.py')
base = load('base192_control', ROOT / 'P12-direct-wrapper-read192.py')
utility = load('utility399_control', ROOT / 'P36-f5-readiness399.py')
COMPONENT, BODY, ASSET, EVENT, ENTRY = 0x30000000, 0x31000000, 0x32000000, 0x33000000, 0x34000000
POOL = 0x01A21CB0
DATA, IDENTITY, COUNTER, INDEX = 0x35000000, 0x40001234, 5, 7
HANDLE = base.object_token(IDENTITY, COUNTER, INDEX)
SLOT = DATA + INDEX * 24
ABSENT = 0xffffffff


class Client:
    def __init__(self, words, late_drift=None):
        self.words = words
        self.seen = {}
        self.late_drift = late_drift

    def read_many(self, requests):
        values = []
        for kind, address in requests:
            assert kind == 'read32'
            value = self.words[address]
            if address == self.late_drift and self.seen.get(address, 0):
                value ^= 1
            self.seen[address] = self.seen.get(address, 0) + 1
            values.append(value)
        return values


def fixture():
    words = {
        COMPONENT + 0x128: 0x1234, COMPONENT + 0x12c: HANDLE,
        COMPONENT + 0x130: 0x02010000,
        POOL + 8: DATA, POOL + 12: 24, POOL + 16: 8192,
        POOL + 24: 4, POOL + 28: 24, POOL + 32: ABSENT,
        POOL + 36: ABSENT, POOL + 48: IDENTITY,
        SLOT + 4: COUNTER, SLOT + 8: (SLOT - BODY) & ABSENT,
        BODY: 0x80cb9484, BODY + 4: 632, BODY + 8: 0x80800610,
        BODY + 0x58: 1, BODY + 0x5c: (ENTRY - BODY) & ABSENT,
        ENTRY + 0x6c: (EVENT - ENTRY - 0x6c) & ABSENT,
        BODY + 0x88: 1,
        EVENT + 4: int.from_bytes(struct.pack('>f', 9.302000045776367), 'big'),
        EVENT + 0xc: 0x01000000, EVENT + 0x10: 0x1111, EVENT + 0x14: 0x2222,
        0x01a21330 + 44 * 5: 0x018584b8, 0x018584b8: 0x00455008,
        0x01896d50: 0x36000000, 0x36000000: 0x37000000,
    }
    handle = 0x80cb9484
    shifted = (handle - 0x100000000) >> 13
    bank = shifted & (((shifted & ABSENT) >> 18) | 0x3ff)
    table = 0x37000000 + bank * 64
    resource_data = 0x38000000
    slot = resource_data + (handle & 0x1fff) * 32
    words.update({table + 0x10: resource_data, table + 0x30: 32,
                  table + 0x34: ABSENT, slot + 8: (slot - ASSET) & ABSENT})
    actual = (ROOT / 'P44-recipient-assets1740/80cb9484_ref-80800861_type-10_subtype-00.bin').read_bytes()
    assert hashlib.sha256(actual).hexdigest() == '5deb62b31e34d63020ff4d66eaa9ee03e0b823357e372f21014d17bdf377d37e'
    assert actual[1140:1204] == reader.EVENT0_FIELDS
    for offset in range(0, 64, 4):
        words[ASSET + 1140 + offset] = int.from_bytes(actual[1140+offset:1144+offset], 'big')
    row = dict(binding=dict(receiver=COMPONENT), definition_header=[0x80cc3a81, 404, 0x808028da])
    return words, row


def run(name, mutate=None, expected_error=None, substage=None, eligible=None, drift=None):
    words, row = fixture()
    if mutate:
        mutate(words, row)
    read = base.Read(Client(words, drift))
    result, error = None, None
    try:
        result = reader.child_phase(read, base, utility, row)
        read.recheck()
    except ValueError as caught:
        error = str(caught)
    if expected_error:
        assert error and expected_error in error, (name, error)
    else:
        assert error is None, (name, error)
        assert result['substage'] == substage, (name, result)
        if eligible is not None:
            assert result['phase1_callback_eligible'] is eligible
        assert result['execution_observed'] is False
    return dict(case=name, passed=True, error=error, result=result, read_bytes=read.bytes)


def stopped(words, row, state=0):
    words[COMPONENT + 0x128] = words[COMPONENT + 0x12c] = ABSENT
    words[COMPONENT + 0x130] = state << 24


if __name__ == '__main__':
    results = [
        run('retained_kind5_selectedDuration9_302_is_not_an_age_guard', substage='retained_kind5_child', eligible=True),
        run('no_child_is_diagnostic', stopped, substage='no_retained_child'),
        run('pending_does_not_claim_child', lambda w, r: stopped(w, r, 1), substage='pending'),
        run('active_missing_pair', lambda w, r: w.update({COMPONENT + 0x128: ABSENT}), 'complete retained child pair'),
        run('full_pool_generation_replaced', lambda w, r: w.update({SLOT + 4: COUNTER + 1}), 'full pool generation'),
        run('wrong_child_type', lambda w, r: w.update({BODY: 0x80cb9485}), 'exact landing0'),
        run('foreign_definition', lambda w, r: r.update(definition_header=[0x80cc3a82, 404, 0x808028da]), 'definition differs'),
        run('different_primary_media', lambda w, r: w.update({ASSET + 1180: 0x80cb9491}), 'known fields differ'),
        run('wrong_callback', lambda w, r: w.update({0x018584b8: 0x005f9548}), 'callback is not registered'),
        run('null_event_node', lambda w, r: w.update({ENTRY + 0x6c: 0}), 'has no node'),
        run('nonfinite_selectedDuration', lambda w, r: w.update({EVENT + 4: 0x7fc00000}), 'selectedDuration'),
        run('foreign_active_extent', lambda w, r: w.update({BODY + 0x88: 2}), 'exceeds exact extent'),
        run('other_phase_does_not_claim_callback', lambda w, r: w.update({EVENT + 0xc: 0x02000000}), substage='retained_kind5_child', eligible=False),
        run('late_child_generation_drift', expected_error='final reread', drift=SLOT + 4),
    ]
    print(json.dumps(dict(id='P44-child-phase-actual-asset-controls1742', scope='Core read only; actual Read/resource resolution and child-pool full generation are exercised. No CLI/native/capture/main-caller execution.', passed=len(results), cases=results), indent=2))
