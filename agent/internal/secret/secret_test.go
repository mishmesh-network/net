// SPDX-License-Identifier: GPL-3.0-or-later

package secret

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestRoundTripAndEncryption(t *testing.T) {
	dir := t.TempDir()
	s, err := Open(filepath.Join(dir, "secrets.enc"), filepath.Join(dir, "keys", "store.key"))
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Set(map[string]string{"router.password": "changeme123", "router.user": "admin"}); err != nil {
		t.Fatal(err)
	}
	blob, _ := os.ReadFile(filepath.Join(dir, "secrets.enc"))
	if bytes.Contains(blob, []byte("changeme123")) {
		t.Fatal("password stored in clear text")
	}
	s2, err := Open(filepath.Join(dir, "secrets.enc"), filepath.Join(dir, "keys", "store.key"))
	if err != nil {
		t.Fatal(err)
	}
	v, ok, err := s2.Get("router.password")
	if err != nil || !ok || v != "changeme123" {
		t.Fatalf("got %q %v %v", v, ok, err)
	}
	if err := s2.Set(map[string]string{"router.password": ""}); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := s2.Get("router.password"); ok {
		t.Fatal("delete failed")
	}
}

func TestWrongKeyFails(t *testing.T) {
	dir := t.TempDir()
	s, _ := Open(filepath.Join(dir, "s.enc"), filepath.Join(dir, "a.key"))
	_ = s.Set(map[string]string{"x": "y"})
	other, _ := Open(filepath.Join(dir, "s.enc"), filepath.Join(dir, "b.key"))
	if _, _, err := other.Get("x"); err == nil {
		t.Fatal("expected decryption error with another key")
	}
}

// A store sealed by releases up to 0.0.2 (AAD "mmn-secrets-v1") must still
// open, and must be re-sealed with the current AAD on first read.
func TestLegacyStoreIsMigrated(t *testing.T) {
	dir := t.TempDir()
	path, keyPath := filepath.Join(dir, "secrets.enc"), filepath.Join(dir, "secrets.key")
	s, err := Open(path, keyPath)
	if err != nil {
		t.Fatal(err)
	}
	saved := aad
	aad = legacyAAD
	if err := s.Set(map[string]string{"router_password": "pw"}); err != nil {
		aad = saved
		t.Fatal(err)
	}
	aad = saved
	old, _ := os.ReadFile(path)

	v, ok, err := s.Get("router_password")
	if err != nil || !ok || v != "pw" {
		t.Fatalf("legacy read: %q %v %v", v, ok, err)
	}
	now, _ := os.ReadFile(path)
	if bytes.Equal(old, now) {
		t.Fatal("legacy store was not re-sealed")
	}
	aad = legacyAAD
	_, _, err = s.Get("router_password")
	aad = saved
	if err == nil {
		t.Fatal("re-sealed store still opens with the legacy AAD")
	}
	if v, _, err := s.Get("router_password"); err != nil || v != "pw" {
		t.Fatalf("after re-seal: %q %v", v, err)
	}
}
