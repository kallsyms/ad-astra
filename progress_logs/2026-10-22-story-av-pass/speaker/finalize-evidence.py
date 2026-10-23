"""Freeze compact actual writer results and tested source pins, without media payloads."""
from pathlib import Path
import gzip,hashlib,json
source=Path('/tmp/d1-story-av-20261022/speaker/source')
assets=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/speaker')
out=assets/'durable';out.mkdir(exist_ok=True)
files=['v2/internal/bap/speaker.go','v2/internal/bap/speaker_test.go','v2/internal/bap/speaker_av_test.go','v2/internal/bap/testdata/speaker-source-contract.json','v2/internal/bap/content/speaker_sensor_catalog.json','v2/internal/bap/single_film_cinematic.go','v2/internal/bap/mission_cinematic.go','v2/internal/bap/mission_cinematic_result.go','v2/internal/bap/cinematic_lifecycle.go','v2/internal/bap/activity_admission_state.go','v2/internal/bap/hero_return_test.go','v2/internal/bap/mission_cinematic_test.go','v2/internal/bap/mission_cinematic_result_test.go','v2/internal/bap/story_cinematic_startup_test.go','v2/internal/bap/destination_feedback_publication_test.go','v2/internal/bap/story_projection.go','v2/internal/bap/story_command_state.go','v2/internal/bap/public_mission_authority.go','v2/internal/bap/authored_strike.go','v2/internal/game/authored_strike_definition.go','v2/internal/game/scripts/authored_strike.js']
pins=[]
for name in files:
 p=source/name;b=p.read_bytes();pins.append(dict(path=name,bytes=len(b),sha256=hashlib.sha256(b).hexdigest()))
(out/'source-hashes.json').write_text(json.dumps(dict(base='/tmp/d1-story-av-20261022/integration-25/source',overlay=['v2/internal/bap/speaker_av_test.go'],files=pins),indent=2)+'\n')
for name in ['intake-focused.jsonl','actual-writer-v1.jsonl','final-focused-v1.jsonl','final-focused-v2.jsonl','controls/result-before-playback-removed.jsonl','controls/f6-playing-write-removed.jsonl']:
 p=out/(name+'.gz');p.parent.mkdir(exist_ok=True)
 p.write_bytes(gzip.compress((assets/name).read_bytes(),mtime=0))
(out/'controls/receipt.json').write_bytes((assets/'controls/receipt.json').read_bytes())
events=[json.loads(s) for s in (assets/'final-focused-v2.jsonl').read_text().splitlines() if s.startswith('{')]
passed=[r['Test'] for r in events if r.get('Action')=='pass' and r.get('Test')]
assert len(passed)==19 and not any(r.get('Action')=='fail' for r in events)
leaves=[n for n in passed if not any(p.startswith(n+'/') for p in passed)]
validation=dict(status='passed-offline-no-production-change',base='/tmp/d1-story-av-20261022/integration-25/source',source_pins=len(pins),passed_events=len(passed),leaf_cases=len(leaves),top_level_tests=sum('/' not in n for n in passed),failed=0,semantic_removal_controls=2,command="GOMAXPROCS=4 GOCACHE=/home/nickgregory/.cache/go-build GOTMPDIR=/tmp/d1-story-av-20261022/speaker/go-tmp go test -json ./v2/internal/bap ./v2/internal/game -run 'TestSpeaker|TestMissionCinematic|TestNativeCinematicResult|TestScriptedDestinationCaptured' -count=1 -v -timeout=120s",scope=['Installed Speaker source57 files/five states/one F6, no F1/F2/F5/F11/F40','Actual normal selected activity and leased C03, distinct entry/film admission, typed F6 writer','Failed before-playback result no quest credit; activation failure retains prior result; frozen retries preserve payload and context','Existing actual retirement/owner/scene/readiness/whole-write/capture/result/replacement regressions retained'],limits=['No new RPCS3/audio render acceptance or soundtrack fingerprint score','Synthetic Speaker ingress uses independently source-qualified typed layout; original June16 hardware and Oct14 server-native receipts remain separately identified','Coherent final current-tree full checks belong to root'])
(out/'validation.json').write_text(json.dumps(validation,indent=2)+'\n')
print(json.dumps(validation))
