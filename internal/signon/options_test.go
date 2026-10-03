package signon

import (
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
	root, err := wire.Parse(AccountDetailResponse(Options{}))
	if err != nil {
		t.Fatal(err)
	}
	detail, err := wire.Parse(root[1].Bytes)
	if err != nil {
		t.Fatal(err)
	}
	assertVarint(t, detail[2], 3, DefaultRefreshSeconds)
}
