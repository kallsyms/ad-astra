"""Qualify/download bounded low-resolution public sources to the NAS only."""
from pathlib import Path
import concurrent.futures,json,os,subprocess
ROOT=Path('/mnt/nas/srv/tmp/d1-story-av-20261022/media/last-array')
ENV=dict(os.environ,PYTHONPATH='/tmp/d1-strike-audio-sources-20261022/python-libs')
SOURCES={'a':'evGzKjth-FQ','b':'lk0IYsEnKl8','c':'xcZUFXqBs0k'}
def prepare(item):
 letter,identity=item;url='https://www.youtube.com/watch?v='+identity;base=['python3','-m','yt_dlp','--force-ipv4']
 with (ROOT/f'source-{letter}.metadata.log').open('w') as err,(ROOT/f'source-{letter}.metadata.json').open('w') as out:
  subprocess.run([*base,'--skip-download','--dump-single-json',url],env=ENV,stdout=out,stderr=err,check=True)
 meta=json.loads((ROOT/f'source-{letter}.metadata.json').read_text())
 assert int(meta['upload_date'])>=20140909,meta['upload_date']
 print(json.dumps(dict(letter=letter,id=identity,title=meta['title'],duration=meta['duration'],upload_date=meta['upload_date'],channel=meta['channel'])),flush=True)
 for kind,fmt in [('video','bestvideo[height<=360]/bestvideo'),('audio','bestaudio')]:
  with (ROOT/f'source-{letter}.{kind}.download.log').open('w') as log:
   subprocess.run([*base,'-f',fmt,'-o',str(ROOT/f'source-{letter}.{kind}.%(ext)s'),url],env=ENV,stdout=log,stderr=log,check=True)
with concurrent.futures.ThreadPoolExecutor(max_workers=3) as pool:list(pool.map(prepare,SOURCES.items()))
