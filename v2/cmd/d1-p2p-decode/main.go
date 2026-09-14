// Decode recorded v1.24 P2P data with a matching local PS3 session-key log.
package main

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/kallsyms/d1-server/v2/internal/stun"
)

func run() error {
	input := flag.String("input", "", "tshark TSV: frame,time,src,srcport,dst,dstport,udp.payload")
	keyPath := flag.String("keys", "", "local d1-p2p-keys.bin (never printed)")
	output := flag.String("output", "", "new private JSONL output file")
	flag.Parse()
	if *input == "" || *keyPath == "" || *output == "" {
		return fmt.Errorf("input, keys and output are required")
	}
	raw, err := os.ReadFile(*keyPath)
	if err != nil {
		return err
	}
	type key struct {
		cipher, mac []byte
		record      int
	}
	var keys []key
	if len(raw)%112 != 0 {
		return fmt.Errorf("partial key log")
	}
	for i := 0; i < len(raw); i += 112 {
		r := raw[i : i+112]
		n := int(binary.BigEndian.Uint32(r[72:76]))
		if string(r[:8]) != "D1PKLOG1" || binary.BigEndian.Uint32(r[8:12]) != 112 || n < 1 || n > 32 {
			return fmt.Errorf("invalid key log record %d", i/112)
		}
		keys = append(keys, key{r[56:72], r[76 : 76+n], i / 112})
	}
	in, err := os.Open(*input)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(*output, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer out.Close()
	enc := json.NewEncoder(out)
	scan := bufio.NewScanner(in)
	scan.Buffer(make([]byte, 65536), 1<<20)
	attempted, matched := 0, 0
	for scan.Scan() {
		f := strings.Split(scan.Text(), "\t")
		if len(f) != 7 {
			return fmt.Errorf("expected seven TSV columns")
		}
		packet, e := hex.DecodeString(f[6])
		if e != nil {
			return fmt.Errorf("invalid UDP hex at frame %s", f[0])
		}
		if len(packet) < 18 || packet[0] != 6 || packet[1] != 2 {
			continue
		}
		attempted++
		for _, k := range keys {
			plain, e := stun.DecodeCapturedP2P(packet, k.cipher, k.mac)
			if e != nil {
				continue
			}
			if err := enc.Encode(map[string]any{"frame": f[0], "time": f[1], "src": f[2] + ":" + f[3], "dst": f[4] + ":" + f[5], "key_record": k.record, "sequence": binary.LittleEndian.Uint32(packet[4:8]), "plaintext_hex": hex.EncodeToString(plain)}); err != nil {
				return err
			}
			matched++
			break
		}
	}
	if err := scan.Err(); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "bdDTLS data: authenticated/decrypted %d of %d packets\n", matched, attempted)
	if matched == 0 {
		return fmt.Errorf("no matching packets")
	}
	return out.Sync()
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
