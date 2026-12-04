// SPDX-License-Identifier: GPL-3.0-or-later

package router

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCheckLocal(t *testing.T) {
	for _, ok := range []string{"192.168.1.1", "10.0.0.138", "172.16.0.1", "169.254.1.1", "100.64.0.1"} {
		if _, err := CheckLocal(ok); err != nil {
			t.Errorf("%s rejected", ok)
		}
	}
	for _, bad := range []string{"8.8.8.8", "1.1.1.1", "example.com", "", "::1", "fe80::1"} {
		if _, err := CheckLocal(bad); err == nil {
			t.Errorf("%s accepted", bad)
		}
	}
}

func TestDefaultGatewayAndMAC(t *testing.T) {
	dir := t.TempDir()
	route := "Iface\tDestination\tGateway \tFlags\tRefCnt\tUse\tMetric\tMask\t\tMTU\tWindow\tIRTT\n" +
		"eth0\t0001A8C0\t00000000\t0001\t0\t0\t100\t00FFFFFF\t0\t0\t0\n" +
		"eth0\t00000000\t0101A8C0\t0003\t0\t0\t100\t00000000\t0\t0\t0\n"
	arp := "IP address       HW type     Flags       HW address            Mask     Device\n" +
		"192.168.1.1      0x1         0x2         AA:BB:cc:00:11:22     *        eth0\n"
	_ = os.WriteFile(filepath.Join(dir, "route"), []byte(route), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "arp"), []byte(arp), 0o644)
	gw, err := DefaultGateway(filepath.Join(dir, "route"))
	if err != nil || gw != "192.168.1.1" {
		t.Fatalf("gateway %q %v", gw, err)
	}
	if m := MACOf(filepath.Join(dir, "arp"), gw); m != "aa:bb:cc:00:11:22" {
		t.Fatalf("mac %q", m)
	}
}

func TestProbeAndBasicLogin(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, p, ok := r.BasicAuth()
		if !ok || u != "admin" || p != "changeme123" {
			w.Header().Set("Server", "mini_httpd")
			w.Header().Set("WWW-Authenticate", `Basic realm="TP-LINK Wireless N Router WR840N"`)
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte("<html><title> Login </title></html>"))
			return
		}
		_, _ = w.Write([]byte("<title>Status</title>"))
	}))
	defer srv.Close()
	host := mustHost(t, srv.URL)
	ctx := context.Background()
	c := Client(2 * time.Second)
	fp := Probe(ctx, c, host)
	// httptest listens on 127.0.0.1, which CheckLocal rejects on purpose.
	if fp.Reachable || fp.Error == "" {
		t.Fatalf("loopback must be refused: %+v", fp)
	}
	fp = probeURL(ctx, c, srv.URL, host)
	if !fp.Reachable || fp.Title != "Login" || fp.BasicAuth != "TP-LINK Wireless N Router WR840N" || fp.Server != "mini_httpd" {
		t.Fatalf("fingerprint %+v", fp)
	}
	if r := CheckLogin(ctx, c, fp, "admin", "changeme123"); r != LoginOK {
		t.Errorf("good password: %s", r)
	}
	if r := CheckLogin(ctx, c, fp, "admin", "nope"); r != LoginFailed {
		t.Errorf("bad password: %s", r)
	}
	if r := CheckLogin(ctx, c, Fingerprint{Reachable: true}, "a", "b"); r != LoginUnknown {
		t.Errorf("form login: %s", r)
	}
}

// probeURL runs the HTTP part of Probe against a test server URL.
func probeURL(ctx context.Context, c *http.Client, u, host string) Fingerprint {
	orig := u
	fp := Fingerprint{IP: host}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, orig+"/", nil)
	resp, err := c.Do(req)
	if err != nil {
		fp.Error = err.Error()
		return fp
	}
	defer resp.Body.Close()
	return fillFromResponse(fp, orig+"/", resp)
}

func mustHost(t *testing.T, raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u.Hostname()
}

func TestMACNear(t *testing.T) {
	if !MACNear("AA-BB-CC-00-00-10", "aa:bb:cc:00:00:12", 4) || MACNear("aa:bb:cc:00:00:10", "aa:bb:cc:00:00:20", 4) || MACNear("aa:bb:cc:00:00:10", "ab:bb:cc:00:00:10", 4) || MACNear("x", "y", 4) {
		t.Fatal("MACNear")
	}
}
