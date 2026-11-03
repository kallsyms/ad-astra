"""One PhaseIndex notification after a cold S01 Boolean; no parameter write."""
import argparse
import json
from pathlib import Path
import time

import request026 as prior

BINARY = 'b47923c4193c4609bf7b50b012f3712abaf08b8491b8ef243b0f832e60b40ed3'
SOURCE = '1d18c76903630ec38e7a344c99b9bedc0ca935d3a94a7b0fbebebbd7365b2cb2'


def native_matches(native, phase, alive, now):
    prior.require(phase in ('A', 'B', 'A2') and native['status'] == 'sampled',
                  'qualified cold S01 sample required')
    life = native['lifetime']
    prior.require(life['Phase'] == 3 and life['PhaseIndex'] == 0 and
                  life['PhaseHash'] == '904f3e56', 'native entrance tuple changed')
    origin = life['s01_origin']
    prior.require(origin['boolean'] is (phase == 'B') and
                  life['parameters']['count'] == origin['F16_parameters_count'] ==
                  origin['F16_modifier_count'] == 0 and
                  '6fe14f01' not in origin['later_keys'], 'S01 origin/override guard differs')
    for name in ('eligibility_before', 'eligibility_after'):
        sample = native[name]
        prior.require(sample['block_predicate']['value'] is False and
                      (sample['avatar_word'] != 'ffffffff') is alive,
                      'actual avatar or independent connection predicate differs')
        key = sample['effective_key']
        prior.require(key['typed_boolean'] is True and key['true'] is (phase == 'B'),
                      'actual final last-match Boolean differs from cold S01')
    prior.require(native['eligibility_after']['completed_unix'] <= now <=
                  native['eligibility_after']['completed_unix'] + 2,
                  'native sample is not immediate')


def build(label, phase, inspection=None, capture=None, native=None, now=None):
    now = time.time() if now is None else now
    prior.require(label in ('inspect', 'capture', 'publish'), 'unapproved action')
    request = prior.build('inspect', now=now)
    if label == 'inspect':
        return request
    current = prior.context(inspection['result'])
    prior.require(inspection['status'] == 'observed', 'inspection was not observed')
    baseline = prior.lifetime(current['states']['24c67333:16:3'])
    prior.require(baseline['Parameters'] in (None, []) and baseline['Unknown4E8'] in (None, []),
                  'F16 parameter/modifier authority must remain empty')
    request.update(action=label, case_id=prior.PREFIX + '-' + label,
                   expected_session_id=current['session_id'])
    if label == 'capture':
        return request
    captured = prior.context(capture['result'])
    prior.require(capture['status'] == 'observed' and
                  all(captured[k] == current[k] for k in
                      ('session_id', 'current', 'generation', 'occurrence', 'epoch', 'character_key')) and
                  captured['baseline'] == baseline, 'captured full authority/admission changed')
    native_matches(native, phase, False, now)
    request.update(field='/PhaseIndex', value=1)
    return request


def configure(phase):
    prior.BINARY, prior.SOURCE = BINARY, SOURCE
    prior.PREFIX = 'ENV-COLD-S01-BOOLEAN083-' + phase
    prior.EVIDENCE = Path('/mnt/nas/srv/tmp/d1-visual-semantics-20261026/infrastructure/cold-s01-boolean083') / ('runtime-' + phase) / 'evidence'


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('label', choices=('inspect', 'capture', 'publish'))
    parser.add_argument('phase', choices=('A', 'B', 'A2'))
    args = parser.parse_args()
    configure(args.phase)
    original_build = prior.build
    # Reuse026's exclusive once archive, exact terminal echo and writer receipt.
    # Only its input builder changes: a false cold S01 is deliberately a control,
    # rather than a prerequisite failure for the independent index stimulus.
    def cold_build(label, inspection=None, capture=None, native=None, now=None):
        prior.build = original_build
        try:
            return build(label, args.phase, inspection, capture, native, now)
        finally:
            prior.build = cold_build
    prior.build = cold_build
    prior.send(args.label)
