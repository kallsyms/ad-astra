// Package worldhost owns the local authoritative peer's lifetime credentials.
// BAP advertises them and the world UDP listener uses the same key; neither
// protocol layer invents a second identity or imports a hardware peer's key.
package worldhost

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"

	"github.com/kallsyms/ad-astra/internal/peerprofile"

	"github.com/kallsyms/ad-astra/internal/worldwire"
)

type Identity struct {
	Record          worldwire.PeerRecord
	Name            string
	advertisementMu sync.RWMutex
	advertisement   peerprofile.Advertisement
}

func NewIdentity(endpoint worldwire.SockAddr) (*Identity, error) {
	var host Identity
	// No activity or locally controlled players exist before publication.
	host.advertisement, _ = peerprofile.EmptyAdvertisement(0x811c9dc5, 0, 0)
	if _, err := rand.Read(host.Record.SecurityID[:]); err != nil {
		return nil, fmt.Errorf("world host security ID: %w", err)
	}
	if _, err := rand.Read(host.Record.SecurityKey[:]); err != nil {
		return nil, fmt.Errorf("world host security key: %w", err)
	}
	host.Record.Address = worldwire.PeerAddress{Private: endpoint, Public: endpoint, PrivateMetadata: [12]byte{1: 255, 3: 255, 7: 255, 9: 255}}
	// Public metadata is unowned until the local transport has a corresponding
	// value; do not copy a hardware MAC/account span into the local identity.
	host.Name = "ad-astra-" + hex.EncodeToString(host.Record.SecurityID[:4])
	return &host, nil
}
