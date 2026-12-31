// Package models says which hardware support a UGREEN model has. The names, bays and LED frames follow the model
// registry and the chip tool of the Unraid plugin 6.1.0 (web/models, backend/internal/led, MIT).
package models

import "regexp"

// LEDModel is a model whose LEDs sit on the controller at 0x3a on the Intel SMBus, with the DX/DXP frame.
type LEDModel struct {
	Name  string
	match *regexp.Regexp
	Bays  int
	// IdxFrame: UGREEN's driver serves exactly DXP2800, DXP6800 and DXP6800S with a second frame, tried when the
	// DX/DXP frame is not acknowledged.
	IdxFrame bool
}

// LEDNames are the LEDs of the model in register order.
func (m LEDModel) LEDNames() []string {
	names := []string{"power", "netdev"}
	for i := 1; i <= m.Bays; i++ {
		names = append(names, "disk"+string(rune('0'+i)))
	}
	return names
}

func led(name, pattern string, bays int, idx bool) LEDModel {
	return LEDModel{Name: name, match: regexp.MustCompile(pattern), Bays: bays, IdxFrame: idx}
}

// Not listed, because their LEDs are elsewhere: the DXP4800 GT (AMD DesignWare bus), the DXP2800 GT (CS201x), the
// DXP480T Plus (another chip), the iDX models (other frames) and the DH2600 (none).
var ledModels = []LEDModel{
	led("DXP2800", `^DXP2800$`, 2, true),
	led("DXP2800S", `^DXP2800S$`, 2, false),
	led("DXP4800", `^DXP4800$`, 4, false),
	led("DXP4800 Plus / Pro", `^DXP4800 (Plus|Pro)$`, 4, false),
	led("DXP4800S", `^DXP4800S$`, 4, false),
	led("DXP6800", `^DXP6800$`, 6, true),
	led("DXP6800 Plus", `^DXP6800( Plus|\+)$`, 6, false),
	led("DXP6800 Pro", `^DXP6800 Pro$`, 6, false),
	led("DXP6800S", `^DXP6800S$`, 6, true),
	led("DXP6800 Ultra", `^DXP6800 Ultra`, 6, false),
	led("DXP8800 / Pro", `^DXP8800( Pro)?$`, 8, false),
	led("DXP8800 Plus", `^DXP8800 Plus$`, 8, false),
	led("DXP8800 Ultra", `^DXP8800 Ultra`, 8, false),
	led("DX4600", `^DX4600$`, 4, false),
	led("DX4600 Pro", `^DX4600 Pro`, 4, false),
	led("DX4600+", `^DX4600([+]| Plus)`, 4, false),
	led("DX4700+", `^DX4700`, 4, false),
}

// LED is the LED support of a DMI product name.
func LED(product string) (LEDModel, bool) {
	for _, m := range ledModels {
		if m.match.MatchString(product) {
			return m, true
		}
	}
	return LEDModel{}, false
}
