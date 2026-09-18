package bap

// Warmind can split the initial world commit into a 121-byte current-world
// report and a 10-byte identity delta. Retail coalesces both into 130 bytes.
// Require the same nonzero owner on both reports before publishing the scene.
type warmindStartupHandoff struct {
	worldOwner, identityOwner uint64
}

func (h warmindStartupHandoff) ready() bool {
	return h.worldOwner != 0 && h.worldOwner == h.identityOwner
}

func (s *Session) warmindStartupHandoffRequest(req SelectedAccountRequest) bool {
	if req.Kind != SAClientAuthoritativeDataUpdate || s.restorationSocket != 1 {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.restorationSent["restoration-authority-5"] || s.restorationSent["restoration-handoff"] {
		return false
	}
	d, ok := decodeWorldAuthority(req.Marshal()[21:])
	if !ok || len(d.ExtraState) != 0 || len(d.GoalState) != 0 {
		return false
	}
	owner, identity := d.Identity[4]
	identityOnly := identity && owner != 0 && len(d.Identity) == 1 && len(d.IdentityArrays) == 0 && !d.WorldPresent
	c, r := d.Current, d.Requested
	world := c != nil && c.Ordinal == 56 && c.Index == 56 && c.Hash == 0xae62b01b && c.Kind == 1 && c.Mode == 0 &&
		c.Peer != nil && c.Peer.Role == 2 && len(c.Peer.Record) == 78 && c.Peer.Owner != 0 &&
		r != nil && r.Ordinal == -1 && r.Index == -1 && r.Hash == 0x811c9dc5 && r.Kind == 0 &&
		r.Peer != nil && r.Peer.Role == 0 && len(r.Peer.Record) == 0 && r.Peer.Owner == 0 && d.State != nil && *d.State == 0
	if world {
		s.warmindStartup.worldOwner = c.Peer.Owner
		if identity && owner != 0 {
			s.warmindStartup.identityOwner = owner
		}
	} else if identityOnly {
		s.warmindStartup.identityOwner = owner
	} else {
		return false
	}
	return s.warmindStartup.ready()
}

func storyAdmissionPeerRequest(name string, req SelectedAccountRequest) bool {
	switch name {
	case "warmind-admission-peer", "warmind-secondary-admission-peer", "dark-within-admission-peer", "dark-within-secondary-admission-peer":
		// decodeWorldAuthority consumes the full schema, including optional
		// identity arrays. Packet length is not an ownership discriminator.
		return darkWithinAdmissionPeer(req)
	}
	return false
}
