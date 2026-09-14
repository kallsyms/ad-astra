// d1-db-copy moves durable state between offline SQLite/PostgreSQL databases.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/kallsyms/d1-server/v2/internal/db"
	"os"
	"strings"
)

func main() {
	source := flag.String("source", "", "offline source SQLite path or PostgreSQL URL")
	target := flag.String("destination", os.Getenv("D1_DATABASE_URL"), "empty destination SQLite path or PostgreSQL URL (default D1_DATABASE_URL)")
	flag.Parse()
	if *source == "" || *target == "" || *source == *target {
		fmt.Fprintln(os.Stderr, "distinct -source and -destination are required; stop all source writers first")
		os.Exit(2)
	}
	if err := run(*source, *target); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run(source, target string) error {
	if !strings.HasPrefix(source, "postgres://") && !strings.HasPrefix(source, "postgresql://") {
		if _, err := os.Stat(source); err != nil {
			return fmt.Errorf("source database: %w", err)
		}
	}
	ctx := context.Background()
	s, err := db.Open(ctx, source, "none")
	if err != nil {
		return err
	}
	defer s.Close()
	d, err := db.Open(ctx, target, "none")
	if err != nil {
		return err
	}
	defer d.Close()
	counts, err := s.CopyTo(ctx, d)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(counts)
}
