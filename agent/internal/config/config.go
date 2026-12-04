// SPDX-License-Identifier: GPL-3.0-or-later

// Package config reads mmn.conf, the small settings file on the boot
// partition that a user can edit from any computer before first boot.
//
// The format is "key = value" per line; "#" starts a comment. Unknown keys
// are kept so that newer images can add settings without breaking older
// agents.
package config

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"strings"
)

// Mode is how the Box is reached for setup.
type Mode string

const (
	// ModeLAN means the panel is reached only on the local network.
	ModeLAN Mode = "lan"
	// ModeZeroTier means the Box also joins a private ZeroTier network so
	// the panel can be reached from anywhere by the network operator.
	ModeZeroTier Mode = "zerotier"
)

// Config is the parsed mmn.conf.
type Config struct {
	Mode            Mode
	ZeroTierNetwork string
	WiFiCountry     string
	HostnamePrefix  string
	PanelPassword   string // pbkdf2 hash, never a clear-text password
	Extra           map[string]string
}

// Default returns the settings used when mmn.conf is missing.
func Default() Config {
	return Config{Mode: ModeLAN, HostnamePrefix: "mmn", Extra: map[string]string{}}
}

var (
	zeroTierRe = regexp.MustCompile(`^[0-9a-f]{16}$`)
	countryRe  = regexp.MustCompile(`^[A-Z]{2}$`)
	prefixRe   = regexp.MustCompile(`^[a-z][a-z0-9-]{0,15}$`)
)

// Load reads path. A missing file gives the defaults.
func Load(path string) (Config, error) {
	c := Default()
	f, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	line := 0
	for sc.Scan() {
		line++
		k, v, ok := parseLine(sc.Text())
		if !ok {
			continue
		}
		if err := c.set(k, v); err != nil {
			return c, fmt.Errorf("%s:%d: %w", path, line, err)
		}
	}
	return c, sc.Err()
}

func parseLine(s string) (key, value string, ok bool) {
	if i := strings.Index(s, "#"); i >= 0 {
		s = s[:i]
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return "", "", false
	}
	k, v, found := strings.Cut(s, "=")
	if !found {
		return "", "", false
	}
	return strings.ToLower(strings.TrimSpace(k)), strings.TrimSpace(v), true
}

func (c *Config) set(k, v string) error {
	switch k {
	case "mode":
		if v == "" {
			return nil
		}
		m := Mode(strings.ToLower(v))
		if m != ModeLAN && m != ModeZeroTier {
			return fmt.Errorf("mode must be lan or zerotier, got %q", v)
		}
		c.Mode = m
	case "zerotier_network":
		v = strings.ToLower(v)
		if v != "" && !zeroTierRe.MatchString(v) {
			return fmt.Errorf("zerotier_network must be 16 hex characters")
		}
		c.ZeroTierNetwork = v
	case "wifi_country":
		v = strings.ToUpper(v)
		if v != "" && !countryRe.MatchString(v) {
			return fmt.Errorf("wifi_country must be a two-letter code such as PL")
		}
		c.WiFiCountry = v
	case "hostname_prefix":
		if v == "" {
			return nil
		}
		if !prefixRe.MatchString(v) {
			return fmt.Errorf("hostname_prefix must be lower-case letters, digits or '-'")
		}
		c.HostnamePrefix = v
	case "panel_password_hash":
		c.PanelPassword = v
	default:
		c.Extra[k] = v
	}
	return nil
}

// ValidZeroTierNetwork reports whether id looks like a ZeroTier network ID.
func ValidZeroTierNetwork(id string) bool { return zeroTierRe.MatchString(id) }

// ValidCountry reports whether cc is a two-letter upper-case country code.
func ValidCountry(cc string) bool { return countryRe.MatchString(cc) }

// Update rewrites the given keys in the file at path, keeping comments and
// other lines. Keys that are not in the file are appended.
func Update(path string, values map[string]string) error {
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	done := map[string]bool{}
	var out []string
	if len(data) > 0 {
		for _, l := range strings.Split(strings.TrimRight(string(data), "\n"), "\n") {
			k, _, ok := parseLine(l)
			if v, want := values[k]; ok && want {
				l = k + " = " + v
				done[k] = true
			}
			out = append(out, l)
		}
	}
	for k, v := range values {
		if !done[k] {
			out = append(out, k+" = "+v)
		}
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(strings.Join(out, "\n")+"\n"), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
