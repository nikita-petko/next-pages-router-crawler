package sourcemap

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.vmminfra.dev/mfdlabs/next-pages-router-crawler/cache"
	"github.vmminfra.dev/mfdlabs/next-pages-router-crawler/flags"
)

func TestParseSourceMap(t *testing.T) {
	oldPath, oldClear, oldLock := *flags.CachePath, *flags.ClearCache, *flags.ShouldLockCache
	oldInit := *flags.ShouldInitializeHashMap
	*flags.CachePath, *flags.ClearCache, *flags.ShouldLockCache, *flags.ShouldInitializeHashMap = t.TempDir(), false, false, true
	cache.Setup()
	t.Cleanup(func() {
		cache.Close()
		*flags.CachePath, *flags.ClearCache, *flags.ShouldLockCache, *flags.ShouldInitializeHashMap = oldPath, oldClear, oldLock, oldInit
	})
	content := ""
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(content))
		}
	}))
	defer server.Close()
	for _, tc := range []struct {
		name, data string
		want       map[string]string
		wantErr    bool
	}{
		{"flat", `{"sources":["a","b","missing"],"sourcesContent":["one","two"]}`, map[string]string{"a": "one", "b": "two"}, false},
		{"sections", `{"sources":["ignored"],"sourcesContent":["x"],"sections":[{"map":{"sources":["a"],"sourcesContent":["one"]}},{"map":{"sources":["a","b"],"sourcesContent":["updated","two"]}}]}`, map[string]string{"a": "updated", "b": "two"}, false},
		{"empty", `{}`, map[string]string{}, false},
		{"malformed", `{`, nil, true},
		{"null section", `{"sections":[null]}`, nil, true},
		{"missing section map", `{"sections":[{}]}`, nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			content = tc.data
			guard, err := cache.CacheGuardedHttpGet(server.URL+"/"+tc.name, nil)
			if err != nil {
				t.Fatal(err)
			}
			got, err := parseSourceMap(guard)
			if (err != nil) != tc.wantErr || !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %v, %v; want %v, error %v", got, err, tc.want, tc.wantErr)
			}
		})
	}
}

func TestFileDirectoryConflicts(t *testing.T) {
	input := map[string]map[string]string{
		"map": {"a": "file", "a/b": "nested", "ab": "unrelated"},
	}
	want := map[string]map[string]string{
		"map": {"a [file]": "file", "a/b": "nested", "ab": "unrelated"},
	}
	if got := handleFileToDirectoryNameResolutions(input); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestResolveSourceMapURLs(t *testing.T) {
	oldPath, oldURL := *flags.CachePath, *flags.Url
	oldClear, oldLock, oldInit := *flags.ClearCache, *flags.ShouldLockCache, *flags.ShouldInitializeHashMap
	oldOverride := *flags.AssetPrefixOverride
	*flags.CachePath, *flags.Url = t.TempDir(), "https://example.com"
	*flags.ClearCache, *flags.ShouldLockCache, *flags.ShouldInitializeHashMap, *flags.AssetPrefixOverride = false, false, true, ""
	cache.Setup()
	t.Cleanup(func() {
		cache.Close()
		*flags.CachePath, *flags.Url = oldPath, oldURL
		*flags.ClearCache, *flags.ShouldLockCache, *flags.ShouldInitializeHashMap, *flags.AssetPrefixOverride = oldClear, oldLock, oldInit, oldOverride
	})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte("code;\n//# sourceMappingURL=app.js.map\n/*# sourceMappingURL=https://cdn.example/map */"))
		}
	}))
	defer server.Close()
	guard, err := cache.CacheGuardedHttpGet(server.URL+"/asset", nil)
	if err != nil {
		t.Fatal(err)
	}
	got, err := resolveSourceMapUrls("https://cdn.example/assets", map[string]*cache.CacheGuard{
		"https://cdn.example/assets/_next/chunks/app.js": guard,
	})
	want := map[string][]string{
		"https://cdn.example/assets/_next/chunks/app.js": {
			"https://cdn.example/assets/_next/chunks/app.js.map",
			"https://cdn.example/map",
		},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, %v; want %v", got, err, want)
	}
	if _, err := resolveSourceMapUrls("http://[::1", nil); err == nil {
		t.Fatal("expected invalid asset prefix error")
	}
}
