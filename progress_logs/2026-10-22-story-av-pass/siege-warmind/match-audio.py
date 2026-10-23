"""Run existing landmark matcher with immutable source clocks and nulls."""
from pathlib import Path
import concurrent.futures,os,subprocess
SOURCE=Path('/tmp/d1-story-av-20261022/siege-warmind/source')
ROOT=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/assets/siege-warmind')
MEDIA=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/media/siege-warmind')
ENV=dict(os.environ,PYTHONPATH='/tmp/d1-audio-matching-20261021/python-libs',OPENBLAS_NUM_THREADS='1')
def match(letter):
 with (ROOT/f'audio-match-{letter}.log').open('w') as log:
  subprocess.run(['python3','tools/audio_landmark_match.py','--audfprint','/tmp/d1-audio-matching-20261021/audfprint','--query',str(MEDIA/f'{letter}-mono-11025.wav'),'--references',str(ROOT/'audio/wav'),'--reference-fingerprints',str(ROOT/'reference-fingerprints'),'--output',str(ROOT/f'audio-matches-{letter}.json')],cwd=SOURCE,env=ENV,stdout=log,stderr=log,check=True)
 print(letter,flush=True)
with concurrent.futures.ThreadPoolExecutor(max_workers=3) as pool:list(pool.map(match,'abd'))
