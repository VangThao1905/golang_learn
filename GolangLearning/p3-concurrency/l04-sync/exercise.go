package syncs

// SafeCounter an toàn đa luồng, đếm theo key.
type SafeCounter struct{}

func (c *SafeCounter) Inc(key string)     { panic("TODO") }
func (c *SafeCounter) Get(key string) int { panic("TODO") }

// Cache dùng RWMutex: nhiều reader, một writer.
type Cache struct{}

func NewCache() *Cache                       { panic("TODO") }
func (c *Cache) Set(k, v string)             { panic("TODO") }
func (c *Cache) Get(k string) (string, bool) { panic("TODO") }
