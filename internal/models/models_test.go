package models

import (
	"slices"
	"testing"
)

func TestLED(t *testing.T) {
	for product, bays := range map[string]int{
		"DXP2800": 2, "DXP2800S": 2, "DXP4800": 4, "DXP4800 Plus": 4, "DXP4800 Pro": 4, "DXP4800S": 4,
		"DXP6800": 6, "DXP6800 Plus": 6, "DXP6800+": 6, "DXP6800 Pro": 6, "DXP6800S": 6, "DXP6800 Ultra": 6,
		"DXP8800": 8, "DXP8800 Plus": 8, "DXP8800 Pro": 8, "DXP8800 Ultra": 8,
		"DX4600": 4, "DX4600 Pro": 4, "DX4600+": 4, "DX4700+": 4,
	} {
		m, ok := LED(product)
		if !ok || m.Bays != bays || len(m.LEDNames()) != bays+2 {
			t.Errorf("%s: %v %+v", product, ok, m)
		}
	}
	for _, p := range []string{"DXP4800 GT", "DXP2800 GT", "DXP480T Plus", "iDX6011", "iDX6011 Pro", "DH2600", "", "PowerEdge"} {
		if _, ok := LED(p); ok {
			t.Errorf("%q has no LED controller this service drives", p)
		}
	}
	for _, p := range []string{"DXP2800", "DXP6800", "DXP6800S"} {
		if m, _ := LED(p); !m.IdxFrame {
			t.Errorf("%s has the second frame", p)
		}
	}
	for _, p := range []string{"DXP2800S", "DXP6800 Pro", "DXP4800 Plus"} {
		if m, _ := LED(p); m.IdxFrame {
			t.Errorf("%s only takes the DX/DXP frame", p)
		}
	}
	if m, _ := LED("DXP8800 Plus"); !slices.Contains(m.LEDNames(), "disk8") {
		t.Error("eight bays")
	}
}
