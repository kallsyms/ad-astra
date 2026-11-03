#!/usr/bin/env python3
"""Prepare a finite Results display trial in an isolated EPYC source copy."""

import difflib
import hashlib
import json
from pathlib import Path
import shutil
import subprocess


BUILD = Path("/home/nickgregory/d1-visual-semantics-20261026/presentation/build-results-team001")
NORMAL = Path("/home/nickgregory/d1-visual-semantics-20261026/actors/build-crota-shield001/source")
PREVIOUS = Path("/tmp/d1-visual-semantics-20261026/presentation-results-v6-source")
PACKAGE = Path("v2/internal/bap")


def sha(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def replace_once(text, before, after):
    assert text.count(before) == 1, before[:100]
    return text.replace(before, after, 1)


def main():
    BUILD.mkdir(parents=True, exist_ok=False)
    source = BUILD / "source"
    shutil.copytree(NORMAL, source, ignore=shutil.ignore_patterns("._*", ".DS_Store"))
    original = {}
    for name in ("visual_semantics_probe_fixture.go", "visual_semantics_results_fixture.go"):
        old = PREVIOUS / PACKAGE / name
        original[name] = {"path": str(old), "sha256": sha(old)}
        shutil.copyfile(old, source / PACKAGE / name)
    server = source / PACKAGE / "server.go"
    before_server = server.read_text()
    after_server = replace_once(before_server,
        "func NewRegistry() *Registry {\n\treturn &Registry{\n\t\tsessions:  make(map[string]*Session),\n\t\tstartedAt: time.Now(),\n\t}\n}",
        "func NewRegistry() *Registry {\n\tregistry := &Registry{\n\t\tsessions:  make(map[string]*Session),\n\t\tstartedAt: time.Now(),\n\t}\n\tstartVisualSemanticsProbe(registry)\n\treturn registry\n}")
    server.write_text(after_server)
    global_file = source / PACKAGE / "activity_global_definition.go"
    before_global = global_file.read_text()
    after_global = replace_once(before_global, "\tcopy(s.ActivityIdentifier[:], d.ActivityIdentifier)",
        "\t// Private synthetic Results fixture: retain Restoration/world identity;\n"
        "\t// use installed node95/variant0 to select its authored team scoreboard.\n"
        "\tif d.ActivityIndex == 163 {\n\t\ts.Unknown62A, s.Unknown62C = 95, 0\n\t}\n"
        "\tcopy(s.ActivityIdentifier[:], d.ActivityIdentifier)")
    global_file.write_text(after_global)
    framework = source / PACKAGE / "visual_semantics_probe_fixture.go"
    text = framework.read_text().replace("/run/server/visual-probe/", "/run/evidence/probe/")
    text = text.replace('"c3faedefcc58f0a0f5ae0cef5f372ff08af4d67a7598bc02b76adf0d3bbd1659"',
                        '"665681c61aee75ac35c3793f83657f6e447ae65be439905c29dd7af1f2a9896f"')
    text = text.replace('strings.HasPrefix(request.CaseID, "P03-STATS-012-slot")',
                        'strings.HasPrefix(request.CaseID, "P15-RESULTS-TEAM001-")')
    marker = '\tif request.Action == "inspect" {\n'
    text = replace_once(text, marker,
        '\tif request.Domain != "scoreboard" && request.Domain != "lifetime" {\n'
        '\t\tsession.mu.Unlock()\n\t\treturn nil, fmt.Errorf("private Results trial domain refused")\n\t}\n'
        '\tif request.Action == "publish" && !visualResultsTeamField(request.Field) {\n'
        '\t\tsession.mu.Unlock()\n\t\treturn nil, fmt.Errorf("private Results trial field refused")\n\t}\n' + marker)
    framework.write_text(text)
    results = source / PACKAGE / "visual_semantics_results_fixture.go"
    text = results.read_text().replace('"P03-STATS-012-results-setup"', '"P15-RESULTS-TEAM001-results-setup"')
    text = text.replace('"results-fixture-012"', '"results-fixture-team001"')
    text = text.replace('strings.HasPrefix(request.CaseID, "P03-STATS-012-slot")',
                        'strings.HasPrefix(request.CaseID, "P15-RESULTS-TEAM001-")')
    start = text.index('\tparts := strings.Split(request.Field, "/")')
    end = text.index('\tvar current, captured ActivityScoreboard', start)
    text = text[:start] + ('\tif !visualResultsTeamField(request.Field) {\n'
                          '\t\treturn nil, nil, nil, fmt.Errorf("Results clock allowance requires one finite qualified field")\n\t}\n') + text[end:]
    text = text.replace('\n\t"strconv"', '')
    text += '''
// These are the only preplanned one-field contrasts. Setup is a disclosed
// complete display fixture; unrelated domains and paths cannot publish here.
func visualResultsTeamField(field string) bool {
	switch field {
	case "/Teams/0/Statistics/0", "/Teams/0/Team":
		return true
	default:
		return false
	}
}
'''
    results.write_text(text)
    private_test = source / PACKAGE / "visual_semantics_team_fixture_test.go"
    private_test.write_text('''package bap

import "testing"

func TestVisualResultsTeamFiniteFields(t *testing.T) {
	for _, field := range []string{"/Teams/0/Statistics/0", "/Teams/0/Team"} {
		if !visualResultsTeamField(field) { t.Fatalf("planned field refused: %s", field) }
	}
	for _, field := range []string{"/Totals/0", "/Players/0/Statistics/0", "/Teams/1/Team", "/Teams/0/Statistics/1", ""} {
		if visualResultsTeamField(field) { t.Fatalf("unplanned field admitted: %s", field) }
	}
}
''')
    inherited_tests = source / PACKAGE / "visual_semantics_results_fixture_test.go"
    text = (PREVIOUS / PACKAGE / inherited_tests.name).read_text()
    text = text.replace('"P03-STATS-012-slot0-B"', '"P15-RESULTS-TEAM001-stat-B"')
    text = text.replace('Field: "/Players/0/Statistics/0"', 'Field: "/Teams/0/Statistics/0"')
    text = replace_once(text,
        'board := ActivityScoreboard{Players: &players, ClockReference:',
        'teams := []ActivityScoreboardTeam{{Team: resourcePointer(int8(0)), Statistics: zeroScoreboardStatistics(3)}}\n'
        '\tboard := ActivityScoreboard{Players: &players, Teams: &teams, ClockReference:')
    inherited_tests.write_text(text)
    selected = [server, global_file, framework, results, private_test, inherited_tests]
    subprocess.run(["gofmt", "-w", *map(str, selected)], check=True)
    differences = []
    for path in selected:
        relative = path.relative_to(source)
        old = NORMAL / relative
        original_text = old.read_text() if old.exists() else ""
        differences.extend(difflib.unified_diff(original_text.splitlines(True), path.read_text().splitlines(True),
                                               fromfile=str(relative), tofile=str(relative)))
    (BUILD / "private-results001.diff").write_text("".join(differences))
    sidecars = list(source.rglob("._*"))
    assert not sidecars
    embeds = list((source / PACKAGE / "content").glob("*_sensor_catalog.json"))
    for path in embeds:
        json.loads(path.read_text())
    report = {"source": str(source), "normal_source": str(NORMAL), "inherited_helpers": original,
              "private_files": {str(p.relative_to(source)): sha(p) for p in selected},
              "diff_sha256": sha(BUILD / "private-results001.diff"), "sensor_catalog_json_count": len(embeds),
              "appledouble_count": len(sidecars), "runtime_started": False,
              "fixture": {"ActiveActivityIndex": 163, "Unknown62A": 95, "Unknown62C": 0,
                          "scope": "synthetic UI setup; no mission completion/rewards or Unknown62 audit"}}
    (BUILD / "source-preparation001.json").write_text(json.dumps(report, indent=2) + "\n")
    print(json.dumps(report, indent=2))


if __name__ == "__main__":
    main()
