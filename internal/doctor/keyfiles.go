package doctor

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/0xbew/livy/internal/hook"
	"github.com/0xbew/livy/internal/install"
	"github.com/0xbew/livy/internal/relay"
)

// checkKeyFiles fails when a file holding the relay key is readable by anyone but its owner:
// the key file, Codex's config whose table carries it, and Claude Code's settings whose
// per-signal headers carry it (--otel-around-managed). Any local user holding the key can
// send the receiver or relay data as this person.
func checkKeyFiles(r *Report) {
	files := keyFiles()
	if len(files) == 0 {
		return
	}
	var open []string
	for _, path := range files {
		if fi, err := os.Stat(path); err == nil && fi.Mode().Perm()&0o077 != 0 {
			open = append(open, fmt.Sprintf("%s (%#o)", path, fi.Mode().Perm()))
		}
	}
	if len(open) > 0 {
		r.add(Fail, "key files", "%s hold the relay key and are readable by others; chmod 600 them, or re-run livy install",
			strings.Join(open, ", "))
		return
	}
	r.add(OK, "key files", "the relay key is only in owner-only files: %s", strings.Join(files, ", "))
}

// keyFiles are the files on this machine that hold the relay key now.
func keyFiles() []string {
	var files []string
	if dir := hook.DataDir(); relay.ReadKey(dir) != "" {
		files = append(files, filepath.Join(dir, relay.KeyFile))
	}
	_, settings := install.Recorded()
	if codex := install.RecordedCodexConfig(); codex != "" {
		if raw, err := os.ReadFile(codex); err == nil && bytes.Contains(raw, []byte(strconv.Quote(relay.KeyHeader))) {
			files = append(files, codex)
		}
	}
	if raw, err := os.ReadFile(settings); err == nil && settingsHoldKey(raw) {
		files = append(files, settings)
	}
	return files
}

// settingsHoldKey says a Claude Code settings file's env holds a relay key header.
func settingsHoldKey(raw []byte) bool {
	var doc struct {
		Env map[string]any `json:"env"`
	}
	if json.Unmarshal(raw, &doc) != nil {
		return false
	}
	for _, v := range doc.Env {
		if s, _ := v.(string); strings.HasPrefix(s, relay.KeyHeader+"=") {
			return true
		}
	}
	return false
}
