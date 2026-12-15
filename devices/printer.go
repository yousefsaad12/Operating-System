package devices

import (
	"fmt"
	"time"
)

type Printer struct {
	name    string
	latency time.Duration
}

func NewPrinter(name string, latency time.Duration) *Printer {
	return &Printer{
		name:    name,
		latency: latency,
	}
}

func (p *Printer) Write(data string) {
	time.Sleep(p.latency)
	fmt.Printf("[Printer %s] printed %q (latency: %v)\n", p.name, data, p.latency)
}
