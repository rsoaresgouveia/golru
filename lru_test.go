package golru

import (
	"testing"
	"time"
)

func TestGetPut(t *testing.T) {
	c := New[string, int](2)
	c.Put("a", 1)
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Fatalf("Get(a) = (%d, %v), want (1, true)", v, ok)
	}
	if _, ok := c.Get("missing"); ok {
		t.Fatalf("Get(missing) = ok, want miss")
	}
}

func TestPutUpdatesExistingValue(t *testing.T) {
	c := New[string, int](2)
	c.Put("a", 1)
	c.Put("a", 2)
	if v, _ := c.Get("a"); v != 2 {
		t.Fatalf("Get(a) = %d, want 2", v)
	}
	if c.Len() != 1 {
		t.Fatalf("Len = %d, want 1", c.Len())
	}
}

func TestEvictsLeastRecentlyUsed(t *testing.T) {
	c := New[string, int](2)
	c.Put("a", 1)
	c.Put("b", 2)
	// Touch "a" so "b" becomes the least-recently-used entry.
	c.Get("a")
	c.Put("c", 3) // over capacity: evicts "b"
	if _, ok := c.Get("b"); ok {
		t.Fatalf("expected b to be evicted")
	}
	if _, ok := c.Get("a"); !ok {
		t.Fatalf("expected a to survive")
	}
	if _, ok := c.Get("c"); !ok {
		t.Fatalf("expected c to be present")
	}
}

func TestLen(t *testing.T) {
	c := New[int, int](3)
	if c.Len() != 0 {
		t.Fatalf("Len = %d, want 0", c.Len())
	}
	c.Put(1, 1)
	c.Put(2, 2)
	if c.Len() != 2 {
		t.Fatalf("Len = %d, want 2", c.Len())
	}
}

func TestRemove(t *testing.T) {
	c := New[string, int](2)
	c.Put("a", 1)
	if !c.Remove("a") {
		t.Fatalf("Remove(a) = false, want true")
	}
	if c.Remove("a") {
		t.Fatalf("Remove(a) a second time = true, want false")
	}
	if _, ok := c.Get("a"); ok {
		t.Fatalf("a still present after Remove")
	}
}

func TestPurge(t *testing.T) {
	c := New[int, int](3)
	c.Put(1, 1)
	c.Put(2, 2)
	c.Purge()
	if c.Len() != 0 {
		t.Fatalf("Len after Purge = %d, want 0", c.Len())
	}
	if _, ok := c.Get(1); ok {
		t.Fatalf("entry survived Purge")
	}
}

func TestZeroCapacityStoresNothing(t *testing.T) {
	c := New[string, int](0)
	c.Put("a", 1)
	if c.Len() != 0 {
		t.Fatalf("Len = %d, want 0 for a zero-capacity cache", c.Len())
	}
	if _, ok := c.Get("a"); ok {
		t.Fatalf("zero-capacity cache returned a value")
	}
}

// manualClock is a deterministic, movable time source for TTL tests.
type manualClock struct{ now time.Time }

func (m *manualClock) Now() time.Time         { return m.now }
func (m *manualClock) Advance(d time.Duration) { m.now = m.now.Add(d) }

func TestTTLValueLiveBeforeExpiry(t *testing.T) {
	clk := &manualClock{now: time.Unix(0, 0)}
	c := New[string, int](2, WithTTL(time.Minute), WithClock(clk.Now))
	c.Put("a", 1)
	clk.Advance(30 * time.Second)
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Fatalf("Get(a) before expiry = (%d, %v), want (1, true)", v, ok)
	}
}

func TestTTLExpiresEntry(t *testing.T) {
	// Regression: v0.1.0 returned expired entries because Get never checked TTL.
	clk := &manualClock{now: time.Unix(0, 0)}
	c := New[string, int](2, WithTTL(time.Minute), WithClock(clk.Now))
	c.Put("a", 1)
	clk.Advance(2 * time.Minute)
	if _, ok := c.Get("a"); ok {
		t.Fatalf("Get(a) after expiry = ok, want miss")
	}
	if c.Len() != 0 {
		t.Fatalf("expired entry not evicted lazily: Len = %d, want 0", c.Len())
	}
}

func TestContains(t *testing.T) {
	c := New[string, int](2)
	c.Put("a", 1)
	if !c.Contains("a") {
		t.Fatalf("Contains(a) = false, want true")
	}
	if c.Contains("b") {
		t.Fatalf("Contains(b) = true, want false")
	}
}

func TestKeysMostRecentFirst(t *testing.T) {
	c := New[string, int](3)
	c.Put("a", 1)
	c.Put("b", 2)
	c.Put("c", 3)
	c.Get("a") // promote "a" to the front
	got := c.Keys()
	want := []string{"a", "c", "b"}
	if len(got) != len(want) {
		t.Fatalf("Keys() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Keys() = %v, want %v", got, want)
		}
	}
}
