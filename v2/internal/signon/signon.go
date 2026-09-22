// Package signon supplies live-session defaults to the shared SignOn codec.
package signon

import (
	shared "github.com/kallsyms/ad-astra/internal/signon"
	"time"
)

type Options = shared.Options

const (
	DefaultRefreshSeconds       = shared.DefaultRefreshSeconds
	ModeSuccess                 = shared.ModeSuccess
	ModeAccountDetail           = shared.ModeAccountDetail
	ModeAccountDetailOnce       = shared.ModeAccountDetailOnce
	ModeAccountDetailMatrix     = shared.ModeAccountDetailMatrix
	ModeAccountDetailMatrixOnce = shared.ModeAccountDetailMatrixOnce
)

func liveOptions(opts Options) Options {
	if opts.ServerTime.IsZero() {
		opts.ServerTime = time.Now()
	}
	if opts.RefreshSeconds == 0 {
		opts.RefreshSeconds = DefaultRefreshSeconds
	}
	if opts.SessionExpires.IsZero() {
		opts.SessionExpires = opts.ServerTime.Add(time.Duration(opts.RefreshSeconds) * time.Second)
	}
	opts.RetailRefreshSeconds = opts.RefreshSeconds
	if opts.FeatureFlagsSet {
		opts.RootFeatureFlags = &opts.FeatureFlags
	}
	return opts
}
func ResponseForRequest(opts Options, attempt uint64, request []byte) []byte {
	return shared.ResponseForRequest(liveOptions(opts), attempt, request)
}
func Response(opts Options, attempt uint64) []byte {
	return shared.Response(liveOptions(opts), attempt)
}
func SuccessResponse(opts Options) []byte       { return shared.SuccessResponse(liveOptions(opts)) }
func AccountDetailResponse(opts Options) []byte { return shared.AccountDetailResponse(opts) }
func AccountDetailMatrixResponse(opts Options) []byte {
	return shared.AccountDetailMatrixResponse(opts)
}
func SignOnOptOutRequest(body []byte) bool { return shared.SignOnOptOutRequest(body) }
func SessionBlobFromHexOrDefault(raw string) ([]byte, error) {
	return shared.SessionBlobFromHexOrDefault(raw)
}
