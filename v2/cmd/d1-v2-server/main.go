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
	registerAuthoredTravelFlag(fs, &cfg)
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
	fs.StringVar(&cfg.ShadNetWebAPI, "shadnet-webapi", "", "trusted shadNet WebAPI origin for Orbis authentication")
	fs.StringVar(&cfg.OrbisManifest, "orbis-manifest", "", "signed PS4 content catalog")
	fs.StringVar(&cfg.OrbisManifestPublicKey, "orbis-manifest-public-key", "", "public key trusted by the PS4 client for its catalog")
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
	scriptsDir := os.Getenv("D1_SCRIPTS_DIR")
	if scriptsDir == "" {
		scriptsDir = cfg.ScriptsDir
	}
	fs.StringVar(&cfg.ScriptsDir, "scripts-dir", scriptsDir, "optional directory of on-disk mission JS script overrides loaded at startup; empty uses embedded scripts")
	fs.BoolVar(&cfg.AllowHotReload, "allow-hot-reload", cfg.AllowHotReload, "development only: reload live mission scripts in every active instance on -scripts-dir changes, SIGHUP, or /Sandbox/reload_scripts from any sandbox account")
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
	fs.BoolVar(&cfg.SharedTower, "shared-tower", cfg.SharedTower, "enable shared Tower peer admission (isolated client network addresses required)")
	fs.StringVar(&cfg.LocalAccountBindingsFile, "local-account-bindings", cfg.LocalAccountBindingsFile, "local harness JSON map of client IPs to existing DB accounts; not authentication")
	fs.IntVar(&cfg.WorldPopulationBudget, "world-population-budget", cfg.WorldPopulationBudget, "maximum ambient actors per authored public scene; 0 uses 16 (local scheduling policy)")
	logLevel := slog.LevelInfo
	fs.TextVar(&logLevel, "log-level", logLevel, "minimum log level: debug, info, warn or error; debug adds per-frame and unsigned-login request detail")
	if err := fs.Parse(os.Args[2:]); err != nil {
		os.Exit(2)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel}))
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := app.Run(ctx, cfg); err != nil {
		logger.Error("v2 server failed", "err", err)
		os.Exit(1)
	}
}
