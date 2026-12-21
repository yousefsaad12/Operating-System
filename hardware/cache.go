package hardware

type CacheSystem struct {
	cores      []*Core
	mainMemory *MainMemory
	coherence  bool
}

func NewCacheSystem(numCores int, coreCapacity int, mainMemorySize int, coherence bool) *CacheSystem {

	return &CacheSystem{
		cores:      createCores(numCores, coreCapacity),
		mainMemory: NewMainMemory(mainMemorySize),
		coherence:  coherence,
	}
}

func createCores(numCores int, coreCapacity int) []*Core {
	cores := make([]*Core, numCores)
	for i := 0; i < numCores; i++ {
		cores[i] = NewCore(i, coreCapacity)
	}
	return cores
}

func (cs *CacheSystem) ReadVar(coreID int, varName string) (int, bool) {
	if coreID < 0 || coreID >= len(cs.cores) {
		return -1, false
	}

	if value, exists := cs.cores[coreID].ReadVar(varName); exists {
		return value, true
	}

	if value, exists := cs.mainMemory.ReadVar(varName); exists {
		cs.cores[coreID].WriteVar(varName, value)
		return value, true
	}

	return -1, false
}

func (cs *CacheSystem) WriteVar(coreID int, varName string, value int) {
	if coreID < 0 || coreID >= len(cs.cores) {
		return
	}

	cs.mainMemory.WriteVar(varName, value)
	cs.cores[coreID].WriteVar(varName, value)

	if cs.coherence {
		for i, core := range cs.cores {
			if i != coreID {
				core.Invalidate(varName)
			}
		}
	}

}
