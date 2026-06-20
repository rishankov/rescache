package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// ErrNotFound reports a lookup for a key with no live entry.
var ErrNotFound = errors.New("cache: key not found")

// Entry holds one cached response body plus its lifetime bounds.
type Entry struct {
	Key     string    `json:"key"`
	Digest  string    `json:"digest"`
	Body    string    `json:"body"`
	Stored  time.Time `json:"stored"`
	Expires time.Time `json:"expires"`
}

// Live reports whether the entry is still inside its TTL window.
func (e Entry) Live(now time.Time) bool {
	return now.Before(e.Expires)
}

// Cache is a directory backed map of request digests to response bodies.
type Cache struct {
	mu      sync.Mutex
	dir     string
	ttl     time.Duration
	now     func() time.Time
	entries map[string]Entry
}

// Digest derives a short stable hex digest for a request key.
func Digest(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:8])
}

// Open loads the cache index from dir, creating the directory if needed.
func Open(dir string, ttl time.Duration) (*Cache, error) {
	if ttl <= 0 {
		return nil, fmt.Errorf("ttl must be positive, got %s", ttl)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	c := &Cache{dir: dir, ttl: ttl, now: time.Now, entries: map[string]Entry{}}
	if err := c.load(); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *Cache) indexPath() string {
	return filepath.Join(c.dir, "index.json")
}

func (c *Cache) load() error {
	raw, err := os.ReadFile(c.indexPath())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var stored []Entry
	if err := json.Unmarshal(raw, &stored); err != nil {
		return err
	}
	now := c.now()
	for _, e := range stored {
		if e.Live(now) {
			c.entries[e.Digest] = e
		}
	}
	return nil
}

func (c *Cache) save() error {
	raw, err := json.MarshalIndent(c.sorted(), "", "  ")
	if err != nil {
		return err
	}
	tmp := c.indexPath() + ".tmp"
	if err := os.WriteFile(tmp, append(raw, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, c.indexPath())
}

func (c *Cache) sorted() []Entry {
	list := make([]Entry, 0, len(c.entries))
	for _, e := range c.entries {
		list = append(list, e)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Key < list[j].Key })
	return list
}

// Prune drops expired entries and reports how many were removed.
func (c *Cache) Prune() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	dropped := 0
	for d, e := range c.entries {
		if !e.Live(now) {
			delete(c.entries, d)
			dropped++
		}
	}
	return dropped
}

// Put stores body under key and refreshes the expiry window.
func (c *Cache) Put(key, body string) (Entry, error) {
	if key == "" {
		return Entry{}, errors.New("key must not be empty")
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	e := Entry{Key: key, Digest: Digest(key), Body: body, Stored: now, Expires: now.Add(c.ttl)}
	c.entries[e.Digest] = e
	return e, c.save()
}

// Get returns the live entry for key or ErrNotFound.
func (c *Cache) Get(key string) (Entry, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	d := Digest(key)
	e, ok := c.entries[d]
	if !ok || !e.Live(c.now()) {
		delete(c.entries, d)
		return Entry{}, ErrNotFound
	}
	return e, nil
}

// List returns the live entries ordered by request key.
func (c *Cache) List() []Entry {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.now()
	live := make([]Entry, 0, len(c.entries))
	for _, e := range c.entries {
		if e.Live(now) {
			live = append(live, e)
		}
	}
	sort.Slice(live, func(i, j int) bool { return live[i].Key < live[j].Key })
	return live
}

// Purge removes every entry and rewrites the index.
func (c *Cache) Purge() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries = map[string]Entry{}
	return c.save()
}
