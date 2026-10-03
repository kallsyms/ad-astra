//go:build offlineaudit

package stun

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/kallsyms/ad-astra/internal/stunwire"
)

// The public causal fixture supplies only prior application state and inputs.
// Private capture keys and the transport envelope's tag/sequence are explicit
// exogenous session inputs. Expected plaintext never enters the generator.
func TestRetailConnectionEncryptedCausalAudit(t *testing.T) {
	root := os.Getenv("D1_TRANSPORT_CORPUS")
	if root == "" {
		t.Skip("set D1_TRANSPORT_CORPUS to the private authenticated retail corpus")
	}
	generated := retailConnectionResponses(t)
	for frame, response := range retailInitialReliableResponses(t) {
		if _, exists := generated[frame]; exists {
			t.Fatal("duplicate generated target")
		}
		generated[frame] = response
	}
	raw, err := os.ReadFile(filepath.Join(root, "retail-20260911-session-keys.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if len(raw)%112 != 0 {
		t.Fatal("incomplete private key record")
	}
	var keys []stunwire.BDDTLSKeys
	for offset := 0; offset < len(raw); offset += 112 {
		record := raw[offset : offset+112]
		if string(record[:8]) != "D1PKLOG1" || binary.BigEndian.Uint32(record[72:76]) != 24 {
			t.Fatal("unsupported private key record")
		}
		keys = append(keys, stunwire.BDDTLSKeys{CipherKey: record[56:72], HMACKey: record[76:100]})
	}
	f, err := os.Open(filepath.Join(root, "retail-udp.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 65536), 1<<20)
	seen := make(map[int]bool)
	sessionKeys := make(map[int]stunwire.BDDTLSKeys)
	localRequests := make(map[int][]byte)
	for _, response := range generated {
		localRequests[response.localFrame] = response.localRequest
	}
	for scanner.Scan() {
		fields := strings.Split(scanner.Text(), "\t")
		if len(fields) != 7 {
			t.Fatal("invalid capture TSV")
		}
		frame, err := strconv.Atoi(fields[0])
		if err != nil {
			t.Fatal(err)
		}
		response, target := generated[frame]
		localRequest, prior := localRequests[frame]
		if !target && !prior {
			continue
		}
		packet, err := hex.DecodeString(fields[6])
		if err != nil || len(packet) < 18 {
			t.Fatal("invalid captured envelope")
		}
		if prior {
			if _, exists := sessionKeys[frame]; exists {
				t.Fatal("duplicate prior-state frame")
			}
			for _, key := range keys {
				decoded, err := stunwire.DecodeBDDTLSData(packet, key.CipherKey, key.HMACKey)
				if err == nil && bytes.Equal(decoded, localRequest) {
					sessionKeys[frame] = key
					break
				}
			}
			if _, ok := sessionKeys[frame]; !ok {
				t.Fatal("prior local request has no authenticated session")
			}
		}
		if !target {
			continue
		}
		if seen[frame] {
			t.Fatal("duplicate target frame")
		}
		key, ok := sessionKeys[response.localFrame]
		if !ok {
			t.Fatal("target preceded its authenticated session state")
		}
		encoded, err := stunwire.EncryptBDDTLSData(key.CipherKey, key.HMACKey, packet[2:4], binary.LittleEndian.Uint32(packet[4:8]), response.plaintext)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(encoded, packet) {
			t.Fatalf("generated encrypted response differs at frame%d", frame)
		}
		seen[frame] = true
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	if len(seen) != len(generated) || len(seen) != 10 {
		t.Fatalf("checked %d target envelopes", len(seen))
	}
	t.Logf("%d causal response targets equal complete captured encrypted packets", len(seen))
}
