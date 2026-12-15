package scheduler

import (
	"fmt"
	"os-scheduler/process"
	"time"
)

type Metrics struct {
	AvgResponseTime   time.Duration
	AvgTurnaroundTime time.Duration
}

// ComputeMetrics calculates average response and turnaround times for completed processes
// (assuming all processes arrive at t = 0).
func ComputeMetrics(processes []*process.Process) Metrics {
	if len(processes) == 0 {
		return Metrics{}
	}

	var totalResponse, totalTurnaround time.Duration
	for _, p := range processes {
		totalResponse += p.GetStartTime()
		totalTurnaround += p.GetFinishTime()
	}

	n := time.Duration(len(processes))
	return Metrics{
		AvgResponseTime:   totalResponse / n,
		AvgTurnaroundTime: totalTurnaround / n,
	}
}

// PrintMetrics prints per-process and average scheduling metrics for any runner.
func PrintMetrics(title string, processes []*process.Process) {
	fmt.Printf("--- %s ---\n", title)
	if len(processes) == 0 {
		fmt.Println("No processes to report.")
		return
	}

	for _, p := range processes {
		fmt.Printf("  %-4s | Response: %-6v | Turnaround: %v\n",
			p.Name(), p.GetStartTime(), p.GetFinishTime())
	}

	m := ComputeMetrics(processes)
	fmt.Printf("  AVG  | Response: %-6v | Turnaround: %v\n",
		m.AvgResponseTime.Round(time.Millisecond),
		m.AvgTurnaroundTime.Round(time.Millisecond))
}
