package main

import (
	"sync"
	"time"

	"github.com/ugreen-nas-control/ugreen-nas-control-proxmox/internal/hw"
	"github.com/ugreen-nas-control/ugreen-nas-control-proxmox/internal/sensors"
)

// csCache reads the CS201x of the DXP2800 GT (read only) under the hardware lock, at most every 2 seconds.
type csCache struct {
	mu   sync.Mutex
	at   time.Time
	last sensors.CS201x
}

func (c *csCache) Get() *sensors.CS201x {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if time.Since(c.at) >= 2*time.Second {
		c.at, c.last = time.Now(), readCS201x()
	}
	r := c.last
	return &r
}

func readCS201x() sensors.CS201x {
	unlock, err := hw.Lock(lockPath)
	if err != nil {
		return sensors.CS201x{Error: err.Error()}
	}
	defer unlock()
	ports, err := hw.OpenPorts("/dev/port")
	if err != nil {
		return sensors.CS201x{Error: err.Error()}
	}
	defer ports.Close()
	return sensors.ReadCS201x(ports)
}
