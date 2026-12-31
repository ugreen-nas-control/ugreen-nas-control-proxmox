package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/ugreen-nas-control/ugreen-nas-control-proxmox/internal/config"
	"github.com/ugreen-nas-control/ugreen-nas-control-proxmox/internal/control"
	"github.com/ugreen-nas-control/ugreen-nas-control-proxmox/internal/models"
	"github.com/ugreen-nas-control/ugreen-nas-control-proxmox/internal/regstate"
	"github.com/ugreen-nas-control/ugreen-nas-control-proxmox/internal/sensors"
)

// headerState is the restore file of one controlled header.
func headerState(n int) string {
	return fmt.Sprintf("/run/ugreen-nas-control-proxmox.control-h%d.json", n)
}

// statePaths are every file a fan test or a controller may have left behind, the one of older versions included.
func statePaths() []string {
	p := []string{restorePath, controlPath}
	for n := 2; n <= 4; n++ {
		p = append(p, headerState(n))
	}
	return p
}

// cpuInputs are what the CPU fan follows: the CPU alone, and a drive only once it reaches its limit, so that the
// emergency still turns every fan up.
type cpuInputs struct {
	liveInputs
	limit func() float64
}

func (c cpuInputs) DiskMax() *float64 {
	if d := c.liveInputs.DiskMax(); d != nil && *d >= c.limit() {
		return d
	}
	return nil
}

// newFanGroup builds one controller per header of the wiring.
func newFanGroup(chip *sensors.Chip, wiring map[int]string, in liveInputs, limit func() float64) *control.Group {
	var members []control.Member
	for _, n := range models.Headers(wiring) {
		h, ok := sensors.HeaderByNumber(n)
		if !ok || !h.HasPWM {
			continue
		}
		var inputs control.Inputs = in
		if wiring[n] == models.RoleCPU {
			inputs = cpuInputs{liveInputs: in, limit: limit}
		}
		members = append(members, control.Member{Role: wiring[n], C: control.New(chip, h, 25, headerState(n), inputs, log.Printf)})
	}
	return control.NewGroup(members...)
}

// restoreHeaders puts back what an earlier run left behind.
func restoreHeaders(chip *sensors.Chip) {
	for _, p := range statePaths()[1:] {
		if err := regstate.Restore(chip, p); err == nil {
			log.Printf("restored the fan header left by an earlier run (%s)", p)
		} else if err != regstate.ErrNothing {
			log.Printf("could not restore the earlier fan state %s: %v", p, err)
		}
	}
}

// setFanMap is -fan-map: the user says which header drives which fan, after trying them with -fan-test. It is only
// taken for a model without a known wiring, and only when every named header has a turning fan.
func setFanMap(cfgPath, arg string, yes bool) int {
	fail := func(format string, a ...any) int {
		fmt.Fprintf(os.Stderr, format+"\n", a...)
		return 1
	}
	model := sensors.System().Model()
	fm, ok := models.Fan(model)
	if !ok {
		return fail("this service has no fan control for the model %q", model)
	}
	if fm.Known != nil {
		return fail("the wiring of the %s is known, there is nothing to confirm", model)
	}
	m, err := models.ParseMap(arg)
	if err != nil {
		return fail("%v", err)
	}
	if len(m) > 0 {
		if !yes {
			return fail("-fan-map lets the service write to these headers: check each with -fan-test first, then add -yes-write")
		}
		chip, closeFn, err := openChip()
		if err != nil {
			return fail("cannot open the fan chip: %v", err)
		}
		defer closeFn()
		for _, f := range chip.Snapshot().Fans {
			if _, named := m[fmt.Sprint(f.Header)]; named && f.RPM == 0 {
				return fail("header %d reads 0 rpm: no fan to control there", f.Header)
			}
		}
	}
	store, err := config.Open(cfgPath)
	if err != nil {
		return fail("%v", err)
	}
	c := store.Get()
	c.FanMap = m
	if err := store.Set(c); err != nil {
		return fail("%v", err)
	}
	if len(m) == 0 {
		fmt.Println("fan map cleared; restart the service")
		return 0
	}
	var parts []string
	for k, v := range m {
		parts = append(parts, k+"="+v)
	}
	fmt.Printf("fan map saved (%s). Restart the service (systemctl restart ugreen-nas-control-proxmox), then switch the fan control on.\n", strings.Join(parts, ", "))
	return 0
}
