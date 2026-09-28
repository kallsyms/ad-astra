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
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/kallsyms/ad-astra/internal/manifest"
	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/changelog"
	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/destinyapi"
	d1http "github.com/kallsyms/ad-astra/v2/internal/http"
	"github.com/kallsyms/ad-astra/v2/internal/identity"
	"github.com/kallsyms/ad-astra/v2/internal/observability"
	"github.com/kallsyms/ad-astra/v2/internal/rpcnauth"
	"github.com/kallsyms/ad-astra/v2/internal/signon"
	"github.com/kallsyms/ad-astra/v2/internal/stun"
	"github.com/kallsyms/ad-astra/v2/internal/worldhost"
)

type Config struct {
	WorldPopulationBudget          int
	ChangelogGitDir                string
	MetricsAddr                    string
	metrics                        *observability.Metrics
	APIOrigin                      string
	Sandbox                        bool
	IdentityURL                    string
	IdentityClientID               string
	IdentityClientSecret           string
	RPCNPublicKeyFile              string
	RPCNServiceID                  string
	InsecureLocalAuth              bool
	STUNAlternateIP                string
	SharedTower                    bool
	ExperimentalStrikePeers        bool
	LocalAccountBindingsFile       string
	DBPath                         string
	HTTPAddr                       string
	HTTPSAddr                      string
	CertFile                       string
	KeyFile                        string
	BAPMainAddr                    string
	BAPActivityAddr                string
	STUNAddrs                      string
	WorldUDPAddrs                  string
	TraceDir                       string
	Seed                           string
	ServiceLocator                 string
	ContentManifest                string
	ContentBaseURL                 string
	ContentPath                    string
	PackageDir                     string
	PackageNamespace               uint32
	ContentVersion                 string
	HTTPSCleartextOK               bool
	VenusPeerReservationSequence   bool
	RemoteHostJoinSequence         bool
	ActivityKeyOverride            uint64
	ActivityLaunchOverride         string
	ActivityAuthorityOverride      string
	RosterLevelOverride            uint64
	ActivityPrepGateFile           string
	WarmindLocalInitialization     string
	RestorationLocalInitialization string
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
	if cfg.RemoteHostJoinSequence {
		// Client-originated transport uses the generated reservation owner;
		// it does not queue an outbound server dial.
		cfg.VenusPeerReservationSequence = true
		slog.Info("v2 enabling client-originated remote-host join sequence")
	}

	if cfg.ActivityKeyOverride != 0 {
		return fmt.Errorf("activity-key override is retired; generated admission supplies current identity")
	}
	if err := validateRosterLevelOverride(cfg.RosterLevelOverride); err != nil {
		return err
	}
	var err error
	cfg.ActivityLaunchOverride = strings.ToLower(strings.TrimSpace(cfg.ActivityLaunchOverride))
	if cfg.ActivityLaunchOverride != "" &&
		cfg.ActivityLaunchOverride != bap.ActivityLaunchOverrideMarsExclusion &&
		cfg.ActivityLaunchOverride != bap.ActivityLaunchOverrideCosmodromePatrol {
		return fmt.Errorf("unknown activity launch override %q", cfg.ActivityLaunchOverride)
	}
	cfg.ActivityAuthorityOverride = strings.ToLower(strings.TrimSpace(cfg.ActivityAuthorityOverride))
	if !bap.IsKnownActivityAuthorityOverride(cfg.ActivityAuthorityOverride) {
		return fmt.Errorf("activity authority override %q is retired; select an authored destination", cfg.ActivityAuthorityOverride)
	}

	if cfg.WorldPopulationBudget < 0 || cfg.WorldPopulationBudget > 256 {
		return fmt.Errorf("world population budget must be between 0 and 256")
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
	var venusPeerSetups chan stun.VenusPeerSetup
	var venusPeerDial func(worldhost.PeerAdmission) bool
	if cfg.VenusPeerReservationSequence && worldEndpoint != "" {
		venusPeerSetups = make(chan stun.VenusPeerSetup, 4)
		venusPeerDial = func(admission worldhost.PeerAdmission) bool {
			if !admission.Current() {
				return false
			}
			select {
			case venusPeerSetups <- stun.VenusPeerSetup{PeerAdmission: admission}:
				return true
			default:
				slog.Warn("peer admission queue is full", "peer_name", admission.PeerName)
				return false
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
				WorldHost:             localWorldHost,
				WorldHosts:            worldHosts,
				VenusPeerProbeProfile: cfg.VenusPeerReservationSequence,
				RemoteHostJoinProfile: cfg.RemoteHostJoinSequence,
				VenusPeerSetups:       peerSetups,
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
				Changelog:                         history,
				Sandbox:                           cfg.Sandbox,
				Metrics:                           metrics,
				RequireAuthentication:             !cfg.InsecureLocalAuth,
				Addr:                              listener.addr,
				Role:                              listener.role,
				ActivityEndpoint:                  cfg.BAPActivityAddr,
				WorldEndpoint:                     worldEndpoint,
				WorldHost:                         localWorldHost,
				WorldHosts:                        worldHosts,
				ServiceLocator:                    cfg.ServiceLocator,
				VenusActivityPrepResourcesReady:   cfg.VenusPeerReservationSequence,
				VenusPeerReservationSequenceReady: cfg.VenusPeerReservationSequence,
				RemoteHostJoinSequenceReady:       cfg.RemoteHostJoinSequence,
				ActivityKeyOverride:               uint32(cfg.ActivityKeyOverride),
				ActivityLaunchOverride:            cfg.ActivityLaunchOverride,
				ActivityAuthorityOverride:         cfg.ActivityAuthorityOverride,
				ActivityPrepGateFile:              cfg.ActivityPrepGateFile,
				WorldPopulationBudget:             cfg.WorldPopulationBudget,
				WarmindLocalInitialization:        cfg.WarmindLocalInitialization,
				RestorationLocalInitialization:    cfg.RestorationLocalInitialization,
				VenusPeerDial:                     venusPeerDial,
				Store:                             store,
				LocalAccountBindings:              accountBindings,
				Registry:                          registry,
				SharedTower:                       cfg.SharedTower,
				ExperimentalStrikePeers:           cfg.ExperimentalStrikePeers,
				Tracer:                            tracer,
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
		_ = srv.Shutdown(shutdownCtx)
	}
	wg.Wait()
	return runErr
}

func shouldInitiateVenusInboundPeer(cfg Config) bool {
	return cfg.VenusPeerReservationSequence && !cfg.RemoteHostJoinSequence
}

func validateRosterLevelOverride(level uint64) error {
	if level != 0 {
		return fmt.Errorf("roster-level-override is retired; update the owned character level")
	}
	return nil
}

func newGameHTTPHandler(cfg Config, stores ...*db.Store) (*d1http.Server, error) {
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
	var issueLocal func(context.Context, time.Time) ([]byte, error)
	if cfg.InsecureLocalAuth && len(stores) > 0 {
		issueLocal = stores[0].IssueLocalLogin
	}
	return d1http.New(d1http.Config{Metrics: cfg.metrics,
		RPCN: verifier, IssueLogin: issue, IssueLocalLogin: issueLocal,
		LogBodies: true,
		SignOn: signon.Options{
			SiloID:               1,
			ContentVersion:       cfg.ContentVersion,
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
			PackageDir:       cfg.PackageDir,
			PackageNamespace: cfg.PackageNamespace,
			File:             cfg.ContentManifest,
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
	return newMixedHTTPListener(ln, tlsConfig), nil
}

type mixedAcceptResult struct {
	raw  net.Conn
	conn net.Conn
	err  error
}

type mixedHTTPListener struct {
	net.Listener
	tlsConfig *tls.Config
	ready     chan mixedAcceptResult
	done      chan struct{}
	closeOnce sync.Once
	mu        sync.Mutex
	pending   map[net.Conn]bool
}

func newMixedHTTPListener(ln net.Listener, config *tls.Config) *mixedHTTPListener {
	l := &mixedHTTPListener{
		Listener:  ln,
		tlsConfig: config,
		ready:     make(chan mixedAcceptResult),
		done:      make(chan struct{}),
		pending:   make(map[net.Conn]bool),
	}
	go l.acceptConnections()
	return l
}

func (l *mixedHTTPListener) acceptConnections() {
	for {
		conn, err := l.Listener.Accept()
		if err != nil {
			select {
			case l.ready <- mixedAcceptResult{err: err}:
			case <-l.done:
				return
			}
			// Let the HTTP server decide whether this accept error is fatal
			// or retryable, just as it would with the underlying listener.
			continue
		}
		l.mu.Lock()
		select {
		case <-l.done:
			l.mu.Unlock()
			_ = conn.Close()
			return
		default:
		}
		l.pending[conn] = true
		l.mu.Unlock()
		go l.classify(conn)
	}
}

func (l *mixedHTTPListener) classify(conn net.Conn) {
	defer func() {
		l.mu.Lock()
		delete(l.pending, conn)
		l.mu.Unlock()
	}()
	// Sniff in a connection worker: an idle peer must not hold up Accept.
	if err := conn.SetReadDeadline(time.Now().Add(10 * time.Second)); err != nil {
		_ = conn.Close()
		return
	}
	reader := bufio.NewReader(conn)
	first, err := reader.Peek(1)
	if err != nil {
		_ = conn.Close()
		return
	}
	if err := conn.SetReadDeadline(time.Time{}); err != nil {
		_ = conn.Close()
		return
	}
	var classified net.Conn = &bufferedConn{Conn: conn, reader: reader}
	if first[0] == 0x16 {
		classified = tls.Server(classified, l.tlsConfig)
	} else {
		slog.Warn("accepted cleartext HTTP on HTTPS listener", "remote", conn.RemoteAddr().String())
	}
	select {
	case l.ready <- mixedAcceptResult{conn: classified, raw: conn}:
	case <-l.done:
		_ = conn.Close()
	}
}

func (l *mixedHTTPListener) Accept() (net.Conn, error) {
	select {
	case result := <-l.ready:
		l.mu.Lock()
		delete(l.pending, result.raw)
		l.mu.Unlock()
		return result.conn, result.err
	case <-l.done:
		return nil, net.ErrClosed
	}
}

func (l *mixedHTTPListener) Close() error {
	var err error
	l.closeOnce.Do(func() {
		close(l.done)
		err = l.Listener.Close()
		l.mu.Lock()
		defer l.mu.Unlock()
		for conn := range l.pending {
			_ = conn.Close()
		}
	})
	return err
}

type bufferedConn struct {
	net.Conn
	reader *bufio.Reader
}

func (c *bufferedConn) Read(p []byte) (int, error) {
	return c.reader.Read(p)
}
