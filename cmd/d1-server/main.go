package main

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"flag"
	"fmt"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/kallsyms/d1-server/internal/bap"
	d1http "github.com/kallsyms/d1-server/internal/http"
	"github.com/kallsyms/d1-server/internal/lobby"
	"github.com/kallsyms/d1-server/internal/manifest"
	"github.com/kallsyms/d1-server/internal/signon"
	"github.com/kallsyms/d1-server/internal/stun"
)

func main() {
	var (
		httpAddr       = flag.String("http", "127.0.0.1:8080", "HTTP listen address")
		httpsAddr      = flag.String("https", "127.0.0.1:8443", "HTTPS listen address")
		certFile       = flag.String("cert", "", "TLS certificate file; if empty, an ephemeral self-signed cert is used")
		keyFile        = flag.String("key", "", "TLS key file; if empty, an ephemeral self-signed cert is used")
		disableHTTP    = flag.Bool("no-http", false, "disable the HTTP listener")
		disableHTTPS   = flag.Bool("no-https", false, "disable the HTTPS listener")
		stunAddrs      = flag.String("stun", "127.0.0.1:3478,127.0.0.1:3074", "comma-separated STUN UDP listen addresses")
		disableSTUN    = flag.Bool("no-stun", false, "disable the STUN UDP listener")
		lobbyTCPAddrs  = flag.String("lobby-tcp", "", "comma-separated Demonware lobby TCP listen addresses")
		lobbyAckMode   = flag.String("lobby-ack-mode", "", "Demonware lobby header ack mode: default framed 210 ack, or raw for diagnostics")
		lobbyReadyID   = flag.Uint64("lobby-ready-id", 1, "Demonware encrypted lobby ready/session id sent after auth_done")
		lobbyPostAuth  = flag.String("lobby-post-auth-records", "", "comma-separated experimental post-auth encrypted 210 records as type:hex, for example 3:0800000000")
		lobbyPushMode  = flag.String("lobby-push-mode", "", "experimental post-auth Demonware lobby push mode")
		lobbyPushHex   = flag.String("lobby-push-hex", "", "experimental raw hex post-auth Demonware lobby push payload; overrides -lobby-push-mode")
		lobbyHoldChar  = flag.Bool("lobby-hold-character-list-task", true, "hold Demonware service 0x8a task 9 open for character-list diagnostics")
		lobbyCharLimit = flag.Int("lobby-character-list-task-completion-limit", -1, "maximum number of Demonware service 0x8a task 9 completions per lobby connection before holding later requests open; -1 is unlimited")
		disableLobby   = flag.Bool("no-lobby", false, "disable the Demonware lobby TCP listener")
		bapTCPAddrs    = flag.String("bap-tcp", "127.0.0.1:10000", "comma-separated BAP TCP listen addresses")
		bapAdvertise   = flag.String("bap-advertise", "", "BAP endpoint advertised in SignOn as ip:port; defaults to the first -bap-tcp address")
		bapPushMode    = flag.String("bap-push-mode", "", "experimental encrypted BAP push mode: 12d-zero, direct-12d-mode4, direct-1b-profile, direct-9-account, direct-2c-type4-bind, direct-7b-type4-snapshot, direct-bootstrap-valid, direct-bootstrap-valid-2c4-7b4-14-zero, direct-bootstrap-valid-14bind-7b4, direct-bootstrap-valid-14bind-7b4-childraw, direct-bootstrap-valid-14bind-7b4-childkey, direct-bootstrap-valid-14bind-7b4-childkey-nopres, direct-bootstrap-valid-14bind-7b4-childkey-delta, direct-bootstrap-valid-14bind-7b4-childschema, direct-bootstrap-valid-14bind-7b4-childschema-delta, direct-bootstrap-valid-14bind-7b4-childschema-full-delta, direct-raw-auth-trampoline, direct-bootstrap-min, direct-bootstrap-zero, or hex")
		bapPushHex     = flag.String("bap-push-hex", "", "hex payload for -bap-push-mode hex; currently sends application push id 0x12d")
		bapPushTrigger = flag.String("bap-push-trigger", "post-nat", "when to send experimental BAP pushes: post-nat or first-keepalive")
		bapPushDelay   = flag.Duration("bap-push-delay", 0, "delay between experimental BAP pushes in a multi-push mode")
		bapPushCadence = flag.String("bap-push-cadence", "burst", "experimental BAP multi-push cadence: burst or per-trigger")
		disableBAP     = flag.Bool("no-bap", false, "disable the BAP TCP listener and omit the advertised SignOn endpoint")
		logBodies      = flag.Bool("log-bodies", true, "log small request bodies for protocol discovery")
		siloID         = flag.Uint64("silo-id", 1, "mock SignOn silo id")
		contentVersion = flag.String("content-version", "d1-local", "mock SignOn content version")
		packageDir     = flag.String("package-dir", defaultPackageDir(), "Destiny packages directory for content manifest synthesis")
		sessionBlobHex = flag.String("session-blob-hex", "", "optional hex session/game-authority blob")
	)
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	slog.SetDefault(logger)

	sessionBlob, err := signon.SessionBlobFromHexOrDefault(*sessionBlobHex)
	if err != nil {
		logger.Error("invalid session blob", "err", err)
		os.Exit(2)
	}
	postAuthRecords, err := lobby.ParsePostAuthRecords(*lobbyPostAuth)
	if err != nil {
		logger.Error("invalid lobby post-auth records", "err", err)
		os.Exit(2)
	}
	bapIP, bapPort, err := advertisedBAPEndpoint(*bapAdvertise, *bapTCPAddrs)
	if err != nil {
		logger.Error("invalid BAP endpoint", "err", err)
		os.Exit(2)
	}
	if *disableBAP {
		bapIP = nil
		bapPort = 0
	}

	handler := d1http.New(d1http.Config{
		LogBodies: *logBodies,
		SignOn: signon.Options{
			SiloID:         *siloID,
			ContentVersion: *contentVersion,
			SessionBlob:    sessionBlob,
			RefreshSeconds: uint64((4 * time.Hour).Seconds()),
			BAPIP:          bapIP,
			BAPPort:        bapPort,
			DisableBAP:     *disableBAP,
		},
		ContentManifest: manifest.Options{
			PackageDir: *packageDir,
		},
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var servers []*http.Server
	var wg sync.WaitGroup
	errs := make(chan error, 8)

	if !*disableHTTP {
		srv := &http.Server{
			Addr:              *httpAddr,
			Handler:           handler,
			ReadHeaderTimeout: 10 * time.Second,
		}
		servers = append(servers, srv)
		wg.Add(1)
		go func() {
			defer wg.Done()
			logger.Info("listening", "scheme", "http", "addr", *httpAddr)
			if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				errs <- fmt.Errorf("http listener: %w", err)
			}
		}()
	}

	if !*disableHTTPS {
		cert, err := loadOrGenerateCertificate(*certFile, *keyFile)
		if err != nil {
			logger.Error("failed to prepare TLS certificate", "err", err)
			os.Exit(2)
		}
		srv := &http.Server{
			Addr:              *httpsAddr,
			Handler:           handler,
			ReadHeaderTimeout: 10 * time.Second,
			TLSConfig: &tls.Config{
				MinVersion: tls.VersionTLS10,
				CipherSuites: []uint16{
					tls.TLS_RSA_WITH_AES_128_CBC_SHA256,
					tls.TLS_RSA_WITH_AES_256_CBC_SHA,
					tls.TLS_RSA_WITH_AES_128_CBC_SHA,
					tls.TLS_RSA_WITH_3DES_EDE_CBC_SHA,
				},
				Certificates: []tls.Certificate{cert},
			},
		}
		servers = append(servers, srv)
		wg.Add(1)
		go func() {
			defer wg.Done()
			logger.Info("listening", "scheme", "https", "addr", *httpsAddr)
			ln, err := tls.Listen("tcp", *httpsAddr, srv.TLSConfig)
			if err != nil {
				errs <- fmt.Errorf("https listener: %w", err)
				return
			}
			if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
				errs <- fmt.Errorf("https listener: %w", err)
			}
		}()
	}

	if len(servers) == 0 {
		logger.Error("both listeners are disabled")
		os.Exit(2)
	}

	if !*disableSTUN {
		for _, addr := range strings.Split(*stunAddrs, ",") {
			addr = strings.TrimSpace(addr)
			if addr == "" {
				continue
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := (&stun.Server{Addr: addr}).ListenAndServe(ctx); err != nil {
					errs <- fmt.Errorf("stun listener %s: %w", addr, err)
				}
			}()
		}
	}

	if !*disableLobby {
		for _, addr := range strings.Split(*lobbyTCPAddrs, ",") {
			addr = strings.TrimSpace(addr)
			if addr == "" {
				continue
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := (&lobby.Server{
					Addr:                             addr,
					AckMode:                          *lobbyAckMode,
					PostAuthRecords:                  postAuthRecords,
					PushMode:                         *lobbyPushMode,
					PushHex:                          *lobbyPushHex,
					ReadyID:                          *lobbyReadyID,
					HoldCharacterListTask:            *lobbyHoldChar,
					CharacterListTaskCompletionLimit: *lobbyCharLimit,
				}).ListenAndServe(ctx); err != nil {
					errs <- fmt.Errorf("lobby listener %s: %w", addr, err)
				}
			}()
		}
	}

	if !*disableBAP {
		for _, addr := range strings.Split(*bapTCPAddrs, ",") {
			addr = strings.TrimSpace(addr)
			if addr == "" {
				continue
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := (&bap.Server{
					Addr:        addr,
					PushMode:    *bapPushMode,
					PushHex:     *bapPushHex,
					PushTrigger: *bapPushTrigger,
					PushDelay:   *bapPushDelay,
					PushCadence: *bapPushCadence,
				}).ListenAndServe(ctx); err != nil {
					errs <- fmt.Errorf("bap listener %s: %w", addr, err)
				}
			}()
		}
	}

	select {
	case <-ctx.Done():
		logger.Info("shutdown requested")
	case err := <-errs:
		logger.Error("server failed", "err", err)
		stop()
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for _, srv := range servers {
		_ = srv.Shutdown(shutdownCtx)
	}
	wg.Wait()
}

func defaultPackageDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return home + "/Library/Application Support/rpcs3/dev_hdd0/game/NPUB31202/USRDIR/packages"
}

func advertisedBAPEndpoint(advertise, listenAddrs string) (net.IP, uint16, error) {
	endpoint := strings.TrimSpace(advertise)
	if endpoint == "" {
		for _, addr := range strings.Split(listenAddrs, ",") {
			addr = strings.TrimSpace(addr)
			if addr != "" {
				endpoint = addr
				break
			}
		}
	}
	if endpoint == "" {
		return nil, 0, nil
	}

	host, portText, err := net.SplitHostPort(endpoint)
	if err != nil {
		return nil, 0, err
	}
	if host == "" || host == "0.0.0.0" || host == "::" || host == "[::]" {
		host = "127.0.0.1"
	}
	if strings.EqualFold(host, "localhost") {
		host = "127.0.0.1"
	}

	ip := net.ParseIP(host).To4()
	if ip == nil {
		return nil, 0, fmt.Errorf("BAP advertised host %q is not an IPv4 address", host)
	}
	port, err := strconv.ParseUint(portText, 10, 16)
	if err != nil {
		return nil, 0, err
	}
	return ip, uint16(port), nil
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
			CommonName: "d1-local-private-server",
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
	keyBytes := x509.MarshalPKCS1PrivateKey(priv)
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: keyBytes})

	cert, err := tls.X509KeyPair(certPEM, keyPEM)
	if err != nil {
		return tls.Certificate{}, err
	}
	cert.Leaf, _ = x509.ParseCertificate(der)
	return cert, nil
}
