// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"testing"

	"github.com/mishmesh-network/net/agent/internal/config"
	"github.com/mishmesh-network/net/agent/internal/provision"
)

func TestDiskOf(t *testing.T) {
	for in, want := range map[string]string{
		"/dev/mmcblk0p1": "/dev/mmcblk0", "/dev/nvme0n1p1": "/dev/nvme0n1", "/dev/sda1": "/dev/sda", "/dev/root": "",
	} {
		if got := diskOf(in); got != want {
			t.Errorf("diskOf(%s) = %q, want %q", in, got, want)
		}
	}
}

func TestToNode(t *testing.T) {
	tol := 2
	pv := &provision.Provision{
		Router: &provision.Router{IP: "192.168.1.1", User: "admin", Password: "changeme123"},
		Bind:   &provision.Bind{GatewayMAC: "aa:bb:cc:00:00:01", MACTolerance: &tol},
		WiFi:   &provision.WiFi{Country: "PL"},
		Panel:  &provision.Panel{PasswordHash: "pbkdf2-sha256$x"},
	}
	n := toNode(pv)
	if n.Mode != config.ModeLAN || n.RouterPassword != "changeme123" || n.BindTolerance != 2 || n.WiFiCountry != "PL" || n.PanelHash == "" {
		t.Fatalf("%+v", n)
	}
	pv = &provision.Provision{Mode: "zerotier", Remote: &provision.Remote{ZeroTierNetwork: "8056c2e21c000001"}}
	if n := toNode(pv); n.Mode != config.ModeZeroTier || n.ZeroTierNetwork != "8056c2e21c000001" {
		t.Fatalf("%+v", n)
	}
}
