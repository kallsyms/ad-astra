package signon

import "time"

// NormalizeOptions resolves omitted session metadata once. Explicit timestamps
// are retained at wire precision (whole seconds). An explicit retail refresh or
// root flag override takes precedence over the corresponding general option.
func NormalizeOptions(opts Options) Options {
	if opts.ServerTime.IsZero() {
		opts.ServerTime = time.Now()
	}
	opts.ServerTime = opts.ServerTime.Truncate(time.Second)
	if opts.RefreshSeconds == 0 {
		opts.RefreshSeconds = DefaultRefreshSeconds
	}
	if opts.RetailRefreshSeconds == 0 {
		opts.RetailRefreshSeconds = opts.RefreshSeconds
	}
	if opts.SessionExpires.IsZero() {
		opts.SessionExpires = opts.ServerTime.Add(time.Duration(opts.RefreshSeconds) * time.Second)
	}
	opts.SessionExpires = opts.SessionExpires.Truncate(time.Second)
	if opts.RootFeatureFlags == nil && opts.FeatureFlagsSet {
		flags := opts.FeatureFlags
		opts.RootFeatureFlags = &flags
	}
	return opts
}
