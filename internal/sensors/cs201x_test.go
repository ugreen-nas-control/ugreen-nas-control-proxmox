package sensors

import (
	"testing"
)

// csFake is a CS201x at 0x2e with its host-to-EC window at 0x0a20; it records every write outside the unlock window.
type csFake struct {
	idx         byte
	unlocked    bool
	seq         []byte
	id          uint16
	active      byte
	latch       uint32
	ec          map[uint32]byte
	dataWrites  int
	sioDataRegs []byte
}

const csBase = 0x0a20

func (f *csFake) Out(port uint16, v byte) error {
	switch {
	case port == 0x2e && !f.unlocked:
		f.seq = append(f.seq, v)
		if n := len(f.seq); n >= 3 && f.seq[n-3] == 0xa5 && f.seq[n-2] == 0x69 && f.seq[n-1] == 0x87 {
			f.unlocked, f.seq = true, nil
		}
	case port == 0x2e:
		f.idx = v
		f.seq = append(f.seq, v)
		if n := len(f.seq); n >= 3 && f.seq[n-3] == 0x87 && f.seq[n-2] == 0x69 && f.seq[n-1] == 0xa5 {
			f.unlocked, f.seq = false, nil
		}
	case port == 0x2f:
		f.sioDataRegs = append(f.sioDataRegs, f.idx)
	case port == csBase+1:
	case port >= csBase+4 && port < csBase+8:
		shift := 8 * (port - csBase - 4)
		f.latch = f.latch&^(0xff<<shift) | uint32(v)<<shift
	case port == csBase+8:
		f.dataWrites++
	}
	return nil
}

func (f *csFake) In(port uint16) (byte, error) {
	if port == csBase+8 {
		return f.ec[f.latch], nil
	}
	switch f.idx {
	case 0x20:
		return byte(f.id >> 8), nil
	case 0x21:
		return byte(f.id), nil
	case 0x30:
		return f.active, nil
	case 0x60:
		return csBase >> 8, nil
	case 0x61:
		return csBase & 0xff, nil
	}
	return 0, nil
}

func TestReadCS201x(t *testing.T) {
	f := &csFake{id: 0x2011, active: 1, ec: map[uint32]byte{
		csFan0En: 1, csFan0Duty: 25, csFan0RPM: 0x07, csFan0RPM + 1: 0x2a, // 1834
		csFan1En: 1, csFan1Duty: 30, csFan1RPM: 0x02, csFan1RPM + 1: 0x5b, // 603
		csNTC2: 41, csNTC4: 38,
		csLEDMode: 1, csLEDBright: 200, csLEDColor: 0x10, csLEDColor + 1: 0x20, csLEDColor + 2: 0x30,
	}}
	r := ReadCS201x(f)
	if r.Error != "" || r.HostEC != "active" || r.Base != "0x0a20" {
		t.Fatalf("%+v", r)
	}
	if r.Fans[0].RPM != 1834 || r.Fans[0].DutyPct != 25 || r.Fans[1].RPM != 603 {
		t.Errorf("fans %+v", r.Fans)
	}
	if r.CPUC == nil || *r.CPUC != 41 || *r.BoardC != 38 {
		t.Error("temps")
	}
	if l := r.LEDs[0]; l.Name != "power" || l.Mode != "on" || l.Brightness != 200 || l.Color != "#203010" {
		t.Errorf("led %+v (colour registers are blue, red, green)", l)
	}
	if f.dataWrites != 0 || f.unlocked {
		t.Errorf("no EC register is written and the window is closed: %d %v", f.dataWrites, f.unlocked)
	}
	if len(f.sioDataRegs) != 1 || f.sioDataRegs[0] != sioIndexReg {
		t.Errorf("only the device number is written, never cfg 0x30: %v", f.sioDataRegs)
	}
}

func TestReadCS201xStopsEarly(t *testing.T) {
	f := &csFake{id: 0x8613, ec: map[uint32]byte{}}
	if r := ReadCS201x(f); r.Error == "" || r.Fans != nil || len(f.sioDataRegs) != 0 {
		t.Errorf("another chip: nothing is written: %+v %v", r, f.sioDataRegs)
	}
	f = &csFake{id: 0x2011, active: 0, ec: map[uint32]byte{}}
	if r := ReadCS201x(f); r.HostEC != "off" || r.Fans != nil {
		t.Errorf("a host interface that is off is reported and left off: %+v", r)
	}
}
