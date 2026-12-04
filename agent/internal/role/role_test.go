// SPDX-License-Identifier: GPL-3.0-or-later

package role

import "testing"

func TestDecide(t *testing.T) {
	strong := func(n int) []Neighbour {
		out := make([]Neighbour, n)
		for i := range out {
			out[i] = Neighbour{ID: "n", SignalDBm: -50}
		}
		return out
	}
	cases := []struct {
		name  string
		nb    []Neighbour
		wired bool
		want  Role
	}{
		{"alone", nil, false, Mesh},
		{"few strong", strong(3), false, Mesh},
		{"dense", strong(7), false, Leaf},
		{"weak only", []Neighbour{{"a", -85}, {"b", -80}, {"c", -90}, {"d", -88}, {"e", -79}, {"f", -82}}, false, Mesh},
		{"wired", nil, true, Leaf},
	}
	for _, c := range cases {
		if got := Decide(c.nb, c.wired, 0); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
}
