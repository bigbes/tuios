package app

import (
	"fmt"
	"github.com/Gaurav-Gosain/tuios/internal/session"
	"testing"
)

func TestFleetVisitsSurviveReattach(t *testing.T) {
	m := hostRailOS(t)
	s := &m.FederationHosts[1].Sessions[0]
	id := m.Windows[0].ID
	s.Name = m.SessionName
	s.Terminals = []session.RailTerminal{{ID: id, Title: "remote shell"}}
	m.FocusedWindow = 0
	m.noteGotoPlace()
	m.AttachedHost = "build"
	m.noteGotoPlace()
	m.noteGotoPlace()
	m.AttachedHost = ""
	m.terminalVisits = nil
	m.loadSidebarState()
	rows := m.fleetTerminals(m.BuildSessionTree().Sessions)
	if len(rows) < 2 || !rows[0].remote || rows[0].WindowID != id || rows[1].remote || rows[1].WindowID != id {
		t.Fatalf("want remote then local twin; got %+v", rows)
	}
}

func TestFleetTerminalsWheelReachesLastRemotePane(t *testing.T) {
	withSections(t, "sessions:25,terminals,agents:34")
	m := hostRailOS(t)
	s := &m.FederationHosts[1].Sessions[0]
	for i := range 60 {
		s.Terminals = append(s.Terminals, session.RailTerminal{ID: fmt.Sprintf("pane-%02d", i), Title: fmt.Sprintf("shell %02d", i)})
	}
	m.sidebarPanelLines()
	hasLast := func() bool {
		for _, h := range m.SidebarHits {
			if h.Kind == sidebarRowHostTerminal && h.WindowID == "pane-59" {
				return true
			}
		}
		return false
	}
	if hasLast() {
		t.Fatal("fixture did not overflow")
	}
	for range 64 {
		y := m.sidebarSectionY[sidebarSectionTerminals][0]
		if !m.SidebarWheel(1, y, false) {
			t.Fatal("wheel not handled")
		}
		m.sidebarPanelLines()
		if hasLast() {
			return
		}
	}
	t.Fatal("could not scroll to the last pane")
}
