#!/usr/bin/env python3
"""Render the private twelve-step device adapter; never edit production files."""
import hashlib
import json
from pathlib import Path

HERE = Path(__file__).resolve().parent
OLD = HERE.parents[1] / "actors/f4-immediate001/source009"


def replace_once(text, before, after):
    if text.count(before) != 1:
        raise ValueError("private source preimage is missing or ambiguous: " + before[:70])
    return text.replace(before, after)


def render():
    result = {}
    names = ("visual_semantics_probe_fixture", "visual_device_immediate_fixture",
             "visual_device_immediate_publisher", "visual_device_immediate_test")
    for name in names:
        text = (OLD / (name + ".go.txt")).read_text()
        text = text.replace("deviceImmediate", "deviceChannels").replace("DeviceImmediate", "DeviceChannels")
        text = text.replace("DEVICE_IMMEDIATE", "DEVICE_CHANNELS").replace("ACTORS-F4-IMMEDIATE-", "ACTORS-F4-CHANNELS-")
        text = text.replace("device-immediate", "device-channels")
        result[name.replace("device_immediate", "device_channels")] = text

    name = "visual_device_channels_publisher"
    text = result[name]
    start = text.index("func deviceChannelsFields(")
    stop = text.index("\nfunc deviceChannelsRequest", start)
    text = text[:start] + '''func deviceChannelsFields(step int) (ObjectArgumentFields, error) {
	if step < 0 || step > 12 {
		return ObjectArgumentFields{}, fmt.Errorf("completed twelve-step device sequence")
	}
	fields := ObjectArgumentFields{Channel0Revision: 1, Channel0Target: 1,
		Channel1Revision: 1, Channel2Revision: 1, Channel2Target: 1}
	for channel := 0; channel < 2; channel++ {
		phase := step - channel*6
		if phase <= 0 { continue }
		if phase > 6 { phase = 6 }
		revision, immediate, target := int32(1), int32(0), float32(1-channel)
		switch phase {
		case 1: revision = 2
		case 2: revision, target = 2, 1-target
		case 3: revision, target = 3, 1-target
		case 4: revision = 4
		case 5: revision, immediate, target = 5, 1, 1-target
		case 6: revision = 6
		}
		if channel == 0 {
			fields.Channel0Revision, fields.Channel0ImmediateRevision, fields.Channel0Target = revision, immediate, target
		} else {
			fields.Channel1Revision, fields.Channel1ImmediateRevision, fields.Channel1Target = revision, immediate, target
		}
	}
	return fields, nil
}
''' + text[stop:]
    text = text.replace('\n\t"math"', '')
    old = '''session.registryAccountID() != "generated-destination" || len(session.server.LocalAccountBindings) != 1 ||
		session.server.LocalAccountBindings["172.30.234.20"] != "generated-destination" || connectionHost(session.remote) != "172.30.234.20" ||'''
    new = '''!deviceChannelsLocalBinding(session) ||'''
    text = replace_once(text, old, new)
    marker = "func deviceChannelsScope(session *Session, core *selectedAccountCore) ([]byte, error) {"
    helper = '''// A future deployment uses its actual one-account local binding. No historical
// host subnet, display name or anonymous fallback authorizes this private probe.
func deviceChannelsLocalBinding(session *Session) bool {
	if session == nil || session.server == nil || len(session.server.LocalAccountBindings) != 1 { return false }
	account := session.registryAccountID()
	return account == "generated-destination" && session.server.LocalAccountBindings[connectionHost(session.remote)] == account
}

'''
    text = replace_once(text, marker, helper + marker)
    text = text.replace("baseline.DeviceStep >= 4", "baseline.DeviceStep >= 12")
    text = text.replace("baseline.DeviceStep < 3", "baseline.DeviceStep < 11")
    text = text.replace("three ordered device publications required", "eleven ordered device publications required")
    text = text.replace("three ordered", "eleven ordered")
    text = replace_once(text, " || math.Float32bits(fields.Channel0Target) != 0 || math.Float32bits(fields.Channel1Target) != 0", "")
    result[name] = text

    name = "visual_semantics_probe_fixture"
    text = result[name]
    old_digest = '6d747a7222ddd2a295e722434e80fbe62419d0c4cbe3f9bff563be3f8c4b0049'
    text = replace_once(text, old_digest, 'SOURCE110_DIGEST')
    result[name] = text

    name = "visual_device_channels_fixture"
    text = result[name]
    old = "state.Arguments = []ObjectInitialArgument{{Fields: &ObjectArgumentFields{Channel2Revision: 1, Channel2Target: 1}}}"
    new = "fields, err := deviceChannelsFields(0)\n\t\t\tif err != nil { return err }\n\t\t\tstate.Arguments = []ObjectInitialArgument{{Fields: &fields}}"
    text = replace_once(text, old, new)
    text = text.replace("one car-b upper-door comparison", "one car-b upper-door channel0/1 native comparison")
    result[name] = text

    name = "visual_device_channels_test"
    text = result[name]
    text = text.replace('for step, action := range []string{"publish", "publish", "publish", "restore"} {', '''for step := 0; step < 12; step++ {
		action := "publish"
		if step == 11 { action = "restore" }''')
    text = text.replace('DeviceStep != 4', 'DeviceStep != 12')
    # Counter-specific assertions in the old channel2-only test are replaced by
    # independent nine-field expectations below, not relabeled as new evidence.
    text = text.replace('before.Arguments[0].Fields.Channel2Revision != 1 || before.Arguments[0].Fields.Channel2Target != 1',
                        'before.Arguments[0].Fields.Channel0Revision != 1 || before.Arguments[0].Fields.Channel1Revision != 1 || before.Arguments[0].Fields.Channel2Target != 1')
    result[name] = text

    digest = hashlib.sha256("".join(result[name] for name in sorted(result)).encode()).hexdigest()
    result['visual_semantics_probe_fixture'] = result['visual_semantics_probe_fixture'].replace('SOURCE110_DIGEST', digest)
    output = HERE / "runnable110/source"
    output.mkdir(parents=True, exist_ok=False)
    manifest = []
    for name, text in result.items():
        path = output / (name + ".go.txt")
        path.write_text(text)
        manifest.append(dict(path=str(path.relative_to(HERE)), bytes=path.stat().st_size,
                             sha256=hashlib.sha256(path.read_bytes()).hexdigest()))
    (output.parent / "render110.json").write_text(json.dumps(dict(
        source="accepted actor116 source009, private adapter successor only", source_digest=digest,
        digest_method="SHA256 concatenated rendered source in sorted filename order with SOURCE110_DIGEST sentinel before replacement", files=manifest,
        scope="twelve channel0/1 typed native quantitative controls; no pixel claim or runtime"), indent=2) + "\n")


if __name__ == "__main__":
    render()
