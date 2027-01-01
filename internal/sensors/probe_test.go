package sensors

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

type fakeIO struct {
	id       uint16
	unlocked bool
	index    byte
	seq      []byte
	left     bool
}

func (f *fakeIO) Out(port uint16, v byte) error {
	if port == 0x2e {
		if !f.unlocked {
			f.seq = append(f.seq, v)
			if len(f.seq) == 4 && f.seq[0] == 0x87 && f.seq[1] == 0x01 && f.seq[2] == 0x55 && f.seq[3] == 0x55 {
				f.unlocked, f.seq = true, nil
			}
			return nil
		}
		f.index = v
	}
	if port == 0x2f && f.unlocked && f.index == 0x02 && v == 0x02 {
		f.unlocked, f.left = false, true
	}
	return nil
}

func (f *fakeIO) In(port uint16) (byte, error) {
	if port != 0x2f || !f.unlocked {
		return 0xff, nil
	}
	switch f.index {
	case 0x20:
		return byte(f.id >> 8), nil
	case 0x21:
		return byte(f.id), nil
	}
	return 0, nil
}

func TestProbeSuperIO(t *testing.T) {
	f := &fakeIO{id: 0x8613}
	p := Reader{}.ProbeSuperIO(f)
	if p.ChipID != "0x8613" || p.Chip != "IT8613E" || p.Port != "0x2e" || p.Error != "" {
		t.Errorf("probe %+v", p)
	}
	if !f.left {
		t.Error("configuration mode must be left again")
	}
}

func TestProbeSuperIONone(t *testing.T) {
	p := Reader{}.ProbeSuperIO(&fakeIO{id: 0xffff})
	if p.ChipID != "" || p.Error == "" {
		t.Errorf("no chip: %+v", p)
	}
	if p := (Reader{}).ProbeSuperIO(nil); p.Error == "" {
		t.Error("nil ports must report an error")
	}
}

func TestProbeLED(t *testing.T) {
	root := t.TempDir()
	write(t, root, "sys/class/i2c-dev/i2c-0/name", "SMBus I801 adapter at 0000:00:1f.4\n")
	write(t, root, "sys/class/i2c-dev/i2c-1/name", "Synopsys DesignWare I2C adapter\n")
	var gotDev string
	r := Reader{Sys: filepath.Join(root, "sys"), Dev: "/dev", ReadWord: func(dev string, a, c uint8) (uint16, error) {
		gotDev = dev
		if a != 0x3a || c != 0x5a {
			return 0, errors.New("wrong register")
		}
		return 0xc5b2, nil
	}}
	p := r.ProbeLED()
	if !p.Match || p.Bus != "i2c-0" || p.ChipID != "0xc5b2" || gotDev != "/dev/i2c-0" {
		t.Errorf("probe %+v dev %s", p, gotDev)
	}
	r.ReadWord = func(string, uint8, uint8) (uint16, error) { return 0, errors.New("EREMOTEIO") }
	if p := r.ProbeLED(); p.Match || p.Error == "" {
		t.Errorf("failed read: %+v", p)
	}
	if p := (Reader{Sys: filepath.Join(t.TempDir(), "none")}).ProbeLED(); p.Error == "" {
		t.Error("missing adapter must be an error")
	}
}

// The buses as measured on a DXP2800 SUB2: I801, four DesignWare, nine i915, and the ACPI device of the LED MCU.
func TestProbeLEDBuses(t *testing.T) {
	const i801, dw = "SMBus I801 adapter at 0000:00:1f.4", "Synopsys DesignWare I2C adapter"
	type answers map[string]uint16 // a bus that is not listed fails the read
	for _, c := range []struct {
		name    string
		noI801  bool
		acpi    string // bus of the ACPI device, "" without one
		answers answers
		bus     string
		asked   []string
		match   bool
		chipID  string
		err     string
	}{
		{name: "SUB2", acpi: "i2c-2", answers: answers{"i2c-2": 0xc5b2},
			bus: "i2c-2", asked: []string{"i2c-0", "i2c-2"}, match: true, chipID: "0xc5b2"},
		{name: "I801 matches", acpi: "i2c-2", answers: answers{"i2c-0": 0xc5b2, "i2c-2": 0xc5b2},
			bus: "i2c-0", asked: []string{"i2c-0"}, match: true, chipID: "0xc5b2"},
		{name: "no ACPI device, read fails", answers: answers{"i2c-2": 0xc5b2},
			bus: "i2c-0", asked: []string{"i2c-0"}, err: "read 0x5a: no such device or address"},
		{name: "no ACPI device, other chip id", answers: answers{"i2c-0": 0, "i2c-2": 0xc5b2},
			bus: "i2c-0", asked: []string{"i2c-0"}, chipID: "0x0000"},
		{name: "neither matches", acpi: "i2c-2", answers: answers{"i2c-2": 0},
			bus: "i2c-2", asked: []string{"i2c-0", "i2c-2"}, chipID: "0x0000",
			err: "i2c-0: read 0x5a: no such device or address; i2c-2: chip id 0x0000"},
		{name: "last read fails", acpi: "i2c-2", answers: answers{"i2c-0": 0},
			bus: "i2c-2", asked: []string{"i2c-0", "i2c-2"},
			err: "i2c-0: chip id 0x0000; i2c-2: read 0x5a: no such device or address"},
		{name: "ACPI device only", noI801: true, acpi: "i2c-2", answers: answers{"i2c-2": 0xc5b2},
			bus: "i2c-2", asked: []string{"i2c-2"}, match: true, chipID: "0xc5b2"},
		{name: "ACPI device on the I801", acpi: "i2c-0", answers: answers{},
			bus: "i2c-0", asked: []string{"i2c-0"}, err: "read 0x5a: no such device or address"},
		{name: "two digit bus", acpi: "i2c-12", answers: answers{"i2c-12": 0xc5b2},
			bus: "i2c-12", asked: []string{"i2c-0", "i2c-12"}, match: true, chipID: "0xc5b2"},
		{name: "ACPI device not below a bus", acpi: "PNP0C50:00", answers: answers{},
			bus: "i2c-0", asked: []string{"i2c-0"}, err: "read 0x5a: no such device or address"},
		{name: "no bus", noI801: true, err: "no SMBus I801 adapter found"},
	} {
		t.Run(c.name, func(t *testing.T) {
			sys := filepath.Join(t.TempDir(), "sys")
			for i := 0; i <= 13; i++ {
				name := dw
				if i == 0 && !c.noI801 {
					name = i801
				} else if i == 0 || i > 4 {
					name = "i915 gmbus dpa"
				}
				write(t, sys, fmt.Sprintf("class/i2c-dev/i2c-%d/name", i), name+"\n")
			}
			if c.acpi != "" {
				dev := filepath.Join(sys, "devices/pci0000:00/0000:00:15.1", c.acpi, "i2c-HT32F522:00")
				link := filepath.Join(sys, "bus/i2c/devices/i2c-HT32F522:00")
				os.MkdirAll(dev, 0o755)
				os.MkdirAll(filepath.Dir(link), 0o755)
				if err := os.Symlink(dev, link); err != nil {
					t.Fatal(err)
				}
			}
			var asked []string
			r := Reader{Sys: sys, Dev: "/dev", ReadWord: func(dev string, a, cmd uint8) (uint16, error) {
				if a != 0x3a || cmd != 0x5a {
					t.Errorf("read 0x%02x/0x%02x: only the identity may be read", a, cmd)
				}
				bus := filepath.Base(dev)
				if dev != "/dev/"+bus {
					t.Errorf("device %s", dev)
				}
				asked = append(asked, bus)
				if v, ok := c.answers[bus]; ok {
					return v, nil
				}
				return 0, errors.New("read 0x5a: no such device or address")
			}}
			want := LEDProbe{Bus: c.bus, Addr: "0x3a", ChipID: c.chipID, Match: c.match, Error: c.err}
			if p := r.ProbeLED(); p != want {
				t.Errorf("probe %+v, want %+v", p, want)
			}
			if !slices.Equal(asked, c.asked) {
				t.Errorf("asked %v, want %v", asked, c.asked)
			}
		})
	}
}

func TestRetryLED(t *testing.T) {
	n := 0
	var slept []time.Duration
	asks := func() LEDProbe {
		n++
		if n < 3 {
			return LEDProbe{Bus: "i2c-0", ChipID: "0x0000"}
		}
		return LEDProbe{Bus: "i2c-0", ChipID: "0xc5b2", Match: true}
	}
	logf := func(string, ...any) {}
	got := RetryLED(LEDProbe{Bus: "i2c-0", ChipID: "0x0000"}, asks, func(d time.Duration) { slept = append(slept, d) }, time.Second, 8, logf)
	if !got.Match || n != 3 || len(slept) != 3 {
		t.Errorf("asked until the identity came back: %+v after %d asks, slept %v", got, n, slept)
	}
	n = 0
	got = RetryLED(LEDProbe{Bus: "i2c-0", ChipID: "0x0000"}, func() LEDProbe { n++; return LEDProbe{Bus: "i2c-0", ChipID: "0x0000"} }, func(time.Duration) {}, time.Second, 4, logf)
	if got.Match || n != 4 {
		t.Errorf("gives up after the tries: %+v %d", got, n)
	}
	n = 0
	RetryLED(LEDProbe{Match: true, Bus: "i2c-0"}, func() LEDProbe { n++; return LEDProbe{} }, func(time.Duration) {}, time.Second, 4, logf)
	RetryLED(LEDProbe{Error: "no SMBus I801 adapter found"}, func() LEDProbe { n++; return LEDProbe{} }, func(time.Duration) {}, time.Second, 4, logf)
	if n != 0 {
		t.Error("no asking again when it matches or when there is no adapter to ask")
	}
}
