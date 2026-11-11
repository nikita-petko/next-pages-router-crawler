package cache

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestCacheGuardedHttpGet(t *testing.T) {
	setupTestCache(t)
	body := "abc"
	etag := `"900150983cd24fb0d6963f7d28e17f72"`
	gets := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("ETag", etag)
		if r.Method == http.MethodGet {
			gets++
			_, _ = w.Write([]byte(body))
		}
	}))
	defer server.Close()

	read := func() string {
		t.Helper()
		guard, err := CacheGuardedHttpGet(server.URL+"/asset", nil)
		if err != nil {
			t.Fatal(err)
		}
		data, err := guard.Get()
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	if got := read(); got != "abc" || gets != 1 {
		t.Fatalf("first fetch = %q, GETs = %d", got, gets)
	}
	etag = `W/"900150983cd24fb0d6963f7d28e17f72"`
	if got := read(); got != "abc" || gets != 1 {
		t.Fatalf("cache hit = %q, GETs = %d", got, gets)
	}
	body, etag = "changed", `"different"`
	if got := read(); got != "changed" || gets != 2 {
		t.Fatalf("updated fetch = %q, GETs = %d", got, gets)
	}
}

func TestCacheGuardRejectsInvalidResponse(t *testing.T) {
	root := setupTestCache(t)
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	want := errors.New("invalid response")
	guard, err := CacheGuardedHttpGet(server.URL+"/missing", func(resp *http.Response) error {
		if resp.StatusCode != http.StatusNotFound {
			t.Fatalf("status = %d", resp.StatusCode)
		}
		return want
	})
	if guard != nil || !errors.Is(err, want) {
		t.Fatalf("guard = %v, error = %v", guard, err)
	}
	file, err := ResolveUrlToCachePath(server.URL + "/missing")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatalf("rejected response should not be cached: %v", err)
	}
	if filepath.Dir(file) == root {
		t.Fatal("expected host and path in cache location")
	}
}

func TestIsFileCachedByHashETags(t *testing.T) {
	setupTestCache(t)
	hashMap["file"] = "abc"
	for _, tc := range []struct {
		etag string
		want bool
	}{
		{`"abc"`, true}, {`W/"abc"`, true}, {"abc", true},
		{`"other"`, false}, {"", false}, {`"`, false}, {"W", false},
		{"W/", false}, {"W/abc", false}, {`W/"abc`, false},
	} {
		t.Run(tc.etag, func(t *testing.T) {
			resp := &http.Response{Header: http.Header{"Etag": []string{tc.etag}}}
			if got := isFileCachedByHash(resp, "file"); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}
