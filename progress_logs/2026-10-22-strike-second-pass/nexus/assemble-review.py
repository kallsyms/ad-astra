#!/usr/bin/env python3
from collections import Counter
import gzip
import json
from pathlib import Path

out = Path(__file__).resolve().parent
census = json.load(gzip.open(out / 'source-census.json.gz', 'rt'))
unique = {(r['key'], r['variant'], r['index']): r for r in census['rows']}
local = [r for r in unique.values() if r['variant'] == 5 and r['key'] == '0a302429']
review = dict(
    scope='ordinary Director306/scenario80fe00bf, maps5/7/15/27 state0',
    source_census='source-census.json.gz',
    source_unique_families=dict(Counter(str(r['variant']) for r in unique.values())),
    mission_unique_families=dict(Counter(str(r['variant']) for r in unique.values() if r['scope'] == 'mission')),
    local_objective_sequences=[dict(key=f"{r['key']}:5:{r['index']}", name=r['name'],
        resources=sorted({b['sequence_resource'] for b in r['bindings']})) for r in local],
    family_absence_scope='No F6/F11/F40 in complete source-rostered selected scene scope; other scenarios remain separate.',
    fixed_actor_inventory=[dict(key=f"{r['key']}:2:{r['index']}", name=r['name'], bindings=r['bindings'])
        for r in unique.values() if r['variant'] == 2],
    new_visual_coverage=[
        dict(recording='ZkvKLTZVClw', samples=list(range(300, 381, 5)), observations=[
            '300–315 cave/Goblin context;320–325 high overlook while boss platform empty.',
            '330–345 arena Minotaurs and lower-route combat;350 Ghost icon;355–365 Sekrion descent;370 named Sekrion.'],
            limit='Sampled frames and camera gaps; no full kill count or native allocation time inferred.'),
        dict(recording='gzdev_Cok2g', samples=list(range(490, 621, 10)) + list(range(630, 781, 5)), observations=[
            '490 approach;500–540 cave/Goblin context;550 ledge/Find the Nexus and overlook subtitle.',
            '580 downward travel;600–630 still Minotaurs;635–640 empty center;645 descending Sekrion;655 named Sekrion.',
            '670–690 Guardian Down;695 revived play;no full checkpoint reset established.'],
            correction='Prior report says Sekrion ongoing by600. New dense frames establish visible release635–645. Preserve old history and this correction.',
            limit='Older2014 voice/revision; missing camera view cannot prove absent allocation.')],
    music_decision='Retain earned guard→boss mask2 and second-support mask4. Reveal context corroborates order, not exact two vitality thresholds or earlier mask4 motifs.',
    vo_decision='Preserve7 current earned cues. All12 local objective sequences have null resourceffffffff. Dialogue3 is Great work; unmatched primary/one-landmark older candidate does not settle a new end event. Its mode1/4.976s action and existing cue4/14.277s expose a simultaneous-output sequencing conflict.',
    guides=[
        dict(url='https://www.destinypedia.com/The_Nexus/Walkthrough', retrieved='2026-10-22', finding='Three Servitors;two spawn together;upper Vandals after;ledge Minotaur repeats;no exact reinforcement thresholds.'),
        dict(url='https://www.gamerguides.com/destiny/guide/walkthrough/venus/the-nexus', retrieved='2026-10-22', finding='First Servitor then two;upper/cave and arena-guard order;no wire identities or numeric quotas.'),
        dict(url='https://primagames.com/eguides/destiny-signature-series-strategy-guide/venus/strike-the-nexus', retrieved='2026-10-22', finding='Official2014 guide describes sequential Servitors, conflicting with two other guides/current policy. No change without discriminating installed-era recording.')],
    limits=['Source alternatives, desired demand, allocated membership, visible enemies, consumed quota, actual deaths and gate proof remain separate.',
            'No all-map activation or candidate-array→count inference.',
            'Prior native upper counts4/1/1/1/3 and4real kills are bounded; cave native/reentry remains unvalidated.'])
(out / 'source-and-video-review.json').write_text(json.dumps(review, indent=2) + '\n')
