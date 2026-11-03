#!/usr/bin/env python3
"""Render the current deadline-guarded template with one qualified cursor adapter."""
import argparse
import json
from pathlib import Path


def replace_once(source, old, new):
    if source.count(old) != 1:
        raise ValueError("private template seam changed")
    return source.replace(old, new)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--template", type=Path, required=True)
    parser.add_argument("--output", type=Path, required=True)
    parser.add_argument("--source-digest", required=True)
    args = parser.parse_args()
    if args.output.exists() or len(args.source_digest) != 64:
        raise ValueError("new output and exact source digest required")
    source = args.template.read_text()
    source = source.replace("REQUEST_PATH_LITERAL", json.dumps("/run/probe/request.json"))
    source = source.replace("RECEIPT_PATH_LITERAL", json.dumps("/run/probe/receipts.jsonl"))
    source = source.replace("SOURCE_DIGEST_LITERAL", json.dumps(args.source_digest))
    source = replace_once(
        source, '\tcase "object":\n\t\tstate = &ObjectInitialState{}',
        '\tcase "object":\n\t\tstate = &ObjectInitialState{}\n'
        '\tcase visualProbeCrotaToggleDomain:\n'
        '\t\treturn visualProbeCrotaToggleState(blob)')
    source = replace_once(
        source, '\tif request.Action == "capture" {',
        '\tif request.Domain == visualProbeCrotaToggleDomain {\n'
        '\t\tif err := visualProbeValidateCrotaToggle(request, session, core, currentJSON); err != nil {\n'
        '\t\t\tsession.mu.Unlock()\n\t\t\treturn nil, err\n\t\t}\n\t}\n'
        '\tif request.Action == "capture" {')
    source = replace_once(
        source, '\tcommand.PublicationGuard = visualProbePublicationGuard{Baseline: baseline, DeadlineUnixMilli: request.DeadlineUnixMilli}',
        '\tcommand.PublicationGuard = visualProbePublicationGuard{Baseline: baseline, DeadlineUnixMilli: request.DeadlineUnixMilli}\n'
        '\tif request.Domain == visualProbeCrotaToggleDomain {\n'
        '\t\tcommand.PublicationGuard, err = newVisualProbeCrotaToggleGuard(baseline, currentJSON, command.State, request.DeadlineUnixMilli)\n'
        '\t\tif err != nil {\n\t\t\treturn nil, err\n\t\t}\n\t}')
    args.output.write_text(source)


if __name__ == "__main__":
    main()
