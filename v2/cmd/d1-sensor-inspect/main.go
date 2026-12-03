// d1-sensor-inspect reads a decrypted BAP JSONL trace without controlling a client.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("d1-sensor-inspect", flag.ContinueOnError)
	fs.SetOutput(stderr)
	input := fs.String("input", "", "decrypted_bap.jsonl path, or - for stdin (read once to EOF)")
	clientBuild := fs.String("client-build", "ps3", "captured schema dialect: ps3 or orbis-56578")
	conn := fs.Int("conn", -1, "connection index; omit for all")
	key := fs.String("key", "", "sensor registry key in hexadecimal, e.g.85639451")
	variant := fs.Int("variant", -1, "sensor variant/family; omit for all")
	index := fs.Int("index", -32769, "sensor index; omit for all")
	nativeField := fs.Int("native-field", -1, "require this numeric native field to be present; omit for all")
	history := fs.Bool("history", false, "include changes to decoded record fields (excluding sequence)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *input == "" || fs.NArg() != 0 {
		return fmt.Errorf("-input is required and positional arguments are not accepted")
	}
	if *conn < -1 || *variant < -1 || *variant > 126 || *index < -32769 || *index > 32767 || *nativeField < -1 {
		return fmt.Errorf("filter outside supported integer range")
	}
	f := filters{Connection: *conn, Variant: *variant, Index: *index, History: *history, NativeField: *nativeField}
	switch *clientBuild {
	case "ps3":
		f.Build = bapwire.ClientBuildPS3
	case string(bapwire.ClientBuildOrbis56578):
		f.Build = bapwire.ClientBuildOrbis56578
	default:
		return fmt.Errorf("unsupported client build %q", *clientBuild)
	}
	if *key != "" {
		v, err := strconv.ParseUint(strings.TrimPrefix(strings.ToLower(*key), "0x"), 16, 32)
		if err != nil {
			return fmt.Errorf("invalid hexadecimal key: %w", err)
		}
		k := uint32(v)
		f.Key = &k
	}
	in := stdin
	if *input != "-" {
		file, err := os.Open(*input)
		if err != nil {
			return err
		}
		defer file.Close()
		in = file
	}
	result, err := inspect(in, f)
	if err != nil {
		return err
	}
	result.Source = *input
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(result)
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
