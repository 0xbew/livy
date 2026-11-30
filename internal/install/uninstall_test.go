package install

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Guards: `livy uninstall --purge` leaving ~/.livy/githooks behind once it has restored every
// repo it routed through it, and, with install.json gone, leaving the Codex relay's systemd
// unit enabled and on disk.
func TestUninstallPurgeLeavesNothingBehind(t *testing.T) {
	cases := []struct {
		name     string
		lay      func(t *testing.T, home string)
		wantCall string // a service call uninstall must make, "" for none
	}{
		{"a repo's hooks routed through Livy", func(t *testing.T, home string) {
			repo := trackedRepo(t, map[string]string{"commit-msg": "#!/bin/sh\nexit 0\n"})
			rec, msg, bad := installRedirect(repo, hookCmd{bin: filepath.Join(home, ".livy", "bin", "livy")}, home, nil, false)
			if bad || rec == nil {
				t.Fatalf("install: %s", msg)
			}
			if err := saveState(filepath.Join(home, ".livy", "install.json"), State{HookRedirects: []hookRedirect{*rec}}); err != nil {
				t.Fatal(err)
			}
		}, ""},
		{"the Codex relay with install.json gone", func(t *testing.T, home string) {
			unit := filepath.Join(home, ".config", "systemd", "user", relayUnit+".service")
			if err := os.MkdirAll(filepath.Dir(unit), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(unit, []byte("[Service]\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}, "systemctl --user disable --now " + relayUnit + ".service"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			home := scratchHome(t)
			c.lay(t, home)
			if code := Uninstall([]string{"--purge"}, io.Discard, io.Discard); code != 0 {
				t.Fatalf("uninstall exited %d", code)
			}
			var left []string
			_ = filepath.WalkDir(home, func(p string, d os.DirEntry, err error) error {
				rel, _ := filepath.Rel(home, p)
				if err == nil && !d.IsDir() && rel != "calls" && !strings.HasPrefix(rel, "fakebin") {
					left = append(left, rel)
				}
				return nil
			})
			if _, err := os.Stat(filepath.Join(home, ".livy", "githooks")); err == nil {
				left = append(left, ".livy/githooks")
			}
			if len(left) > 0 {
				t.Errorf("uninstall --purge left %v", left)
			}
			if calls, _ := os.ReadFile(filepath.Join(home, "calls")); !strings.Contains(string(calls), c.wantCall) {
				t.Errorf("uninstall did not run %q; it ran:\n%s", c.wantCall, calls)
			}
		})
	}
}
