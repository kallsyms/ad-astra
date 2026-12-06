package db

import "encoding/json"

// The public export contains asset hashes, whereas the native appearance
// record needs installed face and palette indices. Preserve the export for
// the companion API even if a native selector mapping is unavailable.
func importAppearance(raw json.RawMessage) (string, []string, error) {
	var customization map[string]json.RawMessage
	if len(raw) != 0 {
		if err := json.Unmarshal(raw, &customization); err != nil {
			return "", nil, err
		}
	}
	profile, err := json.Marshal(map[string]any{"source": "bungie-import", "customization": customization})
	if err != nil {
		return "", nil, err
	}
	if len(customization) == 0 {
		return string(profile), []string{"Bungie did not export character customization."}, nil
	}
	return string(profile), []string{"Character customization was retained for the API. The installed PS4 face and color selector mappings are unavailable."}, nil
}
