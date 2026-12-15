package scheduler

import (
	"os-scheduler/process"
	"time"
)

type CooperativeScheduler struct {
	processes       []*process.Process
	currentTime     time.Duration
	contextSwitches int
}

func NewCooperativeScheduler() *CooperativeScheduler {
	return &CooperativeScheduler{
		processes:       []*process.Process{},
		currentTime:     0,
		contextSwitches: 0,
	}
}

func (cs *CooperativeScheduler) AddProcess(p *process.Process) {
	cs.processes = append(cs.processes, p)
}

func (cs *CooperativeScheduler) Run() []*process.Process {
	completed := make([]*process.Process, 0, len(cs.processes))

	for _, p := range cs.processes {

		p.Start(cs.currentTime)
		duration := p.RemainingTime()
		p.SetState(process.StateRunning)
		p.Execute(duration)
		cs.currentTime += duration
		p.SetState(process.StateFinished)
		p.SetFinishTime(cs.currentTime)
		completed = append(completed, p)
	}
	cs.contextSwitches = max(0, len(cs.processes)-1)
	return completed
}

func (cs *CooperativeScheduler) ContextSwitches() int {
	return cs.contextSwitches
}
