package httpcommon

import "testing"

func TestNormalizeHost(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want string
	}{
		{"example.com", "example.com"},
		{"EXAMPLE.COM:8080", "example.com"},
		{"  127.0.0.1:8443  ", "127.0.0.1"},
		{"[::1]:8080", "::1"},
		{"[2001:DB8::1]:8443", "2001:db8::1"},
		{"[::1]", "::1"},
		{"::1", "::1"},
		{"example.com:", "example.com"},
		{"", ""},
	} {
		if got := NormalizeHost(tc.in); got != tc.want {
			t.Errorf("NormalizeHost(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
