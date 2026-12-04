// SPDX-License-Identifier: GPL-3.0-or-later

// Package caps probes what the hardware of a Box can do (Ethernet ports,
// WiFi radios and their modes, Bluetooth, USB serial radios).
//
// Capability and function names follow the core model
// (docs/architecture/core-model.md, ADR 0006): capabilities such as
// "wifi-ap" or "ble" are probed here; functions (ap, manager, bridge,
// gateway) follow from them. PossibleFunctions is the hardware view only;
// the final function set also depends on the user's choices and active
// blocks (agent/internal/model).
package caps

import (
	"bufio"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/mishmesh-network/net/agent/internal/model"
)

// Capabilities probed here (names from agent/internal/model).
const (
	CapEth            = string(model.Eth)
	CapWiFiAP         = string(model.WiFiAP)
	CapWiFiSTA        = string(model.WiFiSTA)
	CapWiFiMesh       = string(model.WiFiMesh)
	CapWiFiConcurrent = string(model.WiFiConcurrent)
	CapBLE            = string(model.BLE)
	CapSerialRadio    = string(model.SerialRadio) // USB serial: LoRa companion, TNC, radio CAT
)

// Functions (names from agent/internal/model).
const (
	FuncAP      = string(model.AP)      // broadcasts MMN-xxxx and serves clients
	FuncManager = string(model.Manager) // runs mmn-agent: always true on a Box
	FuncBridge  = string(model.Bridge)  // two or more independent links
	FuncGateway = string(model.Gateway) // a foreign network can be attached (BLE, USB radio)
)

// Radio is one WiFi PHY.
type Radio struct {
	Phy        string   `json:"phy"`
	Interfaces []string `json:"interfaces"`
	Modes      []string `json:"modes"`      // e.g. "AP", "managed", "mesh point"
	Concurrent bool     `json:"concurrent"` // AP and managed at the same time
	Bands      []string `json:"bands"`      // "2.4GHz", "5GHz", "6GHz"
}

// Has reports whether the radio supports mode.
func (r Radio) Has(mode string) bool {
	for _, m := range r.Modes {
		if strings.EqualFold(m, mode) {
			return true
		}
	}
	return false
}

// Caps is what the Box has.
type Caps struct {
	Ethernet     []string `json:"ethernet"`
	Radios       []Radio  `json:"radios"`
	Bluetooth    []string `json:"bluetooth"`
	SerialRadios []string `json:"serial_radios"` // /dev/ttyUSB*, /dev/ttyACM*: LoRa, MeshCore, Meshtastic
	Capabilities []string `json:"capabilities"`
	Functions    []string `json:"possible_functions"`
}

// Detect reads /sys and /dev under root and parses iwList (the output of
// "iw list"; empty if iw is missing).
func Detect(root, iwList string) Caps {
	c := Caps{}
	netDir := filepath.Join(root, "sys", "class", "net")
	ents, _ := os.ReadDir(netDir)
	phyOf := map[string][]string{}
	for _, e := range ents {
		name := e.Name()
		if name == "lo" {
			continue
		}
		base := filepath.Join(netDir, name)
		if phy, err := os.ReadFile(filepath.Join(base, "phy80211", "name")); err == nil {
			p := strings.TrimSpace(string(phy))
			phyOf[p] = append(phyOf[p], name)
			continue
		}
		if _, err := os.Stat(filepath.Join(base, "device")); err != nil {
			continue // virtual: bridges, tunnels, zt*, docker
		}
		if t, err := os.ReadFile(filepath.Join(base, "type")); err == nil && strings.TrimSpace(string(t)) == "1" {
			c.Ethernet = append(c.Ethernet, name)
		}
	}
	c.Radios = ParseIWList(iwList)
	for i := range c.Radios {
		c.Radios[i].Interfaces = phyOf[c.Radios[i].Phy]
	}
	bt, _ := filepath.Glob(filepath.Join(root, "sys", "class", "bluetooth", "hci*"))
	for _, b := range bt {
		c.Bluetooth = append(c.Bluetooth, filepath.Base(b))
	}
	for _, pat := range []string{"ttyUSB*", "ttyACM*"} {
		m, _ := filepath.Glob(filepath.Join(root, "dev", pat))
		for _, d := range m {
			c.SerialRadios = append(c.SerialRadios, "/dev/"+filepath.Base(d))
		}
	}
	sort.Strings(c.Ethernet)
	c.Capabilities = c.capabilities()
	c.Functions = c.possibleFunctions()
	return c
}

func (c Caps) capabilities() []string {
	set := map[string]bool{}
	if len(c.Ethernet) > 0 {
		set[CapEth] = true
	}
	for _, r := range c.Radios {
		set[CapWiFiAP] = set[CapWiFiAP] || r.Has("AP")
		set[CapWiFiSTA] = set[CapWiFiSTA] || r.Has("managed")
		set[CapWiFiMesh] = set[CapWiFiMesh] || r.Has("mesh point")
		set[CapWiFiConcurrent] = set[CapWiFiConcurrent] || r.Concurrent
	}
	set[CapBLE] = len(c.Bluetooth) > 0
	set[CapSerialRadio] = len(c.SerialRadios) > 0
	var out []string
	for _, k := range []string{CapEth, CapWiFiAP, CapWiFiSTA, CapWiFiMesh, CapWiFiConcurrent, CapBLE, CapSerialRadio} {
		if set[k] {
			out = append(out, k)
		}
	}
	return out
}

// possibleFunctions is what the hardware allows (ADR 0006): manager always,
// ap with an AP-capable radio, bridge with two or more independent links,
// gateway when a foreign radio could be attached.
func (c Caps) possibleFunctions() []string {
	out := []string{FuncManager}
	links := len(c.Ethernet) + len(c.Radios) + len(c.SerialRadios)
	for _, r := range c.Radios {
		if r.Has("AP") {
			out = append(out, FuncAP)
			break
		}
	}
	if links >= 2 {
		out = append(out, FuncBridge)
	}
	if len(c.Bluetooth) > 0 || len(c.SerialRadios) > 0 {
		out = append(out, FuncGateway)
	}
	sort.Strings(out)
	return out
}

// CanServeAndLink reports whether the Box can broadcast an access point and
// keep a WiFi client link at the same time (two radios, or one radio that
// allows AP + managed together).
func (c Caps) CanServeAndLink() bool {
	ap, mgr := 0, 0
	for _, r := range c.Radios {
		if r.Has("AP") && r.Has("managed") && r.Concurrent {
			return true
		}
		if r.Has("AP") {
			ap++
		}
		if r.Has("managed") {
			mgr++
		}
	}
	return len(c.Radios) >= 2 && ap >= 1 && mgr >= 1
}

var (
	wiphyRe = regexp.MustCompile(`^Wiphy (\S+)`)
	itemRe  = regexp.MustCompile(`^\s*\* (.+)$`)
	freqRe  = regexp.MustCompile(`^\s*\* (\d{4}(?:\.\d+)?) MHz`)
	comboRe = regexp.MustCompile(`#\{([^}]*)\}`)
	totalRe = regexp.MustCompile(`total <= (\d+)`)
)

// ParseIWList parses the output of "iw list".
func ParseIWList(out string) []Radio {
	var radios []Radio
	var cur *Radio
	var bands map[string]bool
	section, combo := "", ""
	endCombo := func() {
		if cur != nil && combo != "" && concurrentAPManaged(combo) {
			cur.Concurrent = true
		}
		combo = ""
	}
	flush := func() {
		endCombo()
		if cur == nil {
			return
		}
		for _, b := range []string{"2.4GHz", "5GHz", "6GHz"} {
			if bands[b] {
				cur.Bands = append(cur.Bands, b)
			}
		}
		radios = append(radios, *cur)
	}
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		line := sc.Text()
		if m := wiphyRe.FindStringSubmatch(line); m != nil {
			flush()
			cur, bands, section = &Radio{Phy: m[1]}, map[string]bool{}, ""
			continue
		}
		if cur == nil {
			continue
		}
		trim := strings.TrimSpace(line)
		item := itemRe.FindStringSubmatch(line)
		if item == nil && strings.HasSuffix(trim, ":") {
			endCombo()
			switch trim {
			case "Supported interface modes:":
				section = "modes"
			case "valid interface combinations:":
				section = "combos"
			case "Frequencies:":
				section = "freqs"
			default:
				section = ""
			}
			continue
		}
		switch section {
		case "modes":
			if item != nil {
				cur.Modes = append(cur.Modes, strings.TrimSpace(item[1]))
			} else {
				section = ""
			}
		case "freqs":
			if m := freqRe.FindStringSubmatch(line); m != nil {
				f, _ := strconv.ParseFloat(m[1], 64)
				switch {
				case f < 3000:
					bands["2.4GHz"] = true
				case f >= 5925:
					bands["6GHz"] = true
				default:
					bands["5GHz"] = true
				}
			} else if item == nil {
				section = ""
			}
		case "combos":
			switch {
			case item != nil && strings.HasPrefix(item[1], "#{"):
				endCombo()
				combo = item[1]
			case item == nil && combo != "" && (strings.HasPrefix(trim, "total") || strings.HasPrefix(trim, "#")):
				combo += " " + trim
			default:
				endCombo()
				section = ""
			}
		}
	}
	flush()
	return radios
}

// concurrentAPManaged reads one combination such as
// "#{ managed } <= 1, #{ AP } <= 1, total <= 2, #channels <= 1".
func concurrentAPManaged(combo string) bool {
	hasAP, hasMgr := false, false
	for _, m := range comboRe.FindAllStringSubmatch(combo, -1) {
		for _, t := range strings.Split(m[1], ",") {
			switch strings.TrimSpace(t) {
			case "AP":
				hasAP = true
			case "managed":
				hasMgr = true
			}
		}
	}
	tot := totalRe.FindStringSubmatch(combo)
	if tot == nil {
		return false
	}
	n, _ := strconv.Atoi(tot[1])
	return hasAP && hasMgr && n >= 2
}
