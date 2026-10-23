// encounter-replay is an offline mission-domain and command-projection probe.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
)

func run() error {
	input := flag.String("input", "", "JSON cutoff and original C06/C12 input fixture")
	candidate := flag.String("candidate", "", "optional bare authored JS; registered capabilities are retained")
	flag.Parse()
	data, err := os.ReadFile(*input)
	if err != nil {
		return err
	}
	var request bap.OfflineEncounterRequest
	if err := json.Unmarshal(data, &request); err != nil {
		return err
	}
	var source []byte
	if *candidate != "" {
		source, err = os.ReadFile(*candidate)
		if err != nil {
			return err
		}
		if len(source) == 0 {
			return fmt.Errorf("candidate script is empty")
		}
	}
	result, err := bap.ReplayOfflineEncounter(context.Background(), request, string(source))
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	return encoder.Encode(result)
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
