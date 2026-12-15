package process

import (
	"fmt"
	"time"
)

type State string

const (
	StateReady    State = "READY"
	StateRunning  State = "RUNNING"
	StateBlocked  State = "BLOCKED"
	StateFinished State = "FINISHED"
)

var validTransitions = map[State]map[State]bool{
	StateReady: {
		StateRunning: true,
	},
	StateRunning: {
		StateReady:    true,
		StateBlocked:  true,
		StateFinished: true,
	},
	StateBlocked: {
		StateReady: true,
	},
}

type Process struct {
	pid           int
	program       string
	state         State
	name          string
	totalTime     time.Duration
	remainingTime time.Duration
	startTime     time.Duration
	finishTime    time.Duration
	started       bool
}

func NewProcess(name string, totalTime time.Duration) *Process {
	return &Process{
		program:       name,
		name:          name,
		state:         StateReady,
		totalTime:     totalTime,
		remainingTime: totalTime,
	}
}

func (p *Process) Name() string {
	return p.name
}

func (p *Process) PID() int            { return p.pid }
func (p *Process) ProgramName() string { return p.program }
func (p *Process) State() State        { return p.state }

func (p *Process) TotalTime() time.Duration {
	return p.totalTime
}

func (p *Process) RemainingTime() time.Duration {
	return p.remainingTime
}

func (p *Process) GetStartTime() time.Duration {
	return p.startTime
}

func (p *Process) GetFinishTime() time.Duration {
	return p.finishTime
}

func (p *Process) SetFinishTime(t time.Duration) {
	p.finishTime = t
}

func (p *Process) Start(currentTime time.Duration) {
	if !p.started {
		p.startTime = currentTime
		p.started = true
	}
}

func (p *Process) ExecutionTime(duration time.Duration) time.Duration {
	return max(0, min(duration, p.remainingTime))
}

func (p *Process) Execute(duration time.Duration) {
	ran := p.ExecutionTime(duration)
	p.remainingTime -= ran
}

func (p *Process) IsFinish() bool {
	return p.remainingTime == 0
}

func (p *Process) PrintState() {
	fmt.Printf("Process %-4s | Total: %-4v | Remaining: %-4v | Start: %-4v | Finish: %v\n",
		p.name, p.totalTime, p.remainingTime, p.startTime, p.finishTime)
}

func (p *Process) SetState(next State) error {

	if !validTransitions[p.state][next] {
		return fmt.Errorf("invalid state transition: %s -> %s", p.state, next)
	}

	p.state = next
	return nil
}
