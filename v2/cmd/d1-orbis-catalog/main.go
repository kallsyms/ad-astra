// Command d1-orbis-catalog prepares a private CDN catalog or serves a verified
// document to a development emulator sharing its loopback interface.
package main

import (
	"bytes"
	"context"
	"crypto/rsa"
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"strconv"
	"time"

	"github.com/kallsyms/ad-astra/internal/manifest"
)

const catalogPath = "/orbis/content_manifest/m"

func main() {
	if len(os.Args) < 2 {
		log.Fatal("expected sign or client")
	}
	var err error
	switch os.Args[1] {
	case "sign":
		err = sign(os.Args[2:])
	case "client":
		err = client(os.Args[2:])
	default:
		err = errors.New("expected sign or client")
	}
	if err != nil {
		log.Fatal(err)
	}
}

func sign(args []string) error {
	fs := flag.NewFlagSet("sign", flag.ContinueOnError)
	document := fs.String("document", "", "unsigned catalog JSON")
	key := fs.String("key", "", "operator RSA-2048 private PEM file")
	out := fs.String("out", "", "destination for signed manifest")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *document == "" || *key == "" || *out == "" {
		return errors.New("sign requires -document, -key and -out")
	}
	source, err := os.ReadFile(*document)
	if err != nil {
		return err
	}
	doc, err := manifest.ParseJSON(source)
	if err != nil {
		return err
	}
	if doc.Signature != nil {
		return errors.New("input already has a signature")
	}
	payload, err := doc.Marshal()
	if err != nil {
		return err
	}
	cmd := exec.Command("openssl", "dgst", "-sha256", "-sign", *key, "-sigopt", "rsa_padding_mode:pss", "-sigopt", "rsa_pss_saltlen:16")
	cmd.Stdin = bytes.NewReader(payload)
	sig, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("OpenSSL signing: %w", err)
	}
	if len(sig) != 256 {
		return errors.New("expected an RSA-2048 signature")
	}
	body := binary.LittleEndian.AppendUint64(nil, 1)
	body = append(body, sig...)
	body = append(body, payload...)
	return os.WriteFile(*out, body, 0600)
}

func client(args []string) error {
	fs := flag.NewFlagSet("client", flag.ContinueOnError)
	upstream := fs.String("url", "", "exact signed manifest URL")
	pin := fs.String("public-key", "", "operator CDN public key PEM; empty selects the retail public key")
	port := fs.Int("port", 8082, "client loopback port")
	if err := fs.Parse(args); err != nil {
		return err
	}
	source, err := url.Parse(*upstream)
	if err != nil || source.Hostname() == "" || source.User != nil || source.Fragment != "" ||
		(source.Scheme != "https" && !(source.Scheme == "http" && net.ParseIP(source.Hostname()).IsLoopback())) {
		return errors.New("signed manifest URL requires HTTPS or loopback HTTP")
	}
	if *port < 1 || *port > 65535 {
		return errors.New("invalid loopback port")
	}
	key, err := manifest.OrbisPublicKey(*pin)
	if err != nil {
		return err
	}
	fetch := &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+catalogPath, func(w http.ResponseWriter, r *http.Request) {
		catalog, err := download(r.Context(), fetch, source.String(), key)
		if err != nil {
			log.Print("signed catalog unavailable: ", err)
			http.Error(w, "signed catalog unavailable", http.StatusBadGateway)
			return
		}
		body := catalog.Payload()
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		w.Header().Set("Cache-Control", "no-store")
		if r.Method != http.MethodHead {
			_, _ = w.Write(body)
		}
	})
	server := &http.Server{Addr: net.JoinHostPort("127.0.0.1", strconv.Itoa(*port)), Handler: mux, ReadHeaderTimeout: 5 * time.Second, WriteTimeout: 10 * time.Second}
	return server.ListenAndServe()
}

func download(ctx context.Context, client *http.Client, source string, key *rsa.PublicKey) (*manifest.OrbisCatalog, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("upstream status %d", resp.StatusCode)
	}
	return manifest.ReadOrbisCatalog(resp.Body, key)
}
