package process

import (
	"os-scheduler/program"
	"sync"
)

type ProcessTable struct {
	id        int
	processes map[int]*Process
}

var (
	instance *ProcessTable
	once     sync.Once
)

func GetProcessTable() *ProcessTable {
	once.Do(func() {
		instance = &ProcessTable{
			id:        0,
			processes: make(map[int]*Process),
		}
	})
	return instance
}

func (pT *ProcessTable) addNewProcess(p *Process) {
	p.pid = pT.id
	pT.processes[pT.id] = p
	pT.id++

}

func (pt *ProcessTable) Spawn(prog program.Program) *Process {

	p := NewProcess(prog.Name(), prog.TotalExecutionTime())
	pt.addNewProcess(p)

	return p
}

func (pt *ProcessTable) Get(pid int) *Process {
	return pt.processes[pid]
}

func (pt *ProcessTable) All() map[int]*Process {

	return pt.processes
}
