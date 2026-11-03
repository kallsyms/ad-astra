#!/usr/bin/env python3
"""Independent memory fixtures for the exact native membership source path."""
import copy
import hashlib
import json
from pathlib import Path
import sys

import preflight_crota_volume_source001 as metadata
import read_crota_volume_source as source
import read_crota_volume_membership as member

GUARDIAN = 0x12340005
KEY = 0x40000001
OTHER = 0x40000002


class Memory(metadata.Memory):
    def __init__(self):
        super().__init__()
        self.counts = {}
        self.hook = None
    def read(self, operation, address):
        self.counts[address] = self.counts.get(address, 0) + 1
        if self.hook:
            self.hook(self, address, self.counts[address])
        return super().read(operation, address)


def entity(memory, handle, parent, key, gate=7):
    index = handle & 0x1FFF
    row = 0x66000000 + index * 0xC0
    memory.put(row + 0x0C, handle)
    memory.put(row + 0x2C, parent)
    memory.put(0x67000000 + index * 4, key)
    if key != member.INVALID:
        slot = 0x64000000 + (key & 0x1FFF) * 0x200
        memory.put(slot + 8, 0)
        memory.put(slot + 0x14C, gate)


def contact(memory, ordinal, key, index=None, kind=0, low=0xFE):
    address = 0x65000000 + ordinal * 0x100
    index = 0x0102 + ordinal if index is None else index
    memory.put(address + 0x0C, (index << 16) | (kind << 8) | low)
    if kind == 0 and index <= 0x1FFF:
        memory.put(0x64200000 + (index & 0x1FFF) * 8, key)
    return address


def set_list(memory, entries, data=0x63400000):
    memory.put(0x63300014, data)
    memory.put(0x63300018, len(entries))
    for index, entry in enumerate(entries):
        memory.put(data + index * 4, entry)


def fixture():
    old, catalog = metadata.fixture()
    memory = Memory();memory.data = old.data.copy()
    for address, value in [(0x01A1D9E8,0x66000000),(0x01A1D9EC,0xC0),(0x01A203E4,0x67000000),
                           (0x01A21CB8,0x64000000),(0x01A21CBC,0x200),(0x01A21CD4,0),
                           (0x01A204A8,0x64200000),(0x01A204AC,8)]:memory.put(address,value)
    entity(memory,GUARDIAN,member.INVALID,KEY)
    own = contact(memory,0,KEY)
    other = contact(memory,1,OTHER)
    unknown = contact(memory,2,member.INVALID,index=0xFFFF)
    nonzero_kind = contact(memory,3,member.INVALID,index=0xFFFF,kind=3,low=0)
    set_list(memory,[own])
    snapshot = source.observe(memory,catalog)['after']
    memory.counts.clear()
    return memory,catalog,snapshot,dict(own=own,other=other,unknown=unknown,nonzero_kind=nonzero_kind)


def inspect(memory,snapshot,context=None):
    result = {}
    member.inspect(memory,GUARDIAN,snapshot,context or (lambda:dict(guardian=GUARDIAN,current=0)),result)
    return result


def main():
    outcomes = []
    memory,catalog,snapshot,ptr = fixture()
    baseline = inspect(memory,snapshot)
    assert baseline['qualified'] and baseline['member'] and baseline['candidate_key']==KEY
    packed = baseline['lists'][0]['visited'][0]
    assert packed['kind_byte']==0 and packed['short_index']==0x0102 and packed['packed'] & 255==0xFE
    outcomes.append(dict(case='big-endian-middle-type-byte-and-upper16-index',outcome='member true'))
    for name, order in [('unrelated-before',['other','own']),('unrelated-after',['own','other']),
                        ('duplicates',['own','own']),('reordered',['nonzero_kind','other','own']),
                        ('owned-first-later-unsupported',['own','unknown'])]:
        memory,catalog,snapshot,ptr=fixture();set_list(memory,[ptr[key] for key in order])
        snapshot=source.observe(memory,catalog)['after'];result=inspect(memory,snapshot)
        assert result['member'] and result['held']==baseline['held']
        if name=='owned-first-later-unsupported':
            assert len(result['lists'][0]['visited'])==1 and result['lists'][0]['unvisited_raw']==[ptr['unknown']]
        outcomes.append(dict(case=name,outcome='same owned membership/key/path'))
    memory,catalog,snapshot,ptr=fixture();set_list(memory,[ptr['other']]);snapshot=source.observe(memory,catalog)['after']
    removed=inspect(memory,snapshot);assert not removed['member'] and removed['held']!=baseline['held']
    outcomes.append(dict(case='owned-match-removed',outcome='valid false; held-positive guard rejects'))
    memory,catalog,snapshot,ptr=fixture();entity(memory,GUARDIAN,member.INVALID,OTHER);memory.put(0x64200000+0x0102*8,OTHER)
    changed=inspect(memory,snapshot);assert changed['member'] and changed['held']!=baseline['held']
    outcomes.append(dict(case='candidate-key-change-even-if-member-true',outcome='held candidate guard rejects'))
    for name, gate, mapping in [('parent-fallback-mapffff',7,member.INVALID),('parent-fallback-gateffff',member.INVALID,OTHER)]:
        memory,catalog,snapshot,ptr=fixture();parent=0x56780006
        entity(memory,GUARDIAN,parent,mapping,gate);entity(memory,parent,member.INVALID,KEY)
        result=inspect(memory,snapshot);assert result['member'] and len(result['candidate_path'])==2
        assert result['candidate_key']==KEY and result['held']!=baseline['held']
        outcomes.append(dict(case=name,outcome='correct full parent key; parent is not relabeled owned'))
    negatives=[]
    for name,edit in [
        ('unsupported-before-match',lambda m,p:set_list(m,[p['unknown'],p['own']])),
        ('high-full16-index',lambda m,p:m.put(p['own']+0x0C,0x20010000)),
        ('invalid-candidate-never-matches-invalid',lambda m,p:entity(m,GUARDIAN,member.INVALID,member.INVALID)),
        ('parent-cycle',lambda m,p:entity(m,GUARDIAN,GUARDIAN,member.INVALID)),
        ('parent-generation-mismatch',lambda m,p:(entity(m,GUARDIAN,0x56780006,member.INVALID),entity(m,0x56780006,member.INVALID,KEY),m.put(0x66000000+6*0xC0+0x0C,0x56790006))),
    ]:
        memory,catalog,snapshot,ptr=fixture();edit(memory,ptr);snapshot=source.observe(memory,catalog)['after'];result={}
        try:member.inspect(memory,GUARDIAN,snapshot,lambda:dict(guardian=GUARDIAN,current=0),result)
        except member.UnsupportedMapping as error:
            assert not result['qualified'] and all(key in result for key in ('context_after','pools_after','source_after'))
            negatives.append(dict(case=name,refusal=str(error),final_rechecks_retained=True))
        else:raise AssertionError(name)
    memory,catalog,snapshot,ptr=fixture()
    for index in range(5,14):entity(memory,0x12340000+index,0x12340000+index+1,member.INVALID)
    result={}
    try:member.inspect(memory,GUARDIAN,snapshot,lambda:dict(guardian=GUARDIAN,current=0),result)
    except member.UnsupportedMapping:assert len(result['candidate_path'])==member.MAX_PARENTS
    else:raise AssertionError('depth')
    negatives.append(dict(case='bounded-parent-depth',outcome='refused'))
    for field in ('guardian','current'):
        memory,catalog,snapshot,ptr=fixture();calls=[0];result={}
        def context():
            calls[0]+=1
            value=dict(guardian=GUARDIAN,current=0)
            if calls[0]>1:value[field]+=1
            return value
        try:member.inspect(memory,GUARDIAN,snapshot,context,result)
        except RuntimeError:assert not result['qualified'] and result['final_recheck_refusals']
        else:raise AssertionError(field)
        negatives.append(dict(case=field+'-drift',outcome='final context refuses'))
    for name, edit in [
        ('unaligned-visited-contact', lambda m,p:set_list(m,[0x65000001])),
        ('unsupported-contact-pool-stride', lambda m,p:m.put(0x01A204AC,3)),
        ('unsupported-entity-stride', lambda m,p:m.put(0x01A1D9EC,0xC4)),
    ]:
        memory,catalog,snapshot,ptr=fixture();edit(memory,ptr)
        if name=='unaligned-visited-contact':snapshot=source.observe(memory,catalog)['after']
        result={}
        try:member.inspect(memory,GUARDIAN,snapshot,lambda:dict(guardian=GUARDIAN,current=0),result)
        except RuntimeError:assert not result['qualified'] and 'context_after' in result
        else:raise AssertionError(name)
        negatives.append(dict(case=name,outcome='guard-domain refusal with final context'))
    memory,catalog,snapshot,ptr=fixture()
    def pool_drift(m,address,count):
        if address==0x01A204AC and count==2:m.put(address,12)
    memory.hook=pool_drift;result={}
    try:member.inspect(memory,GUARDIAN,snapshot,lambda:dict(guardian=GUARDIAN,current=0),result)
    except RuntimeError:assert not result['qualified'] and result['final_recheck_refusals']
    else:raise AssertionError('pool drift')
    negatives.append(dict(case='source-pool-drift',outcome='final source pool refuses'))
    memory,catalog,snapshot,ptr=fixture()
    def physical_drift(m,address,count):
        if address==0x63100084 and count==2:m.put(address,0x40002002)
    memory.hook=physical_drift;result={}
    try:member.inspect(memory,GUARDIAN,snapshot,lambda:dict(guardian=GUARDIAN,current=0),result)
    except RuntimeError:assert not result['qualified'] and result['final_recheck_refusals']
    else:raise AssertionError('physical drift')
    negatives.append(dict(case='physical-handle-drift',outcome='rejects before resolving changed foreign handle'))
    # Between two compact coherent reads, unrelated addition/storage movement is
    # allowed. This is intentionally not a whole-list equality condition.
    memory,catalog,snapshot,ptr=fixture();reads=[0]
    def add_between(m,address,count):
        if address==0x63300014:
            reads[0]+=1
            if reads[0]==3:set_list(m,[ptr['other'],ptr['own']],0x63401000)
    memory.hook=add_between
    result=inspect(memory,snapshot);assert result['member'] and result['held']==baseline['held']
    assert [len(row['raw']) for row in result['lists']]==[1,2]
    outcomes.append(dict(case='unrelated-addition-and-storage-between-coherent-lists',outcome='same membership'))
    # Full source.observe callback path, including both internal snapshots.
    memory,catalog,snapshot,ptr=fixture()
    def callback(c,s,r):member.inspect(c,GUARDIAN,s,lambda:dict(guardian=GUARDIAN,current=0),r)
    first=source.observe(memory,catalog,callback)
    set_list(memory,[ptr['other'],ptr['own']])
    second=source.observe(memory,catalog,callback)
    assert source.stable_observation(first)==source.stable_observation(second)
    set_list(memory,[ptr['other']]);third=source.observe(memory,catalog,callback)
    assert source.stable_observation(first)!=source.stable_observation(third)
    outcomes.append(dict(case='actual-inner-observe-integration',outcome='unrelated list accepted; owned removal changes held state'))
    output=Path(sys.argv[1])
    value=dict(status='passed',cases=outcomes+negatives,
               reader_sha256=hashlib.sha256(Path(member.__file__).read_bytes()).hexdigest(),
               limit='Independent synthetic native-memory/source fixtures only; no retrospective003 membership proof or runtime/visual acceptance.')
    with output.open('x') as stream:json.dump(value,stream,indent=2);stream.write('\n')
    print(json.dumps(dict(cases=len(value['cases']),output=str(output))))


if __name__=='__main__':main()
