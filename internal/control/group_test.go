package control

import (
	"path/filepath"
	"testing"

	"github.com/ugreen-nas-control/ugreen-nas-control-proxmox/internal/sensors"
)

func TestGroupDrivesEveryHeader(t *testing.T) {
	chip := &fakeChip{regs: map[byte]byte{0x16: 0x80, 0x17: 0x80}, rpmCnt: 500}
	dir := t.TempDir()
	h2, _ := sensors.HeaderByNumber(2)
	h3, _ := sensors.HeaderByNumber(3)
	cpu := &in{cpu: f(45), disk: f(30)}
	caseIn := &in{cpu: f(45), disk: f(50)}
	a := New(chip, h2, 25, filepath.Join(dir, "h2"), cpu, nil)
	b := New(chip, h3, 25, filepath.Join(dir, "h3"), caseIn, nil)
	g := NewGroup(Member{"cpu", a}, Member{"case", b})
	a.Step(std())
	b.Step(std())
	st := g.Status()
	if st.Header != 3 || !st.Active || len(st.Fans) != 2 || st.Fans[0].Role != "cpu" {
		t.Fatalf("the case fan leads: %+v", st)
	}
	if *st.Fans[0].AppliedPct >= *st.Fans[1].AppliedPct {
		t.Errorf("the hotter case input drives faster: %d %d", *st.Fans[0].AppliedPct, *st.Fans[1].AppliedPct)
	}
	if err := a.Release(); err != nil {
		t.Fatal(err)
	}
	if err := b.Release(); err != nil {
		t.Fatal(err)
	}
	if chip.regs[0x16]&0x80 == 0 || chip.regs[0x17]&0x80 == 0 {
		t.Error("both headers are handed back")
	}
}
