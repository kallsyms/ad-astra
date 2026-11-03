#!/usr/bin/env python3
"""Finite trace130 admission/membership join; export safe keys and booleans only."""
import hashlib
import json
from pathlib import Path
import sys
import time

sys.path.insert(0, '/tmp/d1-visual-semantics-20261026/source/tools')
from verify_bubble_roundtrip import Bits

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/name160-resource6-047/evidence/server')


def meta(row):
    return {k: row[k] for k in ('frame_order', 'frame_ts', 'context')}


def profile(bits):
    for width in (4, 1024, 64, 64, 64, 64, 32, 32, 64):
        if bits.u(1):
            bits.u(width)


def reference(bits):
    if not bits.u(1):
        return None
    out = dict(ordinal=bits.u(10) - 1, hash=bits.u(32),
               index=bits.u(32) - 0x80000000,
               kind=bits.u(2) - 1, mode=bits.u(2) - 1)
    if bits.u(1):
        bits.u(8)
    if bits.u(1):
        bits.u(8)
        bits.u(2)
        count = bits.u(8)
        assert count <= 128
        bits.u(count * 8 + 64)
    return out


def world(bits):
    out = {}
    if bits.u(1):
        profile(bits)
    if bits.u(1):
        for key in ('current', 'requested'):
            value = reference(bits)
            if value is not None:
                out[key] = value
        for key, width, bias in (('flags', 8, 0), ('other_flags', 8, 0), ('state', 3, 1)):
            if bits.u(1):
                out[key] = bits.u(width) - bias
    for width in (43, 85):
        if bits.u(1):
            bits.u(width)
    return out


def member(bits):
    out = dict(index=bits.u(32) - 0x80000000, kind=bits.u(2) - 1,
               flags=bits.u(8), owner=bits.u(2) - 1,
               group=bits.u(5) - 1, ready=bool(bits.u(1)),
               count=bits.u(20), status=bits.u(8), counter=bits.u(20))
    out['group_states'] = [bits.u(8) for _ in range(20)]
    count = bits.u(8)
    assert count <= 128
    bits.u(count * 8 + 64)
    return out


def finish(bits):
    remaining = len(bits.data) * 8 - bits.pos
    assert 0 <= remaining <= 7 and bits.u(remaining) == 0


def membership(body):
    bits = Bits(body)
    assert bits.u(1) == 1
    out = dict(revision=bits.u(32), groups=bits.u(32), slots={})
    for index in range(20):
        slot = {}
        if bits.u(1):
            identity = bits.u(320).to_bytes(40, 'big')
            slot.update(account_key=identity[16:24].hex(), character_key=identity[24:32].hex())
        if bits.u(1):
            slot['authority'] = world(bits)
        if bits.u(1):
            slot['disconnect'] = bits.u(4) - 1
        if slot:
            out['slots'][str(index)] = slot
    if bits.u(1):
        out['members'] = [member(bits) for _ in range(40)]
        bits.u(96)
        if bits.u(1):
            bits.u(64)
    out['masks'] = [bits.u(20) if bits.u(1) else None for _ in range(3)]
    finish(bits)
    return out


def main():
    raw = (ROOT / 'trace130/decrypted_bap.jsonl').read_bytes()
    raw = raw[:raw.rfind(b'\n') + 1]
    rows = [json.loads(line) for line in raw.splitlines()]
    out = dict(id='P27-tower-admission-independent150', time_unix=time.time(),
               supersedes='148 used incorrect C08 offsets; 149 used C08 token offsets on C09. Originals preserved; neither false token comparison is server evidence.',
               prefix_bytes=len(raw), prefix_sha256=hashlib.sha256(raw).hexdigest(),
               connections={}, no_names_or_tokens_exported=True)
    for conn in (2, 3):
        selected = [r for r in rows if r.get('conn_index') == conn and r.get('kind') == 'bap_frame']
        result = dict(joins=[], admissions=[], current_reports=[], membership_frames=[])
        slots, members, masks = {}, [], [None] * 3
        service_token = None
        for row in selected:
            payload = bytes.fromhex(row.get('payload_hex', ''))
            if row['id'] == 7 and row['direction'] == 'server_to_client':
                assert len(payload) == 139 and payload[:2] == bytes.fromhex('00c8')
                service_token = payload[3:11]
                result['service_reply'] = meta(row)
            if row['id'] not in (8, 9):
                continue
            request = row['id'] == 8
            offset = 21 if request else 17
            assert len(payload) >= offset and int.from_bytes(payload[13:17], 'big') == len(payload) - offset
            token = payload[:8] if request else payload[1:9]
            kind, body = int.from_bytes(payload[9:13], 'big'), payload[offset:]
            if request and kind == 3:
                assert len(body) >= 52
                identity = body[12:52]
                result['joins'].append(dict(meta(row), account_key=identity[16:24].hex(),
                    character_key=identity[24:32].hex(), outer_inner_token_equal=token == body[4:12],
                    token_matches_latest_S07=token == service_token))
            elif not request and kind == 4:
                bits = Bits(body)
                bits.u(32 + 64 + 320)
                profile(bits)
                bits.u(1 + 17 + 32 + 16)
                status = bits.u(3) - 1
                result['admissions'].append(dict(meta(row), result=status,
                    token_matches_latest_S07=token == service_token))
            elif request and kind == 0x15:
                bits = Bits(body)
                assert bits.u(1) == 1
                value = world(bits)
                if 'current' in value:
                    result['current_reports'].append(dict(meta(row), current=value['current']))
            elif not request and kind == 0x0b:
                value = membership(body)
                for index, slot in value['slots'].items():
                    old = slots.setdefault(index, {})
                    for key, child in slot.items():
                        if key == 'authority':
                            old.setdefault(key, {}).update(child)
                        else:
                            old[key] = child
                if 'members' in value:
                    members = value['members']
                masks = [new if new is not None else old for new, old in zip(value['masks'], masks)]
                result['membership_frames'].append(dict(meta(row), revision=value['revision'],
                    groups=value['groups'], complete_schema=True))
        result['latest_roster'] = {index: value for index, value in slots.items()
            if value.get('account_key', '0' * 16) != '0' * 16}
        result['latest_members_current24'] = [dict(member_index=i, **v) for i, v in enumerate(members) if v['index'] == 24]
        result['latest_masks'] = masks
        result['last_client_frame'] = next((meta(r) for r in reversed(selected) if r['direction'] == 'client_to_server'), None)
        out['connections'][str(conn)] = result
    destination = ROOT / 'tower-admission-independent150.json'
    destination.write_text(json.dumps(out, indent=2) + '\n')
    print(json.dumps(out))


if __name__ == '__main__':
    main()
