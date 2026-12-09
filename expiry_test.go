package main

import (
	"errors"
	"testing"
	"time"
)

func TestGetAfterExpiry(t *testing.T) {
	c := newTestCache(t, 30*time.Second)
	base := c.now()
	if _, err := c.Put("GET /v1/items", `{"ok":true}`); err != nil {
		t.Fatalf("put: %v", err)
	}
	c.now = func() time.Time { return base.Add(31 * time.Second) }
	if _, err := c.Get("GET /v1/items"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}

func TestPruneCountsExpired(t *testing.T) {
	c := newTestCache(t, time.Minute)
	base := c.now()
	if _, err := c.Put("a", "1"); err != nil {
		t.Fatalf("put a: %v", err)
	}
	if _, err := c.Put("b", "2"); err != nil {
		t.Fatalf("put b: %v", err)
	}
	c.now = func() time.Time { return base.Add(2 * time.Minute) }
	if got := c.Prune(); got != 2 {
		t.Fatalf("want 2 pruned, got %d", got)
	}
}
