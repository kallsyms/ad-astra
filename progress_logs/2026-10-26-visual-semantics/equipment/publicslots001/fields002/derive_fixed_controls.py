#!/usr/bin/env python3
"""Derive two fixed recipient controls from the reviewed PublicSlots adapter."""

from pathlib import Path
import hashlib
import json
import subprocess


HERE = Path(__file__).resolve().parent
PRIOR = HERE.parent
INPUTS = {
    "private_fixture.go.tmpl": "d62b085ec36e34c3f2aca7d3d4342922ae8a94757940c2bb9ac8107483258024",
    "private_scope.go.tmpl": "866cfc97cdb61c6223ce003dc0076374057d9849c95d717b8a001b6716efb85a",
    "private_fixture_test.go.tmpl": "929adaee1a8fa484a376b2b432704fce3f148b082b08aca2c5700e2520923f71",
}


def replace_once(text, before, after):
    if text.count(before) != 1:
        raise ValueError(f"reviewed insertion changed: {before[:80]}")
    return text.replace(before, after, 1)


def rename(text, field, slug):
    return (text.replace("PublicSlots", field)
            .replace("publicslots001", slug)
            .replace("public_slots", "blocking_flags" if field == "BlockingFlags" else "friend_slots")
            .replace("public capacity", "blocking flags" if field == "BlockingFlags" else "alternate session capacity"))


def policy_reader(field, held, description):
    return f'''func remote{field}Value(body []byte) (int32, error) {{
	state, err := bapwire.ParsePublicJoinState(body)
	if err != nil || state.Policy == nil || state.Unknown04 == nil || state.Unknown08 == nil {{
		return 0, fmt.Errorf("complete live public Join state required: %v", err)
	}}
	policy := state.Policy
	if {held} {{
		return 0, fmt.Errorf("{description}")
	}}
	return int32(policy.{field}), nil
}}
'''


def fixture(text, field, slug, baseline, treatment, held, description, wire_type):
    text = rename(text, field, slug)
    begin = text.index(f"func remote{field}Value(")
    end = text.index(f"\nfunc remote{field}SourceSnapshot(", begin)
    text = text[:begin] + policy_reader(field, held, description) + text[end:]
    text = text.replace(f"*request.Expected{field} != 5", f"*request.Expected{field} != {baseline}")
    text = text.replace(f"fresh original {field}5 capture required", f"fresh original {field}{baseline} capture required")
    text = text.replace("original != 5", f"original != {baseline}")
    text = text.replace("source public capacity is not8", f"source {field} is not{baseline}")
    text = text.replace("source blocking flags is not8", f"source {field} is not{baseline}")
    text = text.replace("source alternate session capacity is not8", f"source {field} is not{baseline}")
    text = text.replace(f"*request.{field} != 5 && *request.{field} != 0",
                        f"*request.{field} != {baseline} && *request.{field} != {treatment}")
    text = text.replace(f"only typed {field}5 or0 is supported",
                        f"only typed {field}{baseline} or{treatment} is supported")
    text = replace_once(text, f"policy.{field} = int8(attempt.Desired) // apply already whitelisted5/0",
                        f"policy.{field} = {wire_type}(attempt.Desired) // apply accepts only {baseline} or {treatment}.")
    return text


def tests(text, field, slug, baseline, treatment, schema_check):
    policy = "policy := bapwire.JoinPolicy{PublicSlots: 5, FriendSlots: 5, Privacy: 0}"
    text = replace_once(text, policy, "FIXED_BASELINE_POLICY")
    text = rename(text, field, slug).replace("FIXED_BASELINE_POLICY", policy)
    text = text.replace("expected := int32(5)", f"expected := int32({baseline})")
    text = text.replace("last := int32(5)", f"last := int32({baseline})")
    text = replace_once(text, '{{"A", 5}, {"B", 0}, {"A2", 5}, {"original-cleanup", 5}}',
                        f'{{{{"A", {baseline}}}, {{"B", {treatment}}}, {{"A2", {baseline}}}, {{"original-cleanup", {baseline}}}}}')
    text = text.replace("step.value == 5", f"step.value == {baseline}")
    text = text.replace(", 5, 0)", f", {baseline}, {treatment})")
    text = text.replace("Load() != 5", f"Load() != {baseline}")
    old = '''if int32(policyFields[0].Value)-128 != step.value || policyFields[1].Value != 133 ||
			policyFields[2].Value != 1 || policyFields[3].Value != 0 ||'''
    text = replace_once(text, old, schema_check)
    label = "BLOCKING_FLAGS" if field == "BlockingFlags" else "FRIEND_SLOTS"
    text = text.replace("PUBLIC_SLOTS_OUTPUT", label + "_OUTPUT")
    text = text.replace("REMOTE_COMPACT_LIGHT_REFUSALS", label + "_REFUSALS")
    return text


def held_policy_tests(field, mutations, invalid_values, baseline, treatment):
    return f'''
// Check the fixed control boundary independently of the encrypted round trip.
func TestRemote{field}HeldPolicyAndValueRefusals(t *testing.T) {{
	for _, change := range []func(*bapwire.JoinPolicy){{
{mutations}
	}} {{
		policy := bapwire.JoinPolicy{{PublicSlots: 5, FriendSlots: 5, Privacy: 0}}
		change(&policy)
		companion04, companion08 := int32(179957596), int8(1)
		state := bapwire.PublicJoinState{{Policy: &policy, Unknown04: &companion04, Unknown08: &companion08}}
		var writer bitstream.SchemaBitWriter
		if err := state.WriteTo(&writer); err != nil {{
			t.Fatal(err)
		}}
		if _, err := remote{field}Value(writer.Bytes()); err == nil {{
			t.Fatal("changed held policy companion accepted")
		}}
	}}
	policy := bapwire.JoinPolicy{{PublicSlots: 5, FriendSlots: 5, Privacy: 0}}
	companion04, companion08 := int32(179957596), int8(1)
	for _, state := range []bapwire.PublicJoinState{{
		{{Unknown04: &companion04, Unknown08: &companion08}},
		{{Policy: &policy, Unknown08: &companion08}},
		{{Policy: &policy, Unknown04: &companion04}},
	}} {{
		var writer bitstream.SchemaBitWriter
		if err := state.WriteTo(&writer); err != nil {{
			t.Fatal(err)
		}}
		if _, err := remote{field}Value(writer.Bytes()); err == nil {{
			t.Fatal("incomplete live Join accepted")
		}}
	}}
	fixture, scope, capture := remote{field}TestFixture(t)
	for _, value := range []int32{{{invalid_values}}} {{
		request := remote{field}RequestFor(capture, "invalid-value", {baseline}, value)
		if _, err := fixture.apply(request); err == nil {{
			t.Fatalf("unsupported value %d accepted", value)
		}}
	}}
	request := remote{field}RequestFor(capture, "invalid-restore", {baseline}, {treatment})
	request.Action = "restore"
	if _, err := fixture.apply(request); err == nil {{
		t.Fatal("restore accepted a replacement value")
	}}
	if len(scope.Observer.Main.outbound) != 0 || scope.Observer.Main.conn.(*remote{field}CaptureConn).Len() != 0 {{
		t.Fatal("refused fixed-field input queued or wrote output")
	}}
	if fixture.Baselines[capture.BaselineID].Last{field}.Load() != {baseline} {{
		t.Fatal("refused fixed-field input advanced the predecessor")
	}}
}}
'''


def main():
    source = {}
    for name, expected in INPUTS.items():
        data = (PRIOR / name).read_bytes()
        if hashlib.sha256(data).hexdigest() != expected:
            raise ValueError(f"reviewed input changed: {name}")
        source[name] = data.decode()

    flags = fixture(source["private_fixture.go.tmpl"], "BlockingFlags", "blockingflags002", 0, 1,
                    "policy.PublicSlots != 5 || policy.FriendSlots != 5 || policy.Privacy != 0",
                    "held PublicSlots5/FriendSlots5/Privacy0 required", "uint8")
    friend = fixture(source["private_fixture.go.tmpl"], "FriendSlots", "friendslots002", 5, 0,
                     "policy.PublicSlots != 5 || policy.Privacy != 0 || policy.BlockingFlags != 0",
                     "held PublicSlots5/Privacy0/BlockingFlags0 required", "int8")
    flags_test = tests(source["private_fixture_test.go.tmpl"], "BlockingFlags", "blockingflags002", 0, 1,
                       '''if policyFields[0].Value != 133 || policyFields[1].Value != 133 ||
			policyFields[2].Value != 1 || int32(policyFields[3].Value) != step.value ||''')
    friend_test = tests(source["private_fixture_test.go.tmpl"], "FriendSlots", "friendslots002", 5, 0,
                        '''if policyFields[0].Value != 133 || int32(policyFields[1].Value)-128 != step.value ||
			policyFields[2].Value != 1 || policyFields[3].Value != 0 ||''')
    flags_test += held_policy_tests("BlockingFlags", '''		func(p *bapwire.JoinPolicy) { p.PublicSlots = 0 },
		func(p *bapwire.JoinPolicy) { p.FriendSlots = 0 },
		func(p *bapwire.JoinPolicy) { p.Privacy = 1 },''', "-1, 2, 256", 0, 1)
    friend_test += held_policy_tests("FriendSlots", '''		func(p *bapwire.JoinPolicy) { p.PublicSlots = 0 },
		func(p *bapwire.JoinPolicy) { p.Privacy = 1 },
		func(p *bapwire.JoinPolicy) { p.BlockingFlags = 1 },''', "-1, 1, 256", 5, 0)
    outputs = {
        "private_flags_fixture.go.tmpl": flags,
        "private_friend_fixture.go.tmpl": friend,
        "private_scope_flags.go.tmpl": rename(source["private_scope.go.tmpl"], "BlockingFlags", "blockingflags002"),
        "private_scope_friend.go.tmpl": rename(source["private_scope.go.tmpl"], "FriendSlots", "friendslots002"),
        "private_flags_fixture_test.go.tmpl": flags_test,
        "private_friend_fixture_test.go.tmpl": friend_test,
    }
    for name, text in outputs.items():
        (HERE / name).write_text(text)
    subprocess.run(["gofmt", "-w", *(str(HERE / name) for name in outputs)], check=True)
    for name, field in [("private_flags_fixture.go.tmpl", "BlockingFlags"),
                        ("private_friend_fixture.go.tmpl", "FriendSlots")]:
        text = (HERE / name).read_text()
        assignments = [line.strip() for line in text.splitlines()
                       if line.strip().startswith("policy.") and " = " in line]
        if len(assignments) != 1 or not assignments[0].startswith(f"policy.{field} = "):
            raise ValueError("adapter must assign exactly its fixed policy leaf")
    manifest = {
        "derived_from": "equipment/publicslots001",
        "input_sha256": INPUTS,
        "scope": "Two fixed adapters only: BlockingFlags0/1 with Public5/Friend5/Privacy0 held; FriendSlots5/0 with Public5/Privacy0/Flags0 held. Only the final live Join child changes. No runtime field selector.",
        "hook_owner": "equipment; combined sender/writer hooks and build/runtime are separate",
        "source_DB_environment": "PUBLIC_SLOTS_SOURCE_DB; same immutable pair fixture required",
        "derivation_script_sha256": hashlib.sha256(Path(__file__).read_bytes()).hexdigest(),
        "checks": {"reviewed_input_hashes": "passed", "gofmt": "passed",
                   "single_fixed_policy_leaf_assignment": "passed",
                   "Go_tests": "pending equipment combined-hook build"},
        "files": [{"path": name, "sha256": hashlib.sha256((HERE / name).read_bytes()).hexdigest()} for name in outputs],
    }
    (HERE / "derivation001.json").write_text(json.dumps(manifest, indent=2) + "\n")
    print(json.dumps(manifest))


if __name__ == "__main__":
    main()
