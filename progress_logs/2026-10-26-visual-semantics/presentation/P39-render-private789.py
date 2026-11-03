"""Render the existing typed probe with only Dark Within F5 45 Source scope."""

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

SCOPE = r'''
func visualSourceRequest(request visualSemanticsProbeRequest) error {
	if request.Scope != "activity" || request.Domain != "sequence" || request.Catalog != "dark-within" ||
		request.Registry != 0x41d61614 || request.Family != 5 || request.SensorName != "seq_hive_wave_announce" {
		return fmt.Errorf("request is outside the exact Source45 controller")
	}
	if len(request.SetupState) != 0 || len(request.Parameters) != 0 {
		return fmt.Errorf("arbitrary setup and auxiliary fields are not allowed")
	}
	switch request.Action {
	case "inspect", "capture", "restore", "prime":
		if request.Field != "" || len(request.Value) != 0 {
			return fmt.Errorf("non-publish request carries a field mutation")
		}
	case "publish":
		switch request.Field {
		case "/Marker":
			var marker uint8
			if visualProbeDecode(request.Value, &marker) != nil || marker != 0 && marker != 255 {
				return fmt.Errorf("only ordinary Marker0 start and Marker255 stop are allowed")
			}
		case "/Source":
			var source SensorReference
			if visualProbeDecode(request.Value, &source) != nil || !visualSourceChoice(source) {
				return fmt.Errorf("only Source44:104 or the canonical null tuple is allowed")
			}
		default:
			return fmt.Errorf("only the exact Source choice or ordinary start/stop is allowed")
		}
	default:
		return fmt.Errorf("unsupported Source action")
	}
	return nil
}

func visualSourceChoice(source SensorReference) bool {
	return source == nullSensorReference() || source == (SensorReference{Registry: 0x41d61614, Family: 44, Index: 104})
}

func visualSourceAuthority(state missionSensorState) error {
	sequence, ok := state.(SequenceSensorState)
	if !ok || len(sequence.Arguments) != 0 || !visualSourceChoice(sequence.Source) ||
		(sequence.Marker != 0 || sequence.StartTick < 0) && (sequence.Marker != 255 || sequence.StartTick != -1) {
		return fmt.Errorf("controller lacks the exact zero-argument approved-Source start/stop shape")
	}
	return nil
}
'''

PRIME = r'''
	if request.Action == "prime" {
		// This is disclosed fixture setup, not a captured native constructor or
		// an experiment result. Publish the stopped shape through the same typed
		// writer even when this late controller has no retained authority yet.
		if request.ExpectedSessionID == "" || request.ExpectedSessionID != session.id {
			session.mu.Unlock()
			return nil, fmt.Errorf("prime requires the exact admitted session")
		}
		command := storySensorCommand{Role: 1, Registry: request.Registry, Name: request.SensorName, Family: 5}
		key, err := command.sensorKey(core.Catalog)
		if err != nil {
			session.mu.Unlock()
			return nil, err
		}
		current := core.MissionAuthority[key]
		if current != nil {
			if err := visualSourceAuthority(current); err != nil {
				session.mu.Unlock()
				return nil, err
			}
			if current.(SequenceSensorState).Marker != SequenceStoppedMarker {
				session.mu.Unlock()
				return nil, fmt.Errorf("prime cannot overwrite a retained active controller")
			}
		}
		baseline := visualProbeBaseline{Session: session, Core: core, Activity: activity,
			Generation: session.resourceJoinGeneration, Occurrence: core.PhaseScenes.occurrence,
			Epoch: wire.sensorEpoch, Current: *wire.current, Key: key, Domain: "sequence"}
		command.State = SequenceSensorState{StartTick: -1, Marker: SequenceStoppedMarker, Source: nullSensorReference()}
		command.PublicationGuard = visualProbePublicationGuard{Baseline: baseline, DeadlineUnixMilli: request.DeadlineUnixMilli}
		contextRecord["qualification_only"] = true
		contextRecord["prior_retained_authority"] = current
		contextRecord["requested"] = command.State
		fixture.receipt(map[string]any{"case_id": request.CaseID, "status": "planned",
			"request_sha256": fixture.RequestSHA, "planned_unix_milli": time.Now().UnixMilli(),
			"request": request, "result": contextRecord})
		session.mu.Unlock()
		ctx, cancel := visualProbeRequestContext(request)
		defer cancel()
		if err := activity.projectStoryCommands(ctx, "visual-probe/"+request.CaseID, []storySensorCommand{command}); err != nil {
			return contextRecord, err
		}
		session.mu.Lock()
		defer session.mu.Unlock()
		committed := core.MissionAuthority[key]
		contextRecord["committed"] = committed
		contextRecord["sensor_sequence_after"] = wire.sensorSequence
		contextRecord["response_context_after"] = wire.responseContext
		if err := visualSourceAuthority(committed); err != nil || committed.(SequenceSensorState).Marker != SequenceStoppedMarker {
			return contextRecord, fmt.Errorf("stopped setup did not retain its expected authority")
		}
		return contextRecord, nil
	}
'''


def digest(path):
    blob = path.read_bytes()
    return dict(path=str(path), bytes=len(blob), sha256=hashlib.sha256(blob).hexdigest())


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--source", type=Path, required=True)
    parser.add_argument("--inputs", type=Path, required=True)
    parser.add_argument("--manifest", type=Path, required=True)
    args = parser.parse_args()
    package = args.source / "v2/internal/bap"
    server = package / "server.go"
    if (package / "visual_semantics_probe_fixture.go").exists():
        raise SystemExit("isolated source already has a private probe")
    original = server.read_bytes()
    if original.decode().count(REGISTRY_ORIGINAL) != 1:
        raise SystemExit("NewRegistry insertion point differs")
    template = (args.inputs / "visual_semantics_probe.go.tmpl").read_text()
    tests = (args.inputs / "visual_semantics_probe_test.go.tmpl").read_text()
    rendered = template.replace("REQUEST_PATH_LITERAL", json.dumps("/run/server/source-request.json"))
    rendered = rendered.replace("RECEIPT_PATH_LITERAL", json.dumps("/run/evidence/server/source-receipts.jsonl"))
    rendered = rendered.replace("SOURCE_DIGEST_LITERAL", json.dumps("P39-private789/" + hashlib.sha256(template.encode()).hexdigest()))
    anchor = "func (fixture *visualProbeFixture) apply(request visualSemanticsProbeRequest) (any, error) {\n"
    assert rendered.count(anchor) == 1
    rendered = rendered.replace(anchor, anchor + "\tif err := visualSourceRequest(request); err != nil {\n\t\treturn nil, err\n\t}\n", 1)
    anchor = '\tcontextRecord := map[string]any{"session_id": session.id'
    assert rendered.count(anchor) == 1
    admission = '\tif core.Selection != darkWithinActivity || wire.current.Index != 64 {\n\t\tsession.mu.Unlock()\n\t\treturn nil, errVisualProbePending\n\t}\n'
    rendered = rendered.replace(anchor, admission + anchor, 1)
    anchor = '\tif request.Action == "inspect" {\n'
    assert rendered.count(anchor) == 1
    rendered = rendered.replace(anchor, PRIME + anchor, 1)
    anchor = "\tcurrentJSON, err := json.Marshal(current)"
    assert rendered.count(anchor) == 1
    rendered = rendered.replace(anchor, "\tif err := visualSourceAuthority(current); err != nil {\n\t\tsession.mu.Unlock()\n\t\treturn nil, err\n\t}\n" + anchor, 1)
    rendered += SCOPE
    anchor = 'Scope: "activity", Domain: "objective",\n\t\tExpectedSessionID: "absent-admission"'
    assert tests.count(anchor) == 1
    tests = tests.replace(anchor, 'Scope: "activity", Domain: "sequence", Catalog: "dark-within", Registry: 0x41d61614, Family: 5,\n\t\tSensorName: "seq_hive_wave_announce", Field: "/Marker", Value: json.RawMessage("255"),\n\t\tExpectedSessionID: "absent-admission"', 1)
    paths = [server, package / "visual_semantics_probe_fixture.go", package / "visual_semantics_probe_fixture_test.go",
             package / "visual_source_scope_test.go"]
    server.unlink()  # The immutable production stage may share these inodes.
    server.write_text(original.decode().replace(REGISTRY_ORIGINAL, REGISTRY_PRIVATE, 1))
    paths[1].write_text(rendered)
    paths[2].write_text(tests)
    paths[3].write_bytes((args.inputs / "P39-private-scope790.go").read_bytes())
    subprocess.run(["gofmt", "-w", *map(str, paths)], check=True)
    receipt = dict(id="P39-private789", source=str(args.source), production_server_preimage_sha256=hashlib.sha256(original).hexdigest(),
                   template=digest(args.inputs / "visual_semantics_probe.go.tmpl"),
                   test_template=digest(args.inputs / "visual_semantics_probe_test.go.tmpl"),
                   selected=[digest(path) for path in paths],
                   scope="Private ordinary typed publisher. Only Dark Within45; Source44:104/null plus ordinary Marker0/255; disclosed stopped prime, capture and guarded original restore. No direct native mutation.")
    args.manifest.write_text(json.dumps(receipt, indent=2) + "\n")
    print(json.dumps(receipt))


if __name__ == "__main__":
    main()
