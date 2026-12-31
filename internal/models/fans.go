package models

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Roles of a fan header: the CPU fan follows the CPU, a case fan the CPU and the drives.
const (
	RoleCPU  = "cpu"
	RoleCase = "case"
)

// FanModel is a model with an IT8613E fan controller. Known is the wiring that is confirmed on a device; a model
// without it is controlled only after the user confirmed the wiring of the own box (fan_map).
type FanModel struct {
	Name  string
	match *regexp.Regexp
	Known map[int]string
}

func fan(name, pattern string, known map[int]string) FanModel {
	return FanModel{Name: name, match: regexp.MustCompile(pattern), Known: known}
}

// The registry of the Unraid plugin 6.1.0: only the DXP6800 Pro has a fixed map there, the others are probed on the
// device. The DXP2800 map (header 3, case) was confirmed with this program.
var fanModels = []FanModel{
	fan("DXP2800", `^DXP2800$`, map[int]string{3: RoleCase}),
	fan("DXP6800 Pro", `^DXP6800 Pro$`, map[int]string{2: RoleCPU, 3: RoleCase, 4: RoleCase}),
	fan("DXP4800", `^DXP4800$`, nil),
	fan("DXP4800 Plus / Pro", `^DXP4800 (Plus|Pro)$`, nil),
	fan("DXP6800 / Plus", `^DXP6800( Plus|\+)?$`, nil),
	fan("DXP8800 / Pro / Plus", `^DXP8800( Pro| Plus)?$`, nil),
	fan("DXP480T Plus", `^DXP480T`, nil),
}

// Fan is the IT8613E fan support of a DMI product name.
func Fan(product string) (FanModel, bool) {
	for _, m := range fanModels {
		if m.match.MatchString(product) {
			return m, true
		}
	}
	return FanModel{}, false
}

// Wiring is the map the controller uses: the known one, else the one the user confirmed. Empty means no control.
func (m FanModel) Wiring(confirmed map[string]string) map[int]string {
	if m.Known != nil {
		return m.Known
	}
	out := map[int]string{}
	for k, role := range confirmed {
		if n, err := strconv.Atoi(k); err == nil {
			out[n] = role
		}
	}
	return out
}

// Headers are the headers of a wiring, in order.
func Headers(w map[int]string) []int {
	var h []int
	for n := range w {
		h = append(h, n)
	}
	slices.Sort(h)
	return h
}

// CheckMap says whether a confirmed map is one the controller accepts: headers 2 to 4 with the role cpu or case, at
// most one CPU fan.
func CheckMap(m map[string]string) error {
	cpus := 0
	for k, role := range m {
		n, err := strconv.Atoi(k)
		if err != nil || n < 2 || n > 4 || k != strconv.Itoa(n) {
			return fmt.Errorf("fan_map: header %q: only the headers 2, 3 and 4 can be controlled", k)
		}
		switch role {
		case RoleCPU:
			cpus++
		case RoleCase:
		default:
			return fmt.Errorf("fan_map: header %s: role must be cpu or case", k)
		}
	}
	if cpus > 1 {
		return fmt.Errorf("fan_map: at most one CPU fan")
	}
	return nil
}

// ParseMap reads "2=cpu,3=case"; "none" is the empty map.
func ParseMap(s string) (map[string]string, error) {
	out := map[string]string{}
	if s == "none" {
		return out, nil
	}
	for _, part := range strings.Split(s, ",") {
		k, v, ok := strings.Cut(strings.TrimSpace(part), "=")
		if !ok {
			return nil, fmt.Errorf("fan map %q: write header=role, for example 2=cpu,3=case, or none", part)
		}
		if _, dup := out[k]; dup {
			return nil, fmt.Errorf("fan map: header %s twice", k)
		}
		out[k] = v
	}
	return out, CheckMap(out)
}
