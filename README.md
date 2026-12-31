<div align="center">

<img src="web/logo-readme.svg" alt="UGREEN NAS Control for Proxmox" width="120">

# Proxmox on UGREEN. Fans, LEDs, status. Done right.

**Fans. LEDs. Live case view. Sensors. One service. No kernel module.**

Your UGREEN NAS is not a generic box. It deserves more than generic defaults.<br>
This service is the bridge, for Proxmox Backup Server and Proxmox VE.

[![Proxmox Backup Server](https://img.shields.io/badge/Proxmox%20Backup%20Server-4.x-e57000)](#install)
[![Proxmox VE](https://img.shields.io/badge/Proxmox%20VE-9.x-e57000)](#install)
[![License: MIT](https://img.shields.io/github/license/ugreen-nas-control/ugreen-nas-control-proxmox?color=lightgrey)](LICENSE)

**[Releases](https://github.com/ugreen-nas-control/ugreen-nas-control-proxmox/releases)** · [Live demo](https://ugreen-nas-control.github.io/ugreen-nas-control-proxmox/) · [Install](#install) · [Models](#your-model-your-status) · [Help](#help) · [All docs](docs/README.md)

</div>

A port of the Unraid plugin [ugreen-nas-control](https://github.com/ugreen-nas-control/ugreen-nas-control) to Proxmox. Same hardware knowledge, same design, one static Go binary and a systemd service instead of a plugin.

## What it does

UGREEN builds its boxes with their own fan controllers and LED chips. Proxmox does not know them. This service does, and adds a page that looks like the plugin's, a place for it in the Proxmox web interface and a few commands.

- **Case view.** Your box as it is: bays with drive temperatures and LED colours, rear ports, M.2, RAM. The same drawings as the plugin.
- **Fan curves.** Presets or your own curve, measured rpm, full speed when too hot, the chip's automatic mode back if the service stops. Off until you switch it on. [More on fans →](docs/controller.md) · [One-shot fan test →](docs/fan-test.md)
- **LEDs that say something.** Colours and effects per LED: status mode, manual colours, the network LED by link speed, night mode with a badge, a drive status page with an Identify button for the bays. Off until you switch it on. [More on LEDs →](docs/leds.md)
- **Inside the Proxmox web interface.** On the Backup Server the page appears as "UGREEN NAS Control" in the tree, as a button in the header and as a tile on the dashboard; on Proxmox VE as a button in the header and a tile on the summary of the data centre. Behind the Proxmox login; only `root@pam` may change settings. [More on the web interface →](docs/gui.md)
- **LED states from Proxmox.** In status mode the bay LEDs show a ZFS scrub, a resilver, a faulted pool member and SMART warnings, and the power LED shows running and failed backup, sync, verify and `vzdump` jobs, and signals a shutdown or reboot. [More on LEDs →](docs/leds.md)
- **Fan comfort.** Deadband, quiet hours, profiles to export and import, drives that do not count for the fans, and an NVMe offset. [More on fans →](docs/controller.md)
- **MQTT and messages.** The state of the NAS to an MQTT broker (read only), and a message to Proxmox when a fan stands still. [MQTT →](docs/mqtt.md) · [Messages →](docs/notifications.md)
- **Hardware readings.** The BIOS watchdog, what the box does after a power loss (and setting it on the DXP2800), the front-panel buttons, and one block for a bug report: `ugreen-nas-proxmox -diag`. [Watchdog →](docs/watchdog.md) · [Power on →](docs/power-on.md) · [Front panel →](docs/panel.md) · [Diagnostics →](docs/diagnostics.md)
- **Sensors and history.** CPU, board, graphics, SSD, network card and disk temperatures (sleeping disks stay asleep), the fan chip, the LED controller, the last 24 hours of fan speed and temperatures, light and dark that follow the system. [Web page →](docs/web-ui.md)
- **Updates from the page.** The About page shows the version and switches between the stable releases and the test channel `next` and back, with a progress display. [Updates →](docs/updates.md)
- **Feedback.** A page that says what works on your device and opens a pre-filled GitHub issue.

Not ported yet: feeding the hardware watchdog, curves per fan header, the MQTT commands, the `ugreen-nas-ctl` command line and the languages Spanish, French, Italian, Dutch and Chinese (the page is in German and English, see [docs/languages.md](docs/languages.md)). The list and the plan are in [docs/porting-plan.md](docs/porting-plan.md).

## Your model. Your status.

Runs on x86 UGREEN NAS with Proxmox Backup Server 4 or Proxmox VE 9 (Debian 13). The ARM-based models cannot run Proxmox. Every status is linked to its evidence in [docs/test-log.md](docs/test-log.md). The model data and the drawings come from the Unraid plugin, which keeps its own status per model for Unraid; with Proxmox only the DXP2800 has been seen so far.

**1 verified, 0 community-tested, 21 expected.** ● verified on a device with Proxmox · ◔ community-tested · ○ expected, **a tester is needed**.

- **DH**: ○ DH2600
- **DX**: ○ DX4600, DX4600 Pro, DX4600 variants, DX4700+
- **DXP**: ● DXP2800 · ○ DXP480T Plus, DXP2800 GT, DXP2800S, DXP4800, DXP4800 GT, DXP4800 Plus / Pro, DXP4800S, DXP6800 / DXP6800 Plus, DXP6800 Pro, DXP6800 Ultra, DXP6800S, DXP8800 / DXP8800 Pro, DXP8800 Plus, DXP8800 Ultra
- **iDX**: ○ iDX6011, iDX6012 / iDX6011 Pro

What has been seen on the DXP2800 (BIOS `EM_DXP2800_V1.0.26`):

| Capability | Backup Server 4.2 | Proxmox VE 9.3 |
|---|---|---|
| Reading (CPU, disks, fan chip, LED controller, Super-I/O) | ● | ● |
| Web page and the entry in the web interface | ● header, tree | ● header, summary tile |
| Fan test (one header, restored) | ● | not tried |
| Fan controller (curve, floor, restore) | ◐ used, steps not recorded | not tried |
| LEDs: status mode, shutdown signal on the power LED | ◐ used, shutdown signal seen | not tried |
| LED states from ZFS, SMART and jobs | ○ | ○ |
| Fan deadband, quiet hours, drive exclusion, NVMe offset | ○ | ○ |
| Power on after a power loss: reading / setting | ● reading, ○ setting | ● reading |
| Watchdog and front panel: reading | ● (the power button is an ACPI button here) | ● |

● verified on a device · ◐ used on a device and reported to work, single steps not recorded · ○ not yet. LEDs can be switched on (off by default) on the DXP2800/S, DXP4800 family, DXP6800 family, DXP8800 family and the DX4600/4700, as in the Unraid plugin; with Proxmox that is so far only seen on the DXP2800 ([leds.md](docs/leds.md)). Fan control (off by default) exists on the DXP2800 and DXP6800 Pro, and on the DXP4800, DXP4800 Plus/Pro, DXP6800/Plus, DXP8800 family and DXP480T Plus after you confirmed the wiring on your box ([controller.md](docs/controller.md)); with Proxmox that is so far only seen on the DXP2800. Power-on is **written** on the DXP2800 only. The DXP2800 GT is built differently: its fans and LEDs sit on a CS201x, which is only read so far ([cs201x.md](docs/cs201x.md)).

**Models that need testing.** Every ○ model above. A test is quick and mostly reading:

1. Install the package of your product (below) and start the service.
2. Run `ugreen-nas-proxmox -diag` and keep the output.
3. Open the page, look at Sensors, Case and Front panel, and say what is right and wrong.
4. Open an [issue](https://github.com/ugreen-nas-control/ugreen-nas-control-proxmox/issues/new/choose) with the output and the model. Writing to the fans and LEDs is added for a model only after such a report; [the first test on a node](docs/spike-checklist.md) lists the steps.

Your model is missing from the list? Open an issue with the output of `ugreen-nas-proxmox -probe-once`.

## Install

Every release has one package per product: [Releases](https://github.com/ugreen-nas-control/ugreen-nas-control-proxmox/releases).

| | Product | Package |
|---|---|---|
| <img src="web/logo-pbs.svg" alt="PBS" width="64"> | Proxmox Backup Server | `ugreen-nas-control-pbs_<version>_amd64.deb` |
| <img src="web/logo-pve.svg" alt="PVE" width="64"> | Proxmox VE | `ugreen-nas-control-pve_<version>_amd64.deb` |

Each depends on its product (`proxmox-backup-server`, `pve-manager`) and they exclude each other.

**Proxmox Backup Server:**

```bash
apt install ./ugreen-nas-control-pbs_<version>_amd64.deb
systemctl enable --now ugreen-nas-control-proxmox
ugreen-nas-proxmox -gui-install
systemctl restart ugreen-nas-control-proxmox
```

Reload the web interface (Ctrl+F5): "UGREEN NAS Control" is in the tree, the header and the dashboard. The service serves HTTPS on port 8444 with the server's certificate. `ugreen-nas-proxmox -gui-remove` takes everything out again.

**Proxmox VE** (the service runs on a DXP2800; the entry in the web interface is a header button, seen on VE 9.3.1):

```bash
apt install ./ugreen-nas-control-pve_<version>_amd64.deb
systemctl enable --now ugreen-nas-control-proxmox
ugreen-nas-proxmox -gui-install
systemctl restart ugreen-nas-control-proxmox
```

The page is on `https://<host>:8444` behind the Proxmox login. `-gui-install` adds a button "UGREEN NAS Control" to the header of the web interface (reload with Ctrl+F5); `-gui-remove` takes it out again.

Update: on the About page of the service ("Aktualisierung und Kanal"), or install the new package by hand; settings are kept. The test channel (latest head of `next`, not for production) is the prerelease `next-channel`. [Branches and releases →](docs/releasing.md)

Try it without hardware or root: `make demo`, then open `http://127.0.0.1:8444`. The numbers are made up.

## Help

[GitHub issues](https://github.com/ugreen-nas-control/ugreen-nas-control-proxmox/issues/new/choose) · [Which channel for what](.github/CONTRIBUTING.md) · [First test on a node](docs/spike-checklist.md)

The project takes no money. It needs test reports and test hardware, above all for the fan controller, the LEDs and Proxmox VE.

## More

[All documents](docs/README.md) · [Architecture](docs/architecture.md) · [Development](docs/development.md) · [Contributing](.github/CONTRIBUTING.md) · [Changelog](CHANGELOG.md)

## Credits

The register map and read paths of the fan chip (IT8613E), the safety rules, the design and the case drawings come from the Unraid plugin [ugreen-nas-control](https://github.com/ugreen-nas-control/ugreen-nas-control) (MIT), maintained by [Jens Thomas](https://github.com/j3n57h0m45) and [Alexander Schubert](https://github.com/alexanderschubert), and from the work of its testers. The LED protocol builds on [miskcoo](https://github.com/miskcoo/ugreen_leds_controller), and UGREEN's [published driver sources](https://github.com/ugreen-opensource) helped. Details and licenses: [docs/porting-plan.md](docs/porting-plan.md).

## License

[MIT](LICENSE), the same license and copyright holders as the Unraid plugin: Alexander Schubert and the UGREEN NAS Control contributors. This project is a sister project of the plugin, maintained by one of its maintainers; it is tested in a private repository first and is meant to move to the [ugreen-nas-control organization](https://github.com/ugreen-nas-control) once it works. UGREEN and Proxmox are trademarks of their owners; this project is not affiliated with either. Use at your own risk: fan and LED writing is off until you switch it on, and the fan chip goes back to automatic when the service stops.
