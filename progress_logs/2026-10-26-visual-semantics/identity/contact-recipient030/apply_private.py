"""Install the narrow private fixture into an isolated exact source copy."""
import argparse
import difflib
from pathlib import Path


def replace_once(text, old, new):
    assert text.count(old) == 1, old[:100]
    return text.replace(old, new)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("source", type=Path)
    parser.add_argument("templates", type=Path)
    parser.add_argument("patch", type=Path)
    args = parser.parse_args()
    assert args.source.resolve() != Path.cwd().resolve()
    patches = []
    server_path = args.source / "v2/internal/bap/server.go"
    original = server_path.read_text()
    source = replace_once(original, "type outboundMessage struct {",
                          "type outboundMessage struct {\n\tcontactCompact *contactCompactAttempt // Private recipient-only attempt.")
    source = replace_once(source, "func NewRegistry() *Registry {\n\treturn &Registry{",
                          "func NewRegistry() *Registry {\n\tregistry := &Registry{")
    source = replace_once(source,
                          "\t\tstartedAt: time.Now(),\n\t}\n}\n\nfunc (r *Registry) noteCharacterSelected",
                          "\t\tstartedAt: time.Now(),\n\t}\n\tstartContactCompactFixture(registry)\n\treturn registry\n}\n\nfunc (r *Registry) noteCharacterSelected")
    validation = '''
	for _, message := range messages {
		if message.contactCompact != nil {
			if len(messages) != 1 { return fmt.Errorf("private compact attempt requires one message") }
			if err := message.contactCompact.validateMessage(s, message); err != nil { return err }
		}
	}
'''
    source = replace_once(source,
                          "\tif len(messages) == 0 {\n\t\treturn nil\n\t}\n\tvar groupRows",
                          "\tif len(messages) == 0 {\n\t\treturn nil\n\t}\n\tfiltered, filterErr := filterContactCompactMessages(s, messages)\n\tif filterErr != nil { return filterErr }\n\tmessages = filtered\n" + validation + "\tvar groupRows")
    source = replace_once(source, "\tdefer s.conn.SetWriteDeadline(time.Time{})\n\tif _, err := io.Copy",
                          '''	defer s.conn.SetWriteDeadline(time.Time{})
	rechecked, filterErr := filterContactCompactMessages(s, messages)
	if filterErr != nil { return filterErr }
	for index := range messages {
		if !bytes.Equal(rechecked[index].payload, messages[index].payload) { return fmt.Errorf("private queued preparation changed") }
	}
''' + validation + "\tif _, err := io.Copy")
    source = replace_once(source, "\tcommitted = true\n\ts.commitMissionMembershipWireRows",
                          '''	committed = true
	for _, message := range messages {
		if message.contactCompact != nil {
			if err := message.contactCompact.completed(s, message); err != nil { return err }
		}
	}
	s.commitMissionMembershipWireRows''')
    server_path.write_text(source)
    patches.extend(difflib.unified_diff(original.splitlines(True), source.splitlines(True),
                                        "PRODUCTION/v2/internal/bap/server.go", "PRIVATE/v2/internal/bap/server.go"))
    peer_path = args.source / "v2/internal/bap/public_peers.go"
    original = peer_path.read_text()
    source = replace_once(original, "\tif liveCompact {\n\t\ts.mu.Lock()",
                          '''	p, privateAttempt, err := contactCompactPrepare(ctx, s, peer, typ, key, characterKeyHex, p)
	if err != nil { return true, err }
	if privateAttempt != nil {
		payload, err = (ResourceList{Parents: []ResourceParent{p}}).MarshalPayload()
		if err != nil { return true, err }
	}
	if liveCompact {
		s.mu.Lock()''')
    source = replace_once(source,
                          "\terr = s.enqueueBatchAndWait(ctx, []outboundMessage{{frameKind: FrameKindEncrypted, msgID: MsgResourceList, context: s.nextAppSeq(ctx), payload: payload, publicPeerResource: true}})",
                          '''	message := outboundMessage{frameKind: FrameKindEncrypted, msgID: MsgResourceList, context: s.nextAppSeq(ctx), payload: payload, publicPeerResource: true, contactCompact: privateAttempt}
	if privateAttempt != nil {
		if err := privateAttempt.plan(s, message); err != nil { return true, err }
	}
	err = s.enqueueBatchAndWait(ctx, []outboundMessage{message})''')
    peer_path.write_text(source)
    patches.extend(difflib.unified_diff(original.splitlines(True), source.splitlines(True),
                                        "PRODUCTION/v2/internal/bap/public_peers.go", "PRIVATE/v2/internal/bap/public_peers.go"))
    for path in args.templates.glob("*.go.tmpl"):
        (args.source / "v2/internal/bap" / path.name.removesuffix(".tmpl")).write_bytes(path.read_bytes())
    with args.patch.open("x") as output:
        output.writelines(patches)


if __name__ == "__main__":
    main()
