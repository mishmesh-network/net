// SPDX-License-Identifier: GPL-3.0-or-later

// Package system runs the operating-system commands the agent needs
// (NetworkManager, ZeroTier, hostname, regulatory domain, SSH). Every call
// goes through a Runner so tests and the laptop "fake root" mode can record
// commands instead of running them.
package system

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// Runner runs a command and returns its combined output.
type Runner interface {
	Run(ctx context.Context, name string, args ...string) (string, error)
}

// Exec runs real commands.
type Exec struct{}

// Run implements Runner.
func (Exec) Run(ctx context.Context, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	var out bytes.Buffer
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout, cmd.Stderr = &out, &out
	err := cmd.Run()
	if err != nil {
		return out.String(), fmt.Errorf("%s %s: %w: %s", name, redact(args), err, strings.TrimSpace(out.String()))
	}
	return out.String(), nil
}

// Recorder records commands instead of running them (tests, fake root).
type Recorder struct {
	mu      sync.Mutex
	Calls   []string
	Outputs map[string]string // key: command line prefix
}

// Run implements Runner.
func (r *Recorder) Run(_ context.Context, name string, args ...string) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	line := strings.TrimSpace(name + " " + strings.Join(args, " "))
	r.Calls = append(r.Calls, line)
	for k, v := range r.Outputs {
		if strings.HasPrefix(line, k) {
			return v, nil
		}
	}
	return "", nil
}

// Has reports whether a recorded call starts with prefix.
func (r *Recorder) Has(prefix string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, c := range r.Calls {
		if strings.HasPrefix(c, prefix) {
			return true
		}
	}
	return false
}

// redact hides values that follow secret-looking arguments in error text.
func redact(args []string) string {
	out := make([]string, len(args))
	hide := false
	for i, a := range args {
		if hide {
			out[i], hide = "***", false
			continue
		}
		out[i] = a
		if strings.Contains(a, "psk") || a == "password" {
			hide = true
		}
	}
	return strings.Join(out, " ")
}
