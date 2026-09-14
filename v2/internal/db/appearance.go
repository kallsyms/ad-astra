package db

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// CharacterAppearanceBits is the fixed 8080181a schema carried by character
// creation, roster cards, selected inventory and gameplay state. Preserve its
// asset/palette selectors exactly; they are not interchangeable with RGB values.
const CharacterAppearanceBits = 234

func appearanceFromCreateBody(body []byte) ([]byte, error) {
	const start = 27 // 808017fc race/gender/class: three (present + biased u8).
	if len(body)*8 < start+CharacterAppearanceBits {
		return nil, fmt.Errorf("truncated create appearance")
	}
	out := make([]byte, (CharacterAppearanceBits+7)/8)
	for i := range CharacterAppearanceBits {
		if body[(start+i)/8]&(1<<(7-uint((start+i)%8))) != 0 {
			out[i/8] |= 1 << (7 - uint(i%8))
		}
	}
	return out, nil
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
		if err != nil || len(body) != 30 || body[29]&0x3f != 0 {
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
