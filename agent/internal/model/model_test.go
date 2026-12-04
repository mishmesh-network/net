// SPDX-License-Identifier: GPL-3.0-or-later

package model

import (
	"reflect"
	"testing"
)

func TestFunctions(t *testing.T) {
	cases := []struct {
		name string
		dev  Device
		want []Function
	}{
		{"S1 Pi with Spot over Ethernet", Device{Capabilities: []Capability{Eth}, SpotAttached: true, Links: 1}, []Function{AP, Manager}},
		{"S2b Pi uplink only", Device{Capabilities: []Capability{WiFiSTA}, Links: 1}, []Function{Manager}},
		{"S2d bridge needs consent", Device{Capabilities: []Capability{WiFiMesh, Eth}, Links: 2}, []Function{Manager}},
		{"S2d bridge", Device{Capabilities: []Capability{WiFiMesh, Eth}, Links: 2, AllowBridge: true}, []Function{Bridge, Manager}},
		{"S3 Gate", Device{Capabilities: []Capability{BLE, LoRa, WiFiAP}, Links: 1, GatewayBlocks: 1}, []Function{AP, Gateway, Manager}},
	}
	for _, c := range cases {
		if got := Functions(c.dev); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestCanServeAndLinkOnOneRadio(t *testing.T) {
	if CanServeAndLinkOnOneRadio(Device{Capabilities: []Capability{WiFiAP, WiFiSTA}}) {
		t.Error("AP+STA without concurrency must be refused")
	}
	if !CanServeAndLinkOnOneRadio(Device{Capabilities: []Capability{WiFiAP, WiFiSTA, WiFiConcurrent}}) {
		t.Error("AP+STA with concurrency must be allowed")
	}
}
