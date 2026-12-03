// d1-roi-profile-defaults adopts native defaults for an attested offline local fixture.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/kallsyms/ad-astra/v2/internal/db"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
	"github.com/kallsyms/ad-astra/v2/internal/persistence"
)

func main() {
	path := flag.String("db", "", "existing offline local fixture database")
	account := flag.String("account", "", "owning local account ID")
	character := flag.String("character", "", "ordinary Store-created local character ID")
	evidence := flag.String("evidence", "", "retained source proving local fixture creation and later changes")
	local := flag.Bool("local-store-fixture", false, "attest this is a verified local Store fixture, not an imported or unknown character")
	flag.Parse()
	if !*local || *path == "" || *account == "" || *character == "" || *evidence == "" {
		fmt.Fprintln(os.Stderr, "require -local-store-fixture -db -account -character -evidence; stop all fixture writers first")
		os.Exit(2)
	}
	if err := run(*path, *account, *character, *evidence); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(path, account, character, evidence string) error {
	if err := persistence.ExistingSource(path); err != nil {
		return err
	}
	ctx := context.Background()
	store, err := db.Open(ctx, path, "none")
	if err != nil {
		return err
	}
	defer store.Close()
	scoped, err := store.WithAccount(ctx, account)
	if err != nil {
		return err
	}
	before, err := scoped.Character(ctx, character)
	if err != nil {
		return err
	}
	applied, err := scoped.AdoptLocalROICampaignNativeDefaults(ctx, character, evidence)
	if err != nil {
		return err
	}
	after, err := scoped.Character(ctx, character)
	if err != nil {
		return err
	}
	values, err := investment.OrbisCharacterNativeValues(after.ProgressionJSON)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(struct {
		Applied       bool   `json:"applied"`
		Entries       int    `json:"entries"`
		CampaignStage int32  `json:"campaign_stage"`
		Before        string `json:"before_profile_sha256"`
		After         string `json:"after_profile_sha256"`
		Evidence      string `json:"evidence"`
	}{applied, len(values), values[investment.ROICampaignScalarSlot],
		fmt.Sprintf("%x", sha256.Sum256([]byte(before.ProgressionJSON))), fmt.Sprintf("%x", sha256.Sum256([]byte(after.ProgressionJSON))), evidence})
}
