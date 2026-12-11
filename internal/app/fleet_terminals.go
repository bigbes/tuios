package app

import (
	tea "charm.land/bubbletea/v2"
	"cmp"
	"github.com/Gaurav-Gosain/tuios/internal/jsonx"
	"github.com/Gaurav-Gosain/tuios/internal/sessiontree"
	"slices"
	"strings"
	"time"
)

func hostPrefixes(names []string) map[string]string {
	names = slices.Compact(slices.Sorted(slices.Values(names)))
	for width := 1; ; width++ {
		seen := map[string]bool{}
		result := map[string]string{}
		for _, name := range names {
			chars := []rune(name)
			prefix := string(chars[:min(width, len(chars))])
			if seen[prefix] {
				break
			}
			seen[prefix] = true
			result[name] = prefix
		}
		if len(result) == len(names) {
			return result
		}
	}
}

func (e sidebarTerminalEntry) rowKind() sidebarRowKind {
	if e.remote {
		return sidebarRowHostTerminal
	}
	return sidebarRowWindow
}

func (m *OS) fleetTerminals(nodes []sessiontree.Node) []sidebarTerminalEntry {
	here := m.attachedMachine()
	names := []string{here}
	for _, h := range m.FederationHosts {
		names = append(names, h.Name)
	}
	prefixes := hostPrefixes(names)
	var out []sidebarTerminalEntry
	for _, s := range localSessionNodes(nodes) {
		if s.Kind != sessiontree.KindSession {
			continue
		}
		rows := m.sidebarTerminals([]sessiontree.Node{s}, s.ID)
		for i := range rows {
			rows[i].visitStamp = m.terminalVisits[terminalVisitKey(here, s.ID, rows[i].WindowID)]
			rows[i].Title = prefixes[here] + ":" + s.ID + " / " + rows[i].Title
		}
		out = append(out, rows...)
	}
	for _, h := range m.FederationHosts {
		if h.Name == here {
			continue
		}
		for _, s := range h.Sessions {
			for _, w := range s.Terminals {
				out = append(out, sidebarTerminalEntry{visitStamp: m.terminalVisits[terminalVisitKey(h.Name, s.Name, w.ID)], SessionID: h.Name + ":" + s.Name, WindowID: w.ID, Title: prefixes[h.Name] + ":" + s.Name + " / " + firstNonEmptyStr(w.Title, "shell"), State: w.State, WindowIndex: -1, remote: true})
			}
		}
	}
	slices.SortStableFunc(out, func(a, b sidebarTerminalEntry) int { return cmp.Compare(b.visitStamp, a.visitStamp) })
	return out
}

func terminalVisitKey(host, session, window string) string {
	return host + "\x00" + session + "\x00" + window
}

func (m *OS) recordTerminalVisit(host, session, window string) {
	if m.terminalVisits == nil {
		m.terminalVisits = make(map[string]int64)
	}
	m.terminalVisits[terminalVisitKey(host, session, window)] = time.Now().UnixNano()
	m.terminalVisitsGen++
	m.saveSidebarState()
}

type chatAddressMsg struct{ address, reason string }

func (m *OS) CopyMenuChatAddress() tea.Cmd {
	if m.menuFrom == nil {
		return nil
	}
	h := m.menuFrom.chatTarget
	return m.copyRailAddress(h.Kind, h.SessionID, h.WindowID)
}

func (m *OS) copyRailAddress(kind sidebarRowKind, target, window string) tea.Cmd {
	host := m.attachedMachine()
	if kind == sidebarRowHostAgent {
		var ok bool
		host, target, ok = strings.Cut(target, ":")
		if !ok {
			return nil
		}
	} else if kind != sidebarRowAgent {
		return nil
	}
	build := ""
	if m.DaemonClient != nil {
		build = m.DaemonClient.ClientVersion()
	}
	call := hostCaller(host, build)
	return func() tea.Msg {
		raw, err := call("get-chat-address", map[string]any{"session": target, "window": window}, 4*time.Second)
		if err != nil {
			return chatAddressMsg{reason: "Cannot read chat address: " + printableTitle(err.Error())}
		}
		var res struct{ Address string }
		if jsonx.Unmarshal(raw, &res) != nil || res.Address == "" || printableTitle(res.Address) != res.Address || strings.ContainsAny(res.Address, " \t\r\n") {
			return chatAddressMsg{reason: "No chat address for this agent"}
		}
		return chatAddressMsg{address: res.Address}
	}
}
