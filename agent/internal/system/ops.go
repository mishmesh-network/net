// SPDX-License-Identifier: GPL-3.0-or-later

package system

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// APConnection is the NetworkManager connection name of the MishMesh access point.
const APConnection = "mm-ap"

// Ops are the OS operations, built on a Runner.
type Ops struct {
	R Runner
}

// SetWiFiCountry sets the regulatory domain and unblocks WiFi.
func (o Ops) SetWiFiCountry(ctx context.Context, cc string) error {
	if _, err := o.R.Run(ctx, "raspi-config", "nonint", "do_wifi_country", cc); err != nil {
		if _, err2 := o.R.Run(ctx, "iw", "reg", "set", cc); err2 != nil {
			return err2
		}
	}
	_, _ = o.R.Run(ctx, "rfkill", "unblock", "wifi")
	_, _ = o.R.Run(ctx, "nmcli", "radio", "wifi", "on")
	return nil
}

// EnableZeroTier starts ZeroTier and joins network.
func (o Ops) EnableZeroTier(ctx context.Context, network string) error {
	if _, err := o.R.Run(ctx, "systemctl", "enable", "--now", "zerotier-one.service"); err != nil {
		return err
	}
	_, err := o.R.Run(ctx, "zerotier-cli", "join", network)
	return err
}

// DisableZeroTier stops ZeroTier so a LAN-only Box makes no outside connections.
func (o Ops) DisableZeroTier(ctx context.Context) error {
	_, err := o.R.Run(ctx, "systemctl", "disable", "--now", "zerotier-one.service")
	return err
}

// ZeroTierInfo is what ZeroTier reports.
type ZeroTierInfo struct {
	Online   bool     `json:"online"`
	NodeID   string   `json:"node_id,omitempty"`
	Network  string   `json:"network,omitempty"`
	Status   string   `json:"status,omitempty"` // OK, ACCESS_DENIED, REQUESTING_CONFIGURATION, ...
	Addrs    []string `json:"addresses,omitempty"`
	ErrorMsg string   `json:"error,omitempty"`
}

// ZeroTier reads node and network status from zerotier-cli.
func (o Ops) ZeroTier(ctx context.Context, network string) ZeroTierInfo {
	zi := ZeroTierInfo{Network: network}
	out, err := o.R.Run(ctx, "zerotier-cli", "-j", "info")
	if err != nil {
		zi.ErrorMsg = "ZeroTier is not running"
		return zi
	}
	var info struct {
		Address string `json:"address"`
		Online  bool   `json:"online"`
	}
	if json.Unmarshal([]byte(out), &info) == nil {
		zi.NodeID, zi.Online = info.Address, info.Online
	}
	out, err = o.R.Run(ctx, "zerotier-cli", "-j", "listnetworks")
	if err != nil {
		return zi
	}
	var nets []struct {
		NWID              string   `json:"nwid"`
		Status            string   `json:"status"`
		AssignedAddresses []string `json:"assignedAddresses"`
	}
	if json.Unmarshal([]byte(out), &nets) == nil {
		for _, n := range nets {
			if n.NWID == network {
				zi.Status, zi.Addrs = n.Status, n.AssignedAddresses
			}
		}
	}
	return zi
}

// SetHostname writes /etc/hostname and /etc/hosts through hostnamectl when
// available, else through the hostname command.
func (o Ops) SetHostname(ctx context.Context, name string) error {
	if _, err := o.R.Run(ctx, "hostnamectl", "set-hostname", name); err == nil {
		return nil
	}
	_, err := o.R.Run(ctx, "hostname", name)
	return err
}

// StartAP creates (or replaces) the MishMesh access point on iface. Clients get
// addresses from NetworkManager's shared mode (10.42.0.0/24, NAT to the
// uplink), which works without touching the stock router.
func (o Ops) StartAP(ctx context.Context, iface, ssid, psk string, band string) error {
	_, _ = o.R.Run(ctx, "nmcli", "connection", "delete", APConnection)
	if band == "" {
		band = "bg"
	}
	if _, err := o.R.Run(ctx, "nmcli", "connection", "add", "type", "wifi", "ifname", iface,
		"con-name", APConnection, "autoconnect", "yes", "ssid", ssid,
		"802-11-wireless.mode", "ap", "802-11-wireless.band", band,
		"ipv4.method", "shared", "ipv6.method", "shared",
		"wifi-sec.key-mgmt", "wpa-psk", "wifi-sec.proto", "rsn", "wifi-sec.pairwise", "ccmp",
		"wifi-sec.psk", psk); err != nil {
		return err
	}
	_, err := o.R.Run(ctx, "nmcli", "connection", "up", APConnection)
	return err
}

// StopAP removes the MishMesh access point.
func (o Ops) StopAP(ctx context.Context) error {
	_, err := o.R.Run(ctx, "nmcli", "connection", "delete", APConnection)
	return err
}

// JoinWiFi connects iface as a client (the "manager" role) to ssid.
func (o Ops) JoinWiFi(ctx context.Context, iface, ssid, psk string) error {
	args := []string{"device", "wifi", "connect", ssid, "ifname", iface}
	if psk != "" {
		args = append(args, "password", psk)
	}
	_, err := o.R.Run(ctx, "nmcli", args...)
	return err
}

// WiFiNetwork is one network seen in a scan.
type WiFiNetwork struct {
	SSID     string `json:"ssid"`
	Signal   int    `json:"signal"`
	Security string `json:"security"`
}

// ScanWiFi lists networks seen by NetworkManager.
func (o Ops) ScanWiFi(ctx context.Context) ([]WiFiNetwork, error) {
	out, err := o.R.Run(ctx, "nmcli", "-t", "-f", "SSID,SIGNAL,SECURITY", "device", "wifi", "list", "--rescan", "yes")
	if err != nil {
		return nil, err
	}
	var list []WiFiNetwork
	seen := map[string]bool{}
	for _, l := range strings.Split(out, "\n") {
		f := splitTerse(l)
		if len(f) < 3 || f[0] == "" || seen[f[0]] {
			continue
		}
		seen[f[0]] = true
		var sig int
		_, _ = fmt.Sscanf(f[1], "%d", &sig)
		list = append(list, WiFiNetwork{SSID: f[0], Signal: sig, Security: f[2]})
	}
	return list, nil
}

// splitTerse splits nmcli -t output, honouring "\:" escapes.
func splitTerse(l string) []string {
	var out []string
	var cur strings.Builder
	for i := 0; i < len(l); i++ {
		switch {
		case l[i] == '\\' && i+1 < len(l):
			i++
			cur.WriteByte(l[i])
		case l[i] == ':':
			out = append(out, cur.String())
			cur.Reset()
		default:
			cur.WriteByte(l[i])
		}
	}
	return append(out, cur.String())
}

// EnableSSH starts the SSH server.
func (o Ops) EnableSSH(ctx context.Context) error {
	_, err := o.R.Run(ctx, "systemctl", "enable", "--now", "ssh.service")
	return err
}
