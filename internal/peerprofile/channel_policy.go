package peerprofile

import (
	"sync"
	"time"

	"github.com/kallsyms/ad-astra/internal/worldwire"
)

const (
	// Native default configuration 00127100: +0xd5c, +0xd30 and +0x5ac.
	InitialSequenceRate  = 20
	InitialConnectRetry  = 500 * time.Millisecond
	AcceptedConnectRetry = 15 * time.Second
	// 0094292c: channel+0x18 (6000ms) plus 0028a7a4 (2*500ms).
	EstablishmentTimeout = 7 * time.Second
	// Unattached send gate 008a8138, independent of caller pump frequency.
	InitialChannelSendFloor = 10 * time.Millisecond
)

// ConnectionAllocator belongs to one network owner. The slot counter belongs
// to a reusable connection slot and survives application-attempt reopen.
// Native 008a0924 combines both counters, excluding the invalid generation.
type ConnectionAllocator struct {
	mu             sync.Mutex
	origin         time.Time
	managerCounter uint32
}

func (a *ConnectionAllocator) Next(slotCounter *uint32, address worldwire.PeerAddress) ConnectionAttempt {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.next(a.nowMillis(), slotCounter, address)
}

func (a *ConnectionAllocator) NowMillis() uint64 {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.nowMillis()
}

func (a *ConnectionAllocator) nowMillis() uint64 {
	now := time.Now()
	if a.origin.IsZero() {
		a.origin = now
	}
	return uint64(now.Sub(a.origin).Milliseconds())
}

// NextAt accepts an explicit elapsed monotonic clock for offline state audits.
// It uses the same generation allocator and native policy as live allocation.
func (a *ConnectionAllocator) NextAt(clockMillis uint64, slotCounter *uint32, address worldwire.PeerAddress) ConnectionAttempt {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.next(clockMillis, slotCounter, address)
}

func (a *ConnectionAllocator) next(clockMillis uint64, slotCounter *uint32, address worldwire.PeerAddress) ConnectionAttempt {
	generation := (a.managerCounter << 2) | (*slotCounter & 3)
	if generation == ^uint32(0) {
		a.managerCounter = 0
		generation = *slotCounter & 3
	}
	a.managerCounter++
	*slotCounter = *slotCounter + 1
	// Application-attempt reset 0089e818 truncates the clock/product to 32
	// bits before signed division; this is not a running sequence rollover.
	initial := uint32(int32(uint32(clockMillis)*InitialSequenceRate)/1000) & 0x3fffffff
	return ConnectionAttempt{Generation: generation, InitialSequence: initial, Address: address}
}
