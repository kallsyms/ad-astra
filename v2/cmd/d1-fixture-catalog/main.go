// d1-fixture-catalog extracts explicit demo DB seeds from documented captures.
package main

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func main() {
	out := flag.String("output", "v2/internal/investment/demo_inventory.json.gz", "numeric demo seed catalog; a .gz suffix writes gzip")
	flag.Parse()
	seeds := map[string]investment.DemoInventorySeed{}
	for _, name := range []string{"tower-solo-gold", "guardian-intro"} {
		source, frame := "captures/ps3/traffic/20260608-231701/decrypted/decrypted_bap.jsonl", 152
		if name == "guardian-intro" {
			source, frame = "captures/ps3/analysis/guardian-intro/reassembled-full-mission.jsonl", 403
		}
		payload, err := readSeedResource(source, frame)
		if err != nil {
			log.Fatal(err)
		}
		s, err := bap.DecodeDemoInventorySeed(name, payload)
		if err != nil {
			log.Fatal(err)
		}
		seeds[name] = s
	}
	b, err := json.MarshalIndent(seeds, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	if err = writeCatalog(*out, append(b, '\n')); err != nil {
		log.Fatal(err)
	}
}

// writeCatalog leaves the gzip header's name and modification time unset so
// regenerating unchanged seeds produces identical bytes.
func writeCatalog(path string, data []byte) error {
	if filepath.Ext(path) != ".gz" {
		return os.WriteFile(path, data, 0644)
	}
	var compressed bytes.Buffer
	writer, err := gzip.NewWriterLevel(&compressed, gzip.BestCompression)
	if err != nil {
		return err
	}
	if _, err := writer.Write(data); err != nil {
		return err
	}
	if err := writer.Close(); err != nil {
		return err
	}
	return os.WriteFile(path, compressed.Bytes(), 0644)
}

// This executable is deliberately the only production capture reader for demo
// catalog export. Paths are explicit relative to its invocation directory.
func readSeedResource(path string, frame int) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)
	for scanner.Scan() {
		var row struct {
			ID      int    `json:"id"`
			Frame   int    `json:"frame_order"`
			Payload string `json:"payload_hex"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &row); err != nil {
			return nil, err
		}
		if row.ID == 0x7b && row.Frame == frame {
			return hex.DecodeString(row.Payload)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return nil, fmt.Errorf("resource frame %d not found in %s", frame, path)
}
