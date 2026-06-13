package demonware

import "sync"

var (
	sessionMu        sync.RWMutex
	tokenSessionKey  [24]byte
	haveTokenSession bool
)

type SessionKeyCandidate struct {
	Name string
	Key  [24]byte
}

func SetTokenSessionKey(key []byte) {
	if len(key) != len(tokenSessionKey) {
		return
	}
	sessionMu.Lock()
	defer sessionMu.Unlock()
	copy(tokenSessionKey[:], key)
	haveTokenSession = true
}

func SessionKeyCandidates() []SessionKeyCandidate {
	candidates := []SessionKeyCandidate{
		{Name: "fixed", Key: FixedSessionKey},
		{Name: "fixed-swap32", Key: swap32(FixedSessionKey)},
	}

	sessionMu.RLock()
	defer sessionMu.RUnlock()
	if haveTokenSession {
		candidates = append(candidates,
			SessionKeyCandidate{Name: "token", Key: tokenSessionKey},
			SessionKeyCandidate{Name: "token-swap32", Key: swap32(tokenSessionKey)},
		)
	}
	return candidates
}

func swap32(in [24]byte) [24]byte {
	var out [24]byte
	for i := 0; i < len(in); i += 4 {
		out[i+0] = in[i+3]
		out[i+1] = in[i+2]
		out[i+2] = in[i+1]
		out[i+3] = in[i+0]
	}
	return out
}
