"""Retain compact non-secret evidence and hashes, leaving bulk on NAS."""
from pathlib import Path
import gzip,hashlib,json
ROOT=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/last-array')
SOURCE=Path('/tmp/d1-story-av-20261022/last-array/source')
OUT=ROOT/'durable';OUT.mkdir(exist_ok=True)
def digest(p):return hashlib.sha256(p.read_bytes()).hexdigest()
plain=['whole-flow-ledger.json','audio-reviews.json','capture-regeneration-receipt.json','runtime-comparison.json','runtime-comparison-final.json','producer-controls-final.json','producer-controls.json','producer-controls-v2.json','trusted-audio-coverage.json','shared-resume-actor-commands-validation.json']
compressed=['full-squad-inventory.json.gz','full-actor-inventory.json.gz','original-demand-timeline.json.gz','source-spatial-review.json.gz','source-integrity.json.gz','source-closure.json.gz','recording-sources.json.gz','audio-bundle-verified-v2.json.gz','audio-matches-b.json.gz','audio-matches-c.json.gz','audio-ledger-reviewed.json.gz','direct-vo-paths.json.gz','before-actual-output.json.gz','after-actual-output.json.gz','after-f2-actual-output.json.gz','after-f2-audio-feedback.json.gz','before-audio-feedback.json.gz','after-audio-feedback.json.gz']
for name in plain+compressed:(OUT/name).write_bytes((ROOT/name).read_bytes())
for name in ['music-cue1-bounded-verified.json','source-definition-integrity.json','before-runtime.json','after-runtime.json','after-f2-runtime.json','final-focused-v2.jsonl','final-focused-v5.jsonl','constructor-route-removed-final.jsonl','post-tap-rearm-removed-final.jsonl','fixed-actor-producer-removed-final.jsonl','fixed-source-contract.json','fixed-source-integrity.json','fixed-actor-review.json','fixed-command-resolution.json','original-fixed-actor-timeline.json','intake-focused.jsonl','prior-producer-runtime.jsonl','constructor-route-removed-control-v2.jsonl','post-tap-rearm-removed-control-v2.jsonl','constructor-route-removed-control.jsonl','lunar-trigger-review-v1.jsonl']:
 (OUT/(name+'.gz')).write_bytes(gzip.compress((ROOT/name).read_bytes(),mtime=0))
(OUT/'asset-extraction-receipt.json').write_bytes((ROOT/'audio/receipt.json').read_bytes())
iterations=[]
for path in sorted(ROOT.glob('*.jsonl')):
 if 'export' in path.name:continue
 rows=[json.loads(l)for l in path.read_text().splitlines()if l.startswith('{')]
 failures=[r.get('Test',r.get('Package',r.get('ImportPath')))for r in rows if r.get('Action')in['fail','build-fail']]
 iterations.append(dict(path=str(path),bytes=path.stat().st_size,sha256=digest(path),failed_cases=failures,passed_cases=sum(r.get('Action')=='pass'and bool(r.get('Test'))for r in rows)))
(OUT/'iteration-log-receipt.json').write_text(json.dumps(dict(logs=iterations,limit='Only final successful cohort is counted as candidate validation. Initial aggregate constructor removal control passed; strengthened temporal assertion supersedes it. Fixture owner/writer/readiness failures remain historical, not production passes.'),indent=2)+'\n')
shared=['v2/internal/bap/retail_presentation_harness_test.go','v2/internal/bap/authored_strike_input.go','v2/internal/bap/authored_strike_capture.go','v2/internal/bap/mission_interaction_participant.go','v2/internal/bap/destination_sensors.go','v2/internal/bap/story_projection.go','v2/internal/bap/public_mission_authority.go','v2/internal/bap/story_command_state.go','v2/internal/bap/mission_startup_presentation.go','v2/internal/bap/mission_presentation_commands.go','v2/internal/bap/mission_population.go','v2/internal/bap/guardian_command_state.go','v2/internal/bap/actor_sensor_state.go','v2/internal/bap/dark_within_av_test.go','v2/internal/bap/mission_completion.go','v2/internal/bap/checkpoint_object_lifetime.go']
owned=(ROOT/'overlay-files.txt').read_text().splitlines()+['v2/internal/bap/last_array_fixed_actors.go','v2/internal/bap/story_resume_actor_commands_test.go','v2/internal/bap/last_array_monitors.go','v2/internal/bap/last_array_presentation.go','v2/internal/bap/last_array_av_test.go','v2/internal/bap/last_array_av_source_test.go','v2/internal/bap/testdata/last-array-av-source.json','v2/internal/bap/testdata/last-array-av-fixed-source.json','v2/internal/bap/testdata/retail-presentation/last-array-av-runtime.json','notes/last-array-mission.md']
tools=['tools/encounter_audio_evidence.py','tools/capture_presentation_timeline.py','tools/encounter_workbench.py','tools/package_audio_bundle.py','tools/package_encounter_graph.py','tools/package_sensor_catalog.py','tools/wwise_music_semantics.py','tools/ps3_decrypt_capture.py']
pins={name:dict(sha256=digest(SOURCE/name),bytes=(SOURCE/name).stat().st_size,scope='owned scoped shared change'if name in ['v2/internal/bap/story_projection.go','v2/internal/bap/story_command_state.go','v2/internal/bap/story_resume_actor_commands_test.go']else'owned mission'if name in owned else 'shared frozen dependency'if name in shared else 'offline tool')for name in owned+shared+tools}
(OUT/'final-source-hashes.json').write_text(json.dumps(pins,indent=2)+'\n')
(SOURCE.parent/'final-source-hashes.json').write_text(json.dumps(pins,indent=2)+'\n')
print(json.dumps(dict(durable_files=len(list(OUT.iterdir())),bytes=sum(p.stat().st_size for p in OUT.iterdir()),source_pins=len(pins))))
