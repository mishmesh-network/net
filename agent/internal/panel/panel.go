// SPDX-License-Identifier: GPL-3.0-or-later

// Package panel is the node's local web panel: first-time claim, login,
// router credentials, access point, manager connection and settings.
//
// It serves plain HTTP on the local network (and on the ZeroTier network in
// ZeroTier mode). Protections: a claim window after power-on, PBKDF2
// password hashes, HttpOnly SameSite=Strict session cookies, a CSRF token on
// every form, an Origin check on every POST and a login rate limit.
package panel

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"html/template"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/mishmesh-network/net/agent/internal/config"
	"github.com/mishmesh-network/net/agent/internal/node"
)

//go:embed web/page.html
var webFS embed.FS

var page = template.Must(template.ParseFS(webFS, "web/page.html"))

const (
	sessionCookie = "mmn_session"
	sessionTTL    = 12 * time.Hour
	maxFailures   = 5
	lockout       = time.Minute
)

type session struct {
	csrf    string
	expires time.Time
}

// Server is the web panel.
type Server struct {
	N *node.Node

	mu       sync.Mutex
	sessions map[string]session
	failures map[string][]time.Time
}

// New returns a panel for n.
func New(n *node.Node) *Server {
	return &Server{N: n, sessions: map[string]session{}, failures: map[string][]time.Time{}}
}

// Handler returns the HTTP handler.
func (s *Server) Handler() http.Handler {
	m := http.NewServeMux()
	m.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok\n")) })
	m.HandleFunc("GET /api/status", s.apiStatus)
	m.HandleFunc("GET /lang", s.lang)
	m.HandleFunc("GET /{$}", s.index)
	m.HandleFunc("POST /claim", s.claim)
	m.HandleFunc("POST /login", s.login)
	m.HandleFunc("POST /logout", s.auth(s.logout))
	m.HandleFunc("POST /router", s.auth(s.saveRouter))
	m.HandleFunc("POST /router/recheck", s.auth(s.recheckRouter))
	m.HandleFunc("POST /ap", s.auth(s.setAP))
	m.HandleFunc("POST /wifi", s.auth(s.joinWiFi))
	m.HandleFunc("POST /settings", s.auth(s.saveSettings))
	m.HandleFunc("POST /password", s.auth(s.changePassword))
	return securityHeaders(sameOrigin(m))
}

func securityHeaders(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		h.ServeHTTP(w, r)
	})
}

// sameOrigin rejects cross-site POSTs (a page elsewhere cannot drive the panel).
func sameOrigin(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			if o := r.Header.Get("Origin"); o != "" && o != "null" {
				u, err := url.Parse(o)
				if err != nil || u.Host != r.Host {
					http.Error(w, "cross-origin request refused", http.StatusForbidden)
					return
				}
			}
			if f := r.Header.Get("Sec-Fetch-Site"); f == "cross-site" {
				http.Error(w, "cross-site request refused", http.StatusForbidden)
				return
			}
		}
		h.ServeHTTP(w, r)
	})
}

func newToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *Server) session(r *http.Request) (string, session, bool) {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return "", session{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	ss, ok := s.sessions[c.Value]
	if !ok || time.Now().After(ss.expires) {
		delete(s.sessions, c.Value)
		return "", session{}, false
	}
	return c.Value, ss, true
}

func (s *Server) startSession(w http.ResponseWriter) {
	id := newToken()
	s.mu.Lock()
	s.sessions[id] = session{csrf: newToken(), expires: time.Now().Add(sessionTTL)}
	s.mu.Unlock()
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: id, Path: "/", HttpOnly: true,
		SameSite: http.SameSiteStrictMode, MaxAge: int(sessionTTL.Seconds())})
}

// auth wraps a POST handler that needs a session and a valid CSRF token.
func (s *Server) auth(h func(http.ResponseWriter, *http.Request)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		_, ss, ok := s.session(r)
		if !ok {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		if subtle.ConstantTimeCompare([]byte(r.PostFormValue("csrf")), []byte(ss.csrf)) != 1 {
			http.Error(w, "invalid form token, reload the page", http.StatusForbidden)
			return
		}
		h(w, r)
	}
}

type view struct {
	Lang, Page, CSRF, Error, OK string
	T                           map[string]string
	S                           node.Status
	LoggedIn                    bool
	SSID, APKey, ZTNetwork      string
}

func (s *Server) render(w http.ResponseWriter, r *http.Request, pageName, errMsg, okMsg string) {
	lang := language(r)
	v := view{Lang: lang, Page: pageName, T: texts[lang], Error: errMsg, OK: okMsg}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	if _, ss, ok := s.session(r); ok && pageName == "dashboard" {
		v.LoggedIn, v.CSRF = true, ss.csrf
		v.S = s.N.Status(ctx)
		v.SSID, v.APKey = s.N.SSID(), s.N.APKey()
		v.ZTNetwork = s.N.Snapshot().ZeroTierNetwork
	} else {
		host, _ := os.Hostname()
		v.S = node.Status{NodeID: s.N.ID.ID(), Hostname: host}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := page.Execute(w, v); err != nil {
		log.Printf("panel: render: %v", err)
	}
}

func (s *Server) index(w http.ResponseWriter, r *http.Request) {
	s.indexMsg(w, r, "", "")
}

func (s *Server) indexMsg(w http.ResponseWriter, r *http.Request, errMsg, okMsg string) {
	switch {
	case !s.N.Claimed() && s.N.ClaimOpen():
		s.render(w, r, "claim", errMsg, okMsg)
	case !s.N.Claimed():
		s.render(w, r, "closed", errMsg, okMsg)
	default:
		if _, _, ok := s.session(r); ok {
			s.render(w, r, "dashboard", errMsg, okMsg)
			return
		}
		s.render(w, r, "login", errMsg, okMsg)
	}
}

func (s *Server) lang(w http.ResponseWriter, r *http.Request) {
	l := r.URL.Query().Get("l")
	if _, ok := texts[l]; ok {
		http.SetCookie(w, &http.Cookie{Name: "lang", Value: l, Path: "/", MaxAge: 365 * 24 * 3600, SameSite: http.SameSiteLaxMode})
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func t(r *http.Request, key string) string { return texts[language(r)][key] }

func (s *Server) claim(w http.ResponseWriter, r *http.Request) {
	p1, p2 := r.PostFormValue("password"), r.PostFormValue("password2")
	if p1 != p2 {
		s.indexMsg(w, r, t(r, "err_mismatch"), "")
		return
	}
	if err := s.N.Claim(p1); err != nil {
		s.indexMsg(w, r, err.Error(), "")
		return
	}
	s.startSession(w)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func clientIP(r *http.Request) string {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return h
}

func (s *Server) locked(ip string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	var recent []time.Time
	for _, f := range s.failures[ip] {
		if time.Since(f) < lockout {
			recent = append(recent, f)
		}
	}
	s.failures[ip] = recent
	return len(recent) >= maxFailures
}

func (s *Server) fail(ip string) {
	s.mu.Lock()
	s.failures[ip] = append(s.failures[ip], time.Now())
	s.mu.Unlock()
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r)
	if s.locked(ip) {
		s.indexMsg(w, r, t(r, "err_locked"), "")
		return
	}
	if !s.N.CheckPassword(r.PostFormValue("password")) {
		s.fail(ip)
		s.indexMsg(w, r, t(r, "err_login"), "")
		return
	}
	s.startSession(w)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if id, _, ok := s.session(r); ok {
		s.mu.Lock()
		delete(s.sessions, id)
		s.mu.Unlock()
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) done(w http.ResponseWriter, r *http.Request, err error) {
	if err != nil {
		s.indexMsg(w, r, err.Error(), "")
		return
	}
	s.indexMsg(w, r, "", t(r, "ok_saved"))
}

func (s *Server) saveRouter(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 6*time.Minute)
	defer cancel()
	_, err := s.N.SaveRouter(ctx, r.PostFormValue("ip"), r.PostFormValue("user"), r.PostFormValue("password"))
	s.done(w, r, err)
}

func (s *Server) recheckRouter(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 6*time.Minute)
	defer cancel()
	_, err := s.N.RecheckRouter(ctx)
	s.done(w, r, err)
}

func (s *Server) setAP(w http.ResponseWriter, r *http.Request) {
	_, err := s.N.SetAP(r.Context(), r.PostFormValue("on") == "1")
	s.done(w, r, err)
}

func (s *Server) joinWiFi(w http.ResponseWriter, r *http.Request) {
	_, err := s.N.JoinWiFi(r.Context(), strings.TrimSpace(r.PostFormValue("ssid")), r.PostFormValue("password"))
	s.done(w, r, err)
}

func (s *Server) saveSettings(w http.ResponseWriter, r *http.Request) {
	err := s.N.SaveSettings(r.Context(), node.Settings{
		Mode:            config.Mode(r.PostFormValue("mode")),
		ZeroTierNetwork: r.PostFormValue("zerotier"),
		WiFiCountry:     r.PostFormValue("country"),
	})
	s.done(w, r, err)
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	p1, p2 := r.PostFormValue("password"), r.PostFormValue("password2")
	if p1 != p2 {
		s.indexMsg(w, r, t(r, "err_mismatch"), "")
		return
	}
	s.done(w, r, s.N.ChangePassword(p1))
}

// PublicStatus is what /api/status shows without login.
type PublicStatus struct {
	NodeID   string      `json:"node_id"`
	Hostname string      `json:"hostname"`
	Version  string      `json:"version"`
	Mode     config.Mode `json:"mode"`
	Claimed  bool        `json:"claimed"`
	Waiting  string      `json:"waiting_for,omitempty"`
}

func (s *Server) apiStatus(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	st := s.N.Status(ctx)
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if _, _, ok := s.session(r); ok {
		_ = enc.Encode(st)
		return
	}
	_ = enc.Encode(PublicStatus{NodeID: st.NodeID, Hostname: st.Hostname, Version: st.Version, Mode: st.Mode, Claimed: st.Claimed, Waiting: st.Waiting})
}
