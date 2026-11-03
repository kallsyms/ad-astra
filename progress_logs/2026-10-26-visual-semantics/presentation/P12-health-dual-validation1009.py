"""Finite CPU-only full-CLI health-scale controls; no network/GPU/native process."""
from pathlib import Path
import hashlib
import json
import subprocess
import time

ROOT=Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/health-dual1006')
BASE=Path('/home/nickgregory/d1-visual-semantics-20261026/presentation/p12-wrapper192')
OUT=ROOT/'controls1009'
IMAGE='e88baa9144f352c44072cc0a2cb5d119f65dee9f46f10140ae2b92e43b6ef328'


def pin(path):
    raw=path.read_bytes()
    return dict(path=str(path),bytes=len(raw),sha256=hashlib.sha256(raw).hexdigest())


def main():
    OUT.mkdir(exist_ok=False)
    inputs=[pin(path) for path in sorted((ROOT/'inputs1009').glob('*.py'))]
    for relative,expected in [('P12-direct-wrapper-read192.py','cb4d5c38103c4608cef87a2ed0ac5f9f9b85f93a1958dd3871e36f31a30b73f4'),('P12-wrapper-cli-preflight193.py','2a2b5041b064fdeec91f1be9fdf2aaf9d031af246787170f817d886cb4e679bc'),('static248/80a6a11f_ref-80800861_type-10_subtype-00.bin','4c5a062bf454c4325e94da85dba467b627e89e5ee9eb3173af7616a78e7b2f83')]:
        row=pin(BASE/relative)
        assert row['sha256']==expected
        inputs.append(row)
    cases=[
        ('original','inspect','normal',None,0,False),
        ('prepared','health-A-prepare','prepared-cache-stale','original',0,True),
        ('observe_stale','health-A-observe','observe-cache-stale','prepared',2,False),
        ('skip_observation','health-B','normal','prepared',2,False),
        ('observedA','health-A-observe','normal','prepared',0,False),
        ('shield_before_B','health-B','prewrite-recovered-shield','observedA',2,False),
        ('full_health_before_B','health-B','prewrite-full-health','observedA',2,False),
        ('stale_recovery','health-A-observe','stale-recovery','prepared',2,False),
        ('late_recovery','health-B','prewrite-recovery-drift','observedA',2,False),
        ('bad_recovery_schema','inspect','bad-recovery-schema',None,2,False),
        ('invalid_recovery','inspect','invalid-recovery',None,2,False),
        ('B','health-B','normal','observedA',0,True),
        ('native_recovery_B','health-B','recover-from-native-row','observedA',0,True),
        ('diverged_recovery_B','health-B','post-recovery-diverged','observedA',2,True),
        ('partial_first_B','health-B','partial-first-limit','observedA',2,True),
        ('partial_fraction_B','health-B','partial-batch','observedA',2,True),
        ('restore_partial_first','restore','restore-partial-first','partial_first_B',0,True),
        ('restore_partial_fraction','restore','restore-partial-fraction','partial_fraction_B',0,True),
        ('restore_partial_foreign','restore','restore-partial-foreign','partial_first_B',2,False),
        ('restore_fraction_drift','restore','restore-fraction-drift','B',0,True),
        ('restore_bad_recovery','restore','restore-invalid-recovery','B',2,False),
        ('shield_before_A2','health-A2','prewrite-recovered-shield','B',2,False),
        ('full_health_before_A2','health-A2','prewrite-full-health','B',2,False),
        ('A2','health-A2','normal','B',0,True),
        ('restored','restore','normal','A2',0,True),
        ('cannot_fit','health-A2','a2-cannot-fit','B',2,False),
        ('foreign_original','inspect','foreign-limit-assist',None,2,False),
        ('forged_original','health-B','forged-original','observedA',2,False),
        ('foreign_restore','restore','restore-foreign-limits','B',2,False),
        ('owner_during_B','health-B','post-owner-during-tuple','observedA',2,True),
        ('bad_cache_after_B','health-B','post-cache-outside-range','observedA',2,True),
        ('shield_recovered','health-B','post-opposite-current','observedA',2,True),
        ('current_interval_B','health-B','post-current-range','observedA',0,True),
        ('linked_component','health-A-prepare','extra-linked-component','original',2,False),
    ]
    report=dict(id='P12-health-scaled-full-CLI-validation1009',started_unix=time.time(),network='none',gpu=False,cpus=1,inputs=inputs,results=[])
    for name,phase,mode,previous,code,wrote in cases:
        argv=['docker','run','--rm','--network','none','--cpus','1','--memory','512m','--entrypoint','python3','-v',str(BASE)+':/p12:ro','-v',str(ROOT/'inputs1009')+':/new:ro','-v',str(OUT)+':/out',IMAGE,'/new/P12-health-dual-controls1008.py','--wrapper-controls','/p12/P12-wrapper-cli-preflight193.py','--reader','/p12/P12-direct-wrapper-read192.py','--writer','/new/P12-health-dual1006.py','--definition','/p12/static248/80a6a11f_ref-80800861_type-10_subtype-00.bin','--mode',mode,'--phase',phase,'--output','/out/'+name+'.json']
        if previous:argv+=['--receipt','/out/'+previous+'.json']
        started=time.time()
        process=subprocess.run(argv,capture_output=True,text=True,timeout=20)
        path=OUT/(name+'.json')
        result=json.loads(path.read_text()) if path.exists() else {}
        row=dict(name=name,phase=phase,mode=mode,argv=argv,returncode=process.returncode,expected_code=code,expected_write=wrote,started_unix=started,finished_unix=time.time(),stdout=process.stdout,stderr=process.stderr,result=pin(path) if path.exists() else None)
        report['results'].append(row)
        (ROOT/'validation1009.json').write_text(json.dumps(report,indent=2)+'\n')
        assert process.returncode==code,(name,process.stderr,result.get('error'))
        assert bool(result.get('write_attempted'))==wrote,(name,result.get('writes'))
        if name in ('shield_before_B','full_health_before_B','shield_before_A2','full_health_before_A2'):
            assert result.get('error','').endswith('fresh prewrite partial health requires zero shield')
            assert not result.get('writes') and not result.get('journal_created')
        if name in ('partial_first_B','partial_fraction_B'):
            assert result['status']=='refused_or_incomplete' and result['journal_created']
        if name=='native_recovery_B':
            assert abs(result['observed_sample']['cache_values'][0]-6545)<0.003
            assert result['observed_sample']['fraction_copies_coherent']
        if name in ('restore_partial_first','restore_partial_fraction','restore_fraction_drift'):
            assert result['cache_samples'][-1]['values']==[85,85,65,65]
            assert result['after']['recovery_fractions'][:2]==[1,1]
        if name=='restore_partial_first':
            assert result['before']['limits']==[65,65,17000,8500]
            assert result['partial_restore_authority']['observed_limits']==[65,65,17000,8500]
        if name=='prepared':
            assert result['status']=='prepared_source_pending_notification'
            assert result['expected']['limits']==[65,65,8500,8500]
            assert result['expected']['scalars']==[0,.75,1,1]
            assert result['cache_not_yet_qualified']['values']==[85,85,65,65]
            assert 'endpoint_after' not in result
        elif name in ('observedA','B','A2'):
            expected=[6375,17000 if name=='B' else 8500,0,65]
            assert result['observed_sample']['cache_values']==expected,(name,result['observed_sample']['cache_values'])
            assert result['observed_sample']['fraction_copies_coherent']
        elif name=='restored':
            assert result['cache_samples'][-1]['values']==[85,85,65,65]
        print(name,'PASS',result.get('status'),result.get('error'),flush=True)
    report.update(finished_unix=time.time(),status='PASS',case_count=len(cases))
    (ROOT/'validation1009.json').write_text(json.dumps(report,indent=2)+'\n')


if __name__=='__main__':main()
