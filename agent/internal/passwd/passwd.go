// SPDX-License-Identifier: GPL-3.0-or-later

// Package passwd hashes and checks the web panel password.
//
// Format: "pbkdf2-sha256$<iterations>$<salt b64>$<hash b64>" (standard
// base64 without padding). The same format is written by the image
// generator into provision.json, so a personal image can ship with a panel
// password that is never stored in clear text.
package passwd

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Iterations is the PBKDF2 work factor for new hashes (OWASP 2023).
const Iterations = 600_000

// MinLength is the minimum panel password length.
const MinLength = 10

var b64 = base64.RawStdEncoding

// Hash returns a new hash string for password.
func Hash(password string) (string, error) {
	if len(password) < MinLength {
		return "", fmt.Errorf("password must have at least %d characters", MinLength)
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	return hashWith(password, salt, Iterations)
}

func hashWith(password string, salt []byte, iter int) (string, error) {
	h, err := pbkdf2.Key(sha256.New, password, salt, iter, 32)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("pbkdf2-sha256$%d$%s$%s", iter, b64.EncodeToString(salt), b64.EncodeToString(h)), nil
}

// ErrFormat means the stored hash cannot be parsed.
var ErrFormat = errors.New("unsupported password hash format")

// Valid reports whether encoded is a hash this package can check.
func Valid(encoded string) bool {
	_, _, _, err := parse(encoded)
	return err == nil
}

func parse(encoded string) (iter int, salt, sum []byte, err error) {
	p := strings.Split(encoded, "$")
	if len(p) != 4 || p[0] != "pbkdf2-sha256" {
		return 0, nil, nil, ErrFormat
	}
	iter, err = strconv.Atoi(p[1])
	if err != nil || iter < 10_000 || iter > 10_000_000 {
		return 0, nil, nil, ErrFormat
	}
	if salt, err = b64.DecodeString(p[2]); err != nil || len(salt) < 8 {
		return 0, nil, nil, ErrFormat
	}
	if sum, err = b64.DecodeString(p[3]); err != nil || len(sum) != 32 {
		return 0, nil, nil, ErrFormat
	}
	return iter, salt, sum, nil
}

// Check reports whether password matches encoded.
func Check(encoded, password string) bool {
	iter, salt, sum, err := parse(encoded)
	if err != nil {
		return false
	}
	got, err := pbkdf2.Key(sha256.New, password, salt, iter, 32)
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(got, sum) == 1
}
