#!/usr/bin/env python3
"""Integrate root440 for only SpawnSeed50 and PlacementSource52."""
import copy
import hashlib
import json
from pathlib import Path

BASE = Path('progress_logs/2026-10-26-visual-semantics')
OWNER = BASE / 'actors/inventory.json'
OUT = BASE / 'actors/squad-placement-view006'
REVIEW_ID = 'root-squad-placement-visible134'


def digest(data):
    return hashlib.sha256(data).hexdigest()


def pin(path):
    data = path.read_bytes()
    return {'path': str(path.relative_to(BASE)), 'bytes': len(data), 'sha256': digest(data)}


def main():
    before_bytes = OWNER.read_bytes()
    before = json.loads(before_bytes)
    after = copy.deepcopy(before)
    ledger = BASE / 'inventory/root-result-reviews.jsonl'
    reviews = [(number, json.loads(line))
               for number, line in enumerate(ledger.read_text().splitlines(), 1)
               if json.loads(line).get('review_id') == REVIEW_ID]
    assert len(reviews) == 1
    line, review = reviews[0]
    assert review['status'] == 'verified-observational'
    assert set(review['case_ids']) == {
        'actors::go.bap.SquadSensorState.SpawnSeed',
        'actors::go.bap.SquadSensorState.PlacementSource',
    }
    result_path = OUT / 'result134.json'
    assert pin(result_path)['sha256'] == review['evidence_pins'][0]['sha256']
    result = json.loads(result_path.read_text())
    evidence = [pin(OUT / name) for name in (
        'result134.json', 'native-visual129.json', 'analyze_actual133.py',
        'closed130.json', 'archive132.json')]
    accepted_scopes = {
        50: ('For donor27 in the exact Current152 authored Dreg category, fixed seeds0/2 '
             'select distinct first sampled full-owned positions under fresh generations3/4. '
             'Later original images show the attributed allocated Dreg in both legs. '
             'This supports the bounded seed-selection role in that actual ordered eligible list.'),
        52: ('For the exact Current152 authored Dreg category and seed0, native-null versus '
             'PlacementSource27 selects distinct first sampled full-owned positions under fresh '
             'generations2/3. Later original images show the attributed allocated Dreg in each '
             'leg. This supports the bounded authored placement-donor role.'),
    }
    for index, scope in accepted_scopes.items():
        original = before['fields'][index]
        row = after['fields'][index]
        assert original['id'] in {case.removeprefix('actors::') for case in review['case_ids']}
        assert original['native_visual_status'] == 'not_run_current_task'
        row['prior_assessment_before_root440'] = copy.deepcopy(original)
        row['native_visual_status'] = 'verified-observational'
        row['coordinator_status'] = 'verified-observational'
        row['result'] = 'verified-observational'
        row['coordinator_review_id'] = REVIEW_ID
        row['current_trial_status'] = 'root_accepted_scoped'
        row['latest_evidence'] = 'squad-placement-view006/result134.json'
        row['accepted_scope'] = scope
        row['current_trial_limit'] = (
            'Fresh allocation generations and common demand0→1 accompany the contrast. '
            'First positions are sampled125–206ms after writes; attributed rendered-member '
            'images occur later after AI movement and per-leg camera assists. No immediate '
            'relocation, fixed-camera or isolated renderer C, arbitrary seeds/categories, '
            'CandidateSet or initial74 transfer. Captured semantic authority restored at '
            'generation5; first restore sample has1 member, not a settled original5 cohort.')
        row['canonical_result_link'] = {
            'canonical_case_id': 'actors::' + original['id'],
            'review_id': REVIEW_ID,
            'root_result_review': f'inventory/root-result-reviews.jsonl:{line}',
            'grade': 'verified-observational',
            'verified_scope': scope,
            'covered_source_ids': [original['ast_id']],
            'not_claimed': copy.deepcopy(review['not_claimed']),
            'evidence': [entry['path'] for entry in evidence],
            'evidence_pins': evidence,
            'selected_original_pins': result['selected_original_pins'],
            'raw_video_pin': {'host': 'a7950x', **result['video']},
            'raw_restore_locator': json.loads((OUT / 'archive132.json').read_text()),
            'new_visual_experiments': 0,
            'integration_kind': 'Exact root440 owner integration; shared already-sealed006 only',
        }
    changed = [index for index, (old, new) in
               enumerate(zip(before['fields'], after['fields'])) if old != new]
    assert changed == [50, 52]
    assert len(before['fields']) == len(after['fields'])
    assert {key: value for key, value in before.items() if key != 'fields'} == {
        key: value for key, value in after.items() if key != 'fields'}
    assert OWNER.read_bytes() == before_bytes, 'concurrent owner edit'
    after_bytes = (json.dumps(after, indent=2) + '\n').encode()
    OWNER.write_bytes(after_bytes)
    receipt = {
        'id': 'actor-placement-root440-owner-integration137',
        'root_review_id': REVIEW_ID,
        'owner': str(OWNER.relative_to(BASE)),
        'before_sha256': digest(before_bytes),
        'after_sha256': digest(after_bytes),
        'changed_field_indices': changed,
        'complete_prior_rows_preserved_in_owner': True,
        'all_siblings_top_sections_counts_enums_and_ids_held': True,
        'runtime_registry_source_or_other_owner_edits': False,
        'evidence': evidence,
    }
    receipt_path = OUT / 'owner-integration137.json'
    assert not receipt_path.exists()
    receipt_path.write_text(json.dumps(receipt, indent=2) + '\n')
    print(json.dumps({'receipt': str(receipt_path), 'sha256': digest(receipt_path.read_bytes()),
                      'changed_rows': changed, 'owner_sha256': digest(after_bytes)}))


if __name__ == '__main__':
    main()
