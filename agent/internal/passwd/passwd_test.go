// SPDX-License-Identifier: GPL-3.0-or-later

package passwd

import "testing"

func TestHashCheck(t *testing.T) {
	h, err := hashWith("correct horse", []byte("0123456789abcdef"), 10_000)
	if err != nil {
		t.Fatal(err)
	}
	if !Valid(h) || !Check(h, "correct horse") || Check(h, "wrong horse") {
		t.Fatalf("check failed for %s", h)
	}
	if _, err := Hash("short"); err == nil {
		t.Fatal("short password accepted")
	}
	for _, bad := range []string{"", "plain", "pbkdf2-sha256$1$AA$AA", "bcrypt$x$y$z"} {
		if Valid(bad) || Check(bad, "x") {
			t.Errorf("%q accepted", bad)
		}
	}
}

// Python reference (hashlib.pbkdf2_hmac) so the image generator and the
// agent agree on the format.
func TestKnownVector(t *testing.T) {
	const h = "pbkdf2-sha256$10000$MDEyMzQ1Njc4OWFiY2RlZg$TI2grtvV1HW5nz2rBY4tctlrmOj5bZs0dw9j8NHpRRc"
	if !Check(h, "correct horse") {
		got, _ := hashWith("correct horse", []byte("0123456789abcdef"), 10_000)
		t.Fatalf("known vector mismatch, agent computes %s", got)
	}
}
