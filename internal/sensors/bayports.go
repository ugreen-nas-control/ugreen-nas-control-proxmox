package sensors

// The bay table of the DXP6800 models and the SATA controller lookup of the DXP6800 Plus follow the Unraid plugin
// (backend/internal/hw/sata.go and bayPortsLoad in its ledctl, MIT).

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var sataPCIAddress = regexp.MustCompile(`^[0-9a-f]{4}:[0-9a-f]{2}:[0-9a-f]{2}\.[0-7]$`)

// dxp6800PlusBayPorts resolves each bay to the current kernel ATA number. The first
// four bays belong to the ASM1164 and the last two to the Intel PCH (issue 447 of the Unraid plugin).
// An unresolved bay is zero. Keep the legacy order when PCI topology is unavailable.
func dxp6800PlusBayPorts(model, ataDir, pciDir string) []int {
	if model != "DXP6800 Plus" && model != "DXP6800+" {
		return nil
	}

	entries, _ := os.ReadDir(ataDir)
	ports := make([]int, 6)
	groups := map[string]int{} // controller to its first bay, or -1 for an add-in controller
	haveTopology := false
	asmController := ""
	ambiguousASM := false
	for _, entry := range entries {
		num, ok := strings.CutPrefix(entry.Name(), "ata")
		if !ok {
			continue
		}
		ata, err := strconv.Atoi(num)
		if err != nil || ata < 1 {
			continue
		}
		path := filepath.Join(ataDir, entry.Name())
		resolved, err := filepath.EvalSymlinks(path)
		if err != nil {
			continue
		}
		pci := ""
		for _, part := range strings.Split(resolved, string(filepath.Separator)) {
			if sataPCIAddress.MatchString(part) {
				pci = part
			}
		}
		if pci == "" {
			continue
		}
		group, known := groups[pci]
		if !known {
			group = -1
			dir := filepath.Join(pciDir, pci)
			vendor, _ := os.ReadFile(filepath.Join(dir, "vendor"))
			id := strings.TrimSpace(string(vendor))
			haveTopology = haveTopology || id != ""
			switch {
			case pci == "0000:00:17.0" && id == "0x8086":
				group = 4
			case id == "0x1b21":
				device, _ := os.ReadFile(filepath.Join(dir, "device"))
				if strings.TrimSpace(string(device)) == "0x1164" {
					group = 0
					if asmController == "" {
						asmController = pci
					}
					ambiguousASM = ambiguousASM || pci != asmController
				}
			}
			groups[pci] = group
		}

		switch group {
		case 0:
			setATAPort(ports[:4], path, ata)
		case 4:
			setATAPort(ports[4:], path, ata)
		}
	}
	if !haveTopology {
		return []int{3, 4, 5, 6, 1, 2}
	}
	if ambiguousASM {
		clear(ports[:4])
	}
	return ports
}

// Linux exports the controller-local port index as a one-based port_no.
func setATAPort(group []int, path string, ata int) {
	raw, err := os.ReadFile(filepath.Join(path, "port_no"))
	if err != nil {
		return
	}
	port, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	index := port - 1
	if err == nil && index >= 0 && index < len(group) {
		group[index] = ata
	}
}

// bayPorts is the ATA port of each bay (index 0 is bay 1) for the models where it is not simply bay n = ataN; nil for the
// others. A zero entry is a bay whose port could not be resolved.
func (r Reader) bayPorts(model string) []int {
	if !strings.HasPrefix(model, "DXP6800") {
		return nil
	}
	if ports := dxp6800PlusBayPorts(model, filepath.Join(r.Sys, "class", "ata_port"), filepath.Join(r.Sys, "bus", "pci", "devices")); ports != nil {
		return ports
	}
	return []int{3, 4, 5, 6, 1, 2}
}
