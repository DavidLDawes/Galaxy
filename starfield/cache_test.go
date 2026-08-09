package starfield

import "testing"

func TestLRUCacheEvictsLeastRecentlyUsed(t *testing.T) {
	c := newLRUCache(2)

	keyA := sectorCacheKey{sector: Sector{X: 1}, zoomIndex: 0}
	keyB := sectorCacheKey{sector: Sector{X: 2}, zoomIndex: 0}
	keyC := sectorCacheKey{sector: Sector{X: 3}, zoomIndex: 0}

	c.put(keyA, []Star{{Class: "A"}})
	c.put(keyB, []Star{{Class: "B"}})

	// Touch A so B becomes the least recently used entry.
	if _, ok := c.get(keyA); !ok {
		t.Fatalf("expected keyA to be present before eviction")
	}

	c.put(keyC, []Star{{Class: "C"}})

	if _, ok := c.get(keyB); ok {
		t.Errorf("keyB should have been evicted as least recently used, but is still present")
	}
	if _, ok := c.get(keyA); !ok {
		t.Errorf("keyA should still be present (recently touched)")
	}
	if _, ok := c.get(keyC); !ok {
		t.Errorf("keyC should still be present (just inserted)")
	}
	if got := c.len(); got != 2 {
		t.Errorf("cache len = %d, want 2 (capacity)", got)
	}
}

func TestLRUCachePutOverwritesExistingKey(t *testing.T) {
	c := newLRUCache(4)
	key := sectorCacheKey{sector: Sector{X: 5}, zoomIndex: 1}

	c.put(key, []Star{{Class: "old"}})
	c.put(key, []Star{{Class: "new"}})

	stars, ok := c.get(key)
	if !ok {
		t.Fatalf("expected key to be present")
	}
	if len(stars) != 1 || stars[0].Class != "new" {
		t.Errorf("got %+v, want a single star with Class \"new\"", stars)
	}
	if got := c.len(); got != 1 {
		t.Errorf("cache len = %d, want 1 (overwrite, not a new entry)", got)
	}
}
