package scheduler

import "os-scheduler/process"

type Scheduler interface {
	AddProcess(p *process.Process)
	Run() []*process.Process
	ContextSwitches() int
}
