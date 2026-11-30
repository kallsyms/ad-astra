//go:build !lockorder

package bap

import "sync"

type tieredMutex[R lockRankSpec] struct {
	sync.Mutex
}

// LockOrdered acquires a same-rank mutex under a deterministic key order.
// In non-lockorder builds this compiles directly to sync.Mutex.Lock.
func (m *tieredMutex[R]) LockOrdered(_ string) {
	m.Lock()
}

type tieredRWMutex[R lockRankSpec] struct {
	sync.RWMutex
}
