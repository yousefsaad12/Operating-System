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
	if len(m.storage) < m.size {
		m.storage[varName] = value
	}
}
