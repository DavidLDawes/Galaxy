package starfield

import (
	"container/list"
	"sync"
)

// sectorCacheCapacity bounds memory use. At maximum zoom (800 ly) a view
// can span up to 9 sectors per axis (729 total); this leaves headroom so
// panning at max zoom doesn't immediately evict sectors still on screen.
const sectorCacheCapacity = 4096

type sectorCacheKey struct {
	sector    Sector
	zoomIndex uint32
}

type sectorCacheEntry struct {
	key   sectorCacheKey
	stars []Star
}

// lruCache is a fixed-capacity, least-recently-used cache of generated
// sector contents, keyed by (sector, zoomIndex) since zoomIndex controls
// how many star classes a sector generates. Generation is deterministic
// per key (see getHash), so this cache only ever affects performance, not
// results: without it, panning the view would re-run full random-number
// generation for every visible sector on every frame, even sectors that
// haven't left the view.
type lruCache struct {
	mu       sync.Mutex
	capacity int
	items    map[sectorCacheKey]*list.Element
	order    *list.List
}

func newLRUCache(capacity int) *lruCache {
	return &lruCache{
		capacity: capacity,
		items:    make(map[sectorCacheKey]*list.Element, capacity),
		order:    list.New(),
	}
}

func (c *lruCache) get(key sectorCacheKey) ([]Star, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	elem, ok := c.items[key]
	if !ok {
		return nil, false
	}
	c.order.MoveToFront(elem)

	return elem.Value.(*sectorCacheEntry).stars, true
}

func (c *lruCache) put(key sectorCacheKey, stars []Star) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if elem, ok := c.items[key]; ok {
		elem.Value.(*sectorCacheEntry).stars = stars
		c.order.MoveToFront(elem)
		return
	}

	c.items[key] = c.order.PushFront(&sectorCacheEntry{key: key, stars: stars})

	if c.order.Len() > c.capacity {
		oldest := c.order.Back()
		if oldest != nil {
			c.order.Remove(oldest)
			delete(c.items, oldest.Value.(*sectorCacheEntry).key)
		}
	}
}

func (c *lruCache) len() int {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.order.Len()
}

var cache = newLRUCache(sectorCacheCapacity)
