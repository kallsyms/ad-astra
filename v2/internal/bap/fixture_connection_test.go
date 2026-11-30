package bap

import "testing"

func TestFixtureFrameConnectionPresence(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		line    string
		present bool
		index   int
	}{
		{`{"kind":"bap_frame"}`, false, 0},
		{`{"kind":"bap_frame","conn_index":0}`, true, 0},
		{`{"kind":"bap_frame","conn_index":13}`, true, 13},
	} {
		row, err := parseFixtureFrame([]byte(tc.line))
		if err != nil {
			t.Fatal(err)
		}
		if row.HasConnIndex != tc.present || row.ConnIndex != tc.index {
			t.Fatalf("%s: got presence=%v index=%d", tc.line, row.HasConnIndex, row.ConnIndex)
		}
	}
}
