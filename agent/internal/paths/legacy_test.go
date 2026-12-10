// SPDX-License-Identifier: GPL-3.0-or-later

package paths

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateLegacy(t *testing.T) {
	root := t.TempDir()
	p := New(root)
	write := func(rel, body string) {
		f := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("boot/firmware/mmn.conf", "mode = lan\n")
	write("boot/firmware/mmn/provision.json", "{}")
	write("var/lib/mmn/identity/node.key", "key")
	write("var/lib/mm/state.json", "{}") // new state dir already there: old one is kept
	if err := p.MigrateLegacy(); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{p.BootConfig(), p.ProvisionFile(), filepath.Join(root, "var/lib/mmn/identity/node.key")} {
		if _, err := os.Stat(f); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "boot/firmware/mmn.conf")); err == nil {
		t.Error("old mmn.conf still there")
	}
	if err := p.MigrateLegacy(); err != nil { // second run is a no-op
		t.Fatal(err)
	}
}
