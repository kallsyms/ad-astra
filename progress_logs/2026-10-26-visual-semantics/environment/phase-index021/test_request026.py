"""Finite strict request/receipt controls; no files, RPC or guest writes."""
import copy
import json

import request026 as caller

life = dict(Phase=3, PhaseIndex=0, PhaseHash=0x904F3E56, MapBubble=2,
            SpawnOverrideSlice=-1, SpawnPointName=0x811C9DC5,
            Source={'Registry': 0x811C9DC5, 'Family': -1, 'Index': -1})
scope = dict(catalog='crotas-end', current={'Index': 16},
             character_key='2000000011f35ec8', session_id='owned',
             selection={'ActivityHash': 0x6D7CC3BC}, generation=7, occurrence=1, epoch=0)
inspection = dict(status='observed', result=dict(scope, states={'24c67333:16:3': life}))
capture = dict(status='observed', result=dict(scope, baseline=life))
native = dict(status='sampled', lifetime={'Phase': 3, 'PhaseIndex': 0, 'PhaseHash': '904f3e56'},
              eligibility_before={'eligible': True},
              eligibility_after={'eligible': True, 'completed_unix': 100})
request = caller.build('publish', inspection, capture, native, now=100.5)
assert request['field'] == '/PhaseIndex' and request['value'] == 1
assert request['deadline_unix_milli'] == 103500
assert caller.build('inspect', now=100)['action'] == 'inspect'
assert caller.build('capture', inspection, now=100)['expected_session_id'] == 'owned'
passed = ['exact legal0→1 with absolute3secondTTL and read-only inspect/capture']
for mode in ('wrong-character', 'wrong-activity', 'changed-session', 'wrong-initial-index',
             'wrong-spawn-sibling', 'native-refusal', 'native-ineligible', 'native-changed-index',
             'native-stale', 'unsupported-action'):
    i, c, n = copy.deepcopy((inspection, capture, native))
    label = 'publish'
    if mode == 'wrong-character':
        i['result']['character_key'] = '0000000000000000'
    elif mode == 'wrong-activity':
        i['result']['selection']['ActivityHash'] ^= 1
    elif mode == 'changed-session':
        c['result']['session_id'] = 'foreign'
    elif mode == 'wrong-initial-index':
        c['result']['baseline']['PhaseIndex'] = 2
    elif mode == 'wrong-spawn-sibling':
        c['result']['baseline']['SpawnOverrideSlice'] = 16
    elif mode == 'native-refusal':
        n['status'] = 'refused'
    elif mode == 'native-ineligible':
        n['eligibility_after']['eligible'] = False
    elif mode == 'native-changed-index':
        n['lifetime']['PhaseIndex'] = 1
    elif mode == 'native-stale':
        n['eligibility_after']['completed_unix'] = 97
    else:
        label = 'restore'
    try:
        caller.build(label, i, c, n, now=100.5)
    except RuntimeError:
        passed.append('zero request on ' + mode)
    else:
        raise AssertionError(mode)
desired = dict(life, PhaseIndex=1)
# Independent literal matches visualSemanticsProbeRequest's non-omitempty JSON tags.
echo = dict(case_id=request['case_id'], action='publish', scope='activity', domain='lifetime',
            expected_session_id='owned', catalog='crotas-end', registry=0x24C67333,
            family=16, sensor_name='lifetime', baseline_id=caller.PREFIX, field='/PhaseIndex',
            value=1, setup_state=None, parameters=None, deadline_unix_milli=103500)
row = dict(request=echo, request_sha256='digest', binary_sha256=caller.BINARY,
           source_digest=caller.SOURCE, status='written', result=dict(scope,
           before=life, captured_baseline=life, requested=desired, committed=desired))
caller.validate_terminal(row, request, 'digest', life)
passed.append('exact typed committed receipt accepted after canonical whole-writer status')
inspected_request = caller.build('inspect', now=100)
inspected_echo = dict(echo, case_id=caller.PREFIX + '-inspect', action='inspect',
                     expected_session_id='', field='', value=None, deadline_unix_milli=103000)
caller.validate_terminal(dict(request=inspected_echo, request_sha256='inspect-digest',
    binary_sha256=caller.BINARY, source_digest=caller.SOURCE, **inspection),
    inspected_request, 'inspect-digest')
passed.append('actual Go zero-value receipt echo accepted without changing sparse request bytes')
for mode in ('uncertain', 'rejected', 'wrong-binary', 'wrong-source', 'wrong-request-hash',
             'wrong-session', 'unwritten-state', 'uncontrolled-sibling'):
    r = copy.deepcopy(row)
    if mode in ('uncertain', 'rejected'):
        r['status'] = 'publication_error_state_may_be_uncertain' if mode == 'uncertain' else 'rejected'
    elif mode == 'wrong-binary':
        r['binary_sha256'] = 'foreign'
    elif mode == 'wrong-source':
        r['source_digest'] = 'foreign'
    elif mode == 'wrong-request-hash':
        r['request_sha256'] = 'foreign'
    elif mode == 'wrong-session':
        r['result']['session_id'] = 'foreign'
    elif mode == 'unwritten-state':
        r['result']['committed']['PhaseIndex'] = 0
    else:
        r['result']['committed']['MapBubble'] = 0
    try:
        caller.validate_terminal(r, request, 'digest', life)
    except RuntimeError:
        passed.append('no acceptance or resend on ' + mode)
    else:
        raise AssertionError(mode)
print(json.dumps(dict(status='PASS', count=len(passed), controls=passed,
                      actual_connections_writes_launches=0), indent=2))
