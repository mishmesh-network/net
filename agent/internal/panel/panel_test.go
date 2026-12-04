// SPDX-License-Identifier: GPL-3.0-or-later

package panel

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/mishmesh-network/net/agent/internal/node"
	"github.com/mishmesh-network/net/agent/internal/paths"
	"github.com/mishmesh-network/net/agent/internal/system"
)

func newServer(t *testing.T) (*httptest.Server, *http.Client) {
	t.Helper()
	root := t.TempDir()
	_ = os.MkdirAll(filepath.Join(root, "boot/firmware"), 0o755)
	n, err := node.Open(paths.New(root), &system.Recorder{})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(New(n).Handler())
	t.Cleanup(ts.Close)
	jar, _ := cookiejar.New(nil)
	return ts, &http.Client{Jar: jar}
}

func body(resp *http.Response, err error) string {
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return string(b)
}

var csrfRe = regexp.MustCompile(`name="csrf" value="([0-9a-f]+)"`)

func TestClaimLoginAndCSRF(t *testing.T) {
	ts, c := newServer(t)

	if s := body(c.Get(ts.URL + "/healthz")); s != "ok\n" {
		t.Fatalf("healthz %q", s)
	}
	var pub map[string]any
	_ = json.Unmarshal([]byte(body(c.Get(ts.URL+"/api/status"))), &pub)
	if !strings.HasPrefix(pub["node_id"].(string), "mmn-") || pub["claimed"] != false || pub["capabilities"] != nil {
		t.Fatalf("public status %v", pub)
	}

	if s := body(c.Get(ts.URL + "/")); !strings.Contains(s, `action="/claim"`) {
		t.Fatal("first visit should show the claim form")
	}
	s := body(c.PostForm(ts.URL+"/claim", url.Values{"password": {"long enough pw"}, "password2": {"different pw!!"}}))
	if !strings.Contains(s, "do not match") {
		t.Fatal("mismatch not reported")
	}
	s = body(c.PostForm(ts.URL+"/claim", url.Values{"password": {"long enough pw"}, "password2": {"long enough pw"}}))
	m := csrfRe.FindStringSubmatch(s)
	if m == nil || !strings.Contains(s, `action="/router"`) {
		t.Fatalf("after claim the dashboard should show:\n%s", s)
	}
	csrf := m[1]

	// Without the CSRF token a POST is refused.
	resp, err := c.PostForm(ts.URL+"/settings", url.Values{"mode": {"lan"}, "country": {"PL"}})
	if err != nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("missing csrf: %v %v", resp.StatusCode, err)
	}
	resp.Body.Close()
	// Cross-origin POST is refused even with the token.
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/settings", strings.NewReader(url.Values{"csrf": {csrf}, "mode": {"lan"}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", "http://evil.example")
	resp, err = c.Do(req)
	if err != nil || resp.StatusCode != http.StatusForbidden {
		t.Fatalf("cross-origin: %v %v", resp.StatusCode, err)
	}
	resp.Body.Close()
	s = body(c.PostForm(ts.URL+"/settings", url.Values{"csrf": {csrf}, "mode": {"lan"}, "country": {"PL"}}))
	if !strings.Contains(s, "Saved.") {
		t.Fatalf("settings not saved:\n%s", s)
	}

	// Logged in, /api/status shows everything.
	var full map[string]any
	_ = json.Unmarshal([]byte(body(c.Get(ts.URL+"/api/status"))), &full)
	if full["wifi_country"] != "PL" || full["capabilities"] == nil {
		t.Fatalf("full status %v", full)
	}

	// A second claim is refused; a new client must log in.
	jar, _ := cookiejar.New(nil)
	c2 := &http.Client{Jar: jar}
	if s := body(c2.Get(ts.URL + "/")); !strings.Contains(s, `action="/login"`) {
		t.Fatal("claimed node should ask for login")
	}
	for i := 0; i < maxFailures; i++ {
		body(c2.PostForm(ts.URL+"/login", url.Values{"password": {"wrong"}}))
	}
	if s := body(c2.PostForm(ts.URL+"/login", url.Values{"password": {"long enough pw"}})); !strings.Contains(s, "Too many attempts") {
		t.Fatal("rate limit not applied")
	}
}

func TestPolish(t *testing.T) {
	ts, c := newServer(t)
	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/", nil)
	req.Header.Set("Accept-Language", "pl-PL,pl;q=0.9,en;q=0.8")
	if s := body(c.Do(req)); !strings.Contains(s, "Skonfiguruj ten węzeł") {
		t.Fatal("Polish not chosen")
	}
}

func TestTextsComplete(t *testing.T) {
	keys := []string{}
	for _, p := range []string{node.PhaseSaved, node.PhaseUnreached, node.PhaseRejected, node.PhaseWrongRoute, node.PhaseNeedDriver, node.PhaseConfigured, node.PhaseFailed} {
		keys = append(keys, "phase_"+p)
	}
	for _, f := range []string{"ap", "manager", "bridge", "gateway"} {
		keys = append(keys, "fn_"+f)
	}
	for k := range texts["en"] {
		keys = append(keys, k)
	}
	for lang, m := range texts {
		for _, k := range keys {
			if m[k] == "" {
				t.Errorf("%s: missing text %q", lang, k)
			}
		}
	}
}
