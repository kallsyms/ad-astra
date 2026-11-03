#!/usr/bin/env python3
"""Prepare two fixed private controls in a separate source copy; never launch."""
import difflib
import hashlib
import json
from pathlib import Path
import shutil
import subprocess

ROOT = Path('/home/nickgregory/d1-visual-semantics-20261026/equipment/publicslots001')
SOURCE = ROOT / 'source-fields002'


def replace_once(text, old, new):
    if text.count(old) != 1:
        raise ValueError('source seam is not unique: ' + old[:80])
    return text.replace(old, new)


def main():
    if SOURCE.exists():
        raise ValueError('exclusive new source copy required')
    shutil.copytree(ROOT / 'source', SOURCE, symlinks=True)
    subprocess.run(['patch', '-R', '-l', '-p1', '-i', str(ROOT / 'private/private-serving.patch')],
                   cwd=SOURCE, check=True, capture_output=True)
    paths = [SOURCE / 'v2/internal/bap/server.go', SOURCE / 'v2/internal/bap/public_peers.go']
    # The original private patch predates gofmt's alignment of its added field.
    # Ignore that patch-context spacing, then require exact formatted base hashes.
    subprocess.run(['gofmt', '-w', *map(str, paths)], check=True)
    expected = ['652f4e67e8272882e7ff1860053aa90e4e12f877c0637455e3d9a23d467b105c',
                '5da862d226210db2b83c6248de0a25759d8489617e368edd23d45510eb19a53d']
    originals = [path.read_text() for path in paths]
    assert [hashlib.sha256(path.read_bytes()).hexdigest() for path in paths] == expected
    for suffix in ('fixture.go', 'scope.go', 'fixture_test.go'):
        (SOURCE / ('v2/internal/bap/visual_semantics_publicslots_' + suffix)).unlink()
    declaration = json.loads((ROOT / 'private/fields002/derivation001.json').read_text())
    for record in declaration['files']:
        path = ROOT / 'private/fields002' / record['path']
        assert hashlib.sha256(path.read_bytes()).hexdigest() == record['sha256']
    for source, target in (
            ('private_flags_fixture.go.tmpl', 'visual_semantics_blockingflags_fixture.go'),
            ('private_scope_flags.go.tmpl', 'visual_semantics_blockingflags_scope.go'),
            ('private_flags_fixture_test.go.tmpl', 'visual_semantics_blockingflags_fixture_test.go'),
            ('private_friend_fixture.go.tmpl', 'visual_semantics_friendslots_fixture.go'),
            ('private_scope_friend.go.tmpl', 'visual_semantics_friendslots_scope.go'),
            ('private_friend_fixture_test.go.tmpl', 'visual_semantics_friendslots_fixture_test.go')):
        shutil.copyfile(ROOT / 'private/fields002' / source, SOURCE / 'v2/internal/bap' / target)
    server = originals[0]
    server = replace_once(server, 'type outboundMessage struct {', '''type outboundMessage struct {
	remoteBlockingFlags *remoteBlockingFlagsAttempt // Fixed private control; nil for ordinary output.
	remoteFriendSlots *remoteFriendSlotsAttempt // Separate fixed private control.''')
    server = replace_once(server, '''func NewRegistry() *Registry {
	return &Registry{
		sessions:  make(map[string]*Session),
		startedAt: time.Now(),
	}
}''', '''func NewRegistry() *Registry {
	registry := &Registry{
		sessions: make(map[string]*Session),
		startedAt: time.Now(),
	}
	startRemoteBlockingFlagsFixture(registry)
	startRemoteFriendSlotsFixture(registry)
	return registry
}''')
    server = replace_once(server, '\tvar groupRows []SelectedAccountResponse', '''	for _, message := range messages {
		if message.remoteBlockingFlags != nil && message.remoteFriendSlots != nil {
			return fmt.Errorf("two fixed private attempts cannot share a publication")
		}
		if message.remoteBlockingFlags != nil {
			if len(messages) != 1 { return fmt.Errorf("fixed private output requires one message") }
			if err := message.remoteBlockingFlags.validateMessage(s, message); err != nil { return err }
		}
		if message.remoteFriendSlots != nil {
			if len(messages) != 1 { return fmt.Errorf("fixed private output requires one message") }
			if err := message.remoteFriendSlots.validateMessage(s, message); err != nil { return err }
		}
	}
	var groupRows []SelectedAccountResponse''')
    server = replace_once(server, '\tdefer s.conn.SetWriteDeadline(time.Time{})', '''	defer s.conn.SetWriteDeadline(time.Time{})
	for _, message := range messages {
		if message.remoteBlockingFlags != nil {
			if err := message.remoteBlockingFlags.validateMessage(s, message); err != nil { return err }
		}
		if message.remoteFriendSlots != nil {
			if err := message.remoteFriendSlots.validateMessage(s, message); err != nil { return err }
		}
	}''')
    server = replace_once(server, '\tcommitted = true\n\ts.commitMissionMembershipWireRows', '''	committed = true
	for _, message := range messages {
		if message.remoteBlockingFlags != nil {
			if err := message.remoteBlockingFlags.completed(s, message); err != nil { return err }
		}
		if message.remoteFriendSlots != nil {
			if err := message.remoteFriendSlots.completed(s, message); err != nil { return err }
		}
	}
	s.commitMissionMembershipWireRows''')
    peers = originals[1]
    peers = replace_once(peers, '''	if len(payload) == 0 {
		return false, nil
	}
	if liveCompact {''', '''	if len(payload) == 0 {
		return false, nil
	}
	p, flagsAttempt, err := remoteBlockingFlagsPrepare(ctx, s, peer, typ, key, characterKeyHex, p)
	if err != nil { return true, err }
	p, friendAttempt, err := remoteFriendSlotsPrepare(ctx, s, peer, typ, key, characterKeyHex, p)
	if err != nil { return true, err }
	if flagsAttempt != nil && friendAttempt != nil {
		return true, fmt.Errorf("two fixed private attempts cannot share a publication")
	}
	if flagsAttempt != nil || friendAttempt != nil {
		payload, err = (ResourceList{Parents: []ResourceParent{p}}).MarshalPayload()
		if err != nil { return true, err }
	}
	if liveCompact {''')
    peers = replace_once(peers, '''	err = s.enqueueBatchAndWait(ctx, []outboundMessage{{frameKind: FrameKindEncrypted, msgID: MsgResourceList, context: s.nextAppSeq(ctx), payload: payload, publicPeerResource: true}})''', '''	message := outboundMessage{frameKind: FrameKindEncrypted, msgID: MsgResourceList, context: s.nextAppSeq(ctx), payload: payload, publicPeerResource: true,
		remoteBlockingFlags: flagsAttempt, remoteFriendSlots: friendAttempt}
	if flagsAttempt != nil {
		if err := flagsAttempt.plan(s, message); err != nil { return true, err }
	}
	if friendAttempt != nil {
		if err := friendAttempt.plan(s, message); err != nil { return true, err }
	}
	err = s.enqueueBatchAndWait(ctx, []outboundMessage{message})''')
    paths[0].write_text(server)
    paths[1].write_text(peers)
    files = paths + sorted((SOURCE / 'v2/internal/bap').glob('visual_semantics_*flags*.go'))
    files += sorted((SOURCE / 'v2/internal/bap').glob('visual_semantics_friendslots*.go'))
    subprocess.run(['gofmt', '-w', *map(str, files)], check=True)
    patch = ''.join(''.join(difflib.unified_diff(before.splitlines(True), path.read_text().splitlines(True),
                    fromfile='HTTP-only/' + str(path.relative_to(SOURCE)),
                    tofile='PRIVATE/' + str(path.relative_to(SOURCE))))
                    for before, path in zip(originals, paths))
    (ROOT / 'private/fields002/combined-serving.patch').write_text(patch)
    record = {'source': str(SOURCE), 'copied_from': str(ROOT / 'source'),
              'original_PublicSlots_control_removed': True, 'two_fixed_controls_only': True,
              'no_runtime_started': True, 'production_workspace_changed': False,
              'hook_files': {str(path.relative_to(SOURCE)): hashlib.sha256(path.read_bytes()).hexdigest() for path in paths},
              'fixed_control_files': {str(path.relative_to(SOURCE)): hashlib.sha256(path.read_bytes()).hexdigest() for path in files[2:]},
              'appledouble_files': len(list(SOURCE.rglob('._*'))),
              'sequence_policy': 'Flags fully restored with native05/05/00/00 before fresh Friend capture; fixed owned drivers enforce this.'}
    (ROOT / 'private/fields002/combined-source001.json').write_text(json.dumps(record, indent=2) + '\n')
    print(json.dumps(record))


if __name__ == '__main__':
    main()
