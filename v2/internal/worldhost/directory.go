package worldhost

import (
	"context"
	"sync"

	"github.com/kallsyms/ad-astra/internal/peerprofile"
	"github.com/kallsyms/ad-astra/internal/worldwire"
)

// Directory routes one UDP listener's credentials to independently owned worlds.
// A new world gets fresh credentials even when its endpoint is shared.
type Directory struct {
	mu       sync.RWMutex
	endpoint worldwire.SockAddr
	owners   map[[8]byte]*Owner
}

type Owner struct {
	Identity  *Identity
	Context   context.Context
	cancel    context.CancelFunc
	directory *Directory
}

func NewDirectory(endpoint worldwire.SockAddr) *Directory {
	return &Directory{endpoint: endpoint, owners: make(map[[8]byte]*Owner)}
}

func (d *Directory) NewOwner() (*Owner, error) {
	identity, err := NewIdentity(d.endpoint)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	owner := &Owner{Identity: identity, Context: ctx, cancel: cancel, directory: d}
	d.mu.Lock()
	d.owners[identity.Record.SecurityID] = owner
	d.mu.Unlock()
	return owner, nil
}

func (o *Owner) Retire() {
	if o == nil {
		return
	}
	d := o.directory
	d.mu.Lock()
	defer d.mu.Unlock()
	o.cancel()
	empty, _ := peerprofile.EmptyAdvertisement(0x811c9dc5, 0, 0)
	_ = o.Identity.PublishAdvertisement(empty)
	delete(d.owners, o.Identity.Record.SecurityID)
}

func (d *Directory) Lookup(id [8]byte) *Owner {
	if d == nil {
		return nil
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.owners[id]
}

// Probes carry only the first four bytes. An ambiguous prefix cannot select a
// world; complete DTLS credential selection still uses the entire security ID.
func (d *Directory) LookupProbe(prefix [4]byte) *Owner {
	if d == nil {
		return nil
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	var found *Owner
	for id, owner := range d.owners {
		if [4]byte(id[:4]) != prefix {
			continue
		}
		if found != nil {
			return nil
		}
		found = owner
	}
	return found
}

// PeerAdmission is an authenticated BAP publication, not a detached transport
// record. Cancellation retires queued and in-flight work for this admission.
type PeerAdmission struct {
	Context    context.Context
	Host       *Identity
	PeerRecord worldwire.PeerRecord
	PeerName   string
}

func (a PeerAdmission) Current() bool {
	if a.Context == nil || a.Host == nil {
		return false
	}
	return a.Context.Err() == nil
}
