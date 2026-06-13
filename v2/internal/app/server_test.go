package app

import "testing"

func TestRetailContentBaseURLDefaultsToHTTPListener(t *testing.T) {
	got := retailContentBaseURL(Config{
		HTTPAddr:  "127.0.0.1:8080",
		HTTPSAddr: "127.0.0.1:8443",
	})
	const want = "http://127.0.0.1:8080/retail/v1"
	if got != want {
		t.Fatalf("retailContentBaseURL = %q, want %q", got, want)
	}
}

func TestRetailContentBaseURLOverride(t *testing.T) {
	got := retailContentBaseURL(Config{
		HTTPAddr:       "127.0.0.1:8080",
		ContentBaseURL: " http://127.0.0.1:9090/custom ",
	})
	const want = "http://127.0.0.1:9090/custom"
	if got != want {
		t.Fatalf("retailContentBaseURL = %q, want %q", got, want)
	}
}
