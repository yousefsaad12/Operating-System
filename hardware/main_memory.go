package hardware

type MainMemory struct {
	storage map[string]int
	size    int
}

func NewMainMemory(size int) *MainMemory {
	return &MainMemory{
		storage: make(map[string]int),
		size:    size,
	}
}

func (m *MainMemory) ReadVar(varName string) (int, bool) {
	if value, exists := m.storage[varName]; exists {
		return value, true
	}
	return -1, false
}

func (m *MainMemory) WriteVar(varName string, value int) {
	_, exists := m.storage[varName]
	if len(m.storage) < m.size || exists {
		m.storage[varName] = value
	}
}

func (m *MainMemory) Invalidate(varName string) {
	delete(m.storage, varName)
}
