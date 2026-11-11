package cache

import (
	"bufio"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"strings"
	"sync"

	"github.com/golang/glog"
	"github.vmminfra.dev/mfdlabs/next-pages-router-crawler/flags"
)

var (
	hashMapLock = sync.RWMutex{}

	// map of file path to MD5 hash
	hashMap = make(map[string]string)
)

func computeFileHash(filePath string) (string, error) {
	// Open the file for reading
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}

	defer file.Close()

	// Create a new MD5 hash
	hash := md5.New()

	// Copy the file content into the hash
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	// Return the hexadecimal representation of the hash
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// initializeHashMap initializes the hash map with existing cache files and their corresponding hashes.
func initializeHashMap(retained map[string]struct{}) error {
	glog.Infof("Initializing hash map from cache path: %s", *flags.CachePath)

	if !*flags.ShouldInitializeHashMap {
		return nil
	}

	// First try and load a cached hash map so we don't have to recompute hashes for unchanged files.
	hashFile := path.Join(*flags.CachePath, "hashes.json")
	file, err := os.Open(hashFile)
	if err == nil {
		defer file.Close()
		glog.Infof("Loading cached hash map from %s", hashFile)

		decoder := json.NewDecoder(file)
		token, err := decoder.Token()
		if err != nil {
			return err
		}
		if token != json.Delim('{') {
			return fmt.Errorf("hash map must be a JSON object")
		}
		for decoder.More() {
			key, err := decoder.Token()
			if err != nil {
				return err
			}
			filePath, ok := key.(string)
			if !ok {
				return fmt.Errorf("invalid hash map key")
			}
			var hash string
			if err := decoder.Decode(&hash); err != nil {
				return err
			}
			if _, ok := retained[filePath]; ok {
				hashMap[filePath] = hash
			}
		}
		if _, err := decoder.Token(); err != nil {
			return err
		}
		var extra json.RawMessage
		if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
			if err == nil {
				return fmt.Errorf("unexpected data after hash map")
			}
			return err
		}
		return nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	glog.Infof("No cached hash map found, computing hashes for %d existing cache files.", len(retained))

	for file := range retained {
		hash, err := computeFileHash(file)
		if err != nil {
			return err
		}

		hashMap[file] = hash
	}

	return nil
}

func isFileCachedByHash(headResp *http.Response, resolvedPath string) bool {
	hashMapLock.RLock()
	defer hashMapLock.RUnlock()

	hash, exists := hashMap[resolvedPath]
	if !exists {
		return false
	}

	// Compare the ETag header with the cached hash
	etag := headResp.Header.Get("ETag")

	// Determine if weak ETag
	if strings.HasPrefix(etag, "W/") {
		etag = strings.TrimPrefix(etag, "W/")
		if len(etag) < 2 || etag[0] != '"' || etag[len(etag)-1] != '"' {
			return false
		}
	}

	// Extract the hash from the ETag header (remove quotes)
	if len(etag) >= 2 && etag[0] == '"' && etag[len(etag)-1] == '"' {
		etag = etag[1 : len(etag)-1]
	}

	return hash == etag
}

func writeFileAndUpdateHashMap(resolvedPath string, data []byte) error {
	// Ensure directory exists
	dir := path.Dir(resolvedPath)
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return err
	}

	// Write the data to the file
	if err := os.WriteFile(resolvedPath, data, 0644); err != nil {
		return err
	}

	// Compute the hash of the written file
	hash, err := computeFileHash(resolvedPath)
	if err != nil {
		return err
	}

	hashMapLock.Lock()
	defer hashMapLock.Unlock()

	// Update the hash map with the new hash
	hashMap[resolvedPath] = hash

	return nil
}

func persistHashMap() error {
	hashMapLock.RLock()
	defer hashMapLock.RUnlock()

	hashFile := path.Join(*flags.CachePath, "hashes.json")
	file, err := os.CreateTemp(*flags.CachePath, ".hashes-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())

	writer := bufio.NewWriter(file)
	encoder := json.NewEncoder(writer)
	if _, err = writer.WriteString("{"); err == nil {
		first := true
		for key, hash := range hashMap {
			if !first {
				if _, err = writer.WriteString(","); err != nil {
					break
				}
			}
			first = false
			if err = encoder.Encode(key); err != nil {
				break
			}
			if _, err = writer.WriteString(":"); err != nil {
				break
			}
			if err = encoder.Encode(hash); err != nil {
				break
			}
		}
	}
	if err == nil {
		_, err = writer.WriteString("}")
	}
	if err == nil {
		err = writer.Flush()
	}
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(file.Name(), hashFile)
}
