package hardware

import "testing"

func TestCacheCoherenceDisabled_StaleRead(t *testing.T) {
	cs := NewCacheSystem(2, 4, 16, false)
	cs.mainMemory.WriteVar("x", 1)

	// Core 0 and Core 1 both read x = 1 into their L1 caches.
	if val, ok := cs.ReadVar(0, "x"); !ok || val != 1 {
		t.Fatalf("Core 0 initial read: got (%d, %v), want (1, true)", val, ok)
	}
	if val, ok := cs.ReadVar(1, "x"); !ok || val != 1 {
		t.Fatalf("Core 1 initial read: got (%d, %v), want (1, true)", val, ok)
	}

	// Core 0 writes x = 99.
	cs.WriteVar(0, "x", 99)

	// With coherence disabled, Core 1 still reads the stale cached value 1.
	if val, ok := cs.ReadVar(1, "x"); !ok || val != 1 {
		t.Fatalf("Core 1 read with coherence off: got (%d, %v), want stale (1, true)", val, ok)
	}
}

func TestCacheCoherenceEnabled_FreshReadAfterInvalidation(t *testing.T) {
	cs := NewCacheSystem(2, 4, 16, true)
	cs.mainMemory.WriteVar("x", 1)

	// Core 0 and Core 1 both read x = 1 into their L1 caches.
	if val, ok := cs.ReadVar(0, "x"); !ok || val != 1 {
		t.Fatalf("Core 0 initial read: got (%d, %v), want (1, true)", val, ok)
	}
	if val, ok := cs.ReadVar(1, "x"); !ok || val != 1 {
		t.Fatalf("Core 1 initial read: got (%d, %v), want (1, true)", val, ok)
	}

	// Core 0 writes x = 99, invalidating Core 1's L1 cache entry.
	cs.WriteVar(0, "x", 99)

	// With coherence enabled, Core 1 misses L1 and fetches fresh 99 from MainMemory.
	if val, ok := cs.ReadVar(1, "x"); !ok || val != 99 {
		t.Fatalf("Core 1 read with coherence on: got (%d, %v), want fresh (99, true)", val, ok)
	}
}
