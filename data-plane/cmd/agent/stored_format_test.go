package main

import (
	"os"
	"path/filepath"
	"testing"
)

// Constraint C2 (docs/constraints.md): an archive an earlier image wrote is
// still restored by this one, so a frozen session wakes up with its files.
// The fixtures under testdata/formats are archives main 83268d2 wrote on the
// day in their names. Never regenerate or delete a fixture: a new layout adds a
// new one beside it.
func TestStoredStateArchivesStillRestore(t *testing.T) {
	read := func(t *testing.T, path string) string {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	restore := func(t *testing.T, fixture, sharedDir string, validate func(string) error) (string, string) {
		t.Helper()
		f, err := os.Open(filepath.Join("testdata", "formats", fixture))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		stateDir := filepath.Join(t.TempDir(), "state")
		scrollback, err := restoreStateArchive(f, stateDir, sharedDir, validate)
		if err != nil {
			t.Fatalf("restore %s: %v", fixture, err)
		}
		return stateDir, string(scrollback)
	}

	// A shell archive: no shared volume, a private file, an empty directory
	// and a symlink inside the tree.
	t.Run("shell", func(t *testing.T) {
		state, scrollback := restore(t, "shell-state-2026-12-13.tar", "", validateRestoredShellState)
		if scrollback != "$ echo hi\nhi\n" {
			t.Errorf("scrollback = %q", scrollback)
		}
		if got := read(t, filepath.Join(state, "home", ".bashrc")); got != "export PS1='$ '\n" {
			t.Errorf(".bashrc = %q", got)
		}
		notes := filepath.Join(state, "home", "work", "notes.txt")
		if got := read(t, notes); got != "fixture notes\n" {
			t.Errorf("notes.txt = %q", got)
		}
		if info, err := os.Stat(notes); err != nil || info.Mode().Perm() != 0o600 {
			t.Errorf("notes.txt mode = %v, %v; want 0600", info.Mode().Perm(), err)
		}
		if link, err := os.Readlink(filepath.Join(state, "home", "link")); err != nil || link != "work/notes.txt" {
			t.Errorf("link = %q, %v", link, err)
		}
		if info, err := os.Stat(filepath.Join(state, "home", "empty")); err != nil || !info.IsDir() {
			t.Errorf("empty dir: %v", err)
		}
	})

	// The same archive restored by a workload that now mounts a shared volume:
	// archives written before the shared root existed stay valid (AC-F5).
	t.Run("shell into a shared mount", func(t *testing.T) {
		shared := t.TempDir()
		restore(t, "shell-state-2026-12-13.tar", shared, validateRestoredShellState)
	})

	// An agent archive: workspace, home, the runtime state file and the
	// session's shared volume.
	t.Run("agent", func(t *testing.T) {
		shared := t.TempDir()
		state, scrollback := restore(t, "agent-state-2026-12-13.tar", shared, validateRestoredAgentState)
		if scrollback != "{\"type\":\"turn\"}\n" {
			t.Errorf("scrollback = %q", scrollback)
		}
		if got := read(t, filepath.Join(state, "workspace", "README.md")); got != "# fixture\n" {
			t.Errorf("README.md = %q", got)
		}
		if got := read(t, filepath.Join(state, "home", ".config", "tool.json")); got != "{\"a\":1}\n" {
			t.Errorf("tool.json = %q", got)
		}
		hasRun, err := loadRequiredClaudeRuntimeState(state)
		if err != nil || !hasRun {
			t.Errorf("runtime state = %v, %v; want hasRun", hasRun, err)
		}
		if got := read(t, filepath.Join(shared, "handoff.md")); got != "shared note\n" {
			t.Errorf("shared handoff.md = %q", got)
		}
	})
}
