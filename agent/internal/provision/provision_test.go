// SPDX-License-Identifier: GPL-3.0-or-later

package provision

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

const fixtures = "../../../provisioning/tests/fixtures"

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(fixtures, name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// fakeDisk writes a 2 MiB "disk" with the given slot.
func fakeDisk(t *testing.T, slot []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "disk.img")
	disk := make([]byte, 2<<20)
	copy(disk[SlotOffset:], slot)
	if err := os.WriteFile(path, disk, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestFileFixtures(t *testing.T) {
	for _, name := range []string{"router.json", "zerotier.json"} {
		p, err := decode(fixture(t, name))
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if p.V != 1 {
			t.Fatalf("%s: v=%d", name, p.V)
		}
	}
	if _, err := decode(fixture(t, "bad-unknown-field.json")); err == nil {
		t.Fatal("unknown field accepted")
	}
}

func TestSlotRoundTripAndClear(t *testing.T) {
	p, err := decode(fixture(t, "router.json"))
	if err != nil {
		t.Fatal(err)
	}
	slot, err := EncodeSlot(p)
	if err != nil {
		t.Fatal(err)
	}
	disk := fakeDisk(t, slot)
	file := filepath.Join(t.TempDir(), "provision.json")
	if err := os.WriteFile(file, fixture(t, "zerotier.json"), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := Load(disk, file)
	if err != nil {
		t.Fatal(err)
	}
	if got.Source != SourceSlot || got.Router.Password != "changeme123" {
		t.Fatalf("slot should win: %+v", got)
	}
	if err := Clear(disk, ""); err != nil {
		t.Fatal(err)
	}
	got, err = Load(disk, file)
	if err != nil || got.Source != SourceFile || got.EffectiveMode() != "zerotier" {
		t.Fatalf("file fallback: %v %+v", err, got)
	}
	if err := Clear(disk, file); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(disk, file); !errors.Is(err, ErrNone) {
		t.Fatalf("want ErrNone, got %v", err)
	}
}

func TestPythonSlotIsReadable(t *testing.T) {
	// provisioning/tools/mmn_image.py writes the same layout; this fixture
	// is produced by `mmn_image.py slot router.json router.slot` in CI.
	b, err := os.ReadFile(filepath.Join(fixtures, "router.slot"))
	if errors.Is(err, os.ErrNotExist) {
		t.Skip("router.slot not generated")
	}
	if err != nil {
		t.Fatal(err)
	}
	p, err := DecodeSlot(b)
	if err != nil || p.Router.IP != "192.168.1.1" {
		t.Fatalf("%v %+v", err, p)
	}
}

func TestMACAndExpiry(t *testing.T) {
	p, _ := decode(fixture(t, "router.json"))
	cases := map[string]bool{
		"a4:2b:b0:11:22:33": true,
		"A4-2B-B0-11-22-35": true,
		"a4:2b:b0:11:22:38": false,
		"00:2b:b0:11:22:33": false,
		"garbage":           false,
	}
	for mac, want := range cases {
		if got := p.MACMatches(mac); got != want {
			t.Errorf("%s: got %v", mac, got)
		}
	}
	if p.Expired(time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)) {
		t.Error("expired too early")
	}
	if !p.Expired(time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)) {
		t.Error("not expired")
	}
}

func TestValidateRejects(t *testing.T) {
	base := func() *Provision {
		p, _ := decode(fixture(t, "router.json"))
		return p
	}
	bad := []func(*Provision){
		func(p *Provision) { p.V = 2 },
		func(p *Provision) { p.ID = "short" },
		func(p *Provision) { p.Router = nil },
		func(p *Provision) { p.Router.IP = "::1" },
		func(p *Provision) { p.Mode = "zerotier" },
		func(p *Provision) { p.NotAfter = p.Created },
		func(p *Provision) { p.WiFi.Country = "pl" },
	}
	for i, mut := range bad {
		p := base()
		mut(p)
		if p.Validate() == nil {
			t.Errorf("case %d accepted", i)
		}
	}
}
