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
