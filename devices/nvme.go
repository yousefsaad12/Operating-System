package devices

import (
	"fmt"
	"time"
)

type NVMeDevice struct {
	name           string
	timeToShutdown time.Duration
	done           chan struct{}
	deps           []*NVMeDevice
}

func NewNVMeDevice(name string, timeToShutdown time.Duration) *NVMeDevice {
	return &NVMeDevice{
		name:           name,
		timeToShutdown: timeToShutdown,
		done:           make(chan struct{}),
	}
}

func (n *NVMeDevice) DependOn(other *NVMeDevice) {
	n.deps = append(n.deps, other)
}

func (n *NVMeDevice) Shutdown() {
	fmt.Printf("[%s] %s is shutting down...\n", time.Now().Format("15:04:05.000"), n.name)
	time.Sleep(n.timeToShutdown)
	fmt.Printf("[%s] %s finished shutting down\n", time.Now().Format("15:04:05.000"), n.name)
}

func (n *NVMeDevice) StartShutdown() {
	go func() {
		defer close(n.done)
		n.Shutdown()
	}()
}

func (n *NVMeDevice) StartShutdownWithLimit(sem chan struct{}) {
	go func() {
		defer close(n.done)

		for _, dep := range n.deps {
			dep.Wait()
		}

		sem <- struct{}{}
		defer func() { <-sem }()

		n.Shutdown()
	}()
}

func (n *NVMeDevice) Wait() {
	<-n.done
}
