package hardware

type Core struct {
	id               int
	capacity         int
	l1Cache          map[string]int
	coherencyEnabled bool
}

func NewCore(id int, capacity int, coherencyEnabled bool) *Core {
	return &Core{
		id:               id,
		capacity:         capacity,
		l1Cache:          make(map[string]int),
		coherencyEnabled: coherencyEnabled,
	}
}

func (c *Core) GetID() int {
	return c.id
}

func (c *Core) GetCapacity() int {
	return c.capacity
}

func (c *Core) GetL1Cache() map[string]int {
	return c.l1Cache
}

func (c *Core) IsCoherencyEnabled() bool {
	return c.coherencyEnabled
}

func (c *Core) SetCoherencyEnabled(enabled bool) {
	c.coherencyEnabled = enabled
}

func (c *Core) ReadVar(varName string) (int, bool) {
	if value, exists := c.l1Cache[varName]; exists {
		return value, true
	}

	return -1, false
}

func (c *Core) WriteVar(varName string, value int) {
	_, exists := c.l1Cache[varName]
	if len(c.l1Cache) < c.capacity || exists {
		c.l1Cache[varName] = value
	}
}

func (c *Core) Invalidate(varName string) {
	delete(c.l1Cache, varName)
}
