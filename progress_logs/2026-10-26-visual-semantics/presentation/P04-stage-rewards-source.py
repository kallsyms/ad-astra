#!/usr/bin/env python3
"""Stage only the reviewed private Results framework and typed Rewards path."""

import hashlib
import json
from pathlib import Path
import shutil
import subprocess


BASE = Path("/tmp/d1-visual-semantics-20261026")
SOURCE = BASE / "presentation-rewards-source"
PREVIOUS = BASE / "presentation-results-v6-source"
PACKAGE = Path("v2/internal/bap")
EVIDENCE = Path("/mnt/srv/tmp/d1-visual-semantics-20261026/presentation/trial-001/server/P04-fixture-001")


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def replace_once(text, before, after):
    assert text.count(before) == 1, before[:100]
    return text.replace(before, after, 1)


def main():
    manifest = json.loads(Path("/mnt/srv/tmp/d1-visual-semantics-20261026/infrastructure/baseline-manifest.json").read_text())
    for row in manifest["files"]:
        assert digest(SOURCE / row["path"]) == row["sha256"], row["path"]
    names = ["visual_semantics_probe_fixture.go", "visual_semantics_probe_fixture_test.go",
             "visual_semantics_results_fixture.go", "visual_semantics_results_fixture_test.go"]
    inherited = {name: digest(PREVIOUS / PACKAGE / name) for name in names}
    for name in names:
        if (SOURCE / PACKAGE / name).exists():
            assert digest(SOURCE / PACKAGE / name) == inherited[name]
        shutil.copyfile(PREVIOUS / PACKAGE / name, SOURCE / PACKAGE / name)
    server = SOURCE / PACKAGE / "server.go"
    text = server.read_text()
    text = replace_once(text, '''func NewRegistry() *Registry {
	return &Registry{
		sessions:  make(map[string]*Session),
		startedAt: time.Now(),
	}
}''', '''func NewRegistry() *Registry {
	registry := &Registry{
		sessions:  make(map[string]*Session),
		startedAt: time.Now(),
	}
	startVisualSemanticsProbe(registry)
	return registry
}''')
    server.write_text(text)
    framework = SOURCE / PACKAGE / names[0]
    text = framework.read_text().replace("/run/server/visual-probe/", "/run/server/visual-probe-rewards-001/")
    text = replace_once(text, 'case "scoreboard":', 'case "scoreboard", "rewards":')
    marker = '\tif request.Action == "capture" {\n'
    insertion = '''	if request.Domain == "rewards" {
		candidate := visualProbeBaseline{Session: session, Core: core, Activity: activity,
			Generation: session.resourceJoinGeneration, Occurrence: core.PhaseScenes.occurrence, Epoch: wire.sensorEpoch,
			Current: *wire.current, Key: key, Domain: request.Domain, State: currentJSON}
		if err := validateVisualRewardsRequest(request); err != nil {
			session.mu.Unlock()
			return nil, err
		}
		if err := validateVisualRewardsScope(session, core, candidate); err != nil {
			session.mu.Unlock()
			return nil, err
		}
	}
'''
    text = replace_once(text, marker, insertion + marker)
    text = replace_once(text, '\tvar desired []byte\n\tswitch request.Action {', '''	var desired []byte
	var publicationGuard storyPublicationGuard = visualProbePublicationGuard{Baseline: baseline}
	if request.Domain == "rewards" {
		desired, publicationGuard, err = visualRewardsDesired(request, baseline, currentJSON, contextRecord)
	} else {
	switch request.Action {''')
    text = replace_once(text, '\tdefault:\n\t\treturn nil, fmt.Errorf("unsupported action")\n\t}\n',
                        '\tdefault:\n\t\treturn nil, fmt.Errorf("unsupported action")\n\t}\n\t}\n')
    text = replace_once(text, '\tcommand.PublicationGuard = visualProbePublicationGuard{Baseline: baseline}',
                        '\tcommand.PublicationGuard = publicationGuard')
    framework.write_text(text)
    results = SOURCE / PACKAGE / "visual_semantics_results_fixture.go"
    text = results.read_text().replace('"P03-STATS-012-results-setup"', '"P04-REWARDS-001-results-setup"')
    text = text.replace('"results-fixture-012"', '"results-fixture-rewards-001"')
    results.write_text(text)
    for template, name in [("P04-rewards-vector.go.tmpl", "visual_semantics_rewards_fixture.go"),
                           ("P04-rewards-vector-test.go.tmpl", "visual_semantics_rewards_fixture_test.go")]:
        shutil.copyfile(BASE / template, SOURCE / PACKAGE / name)
    files = [server] + [SOURCE / PACKAGE / name for name in names] + [SOURCE / PACKAGE / name for name in
            ["visual_semantics_rewards_fixture.go", "visual_semantics_rewards_fixture_test.go"]]
    gofmt = "/home/nickgregory/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.26.3.linux-amd64/bin/gofmt"
    subprocess.run([gofmt, "-w"] + list(map(str, files)), check=True)
    report = {"source": str(SOURCE), "frozen_source_digest": manifest["source_digest"], "baseline_files_verified": len(manifest["files"]),
              "inherited_framework_file_hashes": inherited,
              "private_source_hashes": {str(path.relative_to(SOURCE)): digest(path) for path in files},
              "scope": "staged source/tests only; no serving build or runtime"}
    with (EVIDENCE / "rewards-private-source-receipt001.json").open("x") as stream:
        stream.write(json.dumps(report, indent=2) + "\n")
    print(json.dumps(report, indent=2))


if __name__ == "__main__":
    main()
