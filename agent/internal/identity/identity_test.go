// SPDX-License-Identifier: GPL-3.0-or-later

package identity

import (
	"crypto/ed25519"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

func TestLoadOrCreateIsStable(t *testing.T) {
	p := filepath.Join(t.TempDir(), "id", "node.key")
	a, created, err := LoadOrCreate(p)
	if err != nil || !created {
		t.Fatalf("create: %v %v", created, err)
	}
	b, created, err := LoadOrCreate(p)
	if err != nil || created {
		t.Fatalf("load: %v %v", created, err)
	}
	if a.ID() != b.ID() {
		t.Fatalf("ID changed: %s vs %s", a.ID(), b.ID())
	}
	if !regexp.MustCompile(`^mmn-[a-z2-7]{10}$`).MatchString(a.ID()) {
		t.Fatalf("bad ID %q", a.ID())
	}
	if st, _ := os.Stat(p); st.Mode().Perm() != 0o600 {
		t.Fatalf("key mode %v", st.Mode())
	}
	msg := []byte("hello")
	if !ed25519.Verify(b.Public, msg, a.Sign(msg)) {
		t.Fatal("signature does not verify")
	}
}
