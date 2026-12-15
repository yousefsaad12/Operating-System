package scheduler

import (
	"os-scheduler/process"
	"time"
)

type RoundRobinScheduler struct {
	queue           []*process.Process
	currentTime     time.Duration
	slice           time.Duration
	contextSwitches int
}

func NewRoundRobinScheduler(slice time.Duration) *RoundRobinScheduler {
	return &RoundRobinScheduler{
		queue:           []*process.Process{},
		currentTime:     0,
		slice:           slice,
		contextSwitches: 0,
	}
}

func (r *RoundRobinScheduler) AddProcess(p *process.Process) {
	r.queue = append(r.queue, p)
}

func (r *RoundRobinScheduler) Run() []*process.Process {
	if r.slice <= 0 {
		return nil
	}

	completed := make([]*process.Process, 0, len(r.queue))
	id := -1
	for len(r.queue) > 0 {
		p := r.queue[0]
		r.queue[0] = nil
		r.queue = r.queue[1:]
		p.SetState(process.StateRunning)
		p.Start(r.currentTime)
		ran := p.ExecutionTime(r.slice)
		p.Execute(ran)
		r.currentTime += ran

		if id != -1 && id != p.PID() {
			r.contextSwitches++
		}
		if !p.IsFinish() {
			p.SetState(process.StateReady)
			r.queue = append(r.queue, p)
		} else {
			p.SetState(process.StateFinished)
			p.SetFinishTime(r.currentTime)
			completed = append(completed, p)
		}
		id = p.PID()
	}

	return completed
}

func (r *RoundRobinScheduler) ContextSwitches() int {
	return r.contextSwitches
}
