package cache

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.vmminfra.dev/mfdlabs/next-pages-router-crawler/flags"
)

func setupTestCache(t *testing.T) string {
	t.Helper()
	oldPath, oldAge, oldSize, oldInit := *flags.CachePath, *flags.CacheMaxAge, *flags.CacheMaxSize, *flags.ShouldInitializeHashMap
	oldMap := hashMap
	*flags.CachePath, *flags.CacheMaxAge, *flags.CacheMaxSize, *flags.ShouldInitializeHashMap = t.TempDir(), 24*time.Hour, 10, true
	hashMap = make(map[string]string)
	t.Cleanup(func() {
		*flags.CachePath, *flags.CacheMaxAge, *flags.CacheMaxSize, *flags.ShouldInitializeHashMap = oldPath, oldAge, oldSize, oldInit
		hashMap = oldMap
	})
	return *flags.CachePath
}

func createCachedFile(t *testing.T, root, name, data string, modified time.Time) string {
	t.Helper()
	file := filepath.Join(root, name, ".cache")
	if err := os.MkdirAll(filepath.Dir(file), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(data), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(file, modified, modified); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestPruneExpiresAndEvictsOldest(t *testing.T) {
	root := setupTestCache(t)
	now := time.Now()
	expired := createCachedFile(t, root, "expired", "123", now.Add(-25*time.Hour))
	old := createCachedFile(t, root, "old", "123456", now.Add(-3*time.Hour))
	newer := createCachedFile(t, root, "new", "123456", now.Add(-time.Hour))
	build := filepath.Join(root, "expired", ".build")
	if err := os.WriteFile(build, []byte("build-id"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{expired, old, newer, filepath.Join(root, "missing", ".cache")} {
		hashMap[file] = "hash"
	}

	if err := Prune(); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{expired, old} {
		if _, err := os.Stat(file); !os.IsNotExist(err) {
			t.Errorf("%s should be removed, stat error: %v", file, err)
		}
	}
	for _, file := range []string{newer, build} {
		if _, err := os.Stat(file); err != nil {
			t.Errorf("%s should remain: %v", file, err)
		}
	}
	if _, err := os.Stat(filepath.Dir(old)); !os.IsNotExist(err) {
		t.Errorf("empty directory should be removed, stat error: %v", err)
	}
	if len(hashMap) != 1 || hashMap[newer] != "hash" {
		t.Fatalf("unexpected hash map: %v", hashMap)
	}
	data, err := os.ReadFile(filepath.Join(root, "hashes.json"))
	if err != nil {
		t.Fatal(err)
	}
	var persisted map[string]string
	if err := json.Unmarshal(data, &persisted); err != nil || len(persisted) != 1 || persisted[newer] != "hash" {
		t.Fatalf("unexpected persisted index: %s (%v)", data, err)
	}
}

func TestInitializeStreamsLegacyIndexAndFiltersMissing(t *testing.T) {
	root := setupTestCache(t)
	retainedFile := createCachedFile(t, root, "retained", "data", time.Now())
	expired := createCachedFile(t, root, "expired", "data", time.Now().Add(-48*time.Hour))
	index, err := os.Create(filepath.Join(root, "hashes.json"))
	if err != nil {
		t.Fatal(err)
	}
	fmt.Fprint(index, "{")
	for i := 0; i < 20000; i++ {
		fmt.Fprintf(index, "%q:%q,", filepath.Join(root, fmt.Sprintf("missing-%d", i), ".cache"), "old")
	}
	fmt.Fprintf(index, "%q:%q,%q:%q}", expired, "expired", retainedFile, "retained")
	if err := index.Close(); err != nil {
		t.Fatal(err)
	}
	retained, err := pruneFiles()
	if err != nil {
		t.Fatal(err)
	}
	if err := initializeHashMap(retained); err != nil {
		t.Fatal(err)
	}
	if len(hashMap) != 1 || hashMap[retainedFile] != "retained" {
		t.Fatalf("unexpected hash map: %v", hashMap)
	}
	response := &http.Response{Header: http.Header{"Etag": []string{`"retained"`}}}
	if !isFileCachedByHash(response, retainedFile) {
		t.Fatal("retained hash should still produce a cache hit")
	}
}

func TestInitializeWithoutIndexHashesOnlyRetainedResponses(t *testing.T) {
	root := setupTestCache(t)
	file := createCachedFile(t, root, "file", "abc", time.Now())
	if err := os.WriteFile(filepath.Join(root, "metadata"), []byte("metadata"), 0644); err != nil {
		t.Fatal(err)
	}
	retained, err := pruneFiles()
	if err != nil {
		t.Fatal(err)
	}
	if err := initializeHashMap(retained); err != nil {
		t.Fatal(err)
	}
	if len(hashMap) != 1 || hashMap[file] != "900150983cd24fb0d6963f7d28e17f72" {
		t.Fatalf("unexpected hash map: %v", hashMap)
	}
}

func TestPruneEvictsOversizedAndTiedFiles(t *testing.T) {
	root := setupTestCache(t)
	now := time.Now()
	first := createCachedFile(t, root, "a", "123456", now)
	second := createCachedFile(t, root, "b", "123456", now)
	if err := Prune(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(first); !os.IsNotExist(err) {
		t.Fatalf("first tied file should be removed: %v", err)
	}
	if _, err := os.Stat(second); err != nil {
		t.Fatalf("second tied file should remain: %v", err)
	}
	*flags.CacheMaxSize = 5
	if err := Prune(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(second); !os.IsNotExist(err) {
		t.Fatalf("oversized file should be removed: %v", err)
	}
}

func TestInitializeRejectsInvalidIndex(t *testing.T) {
	root := setupTestCache(t)
	for _, content := range []string{`[]`, `{"x":"y"`, `{} {}`} {
		t.Run(strings.ReplaceAll(content, "/", "_"), func(t *testing.T) {
			if err := os.WriteFile(filepath.Join(root, "hashes.json"), []byte(content), 0644); err != nil {
				t.Fatal(err)
			}
			if err := initializeHashMap(nil); err == nil {
				t.Fatalf("accepted invalid index %q", content)
			}
		})
	}
}
