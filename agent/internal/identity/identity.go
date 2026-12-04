// SPDX-License-Identifier: GPL-3.0-or-later

// Package identity creates and loads the node's ed25519 key and derives the
// human-readable node ID from it.
//
// Pre-alpha: the key lives in a 0600 file. Later versions move it into a
// secure element (ATECC608B or TPM 2.0), see docs/architecture/security.md.
package identity

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Identity is a node key pair and the derived IDs.
type Identity struct {
	Public  ed25519.PublicKey
	private ed25519.PrivateKey
}

var enc = base32.StdEncoding.WithPadding(base32.NoPadding)

// ID is the stable node ID, e.g. "mmn-k3vq7x2a9d" (lower-case base32 of
// the SHA-256 of the public key, 10 characters).
func (i Identity) ID() string { return "mmn-" + i.Suffix(10) }

// Suffix returns the first n characters of the ID body; Suffix(4) is used
// for hostnames and SSIDs (mmn-k3vq, MMN-K3VQ).
func (i Identity) Suffix(n int) string {
	sum := sha256.Sum256(i.Public)
	s := strings.ToLower(enc.EncodeToString(sum[:]))
	if n > len(s) {
		n = len(s)
	}
	return s[:n]
}

// Sign signs msg with the node key.
func (i Identity) Sign(msg []byte) []byte { return ed25519.Sign(i.private, msg) }

// LoadOrCreate loads the key at path or creates a new one.
func LoadOrCreate(path string) (Identity, bool, error) {
	b, err := os.ReadFile(path)
	if err == nil {
		if len(b) != ed25519.SeedSize {
			return Identity{}, false, fmt.Errorf("%s: bad key length %d", path, len(b))
		}
		priv := ed25519.NewKeyFromSeed(b)
		return Identity{Public: priv.Public().(ed25519.PublicKey), private: priv}, false, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return Identity{}, false, err
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return Identity{}, false, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return Identity{}, false, err
	}
	if err := os.WriteFile(path, priv.Seed(), 0o600); err != nil {
		return Identity{}, false, err
	}
	return Identity{Public: pub, private: priv}, true, nil
}
