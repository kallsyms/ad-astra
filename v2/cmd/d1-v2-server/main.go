package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/kallsyms/d1-server/v2/internal/app"
)

func main() {
	if len(os.Args) < 2 || os.Args[1] != "serve" {
		_, _ = fmt.Fprintf(os.Stderr, "usage: %s serve [flags]\n", os.Args[0])
		os.Exit(2)
	}

	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	cfg := app.Config{}
	fs.StringVar(&cfg.DBPath, "db", ".d1/v2/server.sqlite", "SQLite database path")
	fs.StringVar(&cfg.HTTPAddr, "http", "127.0.0.1:8080", "HTTP listen address")
	fs.StringVar(&cfg.HTTPSAddr, "https", "127.0.0.1:8443", "HTTPS listen address")
	fs.StringVar(&cfg.CertFile, "cert", "", "TLS certificate file")
	fs.StringVar(&cfg.KeyFile, "key", "", "TLS private key file")
	fs.StringVar(&cfg.BAPMainAddr, "bap-main", "127.0.0.1:10000", "main BAP TCP listen address")
	fs.StringVar(&cfg.BAPActivityAddr, "bap-activity", "127.0.0.1:30001", "activity BAP TCP listen address; use external to advertise the default endpoint without binding it")
	fs.StringVar(&cfg.STUNAddrs, "stun", "127.0.0.1:3478,127.0.0.1:3074", "comma-separated STUN UDP listen addresses")
	fs.StringVar(&cfg.WorldUDPAddrs, "world-udp", "", "comma-separated world/activity UDP listen addresses")
	fs.StringVar(&cfg.TraceDir, "trace-dir", ".d1/v2/traces", "directory for v2 BAP JSONL traces")
	fs.StringVar(&cfg.Seed, "seed", "tower-solo-gold", "initial DB seed name: tower-solo-gold, d1-showcase, or none")
	fs.StringVar(&cfg.ServiceLocator, "service-locator", "", "override BAP service-select locator")
	fs.StringVar(&cfg.ContentManifest, "content-manifest-file", "", "raw content manifest file to serve")
	fs.StringVar(&cfg.ContentBaseURL, "content-base-url", "", "override retail content base URL advertised by SignOn")
	fs.StringVar(&cfg.ContentPath, "content-path", "", "override retail content manifest path advertised by SignOn")
	fs.StringVar(&cfg.PackageDir, "package-dir", "", "Destiny package directory for manifest synthesis")
	fs.BoolVar(&cfg.HTTPSCleartextOK, "https-accept-cleartext", false, "diagnostic: accept cleartext HTTP on HTTPS listener")
	fs.BoolVar(&cfg.VenusPeerReservationSequence, "venus-peer-reservation-sequence", false, "experimental: enable the reconstructed Venus peer-reservation sequence")
	fs.Uint64Var(&cfg.ActivityKeyOverride, "activity-key", 0, "experimental: replace the Ishtar selected-account activity key with this 32-bit value")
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
