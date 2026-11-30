//go:build lockorder

package bap

import (
	"bytes"
	"fmt"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
)

type heldLock struct {
	ptr        any
	meta       lockMeta
	orderKey   string
	acquiredAt string
}

var (
	lockTrackerMu     sync.Mutex
	lockTrackerStacks = make(map[uint64][]heldLock)
)

func currentGoroutineID() uint64 {
	var buf [64]byte
	n := runtime.Stack(buf[:], false)
	// Format: "goroutine 123 [running]:\n..."
	line := buf[:n]
	line = bytes.TrimPrefix(line, []byte("goroutine "))
	space := bytes.IndexByte(line, ' ')
	if space <= 0 {
		return 0
	}
	id, err := strconv.ParseUint(string(line[:space]), 10, 64)
	if err != nil {
		return 0
	}
	return id
}

func lockCallerLocation(skip int) string {
	_, file, line, ok := runtime.Caller(skip)
	if !ok {
		return "unknown"
	}
	if idx := strings.LastIndex(file, "/"); idx >= 0 {
		file = file[idx+1:]
	}
	return fmt.Sprintf("%s:%d", file, line)
}

func formatHeldLocks(held []heldLock) string {
	var b strings.Builder
	for i, h := range held {
		if i > 0 {
			b.WriteString(" -> ")
		}
		fmt.Fprintf(&b, "%s[%s/rank=%d", h.meta.name, h.meta.tier, h.meta.rank)
		if h.orderKey != "" {
			fmt.Fprintf(&b, "/key=%q", h.orderKey)
		}
		fmt.Fprintf(&b, " @ %s]", h.acquiredAt)
	}
	return b.String()
}

func lockOrderCheck(ptr any, meta lockMeta, orderKey string) {
	gid := currentGoroutineID()
	lockTrackerMu.Lock()
	held := lockTrackerStacks[gid]
	var violation string
	for _, h := range held {
		if h.ptr == ptr {
			violation = fmt.Sprintf(
				"re-entrant lock acquisition of %s (%s, rank=%d) already held from %s",
				meta.name, meta.tier, meta.rank, h.acquiredAt,
			)
			break
		}
		if h.meta.rank > meta.rank {
			violation = fmt.Sprintf(
				"lock hierarchy violation: acquiring %s (%s, rank=%d) while holding %s (%s, rank=%d, acquired at %s)",
				meta.name, meta.tier, meta.rank,
				h.meta.name, h.meta.tier, h.meta.rank, h.acquiredAt,
			)
			break
		}
		if h.meta.rank == meta.rank {
			if orderKey != "" && h.orderKey != "" && orderKey > h.orderKey {
				continue
			}
			violation = fmt.Sprintf(
				"same-rank lock order violation: acquiring %s (%s, rank=%d, key=%q) while holding %s (%s, rank=%d, key=%q, acquired at %s)",
				meta.name, meta.tier, meta.rank, orderKey,
				h.meta.name, h.meta.tier, h.meta.rank, h.orderKey, h.acquiredAt,
			)
			break
		}
	}
	var heldCopy []heldLock
	if violation != "" {
		heldCopy = append([]heldLock(nil), held...)
	}
	lockTrackerMu.Unlock()
	if violation != "" {
		panic(fmt.Sprintf("%s\nheld locks: %s\n%s", violation, formatHeldLocks(heldCopy), debug.Stack()))
	}
}

func lockOrderPush(ptr any, meta lockMeta, orderKey string, callerSkip int) {
	gid := currentGoroutineID()
	loc := lockCallerLocation(callerSkip)
	lockTrackerMu.Lock()
	lockTrackerStacks[gid] = append(lockTrackerStacks[gid], heldLock{
		ptr:        ptr,
		meta:       meta,
		orderKey:   orderKey,
		acquiredAt: loc,
	})
	lockTrackerMu.Unlock()
}

func lockOrderPop(ptr any) {
	gid := currentGoroutineID()
	lockTrackerMu.Lock()
	held := lockTrackerStacks[gid]
	for i := len(held) - 1; i >= 0; i-- {
		if held[i].ptr == ptr {
			held = append(held[:i], held[i+1:]...)
			if len(held) == 0 {
				delete(lockTrackerStacks, gid)
			} else {
				lockTrackerStacks[gid] = held
			}
			lockTrackerMu.Unlock()
			return
		}
	}
	lockTrackerMu.Unlock()
}

type tieredMutex[R lockRankSpec] struct {
	mu sync.Mutex
}

func (m *tieredMutex[R]) Lock() {
	var spec R
	meta := spec.lockMeta()
	lockOrderCheck(m, meta, "")
	m.mu.Lock()
	lockOrderPush(m, meta, "", 3)
}

func (m *tieredMutex[R]) LockOrdered(orderKey string) {
	var spec R
	meta := spec.lockMeta()
	lockOrderCheck(m, meta, orderKey)
	m.mu.Lock()
	lockOrderPush(m, meta, orderKey, 3)
}

func (m *tieredMutex[R]) TryLock() bool {
	if !m.mu.TryLock() {
		return false
	}
	var spec R
	lockOrderPush(m, spec.lockMeta(), "", 3)
	return true
}

func (m *tieredMutex[R]) Unlock() {
	lockOrderPop(m)
	m.mu.Unlock()
}

type tieredRWMutex[R lockRankSpec] struct {
	mu sync.RWMutex
}

func (m *tieredRWMutex[R]) Lock() {
	var spec R
	meta := spec.lockMeta()
	lockOrderCheck(m, meta, "")
	m.mu.Lock()
	lockOrderPush(m, meta, "", 3)
}

func (m *tieredRWMutex[R]) TryLock() bool {
	if !m.mu.TryLock() {
		return false
	}
	var spec R
	lockOrderPush(m, spec.lockMeta(), "", 3)
	return true
}

func (m *tieredRWMutex[R]) Unlock() {
	lockOrderPop(m)
	m.mu.Unlock()
}

func (m *tieredRWMutex[R]) RLock() {
	var spec R
	meta := spec.lockMeta()
	lockOrderCheck(m, meta, "")
	m.mu.RLock()
	lockOrderPush(m, meta, "", 3)
}

func (m *tieredRWMutex[R]) TryRLock() bool {
	if !m.mu.TryRLock() {
		return false
	}
	var spec R
	lockOrderPush(m, spec.lockMeta(), "", 3)
	return true
}

func (m *tieredRWMutex[R]) RUnlock() {
	lockOrderPop(m)
	m.mu.RUnlock()
}
