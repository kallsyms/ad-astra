#!/usr/bin/env python3
"""Install the typed visual-semantics fixture into an isolated source copy.

This never patches the checkout containing this tool. The installed ticker has
no HTTP endpoint or production option: its request/receipt paths are constants
in the disposable server binary. Requests use ordinary typed story publication.
"""

from __future__ import annotations

import argparse
import hashlib
import json
import subprocess
from pathlib import Path


REGISTRY_ORIGINAL = """func NewRegistry() *Registry {
	return &Registry{
		sessions:  make(map[string]*Session),
		startedAt: time.Now(),
	}
}"""

REGISTRY_FIXTURE = """func NewRegistry() *Registry {
	registry := &Registry{
		sessions:  make(map[string]*Session),
		startedAt: time.Now(),
	}
	startVisualSemanticsProbe(registry)
	return registry
}"""


def sha256(blob: bytes) -> str:
    return hashlib.sha256(blob).hexdigest()


def install(args: argparse.Namespace) -> None:
    checkout = Path(__file__).resolve().parents[1]
    source = Path(args.source_root).resolve()
    if source == checkout:
        raise SystemExit("use an isolated source copy, not the tool's checkout")
    server = source / "v2/internal/bap/server.go"
    fixture = source / "v2/internal/bap/visual_semantics_probe_fixture.go"
    fixture_test = source / "v2/internal/bap/visual_semantics_probe_fixture_test.go"
    if fixture.exists():
        raise SystemExit(f"fixture already exists: {fixture}")
    original = server.read_bytes()
    text = original.decode()
    if text.count(REGISTRY_ORIGINAL) != 1:
        raise SystemExit("NewRegistry differs from the reviewed insertion point")
    template = Path(__file__).with_name("visual_semantics_probe.go.tmpl").read_text()
    test_template = Path(__file__).with_name("visual_semantics_probe_test.go.tmpl").read_text()
    rendered = template.replace("REQUEST_PATH_LITERAL", json.dumps(args.request_path))
    rendered = rendered.replace("RECEIPT_PATH_LITERAL", json.dumps(args.receipt_path))
    rendered = rendered.replace("SOURCE_DIGEST_LITERAL", json.dumps(args.source_digest))
    patched = text.replace(REGISTRY_ORIGINAL, REGISTRY_FIXTURE, 1).encode()
    manifest = {
        "format_version": 1,
        "source_root": str(source),
        "source_digest": args.source_digest,
        "request_path": args.request_path,
        "receipt_path": args.receipt_path,
        "server_original_sha256": sha256(original),
        "server_fixture_sha256": sha256(patched),
        "fixture_sha256": sha256(rendered.encode()),
        "template_sha256": sha256(template.encode()),
        "test_template_sha256": sha256(test_template.encode()),
        "isolation": "private source copy; no production flags or API",
    }
    fixture.write_text(rendered)
    fixture_test.write_text(test_template)
    server.write_bytes(patched)
    subprocess.run(["gofmt", "-w", str(server), str(fixture), str(fixture_test)], check=True)
    manifest["server_fixture_sha256"] = sha256(server.read_bytes())
    manifest["fixture_sha256"] = sha256(fixture.read_bytes())
    manifest["fixture_test_sha256"] = sha256(fixture_test.read_bytes())
    Path(args.manifest).write_text(json.dumps(manifest, indent=2) + "\n")
    print(json.dumps(manifest, indent=2))


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source-root", required=True)
    parser.add_argument("--source-digest", required=True)
    parser.add_argument("--request-path", required=True)
    parser.add_argument("--receipt-path", required=True)
    parser.add_argument("--manifest", required=True)
    install(parser.parse_args())


if __name__ == "__main__":
    main()
