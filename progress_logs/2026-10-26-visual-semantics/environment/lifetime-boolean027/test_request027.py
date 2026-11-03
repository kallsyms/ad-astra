"""Both Boolean branches, source freshness and actual Go-shaped whole receipts."""
import copy
import json
import request027 as caller

life = dict(Phase=3, PhaseIndex=0, PhaseHash=0x904F3E56, MapBubble=2,
            SpawnOverrideSlice=-1, SpawnPointName=0x811C9DC5, Parameters=None)
scope = dict(catalog='crotas-end', current={'Index': 16}, character_key='2000000011f35ec8',
             session_id='owned', selection={'ActivityHash': 0x6D7CC3BC}, generation=7, occurrence=1, epoch=0)
passed = []
for leg in ('A', 'B'):
    inspection = dict(status='observed', result=dict(scope, states={'24c67333:16:3': life}))
    capture = dict(status='observed', result=dict(scope, baseline=life))
    sample = dict(avatar_word='old-avatar', block_predicate={'value': False},
                  effective_key={'typed_boolean': True, 'true': True}, completed_unix=100)
    native = dict(status='sampled', lifetime=dict(Phase=3, PhaseIndex=0, PhaseHash='904f3e56',
        parameters={'count': 0, 'entries': []}), eligibility_before=copy.deepcopy(sample),
        eligibility_after=copy.deepcopy(sample))
    stage = caller.build('parameters', leg, inspection, capture, native, now=100.5)
    assert stage['field'] == '/Parameters' and stage['value'] == caller.expected_parameters(leg)
    assert stage['deadline_unix_milli'] == 103500
    stage_echo = dict(case_id='ENV-BOOLEAN027-' + leg + '-parameters', action='publish',
        scope='activity', domain='lifetime', expected_session_id='owned', catalog='crotas-end',
        registry=0x24C67333, family=16, sensor_name='lifetime', baseline_id='ENV-BOOLEAN027-' + leg + '-parameter',
        field='/Parameters', value=[dict(Key=0x6FE14F01, Value=dict(Boolean=leg == 'B'))],
        setup_state=None, parameters=None, deadline_unix_milli=103500)
    stage_receipt = dict(request=stage_echo, request_sha256='stage-digest',
        binary_sha256=caller.prior.BINARY, source_digest=caller.prior.SOURCE,
        status='written', result=dict(scope, before=life, captured_baseline=life,
        requested=dict(life, Parameters=stage['value']), committed=dict(life, Parameters=stage['value'])))
    caller.validate(stage_receipt, stage, 'stage-digest', life)
    passed.append(leg + ': explicit Boolean whole-stage receipt with Go null fields')
    staged_life = dict(life, Parameters=stage['value'])
    inspection = dict(status='observed', result=dict(scope, states={'24c67333:16:3': staged_life}))
    capture = dict(status='observed', result=dict(scope, baseline=staged_life))
    for name in ('eligibility_before', 'eligibility_after'):
        native[name]['avatar_word'] = 'ffffffff'
        native[name]['effective_key']['true'] = leg == 'B'
    native['lifetime']['parameters'] = dict(count=1, entries=[dict(key='6fe14f01', type='80800004', boolean=leg == 'B')])
    request = caller.build('publish', leg, inspection, capture, native, now=100.5)
    assert request['field'] == '/PhaseIndex' and request['value'] == 1
    desired = dict(staged_life, PhaseIndex=1)
    # Literal native Go zero fields; do not mirror caller echo implementation.
    echo = dict(case_id='ENV-BOOLEAN027-' + leg + '-publish', action='publish', scope='activity',
        domain='lifetime', expected_session_id='owned', catalog='crotas-end', registry=0x24C67333,
        family=16, sensor_name='lifetime', baseline_id='ENV-BOOLEAN027-' + leg + '-index',
        field='/PhaseIndex', value=1, setup_state=None, parameters=None, deadline_unix_milli=103500)
    receipt = dict(request=echo, request_sha256='digest', binary_sha256=caller.prior.BINARY,
        source_digest=caller.prior.SOURCE, status='written', result=dict(scope,
        before=staged_life, captured_baseline=staged_life, requested=desired, committed=desired))
    caller.validate(receipt, request, 'digest', staged_life)
    passed.append(leg + ': separate Boolean stage and index request, actual Go echo/all siblings')
    for mode in ('wrong-map-value', 'wrong-map-type', 'live-avatar', 'blocked', 'stale',
                 'wrong-native-index', 'wrong-entry-value', 'wrong-entry-key', 'changed-session'):
        i, c, n = copy.deepcopy((inspection, capture, native))
        if mode == 'wrong-map-value': n['eligibility_after']['effective_key']['true'] = leg != 'B'
        elif mode == 'wrong-map-type': n['eligibility_after']['effective_key']['typed_boolean'] = False
        elif mode == 'live-avatar': n['eligibility_after']['avatar_word'] = 'live'
        elif mode == 'blocked': n['eligibility_after']['block_predicate']['value'] = True
        elif mode == 'stale': n['eligibility_after']['completed_unix'] = 97
        elif mode == 'wrong-native-index': n['lifetime']['PhaseIndex'] = 1
        elif mode == 'wrong-entry-value': n['lifetime']['parameters']['entries'][0]['boolean'] = leg != 'B'
        elif mode == 'wrong-entry-key': n['lifetime']['parameters']['entries'][0]['key'] = 'foreign'
        else: c['result']['session_id'] = 'foreign'
        try: caller.build('publish', leg, i, c, n, now=100.5)
        except RuntimeError: passed.append(leg + ': zero request on ' + mode)
        else: raise AssertionError((leg, mode))
    for mode in ('uncertain', 'wrong-source', 'sibling-change', 'wrong-echo'):
        row = copy.deepcopy(receipt)
        if mode == 'uncertain': row['status'] = 'publication_error_state_may_be_uncertain'
        elif mode == 'wrong-source': row['source_digest'] = 'foreign'
        elif mode == 'wrong-echo': row['request']['parameters'] = {}
        else: row['result']['committed']['Parameters'][0]['Value']['Boolean'] = leg != 'B'
        try: caller.validate(row, request, 'digest', staged_life)
        except RuntimeError: passed.append(leg + ': no acceptance/resend on ' + mode)
        else: raise AssertionError((leg, mode))
print(json.dumps(dict(status='PASS', count=len(passed), controls=passed, actual_connections_writes_launches=0), indent=2))
