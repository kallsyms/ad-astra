package app

import (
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
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/internal/manifest"
	"github.com/kallsyms/ad-astra/internal/signon"
	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/changelog"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/destinyapi"
	"github.com/kallsyms/ad-astra/v2/internal/game"
	d1http "github.com/kallsyms/ad-astra/v2/internal/http"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/observability"
	"github.com/kallsyms/ad-astra/v2/internal/rpcnauth"
	"github.com/kallsyms/ad-astra/v2/internal/shadnet"
	"github.com/kallsyms/ad-astra/v2/internal/stun"
	"github.com/kallsyms/ad-astra/v2/internal/worldhost"
)

type Config struct {
	LabAuthoredTravelSocket  string
	WorldPopulationBudget    int
	ChangelogGitDir          string
	MetricsAddr              string
	metrics                  *observability.Metrics
	APIOrigin                string
	Sandbox                  bool
	IdentityURL              string
	IdentityClientID         string
	IdentityClientSecret     string
	RPCNPublicKeyFile        string
	ShadNetWebAPI            string
	OrbisManifest            string
	OrbisManifestPublicKey   string
	RPCNServiceID            string
	InsecureLocalAuth        bool
	STUNAlternateIP          string
	SharedTower              bool
	LocalAccountBindingsFile string
	DBPath                   string
	HTTPAddr                 string
	HTTPSAddr                string
	CertFile                 string
	KeyFile                  string
	BAPMainAddr              string
	BAPActivityAddr          string
	STUNAddrs                string
	WorldUDPAddrs            string
	TraceDir                 string
	ScriptsDir               string
	AllowHotReload           bool
	Seed                     string
	ServiceLocator           string
	ContentManifest          string
	ContentBaseURL           string
	ContentPath              string
	PackageDir               string
	PackageNamespace         uint32
	ContentVersion           string
}

func Run(ctx context.Context, cfg Config) error {
	ctx, cancelRun := context.WithCancel(ctx)
	defer cancelRun()
	if cfg.STUNAlternateIP != "" && net.ParseIP(cfg.STUNAlternateIP).To4() == nil {
		return fmt.Errorf("stun-alternate-ip must be an IPv4 address")
	}
	if !cfg.InsecureLocalAuth && cfg.RPCNPublicKeyFile == "" && cfg.ShadNetWebAPI == "" {
		return fmt.Errorf("configure a platform verifier (-rpcn-public-key or -shadnet-webapi) or explicitly enable offline research with -insecure-local-auth")
	}
	if (cfg.RPCNPublicKeyFile != "" || cfg.ShadNetWebAPI != "") && (cfg.InsecureLocalAuth || cfg.LocalAccountBindingsFile != "") {
		return fmt.Errorf("verified authentication cannot be combined with insecure login or IP account bindings")
	}

	cfg = cfg.withDefaults()
	var err error

	if cfg.WorldPopulationBudget < 0 || cfg.WorldPopulationBudget > 256 {
		return fmt.Errorf("world population budget must be between 0 and 256")
	}

	if err := game.SetScriptsDir(cfg.ScriptsDir); err != nil {
		return fmt.Errorf("scripts dir: %w", err)
	}
	if cfg.ScriptsDir != "" {
		defer func() {
			_ = game.SetScriptsDir("")
		}()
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
	var offersAuthority bap.PurchasedOffersAuthority
	if cfg.ShadNetWebAPI != "" {
		client, err := shadnet.New(cfg.ShadNetWebAPI)
		if err != nil {
			return err
		}
		offersAuthority = &shadnetPurchasedOffersAuthority{client: client, store: store}
	}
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
		accountBindings, err = normalizeLocalAccountBindings(accountBindings)
		if err != nil {
			return err
		}
		for _, id := range accountBindings {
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
	closeAuthoredTravel, err := startAuthoredTravel(cfg.LabAuthoredTravelSocket, registry)
	if err != nil {
		return err
	}
	defer closeAuthoredTravel()
	metrics.Registry.MustRegister(bap.NewMetricsCollector(registry))
	gameHandler, err := newGameHTTPHandler(cfg, accountBindings, store)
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
		if err := identity.ValidateServiceURL(cfg.APIOrigin); err != nil {
			return fmt.Errorf("API origin: %w", err)
		}
		if err := identity.ValidateClientCredentials(cfg.IdentityClientID, cfg.IdentityClientSecret); err != nil {
			return fmt.Errorf("API origin: %w", err)
		}
	}
	api := &destinyapi.Server{Metrics: metrics, APIOrigin: cfg.APIOrigin, Store: store, Registry: registry, Auth: auth, Identity: identityClient, Sandbox: cfg.Sandbox, AllowScriptReload: cfg.AllowHotReload}
	handler, legacyHTTPSHandler := newHTTPHandlers(metrics, api, gameHandler)
	metricsFailed, stopMetrics, err := metrics.Listen(cfg.MetricsAddr)
	if err != nil {
		return fmt.Errorf("metrics listener: %w", err)
	}
	defer stopMetrics()

	var wg sync.WaitGroup
	errs := make(chan error, 16)
	var httpServers []*http.Server

	if cfg.AllowHotReload {
		startScriptHotReload(ctx, &wg, cfg.ScriptsDir, registry)
	}

	worldEndpoints := splitCSV(cfg.WorldUDPAddrs)
	worldEndpoint := ""
	if len(worldEndpoints) > 0 {
		worldEndpoint = worldEndpoints[0]
	}
	var localWorldHost *worldhost.Identity
	var worldHosts *worldhost.Directory
	if worldEndpoint != "" {
		endpoint, err := bap.SockAddrForEndpoint(worldEndpoint)
		if err != nil {
			return fmt.Errorf("world host endpoint: %w", err)
		}
		worldHosts = worldhost.NewDirectory(endpoint)
		localWorldHost, err = worldhost.NewIdentity(endpoint)
		if err != nil {
			return err
		}
	}

	if cfg.HTTPAddr != "" {
		srv := &http.Server{Addr: cfg.HTTPAddr, Handler: handler, ConnState: metrics.HTTPConnState("http"), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 90 * time.Second}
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
		srv := &http.Server{Addr: cfg.HTTPSAddr, Handler: legacyHTTPSHandler, ConnState: metrics.HTTPConnState("https"), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 90 * time.Second, TLSConfig: tlsConfig}
		httpServers = append(httpServers, srv)
		wg.Add(1)
		go func() {
			defer wg.Done()
			ln, err := tls.Listen("tcp", cfg.HTTPSAddr, tlsConfig)
			if err != nil {
				errs <- fmt.Errorf("https listener: %w", err)
				return
			}
			scheme := "https"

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

	for _, addr := range splitCSV(cfg.WorldUDPAddrs) {
		addr := addr

		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := (&stun.Server{
				Metrics:    metrics,
				Addr:       addr,
				Role:       "world",
				WorldHost:  localWorldHost,
				WorldHosts: worldHosts,
			}).ListenAndServe(ctx); err != nil {
				errs <- fmt.Errorf("world udp listener %s: %w", addr, err)
			}
		}()
	}

	for _, listener := range []struct{ role, addr string }{
		{"main", cfg.BAPMainAddr},
		{"activity", cfg.BAPActivityAddr},
	} {
		if listener.addr == "" {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := (&bap.Server{
				Changelog:                history,
				Sandbox:                  cfg.Sandbox,
				Metrics:                  metrics,
				RequireAuthentication:    !cfg.InsecureLocalAuth,
				PurchasedOffersAuthority: offersAuthority,
				Addr:                     listener.addr,
				Role:                     listener.role,
				ActivityEndpoint:         cfg.BAPActivityAddr,
				WorldEndpoint:            worldEndpoint,
				WorldHost:                localWorldHost,
				WorldHosts:               worldHosts,
				ServiceLocator:           cfg.ServiceLocator,
				WorldPopulationBudget:    cfg.WorldPopulationBudget,
				Store:                    store,
				LocalAccountBindings:     accountBindings,
				Registry:                 registry,
				SharedTower:              cfg.SharedTower,
				Tracer:                   tracer,
			}).ListenAndServe(ctx); err != nil {
				errs <- fmt.Errorf("bap %s listener %s: %w", listener.role, listener.addr, err)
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
		if err := srv.Shutdown(shutdownCtx); err != nil {
			_ = srv.Close()
		}
	}
	wg.Wait()
	return runErr
}

// newHTTPHandlers separates the full loopback HTTP mux (modern Destiny API,
// OAuth/Bearer, Sandbox, AdAstra, and game routes) from the legacy PS3 TLS
// 1.0/3DES listener mux, which serves only game endpoints and /debug/ 404.
func newHTTPHandlers(metrics *observability.Metrics, api, gameHandler http.Handler) (httpHandler, legacyHTTPSHandler http.Handler) {
	mux := http.NewServeMux()
	for _, prefix := range []string{"/D1/Platform/Destiny/", "/Platform/Destiny/", "/D1/Platform/User/", "/Platform/User/", "/Sandbox/", "/AdAstra/"} {
		mux.Handle(prefix, api)
	}
	mux.HandleFunc("/debug/", func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) })
	mux.Handle("/", gameHandler)

	gameMux := http.NewServeMux()
	gameMux.HandleFunc("/debug/", func(w http.ResponseWriter, r *http.Request) { http.NotFound(w, r) })
	gameMux.Handle("/", gameHandler)

	return metrics.HTTP(mux, observability.GameRoute), metrics.HTTP(gameMux, observability.GameRoute)
}

// Normalize once before the same binding map is supplied to HTTP and BAP.
func normalizeLocalAccountBindings(bindings map[string]string) (map[string]string, error) {
	if bindings == nil {
		return nil, nil
	}
	normalized := make(map[string]string, len(bindings))
	for address, account := range bindings {
		ip := net.ParseIP(address)
		if ip == nil || account == "" {
			return nil, fmt.Errorf("invalid local account binding %q", address)
		}
		canonical := ip.String()
		if previous, ok := normalized[canonical]; ok && previous != account {
			return nil, fmt.Errorf("conflicting local account bindings for %q", canonical)
		}
		normalized[canonical] = account
	}
	return normalized, nil
}

func newGameHTTPHandler(cfg Config, accountBindings map[string]string, stores ...*db.Store) (*d1http.Server, error) {
	bapIP, bapPort, err := advertisedBAPEndpoint(cfg.BAPMainAddr)
	if err != nil {
		return nil, err
	}
	contentBaseURL := retailContentBaseURL(cfg)
	var verifier *rpcnauth.Verifier
	var issue func(context.Context, string, string, string, time.Time, bapwire.ClientBuild) ([]byte, error)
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
		issue = stores[0].IssuePlatformLogin
	}
	var issueLocal func(context.Context, net.IP, time.Time) ([]byte, error)
	if cfg.InsecureLocalAuth && len(stores) > 0 {
		issueLocal = func(ctx context.Context, peer net.IP, expires time.Time) ([]byte, error) {
			if accountBindings == nil {
				return stores[0].IssueLocalLogin(ctx, expires)
			}
			accountID, ok := accountBindings[peer.String()]
			if !ok {
				return nil, fmt.Errorf("local SignOn peer has no account binding")
			}
			view, err := stores[0].WithAccount(ctx, accountID)
			if err != nil {
				return nil, err
			}
			return view.IssueLocalLogin(ctx, expires)
		}
	}
	httpConfig := d1http.Config{Metrics: cfg.metrics,
		RPCN: verifier, IssueLogin: issue, IssueLocalLogin: issueLocal,
		SignOn: signon.Options{
			SiloID:               1,
			ContentVersion:       cfg.ContentVersion,
			RefreshSeconds:       uint64((4 * time.Hour).Seconds()),
			FeatureFlags:         0x10,
			FeatureFlagsSet:      true,
			BAPIP:                bapIP,
			BAPPort:              bapPort,
			RetailContent:        true,
			RetailRoot:           true,
			RetailContentBaseURL: contentBaseURL,
			RetailContentPath:    strings.TrimSpace(cfg.ContentPath),
		},
		ContentManifest: manifest.Options{
			PackageDir:       cfg.PackageDir,
			PackageNamespace: cfg.PackageNamespace,
			File:             cfg.ContentManifest,
		},
	}
	if cfg.ShadNetWebAPI != "" {
		if len(stores) == 0 {
			return nil, fmt.Errorf("shadNet requires database")
		}
		client, err := shadnet.New(cfg.ShadNetWebAPI)
		if err != nil {
			return nil, err
		}
		catalog, err := manifest.LoadOrbisCatalog(cfg.OrbisManifest, cfg.OrbisManifestPublicKey)
		if err != nil {
			return nil, fmt.Errorf("read Orbis content manifest: %w", err)
		}
		httpConfig.ShadNet = client
		httpConfig.OrbisManifest = catalog
		httpConfig.IssueLogin = stores[0].IssuePlatformLogin
	}
	if len(stores) > 0 {
		httpConfig.LoginTokenKeys = stores[0].LoginTokenKeys
	}
	return d1http.New(httpConfig), nil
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
