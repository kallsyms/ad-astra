import subprocess,time,shutil,json
from pathlib import Path
p=Path('.d1/runlogs/macos-preview-fix-20260913')
def ctl(*a):return subprocess.run(['python3','tools/rpcs3ctl.py',*map(str,a)],check=True,capture_output=True)
def shot(label):
 old=(p/'live.png').stat().st_mtime_ns
 ctl('screenshot','--native')
 deadline=time.monotonic()+15
 while (p/'live.png').stat().st_mtime_ns==old:
  if time.monotonic()>deadline:raise RuntimeError('stale screenshot '+label)
  time.sleep(.2)
 time.sleep(.3);shutil.copyfile(p/'live.png',p/('mac-clean-'+label+'.png'))
 print(json.dumps({'checkpoint':label,'time':time.time(),'screenshot_mtime_ns':(p/'live.png').stat().st_mtime_ns}),flush=True)
while '"checkpoint": "orbit"' not in (p/'mac-clean-flow.log').read_text():time.sleep(1)
time.sleep(12);ctl('pad','press','start','--duration',.3);time.sleep(8);shot('initial')
for i in range(8):
 a=subprocess.Popen(['python3','tools/rpcs3ctl.py','pad','stick','right','--x',str(.4 if i%2==0 else -.4),'--y','0','--duration','5'],stdout=subprocess.DEVNULL)
 time.sleep(2);shot('rotation-'+str(i+1));a.wait();time.sleep(1)
time.sleep(30);shot('idle30')
