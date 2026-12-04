// SPDX-License-Identifier: GPL-3.0-or-later

package caps

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestParseIWList(t *testing.T) {
	b, err := os.ReadFile("testdata/iw-list-pi4.txt")
	if err != nil {
		t.Fatal(err)
	}
	r := ParseIWList(string(b))
	if len(r) != 2 {
		t.Fatalf("got %d radios", len(r))
	}
	if !r[0].Has("AP") || !r[0].Has("managed") || r[0].Has("mesh point") || !r[0].Concurrent {
		t.Errorf("phy0: %+v", r[0])
	}
	if !reflect.DeepEqual(r[0].Bands, []string{"2.4GHz", "5GHz"}) {
		t.Errorf("phy0 bands %v", r[0].Bands)
	}
	if !r[1].Has("mesh point") || !r[1].Concurrent || !reflect.DeepEqual(r[1].Bands, []string{"5GHz", "6GHz"}) {
		t.Errorf("phy1: %+v", r[1])
	}
}

func mk(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestDetect(t *testing.T) {
	root := t.TempDir()
	mk(t, filepath.Join(root, "sys/class/net/eth0/type"), "1\n")
	mk(t, filepath.Join(root, "sys/class/net/eth0/device/x"), "")
	mk(t, filepath.Join(root, "sys/class/net/wlan0/type"), "1\n")
	mk(t, filepath.Join(root, "sys/class/net/wlan0/device/x"), "")
	mk(t, filepath.Join(root, "sys/class/net/wlan0/phy80211/name"), "phy0\n")
	mk(t, filepath.Join(root, "sys/class/net/zt0/type"), "1\n") // virtual, no device
	mk(t, filepath.Join(root, "sys/class/bluetooth/hci0/x"), "")
	mk(t, filepath.Join(root, "dev/ttyACM0"), "")
	b, _ := os.ReadFile("testdata/iw-list-pi4.txt")
	c := Detect(root, string(b))
	if !reflect.DeepEqual(c.Ethernet, []string{"eth0"}) {
		t.Errorf("ethernet %v", c.Ethernet)
	}
	if !reflect.DeepEqual(c.Radios[0].Interfaces, []string{"wlan0"}) {
		t.Errorf("radio ifaces %v", c.Radios[0].Interfaces)
	}
	wantCaps := []string{CapEth, CapWiFiAP, CapWiFiSTA, CapWiFiMesh, CapWiFiConcurrent, CapBLE, CapSerialRadio}
	if !reflect.DeepEqual(c.Capabilities, wantCaps) {
		t.Errorf("capabilities %v, want %v", c.Capabilities, wantCaps)
	}
	want := []string{FuncAP, FuncBridge, FuncGateway, FuncManager}
	if !reflect.DeepEqual(c.Functions, want) {
		t.Errorf("functions %v, want %v", c.Functions, want)
	}
	if !c.CanServeAndLink() {
		t.Error("expected AP+manager")
	}
}

func TestEthernetOnly(t *testing.T) {
	root := t.TempDir()
	mk(t, filepath.Join(root, "sys/class/net/eth0/type"), "1\n")
	mk(t, filepath.Join(root, "sys/class/net/eth0/device/x"), "")
	c := Detect(root, "")
	if !reflect.DeepEqual(c.Functions, []string{FuncManager}) || c.CanServeAndLink() {
		t.Errorf("ethernet-only Box should only be a manager: %+v", c)
	}
}
