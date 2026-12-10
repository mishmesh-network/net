// SPDX-License-Identifier: GPL-3.0-or-later

// Package provision reads the first-boot provisioning payload of a MishMesh Box.
//
// The payload (schema: provisioning/schema/provision.v1.json) comes from one
// of two places, checked in this order:
//
//  1. the 64 KiB provisioning slot at byte offset 1 MiB of the boot disk,
//     written by the web image generator (magic "MMNPROV1", u32 LE length,
//     UTF-8 JSON, zero padding);
//  2. a file, normally /boot/firmware/mm/provision.json, copied by the user
//     onto a generic image.
//
// The package only reads, validates and erases. Applying the settings is the
// job of the caller (mm-agent boot).
package provision

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"regexp"
	"strings"
	"time"
)

const (
	// SlotOffset is the byte offset of the provisioning slot on the boot disk.
	SlotOffset = 1 << 20
	// SlotSize is the size of the provisioning slot.
	SlotSize = 64 << 10
	// Magic starts a filled slot.
	Magic = "MMNPROV1"
	// DefaultFile is where a user can drop the payload on the FAT partition.
	DefaultFile = "/boot/firmware/mm/provision.json"
	// DefaultMACTolerance is how far the router's LAN MAC may be from the
	// MAC printed on its label.
	DefaultMACTolerance = 4
)

// ErrNone means neither the slot nor the file holds a payload.
var ErrNone = errors.New("provision: no payload")

// Source says where a payload was found.
type Source string

const (
	SourceSlot Source = "slot"
	SourceFile Source = "file"
)

// Provision is the decoded payload.
type Provision struct {
	V        int       `json:"v"`
	ID       string    `json:"id"`
	Created  time.Time `json:"created"`
	NotAfter time.Time `json:"not_after"`
	Mode     string    `json:"mode,omitempty"`
	Node     *Node     `json:"node,omitempty"`
	Router   *Router   `json:"router,omitempty"`
	Bind     *Bind     `json:"bind,omitempty"`
	WiFi     *WiFi     `json:"wifi,omitempty"`
	Remote   *Remote   `json:"remote,omitempty"`
	Panel    *Panel    `json:"panel,omitempty"`

	// Source is set by Load; it is not part of the JSON.
	Source Source `json:"-"`
}

type Node struct {
	Name  string   `json:"name,omitempty"`
	Lang  string   `json:"lang,omitempty"`
	Roles []string `json:"roles,omitempty"`
}

type Router struct {
	IP           string `json:"ip"`
	Port         int    `json:"port,omitempty"`
	HTTPS        bool   `json:"https,omitempty"`
	User         string `json:"user"`
	Password     string `json:"password"`
	Driver       string `json:"driver,omitempty"`
	KeepPassword bool   `json:"keep_password,omitempty"`
}

type Bind struct {
	GatewayMAC   string `json:"gateway_mac,omitempty"`
	MACTolerance *int   `json:"mac_tolerance,omitempty"`
}

type WiFi struct {
	Country    string `json:"country,omitempty"`
	SSIDSuffix string `json:"ssid_suffix,omitempty"`
}

type Remote struct {
	ZeroTierNetwork   string   `json:"zerotier_network,omitempty"`
	SSHAuthorizedKeys []string `json:"ssh_authorized_keys,omitempty"`
}

type Panel struct {
	PasswordHash string `json:"password_hash,omitempty"`
}

var (
	reID      = regexp.MustCompile(`^[a-z2-7]{16,52}$`)
	reZT      = regexp.MustCompile(`^[0-9a-f]{16}$`)
	reCountry = regexp.MustCompile(`^[A-Z]{2}$`)
	reName    = regexp.MustCompile(`^[A-Za-z0-9-]{0,32}$`)
	rePBKDF2  = regexp.MustCompile(`^pbkdf2-sha256\$[0-9]{5,7}\$[A-Za-z0-9+/=]{16,}\$[A-Za-z0-9+/=]{32,}$`)
)

// EffectiveMode returns Mode with the default applied.
func (p *Provision) EffectiveMode() string {
	if p.Mode == "" {
		return "router"
	}
	return p.Mode
}

// Validate checks the payload against the rules of schema v1.
func (p *Provision) Validate() error {
	if p.V != 1 {
		return fmt.Errorf("provision: unsupported version %d", p.V)
	}
	if !reID.MatchString(p.ID) {
		return errors.New("provision: bad id")
	}
	if p.Created.IsZero() || p.NotAfter.IsZero() || !p.NotAfter.After(p.Created) {
		return errors.New("provision: bad created/not_after")
	}
	switch p.EffectiveMode() {
	case "router":
		if p.Router == nil {
			return errors.New("provision: mode router needs router")
		}
	case "lan":
	case "zerotier":
		if p.Remote == nil || p.Remote.ZeroTierNetwork == "" {
			return errors.New("provision: mode zerotier needs remote.zerotier_network")
		}
	default:
		return fmt.Errorf("provision: unknown mode %q", p.Mode)
	}
	if r := p.Router; r != nil {
		if ip := net.ParseIP(r.IP); ip == nil || ip.To4() == nil {
			return errors.New("provision: router.ip must be IPv4")
		}
		if r.Port < 0 || r.Port > 65535 {
			return errors.New("provision: bad router.port")
		}
		if r.User == "" && r.Password == "" {
			return errors.New("provision: router credentials are empty")
		}
	}
	if b := p.Bind; b != nil && b.GatewayMAC != "" {
		if _, err := net.ParseMAC(b.GatewayMAC); err != nil {
			return errors.New("provision: bad bind.gateway_mac")
		}
		if b.MACTolerance != nil && (*b.MACTolerance < 0 || *b.MACTolerance > 8) {
			return errors.New("provision: bad bind.mac_tolerance")
		}
	}
	if w := p.WiFi; w != nil && w.Country != "" && !reCountry.MatchString(w.Country) {
		return errors.New("provision: bad wifi.country")
	}
	if n := p.Node; n != nil && !reName.MatchString(n.Name) {
		return errors.New("provision: bad node.name")
	}
	if r := p.Remote; r != nil && r.ZeroTierNetwork != "" && !reZT.MatchString(r.ZeroTierNetwork) {
		return errors.New("provision: bad remote.zerotier_network")
	}
	if pn := p.Panel; pn != nil && pn.PasswordHash != "" && !rePBKDF2.MatchString(pn.PasswordHash) {
		return errors.New("provision: bad panel.password_hash")
	}
	return nil
}

// Expired reports whether now is past NotAfter. Call it only when the clock
// is trustworthy (NTP synced or taken from the router's HTTP Date header).
func (p *Provision) Expired(now time.Time) bool {
	return now.After(p.NotAfter)
}

// MACMatches reports whether the observed router MAC satisfies the binding.
// With no binding it returns true (the caller then binds on first use).
func (p *Provision) MACMatches(observed string) bool {
	if p.Bind == nil || p.Bind.GatewayMAC == "" {
		return true
	}
	want, err1 := net.ParseMAC(p.Bind.GatewayMAC)
	got, err2 := net.ParseMAC(observed)
	if err1 != nil || err2 != nil || len(want) != 6 || len(got) != 6 {
		return false
	}
	// Same OUI and the lower 24 bits within tolerance.
	if !bytes.Equal(want[:3], got[:3]) {
		return false
	}
	tol := DefaultMACTolerance
	if p.Bind.MACTolerance != nil {
		tol = *p.Bind.MACTolerance
	}
	a := int(want[3])<<16 | int(want[4])<<8 | int(want[5])
	b := int(got[3])<<16 | int(got[4])<<8 | int(got[5])
	d := a - b
	if d < 0 {
		d = -d
	}
	return d <= tol
}

// DecodeSlot parses a raw slot. It returns ErrNone for an empty slot.
func DecodeSlot(slot []byte) (*Provision, error) {
	if len(slot) < 12 || string(slot[:8]) != Magic {
		return nil, ErrNone
	}
	n := binary.LittleEndian.Uint32(slot[8:12])
	if int(n) > len(slot)-12 || n == 0 {
		return nil, errors.New("provision: slot length out of range")
	}
	return decode(slot[12 : 12+n])
}

// EncodeSlot builds a raw slot; used by tests and tools.
func EncodeSlot(p *Provision) ([]byte, error) {
	body, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	if 12+len(body) > SlotSize {
		return nil, errors.New("provision: payload too large")
	}
	slot := make([]byte, SlotSize)
	copy(slot, Magic)
	binary.LittleEndian.PutUint32(slot[8:12], uint32(len(body)))
	copy(slot[12:], body)
	return slot, nil
}

func decode(body []byte) (*Provision, error) {
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	var p Provision
	if err := dec.Decode(&p); err != nil {
		return nil, fmt.Errorf("provision: %w", err)
	}
	if err := p.Validate(); err != nil {
		return nil, err
	}
	return &p, nil
}

// Load reads the payload from the slot of device (e.g. /dev/mmcblk0) or,
// if the slot is empty, from file. Empty strings skip a source.
func Load(device, file string) (*Provision, error) {
	if device != "" {
		slot, err := readSlot(device)
		if err != nil {
			return nil, err
		}
		p, err := DecodeSlot(slot)
		if err == nil {
			p.Source = SourceSlot
			return p, nil
		}
		if !errors.Is(err, ErrNone) {
			return nil, err
		}
	}
	if file != "" {
		body, err := os.ReadFile(file)
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrNone
		}
		if err != nil {
			return nil, err
		}
		p, err := decode(bytes.TrimSpace(body))
		if err != nil {
			return nil, err
		}
		p.Source = SourceFile
		return p, nil
	}
	return nil, ErrNone
}

func readSlot(device string) ([]byte, error) {
	f, err := os.Open(device)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	slot := make([]byte, SlotSize)
	if _, err := f.ReadAt(slot, SlotOffset); err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	return slot, nil
}

// Clear erases the slot on device (writes zeros) and removes file. Both are
// best effort only in the sense that a missing file is not an error.
func Clear(device, file string) error {
	var errs []string
	if device != "" {
		f, err := os.OpenFile(device, os.O_WRONLY, 0)
		if err != nil {
			errs = append(errs, err.Error())
		} else {
			if _, err := f.WriteAt(make([]byte, SlotSize), SlotOffset); err != nil {
				errs = append(errs, err.Error())
			}
			if err := f.Sync(); err != nil {
				errs = append(errs, err.Error())
			}
			f.Close()
		}
	}
	if file != "" {
		if err := os.Remove(file); err != nil && !errors.Is(err, os.ErrNotExist) {
			errs = append(errs, err.Error())
		}
	}
	if len(errs) > 0 {
		return errors.New("provision: clear: " + strings.Join(errs, "; "))
	}
	return nil
}
