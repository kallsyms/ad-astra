package app

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/changelog"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/destinyapi"
	d1http "github.com/kallsyms/ad-astra/v2/internal/http"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/manifest"
	"github.com/kallsyms/ad-astra/v2/internal/observability"
	"github.com/kallsyms/ad-astra/v2/internal/rpcnauth"
	"github.com/kallsyms/ad-astra/v2/internal/signon"
	"github.com/kallsyms/ad-astra/v2/internal/stun"
)

type Config struct {
	ChangelogGitDir                   string
	MetricsAddr                       string
	metrics                           *observability.Metrics
	APIOrigin                         string
	Sandbox                           bool
	IdentityURL                       string
	IdentityClientID                  string
	IdentityClientSecret              string
	RPCNPublicKeyFile                 string
	RPCNServiceID                     string
	InsecureLocalAuth                 bool
	STUNAlternateIP                   string
	SharedTower                       bool
	ExperimentalStrikePeers           bool
	LocalAccountBindingsFile          string
	DBPath                            string
	HTTPAddr                          string
	HTTPSAddr                         string
	CertFile                          string
	KeyFile                           string
	BAPMainAddr                       string
	BAPActivityAddr                   string
	STUNAddrs                         string
	WorldUDPAddrs                     string
	TraceDir                          string
	Seed                              string
	ServiceLocator                    string
	ContentManifest                   string
	ContentBaseURL                    string
	ContentPath                       string
	PackageDir                        string
	ContentVersion                    string
	HTTPSCleartextOK                  bool
	VenusPeerReservationSequence      bool
	RemoteHostJoinSequence            bool
	ActivityKeyOverride               uint64
	ActivityLaunchOverride            string
	ActivityAuthorityOverride         string
	RosterLevelOverride               uint64
	CharacterInventoryFixtureOverride string
	ActivityPrepDelay                 time.Duration
	ActivityPrepGateFile              string
	PatrolSensorProbeFile             string
	WarmindLocalInitialization        string
	RestorationLocalInitialization    string
	TowerSensorProbeFile              string
	ActivityPrepGateDelay             time.Duration
	ActivityPrepGateRowDelay          time.Duration
	ActivityPostDirectorGateFile      string
}

func Run(ctx context.Context, cfg Config) error {
	if mode := cfg.WarmindLocalInitialization; mode != "" && mode != "constructor" && mode != "triggers" && mode != "bindings" && mode != "members" && mode != "objects" {
		return fmt.Errorf("invalid Warmind local initialization mode %q", mode)
	}
	if mode := cfg.RestorationLocalInitialization; mode != "" && mode != "constructor" && mode != "triggers" && mode != "bindings" && mode != "members" {
		return fmt.Errorf("invalid Restoration local initialization mode %q", mode)
	}

	ctx, cancelRun := context.WithCancel(ctx)
	defer cancelRun()
	if cfg.STUNAlternateIP != "" && net.ParseIP(cfg.STUNAlternateIP).To4() == nil {
		return fmt.Errorf("stun-alternate-ip must be an IPv4 address")
	}
	if !cfg.InsecureLocalAuth && cfg.RPCNPublicKeyFile == "" {
		return fmt.Errorf("RPCN authentication requires -rpcn-public-key (use -insecure-local-auth only for offline research)")
	}
	if cfg.RPCNPublicKeyFile != "" && (cfg.InsecureLocalAuth || cfg.LocalAccountBindingsFile != "" || cfg.HTTPSCleartextOK) {
		return fmt.Errorf("RPCN authentication cannot be combined with insecure login, IP account bindings, or cleartext HTTPS")
	}

	if cfg.DBPath == "" {
		cfg.DBPath = ".d1/v2/server.sqlite"
	}
	if cfg.HTTPAddr == "" {
		cfg.HTTPAddr = "127.0.0.1:8080"
	}
	if cfg.HTTPSAddr == "" {
		cfg.HTTPSAddr = "127.0.0.1:8443"
	}
	if cfg.BAPMainAddr == "" {
		cfg.BAPMainAddr = "127.0.0.1:10000"
	}
	if cfg.BAPActivityAddr == "" {
		cfg.BAPActivityAddr = "127.0.0.1:30001"
	}
	if strings.EqualFold(strings.TrimSpace(cfg.BAPActivityAddr), "external") {
		// Keep the main BAP server's default 30001 handoff while allowing a
		// capture-replay listener to own that endpoint during protocol bring-up.
		cfg.BAPActivityAddr = ""
	}
	if cfg.STUNAddrs == "" {
		cfg.STUNAddrs = "127.0.0.2:3478,127.0.0.2:3074"
	}
	if cfg.Seed == "" {
		cfg.Seed = "none"
	}
	if cfg.ContentVersion == "" {
		cfg.ContentVersion = "d1-v2-local"
	}
	if cfg.PackageDir == "" {
		cfg.PackageDir = defaultPackageDir()
	}
	if cfg.ContentManifest == "" {
		if _, err := os.Stat("captures/ps3/content/cdn-manifest-51273.pb"); err == nil {
			cfg.ContentManifest = "captures/ps3/content/cdn-manifest-51273.pb"
		}
	}
	if cfg.RemoteHostJoinSequence {
		// The remote-host experiment reuses the known Ishtar BAP/reservation
		// sequence, but deliberately leaves transport initiation to the local
		// client. This is the direction captured when the client was assigned to
		// join Pintor032920 rather than host an incoming peer.
		cfg.VenusPeerReservationSequence = true
		slog.Info("v2 enabling client-originated remote-host join sequence")
	}
	if cfg.VenusPeerReservationSequence {
		slog.Info("v2 warming Venus peer-reservation fixtures")
		if err := bap.WarmVenusMissionPeerReservationFixtures(); err != nil {
			return fmt.Errorf("warm Venus peer-reservation fixtures: %w", err)
		}
	}
	if cfg.ActivityKeyOverride > math.MaxUint32 {
		return fmt.Errorf("activity key override 0x%x exceeds 32 bits", cfg.ActivityKeyOverride)
	}
	if err := validateRosterLevelOverride(cfg.RosterLevelOverride); err != nil {
		return err
	}
	var err error
	cfg.CharacterInventoryFixtureOverride, err = bap.NormalizeCharacterInventoryFixtureName(cfg.CharacterInventoryFixtureOverride)
	if err != nil {
		return err
	}
	cfg.ActivityLaunchOverride = strings.ToLower(strings.TrimSpace(cfg.ActivityLaunchOverride))
	if cfg.ActivityLaunchOverride != "" &&
		cfg.ActivityLaunchOverride != bap.ActivityLaunchOverrideMarsExclusion &&
		cfg.ActivityLaunchOverride != bap.ActivityLaunchOverrideCosmodromePatrol &&
		cfg.ActivityLaunchOverride != bap.ActivityLaunchOverrideCosmodromePatrolVenusCarrier {
		return fmt.Errorf("unknown activity launch override %q", cfg.ActivityLaunchOverride)
	}
	cfg.ActivityAuthorityOverride = strings.ToLower(strings.TrimSpace(cfg.ActivityAuthorityOverride))
	if !bap.IsKnownActivityAuthorityOverride(cfg.ActivityAuthorityOverride) {
		return fmt.Errorf("unknown activity authority override %q", cfg.ActivityAuthorityOverride)
	}
	if cfg.ActivityAuthorityOverride == bap.ActivityAuthorityOverridePatrolPlainsOasis ||
		cfg.ActivityAuthorityOverride == bap.ActivityAuthorityOverridePatrolPlainsOasisForced ||
		cfg.ActivityAuthorityOverride == bap.ActivityAuthorityOverridePatrolPlainsOasisCosmoAccess ||
		cfg.ActivityAuthorityOverride == bap.ActivityAuthorityOverridePatrolPlainsOasisSplitIndex {
		slog.Info("v2 warming patrol-plains Oasis activity-authority fixture")
		if err := bap.WarmPatrolPlainsOasisActivityAuthorityFixture(); err != nil {
			return fmt.Errorf("warm patrol-plains Oasis activity-authority fixture: %w", err)
		}
	}

	var history *changelog.History
	if cfg.ChangelogGitDir != "" {
		history, err = changelog.Load(cfg.ChangelogGitDir)
		if err != nil {
			return fmt.Errorf("load changelog Git history: %w", err)
		}
		slog.Info("changelog history loaded", "revision", history.Revision())
	}
	store, err := db.Open(ctx, cfg.DBPath, cfg.Seed)
	if err != nil {
		return err
	}
	defer store.Close()
	metrics := observability.New("d1", store.DB().DB)
	cfg.metrics = metrics
	var accountBindings map[string]string
	if cfg.LocalAccountBindingsFile != "" {
		raw, err := os.ReadFile(cfg.LocalAccountBindingsFile)
		if err != nil {
			return err
		}
		if err := json.Unmarshal(raw, &accountBindings); err != nil {
			return err
		}
		if len(accountBindings) == 0 {
			return fmt.Errorf("empty local account bindings")
		}
		for ip, id := range accountBindings {
			if net.ParseIP(ip) == nil || id == "" {
				return fmt.Errorf("invalid local account binding %q", ip)
			}
			if _, err := store.Account(ctx, id); err != nil {
				return fmt.Errorf("local account %q: %w", id, err)
			}
		}
	}

	tracePath := ""
	if strings.TrimSpace(cfg.TraceDir) != "" {
		if err := os.MkdirAll(cfg.TraceDir, 0o755); err != nil {
			return err
		}
		tracePath = filepath.Join(cfg.TraceDir, "decrypted_bap.jsonl")
	}
	tracer, err := bap.NewFrameTracer(tracePath)
	if err != nil {
		return err
	}
	defer tracer.Close()

	registry := bap.NewRegistry()
	metrics.Registry.MustRegister(bap.NewMetricsCollector(registry))
	gameHandler, err := newGameHTTPHandler(cfg, store)
	if err != nil {
		return err
	}
	identityClient := identity.Client{Metrics: metrics, URL: cfg.IdentityURL, ID: cfg.IdentityClientID, Secret: cfg.IdentityClientSecret}
	var auth destinyapi.Authenticator
	if cfg.IdentityURL != "" {
		if err := identityClient.Validate(); err != nil {
			return err
		}
		auth = identityClient
	}
	if cfg.Sandbox && auth == nil {
		return fmt.Errorf("-sandbox requires Ad Astra identity configuration")
	}
	if cfg.APIOrigin != "" {
		if err := (identity.Client{URL: cfg.APIOrigin, ID: cfg.IdentityClientID, Secret: cfg.IdentityClientSecret}).Validate(); err != nil {
			return fmt.Errorf("API origin: %w", err)
		}
	}
	api := &destinyapi.Server{Metrics: metrics, APIOrigin: cfg.APIOrigin, Store: store, Registry: registry, Auth: auth, Identity: identityClient, Sandbox: cfg.Sandbox}
	mux := http.NewServeMux()
	for _, prefix := range []string{"/D1/Platform/Destiny/", "/Platform/Destiny/", "/D1/Platform/User/", "/Platform/User/", "/Sandbox/", "/AdAstra/"} {
		mux.Handle(prefix, api)
	}
	mux.HandleFunc("/debug/", func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) })
	mux.Handle("/", gameHandler)
	handler := metrics.HTTP(mux, observability.GameRoute)
	metricsFailed, stopMetrics, err := metrics.Listen(cfg.MetricsAddr)
	if err != nil {
		return fmt.Errorf("metrics listener: %w", err)
	}
	defer stopMetrics()

	var wg sync.WaitGroup
	errs := make(chan error, 16)
	var httpServers []*http.Server

	worldEndpoints := splitCSV(cfg.WorldUDPAddrs)
	worldEndpoint := ""
	if len(worldEndpoints) > 0 {
		worldEndpoint = worldEndpoints[0]
	}
	var venusPeerSetups chan stun.VenusPeerSetup
	var venusPeerDial func([]byte, string)
	if cfg.VenusPeerReservationSequence && worldEndpoint != "" {
		venusPeerSetups = make(chan stun.VenusPeerSetup, 4)
		venusPeerDial = func(record []byte, peerName string) {
			setup := stun.VenusPeerSetup{
				PeerRecord: append([]byte(nil), record...),
				PeerName:   peerName,
			}
			select {
			case venusPeerSetups <- setup:
			default:
				slog.Warn("v2 Venus inbound peer setup queue is full",
					"security_id", fmt.Sprintf("%x", record[:min(len(record), 8)]),
					"peer_name", peerName,
				)
			}
		}
	}

	if cfg.HTTPAddr != "" {
		srv := &http.Server{Addr: cfg.HTTPAddr, Handler: handler, ConnState: metrics.HTTPConnState("http"), ReadHeaderTimeout: 10 * time.Second}
		httpServers = append(httpServers, srv)
		wg.Add(1)
		go func() {
			defer wg.Done()
			slog.Info("v2 listening", "scheme", "http", "addr", cfg.HTTPAddr)
			if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				errs <- fmt.Errorf("http listener: %w", err)
			}
		}()
	}

	if cfg.HTTPSAddr != "" {
		cert, err := loadOrGenerateCertificate(cfg.CertFile, cfg.KeyFile)
		if err != nil {
			return err
		}
		tlsConfig := legacyTLSConfig(cert)
		srv := &http.Server{Addr: cfg.HTTPSAddr, Handler: handler, ConnState: metrics.HTTPConnState("https"), ReadHeaderTimeout: 10 * time.Second, TLSConfig: tlsConfig}
		httpServers = append(httpServers, srv)
		wg.Add(1)
		go func() {
			defer wg.Done()
			ln, err := listenHTTPWithOptionalCleartext(cfg.HTTPSAddr, tlsConfig, cfg.HTTPSCleartextOK)
			if err != nil {
				errs <- fmt.Errorf("https listener: %w", err)
				return
			}
			scheme := "https"
			if cfg.HTTPSCleartextOK {
				scheme = "https+http"
			}
			slog.Info("v2 listening", "scheme", scheme, "addr", cfg.HTTPSAddr)
			if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
				errs <- fmt.Errorf("%s listener: %w", scheme, err)
			}
		}()
	}

	for _, addr := range splitCSV(cfg.STUNAddrs) {
		addr := addr
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := (&stun.Server{Metrics: metrics,
				Addr: addr, SignonAlternateIP: net.ParseIP(cfg.STUNAlternateIP)}).ListenAndServe(ctx); err != nil {
				errs <- fmt.Errorf("stun listener %s: %w", addr, err)
			}
		}()
	}

	for i, addr := range splitCSV(cfg.WorldUDPAddrs) {
		addr := addr
		var peerSetups <-chan stun.VenusPeerSetup
		if i == 0 {
			peerSetups = venusPeerSetups
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := (&stun.Server{
				Metrics:               metrics,
				Addr:                  addr,
				Role:                  "world",
				VenusPeerProbeProfile: cfg.VenusPeerReservationSequence,
				RemoteHostJoinProfile: cfg.RemoteHostJoinSequence,
				VenusPeerSetups:       peerSetups,
			}).ListenAndServe(ctx); err != nil {
				errs <- fmt.Errorf("world udp listener %s: %w", addr, err)
			}
		}()
	}

	if cfg.BAPMainAddr != "" {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := (&bap.Server{
				Changelog:                         history,
				Sandbox:                           cfg.Sandbox,
				Metrics:                           metrics,
				RequireAuthentication:             !cfg.InsecureLocalAuth,
				Addr:                              cfg.BAPMainAddr,
				Role:                              "main",
				ActivityEndpoint:                  cfg.BAPActivityAddr,
				WorldEndpoint:                     worldEndpoint,
				ServiceLocator:                    cfg.ServiceLocator,
				VenusActivityPrepResourcesReady:   cfg.VenusPeerReservationSequence,
				VenusPeerReservationSequenceReady: cfg.VenusPeerReservationSequence,
				RemoteHostJoinSequenceReady:       cfg.RemoteHostJoinSequence,
				ActivityKeyOverride:               uint32(cfg.ActivityKeyOverride),
				ActivityLaunchOverride:            cfg.ActivityLaunchOverride,
				ActivityAuthorityOverride:         cfg.ActivityAuthorityOverride,
				RosterLevelOverride:               uint32(cfg.RosterLevelOverride),
				CharacterInventoryFixtureOverride: cfg.CharacterInventoryFixtureOverride,
				ActivityPrepDelay:                 cfg.ActivityPrepDelay,
				ActivityPrepGateFile:              cfg.ActivityPrepGateFile,
				PatrolSensorProbeFile:             cfg.PatrolSensorProbeFile,
				TowerSensorProbeFile:              cfg.TowerSensorProbeFile,
				WarmindLocalInitialization:        cfg.WarmindLocalInitialization,
				RestorationLocalInitialization:    cfg.RestorationLocalInitialization,
				ActivityPrepGateDelay:             cfg.ActivityPrepGateDelay,
				ActivityPrepGateRowDelay:          cfg.ActivityPrepGateRowDelay,
				ActivityPostDirectorGateFile:      cfg.ActivityPostDirectorGateFile,
				VenusPeerDial:                     venusPeerDial,
				Store:                             store,
				LocalAccountBindings:              accountBindings,
				Registry:                          registry,
				SharedTower:                       cfg.SharedTower,
				ExperimentalStrikePeers:           cfg.ExperimentalStrikePeers,
				Tracer:                            tracer,
			}).ListenAndServe(ctx); err != nil {
				errs <- fmt.Errorf("bap main listener %s: %w", cfg.BAPMainAddr, err)
			}
		}()
	}
	if cfg.BAPActivityAddr != "" {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := (&bap.Server{
				Changelog:                         history,
				Sandbox:                           cfg.Sandbox,
				Metrics:                           metrics,
				RequireAuthentication:             !cfg.InsecureLocalAuth,
				Addr:                              cfg.BAPActivityAddr,
				Role:                              "activity",
				ActivityEndpoint:                  cfg.BAPActivityAddr,
				WorldEndpoint:                     worldEndpoint,
				ServiceLocator:                    cfg.ServiceLocator,
				VenusActivityPrepResourcesReady:   cfg.VenusPeerReservationSequence,
				VenusPeerReservationSequenceReady: cfg.VenusPeerReservationSequence,
				RemoteHostJoinSequenceReady:       cfg.RemoteHostJoinSequence,
				ActivityKeyOverride:               uint32(cfg.ActivityKeyOverride),
				ActivityLaunchOverride:            cfg.ActivityLaunchOverride,
				ActivityAuthorityOverride:         cfg.ActivityAuthorityOverride,
				RosterLevelOverride:               uint32(cfg.RosterLevelOverride),
				CharacterInventoryFixtureOverride: cfg.CharacterInventoryFixtureOverride,
				ActivityPrepDelay:                 cfg.ActivityPrepDelay,
				ActivityPrepGateFile:              cfg.ActivityPrepGateFile,
				PatrolSensorProbeFile:             cfg.PatrolSensorProbeFile,
				TowerSensorProbeFile:              cfg.TowerSensorProbeFile,
				WarmindLocalInitialization:        cfg.WarmindLocalInitialization,
				RestorationLocalInitialization:    cfg.RestorationLocalInitialization,
				ActivityPrepGateDelay:             cfg.ActivityPrepGateDelay,
				ActivityPrepGateRowDelay:          cfg.ActivityPrepGateRowDelay,
				ActivityPostDirectorGateFile:      cfg.ActivityPostDirectorGateFile,
				VenusPeerDial:                     venusPeerDial,
				Store:                             store,
				LocalAccountBindings:              accountBindings,
				Registry:                          registry,
				SharedTower:                       cfg.SharedTower,
				ExperimentalStrikePeers:           cfg.ExperimentalStrikePeers,
				Tracer:                            tracer,
			}).ListenAndServe(ctx); err != nil {
				errs <- fmt.Errorf("bap activity listener %s: %w", cfg.BAPActivityAddr, err)
			}
		}()
	}

	var runErr error
	select {
	case <-ctx.Done():
	case runErr = <-errs:
	case runErr = <-metricsFailed:
	}

	cancelRun()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, srv := range httpServers {
		_ = srv.Shutdown(shutdownCtx)
	}
	wg.Wait()
	return runErr
}

func shouldInitiateVenusInboundPeer(cfg Config) bool {
	return cfg.VenusPeerReservationSequence && !cfg.RemoteHostJoinSequence
}

func validateRosterLevelOverride(level uint64) error {
	if level > 40 {
		return fmt.Errorf("roster level override %d exceeds the client level cap 40", level)
	}
	return nil
}

func newGameHTTPHandler(cfg Config, stores ...*db.Store) (*d1http.Server, error) {
	sessionBlob, err := signon.SessionBlobFromHexOrDefault("")
	if err != nil {
		return nil, err
	}
	bapIP, bapPort, err := advertisedBAPEndpoint(cfg.BAPMainAddr)
	if err != nil {
		return nil, err
	}
	contentBaseURL := retailContentBaseURL(cfg)
	var verifier *rpcnauth.Verifier
	var issue func(context.Context, string, string, string, time.Time) ([]byte, error)
	if cfg.RPCNPublicKeyFile != "" {
		key, err := os.ReadFile(cfg.RPCNPublicKeyFile)
		if err != nil {
			return nil, err
		}
		verifier, err = rpcnauth.New(key, cfg.RPCNServiceID)
		if err != nil {
			return nil, err
		}
		if len(stores) == 0 {
			return nil, fmt.Errorf("RPCN authentication requires database")
		}
		issue = stores[0].IssueLogin
	}
	return d1http.New(d1http.Config{Metrics: cfg.metrics,
		RPCN: verifier, IssueLogin: issue,
		LogBodies: true,
		SignOn: signon.Options{
			SiloID:               1,
			ContentVersion:       cfg.ContentVersion,
			SessionBlob:          sessionBlob,
			RefreshSeconds:       uint64((4 * time.Hour).Seconds()),
			FeatureFlags:         0x10,
			FeatureFlagsSet:      true,
			Mode:                 signon.ModeSuccess,
			BAPIP:                bapIP,
			BAPPort:              bapPort,
			RetailContent:        true,
			RetailKeys:           true,
			RetailRoot:           true,
			RetailContentBaseURL: contentBaseURL,
			RetailContentPath:    strings.TrimSpace(cfg.ContentPath),
		},
		ContentManifest: manifest.Options{
			PackageDir: cfg.PackageDir,
			File:       cfg.ContentManifest,
		},
	}), nil
}

func advertisedBAPEndpoint(endpoint string) (net.IP, uint16, error) {
	host, portText, err := net.SplitHostPort(strings.TrimSpace(endpoint))
	if err != nil {
		return nil, 0, err
	}
	if host == "" || host == "0.0.0.0" || host == "::" || host == "[::]" || strings.EqualFold(host, "localhost") {
		host = "127.0.0.1"
	}
	ip := net.ParseIP(host).To4()
	if ip == nil {
		return nil, 0, fmt.Errorf("BAP advertised host %q is not IPv4", host)
	}
	port, err := strconv.ParseUint(portText, 10, 16)
	if err != nil {
		return nil, 0, err
	}
	return ip, uint16(port), nil
}

func retailContentBaseURL(cfg Config) string {
	if baseURL := strings.TrimSpace(cfg.ContentBaseURL); baseURL != "" {
		return baseURL
	}
	if strings.TrimSpace(cfg.HTTPAddr) != "" {
		return "http://127.0.0.1:" + endpointPortOrDefault(cfg.HTTPAddr, "8080") + "/retail/v1"
	}
	if strings.TrimSpace(cfg.HTTPSAddr) != "" {
		return "https://127.0.0.1:" + endpointPortOrDefault(cfg.HTTPSAddr, "8443") + "/retail/v1"
	}
	return ""
}

func endpointPortOrDefault(endpoint, fallback string) string {
	_, port, err := net.SplitHostPort(endpoint)
	if err != nil || port == "" {
		return fallback
	}
	return port
}

func splitCSV(text string) []string {
	var out []string
	for _, part := range strings.Split(text, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func defaultPackageDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/packages")
}

func legacyTLSConfig(cert tls.Certificate) *tls.Config {
	return &tls.Config{
		MinVersion: tls.VersionTLS10,
		CipherSuites: []uint16{
			tls.TLS_RSA_WITH_AES_128_CBC_SHA256,
			tls.TLS_RSA_WITH_AES_256_CBC_SHA,
			tls.TLS_RSA_WITH_AES_128_CBC_SHA,
			tls.TLS_RSA_WITH_3DES_EDE_CBC_SHA,
		},
		Certificates: []tls.Certificate{cert},
	}
}

func loadOrGenerateCertificate(certFile, keyFile string) (tls.Certificate, error) {
	if certFile != "" || keyFile != "" {
		if certFile == "" || keyFile == "" {
			return tls.Certificate{}, fmt.Errorf("-cert and -key must be provided together")
		}
		return tls.LoadX509KeyPair(certFile, keyFile)
	}

	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return tls.Certificate{}, err
	}
	serialLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serial, err := rand.Int(rand.Reader, serialLimit)
	if err != nil {
		return tls.Certificate{}, err
	}
	tmpl := x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			CommonName: "d1-v2-local-private-server",
		},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		DNSNames: []string{
			"localhost",
			"*.deadorbit.net",
			"*.signon.deadorbit.net",
			"*.demonware.net",
			"*.bungie.net",
			"*.gravityshavings.net",
			"*.signon.gravityshavings.net",
		},
		IPAddresses: []net.IP{net.ParseIP("127.0.0.1")},
	}
	der, err := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &priv.PublicKey, priv)
	if err != nil {
		return tls.Certificate{}, err
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(priv)})
	cert, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return tls.Certificate{}, err
	}
	cert.Leaf, _ = x509.ParseCertificate(der)
	return cert, nil
}

func listenHTTPWithOptionalCleartext(addr string, tlsConfig *tls.Config, allowCleartext bool) (net.Listener, error) {
	if !allowCleartext {
		return tls.Listen("tcp", addr, tlsConfig)
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, err
	}
	return &mixedHTTPListener{Listener: ln, tlsConfig: tlsConfig}, nil
}

type mixedHTTPListener struct {
	net.Listener
	tlsConfig *tls.Config
}

func (l *mixedHTTPListener) Accept() (net.Conn, error) {
	for {
		conn, err := l.Listener.Accept()
		if err != nil {
			return nil, err
		}
		reader := bufio.NewReader(conn)
		first, err := reader.Peek(1)
		if err != nil {
			_ = conn.Close()
			continue
		}
		buffered := &bufferedConn{Conn: conn, reader: reader}
		if first[0] == 0x16 {
			return tls.Server(buffered, l.tlsConfig), nil
		}
		slog.Warn("accepted cleartext HTTP on HTTPS listener", "remote", conn.RemoteAddr().String())
		return buffered, nil
	}
}

type bufferedConn struct {
	net.Conn
	reader *bufio.Reader
}

func (c *bufferedConn) Read(p []byte) (int, error) {
	return c.reader.Read(p)
}
