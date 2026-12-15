package program

import "time"

type Program struct {
	name               string
	totalExecutionTime time.Duration
}

func NewProgram(name string, totalTime time.Duration) Program {
	return Program{
		name:               name,
		totalExecutionTime: totalTime,
	}
}

func (p Program) Name() string                      { return p.name }
func (p Program) TotalExecutionTime() time.Duration { return p.totalExecutionTime }
