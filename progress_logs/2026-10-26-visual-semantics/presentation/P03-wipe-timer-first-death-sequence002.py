from pathlib import Path
import subprocess,json,time,hashlib
B=Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/server/visual-probe-wipe-timer-002")
C="d1-visual-semantics-presentation-20261026-client"
ENV=["docker","exec","-e","DISPLAY=:99","-e","XDG_CONFIG_HOME=/run/client","-e","RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log",C]
CTL=ENV+["python3","/run/tools/rpcs3ctl.py"]
def save(name,value): (B/name).write_text(json.dumps(value,indent=2)+chr(10))
def command(args,name):
 start=time.time();p=subprocess.run(args,capture_output=True,text=True)
 save(name,dict(start=start,end=time.time(),returncode=p.returncode,stdout=p.stdout,stderr=p.stderr))
 if p.returncode:raise RuntimeError(p.stderr[-5000:])
 return p.stdout
command(["python3",str(B/"P03-wipe-timer-bind001.py")],"wire-binding-process.json")
q=json.loads(command(ENV+["python3","/run/server/visual-probe-wipe-timer-002/P03-wipe-timer-reader001.py","prepare","--qualification","/run/server/visual-probe-wipe-timer-002/reader-qualification.json"],"reader-prepare-process.json"))
assert q["before_death"]["flags"][3]==0 and q["before_death"]["cache"]["timer_total"]>=2
pid=int((B/"firstdeath-assist.pid").read_text())
cmd=subprocess.check_output(["docker","exec",C,"cat","/proc/"+str(pid)+"/cmdline"])
assert b"firstdeath-refresh.jsonl" in cmd
out=(B/"measured.stdout").open("x");err=(B/"measured.stderr").open("x")
batch=subprocess.Popen(["python3",str(B/"P03-wipe-timer-batch001.py")],stdout=out,stderr=err)
time.sleep(.4);assert batch.poll() is None
save("prearmed.json",dict(time=time.time(),batch_host_pid=batch.pid,assist_pid=pid,reader_ready=True))
# Ordinary hold12 gives native completion more wall time than the prior8.
# Sampling already runs and does not wait for OCR or a model after exposure.
B.joinpath("ghost.yml").write_text('name: ordinary-ghost-hold\nsteps:\n  - press: {button: square, duration: 12.0}\n  - wait: 0.2\n')
try:
 command(CTL+["flow","/run/server/visual-probe-wipe-timer-002/ghost.yml","--full-screen","--output-dir","/run/evidence/client/P03-wipe-timer002-ghost-flow"],"ghost-input-process.json")
 command(CTL+["pad","clear","--all"],"ghost-release.json")
finally:
 p=subprocess.run(["docker","exec",C,"cat","/proc/"+str(pid)+"/cmdline"],capture_output=True)
 if p.returncode==0:
  assert b"firstdeath-refresh.jsonl" in p.stdout
  subprocess.run(["docker","exec",C,"kill","-TERM",str(pid)],check=True)
 time.sleep(.2)
 assert subprocess.run(["docker","exec",C,"test","-e","/proc/"+str(pid)+"/cmdline"]).returncode!=0
 save("assist-stopped.json",dict(time=time.time(),pid=pid,stopped=True,all_subsequent_observation_read_only=True))
print(json.dumps(dict(prearmed_before_ghost=True,protection_stopped=time.time())),flush=True)
code=batch.wait(timeout=95);out.close();err.close()
# On refusal preserve an immediate original while the countdown may be visible.
if code:
 command(CTL+["screenshot","/run/evidence/client/P03-WIPE-TIMER-001-F2-refusal-original.png","--full-screen"],"refusal-capture-process.json")
save("measured-process.json",dict(returncode=code,time=time.time()))
print((B/"measured.stdout").read_text()[-18000:])
print((B/"measured.stderr").read_text()[-5000:])
print(json.dumps(dict(returncode=code,closed=time.time())))
