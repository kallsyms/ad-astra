"""One finite task6 window, typed retirement, and exact owned-container closure.

Run on the eventual trial host after ordinary entry/visible pilot qualification.
This program does not boot, navigate, move, aim, or change native memory.
"""
import argparse
import fcntl
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import time
import traceback

import request577


class ReadOnlyCoherenceMiss(RuntimeError):
    pass


def require(value, message):
    if not value:
        raise RuntimeError(message)


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


class Window:
    def __init__(self, config):
        self.config = config
        self.output = Path(config["output_dir"])
        self.report = Path(config["report_path"])
        self.end = time.monotonic() + 45
        self.recorder = None
        self.owns_report = False
        self.result = dict(status="preflight", started_unix=time.time(), samples=[], requests=[],
                           originals=[], cleanup=[], native_memory_writes=0,
                           scope="one installed key9/task6; fixed fixture only; no earned progression or pose meaning")

    def save(self):
        # Never replace a prior trial's report after an output-path refusal.
        with self.report.open("w" if self.owns_report else "x") as stream:
            stream.write(json.dumps(self.result, indent=2) + "\n")
        self.owns_report = True

    def command(self, argv, name, timeout=15, check=True):
        response = subprocess.run(argv, capture_output=True, text=True, timeout=timeout)
        for suffix, value in (("stdout", response.stdout), ("stderr", response.stderr)):
            (self.output / (name + "." + suffix)).write_text(value)
        require(not check or response.returncode == 0,
                name + " returned " + str(response.returncode) + "; retain stderr")
        return response

    def client(self, argv, name, **kwargs):
        return self.command(self.config["client_python_argv"] + argv, name, **kwargs)

    def preflight(self):
        config = self.config
        require(request577.BINARY == config["binary_sha256"] and request577.SOURCE == config["source_digest"]
                and sha(Path(config["binary_path"])) == request577.BINARY,
                "exact frozen private binary/source required")
        require(len(config["process"]) == 2 and all(isinstance(n, int) and n > 0 for n in config["process"]),
                "fresh container-native PID/start tuple required")
        require(Path(config["probe_dir"]).is_dir() and not (Path(config["probe_dir"]) / "requests").exists(),
                "unused own probe namespace required")
        require(self.report.parent.is_dir() and not self.report.exists()
                and self.output.parent.is_dir() and not self.output.exists(),
                "prepared new output and independent report paths required")
        for row in config["host_package_files"]:
            path = Path(row["path"])
            require(path.stat().st_size == row["bytes"] and sha(path) == row["sha256"],
                    "frozen caller/reader package differs")
        self.output.mkdir()
        self.save()
        argv = config["client_python_argv"]
        require(argv[:2] == ["docker", "exec"] and argv[-1] == "python3"
                and config["client_cid"] in argv, "explicit actual client Docker/Python argv required")
        for name in ("client", "server"):
            cid = config[name + "_cid"]
            require(len(cid) == 64 and all(c in "0123456789abcdef" for c in cid), "full owned CID required")
            row = json.loads(self.command(["docker", "inspect", cid], "inspect-" + name).stdout)[0]
            require(row["Id"] == cid and row["State"]["Running"] and not row["State"]["OOMKilled"],
                    "owned container is not running cleanly")
        script = ("import json,sys\nfrom rpcs3_assist_probe import process_identity\n"
                  "from rpcs3_transition_state import verify_peer\n"
                  "p=tuple(json.loads(sys.argv[1]));assert process_identity()==p\n"
                  "verify_peer(28012,p[0]);print(json.dumps({'process':p,'qualified':True}))\n")
        self.client(["-c", script, json.dumps(config["process"])], "preflight-native")

    def sample(self, label, generation, mode):
        require(time.monotonic() < self.end, "finite measurement deadline elapsed")
        host_path = self.output / (label + ".json")
        guest_path = self.config["guest_output_dir"] + "/" + host_path.name
        response = self.client([self.config["guest_observer_dir"] + "/read_performance577f.py",
                                "--binding", self.config["guest_binding"],
                                "--source", self.config["guest_observer_dir"] + "/native_source577.json",
                                "--generation", str(generation), "--mode", mode,
                                "--output", guest_path], label, check=False)
        value = json.loads(host_path.read_text())
        self.result["samples"].append(dict(label=label, path=str(host_path), sha256=sha(host_path),
                                            qualified=value.get("qualified"), error=value.get("error"),
                                            retryable_read_coherence=value.get("retryable_read_coherence", False)))
        self.save()
        if (response.returncode != 0 or not value.get("qualified")) and value.get("retryable_read_coherence"):
            raise ReadOnlyCoherenceMiss("native read-only coherence miss: " + str(value.get("error")))
        require(response.returncode == 0 and value.get("qualified"),
                "native recipient refused: " + str(value.get("error")))
        require(value["process"] == self.config["process"] and value["character"] == self.config["character"],
                "owned native identity differs")
        return value

    def observe(self, label, generation, mode):
        # Read-only polling may wait for this fresh allocation or this one
        # command. A failed field request is never retried by this loop.
        until = min(self.end, time.monotonic() + 5)
        attempt = 0
        settling = ("pilot authority is pending", "new pilot actor is absent",
                    "received/applied actor generations differ", "cached actor generation differs",
                    "actor command counts differ", "current task is not the required",
                    "effective graph input0 is not admitted", "single executable key9 is not current")
        while True:
            try:
                return self.sample(label + "-" + str(attempt), generation, mode)
            except RuntimeError as error:
                require((isinstance(error, ReadOnlyCoherenceMiss)
                         or any(text in str(error) for text in settling)) and time.monotonic() < until,
                        str(error) + "; no field resend")
                attempt += 1
                time.sleep(.05)

    def send(self, label, native=None):
        value = request577.send(self.config, label, native)
        self.result["requests"].append(dict(label=label, result=value, finished_unix=time.time()))
        self.save()
        return value

    @staticmethod
    def lifetime(native):
        actor = native["actuator"]
        return (native["process"], native["generation"], native["actor_handle"], native["owner"],
                actor["actor"], actor["controller"], actor["root"]["chain"],
                native["recipient"]["parent"], native["recipient"]["child"], native["recipient"]["task"])

    def frame(self, label, before, mode):
        path = self.output / (label + ".png")
        self.client([self.config["guest_tools_dir"] + "/rpcs3ctl.py", "screenshot",
                     self.config["guest_output_dir"] + "/" + path.name, "--full-screen"], label + "-image")
        after = self.observe(label + "-after", before["generation"], mode)
        require(self.lifetime(before) == self.lifetime(after), "native lifetime changed across original")
        self.result["originals"].append(dict(label=label, path=str(path), sha256=sha(path),
                                              native_before=before, native_after=after))
        self.save()
        return after

    def start_recorder(self):
        movie = self.config["guest_output_dir"] + "/task6.mkv"
        argv = ["ffmpeg", "-hide_banner", "-nostdin", "-n", "-f", "x11grab", "-framerate", "30",
                "-video_size", "1280x720", "-i", ":99.0", "-t", "55", "-c:v", "libx264",
                "-preset", "veryfast", "-threads", "2", "-crf", "20", "-pix_fmt", "yuv420p", "-an", movie]
        script = ("import json,subprocess,sys\nfrom pathlib import Path\n"
                  "with open(sys.argv[2],'xb') as stream:\n"
                  " p=subprocess.Popen(json.loads(sys.argv[1]),stdin=subprocess.DEVNULL,stdout=stream,stderr=subprocess.STDOUT,start_new_session=True)\n"
                  "print(json.dumps({'pid':p.pid,'start':int(Path('/proc',str(p.pid),'stat').read_text().rsplit(')',1)[1].split()[19])}))\n")
        response = self.client(["-c", script, json.dumps(argv), self.config["guest_output_dir"] + "/recorder.log"], "recorder-start")
        self.recorder = json.loads(response.stdout)
        self.recorder["movie"] = movie
        self.result["recording"] = dict(self.recorder)
        self.save()

    def stop_recorder(self):
        if self.recorder is None:
            return
        script = ("import json,os,signal,sys,time\nfrom pathlib import Path\n"
                  "r=json.loads(sys.argv[1]);p=Path('/proc',str(r['pid']))\n"
                  "if p.exists():\n"
                  " s=p.joinpath('stat').read_text().rsplit(')',1)[1].split()\n"
                  " assert int(s[19])==r['start'] and r['movie'].encode() in p.joinpath('cmdline').read_bytes()\n"
                  " if s[0]!='Z':os.kill(r['pid'],signal.SIGINT)\n"
                  " for _ in range(100):\n"
                  "  if not p.exists() or p.joinpath('stat').read_text().rsplit(')',1)[1].split()[0]=='Z':break\n"
                  "  time.sleep(.1)\n"
                  " else:raise RuntimeError('owned recorder did not finish')\n")
        self.client(["-c", script, json.dumps(self.recorder)], "recorder-stop")

    def close(self):
        script = ("import json,subprocess,sys\nfrom rpcs3_assist_probe import process_identity\n"
                  "assert process_identity()==tuple(json.loads(sys.argv[1]))\n"
                  "ctl=sys.argv[2]+'/rpcs3ctl.py'\n"
                  "subprocess.run([sys.executable,ctl,'pad','clear','--all'],check=True)\n"
                  "subprocess.run(['xdotool','keyup','Left','Right','Up','Down','Return','Escape','x','z','c','v'],check=True)\n"
                  "subprocess.run([sys.executable,ctl,'stop'],check=True)\n"
                  "subprocess.run([sys.executable,ctl,'status'],check=True)\n")
        try:
            self.client(["-c", script, json.dumps(self.config["process"]), self.config["guest_tools_dir"]],
                        "standard-native-close", timeout=30)
            self.result["cleanup"].append(dict(stage="standard-native-close", completed=True))
        except BaseException as error:
            self.result["cleanup"].append(dict(stage="standard-native-close", error=repr(error)))
        # These exact full CIDs are disposable namespaces owned by this window.
        # Closing them also isolates a failed/uncertain typed retirement.
        for name in ("client", "server"):
            cid = self.config[name + "_cid"]
            try:
                self.command(["docker", "stop", "--time", "10", cid], "close-" + name, timeout=20)
                row = json.loads(self.command(["docker", "inspect", cid], "closed-" + name).stdout)[0]
                require(row["Id"] == cid and not row["State"]["Running"] and row["State"]["Pid"] == 0,
                        "owned container is still running")
                self.result["cleanup"].append(dict(stage="closed-" + name, state=row["State"]))
            except BaseException as error:
                self.result["cleanup"].append(dict(stage="closed-" + name, error=repr(error)))

    def execute(self):
        primary = None
        started = False
        try:
            self.preflight()
            started = True
            self.start_recorder()
            self.send("inspect")
            self.send("capture")
            setup = self.send("setup")
            generation = setup["committed"]["actor"]["Generation"]
            idle = self.observe("fresh-idle", generation, "idle")
            idle = self.frame("A-idle", idle, "idle")
            # Take a new complete tuple immediately before publication; the
            # server accepts it only within250ms and through its locked writer.
            fresh = self.sample("task6-prewrite", generation, "idle")
            require(self.lifetime(fresh) == self.lifetime(idle), "idle lifetime drifted before publication")
            self.send("task6", fresh)
            active = self.observe("task6-active", generation, "active")
            require(self.lifetime(active) == self.lifetime(idle), "publication replaced the pilot/task owner")
            self.frame("B-task6", active, "active")
            self.result["status"] = "single task6 native recipient/original qualified; independent effect review pending"
        except BaseException as error:
            primary = error
            self.result.update(status="refused/interrupted; no resend", primary_error=repr(error),
                               primary_traceback=traceback.format_exc())
        finally:
            if started:
                archive = Path(self.config["probe_dir"]) / "requests"
                known_setup = (archive / "setup.receipt.json").exists()
                attempted_task = (archive / "task6.json").exists()
                known_task = (archive / "task6.receipt.json").exists()
                if known_setup and (not attempted_task or known_task):
                    try:
                        self.send("stop")
                        self.result["cleanup"].append(dict(stage="typed-retirement", completed=True))
                    except BaseException as error:
                        self.result["cleanup"].append(dict(stage="typed-retirement", error=repr(error)))
                else:
                    self.result["cleanup"].append(dict(stage="typed-retirement", skipped="no qualified setup or uncertain task terminal"))
                try:
                    self.stop_recorder()
                except BaseException as error:
                    self.result["cleanup"].append(dict(stage="recorder-stop", error=repr(error)))
                try:
                    self.close()
                except BaseException as error:
                    self.result["cleanup"].append(dict(stage="closure-wrapper", error=repr(error)))
            self.result["finished_unix"] = time.time()
            self.result["all_owned_closed"] = all(any(row.get("stage") == "closed-" + name and "state" in row
                                                        for row in self.result["cleanup"]) for name in ("client", "server"))
            try:
                self.save()
            except BaseException as error:
                # A report-path failure must not replace the actual field or
                # lifetime refusal. Keep both visible on the invoking CLI.
                print("577 final report failed: " + repr(error), file=sys.stderr)
                if primary is None:
                    primary = error
        if primary is not None:
            raise primary
        require(not any("error" in row for row in self.result["cleanup"]), "cleanup failure; see independent report")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--config", type=Path, required=True)
    args = parser.parse_args()
    config = json.loads(args.config.read_text())
    with Path(config["controller_lock"]).open("a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        Path(config["once_path"]).open("x").close()
        Window(config).execute()


if __name__ == "__main__":
    main()
