// ad-astra-auth owns identity and OAuth; it does not open a game database.
package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/accountservice"
	"github.com/kallsyms/ad-astra/v2/internal/observability"
	"github.com/kallsyms/ad-astra/v2/internal/rpcnauth"
)

func main() {
	if e := run(); e != nil {
		log.Fatal(e)
	}
}
func run() error {
	metricsAddr := flag.String("metrics", "127.0.0.1:9092", "Prometheus operator listen address; empty disables")
	addr := flag.String("listen", "127.0.0.1:8090", "HTTP listen address (deploy behind HTTPS proxy)")
	origin := flag.String("origin", "https://ad-astra.ghost.enterprises", "public HTTPS origin")
	dbpath := flag.String("db", os.Getenv("AD_ASTRA_DATABASE_URL"), "SQLite path or PostgreSQL URL; defaults to AD_ASTRA_DATABASE_URL")
	consumers := flag.String("consumers", "", "private JSON file containing registered environment consumers")
	keyfile := flag.String("rpcn-public-key", "", "trusted RPCN ticket-signing public key PEM")
	service := flag.String("rpcn-service-id", "UP0002-BLUS31181_00", "expected RPCN ticket service")
	bungieID := flag.String("bungie-client-id", "54896", "public Bungie OAuth client ID")
	proxies := flag.String("trusted-proxies", "", "comma-separated proxy CIDRs permitted to set X-Real-IP")
	flag.Parse()
	var trusted []netip.Prefix
	if *proxies != "" {
		for _, v := range strings.Split(*proxies, ",") {
			p, e := netip.ParsePrefix(strings.TrimSpace(v))
			if e != nil {
				return e
			}
			trusted = append(trusted, p)
		}
	}
	key, e := base64.StdEncoding.DecodeString(os.Getenv("AD_ASTRA_ENCRYPTION_KEY"))
	if e != nil || len(key) != 32 {
		return fmt.Errorf("AD_ASTRA_ENCRYPTION_KEY must be base64 of 32 random bytes")
	}
	if *dbpath == "" {
		return fmt.Errorf("-db or AD_ASTRA_DATABASE_URL is required")
	}
	raw, e := os.ReadFile(*consumers)
	if e != nil {
		return e
	}
	var clients []accountservice.Consumer
	if e = json.Unmarshal(raw, &clients); e != nil {
		return e
	}
	var verifier *rpcnauth.Verifier
	if *keyfile != "" {
		pem, e := os.ReadFile(*keyfile)
		if e != nil {
			return e
		}
		verifier, e = rpcnauth.New(pem, *service)
		if e != nil {
			return e
		}
	}
	store, e := accountservice.Open(*dbpath, key)
	if e != nil {
		return e
	}
	defer store.SQL.Close()
	metrics := observability.New("auth", store.SQL.DB)
	handler, e := accountservice.New(store, accountservice.Config{Metrics: metrics, TrustedProxies: trusted, Origin: *origin, BungieClientID: *bungieID, BungieAPIKey: os.Getenv("BUNGIE_API_KEY"), Consumers: clients, RPCN: verifier})
	if e != nil {
		return e
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	metricsFailed, stopMetrics, e := metrics.Listen(*metricsAddr)
	if e != nil {
		return fmt.Errorf("metrics listener: %w", e)
	}
	defer stopMetrics()
	srv := &http.Server{Addr: *addr, ConnState: metrics.HTTPConnState("auth_http"), Handler: metrics.HTTP(handler, observability.AuthRoute), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 120 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		ticker := time.NewTicker(10 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if e := store.Cleanup(ctx); e != nil {
					log.Printf("account cleanup failed: %v", e)
				}
			}
		}
	}()
	metricsErr := make(chan error, 1)
	go func() {
		select {
		case err := <-metricsFailed:
			log.Printf("metrics listener failed: %v", err)
			metricsErr <- err
			cancel()
		case <-ctx.Done():
		}
	}()
	log.Printf("Ad Astra accounts listening on %s; Bungie callback %s/oauth/bungie/callback", *addr, *origin)
	err := serveHTTP(ctx, srv, srv.ListenAndServe, 10*time.Second)
	select {
	case mErr := <-metricsErr:
		return errors.Join(err, fmt.Errorf("metrics listener: %w", mErr))
	default:
		return err
	}
}

// Keep ownership of shared state until serving and the request drain finish.
func serveHTTP(ctx context.Context, srv *http.Server, serve func() error, grace time.Duration) error {
	served := make(chan error, 1)
	go func() { served <- serve() }()
	select {
	case err := <-served:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), grace)
	defer cancel()
	err := srv.Shutdown(shutdown)
	if err != nil {
		err = errors.Join(err, srv.Close())
	}
	serveErr := <-served
	if errors.Is(serveErr, http.ErrServerClosed) {
		serveErr = nil
	}
	return errors.Join(err, serveErr)
}
