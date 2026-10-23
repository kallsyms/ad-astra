#!/usr/bin/env python3
"""Pin compact evidence and exact commands after the bounded candidate finishes."""
import gzip
import hashlib
import json
from pathlib import Path

out=Path(__file__).resolve().parent
root=Path.cwd()
def pin(path):
    data=path.read_bytes()
    return dict(sha256=hashlib.sha256(data).hexdigest(),bytes=len(data))
def read(name):
    return json.loads((out/name).read_text())
source=read('final-source-hashes.json')
checks=read('final-checks-receipt.json')
summary=read('final-test-summary.json')
controls=read('controls-receipt.json')
assert len(controls['controls'])==6 and all(x['returncode']==1 for x in controls['controls'])
assert all(x['returncode']==0 for x in checks['commands']) and summary['top_level_passes']==48 and not summary['failures']
paths=[
 'progress_logs/2026-10-22-audio-rollout/assets/strikes/will-of-crota/catalog-bundle.json.gz',
 'progress_logs/2026-10-22-audio-rollout/assets/strikes/will-of-crota/mission-bundle.json.gz',
 'progress_logs/2026-10-22-audio-rollout/strikes/will-of-crota/audio-ledger-v2.json.gz',
 'progress_logs/2026-10-22-audio-rollout/strikes/will-of-crota/audio-reviews-v2.json',
 'progress_logs/2026-10-22-music-trigger-pass/will-of-crota/trusted-controller-coverage.json']
oracles={p:pin(root/p) for p in paths}
feedback={label:json.load(gzip.open(out/f'feedback-{label}.json.gz','rt')) for label in ['intake','final']}
assert feedback['intake']['audio_identity_counts']==feedback['final']['audio_identity_counts']
assert feedback['intake']['controller_output_counts']==feedback['final']['controller_output_counts']
validation=dict(format_version=1,scope='ordinary Director300 Will of Crota scenario80cb8120; no mixed variant/tier census',
 status='bounded offline candidate complete; root review/cleanup acceptance and separate passive-availability integration pending',
 host='a3950x',source_root='/tmp/d1-strike-second-pass-20261022/will-of-crota/source',
 frozen_seed='/tmp/d1-story-av-20261022/integration-final/source',GOMAXPROCS=2,
 GOTMPDIR='/tmp/d1-strike-second-pass-20261022/will-of-crota/go-tmp',GOCACHE='/home/nickgregory/.cache/go-build',
 final_owned_files=source['owned'],approved_shared_files=source['approved_shared'],
 shared_leases=dict(story_generation='Unchanged root-released retained-primary successor2decb8258bc311424cefb428c64b3aeb948fecb0b6e3bc686f5cf88b206925b8 over frozen seed.',
  presentation='Root exact lease: ordinary Will fallen-warning→md_010_60 map row, matching independent source fixture row, cardinality71→72 only. Released exact three hashes after candidate/controls/build for Echo successor.',
  delta='shared-vo-delta.patch',hashes='shared-vo-final-hashes.json'),
 focused=dict(**checks['commands'][0],top_level_passes=summary['top_level_passes'],will_passes=summary['will_passes'],
  cinematic_readmission_cases=5,mission_player_sequence_cases=6,ordinary_registration_subtests=14),
 plain_production_build=checks['commands'][1],controls=controls['controls'],
 before=dict(log='old-policy-reproducers.log',outcome='Original policy fails modern direct+queued writer twins and unavailable-final Resume; living final actor twin passes.',
  existing_intake_log='intake-tests.log.gz',existing_intake_returncode=0),
 candidate_runs=[dict(log='candidate-tests-1.log.gz',result='music/final-recovery candidate passes before VO addition'),
  dict(log='candidate-tests-2.log',result='test-only constructor call passes untyped0 where service token is[8]byte; compile failure retained; fixed by using existing session token'),
  dict(log='candidate-tests-3.log.gz',result='complete candidate passes, followed by final unknown-Current check and six controls')],
 runtime_outputs=dict(intake='runtime-intake.json',final='runtime-final.json',
  narrative='strike_audio_runtime_json-final.json.gz',required_actor_writer='will_second_pass_recovery-final.json.gz',
  warning_writer='will_second_pass_warning-final.json.gz',complete='final-checks.log.gz'),
 immutable_oracles=oracles,
 audio_feedback=dict(commands=[['python3','tools/encounter_audio_evidence.py','evaluate','--ledger',paths[2],'--candidate',str(out/f'runtime-{label}.json'),'--coverage',paths[4],'--out',str(out/f'feedback-{label}.json.gz')] for label in ['intake','final']],
  identity_counts=feedback['final']['audio_identity_counts'],controller_output_counts=feedback['final']['controller_output_counts'],
  same_before_after=True,coverage='Original trusted coverage remains unchanged; newcue9 source/subtitle event evidence is separate and not promoted to a new scored audio identity.'),
 source_review='source-and-video-review.json',snapshot=read('final-snapshot-receipt.json'),
 remaining_gaps=read('source-and-video-review.json')['remaining_gaps']+[
  'Exact outdoor-entry native activation may be later than final indoor clear. No server timer/FIFO or audio onset is inferred from synthetic StartTick.',
  'Existing final musicbit4 versusbit8, earlier weak motifs, support thresholds, intro/ending dispatch and every optional native allocation remain ungraded.',
  'Root assigned the possible post-modern-proposal passive retired-zero availability boundary to Dust/Refinery. No Will adapter change is authorized until its shared integration contract is released.',
  'Root coherent final integration is pending; this batch is not a native or audible playthrough.'],
 cleanup='No source/go-tmp cleanup yet. Exact archive has been actually extracted and every regular file verified; root acceptance/cleanup authorization remains required.',
 no_rpcs3_commit_push=True)
(out/'validation.json').write_text(json.dumps(validation,indent=2)+'\n')
files={str(p.relative_to(out)):pin(p) for p in sorted(out.rglob('*')) if p.is_file() and p.name!='evidence-manifest.json'}
manifest=dict(format_version=1,scope=validation['scope'],compact_files=files,compact_file_count=len(files),
 source_archive=validation['snapshot'],external_oracles=oracles,
 media_samples=dict(receipt='sample-receipt.json',NAS='/mnt/nas/srv/tmp/d1-strike-second-pass-20261022/media/will-of-crota'),
 full_media_receipt='original-media-receipt.json' if (out/'original-media-receipt.json').exists() else None,
 limits=['Compact manifest excludes itself to avoid recursive hashes.','Final owned/source and root-released shared hashes describe the tested Will snapshot; later coordinated shared successors can have different current hashes.'])
(out/'evidence-manifest.json').write_text(json.dumps(manifest,indent=2)+'\n')
print(json.dumps(dict(compact_file_count=len(files),owned_count=len(source['owned']),shared_count=len(source['approved_shared']),final_test_count=summary['top_level_passes'],all_controls_expected_fail=True)))
