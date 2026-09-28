package worldhost

import (
	"sync"
	"testing"

	"github.com/kallsyms/ad-astra/internal/peerprofile"
	"github.com/kallsyms/ad-astra/internal/worldwire"
)

func TestConcurrentAdvertisementReadersSeeCompletePublication(t *testing.T) {
	host, err := NewIdentity(worldwire.SockAddr{PortLE: 3074})
	if err != nil {
		t.Fatal(err)
	}
	var workers sync.WaitGroup
	for worker := 0; worker < 4; worker++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for i := 1; i <= 100; i++ {
				value, _ := peerprofile.EmptyAdvertisement(uint32(i), 3, 3)
				value.State.Unknown0C = new(uint32)
				*value.State.Unknown0C = uint32(i)
				if err := host.PublishAdvertisement(value); err != nil {
					t.Error(err)
					return
				}
				current := host.Advertisement()
				if current.State.Unknown0C == nil || *current.State.Unknown0C != current.State.Unknown08 {
					t.Error("reader observed a partial publication")
					return
				}
			}
		}()
	}
	workers.Wait()
}

func TestAdvertisementOwnsItsSnapshotAndRejectsUnserializableState(t *testing.T) {
	host, err := NewIdentity(worldwire.SockAddr{IP: [4]byte{127, 0, 0, 1}, PortLE: 3074})
	if err != nil {
		t.Fatal(err)
	}
	initial := host.Advertisement()
	if initial.State.Unknown08 != 0x811c9dc5 || initial.State.OccupiedPlayerSlots != 0 || initial.State.AvailablePlayerSlots != 0 {
		t.Fatal("unpublished host claimed an activity or players")
	}
	value, _ := peerprofile.EmptyAdvertisement(123, 3, 3)
	extra := uint32(456)
	value.State.Unknown0C = &extra
	value.State.Players.Entries = []worldwire.PlayerSetEntry{{Unknown14: -1}}
	if err := host.PublishAdvertisement(value); err != nil {
		t.Fatal(err)
	}
	extra = 789
	value.State.Players.Entries[0].Unknown14 = 5
	current := host.Advertisement()
	if *current.State.Unknown0C != 456 || current.State.Players.Entries[0].Unknown14 != -1 {
		t.Fatal("caller mutated published snapshot")
	}
	current.State.Players.Entries[0].Unknown14 = 7
	if host.Advertisement().State.Players.Entries[0].Unknown14 != -1 {
		t.Fatal("snapshot reader mutated host state")
	}
	value.State.Players.Entries[0].Unknown14 = 32
	if err := host.PublishAdvertisement(value); err == nil {
		t.Fatal("accepted unencodable player state")
	}
	if host.Advertisement().State.Unknown08 != 123 {
		t.Fatal("rejected publication replaced current activity")
	}
}
