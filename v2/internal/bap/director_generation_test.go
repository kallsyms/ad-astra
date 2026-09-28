package bap

import (
	"bytes"
	"context"
	"encoding/hex"
	"testing"

	"github.com/kallsyms/ad-astra/internal/wire"
	"github.com/kallsyms/ad-astra/internal/worldwire"
)

func TestDirectorSocialPolicyUsesCategoryInsteadOfTowerIdentity(t *testing.T) {
	// Independent Reef request: July 31 retail run, frame 235. July 30 frame
	// 37132 selects the same social category with a different request token.
	raw, _ := hex.DecodeString("080210041892e3d2dce497a8dbdf015a0c08d9d6f0960510c8cb80f605")
	req, err := ParseDirectorActivityRequest(raw)
	if err != nil {
		t.Fatal(err)
	}
	selection, err := ParseDirectorSelection(req.SelectionRaw)
	if err != nil {
		t.Fatal(err)
	}
	for _, activity := range []DirectorSelection{selection, towerActivity} {
		policy := directorSelectionState(activity).Policy
		// Both independent social responses advertise a 15 second search and
		// field 5, while story/patrol policies advertise 30 seconds and 6/7.
		if policy.SearchTimeoutSeconds != 15 || policy.UnknownField5 == nil || policy.UnknownField6 != nil || policy.UnknownField7 != nil {
			t.Fatalf("social search inherited mission policy: %+v", policy)
		}
	}
	selection.ActivityType = guardianActivity.ActivityType
	if directorSelectionState(selection).Policy.SearchTimeoutSeconds != 30 {
		t.Fatal("social destination identity overrode a non-social category")
	}
	if directorSelectionState(devilsLairActivity).Policy.SearchTimeoutSeconds != uint32(strikeMatchmakingWait.Seconds()) {
		t.Fatal("social policy changed strike matchmaking deadline")
	}
}

func TestDirectorReservationUsesOwnedHostAndCurrentRequest(t *testing.T) {
	session := newPeerPublicationSession(t, NewRegistry(), nil, "reservation")
	host, err := session.ownedPeerWorld(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	endpoint := host.Record.Address.Private
	host.Name = "a local host name with a different encoded length"
	bytesField := func(p []byte, n int) []byte {
		t.Helper()
		fs, err := wire.Parse(p)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range fs {
			if f.Number == n && f.Type == wire.TypeBytes {
				return f.Bytes
			}
		}
		t.Fatalf("missing field %d", n)
		return nil
	}
	for _, token := range []uint64{1, 300, 1<<63 + 77} {
		payload, ok := session.venusPeerReservationStatus(DirectorActivityRequest{Subtype: DirectorActivitySubtypePeerReservation, TokenRaw: encodeProtoVarint(token)})
		if !ok {
			t.Fatal("missing owned host")
		}
		fields, err := wire.Parse(payload[2:])
		if err != nil {
			t.Fatal(err)
		}
		if fields[1].Value != token {
			t.Fatal("stale request token")
		}
		peer := bytesField(bytesField(payload[2:], 3), 1)
		record, err := worldwire.ParsePeerRecord(bytesField(bytesField(peer, 1), 1))
		if err != nil {
			t.Fatal(err)
		}
		if record != host.Record || record.Address.Private != endpoint || record.Address.Public != endpoint {
			t.Fatal("reservation did not describe the owned host")
		}
		if !bytes.Equal(bytesField(peer, 2), []byte(host.Name)) {
			t.Fatal("reservation used client or historical host name")
		}
	}
	session.server.WorldHosts = nil
	if _, ok := session.venusPeerReservationStatus(DirectorActivityRequest{Subtype: 1}); ok {
		t.Fatal("advertised a nonexistent world host")
	}
}
