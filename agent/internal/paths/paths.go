// SPDX-License-Identifier: GPL-3.0-or-later

// Package paths holds the file locations the agent uses on a Box.
//
// Every path hangs off a Root so the agent can run against a fake root
// directory in tests and on a developer laptop.
package paths

import "path/filepath"

// Paths are the locations of the agent's files.
type Paths struct {
	Root string
}

// New returns paths under root ("/" on a real Box).
func New(root string) Paths {
	if root == "" {
		root = "/"
	}
	return Paths{Root: root}
}

func (p Paths) join(parts ...string) string {
	return filepath.Join(append([]string{p.Root}, parts...)...)
}

// BootDir is the FAT boot partition that users can edit from any computer.
func (p Paths) BootDir() string { return p.join("boot", "firmware") }

// BootConfig is the user-editable settings file on the boot partition.
func (p Paths) BootConfig() string { return p.join("boot", "firmware", "mmn.conf") }

// ProvisionFile is the one-time provisioning file on the boot partition.
func (p Paths) ProvisionFile() string { return p.join("boot", "firmware", "mmn", "provision.json") }

// StateDir holds the agent's private state (keys, secrets, state.json).
func (p Paths) StateDir() string { return p.join("var", "lib", "mmn") }

// NodeKey is the node's ed25519 private key.
func (p Paths) NodeKey() string { return p.join("var", "lib", "mmn", "identity", "node.key") }

// StoreKey is the key that encrypts the local secret store.
func (p Paths) StoreKey() string { return p.join("var", "lib", "mmn", "keys", "store.key") }

// Secrets is the encrypted secret store.
func (p Paths) Secrets() string { return p.join("var", "lib", "mmn", "secrets.enc") }

// State is the agent's non-secret state.
func (p Paths) State() string { return p.join("var", "lib", "mmn", "state.json") }

// Proc returns a path inside /proc (used to read routes and ARP).
func (p Paths) Proc(name string) string { return p.join("proc", name) }

// Sys returns a path inside /sys.
func (p Paths) Sys(parts ...string) string { return p.join(append([]string{"sys"}, parts...)...) }

// Etc returns a path inside /etc.
func (p Paths) Etc(name string) string { return p.join("etc", name) }
