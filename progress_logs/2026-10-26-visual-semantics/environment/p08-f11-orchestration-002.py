#!/usr/bin/env python3
"""One fixed SABER F11 audio trial, with complete offline flow execution."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import sys
import time

import numpy as np
from scipy.io import wavfile
from scipy.signal import butter, correlate, fftconvolve, resample_poly, sosfilt

ROOT = Path("/home/nickgregory/d1-visual-semantics-20261026/environment")
EVIDENCE = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/environment/trial-001/p08-music-002")
JOURNAL = EVIDENCE.parent / "environment-live-v3/server/probe-receipts.jsonl"
REQUEST = ROOT / "server/environment-probe-request.json"
TRACE = EVIDENCE / "server/traces-run-001/decrypted_bap.jsonl"
CLIENT = "d1-visual-semantics-environment-20261026-client"
AUDIO_DIR = "/run/p08-music-audio-002"
CONTROL_PREFIX = "ENV-P08-MUSIC-002-"
sys.path.insert(0, "/tmp/d1-visual-semantics-20261026/source/tools")
from analyze_story_sensors import frames, sensor_records
from offline_schema_record import NativeSchemaReader
from resolve_bap7b_descriptors import ElfImageClient
from verify_bubble_roundtrip import Bits

ELF = Path("/home/nickgregory/d1-strikes-20261008/game/dev_hdd0/game/NPUB31202/USRDIR/EBOOT.1.24.signon8443.signedmanifest.elf")
SCHEMAS = NativeSchemaReader(ElfImageClient(ELF, 0x10000))


def native_words(data):
    reader = Bits(data)
    assert reader.u(1) == 1 and reader.u(1) == 1
    fields = SCHEMAS.read(reader, 0x80803116)
    vector = {x["offset"]: x["value"] for x in fields[0]["value"]}
    assert vector["0"] == 1 and reader.pos == 36
    return [vector["4"][0][0]["value"]]


def encode_check(words):
    assert words in ([0], [4])
    data = (int("1101" + format(words[0], "032b"), 2) << 4).to_bytes(5, "big")
    assert native_words(data) == words
    return data.hex()


def mono(path):
    rate, data = wavfile.read(path)
    data = data.astype(np.float64) / 32768
    if data.ndim == 2:
        data = data.mean(axis=1)
    return resample_poly(data, 16000, rate)


def cue_match(query):
    reference = mono(EVIDENCE / "setup/references/176427628.wav")
    sections = butter(4, [300, 3500], btype="bandpass", fs=16000, output="sos")
    template = sosfilt(sections, reference)[5*16000:6*16000]
    template -= template.mean()
    samples = sosfilt(sections, query)
    if len(samples) < len(template):
        raise RuntimeError("audio capture too short")
    cross = correlate(samples, template, mode="valid", method="fft")
    energy = fftconvolve(samples*samples, np.ones(len(template)), mode="valid")
    values = cross / np.sqrt(np.maximum(energy*np.sum(template*template), 1e-30))
    index = int(np.argmax(np.abs(values)))
    return {"template_seconds": [5, 6], "query_alignment_seconds": index/16000,
            "normalized_correlation": float(values[index])}


class Flow:
    def __init__(self, offline=False, initial=0, absent=False, overwrite=False):
        self.offline = offline
        self.state = {"Arguments": [initial]}
        self.absent = absent
        self.overwrite = overwrite
        self.baselines = {}
        self.session = "" if not offline else "offline-owned-primary"
        self.events = []
        self.records = []
        self.binding = None
        self.prefix = b"" if offline else (EVIDENCE/"server/probe-prefix-original.jsonl").read_bytes()
        if not offline:
            assert JOURNAL.read_bytes()[:len(self.prefix)] == self.prefix

    def checked_scope(self, result):
        keys = ("session_id", "activity", "generation", "occurrence", "epoch", "current", "character_key")
        binding = json.loads(json.dumps({key: result[key] for key in keys}))
        if self.binding is None:
            self.binding = binding
        elif binding != self.binding:
            raise RuntimeError("Admission/Current/owner drift; no further publication")
        return result

    def log(self, kind, **values):
        row = {"kind": kind, "time_unix": time.time(), **values}
        self.events.append(row)
        if not self.offline:
            with (EVIDENCE/"server/music-flow-002.jsonl").open("a") as output:
                output.write(json.dumps(row)+"\n")

    def send(self, label, action, baseline="", words=None):
        body = {"case_id": CONTROL_PREFIX+label, "action": action, "scope": "activity",
                "domain": "music", "catalog": "fallen-saber",
                "expected_session_id": self.session, "registry": int("43d0e587", 16),
                "family": 11, "sensor_name": "music", "baseline_id": baseline,
                "deadline_unix_milli": int(time.time()*1000)+5000}
        if words is not None:
            encode_check(words)
            body.update(field="/Arguments", value=words)
        self.log("request", request=body)
        if self.offline:
            context = {"session_id": self.session, "activity": "offline-saber",
                       "generation": 1, "occurrence": 1, "epoch": 0,
                       "current": {"Index": 88, "Hash": 0},
                       "catalog": "fallen-saber", "character_key": "200000000ef35ec8"}
            if action == "inspect":
                return self.checked_scope(context)
            if action == "capture":
                assert baseline not in self.baselines
                self.baselines[baseline] = json.loads(json.dumps(self.state))
                return self.checked_scope({**context, "baseline": self.state.copy()})
            assert baseline in self.baselines and words is not None
            self.state = {"Arguments": list(words)}
            self.records.append(encode_check(words))
            return self.checked_scope({**context, "committed": self.state.copy(),
                                       "sensor_sequence_after": len(self.records)})
        encoded = (json.dumps(body, indent=2)+"\n").encode()
        path = EVIDENCE/"server"/(body["case_id"]+".request.json")
        with path.open("xb") as output:
            output.write(encoded)
        temporary = ROOT/"server"/(body["case_id"]+".pending")
        with temporary.open("xb") as output:
            output.write(encoded)
        os.replace(temporary, REQUEST)
        deadline = time.monotonic()+7
        while time.monotonic() < deadline:
            data = JOURNAL.read_bytes()
            assert data[:len(self.prefix)] == self.prefix
            for line in data[len(self.prefix):].splitlines():
                try:
                    receipt = json.loads(line)
                except json.JSONDecodeError:
                    continue
                if receipt.get("case_id") != body["case_id"] or receipt.get("status") == "planned":
                    continue
                self.log("receipt", receipt=receipt)
                if receipt["status"] not in ("observed", "written"):
                    raise RuntimeError("No retry: "+json.dumps(receipt))
                return self.checked_scope(receipt["result"])
            time.sleep(.05)
        raise RuntimeError("No retry: publication receipt unavailable")

    def capture(self, name):
        baseline = CONTROL_PREFIX+"BASE-"+name
        result = self.send("capture-"+name, "capture", baseline)
        return baseline, result["baseline"]

    def publish(self, name, baseline, words):
        result = self.send(name, "publish", baseline, words)
        assert result["committed"] == {"Arguments": words}
        return result["sensor_sequence_after"]

    def wait(self, seconds):
        self.log("dwell", seconds=seconds)
        if not self.offline:
            time.sleep(seconds)

    def check_stage(self, sequence, words):
        if self.offline:
            if self.overwrite:
                raise RuntimeError("offline unexpected producer overwrite")
            assert self.state["Arguments"] == words
            return
        matching = []
        for connection, row in frames(TRACE):
            if row.get("direction") != "server_to_client" or row.get("id") != 9:
                continue
            packet = bytes.fromhex(row["payload_hex"])
            if len(packet) < 17 or int.from_bytes(packet[9:13], "big") != 5:
                continue
            state = sensor_records(packet[17:], True)
            if state["sequence"] < sequence:
                continue
            for record in state["records"]:
                if (record["key"], record["variant"], record["index"]) == ("43d0e587", 11, 45):
                    actual = native_words(bytes.fromhex(record["payload_hex"]))
                    matching.append({"connection": connection, "frame": row["frame_order"],
                                     "sequence": state["sequence"], "words": actual})
                    if actual != words:
                        raise RuntimeError("Unexpected producer overwrite; no retry")
        assert matching, "actual native record missing"
        self.log("native-stage-check", records=matching)

    def refresh_body(self):
        if self.offline:
            self.log("owned-body-refresh")
            return
        env = ["-e", "DISPLAY=:99", "-e", "XDG_CONFIG_HOME=/run/client",
               "-e", "XDG_RUNTIME_DIR="+AUDIO_DIR,
               "-e", "RPCS3_RUNTIME_LOG=/run/client/rpcs3/RPCS3.log"]
        commands = [["memory", "actor", "--address", "auto"],
                    ["pad", "press", "cross", "--duration", ".12"]]
        for args in commands:
            result = subprocess.run(["docker", "exec", *env, CLIENT, "python3",
                                     "/run/tools/rpcs3ctl.py", *args],
                                    capture_output=True, text=True, check=True)
            self.log("body-input", command=args, stdout=result.stdout)
        time.sleep(1.5)
        result = subprocess.run(["docker", "exec", *env, CLIENT, "python3",
                                 "/run/tools/rpcs3ctl.py", "memory", "actor", "--address", "auto"],
                                capture_output=True, text=True, check=True)
        self.log("body-settled", stdout=result.stdout)
        assert json.loads(result.stdout)["camera"]["camera_mode"] == 4

    def start_recorders(self):
        self.log("recorders-start", video_seconds=175, first_audio_seconds=27)
        if self.offline:
            return
        code = """import json,os,pathlib,subprocess,time
p=pathlib.Path('/run/evidence/p08-music-002/client')
env=os.environ.copy();env.update(DISPLAY=':99',XDG_RUNTIME_DIR='/run/p08-music-audio-002',PULSE_SERVER='unix:/run/p08-music-audio-002/native')
base=['ffmpeg','-nostdin','-hide_banner','-thread_queue_size','1024']
audio=['-f','pulse','-server','unix:/run/p08-music-audio-002/native','-ac','2','-i','d1_p08_music.monitor']
video=base+['-f','x11grab','-framerate','20','-video_size','1280x720','-i',':99.0','-thread_queue_size','1024']+audio+['-t','175','-c:v','libx264','-preset','veryfast','-crf','20','-pix_fmt','yuv420p','-c:a','pcm_s16le','-af','aresample=async=1:first_pts=0',str(p/'music-controls-002.mkv')]
first=base+audio+['-t','27','-c:a','pcm_s16le',str(p/'A1-audio.wav')]
result={}
for name,command in [('video',video),('audio',first)]:
 with (p/(name+'-recorder.log')).open('x') as log:
  result[name+'_started_unix']=time.time()
  process=subprocess.Popen(command,env=env,stdin=subprocess.DEVNULL,stdout=log,stderr=subprocess.STDOUT,start_new_session=True)
  result[name+'_pid']=process.pid
  result[name+'_command']=command
(p/'recorders.json').write_text(json.dumps(result,indent=2)+'\\n')
print(json.dumps(result))
"""
        result = subprocess.run(["docker", "exec", "-i", CLIENT, "python3", "-"],
                                input=code, capture_output=True, text=True, check=True)
        self.log("recorders", result=json.loads(result.stdout))
        time.sleep(1)

    def run(self):
        inspected = self.send("inspect", "inspect")
        assert inspected["catalog"] == "fallen-saber"
        assert inspected["character_key"] == "200000000ef35ec8"
        assert inspected["current"]["Index"] == 88
        self.session = inspected["session_id"]
        original, state = self.capture("original")
        assert state["Arguments"] in ([0], [1])
        if state["Arguments"] != [0]:
            sequence = self.publish("setup-zero", original, [0])
            self.wait(55)
            self.check_stage(sequence, [0])
        self.refresh_body()
        stopped, _ = self.capture("stopped")
        self.log("measured-start")
        self.start_recorders()
        sequence = self.publish("A1-mask4", stopped, [4])
        active, _ = self.capture("active1")
        self.wait(10)
        self.check_stage(sequence, [4])
        sequence = self.publish("A1-identical4", active, [4])
        self.wait(15)
        self.check_stage(sequence, [4])
        if self.offline:
            query = np.zeros(20*16000) if self.absent else mono(EVIDENCE/"setup/references/176427628.wav")
        else:
            # The one-shot A1 recorder closes before this read; no active-media copy.
            wait_for_audio()
            query = mono(EVIDENCE/"client/A1-audio.wav")
        match = cue_match(query)
        self.log("A1-audio-qualification", match=match)
        if abs(match["normalized_correlation"]) < .4:
            raise RuntimeError("Pinned cue not qualified; no cue/mask sweep")
        sequence = self.publish("B-zero", active, [0])
        self.wait(55)
        self.check_stage(sequence, [0])
        stopped2, _ = self.capture("stopped2")
        sequence = self.publish("A2-mask4", stopped2, [4])
        self.wait(25)
        self.check_stage(sequence, [4])
        active2, _ = self.capture("active2")
        sequence = self.publish("cleanup-zero", active2, [0])
        self.wait(55)
        self.check_stage(sequence, [0])
        self.log("complete", final_words=[0])


def wait_for_audio():
    deadline = time.monotonic()+10
    while time.monotonic() < deadline:
        result = subprocess.run(["docker", "exec", CLIENT, "python3", "-c",
            "import pathlib,json; d=json.load(open('/run/evidence/p08-music-002/client/recorders.json')); "
            "p=pathlib.Path('/proc')/str(d['audio_pid']); "
            "print('closed' if not p.exists() or (p/'stat').read_text().split()[2]=='Z' else 'running')"],
            capture_output=True, text=True, check=True)
        if result.stdout.strip() == "closed":
            return
        time.sleep(.1)
    raise RuntimeError("A1 audio recorder did not close")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--offline-preflight", action="store_true")
    args = parser.parse_args()
    if args.offline_preflight:
        results = []
        for initial, absent, overwrite in [(0, False, False), (1, False, False),
                                            (0, True, False), (0, False, True)]:
            flow = Flow(True, initial, absent, overwrite)
            error = None
            try:
                flow.run()
            except RuntimeError as failure:
                error = str(failure)
            assert bool(error) == (absent or overwrite)
            results.append({"initial": initial, "absent": absent, "overwrite": overwrite,
                            "error": error, "native_record_hex": flow.records, "events": flow.events})
        output = EVIDENCE/"setup/orchestration-offline-preflight-v3.json"
        with output.open("x") as stream:
            json.dump(results, stream, indent=2)
        print("PASS: full flow initial0/initial1; absent cue and overwrite fail closed")
    else:
        flow = Flow()
        try:
            flow.run()
        except Exception as failure:
            flow.log("failed-closed", error=str(failure))
            raise
