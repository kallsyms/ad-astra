//go:build offlineaudit

package bap

import (
	"encoding/hex"
	"os"
	"testing"
)

// Observe the activity successor edge across actual City publications. This
// diagnostic compares lifecycle state, not serials, timestamps or ciphertext.
func TestOfflineCityCompletionEdgeInventory(t *testing.T) {
	for _, variable := range []string{"D1_CITY_HISTORICAL_TRACE", "D1_CITY_CURRENT_TRACE"} {
		path := os.Getenv(variable)
		if path == "" {
			continue
		}
		t.Run(variable, func(t *testing.T) {
			count := 0
			for _, frame := range startupAuditConnectionFrames(t, path, 0, 1000000) {
				if frame.ID != MsgResourceList {
					continue
				}
				payload, err := hex.DecodeString(frame.PayloadHex)
				if err != nil {
					t.Fatal(err)
				}
				body := activityFieldChildForAudit(t, payload)
				if body == nil {
					continue
				}
				fields, err := scanSelectedSchemaState(newBubbleReader(body), SchemaSelectedCharacter, -1, 0, true)
				if err != nil {
					t.Fatal(err)
				}
				activity := fields[6].Children
				t.Logf("frame%d activity%d state%d successor%v", frame.Order, int64(activity[0].Value)-0x8000, int64(activity[3].Value)-0x80000000, activity[5].Value != 0)
				count++
			}
			if count == 0 {
				t.Fatal("no activity publications found")
			}
		})
	}
}
