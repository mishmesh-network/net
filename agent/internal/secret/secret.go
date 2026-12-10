// SPDX-License-Identifier: GPL-3.0-or-later

// Package secret is the Box's small encrypted store for router credentials
// and other secrets.
//
// The store is a JSON map encrypted with AES-256-GCM. The key is generated
// on the device at first boot (never shipped in the image) and kept in a
// 0600 file readable only by root.
//
// Threat model, stated honestly: this protects secrets in backups, copied
// state directories and support bundles. It does not protect against
// someone with root on the Box or with the SD card in hand, because the key
// sits on the same card. A secure element (ATECC608B / TPM 2.0) is planned
// to close that gap.
package secret

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
)

const keySize = 32

// aad is the additional authenticated data bound to every sealed store.
// legacyAAD is what releases up to 0.0.2 used; stores sealed with it are
// still opened and are re-sealed with aad on first read.
var (
	aad       = []byte("mm-secrets-v1")
	legacyAAD = []byte("mmn-secrets-v1")
)

// Store is the encrypted secret store.
type Store struct {
	mu      sync.Mutex
	path    string
	keyPath string
}

// Open returns the store at path with its key at keyPath. The key is
// created if missing.
func Open(path, keyPath string) (*Store, error) {
	s := &Store{path: path, keyPath: keyPath}
	if _, err := s.key(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Store) key() ([]byte, error) {
	k, err := os.ReadFile(s.keyPath)
	if err == nil {
		if len(k) != keySize {
			return nil, fmt.Errorf("%s: bad key length", s.keyPath)
		}
		return k, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	k = make([]byte, keySize)
	if _, err := rand.Read(k); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(s.keyPath), 0o700); err != nil {
		return nil, err
	}
	return k, os.WriteFile(s.keyPath, k, 0o600)
}

func (s *Store) load() (map[string]string, error) {
	m := map[string]string{}
	blob, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return m, nil
	}
	if err != nil {
		return nil, err
	}
	gcm, err := s.aead()
	if err != nil {
		return nil, err
	}
	ns := gcm.NonceSize()
	if len(blob) < ns {
		return nil, errors.New("secret store is truncated")
	}
	plain, err := gcm.Open(nil, blob[:ns], blob[ns:], aad)
	legacy := false
	if err != nil {
		var lerr error
		if plain, lerr = gcm.Open(nil, blob[:ns], blob[ns:], legacyAAD); lerr != nil {
			return nil, fmt.Errorf("secret store cannot be decrypted: %w", err)
		}
		legacy = true
	}
	if err := json.Unmarshal(plain, &m); err != nil {
		return nil, err
	}
	if legacy {
		if err := s.save(m); err != nil {
			return nil, fmt.Errorf("re-seal legacy secret store: %w", err)
		}
	}
	return m, nil
}

func (s *Store) save(m map[string]string) error {
	plain, err := json.Marshal(m)
	if err != nil {
		return err
	}
	gcm, err := s.aead()
	if err != nil {
		return err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return err
	}
	blob := gcm.Seal(nonce, nonce, plain, aad)
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, blob, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *Store) aead() (cipher.AEAD, error) {
	k, err := s.key()
	if err != nil {
		return nil, err
	}
	b, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(b)
}

// Get returns the secret stored under name.
func (s *Store) Get(name string) (string, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, err := s.load()
	if err != nil {
		return "", false, err
	}
	v, ok := m[name]
	return v, ok, nil
}

// Set stores several secrets at once. An empty value deletes the name.
func (s *Store) Set(values map[string]string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, err := s.load()
	if err != nil {
		return err
	}
	for k, v := range values {
		if v == "" {
			delete(m, k)
		} else {
			m[k] = v
		}
	}
	return s.save(m)
}
