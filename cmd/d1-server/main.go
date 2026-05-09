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
	"strings"
	"sync"
	"syscall"
	"time"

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
		disableLobby   = flag.Bool("no-lobby", false, "disable the Demonware lobby TCP listener")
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

	handler := d1http.New(d1http.Config{
		LogBodies: *logBodies,
		SignOn: signon.Options{
			SiloID:         *siloID,
			ContentVersion: *contentVersion,
			SessionBlob:    sessionBlob,
			RefreshSeconds: uint64((4 * time.Hour).Seconds()),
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
				if err := (&lobby.Server{Addr: addr, AckMode: *lobbyAckMode}).ListenAndServe(ctx); err != nil {
					errs <- fmt.Errorf("lobby listener %s: %w", addr, err)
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
