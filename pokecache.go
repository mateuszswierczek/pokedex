package pokecache

type cache struct{
	cache map[string][]byte
}

func (c cache) NewCache() {
	c.cache = make(map[string][]byte, 0)
}

func (c cache) Add(key string, val []byte) {
	c.cache[key] = val
}

func (c cache) Get(key string) ([]byte, bool) {
	val, err = c.cache[key]
	if err != nil{
		return nil, false
	}
	return val, true
}