package db

import (
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/kallsyms/ad-astra/internal/bapwire"
)

// CharacterAppearanceBits is the fixed 8080181a schema carried by character
// creation, roster cards, selected inventory and gameplay state. Preserve its
// asset/palette selectors exactly; they are not interchangeable with RGB values.
const CharacterAppearanceBits = bapwire.AppearanceBits

func appearanceFromCreateBody(body []byte) ([]byte, error) {
	const start = 27 // 808017fc race/gender/class: three (present + biased u8).
	return bapwire.ExtractAppearance(body, start)
}

// CharacterAppearance reads the stored wire appearance, including old records
// which retained only the create request. Seed/import profiles without PS3
// appearance data return nil instead of borrowing a captured character's face.
func CharacterAppearance(profile string) ([]byte, error) {
	if profile == "" {
		return nil, nil
	}
	var doc struct {
		Source  string `json:"source"`
		Schema  string `json:"schema_8080181a_hex"`
		Payload string `json:"payload_hex"`
	}
	if err := json.Unmarshal([]byte(profile), &doc); err != nil {
		return nil, err
	}
	if doc.Schema != "" {
		body, err := hex.DecodeString(doc.Schema)
		if err != nil {
			return nil, fmt.Errorf("invalid 8080181a appearance")
		}
		if _, err := bapwire.DecodeAppearance(body); err != nil {
			return nil, fmt.Errorf("invalid 8080181a appearance")
		}
		return body, nil
	}
	if doc.Source != "bap-0x01f5" || doc.Payload == "" {
		return nil, nil
	}
	body, err := hex.DecodeString(doc.Payload)
	if err != nil {
		return nil, err
	}
	return appearanceFromCreateBody(body)
}
