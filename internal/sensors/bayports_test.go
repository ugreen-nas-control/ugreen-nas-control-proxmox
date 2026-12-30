package sensors

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// sataTree builds a sysfs with one disk per ATA port: ports maps the ATA number to its PCI controller and its port there.
func sataTree(t *testing.T, model string, ids map[string][2]string, ports map[int]struct {
	pci  string
	port int
}) Reader {
	t.Helper()
	root := t.TempDir()
	put := func(p, v string) {
		full := filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(v+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	link := func(from, to string) {
		full := filepath.Join(root, from)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Join(root, to), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(root, to), full); err != nil {
			t.Fatal(err)
		}
	}
	put("class/dmi/id/product_name", model)
	for pci, id := range ids {
		put("bus/pci/devices/"+pci+"/vendor", id[0])
		put("bus/pci/devices/"+pci+"/device", id[1])
	}
	for ata, p := range ports {
		name := "ata" + strconv.Itoa(ata)
		dir := "devices/pci0000:00/" + p.pci + "/" + name
		link("class/ata_port/"+name, dir+"/ata_port/"+name)
		put(dir+"/ata_port/"+name+"/port_no", strconv.Itoa(p.port))
		link("block/sd"+string(rune('a'+ata-1)), dir+"/host/target/block/sd")
	}
	return Reader{Sys: root}
}

type sataPort = struct {
	pci  string
	port int
}

func TestATABaysDefaultIsTheATANumber(t *testing.T) {
	r := sataTree(t, "DXP2800", nil, map[int]sataPort{1: {"0000:00:17.0", 1}, 2: {"0000:00:17.0", 2}})
	if got := r.ATABays(); got["sda"] != 1 || got["sdb"] != 2 {
		t.Fatalf("%v", got)
	}
}

func TestATABaysDXP6800ProTable(t *testing.T) {
	ports := map[int]sataPort{}
	for i := 1; i <= 6; i++ {
		ports[i] = sataPort{"0000:00:17.0", i}
	}
	got := sataTree(t, "DXP6800 Pro", nil, ports).ATABays()
	for dev, bay := range map[string]int{"sda": 5, "sdb": 6, "sdc": 1, "sdd": 2, "sde": 3, "sdf": 4} {
		if got[dev] != bay {
			t.Errorf("%s: bay %d, want %d (%v)", dev, got[dev], bay, got)
		}
	}
}

func TestATABaysDXP6800PlusFollowsTheControllers(t *testing.T) {
	// An add-in card takes ata1 and ata2, the ASM1164 (bays 1 to 4) then starts at ata3 and the PCH (bays 5 and 6) at ata7.
	ids := map[string][2]string{"0000:00:17.0": {"0x8086", "0x0001"}, "0000:02:00.0": {"0x1b21", "0x1164"}, "0000:03:00.0": {"0x1b21", "0x0612"}}
	ports := map[int]sataPort{1: {"0000:03:00.0", 1}, 2: {"0000:03:00.0", 2}}
	for i := 0; i < 4; i++ {
		ports[3+i] = sataPort{"0000:02:00.0", i + 1}
	}
	ports[7], ports[8] = sataPort{"0000:00:17.0", 1}, sataPort{"0000:00:17.0", 2}
	got := sataTree(t, "DXP6800 Plus", ids, ports).ATABays()
	for dev, bay := range map[string]int{"sdc": 1, "sdd": 2, "sde": 3, "sdf": 4, "sdg": 5, "sdh": 6} {
		if got[dev] != bay {
			t.Errorf("%s: bay %d, want %d (%v)", dev, got[dev], bay, got)
		}
	}
	if got["sda"] != 0 || got["sdb"] != 0 {
		t.Errorf("a disk on the add-in card has no bay: %v", got)
	}
}
