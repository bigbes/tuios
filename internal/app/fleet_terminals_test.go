package app

import (
	"github.com/Gaurav-Gosain/tuios/internal/session"
	"maps"
	"strings"
	"testing"
)

func TestFleetFixedHostPrefixes(t *testing.T) {
	for _, tc := range []struct {
		names []string
		want  map[string]string
	}{{[]string{"local", "bayun"}, map[string]string{"local": "l", "bayun": "b"}}, {[]string{"local", "bayun", "buyab", "bayun"}, map[string]string{"local": "lo", "bayun": "ba", "buyab": "bu"}}} {
		if got := hostPrefixes(tc.names); !maps.Equal(got, tc.want) {
			t.Fatalf("%v: %v", tc.names, got)
		}
	}
}
func TestFleetTerminalTargets(t *testing.T) {
	m := hostRailOS(t)
	s := &m.FederationHosts[1].Sessions[0]
	s.Terminals = []session.RailTerminal{{ID: "aaaaaaaa1111", Title: "renamed shell"}}
	var local, remote bool
	for _, e := range m.fleetTerminals(m.BuildSessionTree().Sessions) {
		if e.WindowID != "aaaaaaaa1111" {
			continue
		}
		switch e.rowKind() {
		case sidebarRowWindow:
			local = strings.HasPrefix(e.Title, "l:home / ")
		case sidebarRowHostTerminal:
			remote = e.Title == "b:api / renamed shell" && e.SessionID == "build:api"
		}
	}
	if !local || !remote {
		t.Fatalf("local=%t remote=%t", local, remote)
	}
}
