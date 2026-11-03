"""Inspect only the nine previously retained scoreboard definitions; no native I/O."""
import argparse
import hashlib
import json
from pathlib import Path
import struct


def inspect(root):
    prior_path = root / 'definition-rows003.json'
    prior_bytes = prior_path.read_bytes()
    assert hashlib.sha256(prior_bytes).hexdigest() == 'aaa08b3f16952e62263fa58f98648002e8c4ed9edc626895623e4bc592d0e5bb'
    prior = json.loads(prior_bytes)
    assert len(prior) == 9
    rows = []
    for item in prior:
        path = root / 'definitions' / Path(item['file']).name
        raw = path.read_bytes()
        assert len(raw) == item['bytes']
        assert hashlib.sha256(raw).hexdigest() == item['sha256']
        def word(offset):
            return struct.unpack_from('>I', raw, offset)[0]
        count = word(0x28)
        start = 0x3c + word(0x2c)
        assert 11 < count <= 64 and start + count * 20 <= len(raw)
        descriptors = []
        for index in range(count):
            offset = start + index * 20
            descriptor = dict(index=index, label_hash=f'{word(offset):08x}',
                              alternate_hash=f'{word(offset + 4):08x}',
                              auxiliary_hash=f'{word(offset + 8):08x}',
                              format_raw=raw[offset + 12], group_raw=raw[offset + 13])
            assert descriptor == item['rows'][index]
            descriptors.append(descriptor)
        configs = []
        config_count = word(0x18)
        config_start = word(0x1c) + 0x2c
        assert config_count <= 16 and config_start + config_count * 32 <= len(raw)
        for index in range(config_count):
            offset = config_start + index * 32
            column_count = word(offset + 4)
            assert 0 < column_count <= 8
            columns = list(raw[offset + 8:offset + 8 + column_count])
            assert all(column < count for column in columns)
            configs.append(dict(key=f'{word(offset):08x}', columns=columns,
                                offset=offset, raw_hex=raw[offset:offset + 32].hex()))
        slot = descriptors[11]
        matches = [row for row in descriptors if row['label_hash'] == '3ae1f134']
        rows.append(dict(tag=item['tag'], bytes=len(raw), sha256=item['sha256'],
                         descriptor_count=count, slot11=slot,
                         primary_ratio_label_rows=matches, configs=configs,
                         slot11_explicit_config_keys=[r['key'] for r in configs if 11 in r['columns']],
                         slot11_featured_eligible=slot['group_raw'] in (1, 2)))
    eligible = [r['tag'] for r in rows if r['slot11']['label_hash'] == '3ae1f134'
                and (r['slot11_explicit_config_keys'] or r['slot11_featured_eligible'])]
    assert eligible == []
    return dict(id='P05-stat11-cohort1727', kind='finite retained-cohort source check; no runtime or owner edit',
                input=dict(path=str(prior_path), sha256=hashlib.sha256(prior_bytes).hexdigest()),
                rows=rows, compatible_authored_primary_ratio11_display_candidates=eligible,
                conclusion='None of these nine retained definitions supplies an explicit basic-column or featured-group recipient for Primary Weapon Kill Ratio at slot11. Three compatible23-row definitions retain group255 and omit11 from every existing config (one has no config). Six other vectors have different labels at11; five move Primary Weapon Kill Ratio to9, also group255. One34-row config selects11 but its label/format differ. No cross-slot or cross-vector transfer.',
                limits=['Candidate package cohort only; not a census of all installed/UI consumers.',
                        'Definition80aa3d84 has zero config rows; exact native no-match fallback requires separate source qualification.',
                        'No proof that every CUI access path is absent; no no-effect/no-visual or class-exemption claim.',
                        'Current default80aa3d87 native header/known-row equality is inherited only from424, not a new loaded revision read.',
                        'Statistics11 remains inconclusive; no repeat of insensitive default trial and no forcing group255.'])


if __name__ == '__main__':
    parser = argparse.ArgumentParser()
    parser.add_argument('root', type=Path)
    args = parser.parse_args()
    print(json.dumps(inspect(args.root), indent=2))
