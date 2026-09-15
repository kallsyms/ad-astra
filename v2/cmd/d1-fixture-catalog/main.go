// d1-fixture-catalog extracts explicit demo DB seeds from documented captures.
package main

import (
	"encoding/json"
	"flag"
	"log"
	"os"

	"github.com/kallsyms/ad-astra/v2/internal/bap"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

func main() {
	out := flag.String("output", "v2/internal/investment/demo_inventory.json", "numeric demo seed catalog")
	flag.Parse()
	seeds := map[string]investment.DemoInventorySeed{}
	for _, name := range []string{"tower-solo-gold", "guardian-intro"} {
		s, err := bap.ExportDemoInventorySeed(name == "guardian-intro")
		if err != nil {
			log.Fatal(err)
		}
		seeds[name] = s
	}
	b, err := json.MarshalIndent(seeds, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	if err = os.WriteFile(*out, append(b, '\n'), 0644); err != nil {
		log.Fatal(err)
	}
}
