"""Render the existing private typed publisher with a finite Performance scope."""

import argparse
import hashlib
import json
from pathlib import Path
import sys

REPO = Path(__file__).resolve().parents[4]
sys.path.insert(0, str(REPO / "tools"))
import visual_semantics_probe


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--output-dir", type=Path, required=True)
    parser.add_argument("--server-source", type=Path, required=True)
    args = parser.parse_args()
    args.output_dir.mkdir(parents=True, exist_ok=False)
    own = Path(__file__).resolve().parent
    template_path = REPO / "tools/visual_semantics_probe.go.tmpl"
    source = template_path.read_text()
    replacements = [
        ("State      json.RawMessage\n}", "State      json.RawMessage\n\tActorState json.RawMessage\n}"),
        ("func (fixture *visualProbeFixture) apply(request visualSemanticsProbeRequest) (any, error) {",
         "func (fixture *visualProbeFixture) apply(request visualSemanticsProbeRequest) (any, error) {\n"
         "\tif err := performance057Request(request); err != nil {\n\t\treturn nil, err\n\t}"),
        ("\tcontextRecord := map[string]any{\"session_id\": session.id",
         "\tactorState, scopeErr := performance057Scope(session, core, request.Action != \"inspect\")\n"
         "\tif scopeErr != nil {\n\t\tsession.mu.Unlock()\n\t\treturn nil, scopeErr\n\t}\n"
         "\tcontextRecord := map[string]any{\"session_id\": session.id"),
        ("Domain: request.Domain, State: currentJSON}",
         "Domain: request.Domain, State: currentJSON, ActorState: actorState}"),
        ("\tcommand.PublicationGuard = visualProbePublicationGuard{Baseline: baseline}",
         "\tguard, err := newPerformance057Guard(baseline, currentJSON, command.State)\n"
         "\tif err != nil {\n\t\treturn nil, err\n\t}\n\tcommand.PublicationGuard = guard"),
        ("\tclock, world := core.publicationGameplayClock()\n"
         "\treturn clock.started && !clock.stopped && world != 0 && clock.worldID == world",
         "\t// This private F40 command has no activation or gameplay-clock field.\n"
         "\treturn core.Story != nil && core.Story.Started"),
    ]
    for before, after in replacements:
        assert source.count(before) == 1, before
        source = source.replace(before, after, 1)
    server_path = args.server_source.resolve()
    inputs = [template_path, server_path,
              own / "fixture057.go.txt", own / "publisher057.go.txt", Path(__file__)]
    pins = [dict(path=str(p.relative_to(REPO)), bytes=p.stat().st_size,
                 sha256=hashlib.sha256(p.read_bytes()).hexdigest()) for p in inputs]
    source_digest = hashlib.sha256(json.dumps(pins, sort_keys=True).encode()).hexdigest()
    source = source.replace("REQUEST_PATH_LITERAL", json.dumps("/run/probe/request057.json"))
    source = source.replace("RECEIPT_PATH_LITERAL", json.dumps("/run/probe/receipts057.jsonl"))
    source = source.replace("SOURCE_DIGEST_LITERAL", json.dumps(source_digest))
    server = server_path.read_text()
    assert server.count(visual_semantics_probe.REGISTRY_ORIGINAL) == 1
    server = server.replace(visual_semantics_probe.REGISTRY_ORIGINAL,
                            visual_semantics_probe.REGISTRY_FIXTURE, 1)
    (args.output_dir / "visual_semantics_probe_fixture.go").write_text(source)
    (args.output_dir / "server.go").write_text(server)
    (args.output_dir / "render-inputs057.json").write_text(json.dumps(
        dict(status="private render only; no runtime", source_digest=source_digest,
             inputs=pins, replacements=len(replacements)), indent=2) + "\n")
    print(json.dumps(dict(source_digest=source_digest, exact_hook_replacements=len(replacements))))


if __name__ == "__main__":
    main()
