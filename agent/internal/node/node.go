// SPDX-License-Identifier: GPL-3.0-or-later

// Package node is the agent's core: it ties together identity, settings,
// the secret store, hardware capabilities and OS operations, and keeps the
// node's state. Both "mmn-agent boot" and the web panel go through it.
package node

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/mishmesh-network/net/agent/internal/caps"
	"github.com/mishmesh-network/net/agent/internal/config"
	"github.com/mishmesh-network/net/agent/internal/identity"
	"github.com/mishmesh-network/net/agent/internal/passwd"
	"github.com/mishmesh-network/net/agent/internal/paths"
	"github.com/mishmesh-network/net/agent/internal/router"
	"github.com/mishmesh-network/net/agent/internal/secret"
	"github.com/mishmesh-network/net/agent/internal/system"
	"github.com/mishmesh-network/net/agent/internal/version"
)

// ClaimWindow is how long after start an unclaimed Box accepts a new panel
// password from the local network. A reboot opens the window again.
const ClaimWindow = 60 * time.Minute

// Secret store names.
const (
	SecretRouterPassword = "router.password"
	SecretAPKey          = "ap.psk"
)

// Router phases.
const (
	PhaseSaved      = "saved"        // credentials stored
	PhaseUnreached  = "unreachable"  // no answer from the router
	PhaseRejected   = "rejected"     // router refused the login
	PhaseWrongRoute = "wrong-router" // bound to another router (MAC mismatch)
	PhaseNeedDriver = "needs-driver" // reachable, no driver for this model yet
	PhaseConfigured = "configured"   // driver applied the plan
	PhaseFailed     = "driver-failed"
)

// RouterState is the stock router as the Box knows it (never the password).
type RouterState struct {
	IP           string             `json:"ip"`
	User         string             `json:"user"`
	BindMAC      string             `json:"bind_mac,omitempty"`
	BindTol      int                `json:"bind_mac_tolerance,omitempty"`
	Fingerprint  router.Fingerprint `json:"fingerprint"`
	Login        router.LoginResult `json:"login"`
	Phase        string             `json:"phase"`
	Message      string             `json:"message,omitempty"`
	UpdatedAt    time.Time          `json:"updated_at"`
	HasPassword  bool               `json:"has_password"`
	DriverOutput string             `json:"-"`
}

// APState is the access point this Box emits itself.
type APState struct {
	Enabled bool   `json:"enabled"`
	Iface   string `json:"iface,omitempty"`
	SSID    string `json:"ssid,omitempty"`
	Error   string `json:"error,omitempty"`
}

// UplinkState is the WiFi client link (wifi-sta) of this Box to another
// point, e.g. a neighbour's Spot broadcasting MMN-xxxx.
type UplinkState struct {
	Iface string `json:"iface,omitempty"`
	SSID  string `json:"ssid,omitempty"`
	Error string `json:"error,omitempty"`
}

// State is persisted in /var/lib/mmn/state.json.
type State struct {
	PanelHash       string       `json:"panel_hash,omitempty"`
	ConfPanelHash   string       `json:"conf_panel_hash,omitempty"` // last hash taken from mmn.conf
	ClaimedAt       time.Time    `json:"claimed_at,omitempty"`
	Mode            config.Mode  `json:"mode"`
	ZeroTierNetwork string       `json:"zerotier_network,omitempty"`
	WiFiCountry     string       `json:"wifi_country,omitempty"`
	Router          *RouterState `json:"router,omitempty"`
	AP              APState      `json:"ap"`
	Uplink          UplinkState  `json:"uplink"`
	Boots           int          `json:"boots"`
	LastBoot        time.Time    `json:"last_boot,omitempty"`
}

// Node is the running agent.
type Node struct {
	P       paths.Paths
	Ops     system.Ops
	ID      identity.Identity
	Store   *secret.Store
	Now     func() time.Time
	IWList  func(ctx context.Context) string
	Started time.Time

	mu    sync.Mutex
	state State
}

// Open loads identity, store and state.
func Open(p paths.Paths, r system.Runner) (*Node, error) {
	id, _, err := identity.LoadOrCreate(p.NodeKey())
	if err != nil {
		return nil, fmt.Errorf("identity: %w", err)
	}
	st, err := secret.Open(p.Secrets(), p.StoreKey())
	if err != nil {
		return nil, fmt.Errorf("secret store: %w", err)
	}
	n := &Node{P: p, Ops: system.Ops{R: r}, ID: id, Store: st, Now: time.Now, Started: time.Now()}
	n.IWList = func(ctx context.Context) string {
		out, _ := r.Run(ctx, "iw", "list")
		return out
	}
	if err := n.load(); err != nil {
		return nil, err
	}
	return n, nil
}

func (n *Node) load() error {
	n.state = State{Mode: config.ModeLAN}
	b, err := os.ReadFile(n.P.State())
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(b, &n.state)
}

// save writes state; callers hold n.mu.
func (n *Node) save() error {
	b, err := json.MarshalIndent(n.state, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(n.P.State()), 0o700); err != nil {
		return err
	}
	tmp := n.P.State() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, n.P.State())
}

// Snapshot returns a copy of the state.
func (n *Node) Snapshot() State {
	n.mu.Lock()
	defer n.mu.Unlock()
	s := n.state
	if s.Router != nil {
		r := *s.Router
		s.Router = &r
	}
	return s
}

// Hostname is the node's host name, e.g. mmn-k3vq.
func (n *Node) Hostname(prefix string) string {
	if prefix == "" {
		prefix = "mmn"
	}
	return prefix + "-" + n.ID.Suffix(4)
}

// SSID is the name of the access point this Box emits.
func (n *Node) SSID() string { return "MMN-" + strings.ToUpper(n.ID.Suffix(4)) }

// Boot applies mmn.conf and provisioning at every start. It is safe to run
// more than once.
func (n *Node) Boot(ctx context.Context, prov *Provisioned) (string, error) {
	cfg, cfgErr := config.Load(n.P.BootConfig())
	n.mu.Lock()
	defer n.mu.Unlock()
	n.state.Boots++
	n.state.LastBoot = n.Now()
	var notes []string
	if cfgErr != nil {
		notes = append(notes, "mmn.conf ignored: "+cfgErr.Error())
		cfg = config.Default()
	}
	if cfg.Mode != "" && (cfgErr == nil) {
		n.state.Mode = cfg.Mode
	}
	if cfg.ZeroTierNetwork != "" {
		n.state.ZeroTierNetwork = cfg.ZeroTierNetwork
	}
	if cfg.WiFiCountry != "" {
		n.state.WiFiCountry = cfg.WiFiCountry
	}
	// A hash in mmn.conf is taken once (and again only when it changes), so
	// a password changed later in the panel survives reboots.
	if cfg.PanelPassword != "" && passwd.Valid(cfg.PanelPassword) && cfg.PanelPassword != n.state.ConfPanelHash {
		n.state.PanelHash, n.state.ConfPanelHash = cfg.PanelPassword, cfg.PanelPassword
	}
	if prov != nil {
		if err := n.applyProvision(prov); err != nil {
			notes = append(notes, "provisioning: "+err.Error())
		} else {
			notes = append(notes, "provisioning applied")
		}
	}
	if err := n.Ops.SetHostname(ctx, n.Hostname(cfg.HostnamePrefix)); err != nil {
		notes = append(notes, "hostname: "+err.Error())
	}
	if n.state.WiFiCountry != "" {
		if err := n.Ops.SetWiFiCountry(ctx, n.state.WiFiCountry); err != nil {
			notes = append(notes, "wifi country: "+err.Error())
		}
	}
	notes = append(notes, n.applyModeLocked(ctx)...)
	if err := n.save(); err != nil {
		return strings.Join(notes, "; "), err
	}
	return strings.Join(notes, "; "), nil
}

func (n *Node) applyModeLocked(ctx context.Context) []string {
	var notes []string
	if n.state.Mode == config.ModeZeroTier && n.state.ZeroTierNetwork != "" {
		if err := n.Ops.EnableZeroTier(ctx, n.state.ZeroTierNetwork); err != nil {
			notes = append(notes, "zerotier: "+err.Error())
		}
	} else {
		_ = n.Ops.DisableZeroTier(ctx)
	}
	return notes
}

// Provisioned is the agent's view of a personal image's provisioning data
// (provision.v1, read by internal/provision).
type Provisioned struct {
	Mode            config.Mode
	ZeroTierNetwork string
	WiFiCountry     string
	PanelHash       string
	RouterIP        string
	RouterUser      string
	RouterPassword  string
	BindMAC         string
	BindTolerance   int // default 4 when BindMAC is set
}

func (n *Node) applyProvision(p *Provisioned) error {
	if p.Mode != "" {
		n.state.Mode = p.Mode
	}
	if p.ZeroTierNetwork != "" {
		if !config.ValidZeroTierNetwork(p.ZeroTierNetwork) {
			return errors.New("bad ZeroTier network id")
		}
		n.state.ZeroTierNetwork = p.ZeroTierNetwork
	}
	if p.WiFiCountry != "" && config.ValidCountry(p.WiFiCountry) {
		n.state.WiFiCountry = p.WiFiCountry
	}
	if p.PanelHash != "" {
		if !passwd.Valid(p.PanelHash) {
			return errors.New("bad panel password hash")
		}
		n.state.PanelHash = p.PanelHash
	}
	if p.RouterIP != "" {
		if _, err := router.CheckLocal(p.RouterIP); err != nil {
			return err
		}
		if err := n.Store.Set(map[string]string{SecretRouterPassword: p.RouterPassword}); err != nil {
			return err
		}
		tol := p.BindTolerance
		if tol <= 0 {
			tol = 4
		}
		n.state.Router = &RouterState{IP: p.RouterIP, User: p.RouterUser, BindMAC: router.NormalizeMAC(p.BindMAC), BindTol: tol,
			Phase: PhaseSaved, UpdatedAt: n.Now(), HasPassword: p.RouterPassword != ""}
	}
	return nil
}

// ClaimOpen reports whether the panel still accepts a first password.
func (n *Node) ClaimOpen() bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.state.PanelHash == "" && n.Now().Sub(n.Started) < ClaimWindow
}

// Claimed reports whether a panel password is set.
func (n *Node) Claimed() bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.state.PanelHash != ""
}

// Claim sets the first panel password.
func (n *Node) Claim(password string) error {
	h, err := passwd.Hash(password)
	if err != nil {
		return err
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.state.PanelHash != "" {
		return errors.New("this Box already has a panel password")
	}
	if n.Now().Sub(n.Started) >= ClaimWindow {
		return errors.New("setup window closed; restart the Box and try again within 60 minutes")
	}
	n.state.PanelHash, n.state.ClaimedAt = h, n.Now()
	return n.save()
}

// CheckPassword checks the panel password.
func (n *Node) CheckPassword(password string) bool {
	n.mu.Lock()
	h := n.state.PanelHash
	n.mu.Unlock()
	return h != "" && passwd.Check(h, password)
}

// ChangePassword replaces the panel password.
func (n *Node) ChangePassword(password string) error {
	h, err := passwd.Hash(password)
	if err != nil {
		return err
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	n.state.PanelHash = h
	return n.save()
}

// DefaultGateway is the most likely router address.
func (n *Node) DefaultGateway() string {
	gw, _ := router.DefaultGateway(n.P.Proc("net/route"))
	return gw
}

// SaveRouter stores the router login, checks it and, when a driver exists,
// asks the driver to apply the MMN plan.
func (n *Node) SaveRouter(ctx context.Context, ip, user, pass string) (RouterState, error) {
	if _, err := router.CheckLocal(ip); err != nil {
		return RouterState{}, err
	}
	n.mu.Lock()
	rs := RouterState{IP: strings.TrimSpace(ip), User: strings.TrimSpace(user), Phase: PhaseSaved}
	if n.state.Router != nil {
		rs.BindMAC, rs.BindTol = n.state.Router.BindMAC, n.state.Router.BindTol
		if pass == "" && n.state.Router.IP == rs.IP {
			rs.HasPassword = n.state.Router.HasPassword // keep the stored one
		}
	}
	n.mu.Unlock()
	if pass != "" {
		if err := n.Store.Set(map[string]string{SecretRouterPassword: pass}); err != nil {
			return rs, err
		}
		rs.HasPassword = true
	}
	return n.checkRouter(ctx, rs)
}

// RecheckRouter runs the router check again with the stored credentials.
func (n *Node) RecheckRouter(ctx context.Context) (RouterState, error) {
	s := n.Snapshot()
	if s.Router == nil {
		return RouterState{}, errors.New("no router saved yet")
	}
	return n.checkRouter(ctx, *s.Router)
}

func (n *Node) checkRouter(ctx context.Context, rs RouterState) (RouterState, error) {
	pass, _, err := n.Store.Get(SecretRouterPassword)
	if err != nil {
		return rs, err
	}
	c := router.Client(8 * time.Second)
	rs.Fingerprint = router.Probe(ctx, c, rs.IP)
	rs.Fingerprint.MAC = router.MACOf(n.P.Proc("net/arp"), rs.IP)
	rs.UpdatedAt = n.Now()
	rs.Message = ""
	switch {
	case !rs.Fingerprint.Reachable:
		rs.Phase = PhaseUnreached
	case rs.BindMAC != "" && rs.Fingerprint.MAC != "" && !router.MACNear(rs.BindMAC, rs.Fingerprint.MAC, rs.BindTol):
		rs.Phase = PhaseWrongRoute
		rs.Message = "this image is bound to router " + rs.BindMAC
	default:
		rs.Login = router.CheckLogin(ctx, c, rs.Fingerprint, rs.User, pass)
		if rs.Login == router.LoginFailed {
			rs.Phase = PhaseRejected
			break
		}
		rs.Phase, rs.Message, rs.DriverOutput = n.runDriver(ctx, rs, pass)
	}
	n.mu.Lock()
	n.state.Router = &rs
	err = n.save()
	n.mu.Unlock()
	return rs, err
}

// DriverPath is the program that applies the MMN plan to a stock router
// (shipped by drivers/; absent in images without drivers).
func (n *Node) DriverPath() string {
	return filepath.Join(n.P.Root, "usr", "libexec", "mmn", "router-apply")
}

func (n *Node) runDriver(ctx context.Context, rs RouterState, pass string) (phase, msg, out string) {
	drv := n.DriverPath()
	if st, err := os.Stat(drv); err != nil || st.Mode()&0o111 == 0 {
		return PhaseNeedDriver, "no automatic driver for this router model yet; the manual steps are shown below", ""
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	key, _ := n.apKey()
	cmd := exec.CommandContext(ctx, drv)
	cmd.Env = append(os.Environ(),
		"MMN_ROUTER_IP="+rs.IP, "MMN_ROUTER_USER="+rs.User, "MMN_ROUTER_PASSWORD="+pass,
		"MMN_SSID="+n.SSID(), "MMN_WIFI_KEY="+key, "MMN_NODE_ID="+n.ID.ID())
	b, err := cmd.CombinedOutput()
	if err != nil {
		return PhaseFailed, "the router driver failed: " + err.Error(), string(b)
	}
	return PhaseConfigured, "router configured; waiting for a manager to connect", string(b)
}

// apKey returns (and creates) the WPA key used for MMN access points.
func (n *Node) apKey() (string, error) {
	k, ok, err := n.Store.Get(SecretAPKey)
	if err != nil {
		return "", err
	}
	if ok {
		return k, nil
	}
	b := make([]byte, 10)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	k = strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b))
	return k, n.Store.Set(map[string]string{SecretAPKey: k})
}

// APKey returns the WPA key of this Box's access point (shown to the owner).
func (n *Node) APKey() string {
	k, _ := n.apKey()
	return k
}

// Caps detects the hardware.
func (n *Node) Caps(ctx context.Context) caps.Caps {
	return caps.Detect(n.P.Root, n.IWList(ctx))
}

// SetAP turns this Box's own access point on or off.
func (n *Node) SetAP(ctx context.Context, on bool) (APState, error) {
	c := n.Caps(ctx)
	n.mu.Lock()
	defer n.mu.Unlock()
	if !on {
		err := n.Ops.StopAP(ctx)
		n.state.AP = APState{}
		return n.state.AP, errors.Join(err, n.save())
	}
	if n.state.WiFiCountry == "" {
		return n.state.AP, errors.New("set the WiFi country first")
	}
	iface := ""
	for _, r := range c.Radios {
		if r.Has("AP") && len(r.Interfaces) > 0 && r.Interfaces[0] != n.state.Uplink.Iface {
			iface = r.Interfaces[0]
			break
		}
	}
	if iface == "" {
		return n.state.AP, errors.New("no WiFi card that can be an access point is free")
	}
	key, err := n.apKey()
	if err != nil {
		return n.state.AP, err
	}
	ap := APState{Enabled: true, Iface: iface, SSID: n.SSID()}
	if err := n.Ops.StartAP(ctx, iface, ap.SSID, key, "bg"); err != nil {
		ap.Error = err.Error()
		ap.Enabled = false
	}
	n.state.AP = ap
	return ap, errors.Join(n.save(), errString(ap.Error))
}

// JoinWiFi opens a WiFi client link (wifi-sta) to another point.
func (n *Node) JoinWiFi(ctx context.Context, ssid, psk string) (UplinkState, error) {
	c := n.Caps(ctx)
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.state.WiFiCountry == "" {
		return n.state.Uplink, errors.New("set the WiFi country first")
	}
	iface := ""
	for _, r := range c.Radios {
		if r.Has("managed") && len(r.Interfaces) > 0 && r.Interfaces[0] != n.state.AP.Iface {
			iface = r.Interfaces[0]
			break
		}
	}
	if iface == "" {
		return n.state.Uplink, errors.New("no free WiFi card for a client connection (the access point uses the only one)")
	}
	m := UplinkState{Iface: iface, SSID: ssid}
	if err := n.Ops.JoinWiFi(ctx, iface, ssid, psk); err != nil {
		m.Error = err.Error()
	}
	n.state.Uplink = m
	return m, errors.Join(n.save(), errString(m.Error))
}

// Settings are the panel's general settings.
type Settings struct {
	Mode            config.Mode
	ZeroTierNetwork string
	WiFiCountry     string
}

// SaveSettings applies and persists general settings, and mirrors them to
// mmn.conf so they survive a state reset.
func (n *Node) SaveSettings(ctx context.Context, s Settings) error {
	if s.Mode != config.ModeLAN && s.Mode != config.ModeZeroTier {
		return errors.New("unknown mode")
	}
	s.ZeroTierNetwork = strings.ToLower(strings.TrimSpace(s.ZeroTierNetwork))
	s.WiFiCountry = strings.ToUpper(strings.TrimSpace(s.WiFiCountry))
	if s.Mode == config.ModeZeroTier && !config.ValidZeroTierNetwork(s.ZeroTierNetwork) {
		return errors.New("ZeroTier network ID must be 16 hex characters")
	}
	if s.WiFiCountry != "" && !config.ValidCountry(s.WiFiCountry) {
		return errors.New("WiFi country must be a two-letter code such as PL")
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	n.state.Mode, n.state.ZeroTierNetwork = s.Mode, s.ZeroTierNetwork
	var errs []error
	if s.WiFiCountry != "" && s.WiFiCountry != n.state.WiFiCountry {
		n.state.WiFiCountry = s.WiFiCountry
		errs = append(errs, n.Ops.SetWiFiCountry(ctx, s.WiFiCountry))
	}
	for _, note := range n.applyModeLocked(ctx) {
		errs = append(errs, errors.New(note))
	}
	if _, err := os.Stat(n.P.BootDir()); err == nil {
		errs = append(errs, config.Update(n.P.BootConfig(), map[string]string{
			"mode": string(s.Mode), "zerotier_network": s.ZeroTierNetwork, "wifi_country": n.state.WiFiCountry,
		}))
	}
	errs = append(errs, n.save())
	return errors.Join(errs...)
}

// Addresses lists the Box's IP addresses per interface.
func Addresses() map[string][]string {
	out := map[string][]string{}
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagLoopback != 0 || i.Flags&net.FlagUp == 0 {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			out[i.Name] = append(out[i.Name], a.String())
		}
		sort.Strings(out[i.Name])
	}
	return out
}

// Status is the public view of the node (panel and /api/status).
type Status struct {
	NodeID     string               `json:"node_id"`
	Hostname   string               `json:"hostname"`
	Version    string               `json:"version"`
	Mode       config.Mode          `json:"mode"`
	Claimed    bool                 `json:"claimed"`
	ClaimOpen  bool                 `json:"claim_open"`
	Country    string               `json:"wifi_country,omitempty"`
	Addresses  map[string][]string  `json:"addresses"`
	Gateway    string               `json:"gateway,omitempty"`
	ZeroTier   *system.ZeroTierInfo `json:"zerotier,omitempty"`
	Caps       caps.Caps            `json:"capabilities"`
	Router     *RouterState         `json:"router,omitempty"`
	AP         APState              `json:"ap"`
	Uplink     UplinkState          `json:"uplink"`
	Waiting    string               `json:"waiting_for,omitempty"`
	BootCount  int                  `json:"boots"`
	UptimeSecs int64                `json:"uptime_seconds"`
}

// Status collects the current status.
func (n *Node) Status(ctx context.Context) Status {
	s := n.Snapshot()
	host, _ := os.Hostname()
	st := Status{
		NodeID: n.ID.ID(), Hostname: host, Version: version.Version, Mode: s.Mode,
		Claimed: s.PanelHash != "", ClaimOpen: n.ClaimOpen(), Country: s.WiFiCountry,
		Addresses: Addresses(), Gateway: n.DefaultGateway(), Caps: n.Caps(ctx),
		Router: s.Router, AP: s.AP, Uplink: s.Uplink, BootCount: s.Boots,
		UptimeSecs: int64(n.Now().Sub(n.Started).Seconds()),
	}
	if s.Mode == config.ModeZeroTier {
		zi := n.Ops.ZeroTier(ctx, s.ZeroTierNetwork)
		st.ZeroTier = &zi
	}
	switch {
	case s.Router == nil:
		st.Waiting = "router"
	case s.Router.Phase == PhaseConfigured || s.AP.Enabled:
		st.Waiting = "manager"
	}
	return st
}

func errString(s string) error {
	if s == "" {
		return nil
	}
	return errors.New(s)
}
