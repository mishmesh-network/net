// SPDX-License-Identifier: GPL-3.0-or-later

// Package role decides which mesh role a Box takes in a dense area.
//
// A Box that already hears many strong neighbours becomes a leaf: it serves
// people only and keeps a single uplink, which limits collisions and
// control traffic in dense buildings.
package role

// Role is the mesh role of a Box.
type Role string

const (
	// Mesh means the Box takes part in the island mesh (batman-adv over 802.11s).
	Mesh Role = "mesh"
	// Leaf means the Box serves its own cell and uses one uplink only.
	Leaf Role = "leaf"
)

// DefaultLeafThreshold is the number of strong neighbours at which a Box
// stops meshing and becomes a leaf.
const DefaultLeafThreshold = 6

// Neighbour is a mesh neighbour seen in a radio scan.
type Neighbour struct {
	ID        string
	SignalDBm int
}

// StrongSignalDBm is the signal level above which a neighbour counts as strong.
const StrongSignalDBm = -65

// Decide returns the role for a Box given the neighbours it hears.
// A Box with a wired uplink to the mesh is always a leaf.
func Decide(neighbours []Neighbour, wiredUplink bool, threshold int) Role {
	if wiredUplink {
		return Leaf
	}
	if threshold <= 0 {
		threshold = DefaultLeafThreshold
	}
	strong := 0
	for _, n := range neighbours {
		if n.SignalDBm >= StrongSignalDBm {
			strong++
		}
	}
	if strong >= threshold {
		return Leaf
	}
	return Mesh
}
