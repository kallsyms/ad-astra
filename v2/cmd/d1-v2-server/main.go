package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"github.com/kallsyms/ad-astra/v2/internal/app"
)

func main() {
	if len(os.Args) < 2 || os.Args[1] != "serve" {
		_, _ = fmt.Fprintf(os.Stderr, "usage: %s serve [flags]\n", os.Args[0])
		os.Exit(2)
	}

	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	cfg := app.DefaultConfig()
	historyDir := os.Getenv("D1_CHANGELOG_GIT_DIR")
	if historyDir == "" {
		historyDir = cfg.ChangelogGitDir
	}
	fs.StringVar(&cfg.ChangelogGitDir, "changelog-git-dir", historyDir, "Git repository for login changelog; empty disables")
	fs.StringVar(&cfg.APIOrigin, "api-origin", os.Getenv("AD_ASTRA_API_ORIGIN"), "public API origin for browser OAuth callback")
	fs.StringVar(&cfg.MetricsAddr, "metrics", cfg.MetricsAddr, "Prometheus operator listen address; empty disables")
	fs.BoolVar(&cfg.Sandbox, "sandbox", cfg.Sandbox, "enable authenticated account-scoped /Sandbox/ APIs")
	fs.StringVar(&cfg.IdentityURL, "identity-url", os.Getenv("AD_ASTRA_IDENTITY_URL"), "Ad Astra account service HTTPS origin")
	fs.StringVar(&cfg.IdentityClientID, "identity-client-id", os.Getenv("AD_ASTRA_CLIENT_ID"), "registered environment OAuth client ID")
	cfg.IdentityClientSecret = os.Getenv("AD_ASTRA_CLIENT_SECRET")
	fs.StringVar(&cfg.RPCNPublicKeyFile, "rpcn-public-key", cfg.RPCNPublicKeyFile, "trusted RPCN secp224k1 PUBLIC KEY PEM (required unless insecure local auth)")
	fs.StringVar(&cfg.RPCNServiceID, "rpcn-service-id", cfg.RPCNServiceID, "expected signed NP ticket service ID")
	fs.BoolVar(&cfg.InsecureLocalAuth, "insecure-local-auth", cfg.InsecureLocalAuth, "UNSAFE: allow unsigned offline research game logins (API authentication is still required)")

	if dsn := os.Getenv("D1_DATABASE_URL"); dsn != "" {
		cfg.DBPath = dsn
	}
	fs.StringVar(&cfg.DBPath, "db", cfg.DBPath, "SQLite path or PostgreSQL postgres:// connection URL")
	fs.StringVar(&cfg.HTTPAddr, "http", cfg.HTTPAddr, "HTTP listen address")
	fs.StringVar(&cfg.HTTPSAddr, "https", cfg.HTTPSAddr, "HTTPS listen address")
	fs.StringVar(&cfg.CertFile, "cert", cfg.CertFile, "TLS certificate file")
	fs.StringVar(&cfg.KeyFile, "key", cfg.KeyFile, "TLS private key file")
	fs.StringVar(&cfg.BAPMainAddr, "bap-main", cfg.BAPMainAddr, "main BAP TCP listen address")
	fs.StringVar(&cfg.BAPActivityAddr, "bap-activity", cfg.BAPActivityAddr, "activity BAP TCP listen address; use external to advertise the default endpoint without binding it")
	fs.StringVar(&cfg.STUNAlternateIP, "stun-alternate-ip", cfg.STUNAlternateIP, "explicit local IP for alternate-source SignOn NAT replies")
	fs.StringVar(&cfg.STUNAddrs, "stun", cfg.STUNAddrs, "comma-separated STUN UDP listen addresses")
	fs.StringVar(&cfg.WorldUDPAddrs, "world-udp", cfg.WorldUDPAddrs, "comma-separated world/activity UDP listen addresses")
	fs.StringVar(&cfg.TraceDir, "trace-dir", cfg.TraceDir, "directory for v2 BAP JSONL traces")
	fs.StringVar(&cfg.Seed, "seed", cfg.Seed, "initial DB seed: none (default); opt-in demos: tower-solo-gold, d1-showcase, guardian-intro")
	fs.StringVar(&cfg.ServiceLocator, "service-locator", cfg.ServiceLocator, "override BAP service-select locator")
	fs.StringVar(&cfg.ContentManifest, "content-manifest-file", cfg.ContentManifest, "validated content catalog JSON or signed/unsigned manifest protobuf (default: embedded signed PS3 catalog)")
	fs.StringVar(&cfg.ContentBaseURL, "content-base-url", cfg.ContentBaseURL, "override retail content base URL advertised by SignOn")
	fs.StringVar(&cfg.ContentPath, "content-path", cfg.ContentPath, "override retail content manifest path advertised by SignOn")
	fs.StringVar(&cfg.PackageDir, "package-dir", cfg.PackageDir, "explicit package directory for unsigned manifest synthesis; requires a client accepting unsigned manifests")
	fs.Func("package-namespace", "namespace for explicit package synthesis (default 0xd00000bb; update 0xa0000001)", func(value string) error {
		parsed, err := strconv.ParseUint(value, 0, 32)
		if err != nil {
			return err
		}
		cfg.PackageNamespace = uint32(parsed)
		return nil
	})
	fs.BoolVar(&cfg.HTTPSCleartextOK, "https-accept-cleartext", cfg.HTTPSCleartextOK, "diagnostic: accept cleartext HTTP on HTTPS listener")
	fs.BoolVar(&cfg.VenusPeerReservationSequence, "venus-peer-reservation-sequence", cfg.VenusPeerReservationSequence, "diagnostic: advertise a server peer and initiate transport/control only; does not originate a world join")
	fs.BoolVar(&cfg.RemoteHostJoinSequence, "remote-host-join-sequence", cfg.RemoteHostJoinSequence, "diagnostic: advertise a server peer and await client-originated transport; does not provide a world host")
	fs.BoolVar(&cfg.SharedTower, "shared-tower", cfg.SharedTower, "enable shared Tower peer admission (isolated client network addresses required)")
	fs.BoolVar(&cfg.ExperimentalStrikePeers, "experimental-strike-peers", cfg.ExperimentalStrikePeers, "diagnostic: enable queued peers and shared Devils Lair admission; reliable peer application replication remains unsupported")
	fs.StringVar(&cfg.LocalAccountBindingsFile, "local-account-bindings", cfg.LocalAccountBindingsFile, "local harness JSON map of client IPs to existing DB accounts; not authentication")
	fs.Uint64Var(&cfg.ActivityKeyOverride, "activity-key", cfg.ActivityKeyOverride, "retired capture-era option; any nonzero value is rejected")
	fs.StringVar(&cfg.ActivityLaunchOverride, "activity-launch-override", cfg.ActivityLaunchOverride, "experimental: select a generated authored activity; known values: mars-exclusion, cosmodrome-patrol")
	fs.StringVar(&cfg.ActivityAuthorityOverride, "activity-authority-override", cfg.ActivityAuthorityOverride, "retired capture-era option; any nonempty value is rejected")
	fs.Uint64Var(&cfg.RosterLevelOverride, "roster-level-override", cfg.RosterLevelOverride, "retired: nonzero values reject; update the owned character level")
	fs.StringVar(&cfg.ActivityPrepGateFile, "activity-prep-gate-file", cfg.ActivityPrepGateFile, "diagnostic: wait for this readiness marker before publishing generated main activity-prep rows")
	fs.StringVar(&cfg.WarmindLocalInitialization, "warmind-local-initialization", cfg.WarmindLocalInitialization, "diagnostic: replace first-entry private Warmind locals with constructor, triggers, bindings, members or objects defaults")
	fs.StringVar(&cfg.RestorationLocalInitialization, "restoration-local-initialization", cfg.RestorationLocalInitialization, "diagnostic: replace first-entry Dock locals with constructor, triggers, bindings or members defaults")
	fs.IntVar(&cfg.WorldPopulationBudget, "world-population-budget", cfg.WorldPopulationBudget, "maximum ambient actors per authored public scene; 0 uses 16 (local scheduling policy)")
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
