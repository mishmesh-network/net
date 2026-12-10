// SPDX-License-Identifier: GPL-3.0-or-later

// Package model holds the MishMesh core vocabulary: capabilities a device reports,
// the functions derived from them, and the element names used on the map.
//
// See docs/architecture/core-model.md. Element names (Spot, Box, Node,
// Anchor, Gate, Bridge, Island, Region) were confirmed by the founder on
// 2026-12-04; client, ap, manager, bridge and gateway are functions.
package model

import "sort"

// Capability is something the hardware of a device can do.
type Capability string

// Capabilities probed by the agent.
const (
	Eth            Capability = "eth"
	WiFiAP         Capability = "wifi-ap"
	WiFiSTA        Capability = "wifi-sta"
	WiFiMesh       Capability = "wifi-mesh"
	WiFiConcurrent Capability = "wifi-concurrent"
	BLE            Capability = "ble"
	LoRa           Capability = "lora"
	SerialRadio    Capability = "serial-radio"
	Cellular       Capability = "cellular"
	Internet       Capability = "internet"
)

// Function is what an element does. One device may perform several.
type Function string

// Functions of MishMesh elements.
const (
	Client  Function = "client"
	AP      Function = "ap"
	Manager Function = "manager"
	Bridge  Function = "bridge"
	Gateway Function = "gateway"
)

// Element is the name of a part of the network.
type Element string

// Elements of MishMesh.
const (
	ElementClient Element = "Client"
	ElementSpot   Element = "Spot"
	ElementBox    Element = "Box"
	ElementNode   Element = "Node"
	ElementAnchor Element = "Anchor"
	ElementGate   Element = "Gate"
	ElementBridge Element = "Bridge"
	ElementIsland Element = "Island"
	ElementRegion Element = "Region"
)

// Device describes what a Box found during its hardware probe.
type Device struct {
	Capabilities []Capability
	// SpotAttached is true when a stock router is managed over Ethernet.
	SpotAttached bool
	// Links is the number of independent link-capable interfaces
	// (radios usable for mesh or client links, wired links, LoRa, tunnels).
	Links int
	// GatewayBlocks is the number of active gateway blocks (MeshCore, SMS...).
	GatewayBlocks int
	// AllowBridge is the user's or island's consent to bridge.
	AllowBridge bool
}

// Has reports whether the device has capability c.
func (d Device) Has(c Capability) bool {
	for _, x := range d.Capabilities {
		if x == c {
			return true
		}
	}
	return false
}

// Functions derives the functions of a Box from its probed device.
// A device running the agent is always a manager; a Spot never runs the agent.
func Functions(d Device) []Function {
	set := map[Function]bool{Manager: true}
	if d.Has(WiFiAP) || d.SpotAttached {
		set[AP] = true
	}
	if d.AllowBridge && d.Links >= 2 {
		set[Bridge] = true
	}
	if d.GatewayBlocks > 0 {
		set[Gateway] = true
	}
	out := make([]Function, 0, len(set))
	for f := range set {
		out = append(out, f)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// CanServeAndLinkOnOneRadio reports whether a single radio may perform ap and
// a client or mesh link at the same time (same channel, shared airtime).
func CanServeAndLinkOnOneRadio(d Device) bool {
	return d.Has(WiFiAP) && d.Has(WiFiConcurrent) && (d.Has(WiFiSTA) || d.Has(WiFiMesh))
}
