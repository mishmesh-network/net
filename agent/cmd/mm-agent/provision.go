// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/mishmesh-network/net/agent/internal/config"
	"github.com/mishmesh-network/net/agent/internal/node"
	"github.com/mishmesh-network/net/agent/internal/paths"
	"github.com/mishmesh-network/net/agent/internal/provision"
)

func init() { loadProvision = readProvision; clearProvision = eraseProvision }

// bootDisk returns the whole disk that holds /boot/firmware (for the
// provisioning slot), or "" when running against a fake root.
func bootDisk(p paths.Paths) string {
	if p.Root != "/" {
		return ""
	}
	f, err := os.Open("/proc/mounts")
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fs := strings.Fields(sc.Text())
		if len(fs) >= 2 && fs[1] == "/boot/firmware" {
			return diskOf(fs[0])
		}
	}
	return ""
}

var (
	partPRe   = regexp.MustCompile(`^(/dev/(?:mmcblk|nvme|loop)\S*?\d)p\d+$`)
	partNumRe = regexp.MustCompile(`^(/dev/[a-z]+)\d+$`)
)

// diskOf maps a partition device to its disk: /dev/mmcblk0p1 -> /dev/mmcblk0,
// /dev/sda1 -> /dev/sda.
func diskOf(part string) string {
	if m := partPRe.FindStringSubmatch(part); m != nil {
		return m[1]
	}
	if m := partNumRe.FindStringSubmatch(part); m != nil {
		return m[1]
	}
	return ""
}

func readProvision(p paths.Paths) (*node.Provisioned, error) {
	pv, err := provision.Load(bootDisk(p), p.ProvisionFile())
	if errors.Is(err, provision.ErrNone) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if pv.Expired(time.Now()) {
		_ = eraseProvision(p)
		return nil, errors.New("provisioning data expired (not_after " + pv.NotAfter.Format(time.RFC3339) + "), ignored and erased")
	}
	return toNode(pv), nil
}

// toNode maps provision.v1 to the agent's view.
func toNode(pv *provision.Provision) *node.Provisioned {
	out := &node.Provisioned{}
	switch pv.EffectiveMode() {
	case "zerotier":
		out.Mode = config.ModeZeroTier
	default: // "router" and "lan": the panel stays on the local network
		out.Mode = config.ModeLAN
	}
	if pv.Remote != nil {
		out.ZeroTierNetwork = pv.Remote.ZeroTierNetwork
	}
	if pv.WiFi != nil {
		out.WiFiCountry = pv.WiFi.Country
	}
	if pv.Panel != nil {
		out.PanelHash = pv.Panel.PasswordHash
	}
	if r := pv.Router; r != nil {
		out.RouterIP, out.RouterUser, out.RouterPassword = r.IP, r.User, r.Password
	}
	if b := pv.Bind; b != nil {
		out.BindMAC = b.GatewayMAC
		out.BindTolerance = provision.DefaultMACTolerance
		if b.MACTolerance != nil {
			out.BindTolerance = *b.MACTolerance
		}
	}
	return out
}

func eraseProvision(p paths.Paths) error {
	dev := bootDisk(p)
	file := p.ProvisionFile()
	if _, err := os.Stat(filepath.Dir(file)); err != nil {
		file = ""
	}
	return provision.Clear(dev, file)
}
