#!/usr/bin/env python3
"""Verify the intro's live pickup cue, item publication, and persisted equip.

This checks acquisition only. A screenshot/ammo check after a real fire input
is still required to establish usability; event 2280 alone is not shot proof.
"""
import argparse
import json
from pathlib import Path
import sqlite3

from analyze_bap7b_capture import parse_bap7b_payload
from analyze_story_sensors import frames
from verify_bubble_roundtrip import Bits

WEAPON_KEY = 0x60000019D4579372
CHARACTER_KEY = 0x200000000EF35EC8


def pickup_incident(data, character_key=CHARACTER_KEY):
    try:
        b = Bits(data)
        if b.u(5) != 1 or b.u(12) != 2665 or b.u(1) or b.u(9) != 49:
            return False
        payload = b.u(49*8).to_bytes(49, 'big')
        left = len(data)*8-b.pos
        if left > 7 or b.u(left):
            return False
        r = Bits(payload)
        r.u(35)
        character = r.u(64)
        r.u(303-r.pos)
        sensor = (r.u(32), r.u(7)-1, r.u(16)-32768)
        return character == character_key and sensor == (0x992bb471, 29, 35)
    except ValueError:
        return False


def evidence(trace, database=None):
    weapon_key, character_key, item_id = WEAPON_KEY, CHARACTER_KEY, f'{WEAPON_KEY:016x}'
    if database is not None:
        with sqlite3.connect(database.resolve().as_uri()+'?mode=ro', uri=True) as db:
            candidates = db.execute(
                "SELECT i.id,i.runtime_key_hex,c.runtime_key_hex FROM items i "
                "JOIN characters c ON c.id=i.character_id "
                "JOIN character_equipment e ON e.item_id=i.id AND e.character_id=c.id "
                "WHERE i.public_hash=? AND e.bucket='primary'", (0x1cba8a98,)).fetchall()
        if len(candidates) != 1:
            return dict(pickup_incidents=[], weapon_publications=[], grant_verified=False,
                        usability_verified=False, error='expected one equipped Khvostov in this isolated run DB')
        item_id, weapon_hex, character_hex = candidates[0]
        weapon_key, character_key = int(weapon_hex, 16), int(character_hex, 16)
    cues, publications = [], []
    for connection, row in frames(trace):
        p = bytes.fromhex(row['payload_hex'])
        stamp = dict(frame=row['frame_order'], time=row['frame_ts'], connection=connection)
        if row['id'] == 8 and p[9:13] == bytes.fromhex('00000012') and pickup_incident(p[21:], character_key):
            cues.append(stamp)
        if row['id'] == 0x7b:
            for parent in parse_bap7b_payload(row, p):
                for child in parent.children:
                    if parent.parent_type == 4 and child.token == 0x0eb6ac38 and child.key == weapon_key:
                        publications.append({**stamp, 'body_bytes': len(child.payload)})
    result = dict(pickup_incidents=cues, weapon_publications=publications,
                  grant_verified=False, usability_verified=False)
    if not cues or not publications:
        result['error'] = 'pickup cue or item publication missing'
        return result
    if min(x['time'] for x in publications) < min(x['time'] for x in cues):
        result['error'] = 'weapon was already published before this pickup'
        return result
    if database is not None:
        with sqlite3.connect(database.resolve().as_uri()+'?mode=ro', uri=True) as db:
            item = db.execute('SELECT character_id,container,bucket,public_hash FROM items WHERE runtime_key_hex=?', (f'{weapon_key:016x}',)).fetchone()
            equipped = db.execute('SELECT character_id,bucket,item_id FROM character_equipment WHERE item_id=?', (item_id,)).fetchall()
        result.update(item=item, equipment=equipped, weapon_key=f"{weapon_key:016x}", character_key=f"{character_key:016x}")
        if not item or item[1:3] != ('equipped', 'primary') or item[3] != 0x1cba8a98 or (item[0], 'primary', item_id) not in equipped:
            result['error'] = 'Khvostov is not persisted as the equipped primary'
            return result
    result['grant_verified'] = True
    return result


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--trace', required=True, type=Path)
    p.add_argument('--db', type=Path)
    p.add_argument('--output', type=Path)
    a = p.parse_args()
    result = evidence(a.trace, a.db)
    text = json.dumps(result, indent=2)+'\n'
    if a.output:
        a.output.write_text(text)
    print(text, end='')
    return 0 if result['grant_verified'] else 1


if __name__ == '__main__':
    raise SystemExit(main())
