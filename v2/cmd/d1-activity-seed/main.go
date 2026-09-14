// d1-activity-seed initializes explicit progression baselines in an offline
// trial DB. It refuses to overwrite an existing progression balance.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/kallsyms/ad-astra/v2/internal/db"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run() error {
	path := flag.String("db", "", "isolated offline database")
	spec := flag.String("spec", "", "JSON progression baseline")
	flag.Parse()
	if *path == "" || *spec == "" {
		return fmt.Errorf("-db and -spec required")
	}
	raw, err := os.ReadFile(*spec)
	if err != nil {
		return err
	}
	var input struct {
		CharacterID  string                 `json:"character_id"`
		Progressions []db.RewardProgression `json:"progressions"`
	}
	if err = json.Unmarshal(raw, &input); err != nil {
		return err
	}
	if input.CharacterID == "" || len(input.Progressions) == 0 {
		return fmt.Errorf("explicit character and progressions required")
	}
	ctx := context.Background()
	s, err := db.Open(ctx, *path, "tower-solo-gold")
	if err != nil {
		return err
	}
	defer s.Close()
	if _, err = s.Character(ctx, input.CharacterID); err != nil {
		return err
	}
	existing, err := s.ListRewardProgressions(ctx, input.CharacterID)
	if err != nil {
		return err
	}
	if len(existing) != 0 {
		return fmt.Errorf("progressions already initialized; use a fresh trial database")
	}
	for _, p := range input.Progressions {
		if err = s.InitializeRewardProgression(ctx, input.CharacterID, p); err != nil {
			return err
		}
	}
	return json.NewEncoder(os.Stdout).Encode(input)
}
