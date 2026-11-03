#!/usr/bin/env python3
"""Collect existing synthetic mission-test inputs without changing the tree.

The Go overlay observes the real runtime. A passing test is a domain seed, not
evidence that its supplied room, actor, interaction or pickup inputs are feasible
in an installed client. Failed tests and restored-state prefixes stay explicit.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import os
from pathlib import Path
import subprocess
import tempfile


HELPERS = r'''

var offlineSeedTrace struct {
    sync.Mutex
    instances map[*Instance]int
    events map[*Instance]int
    file *os.File
    bytes int
    truncated bool
}

func offlineSeedTestName() string {
    pcs := make([]uintptr, 48)
    count := runtime.Callers(2, pcs)
    frames := runtime.CallersFrames(pcs[:count])
    for {
        frame, more := frames.Next()
        if index := strings.Index(frame.Function, ".Test"); index >= 0 {
            name := frame.Function[index+1:]
            if end := strings.Index(name, "."); end >= 0 { name = name[:end] }
            return name
        }
        if !more { break }
    }
    return "unknown-test"
}

func offlineSeedWrite(record map[string]any) {
    path := os.Getenv("D1_OFFLINE_SEED_TRACE")
    if path == "" || offlineSeedTrace.truncated { return }
    if offlineSeedTrace.file == nil {
        var err error
        offlineSeedTrace.file, err = os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
        if err != nil { panic(err) }
    }
    row, err := json.Marshal(record)
    if err != nil { panic(err) }
    limit, err := strconv.Atoi(os.Getenv("D1_OFFLINE_SEED_LIMIT_BYTES"))
    if err != nil || limit <= 0 { panic("positive offline trace byte limit required") }
    if offlineSeedTrace.bytes + len(row) + 1 > limit {
        offlineSeedTrace.truncated = true
        _, _ = fmt.Fprintf(offlineSeedTrace.file, "{\"kind\":\"truncated\",\"limit_bytes\":%d}\n", limit)
        return
    }
    row = append(row, '\n')
    if _, err = offlineSeedTrace.file.Write(row); err != nil { panic(err) }
    offlineSeedTrace.bytes += len(row)
}

func offlineSeedOpen(instance *Instance, definition Definition) {
    offlineSeedTrace.Lock()
    defer offlineSeedTrace.Unlock()
    if offlineSeedTrace.instances == nil { offlineSeedTrace.instances = map[*Instance]int{} }
    if offlineSeedTrace.events == nil { offlineSeedTrace.events = map[*Instance]int{} }
    ordinal := len(offlineSeedTrace.instances) + 1
    offlineSeedTrace.instances[instance] = ordinal
    offlineSeedWrite(map[string]any{"kind":"open", "token":ordinal,
        "test":offlineSeedTestName(), "definition":definition, "initial":instance.snapshot})
}

func offlineSeedDispatch(instance *Instance, event Event, before int, err error) {
    offlineSeedTrace.Lock()
    defer offlineSeedTrace.Unlock()
    var commands []Command
    if len(instance.snapshot.Pending) >= before { commands = instance.snapshot.Pending[before:] }
    state, marshalErr := json.Marshal(instance.snapshot.State)
    if marshalErr != nil { panic(marshalErr) }
    sum := sha256.Sum256(state)
    snapshot, marshalErr := json.Marshal(instance.snapshot)
    if marshalErr != nil { panic(marshalErr) }
    snapshotSum := sha256.Sum256(snapshot)
    errorText := ""
    if err != nil { errorText = err.Error() }
    offlineSeedWrite(map[string]any{"kind":"event", "token":offlineSeedTrace.instances[instance],
        "test":offlineSeedTestName(), "event":event, "error":errorText,
        "phase":instance.snapshot.State["phase"], "completed":instance.snapshot.State["completed"],
        "state_sha256":hex.EncodeToString(sum[:]), "snapshot_sha256":hex.EncodeToString(snapshotSum[:]), "commands":commands})
    offlineSeedTrace.events[instance]++
}

type offlineSeedDrainAttempt struct {
    Command Command `json:"command"`
    Error string `json:"error"`
}

func offlineSeedOperation(instance *Instance, kind, source string, attempts []offlineSeedDrainAttempt, err error) {
    offlineSeedTrace.Lock()
    defer offlineSeedTrace.Unlock()
    // An automatic migration during Open precedes the observed instance. Its
    // resulting restored snapshot remains ineligible as a cold seed.
    token := offlineSeedTrace.instances[instance]
    if token == 0 { return }
    snapshot, marshalErr := json.Marshal(instance.snapshot)
    if marshalErr != nil { panic(marshalErr) }
    sum := sha256.Sum256(snapshot)
    errorText := ""
    if err != nil { errorText = err.Error() }
    offlineSeedWrite(map[string]any{"kind":kind, "token":token,
        "before_event":offlineSeedTrace.events[instance], "source":source,
        "attempts":attempts, "error":errorText, "snapshot_sha256":hex.EncodeToString(sum[:])})
}
'''


def instrument_runtime(source: str) -> str:
    replacements = [
        ('"math"\n', '"math"\n\t"os"\n\t"runtime"\n\t"strconv"\n\t"strings"\n'),
        ('\treturn i, nil\n}\nfunc (i *Instance) bind()',
         '\tofflineSeedOpen(i, definition)\n\treturn i, nil\n}\nfunc (i *Instance) bind()'),
        ('func (i *Instance) Dispatch(ctx context.Context, event Event) error {',
         'func (i *Instance) Dispatch(ctx context.Context, event Event) (dispatchError error) {'),
        ('func (i *Instance) Dispatch(ctx context.Context, event Event) (dispatchError error) {\n\ti.mu.Lock()\n\tdefer i.mu.Unlock()',
         'func (i *Instance) Dispatch(ctx context.Context, event Event) (dispatchError error) {\n\ti.mu.Lock()\n\tdefer i.mu.Unlock()\n\ttracePending := len(i.snapshot.Pending)\n\tdefer func() { offlineSeedDispatch(i, event, tracePending, dispatchError) }()'),
        ('func (i *Instance) Drain(ctx context.Context, apply func(Command) error) error {\n\ti.mu.Lock()\n\tdefer i.mu.Unlock()',
         'func (i *Instance) Drain(ctx context.Context, apply func(Command) error) (drainError error) {\n\ti.mu.Lock()\n\tdefer i.mu.Unlock()\n'
         '\tvar traceAttempts []offlineSeedDrainAttempt\n\toriginalApply := apply\n'
         '\tapply = func(command Command) error {\n\t\terr := originalApply(command)\n\t\terrorText := ""\n\t\tif err != nil { errorText = err.Error() }\n'
         '\t\ttraceAttempts = append(traceAttempts, offlineSeedDrainAttempt{Command:command, Error:errorText})\n\t\treturn err\n\t}\n'
         '\tdefer func() { offlineSeedOperation(i, "drain", "", traceAttempts, drainError) }()'),
        ('func (i *Instance) Reload(ctx context.Context, source string) error {\n\ti.mu.Lock()\n\tdefer i.mu.Unlock()',
         'func (i *Instance) Reload(ctx context.Context, source string) (reloadError error) {\n\ti.mu.Lock()\n\tdefer i.mu.Unlock()\n'
         '\tdefer func() { offlineSeedOperation(i, "reload", source, nil, reloadError) }()'),
    ]
    for old, new in replacements:
        if source.count(old) != 1:
            raise ValueError(f"runtime observer anchor no longer unique: {old[:100]!r}")
        source = source.replace(old, new, 1)
    return source + HELPERS


def collect(repo: Path, output: Path, timeout: int, trace_limit_mib: int = 256) -> dict:
    if not 1 <= trace_limit_mib <= 1024:
        raise ValueError("trace limit must be 1..1024 MiB")
    output.mkdir(parents=True, exist_ok=True)
    trace_path = output / "domain-seeds.jsonl"
    if trace_path.exists():
        raise ValueError(f"refusing to append to existing collection: {trace_path}")
    runtime_path = repo / "v2/internal/game/runtime.go"
    original = runtime_path.read_text()
    with tempfile.TemporaryDirectory(prefix="d1-mission-seeds-") as temporary:
        temporary_path = Path(temporary)
        instrumented = temporary_path / "runtime.go"
        instrumented.write_text(instrument_runtime(original))
        overlay = temporary_path / "overlay.json"
        overlay.write_text(json.dumps({"Replace": {str(runtime_path): str(instrumented)}}))
        command = ["go", "test", "-overlay", str(overlay), "./v2/internal/game",
                   "-json", "-count=1", f"-timeout={timeout}s"]
        environment = dict(os.environ, D1_OFFLINE_SEED_TRACE=str(trace_path),
                           D1_OFFLINE_SEED_LIMIT_BYTES=str(trace_limit_mib << 20))
        with (output / "go-test.jsonl").open("w") as test_output:
            try:
                completed = subprocess.run(command, cwd=repo, env=environment, stdout=test_output,
                                           stderr=subprocess.STDOUT, timeout=timeout + 30, check=False)
                return_code = completed.returncode
            except subprocess.TimeoutExpired:
                return_code = 124
    outcomes: dict[str, str] = {}
    for line in (output / "go-test.jsonl").read_text().splitlines():
        try:
            event = json.loads(line)
        except json.JSONDecodeError:
            continue
        if event.get("Action") in ("pass", "fail", "skip") and event.get("Test"):
            outcomes[event["Test"]] = event["Action"]
    truncated = False
    opens = events = errors = operation_errors = 0
    operations: dict[str, int] = {}
    if trace_path.exists():
        for line in trace_path.read_text().splitlines():
            row = json.loads(line)
            opens += row["kind"] == "open"
            events += row["kind"] == "event"
            errors += row["kind"] == "event" and bool(row.get("error"))
            operation_errors += row["kind"] in ("drain", "reload") and bool(row.get("error"))
            truncated |= row["kind"] == "truncated"
            if row["kind"] in ("drain", "reload"):
                operations[row["kind"]] = operations.get(row["kind"], 0) + 1
    manifest = {
        "scope": "existing synthetic game tests; no client/map feasibility established",
        "format_version": 2,
        "observed_operations": ["open", "dispatch", "drain", "reload"],
        "runtime_sha256": hashlib.sha256(original.encode()).hexdigest(),
        "collector_sha256": hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
        "command": ["go", "test", "-overlay", "<generated read-only overlay>",
                    "./v2/internal/game", "-json", "-count=1", f"-timeout={timeout}s"],
        "return_code": return_code, "trace_limit_bytes": trace_limit_mib << 20,
        "truncated": truncated, "opens": opens, "events": events,
        "operations": operations,
        "expected_or_unexpected_dispatch_errors": errors, "test_outcomes": outcomes,
        "expected_or_unexpected_operation_errors": operation_errors,
        "trace_sha256": hashlib.sha256(trace_path.read_bytes()).hexdigest() if trace_path.exists() else None,
    }
    (output / "collection.json").write_text(json.dumps(manifest, indent=2) + "\n")
    return manifest


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output-dir", type=Path, required=True)
    parser.add_argument("--timeout", type=int, default=300)
    parser.add_argument("--trace-limit-mib", type=int, default=256,
                        help="bounded trace size in MiB (default: 256)")
    args = parser.parse_args()
    if not 1 <= args.timeout <= 300:
        parser.error("--timeout must be 1..300 seconds")
    if not 1 <= args.trace_limit_mib <= 1024:
        parser.error("--trace-limit-mib must be 1..1024 MiB")
    repo = Path(__file__).resolve().parents[1]
    manifest = collect(repo, args.output_dir.resolve(), args.timeout, args.trace_limit_mib)
    print(json.dumps({key: manifest[key] for key in
                      ("return_code", "truncated", "opens", "events", "expected_or_unexpected_dispatch_errors")}))
    raise SystemExit(manifest["return_code"] or int(manifest["truncated"]))


if __name__ == "__main__":
    main()
