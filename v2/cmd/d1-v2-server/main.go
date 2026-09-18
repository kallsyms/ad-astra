package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/kallsyms/ad-astra/v2/internal/app"
)

func main() {
	if len(os.Args) < 2 || os.Args[1] != "serve" {
		_, _ = fmt.Fprintf(os.Stderr, "usage: %s serve [flags]\n", os.Args[0])
		os.Exit(2)
	}

	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	cfg := app.Config{}
	historyDir := os.Getenv("D1_CHANGELOG_GIT_DIR")
	if historyDir == "" {
		historyDir = "."
	}
	fs.StringVar(&cfg.ChangelogGitDir, "changelog-git-dir", historyDir, "Git repository for login changelog; empty disables")
	fs.StringVar(&cfg.APIOrigin, "api-origin", os.Getenv("AD_ASTRA_API_ORIGIN"), "public API origin for browser OAuth callback")
	fs.StringVar(&cfg.MetricsAddr, "metrics", "127.0.0.1:9091", "Prometheus operator listen address; empty disables")
	fs.BoolVar(&cfg.Sandbox, "sandbox", false, "enable authenticated account-scoped /Sandbox/ APIs")
	fs.StringVar(&cfg.IdentityURL, "identity-url", os.Getenv("AD_ASTRA_IDENTITY_URL"), "Ad Astra account service HTTPS origin")
	fs.StringVar(&cfg.IdentityClientID, "identity-client-id", os.Getenv("AD_ASTRA_CLIENT_ID"), "registered environment OAuth client ID")
	cfg.IdentityClientSecret = os.Getenv("AD_ASTRA_CLIENT_SECRET")
	fs.StringVar(&cfg.RPCNPublicKeyFile, "rpcn-public-key", "", "trusted RPCN secp224k1 PUBLIC KEY PEM (required unless insecure local auth)")
	fs.StringVar(&cfg.RPCNServiceID, "rpcn-service-id", "UP0002-BLUS31181_00", "expected signed NP ticket service ID")
	fs.BoolVar(&cfg.InsecureLocalAuth, "insecure-local-auth", false, "UNSAFE: allow unsigned offline research game logins (API authentication is still required)")

	fs.StringVar(&cfg.DBPath, "db", databaseDefault(), "SQLite path or PostgreSQL postgres:// connection URL")
	fs.StringVar(&cfg.HTTPAddr, "http", "127.0.0.1:8080", "HTTP listen address")
	fs.StringVar(&cfg.HTTPSAddr, "https", "127.0.0.1:8443", "HTTPS listen address")
	fs.StringVar(&cfg.CertFile, "cert", "", "TLS certificate file")
	fs.StringVar(&cfg.KeyFile, "key", "", "TLS private key file")
	fs.StringVar(&cfg.BAPMainAddr, "bap-main", "127.0.0.1:10000", "main BAP TCP listen address")
	fs.StringVar(&cfg.BAPActivityAddr, "bap-activity", "127.0.0.1:30001", "activity BAP TCP listen address; use external to advertise the default endpoint without binding it")
	fs.StringVar(&cfg.STUNAlternateIP, "stun-alternate-ip", "", "explicit local IP for alternate-source SignOn NAT replies")
	fs.StringVar(&cfg.STUNAddrs, "stun", "127.0.0.2:3478,127.0.0.2:3074", "comma-separated STUN UDP listen addresses")
	fs.StringVar(&cfg.WorldUDPAddrs, "world-udp", "", "comma-separated world/activity UDP listen addresses")
	fs.StringVar(&cfg.TraceDir, "trace-dir", ".d1/v2/traces", "directory for v2 BAP JSONL traces")
	fs.StringVar(&cfg.Seed, "seed", "none", "initial DB seed: none (default); opt-in demos: tower-solo-gold, d1-showcase, guardian-intro")
	fs.StringVar(&cfg.ServiceLocator, "service-locator", "", "override BAP service-select locator")
	fs.StringVar(&cfg.ContentManifest, "content-manifest-file", "", "raw content manifest file to serve")
	fs.StringVar(&cfg.ContentBaseURL, "content-base-url", "", "override retail content base URL advertised by SignOn")
	fs.StringVar(&cfg.ContentPath, "content-path", "", "override retail content manifest path advertised by SignOn")
	fs.StringVar(&cfg.PackageDir, "package-dir", "", "Destiny package directory for manifest synthesis")
	fs.BoolVar(&cfg.HTTPSCleartextOK, "https-accept-cleartext", false, "diagnostic: accept cleartext HTTP on HTTPS listener")
	fs.BoolVar(&cfg.VenusPeerReservationSequence, "venus-peer-reservation-sequence", false, "experimental: enable the reconstructed Venus peer-reservation sequence")
	fs.BoolVar(&cfg.RemoteHostJoinSequence, "remote-host-join-sequence", false, "experimental: make the local client join the advertised activity host instead of accepting an inbound peer")
	fs.BoolVar(&cfg.SharedTower, "shared-tower", false, "enable shared Tower peer admission (isolated client network addresses required)")
	fs.BoolVar(&cfg.ExperimentalStrikePeers, "experimental-strike-peers", false, "experimental: enable queued peers and shared Devils Lair startup (normal launches use the verified solo fallback)")
	fs.StringVar(&cfg.LocalAccountBindingsFile, "local-account-bindings", "", "local harness JSON map of client IPs to existing DB accounts; not authentication")
	fs.Uint64Var(&cfg.ActivityKeyOverride, "activity-key", 0, "experimental: replace the Ishtar selected-account activity key with this 32-bit value")
	fs.StringVar(&cfg.ActivityLaunchOverride, "activity-launch-override", "", "experimental: route a working launch selector through a server-selected captured activity; known values: mars-exclusion, cosmodrome-patrol, cosmodrome-patrol-venus-carrier")
	fs.StringVar(&cfg.ActivityAuthorityOverride, "activity-authority-override", "", "experimental: project a server-selected internal activity identity into authority state; known values include dreadnaught-touchdown, dreadnaught-patrol, patrol-plains-oasis, patrol-plains-oasis-staged, patrol-plains-oasis-mars-prep, patrol-plains-oasis-mars-activation, patrol-plains-oasis-forced-destination, patrol-plains-oasis-cosmo-access, patrol-plains-oasis-split-index, and venus-ishtar-portable")
	fs.Uint64Var(&cfg.RosterLevelOverride, "roster-level-override", 0, "experimental: project captured selected-character state to this level (1..40); roster cards retain database levels")
	fs.StringVar(&cfg.CharacterInventoryFixtureOverride, "character-inventory-fixture", "", "experimental: select a capture-backed character inventory/progression snapshot independently of destination; aliases: tower, moon, venus, mars, reef, reef-preunlock")
	fs.DurationVar(&cfg.ActivityPrepDelay, "activity-prep-delay", 0, "override the launch-anchor-to-main-activity-prep delay; Cosmodrome patrol uses activity handoff, other destinations use Director selection; 0 keeps capture timing")
	fs.StringVar(&cfg.ActivityPrepGateFile, "activity-prep-gate-file", "", "experimental: wait for this activity-replay marker before publishing the prebuilt main activity-prep rows")
	fs.StringVar(&cfg.WarmindLocalInitialization, "warmind-local-initialization", "", "diagnostic: replace first-entry private Warmind locals with constructor, triggers, bindings, members or objects defaults")
	fs.StringVar(&cfg.RestorationLocalInitialization, "restoration-local-initialization", "", "diagnostic: replace first-entry Dock locals with constructor, triggers, bindings or members defaults")
	fs.StringVar(&cfg.TowerSensorProbeFile, "tower-sensor-probe-file", "", "diagnostic: apply bounded S05 records from a local file in shared Tower")
	fs.StringVar(&cfg.PatrolSensorProbeFile, "patrol-sensor-probe-file", "", "diagnostic: apply a bounded local S05 probe once per id in Mothyards Patrol")
	fs.DurationVar(&cfg.ActivityPrepGateDelay, "activity-prep-gate-delay", 0, "experimental: delay publication by this duration after observing -activity-prep-gate-file")
	fs.DurationVar(&cfg.ActivityPrepGateRowDelay, "activity-prep-gate-row-delay", 0, "experimental: delay between prebuilt activity-prep rows, after the timer or optional -activity-prep-gate-file")
	fs.StringVar(&cfg.ActivityPostDirectorGateFile, "activity-post-director-gate-file", "", "experimental: for split-process Plains replay, wait for this activity-join marker before publishing the main post-Director resource pair")
	if err := fs.Parse(os.Args[2:]); err != nil {
		os.Exit(2)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := app.Run(ctx, cfg); err != nil {
		logger.Error("v2 server failed", "err", err)
		os.Exit(1)
	}
}

func databaseDefault() string {
	if dsn := os.Getenv("D1_DATABASE_URL"); dsn != "" {
		return dsn
	}
	return ".d1/v2/server.sqlite"
}
