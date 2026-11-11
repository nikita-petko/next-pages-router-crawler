package cache

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"syscall"
	"time"

	"github.vmminfra.dev/mfdlabs/next-pages-router-crawler/flags"
)

type cachedFile struct {
	path    string
	size    int64
	modTime time.Time
}

// Prune removes expired and excess response files after a crawl has finished.
func Prune() error {
	retained, err := pruneFiles()
	if err != nil {
		return err
	}

	hashMapLock.Lock()
	for file := range hashMap {
		if _, ok := retained[file]; !ok {
			delete(hashMap, file)
		}
	}
	hashMapLock.Unlock()

	return persistHashMap()
}

func pruneFiles() (map[string]struct{}, error) {
	var files []cachedFile
	var total int64
	cutoff := time.Now().Add(-*flags.CacheMaxAge)

	err := filepath.WalkDir(*flags.CachePath, func(file string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.Name() != ".cache" || !entry.Type().IsRegular() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.ModTime().After(cutoff) {
			return removeCachedFile(file)
		}
		files = append(files, cachedFile{file, info.Size(), info.ModTime()})
		total += info.Size()
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("scanning cache: %w", err)
	}

	sort.Slice(files, func(i, j int) bool {
		if files[i].modTime.Equal(files[j].modTime) {
			return files[i].path < files[j].path
		}
		return files[i].modTime.Before(files[j].modTime)
	})

	retained := make(map[string]struct{}, len(files))
	for _, file := range files {
		if total > *flags.CacheMaxSize {
			if err := removeCachedFile(file.path); err != nil {
				return nil, err
			}
			total -= file.size
			continue
		}
		retained[file.path] = struct{}{}
	}
	return retained, nil
}

func removeCachedFile(file string) error {
	if err := os.Remove(file); err != nil {
		return fmt.Errorf("removing cached file %s: %w", file, err)
	}
	hashMapLock.Lock()
	delete(hashMap, file)
	hashMapLock.Unlock()

	for dir := filepath.Dir(file); dir != filepath.Clean(*flags.CachePath); dir = filepath.Dir(dir) {
		if err := os.Remove(dir); err != nil {
			if errors.Is(err, syscall.ENOTEMPTY) || errors.Is(err, os.ErrNotExist) {
				break
			}
			return fmt.Errorf("removing empty cache directory %s: %w", dir, err)
		}
	}
	return nil
}
