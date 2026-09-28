package worldhost

import (
	"testing"

	"github.com/kallsyms/ad-astra/internal/worldwire"
)

func TestIdentityLifetimeAndIsolation(t *testing.T) {
	endpoint := worldwire.SockAddr{IP: [4]byte{10, 1, 2, 3}, PortLE: 3074}
	first, err := NewIdentity(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewIdentity(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	if first.Record.SecurityID == second.Record.SecurityID || first.Record.SecurityKey == second.Record.SecurityKey || first.Name == second.Name {
		t.Fatal("separate server lifetimes reused host identity")
	}
	if first.Record.SecurityID == ([8]byte{}) || first.Record.SecurityKey == ([16]byte{}) {
		t.Fatal("empty host credentials")
	}
	if first.Record.Address.Private != endpoint || first.Record.Address.Public != endpoint {
		t.Fatal("host endpoint does not match listener")
	}
}
