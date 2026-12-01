package bap

import (
	"bytes"
	"testing"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// The 56578 client's request_activity_host for a fresh A Guardian Rises
// begins its activity descriptor at bit 38. Only the 49 descriptor bits
// are retained here. The seven trailing bits in this fixture are padding.
func TestOrbisFreshLaunchDescriptor(t *testing.T) {
	native := []byte{0x50, 0x14, 0x8f, 0xef, 0xff, 0xe0, 0x00}
	reader := newBubbleReader(native)
	d := readActivityDescriptor(reader, bapwire.ClientBuildOrbis56578)
	if reader.err != nil || reader.Position != 49 || d.Unknown01 != 1 ||
		d.ResolvedIndex != 164 || d.CheckpointOrdinal != -1 || d.Orbis.Unknown06 != -1 || d.Orbis.Count != 0 {
		t.Fatalf("client launch descriptor consumed %d bits: %+v (%v)", reader.Position, d, reader.err)
	}

	// With no variables or optional indices, 80800b8f places the descriptor
	// at bit 795. The following field is the active Director index.
	body, err := (GlobalActivityState{Descriptor: d, ActiveActivityIndex: 164}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	reader = newBubbleReader(body)
	reader.Position = 795
	got, err := reader.ReadBits(49)
	if err != nil || !bytes.Equal(got, native) || reader.u(16) != 0x80a4 {
		t.Fatalf("server activity identity at bit 795: %x (%v)", got, err)
	}
}
