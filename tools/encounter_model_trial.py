#!/usr/bin/env python3
"""Run a bounded, recorded Sol encounter experiment in a prepared workspace.

macOS sandbox-exec keeps the reference repository and other trial workspaces
out of the model's view. This launcher never prepares or edits mission inputs.
Use the official Codex CLI's existing login, not copied credentials.
"""
import argparse
import gzip
import hashlib
import json
import os
from pathlib import Path
import queue
import shutil
import signal
import subprocess
import threading
import time


MODEL = "gpt-6.1-sol"


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def save(path, value):
    path.write_text(json.dumps(value, indent=2) + "\n")


def run(args):
    workspace, output = args.workspace.resolve(), args.out.resolve()
    if output.exists():
        raise ValueError("refusing to overwrite a prior trial")
    output.mkdir(parents=True)
    editable = set(args.allow_edit)
    inputs = {str(path.relative_to(workspace)): digest(path)
              for path in workspace.rglob("*") if path.is_file()}
    if not editable <= inputs.keys():
        raise ValueError("editable files must exist in the prepared workspace")
    prompt = args.prompt.read_text()
    (output / "TASK.md").write_text(prompt)
    save(output / "input-hashes.json", inputs)
    rules = ["(version 1)", "(allow default)"]
    for path in args.deny_read:
        path = path.resolve()
        if workspace.is_relative_to(path):
            raise ValueError("deny-read would hide the trial workspace")
        rules.append(f"(deny file-read* file-write* (subpath {json.dumps(str(path))}))")
    for name in inputs.keys() - editable:
        rules.append(f"(deny file-write* (literal {json.dumps(str(workspace / name))}))")
    profile = output / "trial.sb"
    profile.write_text("\n".join(rules) + "\n")
    command = ["sandbox-exec", "-f", str(profile), str(args.codex.resolve()), "exec",
               "--ignore-user-config", "--ignore-rules", "--ephemeral", "--skip-git-repo-check",
               "--dangerously-bypass-approvals-and-sandbox", "-C", str(workspace), "-m", MODEL,
               "-c", 'model_reasoning_effort="high"', "-c", "project_doc_max_bytes=0",
               "--json", "-o", str(workspace / "final.txt")]
    if args.image:
        command += ["-i", ",".join(str((workspace / name).resolve()) for name in args.image)]
    command += ["-"]
    save(output / "launch.json", dict(model=MODEL, effort="high", command=command,
                                     timeout_seconds=args.timeout, editable=sorted(editable)))
    environment = os.environ.copy()
    for key in ("CODEX_SESSION_ID", "CODEX_THREAD_ID", "CODEX_TOOL_CALL_ID"):
        environment.pop(key, None)
    errors = queue.Queue()
    started, failure = time.monotonic(), None
    with (output / "stderr.log").open("w") as stderr, gzip.open(output / "events.jsonl.gz", "wt") as events:
        process = subprocess.Popen(command, cwd=workspace, env=environment, stdin=subprocess.PIPE,
                                   stdout=subprocess.PIPE, stderr=stderr, text=True, start_new_session=True)
        (output / "pid").write_text(str(process.pid))

        def record():
            try:
                for line in process.stdout:
                    events.write(line)
                    events.flush()
            except Exception as error:
                errors.put(str(error))

        reader = threading.Thread(target=record, daemon=True)
        reader.start()
        process.stdin.write(prompt)
        process.stdin.close()
        while process.poll() is None:
            if not errors.empty():
                failure = errors.get_nowait()
            if time.monotonic() - started > args.timeout:
                failure = "timeout"
            if failure:
                os.killpg(process.pid, signal.SIGTERM)
                try:
                    process.wait(timeout=5)
                except subprocess.TimeoutExpired:
                    os.killpg(process.pid, signal.SIGKILL)
                    process.wait()
                break
            time.sleep(0.5)
        reader.join(timeout=5)
        if reader.is_alive():
            failure = failure or "event recorder did not finish"
        if not errors.empty():
            failure = failure or errors.get_nowait()
    changed = [name for name, expected in inputs.items()
               if not (workspace / name).is_file() or digest(workspace / name) != expected]
    immutable = sorted(set(changed) - editable)
    receipt = dict(model=MODEL, exit_code=process.returncode,
                   elapsed_seconds=round(time.monotonic() - started, 2), recorder_failure=failure,
                   changed_inputs=changed, immutable_inputs_changed=immutable,
                   valid=process.returncode == 0 and not failure and not immutable)
    for name in sorted(editable | {"final.txt", "hypotheses.json", "analysis.md"}):
        source = workspace / name
        if source.is_file():
            destination = output / "candidate" / name
            destination.parent.mkdir(parents=True, exist_ok=True)
            shutil.copy2(source, destination)
    save(output / "receipt.json", receipt)
    print(json.dumps(receipt), flush=True)
    return 0 if receipt["valid"] else 1


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--workspace", type=Path, required=True)
    parser.add_argument("--out", type=Path, required=True)
    parser.add_argument("--prompt", type=Path, required=True)
    parser.add_argument("--codex", type=Path, required=True)
    parser.add_argument("--allow-edit", action="append", default=[])
    parser.add_argument("--deny-read", type=Path, action="append", default=[])
    parser.add_argument("--image", action="append", default=[])
    parser.add_argument("--timeout", type=int, default=900)
    args = parser.parse_args()
    if args.timeout <= 0:
        parser.error("timeout must be positive")
    raise SystemExit(run(args))


if __name__ == "__main__":
    main()
