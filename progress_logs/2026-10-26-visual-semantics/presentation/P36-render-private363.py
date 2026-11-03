#!/usr/bin/env python3
"""Render the existing typed publisher with the exact F5 argument scope only."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess


REGISTRY_ORIGINAL = """func NewRegistry() *Registry {
	return &Registry{
		sessions:  make(map[string]*Session),
		startedAt: time.Now(),
	}
}"""
REGISTRY_PRIVATE = REGISTRY_ORIGINAL.replace("return &Registry{", "registry := &Registry{").replace(
    "\n}", "\n\tstartVisualSemanticsProbe(registry)\n\treturn registry\n}")

REQUEST_GUARD = r'''
func visualF5Request(request visualSemanticsProbeRequest) error {
	if request.Scope != "activity" || request.Domain != "sequence" || request.Catalog != "dark-within" ||
		request.Registry != 0x8bd80dbe || request.Family != 5 || request.SensorName != "seq_m_cue1" {
		return fmt.Errorf("request does not name the one qualified F5 controller")
	}
	if len(request.SetupState) != 0 || len(request.Parameters) != 0 {
		return fmt.Errorf("F5 fixture has no setup or auxiliary mutation")
	}
	switch request.Action {
	case "inspect", "capture", "restore":
		if request.Field != "" || len(request.Value) != 0 {
			return fmt.Errorf("non-publish request carries a field mutation")
		}
	case "publish":
		var mask uint32
		if request.Field != "/Arguments/0" || visualProbeDecode(request.Value, &mask) != nil || mask != 1 && mask != 2 {
			return fmt.Errorf("only Arguments[0] mask1 or mask2 is allowed")
		}
	default:
		return fmt.Errorf("unsupported F5 action")
	}
	return nil
}

func visualF5Authority(state missionSensorState, capture bool) error {
	sequence, ok := state.(SequenceSensorState)
	if !ok || sequence.Marker != 0 || sequence.StartTick < 0 || sequence.Source != nullSensorReference() || len(sequence.Arguments) != 1 {
		return fmt.Errorf("F5 authority lacks the established active one-slot null-source shape")
	}
	mask := sequence.Arguments[0]
	if capture && mask != 3 || !capture && mask != 1 && mask != 2 && mask != 3 {
		return fmt.Errorf("F5 authority is outside the original3/contrast1/2 masks")
	}
	return nil
}
'''

BASELINE_GUARD = r'''
	// Restoration must not overwrite a later ordinary controller change.
	currentControl, currentErr := visualProbePatch(currentJSON, "/Arguments/0", json.RawMessage("null"))
	baselineControl, baselineErr := visualProbePatch(baseline.State, "/Arguments/0", json.RawMessage("null"))
	if currentErr != nil || baselineErr != nil || !bytes.Equal(currentControl, baselineControl) {
		session.mu.Unlock()
		return nil, fmt.Errorf("F5 companions changed after capture")
	}
'''


def digest(path):
    blob = path.read_bytes()
    return {"path": str(path), "bytes": len(blob), "sha256": hashlib.sha256(blob).hexdigest()}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", required=True)
    parser.add_argument("--inputs", required=True)
    parser.add_argument("--manifest", required=True)
    args = parser.parse_args()
    source, inputs = Path(args.source), Path(args.inputs)
    package = source / "v2/internal/bap"
    server = package / "server.go"
    assert not (package / "visual_semantics_probe_fixture.go").exists()
    original = server.read_bytes()
    assert original.decode().count(REGISTRY_ORIGINAL) == 1
    template = (inputs / "visual_semantics_probe.go.tmpl").read_text()
    tests = (inputs / "visual_semantics_probe_test.go.tmpl").read_text()
    template_sha = hashlib.sha256(template.encode()).hexdigest()
    rendered = template.replace("REQUEST_PATH_LITERAL", json.dumps("/run/server/f5-request.json"))
    rendered = rendered.replace("RECEIPT_PATH_LITERAL", json.dumps("/run/evidence/server/f5-receipts.jsonl"))
    rendered = rendered.replace("SOURCE_DIGEST_LITERAL", json.dumps("P36-private363/" + template_sha))
    anchor = "func (fixture *visualProbeFixture) apply(request visualSemanticsProbeRequest) (any, error) {\n"
    assert rendered.count(anchor) == 1
    rendered = rendered.replace(anchor, anchor + "\tif err := visualF5Request(request); err != nil {\n\t\treturn nil, err\n\t}\n", 1)
    anchor = "\tcurrentJSON, err := json.Marshal(current)"
    assert rendered.count(anchor) == 1
    rendered = rendered.replace(anchor, "\tif err := visualF5Authority(current, request.Action == \"capture\"); err != nil {\n\t\tsession.mu.Unlock()\n\t\treturn nil, err\n\t}\n" + anchor, 1)
    anchor = "\n\tsession.mu.Unlock()\n\tvar desired []byte"
    assert rendered.count(anchor) == 1
    rendered = rendered.replace(anchor, BASELINE_GUARD + anchor, 1)
    rendered += REQUEST_GUARD
    # Keep the existing missing-admission test on the now-restricted domain.
    anchor = 'Scope: "activity", Domain: "objective",\n\t\tExpectedSessionID: "absent-admission"'
    assert tests.count(anchor) == 1
    tests = tests.replace(anchor, 'Scope: "activity", Domain: "sequence", Catalog: "dark-within",\n\t\tRegistry: 0x8bd80dbe, Family: 5, SensorName: "seq_m_cue1", Field: "/Arguments/0", Value: json.RawMessage("1"), ExpectedSessionID: "absent-admission"', 1)
    paths = [server, package / "visual_semantics_probe_fixture.go", package / "visual_semantics_probe_fixture_test.go",
             package / "visual_f5_scope_test.go"]
    server.unlink()  # source may be a hardlink to the immutable production base.
    server.write_text(original.decode().replace(REGISTRY_ORIGINAL, REGISTRY_PRIVATE, 1))
    paths[1].write_text(rendered)
    paths[2].write_text(tests)
    paths[3].write_bytes((inputs / "P36-private-scope364.go").read_bytes())
    subprocess.run(["gofmt", "-w", *map(str, paths)], check=True)
    manifest = {"id": "P36-private363", "source": str(source), "production_server_preimage_sha256": hashlib.sha256(original).hexdigest(),
                "template": digest(inputs / "visual_semantics_probe.go.tmpl"), "test_template": digest(inputs / "visual_semantics_probe_test.go.tmpl"),
                "selected": [digest(path) for path in paths], "scope": "Private ordinary typed publisher; only exact F5 Arguments[0] masks1/2; full original authority restore; no setup/native/audio/cache mutation"}
    Path(args.manifest).write_text(json.dumps(manifest, indent=2) + "\n")
    print(json.dumps({"id": manifest["id"], "selected": manifest["selected"]}))


if __name__ == "__main__":
    main()
