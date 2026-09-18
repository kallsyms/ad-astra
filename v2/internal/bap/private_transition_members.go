package bap

// Private readiness tables carry the request generation again in the local
// group's member entries, even when their authority delta contains only State.
// Keep this scoped to the retained destination/source of the current handoff.
func rewritePrivateTransitionMembers(body []byte, spec privateTransitionSpec, h lunarTransition) []byte {
	if h.flags == nil || !spec.reference(h.requested) || h.crossed {
		return body
	}
	m, ok := decodeTowerMembership(body)
	if !ok || m.Groups != 1 || len(m.Members) == 0 {
		return body
	}
	destination := func(v bubbleMember) bool {
		return v.Group == 0 && v.Index == int32(spec.Index) && v.Kind == 0
	}
	found := false
	for _, v := range m.Members {
		found = found || destination(v)
	}
	if !found {
		return body
	}
	changed := false
	for i := range m.Members {
		v := &m.Members[i]
		source := h.current != nil && h.current.Index >= 0 && h.current.Kind == 1 &&
			v.Group == 0 && v.Index == h.current.Index && v.Kind == h.current.Kind
		if (destination(*v) || source) && v.GroupStates[0] != *h.flags {
			v.GroupStates[0] = *h.flags
			changed = true
		}
	}
	if !changed {
		return body
	}
	return m.marshal()
}
