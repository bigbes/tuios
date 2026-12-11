package app

import (
	"testing"

	"github.com/Gaurav-Gosain/tuios/internal/sessiontree"
)

func TestFederatedSidebarSections(t *testing.T) {
	m := hostRailOS(t)
	s := &m.FederationHosts[1].Sessions[0]
	s.Space = "ecosystem"
	s.Name = "home"
	s.Agents = []FederationAgent{{ID: "aaaaaaaa1111", State: "working"}}
	rows := m.sidebarMachineRows(nil, m.hostGroupNodes())
	grouped := false
	for i, row := range rows {
		if row.Kind == sessiontree.KindSpace && row.Space == "ecosystem" && i+1 < len(rows) {
			next := rows[i+1]
			grouped = next.Host == "build" && next.Space == row.Space && remoteSessionName(next) == "home"
		}
	}
	if !grouped {
		t.Fatalf("missing remote space and member: %+v", rows)
	}
	agents := m.sidebarAgents(m.BuildSessionTree().Sessions)
	targets := map[string]int{}
	for _, e := range agents {
		if e.WindowID == "aaaaaaaa1111" {
			_, target := e.railAgentTarget()
			targets[target]++
		}
	}
	if targets["home"] != 1 || targets["build:home"] != 1 {
		t.Fatalf("same-named local and remote panes: %v", targets)
	}
}
