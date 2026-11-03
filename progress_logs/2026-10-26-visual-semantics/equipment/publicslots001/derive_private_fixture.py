#!/usr/bin/env python3
"""Derive the narrow PublicSlots fixture from the reviewed remote-Light adapter."""

from pathlib import Path
import hashlib
import json
import subprocess


REPO = Path(__file__).resolve().parents[4]
HERE = Path(__file__).resolve().parent
PRIOR = REPO / 'progress_logs/2026-10-26-visual-semantics/identity/remote-light006'


def rename(text):
    return (text.replace('remoteCompactLight', 'remotePublicSlots')
            .replace('RemoteCompactLight', 'RemotePublicSlots')
            .replace('remote-light006', 'publicslots001')
            .replace('compact Light', 'public capacity')
            .replace('Compact Light', 'Public capacity')
            .replace('Light', 'PublicSlots')
            .replace('light', 'public_slots')
            .replace('172.30.236.', '172.30.252.'))


def replace_once(text, before, after):
    if text.count(before) != 1:
        raise ValueError('reviewed source insertion changed')
    return text.replace(before, after, 1)


def main():
    text = rename((PRIOR / 'private_fixture.go.tmpl').read_text())
    begin = text.index('func remotePublicSlotsValue(')
    end = text.index('\nfunc remotePublicSlotsSourceSnapshot(', begin)
    text = text[:begin] + '''func remotePublicSlotsValue(body []byte) (int32, error) {
	state, err := bapwire.ParsePublicJoinState(body)
	if err != nil || state.Policy == nil || state.Unknown04 == nil || state.Unknown08 == nil {
		return 0, fmt.Errorf("complete live public Join state required: %v", err)
	}
	policy := state.Policy
	if policy.FriendSlots != 5 || policy.Privacy != 0 || policy.BlockingFlags != 0 {
		return 0, fmt.Errorf("held FriendSlots5/Public privacy/zero flags required")
	}
	return int32(policy.PublicSlots), nil
}
''' + text[end:]
    text = text.replace('*request.ExpectedPublicSlots != 8', '*request.ExpectedPublicSlots != 5')
    text = text.replace('fresh original PublicSlots8 capture required', 'fresh original PublicSlots5 capture required')
    text = text.replace('remotePublicSlotsValue(body)', 'remotePublicSlotsValue(join)')
    text = text.replace('original != 8', 'original != 5')
    text = text.replace('source compact PublicSlots is not8', 'source live PublicSlots is not5')
    text = text.replace('*request.PublicSlots != 8 && *request.PublicSlots != 42', '*request.PublicSlots != 5 && *request.PublicSlots != 0')
    text = text.replace('only typed PublicSlots8 or42 is supported', 'only typed PublicSlots5 or0 is supported')
    begin = text.index('\tdelta, err := (bapwire.CompactCharacterActivity{Display:', text.index('func remotePublicSlotsPrepare'))
    end = text.index('\n\treturn parent, attempt, nil', begin)
    text = text[:begin] + '''	live, err := publicJoinStateChild(baseline.Scope.Subject.Character, baseline.Join)
	if err != nil {
		return parent, nil, err
	}
	state, err := bapwire.ParsePublicJoinState(baseline.Join)
	if err != nil || state.Policy == nil {
		return parent, nil, fmt.Errorf("captured live Join policy absent: %v", err)
	}
	policy := *state.Policy
	policy.PublicSlots = int8(attempt.Desired) // apply already whitelisted5/0
	state.Policy = &policy
	delta, err := (bapwire.CompactCharacterActivity{Join: &state}).Marshal()
	if err != nil {
		return parent, nil, err
	}
	changed := 0
	for i := range parent.Children {
		child := &parent.Children[i]
		if child.Token != BAP7BTokenCompactActivity || child.Key != baseline.Scope.Subject.Character || !bytes.Equal(child.Body, live.Body) {
			continue
		}
		if i != len(parent.Children)-1 {
			return parent, nil, fmt.Errorf("live Join companion must be the final child")
		}
		child.Body, err = mergeSparseSchema(child.Body, delta, 0x80801810)
		if err != nil {
			return parent, nil, err
		}
		changed++
	}
	if changed != 1 {
		return parent, nil, fmt.Errorf("one exact final live Join companion required")
	}''' + text[end:]
    (HERE / 'private_fixture.go.tmpl').write_text(text)
    scope = rename((PRIOR / 'private_scope_v2.go.tmpl').read_text())
    scope = scope.replace('leased row3 subject', 'leased row1 subject')
    (HERE / 'private_scope.go.tmpl').write_text(scope)

    test = rename((PRIOR / 'private_fixture_test_v2.go.tmpl').read_text())
    test = test.replace('REMOTE_LIGHT_SOURCE_DB', 'PUBLIC_SLOTS_SOURCE_DB')
    test = test.replace('b47bb6078e7085d7401909e2e088c495ca6b389b4b5d87e087f08f65a0086842',
                        'fc56c67fe53ab50756db628797a362516576c0cff0424a78650b597a3438b844')
    test = test.replace('PublicSlots: 18, FriendSlots: 18', 'PublicSlots: 5, FriendSlots: 5')
    test = replace_once(test, 'join := bapwire.PublicJoinState{Policy: &policy}',
        'companion04, companion08 := int32(179957596), int8(1)\n\t\tjoin := bapwire.PublicJoinState{Policy: &policy, Unknown04: &companion04, Unknown08: &companion08}')
    test = test.replace('int32(8)', 'int32(5)').replace('int32(42)', 'int32(0)')
    test = test.replace('{"A", 8}, {"B", 42}, {"A2", 8}, {"original-cleanup", 8}',
                        '{"A", 5}, {"B", 0}, {"A2", 5}, {"original-cleanup", 5}')
    test = test.replace('step.value == 8', 'step.value == 5')
    test = test.replace('REMOTE_COMPACT_LIGHT_OUTPUT', 'PUBLIC_SLOTS_OUTPUT')
    test = test.replace(', 8, 42)', ', 5, 0)').replace('Load() != 8', 'Load() != 5')
    begin = test.index('\t\tfull := -1')
    end = test.index('\n\t\tjoin, err := publicJoinStateChild', begin)
    test = test[:begin] + '''		full := len(parent.Children) - 1
		body := parent.Children[full].Body
		reader := newBubbleReader(body)
		spans, err := scanSelectedSchemaState(reader, 0x80801810, -1, 0, true)
		if err != nil || storyPadding(reader, len(body)) != nil || len(spans) != 5 ||
			!spans[4].Present || len(spans[4].Children) != 3 {
			t.Fatal("complete final compact Join required", err)
		}
		joinFields := spans[4].Children
		if !joinFields[0].Present || len(joinFields[0].Children) != 4 ||
			!joinFields[1].Present || !joinFields[2].Present {
			t.Fatal("complete Join companions required")
		}
		policyFields := joinFields[0].Children
		if int32(policyFields[0].Value)-128 != step.value || policyFields[1].Value != 133 ||
			policyFields[2].Value != 1 || policyFields[3].Value != 0 ||
			joinFields[1].Value != 2327441244 || joinFields[2].Value != 129 {
			t.Fatal("wrong PublicSlots or changed Join companion")
		}
		if step.name == "A" {
			firstBody = append([]byte(nil), body...)
		}
		if step.value == 5 && !bytes.Equal(body, firstBody) {
			t.Fatal("final live Join did not restore exactly")
		}
		// Restore only the projected final companion, then compare the whole parent.
		originalJoin, err := publicJoinStateChild(scope.Subject.Character, baseline.Join)
		if err != nil {
			t.Fatal(err)
		}
		parent.Children[full].Body = originalJoin.Body''' + test[end:]
    (HERE / 'private_fixture_test.go.tmpl').write_text(test)
    patch = rename((PRIOR / 'private-serving-diff001.patch').read_text())
    (HERE / 'private-serving.patch').write_text(patch)
    subprocess.run(['gofmt', '-w', str(HERE / 'private_fixture.go.tmpl'),
                    str(HERE / 'private_scope.go.tmpl'),
                    str(HERE / 'private_fixture_test.go.tmpl')], check=True)
    manifest = {'derived_from': str(PRIOR.relative_to(REPO)),
                'input_sha256': {name: hashlib.sha256((PRIOR / name).read_bytes()).hexdigest()
                                 for name in ('private_fixture.go.tmpl', 'private_scope_v2.go.tmpl',
                                              'private_fixture_test_v2.go.tmpl', 'private-serving-diff001.patch')},
                'source_scope': 'Existing guarded recipient adapter; PublicSlots only in the final live Join child. Existing source-IP HTTP adapter remains separate.',
                'files': [{'path': name, 'sha256': hashlib.sha256((HERE / name).read_bytes()).hexdigest()}
                          for name in ('private_fixture.go.tmpl', 'private_scope.go.tmpl', 'private_fixture_test.go.tmpl', 'private-serving.patch')]}
    (HERE / 'derivation001.json').write_text(json.dumps(manifest, indent=2) + '\n')
    print(json.dumps(manifest))


if __name__ == '__main__':
    main()
