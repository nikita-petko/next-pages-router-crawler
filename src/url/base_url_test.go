package url

import (
	"testing"

	"github.vmminfra.dev/mfdlabs/next-pages-router-crawler/flags"
)

func TestGetBaseUrl(t *testing.T) {
	old := *flags.Url
	t.Cleanup(func() { *flags.Url = old })
	for _, tc := range []struct {
		name, configured, prefix, want string
		wantErr                        bool
	}{
		{"root", "https://example.com/?q=1#fragment", "", "https://example.com", false},
		{"path", "https://example.com/site?q=1#fragment", "", "https://example.com/site", false},
		{"prefix", "https://example.com", "https://cdn.example.com/assets///", "https://cdn.example.com/assets", false},
		{"bad URL", "http://[::1", "", "", true},
		{"bad prefix", "https://example.com", "http://[::1", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			*flags.Url = tc.configured
			got, err := GetBaseUrl(tc.prefix)
			if (err != nil) != tc.wantErr || got != tc.want {
				t.Fatalf("got %q, %v; want %q, error %v", got, err, tc.want, tc.wantErr)
			}
		})
	}
}
