package sensors

// The Chipsea CS201x of the DXP2800 GT: a Super-I/O with an embedded controller that drives the fans and the four LEDs.
// Register addresses and the access sequence are facts from UGREEN's GPL-2.0-only driver ug_201x.c @c75c5ab; the reading
// follows backend/internal/hw/cs201x and fan/cs201x.go of the MIT-licensed Unraid plugin. Read only: the only writes are
// the unlock and exit keys, the logical device number and the address latch that every read of the controller needs. The
// host interface is never switched on.

import (
	"errors"
	"fmt"
	"strings"
)

// IsCS201x reports whether the model has the CS201x. The unlock key is written only on these.
func IsCS201x(model string) bool { return strings.HasPrefix(model, "DXP2800 GT") }

const (
	cs201xID = 0x2011
	csLDN    = 0x0a // host-to-EC device

	csFan0En, csFan1En     = 0x200053f0, 0x200053f1
	csFan0Duty, csFan1Duty = 0x200053f4, 0x200053f5
	csFan0RPM, csFan1RPM   = 0x200053f8, 0x200053fa // high byte, the low byte follows
	csNTC2, csNTC4         = 0x200053e2, 0x200053e4 // CPU and board, unsigned °C

	csLEDMode, csLEDBright, csLEDColor = 0x20005400, 0x20005404, 0x20005444 // colour is blue, red, green, 4 bytes per LED
)

// CS201x is what the controller says.
type CS201x struct {
	ChipID string      `json:"chip_id,omitempty"`
	HostEC string      `json:"host_ec,omitempty"` // active or off
	Base   string      `json:"base,omitempty"`
	Fans   []CS201xFan `json:"fans,omitempty"`
	CPUC   *int        `json:"cpu_c,omitempty"`
	BoardC *int        `json:"board_c,omitempty"`
	LEDs   []CS201xLED `json:"leds,omitempty"`
	Error  string      `json:"error,omitempty"`
}

// CS201xFan is one of the two fans.
type CS201xFan struct {
	Name    string `json:"name"` // cpu or system
	Enabled byte   `json:"enabled_reg"`
	DutyPct int    `json:"duty_pct"`
	RPM     int    `json:"rpm"`
}

// CS201xLED is one of the four LED channels.
type CS201xLED struct {
	Name       string `json:"name"`
	Mode       string `json:"mode"` // off, on, blink, breath or the number
	Brightness int    `json:"brightness"`
	Color      string `json:"color"` // #rrggbb
}

var csLEDNames = []string{"power", "netdev", "disk1", "disk2"}

// csWindow reads chip id, the state of the host interface and its base address and leaves the configuration mode.
func csWindow(io PortIO) (id uint16, active byte, base uint16, err error) {
	const sio = 0x2e
	leave := func() {
		for _, v := range []byte{0x87, 0x69, 0xa5} {
			_ = io.Out(sio, v)
		}
	}
	defer leave()
	for _, v := range []byte{0xa5, 0x69, 0x87} {
		if err = io.Out(sio, v); err != nil {
			return
		}
	}
	rd := func(reg byte) byte {
		if io.Out(sio, reg) != nil {
			return 0xff
		}
		b, e := io.In(sio + 1)
		if e != nil {
			return 0xff
		}
		return b
	}
	id = uint16(rd(0x20))<<8 | uint16(rd(0x21))
	if id != cs201xID {
		err = fmt.Errorf("Super-I/O chip id 0x%04x, expected 0x%04x: nothing else was read", id, cs201xID)
		return
	}
	if err = io.Out(sio, sioIndexReg); err != nil {
		return
	}
	if err = io.Out(sio+1, csLDN); err != nil {
		return
	}
	active = rd(0x30)
	base = uint16(rd(0x60))<<8 | uint16(rd(0x61))
	return
}

// ReadCS201x reads the controller once. The caller holds the hardware lock.
func ReadCS201x(io PortIO) CS201x {
	var r CS201x
	id, active, base, err := csWindow(io)
	if id != 0 {
		r.ChipID = fmt.Sprintf("0x%04x", id)
	}
	if err != nil {
		r.Error = err.Error()
		return r
	}
	if active&1 == 0 {
		r.HostEC = "off"
		r.Error = "the host interface of the embedded controller is off: the BIOS does not expose it, nothing switches it on"
		return r
	}
	r.HostEC = "active"
	if base < 0x100 || base == 0xffff {
		r.Error = fmt.Sprintf("implausible base address 0x%04x", base)
		return r
	}
	r.Base = fmt.Sprintf("0x%04x", base)

	var first error
	read := func(reg uint32) byte {
		keep := func(e error) {
			if e != nil && first == nil {
				first = e
			}
		}
		keep(io.Out(base+1, 0)) // one byte, no auto increment
		for i := 0; i < 4; i++ {
			keep(io.Out(base+4+uint16(i), byte(reg>>(8*i))))
		}
		b, e := io.In(base + 8)
		keep(e)
		return b
	}
	// The controller can roll a speed over between the two bytes: read until the high byte is the same on both sides.
	rpm := func(reg uint32) int {
		hi := read(reg)
		for range 3 {
			lo := read(reg + 1)
			if again := read(reg); again == hi {
				return int(hi)<<8 | int(lo)
			} else {
				hi = again
			}
		}
		if first == nil {
			first = errors.New("a fan speed register keeps changing between the two byte reads")
		}
		return 0
	}
	r.Fans = []CS201xFan{
		{Name: "cpu", Enabled: read(csFan0En), DutyPct: int(read(csFan0Duty)), RPM: rpm(csFan0RPM)},
		{Name: "system", Enabled: read(csFan1En), DutyPct: int(read(csFan1Duty)), RPM: rpm(csFan1RPM)},
	}
	temp := func(reg uint32) *int {
		v := int(read(reg))
		if v == 0 || v > 125 {
			return nil // not set up or nonsense
		}
		return &v
	}
	r.CPUC, r.BoardC = temp(csNTC2), temp(csNTC4)
	for i, name := range csLEDNames {
		n := uint32(i)
		m := read(csLEDMode + n)
		mode := fmt.Sprint(m)
		if int(m) < 4 {
			mode = []string{"off", "on", "blink", "breath"}[m]
		}
		b, red, green := read(csLEDColor+4*n), read(csLEDColor+4*n+1), read(csLEDColor+4*n+2)
		r.LEDs = append(r.LEDs, CS201xLED{Name: name, Mode: mode, Brightness: int(read(csLEDBright + n)), Color: fmt.Sprintf("#%02x%02x%02x", red, green, b)})
	}
	if first != nil {
		r.Error = first.Error()
	}
	return r
}
