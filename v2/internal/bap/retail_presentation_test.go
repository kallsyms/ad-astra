package bap

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Decoder/oracle integrity is distinct from mission parity. The real Runtime
// cases live in the activity-specific *_retail_presentation_test.go files.
func TestRetailPresentationOriginalOracleIntegrity(t *testing.T) {
	t.Parallel()
	files, err := filepath.Glob("testdata/retail-presentation/*.json")
	if err != nil || len(files) == 0 {
		t.Fatal("missing independent retail presentation fixtures", err)
	}
	for _, filename := range files {
		data, err := os.ReadFile(filename)
		if err != nil {
			t.Fatal(err)
		}
		var fixture struct {
			Segments []struct{ ID string } `json:"segments"`
		}
		if err := json.Unmarshal(data, &fixture); err != nil || len(fixture.Segments) == 0 {
			t.Fatal("invalid retail scenario index", filename, err)
		}
		for _, entry := range fixture.Segments {
			t.Run(filepath.Base(filename)+"/"+entry.ID, func(t *testing.T) {
				segment := loadRetailPresentationSegment(t, filepath.Base(filename), entry.ID)
				for _, input := range segment.OriginalInputs {
					retailPresentationBytes(t, input.InnerHex, input.InnerSHA256, input.ID)
				}
				t.Logf("original oracle: %d F5 observations, %d input records; this is not script-conformance coverage",
					len(segment.Anchors), len(segment.OriginalInputs))
			})
		}
	}
}
