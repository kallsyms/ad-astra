"""Reuse P42's actual self/selected/full-own-page qualification for this fixture."""
import hashlib
import json
from pathlib import Path
import sqlite3
import sys
import yaml

ROOT = Path(__file__).resolve().parent.parent
RAM = Path('/dev/shm/d1-solo-wipe109-254')
sys.path.insert(0, str(RAM / 'tools'))
from analyze_bap7b_capture import parse_bap7b_payload


def main():
    profile = yaml.safe_load((RAM / 'client/rpcs3/rpcn.yml').read_text())['NPID']
    binding = json.loads((ROOT / 'server/bindings.json').read_text())
    with sqlite3.connect((ROOT / 'server/working.sqlite').as_uri() + '?mode=ro', uri=True) as db:
        account = db.execute('select id,display_name,parent_key_hex,selected_character_id from accounts where id=?', ('local-account',)).fetchone()
        assert binding['172.31.209.20'] == account[0] and account[1] == profile
        assert account[2] == '4000000007bad13f'
        assert db.execute('select runtime_key_hex from characters where id=?', (account[3],)).fetchone()[0] == '200000000ef35ec8'
    path = ROOT / 'active-traces112/decrypted_bap.jsonl'
    data = path.read_bytes()
    complete = data[:data.rfind(b'\n') + 1]
    rows = [json.loads(line) for line in complete.splitlines()]
    queries, selected, subscriptions, pages = [], [], {}, {}
    for row in rows:
        if row.get('conn_index') != 0:
            continue
        body = bytes.fromhex(row.get('payload_hex', ''))
        frame = row['frame_order']
        if row.get('direction') == 'client_to_server' and row.get('id') == 0x17:
            assert len(body) == 40 and int.from_bytes(body[:2], 'big') == 1
            assert body[4:20].rstrip(b'\0').decode() == profile
            answers = [a for a in rows if a.get('conn_index') == 0 and a.get('id') == 0x18 and a.get('direction') == 'server_to_client' and a.get('context') == row['context']]
            assert len(answers) == 1
            answer = bytes.fromhex(answers[0]['payload_hex'])
            assert len(answer) == 50 and answer[:2] == b'\x00\xc8' and answer[2:42] == body
            assert int.from_bytes(answer[42:], 'big') == 0x4000000007BAD13F
            queries.append({'query_frame': frame, 'answer_frame': answers[0]['frame_order'], 'returned_key': '4000000007bad13f'})
        if row.get('direction') == 'client_to_server' and row.get('id') == 0x0a and body[:2] == b'\x01\xf8':
            assert len(body) == 11 and body[10] == 0 and int.from_bytes(body[2:10], 'big') == 0x200000000EF35EC8
            selected.append(frame)
        if row.get('direction') == 'client_to_server' and row.get('id') == 0x0c and len(body) == 9 and body[0] in (0, 2):
            assert int.from_bytes(body[1:], 'big') == 0x4000000007BAD13F
            subscriptions[body[0]] = frame
        if row.get('direction') == 'server_to_client' and row.get('id') == 0x7b:
            for parent in parse_bap7b_payload(row, body):
                if parent.parent_type in (0, 2) and parent.parent_key == 0x4000000007BAD13F and parent.flags & 1:
                    assert any(child.key == 0x200000000EF35EC8 for child in parent.children)
                    pages[parent.parent_type] = frame
    assert queries and selected and set(subscriptions) == {0, 2} and set(pages) == {0, 2}, 'actual self/selected/own0/2 milestones incomplete'
    result = dict(identity_preflight_passed=True, queries=queries, selected_character_frames=selected,
                  subscriptions=subscriptions, full_own_pages=pages, complete_prefix_sha256=hashlib.sha256(complete).hexdigest(),
                  complete_prefix_bytes=len(complete), account_key='4000000007bad13f', character_key='200000000ef35ec8',
                  names_credentials_or_name_hashes_exported=False)
    output = ROOT / 'evidence/actual-identity112.json'
    with output.open('x') as stream:
        stream.write(json.dumps(result, indent=2) + '\n')
    print(json.dumps(result))


if __name__ == '__main__':
    main()
