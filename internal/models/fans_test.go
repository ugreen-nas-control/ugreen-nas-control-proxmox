package models

import (
	"slices"
	"testing"
)

func TestFan(t *testing.T) {
	m, ok := Fan("DXP6800 Pro")
	if !ok || !slices.Equal(Headers(m.Wiring(nil)), []int{2, 3, 4}) || m.Wiring(nil)[2] != RoleCPU {
		t.Fatalf("the Pro has a known map: %+v", m)
	}
	if m, _ := Fan("DXP2800"); !slices.Equal(Headers(m.Wiring(map[string]string{"2": "cpu"})), []int{3}) {
		t.Error("a known map is not overridden")
	}
	for _, p := range []string{"DXP4800", "DXP4800 Plus", "DXP6800", "DXP6800 Plus", "DXP8800", "DXP8800 Plus", "DXP480T Plus"} {
		m, ok := Fan(p)
		if !ok || len(m.Wiring(nil)) != 0 {
			t.Errorf("%s needs a confirmed map first: %v %+v", p, ok, m)
		}
		if got := m.Wiring(map[string]string{"2": "cpu", "3": "case"}); got[2] != RoleCPU || got[3] != RoleCase {
			t.Errorf("%s: %v", p, got)
		}
	}
	for _, p := range []string{"DXP4800 GT", "DXP2800 GT", "DXP2800S", "iDX6011", "DX4600", "DXP6800 Ultra", "DXP8800 Ultra", "DXP6800S", ""} {
		if _, ok := Fan(p); ok {
			t.Errorf("%q has no IT8613E control here", p)
		}
	}
}

func TestParseMap(t *testing.T) {
	m, err := ParseMap("2=cpu, 3=case,4=case")
	if err != nil || m["2"] != "cpu" || len(m) != 3 {
		t.Fatal(m, err)
	}
	if m, err := ParseMap("none"); err != nil || len(m) != 0 {
		t.Fatal(m, err)
	}
	for _, s := range []string{"", "1=case", "5=case", "02=case", "2=fan", "2=cpu,3=cpu", "2=cpu,2=case", "cpu"} {
		if _, err := ParseMap(s); err == nil {
			t.Errorf("%q must be refused", s)
		}
	}
}
