// @anchors
//   code: CCMPC
//   ref: GRPRG

package mapx

import (
	"bytes"
	"crypto/sha256"
	"encoding/gob"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// The loaded map is kept between runs in the project's machine state, `.anchors/cache/`:
// reading a large map parsed tens of megabytes of YAML and laid every signals delta again
// for each command — on a project, over four seconds and 500 MB a read, by each of the eight
// commands a panel ran. The cache holds the map as read and its signals laid, under a key of
// what it was read from — each file's size and time, this binary's release and the binary —, so a file
// that changes, a delta that arrives, or another release reads afresh.

// cacheDisabled turns the cache off: `ANCHORS_MAP_CACHE=off`.
func cacheDisabled() bool { return os.Getenv("ANCHORS_MAP_CACHE") == "off" }

// CacheFileFor is where the cache of the map at path lives.
func CacheFileFor(path string) string {
	return filepath.Join(filepath.Dir(path), ".anchors", "cache", "map.gob")
}

// cachedMap is what the cache file holds.
type cachedMap struct {
	Key     string
	Graph   Graph
	Signals []byte
}

// sourceKey is the key of what a map at path is read from: the map, its signals file and
// each delta, by name, size and modification time, with the release and the format.
func sourceKey(path string) (string, bool) {
	h := sha256.New()
	fmt.Fprintf(h, "%s\x00%d\x00", GeneratedBy, FormatoAtual)
	// The binary itself, by size and time: two builds of the same release ("dev") may read
	// the map into different shapes, and gob fills a field it lacks with nothing, silently.
	if exe, err := os.Executable(); err == nil {
		if fi, err := os.Stat(exe); err == nil {
			fmt.Fprintf(h, "exe\x00%d\x00%d\x00", fi.Size(), fi.ModTime().UnixNano())
		}
	}
	stat := func(p string) bool {
		fi, err := os.Stat(p)
		if os.IsNotExist(err) {
			fmt.Fprintf(h, "%s\x00-\x00", filepath.Base(p))
			return true
		}
		if err != nil {
			return false
		}
		fmt.Fprintf(h, "%s\x00%d\x00%d\x00", filepath.Base(p), fi.Size(), fi.ModTime().UnixNano())
		return true
	}
	if !stat(path) || !stat(SignalsFileFor(path)) {
		return "", false
	}
	dir := SignalsDirFor(path)
	entries, err := os.ReadDir(dir)
	if err != nil && !os.IsNotExist(err) {
		return "", false
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".jsonl") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for _, n := range names {
		if !stat(filepath.Join(dir, n)) {
			return "", false
		}
	}
	return hex.EncodeToString(h.Sum(nil)), true
}

// loadCached is the map as read and its signals laid, from the cache when its key is the
// sources'; ok false when there is no such cache.
func loadCached(path, key string) (Graph, []byte, bool) {
	b, err := os.ReadFile(CacheFileFor(path))
	if err != nil {
		return Graph{}, nil, false
	}
	var c cachedMap
	if gob.NewDecoder(bytes.NewReader(b)).Decode(&c) != nil || c.Key != key {
		return Graph{}, nil, false
	}
	return c.Graph, c.Signals, true
}

// storeCached keeps the map as read and its signals laid, for the next read. A cache that
// cannot be written is no failure: the next read parses again.
func storeCached(path, key string, g Graph, signals []byte) {
	var buf bytes.Buffer
	if gob.NewEncoder(&buf).Encode(cachedMap{Key: key, Graph: g, Signals: signals}) != nil {
		return
	}
	file := CacheFileFor(path)
	if os.MkdirAll(filepath.Dir(file), 0o755) != nil {
		return
	}
	tmp, err := os.CreateTemp(filepath.Dir(file), ".map-*.gob")
	if err != nil {
		return
	}
	_, werr := tmp.Write(buf.Bytes())
	cerr := tmp.Close()
	if werr != nil || cerr != nil || os.Rename(tmp.Name(), file) != nil {
		_ = os.Remove(tmp.Name())
	}
}
