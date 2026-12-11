package session

import (
	"os"
	"path/filepath"
	"testing"
)

func TestChatAddressFromListener(t *testing.T) {
	dir := t.TempDir()
	if got := chatAddress(dir, "pih", "session"); got != "" {
		t.Fatal(got)
	}
	const handle = "pi@ai-workspace#c400e8f4"
	p := filepath.Join(dir, "pi-session.state.json")
	if err := os.WriteFile(p, []byte(`{"handle":"`+handle+`"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if got := chatAddress(dir, "pih", "session"); got != handle {
		t.Fatal(got)
	}
	if got := chatAddress(dir, "claude", "session"); got != "" {
		t.Fatal(got)
	}
}
