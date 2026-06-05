package cache

import (
	"testing"
	"time"
)

func TestCacheWithoutTTL(t *testing.T) {
	c := NewCache[string, int]()

	if value, ok := c.GetCachedValue("missing"); ok || value != 0 {
		t.Fatalf("expected missing key to be absent, got ok=%v value=%d", ok, value)
	}

	inserted := c.AddIfNotPresent("a", 1)
	if inserted != 1 {
		t.Fatalf("expected inserted value to be 1, got %d", inserted)
	}

	value, ok := c.GetCachedValue("a")
	if !ok || value != 1 {
		t.Fatalf("expected cached value 1, got ok=%v value=%d", ok, value)
	}

	t.Cleanup(func() {
		_ = c.Close()
	})
}

func TestCacheWithDefaultTTL(t *testing.T) {
	c := NewCacheWithTTL[string, int](25 * time.Millisecond)

	value := c.CreateIfNotPresent("a", func() int { return 2 })
	if value != 2 {
		t.Fatalf("expected inserted value to be 2, got %d", value)
	}

	if _, ok := c.GetCachedValue("a"); !ok {
		t.Fatalf("expected key to exist immediately after insert")
	}

	time.Sleep(40 * time.Millisecond)
	if _, ok := c.GetCachedValue("a"); ok {
		t.Fatalf("expected key to expire after TTL")
	}

	t.Cleanup(func() {
		_ = c.Close()
	})
}

func TestCacheWithPerItemTTL(t *testing.T) {
	c := NewCacheWithTTL[string, int](150 * time.Millisecond)

	c.AddIfNotPresentWithTTL("short", 1, 25*time.Millisecond)
	c.AddIfNotPresent("default", 2)

	time.Sleep(50 * time.Millisecond)
	if _, ok := c.GetCachedValue("short"); ok {
		t.Fatalf("expected short TTL entry to expire")
	}

	if value, ok := c.GetCachedValue("default"); !ok || value != 2 {
		t.Fatalf("expected default TTL entry to remain, got ok=%v value=%d", ok, value)
	}

	time.Sleep(120 * time.Millisecond)
	if _, ok := c.GetCachedValue("default"); ok {
		t.Fatalf("expected default TTL entry to expire after default TTL")
	}

	t.Cleanup(func() {
		_ = c.Close()
	})
}

func TestCreateIfNotPresentWithTTL(t *testing.T) {
	c := NewCache[string, int]()
	called := 0

	value := c.CreateIfNotPresentWithTTL("key", 20*time.Millisecond, func() int {
		called++
		return 3
	})

	if value != 3 {
		t.Fatalf("expected value 3, got %d", value)
	}

	if called != 1 {
		t.Fatalf("expected function to be called once, got %d", called)
	}

	value = c.CreateIfNotPresentWithTTL("key", 20*time.Millisecond, func() int {
		called++
		return 4
	})

	if value != 3 {
		t.Fatalf("expected cached value to remain 3, got %d", value)
	}

	time.Sleep(35 * time.Millisecond)
	if _, ok := c.GetCachedValue("key"); ok {
		t.Fatalf("expected key to expire after per-item TTL")
	}

	t.Cleanup(func() {
		_ = c.Close()
	})
}
func TestSet(t *testing.T) {
	c := NewCacheWithTTL[string, int](50 * time.Millisecond)
	t.Cleanup(func() { _ = c.Close() })

	c.Set("a", 1)
	value, ok := c.GetCachedValue("a")
	if !ok || value != 1 {
		t.Fatalf("expected 1, got ok=%v value=%d", ok, value)
	}

	// Overwrite resets the TTL.
	time.Sleep(30 * time.Millisecond)
	c.Set("a", 2)

	value, ok = c.GetCachedValue("a")
	if !ok || value != 2 {
		t.Fatalf("expected 2 after overwrite, got ok=%v value=%d", ok, value)
	}

	// The TTL was reset by Set, so after another 30ms (60ms total) the
	// entry should still be alive (TTL is 50ms from the second Set).
	time.Sleep(30 * time.Millisecond)
	if _, ok := c.GetCachedValue("a"); !ok {
		t.Fatalf("expected key to survive after TTL reset")
	}

	// After the full TTL from the last Set it should expire.
	time.Sleep(30 * time.Millisecond)
	if _, ok := c.GetCachedValue("a"); ok {
		t.Fatalf("expected key to expire after TTL")
	}
}
