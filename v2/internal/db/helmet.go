package db

import (
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bapwire"
	"github.com/kallsyms/ad-astra/v2/internal/investment"
)

// Native 8080181a ends with the same two-bit helmet mode as account settings:
// 1 is the native UI option "Off in Non-Combat Zones"; 2 is "Always On".
// The client determines which contexts hide the helmet.
func appearanceWithHelmet(profile string, mode uint8) (string, error) {
	if mode != investment.HelmetOffInNonCombat && mode != investment.HelmetAlwaysOn {
		return "", fmt.Errorf("invalid helmet mode")
	}
	body, err := CharacterAppearance(profile)
	if err != nil || body == nil {
		return profile, err
	}
	appearance, err := bapwire.DecodeAppearance(body)
	if err != nil {
		return "", err
	}
	appearance.HelmetMode = mode
	body = appearance.Encode()
	var doc map[string]any
	if err = json.Unmarshal([]byte(profile), &doc); err != nil {
		return "", err
	}
	doc["schema_8080181a_hex"] = hex.EncodeToString(body)
	raw, err := json.Marshal(doc)
	return string(raw), err
}

func accountHelmetAppearanceTx(ctx context.Context, tx *transaction, accountID, profile string) (string, error) {
	var mode sql.NullInt64
	err := tx.QueryRowContext(ctx, `SELECT helmet_mode FROM account_preferences WHERE account_id=?`, accountID).Scan(&mode)
	if errors.Is(err, sql.ErrNoRows) || err == nil && !mode.Valid {
		return profile, nil
	}
	if err != nil {
		return "", err
	}
	return appearanceWithHelmet(profile, uint8(mode.Int64))
}
