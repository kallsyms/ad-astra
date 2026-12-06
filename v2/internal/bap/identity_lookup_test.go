package bap

import (
	"context"
	"encoding/binary"
	"path/filepath"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/testfixture/dbfixture"
)

func identityLookupRequest(names ...string) []byte {
	request := make([]byte, identityLookupHeaderSize+identityLookupEntrySize*len(names))
	binary.BigEndian.PutUint16(request, uint16(len(names)))
	for i, name := range names {
		copy(request[identityLookupHeaderSize+identityLookupEntrySize*i:], name)
	}
	return request
}

// Without the shared Tower the server still answers every queried entry: the
// status carries one parent key per entry, for any batch size up to seven.
func TestStandaloneIdentityLookupAnswersEveryEntry(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	store, err := dbfixture.Open(ctx, filepath.Join(t.TempDir(), "lookup.sqlite"), "tower-solo-gold")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	account, err := store.CurrentAccount(ctx)
	if err != nil {
		t.Fatal(err)
	}
	self, err := parseHexUint64(account.ParentKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	for _, count := range []int{1, 2, 5, 6, 7} {
		s := &Session{server: &Server{Store: store}, outbound: make(chan outboundBatch, 1)}
		names := make([]string, count)
		for i := range names {
			names[i] = "Guardian"
		}
		request := identityLookupRequest(names...)
		if err := s.handleEncrypted(ctx, Plaintext{ID: MsgIdentityLookupReq, Payload: request}); err != nil {
			t.Fatalf("%d entries: %v", count, err)
		}
		status := (<-s.outbound).messages[0].payload
		if len(status) != 2+len(request)+8*count {
			t.Fatalf("%d entries answered with %d keys", count, (len(status)-2-len(request))/8)
		}
		if binary.BigEndian.Uint64(status[len(status)-8:]) != self {
			t.Fatalf("%d entries: standalone lookup did not resolve the only known identity", count)
		}
	}
}
