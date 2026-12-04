// SPDX-License-Identifier: GPL-3.0-or-later

package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, s string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "mmn.conf")
	if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadMissingGivesDefaults(t *testing.T) {
	c, err := Load(filepath.Join(t.TempDir(), "nope"))
	if err != nil || c.Mode != ModeLAN || c.HostnamePrefix != "mmn" {
		t.Fatalf("got %+v, %v", c, err)
	}
}

func TestLoad(t *testing.T) {
	p := write(t, "# comment\nmode = ZeroTier  # inline\nzerotier_network = 8056C2E21C000001\nwifi_country = pl\nfuture_key = x\n")
	c, err := Load(p)
	if err != nil {
		t.Fatal(err)
	}
	if c.Mode != ModeZeroTier || c.ZeroTierNetwork != "8056c2e21c000001" || c.WiFiCountry != "PL" || c.Extra["future_key"] != "x" {
		t.Fatalf("got %+v", c)
	}
}

func TestLoadRejectsBadValues(t *testing.T) {
	for _, s := range []string{"mode = mesh", "zerotier_network = 123", "wifi_country = POL", "hostname_prefix = Bad_Name"} {
		if _, err := Load(write(t, s)); err == nil {
			t.Errorf("%q: expected error", s)
		}
	}
}

func TestUpdateKeepsComments(t *testing.T) {
	p := write(t, "# keep me\nmode = lan\nwifi_country =\n")
	if err := Update(p, map[string]string{"wifi_country": "DE", "zerotier_network": "8056c2e21c000001"}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	s := string(b)
	for _, want := range []string{"# keep me", "mode = lan", "wifi_country = DE", "zerotier_network = 8056c2e21c000001"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in:\n%s", want, s)
		}
	}
}
