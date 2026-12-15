package pokecache


type Cache struct {
	cache map[string][]byte
}

func (c *Cache) Add(key string, val []byte) {
	c.cache[key] = val
}

func (c Cache) Get(key string) ([]byte, bool) {
	if val, exists := c.cache[key]; exists {
		return val, exists
	}
	return nil, false
}


func NewCache() Cache {
	return Cache{ cache: map[string][]byte{} }
}
