"""Bounded raw index-tree verification without suppressing wwiser's gap."""
from pathlib import Path
import hashlib
import json
import sys
import xml.etree.ElementTree as E

SOURCE = Path('/tmp/d1-story-av-20261022/siege-warmind/source')
ROOT = Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/siege-warmind')
sys.path.insert(0, str(SOURCE / 'tools'))
import wwise_music_semantics as music

raw = (ROOT / 'audio/banks/80cc3c99.bnk').read_bytes()
root = E.fromstring((ROOT / 'music-cue1.xml').read_text())
order, version, objects = music.bank_objects(raw)
trees = []
for node in root.findall('.//list[@name="listLoadedItem"]/object'):
    if node.get('name') != 'CAkMusicSwitchCntr':
        continue
    identity = int(music.field(node, 'ulID').get('value'))
    assert int(music.field(node, 'ulID').get('offset')) == objects[identity]['offset'] + 5
    element = node.find('.//object[@name="AkDecisionTree"]')
    offset = int(music.field(element, 'key').get('offset'))
    size = int(music.field(node, 'uTreeDataSize').get('value'))
    depth = int(music.field(node, 'uTreeDepth').get('value'))
    tree = music.read_tree(raw, order, offset, size, depth)
    # Verify every field the XML did parse against its exact raw tree node.
    by_offset = {v['offset']: v for v in tree['nodes']}
    for xml in element.findall('.//object[@name="Node"]'):
        original = by_offset[int(music.field(xml, 'key').get('offset'))]
        assert int(music.field(xml, 'key').get('value')) == int(original['key'], 16)
        if 'audio_node_id' in original:
            assert int(music.field(xml, 'audioNodeId').get('value')) == int(original['audio_node_id'], 16)
        else:
            child = xml.find("field[@name='children.uIdx']")
            if child is None:
                mistaken = music.field(xml, 'audioNodeId')
                assert int(mistaken.get('value')) == original['child_index'] * 65536 + original['child_count']
                original['parser_internal_node_misclassified_as_audio_id'] = dict(mistaken.attrib)
            else:
                assert int(child.get('value')) == original['child_index']
                assert int(music.field(xml, 'children.uCount').get('value')) == original['child_count']
    tree['object_id'] = music.hex_id(identity)
    tree['game_syncs'] = [dict(group=music.hex_id(int(music.field(x, 'ulGroup').get('value'))),
                              type=int(music.field(x, 'eGroupType').get('value')))
                          for x in node.findall('.//object[@name="AkGameSync"]')]
    tree['original_parser_anomalies'] = [dict(x.attrib) for x in element.iter('skip')]
    for gap in tree['original_parser_anomalies']:
        start, end = int(gap['offset']), int(gap['offset']) + int(gap['size'])
        covered = [v for v in tree['nodes'] if start <= v['offset'] < end]
        assert sum(12 for v in covered) == end - start
        assert all('audio_node_id' in v for v in covered)
        gap['raw_index_verified_leaf_nodes'] = covered
        gap['raw_hex'] = raw[start:end].hex()
    trees.append(tree)
bundle = json.loads((ROOT / 'audio-bundle-decoded-full-text.json').read_text())
joins, unscoped = music.controller_choice_joins(bundle, trees, hashlib.sha256(raw).hexdigest())
report = dict(bank='80cc3c99', bank_sha256=hashlib.sha256(raw).hexdigest(), trees=trees,
              controller_choice_joins=joins, unscoped_candidates=unscoped,
              limits=['Original generic verifier rejects the36-byte XML skip; it was not suppressed.',
                      'Declared raw index/depth independently accounts for all three missing leaf records.',
                      'Outer zero-depth65536 target remains unresolved; primary Play target must separately ground reachability.',
                      'Allowed masks and geometric predicates do not identify server callback or audible onset.'])
(ROOT / 'music-cue1-bounded-verified.json').write_text(json.dumps(report, indent=2) + '\n')
print(json.dumps(dict(trees=len(trees), choices=len(joins))))
