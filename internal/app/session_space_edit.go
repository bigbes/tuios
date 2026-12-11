package app

import "github.com/Gaurav-Gosain/tuios/internal/sessiontree"

func sessionSpaceMenuItem() ContextMenuItem {
	return ContextMenuItem{Label: "Change space…", Action: "change_session_space"}
}

func (m *OS) sessionSpaceTarget(host, name string) (string, bool) {
	if name == "" {
		return "", false
	}
	if host == m.attachedMachine() {
		if name == m.SessionName {
			return m.SessionSpace, !m.SessionGlobal
		}
		if m.DaemonClient != nil {
			for _, n := range localSessionNodes(m.BuildSessionTree().Sessions) {
				if n.Kind == sessiontree.KindSession && n.ID == name {
					return n.Space, !n.Global
				}
			}
		}
		return "", false
	}
	for _, h := range m.FederationHosts {
		if h.Name != host {
			continue
		}
		for _, s := range h.Sessions {
			if s.Name == name {
				return s.Space, !s.Global && m.hostIsUp(host)
			}
		}
	}
	return "", false
}

func (m *OS) BeginSessionSpaceEdit() {
	host, name := m.attachedMachine(), m.SessionName
	if m.menuFrom != nil {
		if m.menuFrom.SessionID != "" {
			name = m.menuFrom.SessionID
		}
		if m.menuFrom.spaceHost != "" {
			host = m.menuFrom.spaceHost
		}
	}
	space, ok := m.sessionSpaceTarget(host, name)
	if !ok {
		m.ShowNotification("This session cannot be filed under a space", "warning", m.Settings.NotificationDuration)
		return
	}
	m.RenameKind, m.RenameTargetID = RenameSpace, name
	m.renameMachine, m.renameSeed = host, space
	m.rename.Set(space)
}
