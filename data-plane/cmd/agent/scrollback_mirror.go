// A copy of a workload's scrollback on the pod's own disk, so a container
// restart keeps it (AC-E3 커서 연속성, 2026-12-04 개정).
//
// The scrollback lives in the agent's memory. A checkpoint archives it and a
// restore puts it back (AC-E5), but a container that restarts inside the same
// pod — an OOM kill, a crash — starts a new agent process with an empty one,
// while the session's state directory on the pod's emptyDir carries on. Turn
// numbers then begin again at 1 and every cursor a reader holds points past
// the end of the new buffer: a reader following a turn never sees it begin.
//
// The mirror is a file beside the state directory, on the same emptyDir, so it
// lives exactly as long as the pod. It is not in the archive (the archive has
// its own scrollback entry) and a new pod never finds one, so it only ever
// speaks for a restart of this pod's container.
//
// Every write reaches the file before the buffer, under the buffer's lock, so
// what comes back after a restart is never shorter than what a reader was
// given. A write that fails stops the mirror and deletes the file: a restart
// then starts empty, as it did before the mirror, rather than resuming from a
// copy that is missing bytes a reader already has.
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// scrollbackMirrorSuffix names the mirror after its state directory:
// /session/state keeps /session/state.scrollback.
const scrollbackMirrorSuffix = ".scrollback"

// scrollbackMirrorPath is where the scrollback of the workload at stateDir is
// kept. It sits beside the state directory, not in it, so the state archive
// does not carry it twice.
func scrollbackMirrorPath(stateDir string) string {
	return filepath.Clean(stateDir) + scrollbackMirrorSuffix
}

type scrollbackMirror struct {
	path   string
	file   *os.File
	onFail func(error)
}

// write appends p. A nil mirror does nothing, which is what a scrollback with
// no mirror attached is.
func (m *scrollbackMirror) write(p []byte) {
	if m == nil || m.file == nil {
		return
	}
	if _, err := m.file.Write(p); err != nil {
		m.fail(fmt.Errorf("append to scrollback mirror: %w", err))
	}
}

// replace makes the file hold exactly p, as a restore replaces the buffer.
func (m *scrollbackMirror) replace(p []byte) {
	if m == nil || m.file == nil {
		return
	}
	if err := m.file.Truncate(0); err != nil {
		m.fail(fmt.Errorf("truncate scrollback mirror: %w", err))
		return
	}
	m.write(p)
}

func (m *scrollbackMirror) fail(err error) {
	_ = m.file.Close()
	m.file = nil
	if rmErr := os.Remove(m.path); rmErr != nil && !errors.Is(rmErr, fs.ErrNotExist) {
		err = errors.Join(err, fmt.Errorf("remove scrollback mirror: %w", rmErr))
	}
	if m.onFail != nil {
		m.onFail(err)
	}
}

// readScrollbackMirror returns what a previous container of this pod left at
// path: nothing when there is no file, and an error when there is one that
// cannot be used — unreadable, or larger than the scrollback may ever be.
func readScrollbackMirror(path string, limit int) ([]byte, error) {
	data, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, nil
	case err != nil:
		return nil, fmt.Errorf("read scrollback mirror: %w", err)
	case len(data) > limit:
		return nil, fmt.Errorf("scrollback mirror holds %d bytes, over the %d-byte scrollback limit", len(data), limit)
	}
	return data, nil
}

// mirrorTo starts keeping b at path. resumed says the file already holds
// exactly b's bytes — a restart that just loaded them from it — so it is
// appended to as it is; otherwise it is written afresh from b.
func (b *scrollback) mirrorTo(path string, resumed bool, onFail func(error)) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	flags := os.O_WRONLY | os.O_CREATE | os.O_APPEND
	if !resumed {
		flags |= os.O_TRUNC
	}
	file, err := os.OpenFile(path, flags, 0o600)
	if err != nil {
		return fmt.Errorf("open scrollback mirror: %w", err)
	}
	if !resumed && len(b.buf) > 0 {
		if _, err := file.Write(b.buf); err != nil {
			_ = file.Close()
			_ = os.Remove(path)
			return fmt.Errorf("write scrollback mirror: %w", err)
		}
	}
	b.mirror = &scrollbackMirror{path: path, file: file, onFail: onFail}
	return nil
}
