package main

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"
)

func newTestCache(t *testing.T, ttl time.Duration) *Cache {
	t.Helper()
	c, err := Open(t.TempDir(), ttl)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	stamp := time.Date(2024, 3, 1, 12, 0, 0, 0, time.UTC)
	c.now = func() time.Time { return stamp }
	return c
}

func TestPutGetRoundTrip(t *testing.T) {
	c := newTestCache(t, time.Minute)
	entry, err := c.Put("GET /v1/items", `{"items":[]}`)
	if err != nil {
		t.Fatalf("put: %v", err)
	}
	if want := Digest("GET /v1/items"); entry.Digest != want {
		t.Fatalf("digest = %q, want %q", entry.Digest, want)
	}
	got, err := c.Get("GET /v1/items")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Body != `{"items":[]}` {
		t.Fatalf("body = %q", got.Body)
	}
}

func TestIndexSurvivesReopen(t *testing.T) {
	dir := t.TempDir()
	first, err := Open(dir, time.Minute)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if _, err := first.Put("GET /health", `{"up":true}`); err != nil {
		t.Fatalf("put: %v", err)
	}
	second, err := Open(dir, time.Minute)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if _, err := second.Get("GET /health"); err != nil {
		t.Fatalf("get after reopen: %v", err)
	}
}

func TestCLIPutGet(t *testing.T) {
	dir := t.TempDir()
	var out bytes.Buffer
	if err := run([]string{"--dir", dir, "--ttl", "5m", "put", "GET /v1/items"}, strings.NewReader(`{"n":1}`), &out); err != nil {
		t.Fatalf("put: %v", err)
	}
	out.Reset()
	if err := run([]string{"--dir", dir, "--ttl", "5m", "get", "GET /v1/items"}, strings.NewReader(""), &out); err != nil {
		t.Fatalf("get: %v", err)
	}
	if !strings.Contains(out.String(), `{"n":1}`) {
		t.Fatalf("stdout = %q", out.String())
	}
}

func TestEmptyKeyRejected(t *testing.T) {
	c := newTestCache(t, time.Minute)
	if _, err := c.Put("", "x"); err == nil {
		t.Fatal("expected error for empty key")
	}
}

func TestGetMissing(t *testing.T) {
	c := newTestCache(t, time.Minute)
	if _, err := c.Get("nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
