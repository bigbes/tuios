package session

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

func chatAddress(dir, harness, id string) string {
	if id == "" || len(id) > 256 {
		return ""
	}
	switch harness {
	case "pi", "pih", "piw":
		harness = "pi"
	case "claude-code", "claude":
		harness = "claude"
	case "codex":
	default:
		return ""
	}
	if harness != "claude" {
		id = harness + ":" + strings.TrimPrefix(id, harness+":")
	}
	key := strings.Map(func(r rune) rune {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("._-", r) {
			return r
		}
		return '-'
	}, id)
	p := filepath.Join(dir, key+".state.json")
	info, err := os.Lstat(p)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 65536 {
		return ""
	}
	f, err := os.Open(p)
	if err != nil {
		return ""
	}
	defer f.Close()
	var v struct{ Handle string }
	if json.NewDecoder(io.LimitReader(f, 65536)).Decode(&v) != nil || strings.IndexFunc(v.Handle, func(r rune) bool { return unicode.IsControl(r) || unicode.IsSpace(r) }) >= 0 {
		return ""
	}
	return v.Handle
}

func (d *Daemon) verbChatAddress(cs *connState, params json.RawMessage) (any, *verbError) {
	var p commonParams
	if v := decodeParams(params, &p); v != nil {
		return nil, v
	}
	s, v := d.resolveVerbSession(cs, p.Session)
	if v != nil {
		return nil, v
	}
	ws := s.GetState().Windows
	idx, err := findWindowStateIndex(ws, p.Window)
	if err != nil {
		return nil, mapResolveErr(err, s)
	}
	dir := os.Getenv("AGENTS_CHAT_STATE")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, newVerbError(ErrVerbInvalidParams, "no agents-chat state directory")
		}
		dir = filepath.Join(home, ".local", "state", "agents-chat")
	}
	w := ws[idx]
	return map[string]string{"address": chatAddress(dir, firstNonEmpty(w.AgentSessionHarness, w.AgentHarness), w.AgentSessionID)}, nil
}
