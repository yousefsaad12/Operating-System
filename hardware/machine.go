package hardware

import (
	"errors"
	"fmt"
	"os-scheduler/devices"
	"sync"
)

type Machine struct {
	mu                 sync.Mutex
	totalCpuCores      int
	usedCpuCores       int
	totalMemoryMb      int
	usedMemoryMb       int
	totalStorageBlocks int
	usedStorageBlocks  int
	devices            []devices.Device
}

func NewMachine(c, m, s int, d []devices.Device) *Machine {
	return &Machine{
		totalCpuCores:      c,
		usedCpuCores:       0,
		totalMemoryMb:      m,
		usedMemoryMb:       0,
		totalStorageBlocks: s,
		usedStorageBlocks:  0,
		devices:            d,
	}
}

func (m *Machine) Alloc(cores, memory, storage int) error {

	m.mu.Lock()
	defer m.mu.Unlock()

	if cores < 0 || memory < 0 || storage < 0 {
		return errors.New("allocation values cannot be negative")
	}
	if cores == 0 && memory == 0 && storage == 0 {
		return errors.New("must allocate at least one resource")
	}
	if m.totalCpuCores-m.usedCpuCores < cores || m.totalMemoryMb-m.usedMemoryMb < memory || m.totalStorageBlocks-m.usedStorageBlocks < storage {

		return errors.New("allocation values cannot exceed our resources")
	}

	m.usedCpuCores += cores
	m.usedMemoryMb += memory
	m.usedStorageBlocks += storage

	return nil
}

func (m *Machine) Release(cores, memory, storage int) error {

	m.mu.Lock()
	defer m.mu.Unlock()

	if cores < 0 && memory < 0 && storage < 0 {

		return errors.New("release values cannot be negative")
	}
	if cores == 0 && memory == 0 && storage == 0 {
		return errors.New("must release at least one resource")
	}

	if cores > m.usedCpuCores || memory > m.usedMemoryMb || storage > m.usedStorageBlocks {
		return errors.New("cannot release more resources than currently used")
	}

	m.usedCpuCores -= cores
	m.usedMemoryMb -= memory
	m.usedStorageBlocks -= storage

	return nil
}

func (m *Machine) PrintStatus() {
	m.mu.Lock()
	defer m.mu.Unlock()

	fmt.Println("=== Machine Resource Status ===")
	fmt.Printf("  %-8s | Total: %-6d | Used: %-6d | Free: %d\n",
		"Cores", m.totalCpuCores, m.usedCpuCores, m.totalCpuCores-m.usedCpuCores)
	fmt.Printf("  %-8s | Total: %-4d MB | Used: %-4d MB | Free: %d MB\n",
		"Memory", m.totalMemoryMb, m.usedMemoryMb, m.totalMemoryMb-m.usedMemoryMb)
	fmt.Printf("  %-8s | Total: %-6d | Used: %-6d | Free: %d\n",
		"Storage", m.totalStorageBlocks, m.usedStorageBlocks, m.totalStorageBlocks-m.usedStorageBlocks)
	fmt.Printf("  %-8s | Attached: %d\n", "Devices", len(m.devices))
}
