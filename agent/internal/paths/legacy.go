// SPDX-License-Identifier: GPL-3.0-or-later

package paths

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// MigrateLegacy moves files left by releases from before the MMN -> MM
// rename (2026-12-10) to their new names: boot/firmware/mmn.conf,
// boot/firmware/mmn/ and var/lib/mmn/. A new name that already exists
// wins and the old one is left alone. It is safe to call at every start.
func (p Paths) MigrateLegacy() error {
	moves := [][2]string{
		{p.join("boot", "firmware", "mmn.conf"), p.BootConfig()},
		{p.join("boot", "firmware", "mmn"), p.join("boot", "firmware", "mm")},
		{p.join("var", "lib", "mmn"), p.StateDir()},
	}
	var errs []error
	for _, m := range moves {
		if _, err := os.Lstat(m[0]); err != nil {
			continue
		}
		if _, err := os.Lstat(m[1]); err == nil {
			continue
		} else if !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, err)
			continue
		}
		if err := os.Rename(m[0], m[1]); err != nil {
			errs = append(errs, fmt.Errorf("migrate %s: %w", m[0], err))
		}
	}
	return errors.Join(errs...)
}
