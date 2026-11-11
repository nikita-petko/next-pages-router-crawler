package daemon

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.vmminfra.dev/mfdlabs/next-pages-router-crawler/cache"
	"github.vmminfra.dev/mfdlabs/next-pages-router-crawler/flags"
)

func TestDoWorkPrunesAfterFailure(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()

	oldPath, oldURL := *flags.CachePath, *flags.Url
	oldAge, oldSize := *flags.CacheMaxAge, *flags.CacheMaxSize
	oldClear, oldLock, oldInit := *flags.ClearCache, *flags.ShouldLockCache, *flags.ShouldInitializeHashMap
	t.Cleanup(func() {
		*flags.CachePath, *flags.Url = oldPath, oldURL
		*flags.CacheMaxAge, *flags.CacheMaxSize = oldAge, oldSize
		*flags.ClearCache, *flags.ShouldLockCache, *flags.ShouldInitializeHashMap = oldClear, oldLock, oldInit
	})
	*flags.CachePath, *flags.Url = t.TempDir(), server.URL
	*flags.CacheMaxAge, *flags.CacheMaxSize = time.Hour, 3
	*flags.ClearCache, *flags.ShouldLockCache, *flags.ShouldInitializeHashMap = false, false, true
	cache.Setup()
	defer cache.Close()

	file := filepath.Join(*flags.CachePath, "old", ".cache")
	if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("too large"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := DoWork(); err == nil {
		t.Fatal("expected crawl to fail")
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatalf("cache should be pruned after failed crawl: %v", err)
	}
}
