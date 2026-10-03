package identity

import "testing"

func TestServiceURLValidationIndependentOfCredentials(t *testing.T) {
	for _, endpoint := range []string{"https://accounts.example", "https://accounts.example/callback/", "http://localhost:8080", "http://127.0.0.1:8080", "http://[::1]:8080"} {
		if err := ValidateServiceURL(endpoint); err != nil {
			t.Fatalf("%s: %v", endpoint, err)
		}
		if err := (Client{URL: endpoint}).Validate(); err == nil {
			t.Fatal("URL validation bypassed missing client credentials")
		}
	}
	for _, endpoint := range []string{"", "/relative", "http://accounts.example", "https://user:password@accounts.example", "https://accounts.example?query=1", "https://accounts.example#fragment", "ftp://accounts.example", "http://127.0.0.1.example"} {
		if err := ValidateServiceURL(endpoint); err == nil {
			t.Fatalf("unsafe endpoint accepted: %s", endpoint)
		}
	}
}
