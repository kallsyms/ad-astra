package peerprofile

import (
	"testing"

	"github.com/kallsyms/ad-astra/internal/worldwire"
)

func TestConnectionAllocatorSeparatesSlotLifetimesFromClock(t *testing.T) {
	var allocator ConnectionAllocator
	var firstSlot, secondSlot uint32
	first := allocator.NextAt(1000, &firstSlot, worldwire.PeerAddress{})
	second := allocator.NextAt(1000, &secondSlot, worldwire.PeerAddress{})
	reopened := allocator.NextAt(1050, &firstSlot, worldwire.PeerAddress{})
	if first.InitialSequence != 20 || second.InitialSequence != 20 || reopened.InitialSequence != 21 {
		t.Fatalf("clock policy differs: %v %v %v", first, second, reopened)
	}
	if first.Generation != 0 || second.Generation != 4 || reopened.Generation != 9 || firstSlot != 2 || secondSlot != 1 {
		t.Fatalf("manager/slot lifetime differs: %v %v %v", first, second, reopened)
	}
	allocator.managerCounter = 0x3fffffff
	firstSlot = 3
	wrapped := allocator.NextAt(0, &firstSlot, worldwire.PeerAddress{})
	if wrapped.Generation != 3 || allocator.managerCounter != 1 || firstSlot != 4 {
		t.Fatalf("invalid generation sentinel allocated: %+v", wrapped)
	}
}

func TestConnectionAllocatorUsesNativeSignedProductBeforeInitialMask(t *testing.T) {
	var allocator ConnectionAllocator
	var slot uint32
	// First elapsed millisecond crossing the signed 32-bit product boundary.
	// Native mullw/mulhw/srawi sequence at 0089e868 truncates before division.
	attempt := allocator.NextAt(107374183, &slot, worldwire.PeerAddress{})
	if attempt.InitialSequence != 1071594341 {
		t.Fatalf("initial clock-product overflow differs: %d", attempt.InitialSequence)
	}
}
