"""Account for every independently authored F1/F2 row in the five-strike lane.

Inputs stay ignored; output preserves compact source identities and all rows.
Unprobed shared-world rows and unresolved normal-mode membership are never zero.
"""
import argparse
import csv
import hashlib
import json
from collections import Counter
from pathlib import Path

ACTIVITIES = {'devils-lair':299, 'will-of-crota':300, 'fallen-saber':285,
              'shadow-thief':305, 'blighted-chalice':335}

def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()

def main():
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--input',type=Path,required=True)
    parser.add_argument('--output',type=Path,required=True)
    args=parser.parse_args()
    sources=json.loads((args.input/'rosters.json').read_text())
    runtime=json.loads((args.input/'runtime.json').read_text())
    lair=json.loads((args.input/'devils-lair-runtime.json').read_text())
    positives=runtime['positive_commands']+lair['positive_commands']
    args.output.mkdir(parents=True,exist_ok=True)
    for name,node in ACTIVITIES.items():
        source=sources[name]
        active={}
        for record in positives:
            if record['catalog']==name and record['node']==node:
                active.setdefault((record['registry'],record['family'],record['index']),[]).append(record)
        candidates={(s['map_bubble'],s['state_index'],r['key'],r['index']):r
                    for s in source['candidates']['scenes'] for r in s['squads']}
        descriptors={(r['map_bubble'],r['state_index'],r['key'],r['variant'],r['index']):r
                     for r in source['descriptors']}
        fixed={(r['map_bubble'],r['state_index'],r['key'],r['index']):r
               for r in source['fixed_actor_bindings']}
        children={}
        for actor in source['fixed_actor_bindings']:
            packed=int(actor['squad_packed'],16)
            parent=(actor['map_bubble'],actor['state_index'],actor['squad_key'],packed&0xffffff)
            children.setdefault(parent,[]).append((actor['key'],2,actor['index']))
        rows=[]
        for scene in source['scenes']:
            for sensor in scene['sensors']:
                key=(sensor['key'],sensor['variant'],sensor['index'])
                scope=(scene['map_bubble'],scene['state_index'],*key)
                private=bool(set(sensor['resource_groups'])&{0,2})
                emitted=list(active.get(key,[]))
                parent=None
                if sensor['variant']==1:
                    for child in children.get((scene['map_bubble'],scene['state_index'],sensor['key'],sensor['index']),[]):
                        emitted+=active.get(child,[])
                else:
                    binding=fixed.get((scene['map_bubble'],scene['state_index'],sensor['key'],sensor['index']))
                    if binding:
                        parent={'key':binding['squad_key'],'family':int(binding['squad_packed'],16)>>24,
                                'index':int(binding['squad_packed'],16)&0xffffff}
                if not private:
                    classification='public-group1-world-delegated' if scene['public'] else 'private-scene-group1-unresolved'
                    decision=('Public source-scene group1: shared-world audit owns generator/admission comparison; authored presence alone is no activation coverage.' if scene['public'] else
                              'Private source-scene group1: may be primary-owned for selected private areas. Exact catalog retention, primary admission and activation are unresolved; shared-world source presence gives no coverage credit.')
                elif emitted:
                    classification='normal-active-fixed' if sensor['variant']==2 else 'normal-active'
                    decision='Retain bounded existing ordinary activation; native acceptance and retail scheduling are separate.'
                elif parent and (parent['key'],1,parent['index']) in active:
                    classification='fixed-controller-unused-parent-dynamic'
                    decision='Authored fixed actor remains disabled while its parent gets dynamic demand; do not enable both and duplicate a member.'
                else:
                    classification='unused-unknown'
                    decision='No positive ordinary builder activation. Normal membership, prerequisite, route or recurrence is unresolved; leave disabled.'
                descriptor=descriptors.get(scope)
                candidate=candidates.get((scene['map_bubble'],scene['state_index'],sensor['key'],sensor['index'])) if sensor['variant']==1 else None
                review_bucket='unresolved'
                # Names are leads only. These buckets never establish membership
                # or authorize activation, and classification remains unknown.
                if any(token in sensor['name'] for token in ('dropship','harvester','skiff','cutter','__pilot','_tank_drop')):
                    review_bucket='transport-candidate'
                elif any(token in sensor['name'] for token in ('_taken','_hive','cabal','doppleganger','_major','_named')):
                    review_bucket='alternative-or-difficulty-candidate'
                if private and not emitted and name=='shadow-thief' and sensor['name']=='sq_boss_noncombat__boss':
                    review_bucket='noncombat-incarnation-candidate'
                existing=sorted({record['effect'] for record in emitted})
                row={'key':sensor['key'],'family':sensor['variant'],'index':sensor['index'],'name':sensor['name'],
                     'map_bubble':scene['map_bubble'],'state_index':scene['state_index'],'state_hash':scene['state_hash'],
                     'source_scene_public':scene['public'],
                     'entry_tag':scene['entry_tag'],'resource_group':sensor['resource_groups'],
                     'source_complete':source['source_complete'],'existing_activation':existing if private else None,
                     'classification':classification,'review_bucket':review_bucket,'prerequisites':existing,
                     'evidence':{'descriptor':descriptor,'candidate':candidate,'fixed_parent':parent},'decision':decision}
                rows.append(row)
        private=[row for row in rows if set(row['resource_group'])&{0,2}]
        counts={'private_squads':sum(row['family']==1 for row in private),'private_fixed_actors':sum(row['family']==2 for row in private),
                'shared_squads':sum(row['family']==1 for row in rows if 1 in row['resource_group']),
                'shared_fixed_actors':sum(row['family']==2 for row in rows if 1 in row['resource_group']),
                'private_squad_activation_capability':sum(row['family']==1 and bool(row['existing_activation']) for row in private),
                'private_enabled_fixed_actor_capability':sum(row['family']==2 and bool(row['existing_activation']) for row in private),
                'classifications':dict(Counter(row['classification'] for row in private))}
        report={'activity':name,'catalog':name,'ordinary_node':node,'scenario':source['scenario_tag'],
                'scenario_sha256':source['scenario_sha256'],'source_complete':source['source_complete'],
                'roster_complete':source['roster_complete'],'candidates_complete':source['candidates_complete'],
                'roster_counts':counts,'groups_file':name+'-roster.json','groups_csv':name+'-roster.csv',
                'source_sha256':{'independent_rosters':sha(args.input/'rosters.json'),'runtime':sha(args.input/'runtime.json'),
                                 'legacy_lair_runtime':sha(args.input/'devils-lair-runtime.json')},
                'groups':[], 'changes':[], 'checks':[], 'native_needed':[],
                'unresolved':['Full roster counts include unknown/alternative/transport controllers and are not retail percentages.',
                              'Shared group1 activation is delegated to the shared world audit, not counted as missing private population.',
                              'Names in review_bucket are research leads only; they do not prove normal/variant membership.',
                              'Guide timing is reconstruction policy unless a native/source boundary is separately cited.']}
        (args.output/(name+'-roster.json')).write_text(json.dumps(rows,indent=2)+'\n')
        with (args.output/(name+'-roster.csv')).open('w',newline='') as out:
            fields=['key','family','index','name','map_bubble','state_index','state_hash','entry_tag','source_scene_public','resource_group','source_complete','existing_activation','classification','review_bucket','decision']
            writer=csv.DictWriter(out,fieldnames=fields);writer.writeheader()
            for row in rows:
                writer.writerow({field:json.dumps(row[field],separators=(',',':')) if isinstance(row[field],(list,dict)) else row[field] for field in fields})
        (args.output/(name+'.json')).write_text(json.dumps(report,indent=2)+'\n')
        print(name,counts)
    (args.output/'runtime-positive-commands.json').write_text(json.dumps(positives,indent=2)+'\n')
    (args.output/'probe-unresolved.json').write_text(json.dumps(runtime['unresolved'],indent=2)+'\n')

if __name__=='__main__':
    main()
