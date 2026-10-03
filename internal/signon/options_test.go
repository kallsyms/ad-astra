package signon

import (
	"bytes"
	"testing"
	"time"

	"github.com/kallsyms/ad-astra/internal/wire"
)

func TestNormalizeOptionsPrecedence(t *testing.T) {
	clock := time.Unix(1900000000, 123456789)
	expiry := clock.Add(90 * time.Minute)
	rootFlags := uint32(7)
	opts := NormalizeOptions(Options{
		ServerTime: clock, SessionExpires: expiry,
		RefreshSeconds: 300, RetailRefreshSeconds: 600,
		FeatureFlags: 3, FeatureFlagsSet: true, RootFeatureFlags: &rootFlags,
	})
	if !opts.ServerTime.Equal(clock.Truncate(time.Second)) || !opts.SessionExpires.Equal(expiry.Truncate(time.Second)) {
		t.Fatal("explicit timestamps were replaced")
	}
	if opts.RefreshSeconds != 300 || opts.RetailRefreshSeconds != 600 || *opts.RootFeatureFlags != 7 {
		t.Fatal("explicit wire overrides lost precedence")
	}
	opts = NormalizeOptions(Options{ServerTime: clock, RefreshSeconds: 300, FeatureFlagsSet: true})
	if opts.SessionExpires.Unix() != clock.Unix()+300 || opts.RetailRefreshSeconds != 300 || *opts.RootFeatureFlags != 0 {
		t.Fatal("general options did not supply omitted wire defaults")
	}
}

func TestSharedBuildersResolveCurrentLease(t *testing.T) {
	for _, retail := range []bool{false, true} {
		before := time.Now().Unix()
		root, err := wire.Parse(SuccessResponse(Options{RetailRoot: retail, RetailKeys: retail}))
		if err != nil {
			t.Fatal(err)
		}
		after := time.Now().Unix()
		var clock, expiry, refresh uint64
		for _, f := range root {
			if f.Number == 12 {
				clock = f.Value
			}
			if f.Number != 2 {
				continue
			}
			children, err := wire.Parse(f.Bytes)
			if err != nil {
				t.Fatal(err)
			}
			for _, child := range children {
				switch child.Number {
				case 5:
					expiry = child.Value
				case 11:
					refresh = child.Value
				}
			}
		}
		if refresh != DefaultRefreshSeconds || int64(expiry-refresh) < before || int64(expiry-refresh) > after {
			t.Fatalf("retail=%v expiry=%d refresh=%d outside current lease", retail, expiry, refresh)
		}
		if retail && clock+refresh != expiry {
			t.Fatal("retail root clock and expiry disagree")
		}
	}

}

// Native initialization permits an absent vector. A caller-supplied value is
// independent of the retail-compatible key/configuration options.
func TestNetworkProfileVectorIsExplicit(t *testing.T) {
	for _, retail := range []bool{false, true} {
		opts := Options{RetailKeys: retail, SessionBlob: []byte("owned bearer")}
		for _, vector := range []*NetworkProfileVector{nil, {X: 1.5, Y: -2.25, Z: 0}} {
			opts.NetworkProfileVector = vector
			root, err := wire.Parse(SuccessResponse(opts))
			if err != nil {
				t.Fatal(err)
			}
			success, err := wire.Parse(root[1].Bytes)
			if err != nil {
				t.Fatal(err)
			}
			var payload []byte
			var present bool
			for _, field := range success {
				if field.Number == 9 {
					payload, present = field.Bytes, true
				}
			}
			if vector == nil {
				if present {
					t.Fatal("default response advertises a network-profile vector")
				}
				continue
			}
			// Independent fixed32 encoding of (1.5, -2.25, 0), not retail data.
			want := []byte{0x0d, 0, 0, 0xc0, 0x3f, 0x15, 0, 0, 0x10, 0xc0, 0x1d, 0, 0, 0, 0}
			if !bytes.Equal(payload, want) {
				t.Fatalf("explicit network-profile vector = %x, want %x", payload, want)
			}
		}
	}
}
