// SPDX-License-Identifier: GPL-3.0-or-later

// Package router finds the user's stock router on the local network, checks
// that it answers and, where possible, that the login works.
//
// Changing the router's settings is the job of the router drivers
// (drivers/, Python + Playwright). This package only probes and hands over.
package router

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"regexp"
	"strings"
	"time"
)

// Fingerprint is what the router's web interface tells about itself.
type Fingerprint struct {
	IP        string `json:"ip"`
	MAC       string `json:"mac,omitempty"`
	Reachable bool   `json:"reachable"`
	URL       string `json:"url,omitempty"`
	Status    int    `json:"status,omitempty"`
	Title     string `json:"title,omitempty"`
	Server    string `json:"server,omitempty"`
	BasicAuth string `json:"basic_auth_realm,omitempty"`
	Error     string `json:"error,omitempty"`
}

// LoginResult says whether the credentials were accepted.
type LoginResult string

const (
	LoginOK      LoginResult = "ok"
	LoginFailed  LoginResult = "rejected"
	LoginUnknown LoginResult = "unknown" // form-based login: only a driver can tell
)

// ErrNotLocal means the address is not on a private network.
var ErrNotLocal = errors.New("router address must be a private (local) IPv4 address")

// CheckLocal accepts only private, link-local or CGNAT IPv4 addresses, so the
// panel cannot be used to probe hosts on the internet.
func CheckLocal(ip string) (netip.Addr, error) {
	a, err := netip.ParseAddr(strings.TrimSpace(ip))
	if err != nil || !a.Is4() {
		return netip.Addr{}, ErrNotLocal
	}
	cgnat := netip.MustParsePrefix("100.64.0.0/10")
	if a.IsPrivate() || a.IsLinkLocalUnicast() || cgnat.Contains(a) {
		return a, nil
	}
	return netip.Addr{}, ErrNotLocal
}

// DefaultGateway reads the IPv4 default gateway from /proc/net/route.
func DefaultGateway(procRoute string) (string, error) {
	f, err := os.Open(procRoute)
	if err != nil {
		return "", err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fs := strings.Fields(sc.Text())
		if len(fs) < 3 || fs[1] != "00000000" || fs[2] == "00000000" {
			continue
		}
		var gw uint32
		if _, err := fmt.Sscanf(fs[2], "%x", &gw); err != nil {
			continue
		}
		b := make([]byte, 4)
		binary.LittleEndian.PutUint32(b, gw)
		return net.IP(b).String(), nil
	}
	return "", errors.New("no default route")
}

// MACOf returns the MAC address of ip from /proc/net/arp.
func MACOf(procARP, ip string) string {
	b, err := os.ReadFile(procARP)
	if err != nil {
		return ""
	}
	for _, l := range strings.Split(string(b), "\n") {
		fs := strings.Fields(l)
		if len(fs) >= 4 && fs[0] == ip && fs[3] != "00:00:00:00:00:00" {
			return strings.ToLower(fs[3])
		}
	}
	return ""
}

var titleRe = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

// Client returns the HTTP client used for routers. Stock routers use
// self-signed certificates, so TLS is not verified; the address is
// restricted to the local network by CheckLocal.
func Client(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // local stock routers
			Proxy:           nil,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// Probe looks at the router's web interface over HTTP, then HTTPS.
func Probe(ctx context.Context, c *http.Client, ip string) Fingerprint {
	fp := Fingerprint{IP: ip}
	if _, err := CheckLocal(ip); err != nil {
		fp.Error = err.Error()
		return fp
	}
	var lastErr error
	for _, scheme := range []string{"http", "https"} {
		u := scheme + "://" + ip + "/"
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
		resp, err := c.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		fp = fillFromResponse(fp, u, resp)
		resp.Body.Close()
		return fp
	}
	if lastErr != nil {
		fp.Error = lastErr.Error()
	}
	return fp
}

func fillFromResponse(fp Fingerprint, u string, resp *http.Response) Fingerprint {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 256<<10))
	fp.Reachable, fp.URL, fp.Status = true, u, resp.StatusCode
	fp.Server = resp.Header.Get("Server")
	if m := titleRe.FindSubmatch(body); m != nil {
		fp.Title = strings.TrimSpace(string(m[1]))
	}
	if wa := resp.Header.Get("WWW-Authenticate"); strings.HasPrefix(strings.ToLower(wa), "basic") {
		fp.BasicAuth = realm(wa)
		if fp.BasicAuth == "" {
			fp.BasicAuth = "basic"
		}
	}
	return fp
}

func realm(h string) string {
	m := regexp.MustCompile(`realm="([^"]*)"`).FindStringSubmatch(h)
	if m == nil {
		return ""
	}
	return m[1]
}

// CheckLogin tries the credentials when the router uses HTTP basic auth.
// Routers with a login form need a driver; the result is then LoginUnknown.
func CheckLogin(ctx context.Context, c *http.Client, fp Fingerprint, user, pass string) LoginResult {
	if !fp.Reachable || fp.BasicAuth == "" {
		return LoginUnknown
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, fp.URL, nil)
	req.SetBasicAuth(user, pass)
	resp, err := c.Do(req)
	if err != nil {
		return LoginUnknown
	}
	resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return LoginFailed
	}
	return LoginOK
}

// NormalizeMAC lower-cases a MAC and uses ":" separators.
func NormalizeMAC(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	return strings.ReplaceAll(s, "-", ":")
}

// MACNear reports whether observed is the bound router: same OUI and the
// lower 24 bits within tol (a router's LAN MAC is often the label MAC plus a
// small offset). Same rule as provision.Provision.MACMatches.
func MACNear(bound, observed string, tol int) bool {
	want, err1 := net.ParseMAC(NormalizeMAC(bound))
	got, err2 := net.ParseMAC(NormalizeMAC(observed))
	if err1 != nil || err2 != nil || len(want) != 6 || len(got) != 6 {
		return false
	}
	if want[0] != got[0] || want[1] != got[1] || want[2] != got[2] {
		return false
	}
	a := int(want[3])<<16 | int(want[4])<<8 | int(want[5])
	b := int(got[3])<<16 | int(got[4])<<8 | int(got[5])
	d := a - b
	if d < 0 {
		d = -d
	}
	return d <= tol
}
