package devices

import (
	"fmt"
	"time"
)

type Disk struct {
	name    string
	latency time.Duration
}

func NewDisk(name string, latency time.Duration) *Disk {
	return &Disk{
		name:    name,
		latency: latency,
	}
}

func (d *Disk) Write(data string) {
	time.Sleep(d.latency)
	fmt.Printf("[Disk %s] wrote %q (latency: %v)\n", d.name, data, d.latency)
}
