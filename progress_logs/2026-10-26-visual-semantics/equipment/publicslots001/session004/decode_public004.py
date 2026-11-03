#!/usr/bin/env python3
"""Minimize actual capacity packets/native reads; never export peer credentials."""
import copy
import hashlib
import importlib.util
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[5]
OWN = Path(__file__).resolve().parent
sys.path.insert(0, str(REPO / 'tools'))
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient

prior = REPO / 'progress_logs/2026-10-26-visual-semantics/equipment/privacy-review001/decode_retained_privacy.py'
spec = importlib.util.spec_from_file_location('privacy', prior)
privacy = importlib.util.module_from_spec(spec)
spec.loader.exec_module(privacy)


def sha(blob):
    return hashlib.sha256(blob).hexdigest()


def metadata(row):
    return {key: row[key] for key in ('conn_index', 'frame_order', 'context', 'frame_ts')}


def main():
    trace = REPO / '.d1/runlogs/publicslots001/session004/trace-snapshot004.jsonl'
    rows = [json.loads(line) for line in trace.read_text().splitlines()]
    image = ElfImageClient(REPO / '.d1/ps3-capture/EBOOT.1.24.ca.elf', 0x10000)
    assert sha(image.data) == 'c0961b9227e6a5472ed92e2fc14b4563e2bc5aa23e2da33984010e7fba4328e8'
    decoder = NativeSchemaReader(image)
    roles = json.loads((OWN / 'identity-pair-preflight004.json').read_text())['roles']
    connections = {x['role']: x['connection_index'] for x in roles}
    phases = []
    bodies = []
    for phase, expected in [('A', 5), ('B', 0), ('A2', 5)]:
        receipt = json.loads((OWN / ('phase-' + phase + '004.json')).read_text())
        record = receipt['result']
        assert record['status'] == 'written' and record['result']['whole_write_completed']
        payload = bytes.fromhex(record['result']['payload_hex'])
        actual = [row for row in rows if row.get('conn_index') == connections['observer'] and row.get('id') == 0x7b and
                  row.get('direction') == 'server_to_client' and row.get('payload_hex') == payload.hex()]
        assert len(actual) == 1
        parents = privacy.parse_bap7b_payload(actual[0], payload)
        assert len(parents) == 1
        parent = parents[0]
        assert parent.parent_type == 2 and parent.parent_key == 0x4000000007bad13f
        children = []
        for index, child in enumerate(parent.children):
            entry = {'index': index, 'token': f'{child.token:08x}', 'key': f'{child.key:016x}',
                     'bytes': len(child.payload), 'sha256': sha(child.payload)}
            if child.token == 0xe274e8af:
                reader = privacy.Reader(child.payload)
                fields = decoder.read(reader, 0x80801810)
                entry['public'] = privacy.public_state(fields[4]['value'])
                entry['consumed_bits'] = reader.nbit
                if index == len(parent.children) - 1:
                    assert entry['public']['policy'] == {
                        'PublicSlots': expected, 'FriendSlots': 5, 'Privacy': 0,
                        'Privacy_wire_code': 1, 'BlockingFlags': 0}
                    assert len(child.payload) == 9 and reader.nbit == 72
                    entry['body_hex'] = child.payload.hex()
            children.append(entry)
        bodies.append([child.payload for child in parent.children])
        phases.append({'phase': phase, 'expected_public_slots': expected,
                       'actual_frame': metadata(actual[0]), 'envelope_bytes': len(payload),
                       'envelope_sha256': sha(payload), 'parent_sequence': parent.sequence,
                       'parent_flags': parent.flags, 'children': children,
                       'whole_write_completed': True})
    assert bodies[0][:-1] == bodies[1][:-1] == bodies[2][:-1]
    assert bodies[0][-1] == bodies[2][-1]
    bits = privacy.changed_bits(bodies[0][-1], bodies[1][-1])
    assert bits == [11, 13]
    native = []
    native_rows = []
    lineage = []
    selectors = []
    originals = []
    scopes = []
    for label, value in [('A',5),('B',0),('A2',5)]:
        receipt = json.loads((OWN / ('native-' + label + '004.json')).read_text())
        row = bytes.fromhex(receipt['native']['row_hex'])
        assert receipt['status'] == 'observed' and row[0x20:0x24] == bytes([value,5,0,0])
        assert receipt['pid'] == 55 and receipt['start_ticks'] == 499966251
        native_rows.append(row)
        n = receipt['native']
        lineage.append({key:n[key] for key in ['manager','descriptor','rows','stride','count','target_index','row','target_key','keys_sha256']})
        native.append({'phase':label,'pid':receipt['pid'],'start_ticks':receipt['start_ticks'],
                       'row':f"{n['row']:08x}",'target_key':n['target_key'],'row_hex':row.hex(),
                       'native_policy_bytes_at_0x20':list(row[0x20:0x24]),'activity_raw':n['activity_raw'],
                       'level':n['level_raw'],'light':n['light_raw'],'started':receipt['started'],
                       'finished':receipt['finished'],'guest_read_bytes':receipt['guest_read_bytes'],
                       'source_fixture_sha256':receipt['source_fixture_sha256']})
        sample = json.loads((OWN / ('selector-' + label + '004.json')).read_text())
        assert sample['source_process_guards_passed'] and sample['pid']==55 and sample['process_start_ticks']=='499966251'
        selection=[]
        for snap in sample['snapshots']:
            banks={bank['domain']:bank for bank in snap['banks'] if bank['selected']}
            assert banks[0]['mode']==6 and banks[0]['incoming_count_local_only_case']==1
            assert banks[1]['mode']==0 and banks[1]['session_guard']==0xffffffff
            selection.append({'manager':snap['manager'],'selectors':snap['initial_selectors'],
                              'domain0':banks[0],'domain1':banks[1]})
        selectors.append({'phase':label,'source_process_guards_passed':True,'snapshots':selection})
        phase=json.loads((OWN / ('phase-' + label + '004.json')).read_text())
        scopes.append(phase['result']['result']['scope'])
        originals.append({'phase':label,**phase['after_write']['screenshot']})
        assert receipt['finished'] <= phase['after_write']['screenshot']['start_unix']
    assert lineage[0] == lineage[1] == lineage[2]
    assert native_rows[0] == native_rows[2]
    assert [i for i,(a,b) in enumerate(zip(native_rows[0],native_rows[1])) if a!=b] == [0x20]
    assert scopes[0] == scopes[1] == scopes[2]
    assert scopes[0]['subject_current']['Index']==24 and scopes[0]['observer_activity']==''
    assert scopes[0]['observer_selection']=={'ActivityHash':0,'ActivityType':0}
    reports = []
    report_blobs = []
    for phase in phases:
        candidates = [row for row in rows if row.get('conn_index') == connections['subject'] and row.get('id') == 0xa and
                      row.get('direction') == 'client_to_server' and row.get('payload_hex', '').startswith('02be') and
                      row['frame_ts'] <= phase['actual_frame']['frame_ts']]
        row = candidates[-1]
        blob = bytes.fromhex(row['payload_hex'])
        reader = privacy.Reader(blob[2:])
        fields = decoder.read(reader, 0x8080193c)
        network = fields[1]['value']
        members = [element[0]['value'] for element in network[1]['value'][0]['value']]
        occupied = [{'slot': index, 'account_key': f"{member[0]['value']:016x}",
                     'flags_wire_code': member[3]['value']}
                    for index, member in enumerate(members) if member[0]['present'] and member[0]['value']]
        policy = privacy.public_state(network[0]['value'])
        assert policy['policy']['PublicSlots'] == 5 and policy['policy']['FriendSlots'] == 5
        assert policy['policy']['Privacy'] == 0 and policy['policy']['BlockingFlags'] == 0
        assert len(occupied) == 1 and occupied[0]['account_key'] == '4000000007bad13f'
        reports.append({'phase': phase['phase'], 'actual_frame': metadata(row),
                        'full_envelope_bytes': len(blob), 'full_envelope_sha256': sha(blob),
                        'public': policy, 'occupied_fireteam': occupied,
                        'raw_peer_credentials_exported': False})
        report_blobs.append(blob)
    result = {'source_elf_sha256': sha(image.data), 'snapshot_raw_trace_sha256': sha(trace.read_bytes()),
              'phases': phases, 'only_final_child_changes': True,
              'final_join_changed_bits_msb_first': bits,
              'all_other_child_bytes_equal': True, 'restored_join_bytes_equal_A': True,
              'native_target_observations': native, 'subject_native_participation_reports': reports,
              'full_subject_reports_equal_across_phases': report_blobs[0] == report_blobs[1] == report_blobs[2],
              'limits': ['Parent sequence/context naturally advance; field comparison concerns child bodies.',
                         'Default capacity selection is source-proven by actual observer domain1 mode0/guardFFFFFFFF; no contact-pointer or imported-comparator sample is claimed.',
                         'No Join action or admission-policy mutation occurred. Temporary ordinary friendship was established before this contrast and removed afterward.']}
    result.update({
        'id':'equipment.publicslots.default_branch.runtime004',
        'case_id':'presentation::JoinPolicy.PublicSlots',
        'source_id':'sym_8e45cc98f7ea2c169be7c575',
        'result':'verified-causal',
        'visible_sequence':['Join enabled','Join grey; Not Enough Space on Fireteam','Join enabled; refusal removed'],
        'values':[5,0,5],
        'server_scope':scopes[0],
        'native_lineage_equal':True,
        'complete_native_A2_equals_A':True,
        'only_native_changed_byte_offset':32,
        'native_default_selector_and_incoming':selectors,
        'originals':originals,
        'presence_label':'Literal In Orbit throughout; target received compact activity_raw1. Subject physical Tower/Current24 is independently established by actual C03/scope guard and ordinary world view; observer remains Orbit with no selected activity/admission.',
        'server_binary_sha256':'3ef6a00128ceb3b63cd9848d832bcc8dcc87575f744c1bc234cfdd310d470f8c',
        'RPCS3_binary_sha256':'fe2b034f1315a1bb62523b91cf4f9fd8d81fdee1e04b03eca78029840087a12a',
        'boot_patch_manifest':'progress_logs/patch_manifests/rpcs3/EBOOT.1.24.signon8443.signedmanifest.elf.patches.json',
        'friendship_cleanup':json.loads((OWN / 'temporary-friend-cleanup003.json').read_text()),
        'subject_continues_for_inventory_categories':True,
        'prior_same_session_inconclusive_preserved':'equipment/publicslots001/result001.json',
        'scope_limits':['Exact5/0 contrast with one incoming player, SessionMemberSlots5 (frozen FriendSlots), Privacy0 and flags0 held. No other value/threshold/alias or admission success is promoted.','Legitimate friend contact across separate sessions; source default selection depends on native session mode, not RPCN friendship.','Static private source guard is a fresh serving lifetime; no same-lifetime continuation from runtime001/002/003 or hotpatch is claimed.'],
        'no_inventory_integration_before_root_acceptance':True,
    })
    assert result['friendship_cleanup']['server_reply_success']
    output = OWN / 'result004.json'
    assert not output.exists()
    output.write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps({'output':str(output),'sha256':sha(output.read_bytes()),
                      'actual_frames':[x['actual_frame']['frame_order'] for x in phases],
                      'wire_bits':bits,'native_A2_restored':True,'subject_reports_equal':result['full_subject_reports_equal_across_phases']}))


if __name__=='__main__':
    main()
