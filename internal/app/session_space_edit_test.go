package app

import (
	"slices"
	"testing"
)

func TestSessionSpaceEditTargetsRemoteRow(t *testing.T) {
	m := hostRailOS(t)
	m.FederationHosts[1].Sessions[0].Space = "ecosystem"
	m.openSidebarContextMenu(sidebarRowHit{Kind: sidebarRowHostSession, SessionID: "build", WindowID: "api"}, 1, 1)
	cm := m.ContextMenu
	if cm == nil || !slices.ContainsFunc(cm.Items, func(item ContextMenuItem) bool { return item.Action == "change_session_space" }) {
		t.Fatal("remote session menu lacks the action")
	}
	m.carryMenuTarget(cm)
	m.CloseContextMenu()
	m.BeginSessionSpaceEdit()
	m.ClearMenuTarget()
	if m.RenameKind != RenameSpace || m.renameMachine != "build" || m.RenameTargetID != "api" || m.rename.String() != "ecosystem" {
		t.Fatal("did not load the remote session and its space")
	}
	if m.CommitRename() != nil {
		t.Fatal("unchanged field must not write")
	}
	m.SessionSpace = "lab"
	m.BeginSessionSpaceEdit()
	if m.RenameTargetID != "home" || m.renameMachine != "local" || m.rename.String() != "lab" {
		t.Fatal("palette action did not return to the current session")
	}
}
