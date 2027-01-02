package session

import (
	"encoding/json"
	"fmt"
	"regexp"
	"time"
)

// ManifestVersion is the only manifest layout this control plane writes and reads.
const ManifestVersion = 1

// Manifest is the session record that outlives the session (AC-B4). It is
// written next to the archives on every committed snapshot, because the
// ConfigMap record is deleted with the session and the archive alone does not
// say which workload, model or tenant it belongs to.
type Manifest struct {
	Version          int          `json:"version"`
	ID               string       `json:"id"`
	Name             string       `json:"name"`
	WorkloadType     WorkloadType `json:"workloadType"`
	Model            string       `json:"model,omitempty"`
	Plugins          []string     `json:"plugins,omitempty"`
	ReasoningEffort  string       `json:"reasoningEffort,omitempty"`
	MemoryMultiplier int          `json:"memoryMultiplier,omitempty"`
	Role             bool         `json:"role,omitempty"`
	Tenant           string       `json:"tenant,omitempty"`
	CreatedAt        time.Time    `json:"createdAt"`
	Checkpoint       Checkpoint   `json:"checkpoint"`
	// AutoArchive is only read: control planes that kept a deleted session's
	// archives named its last pod's automatic archive here, newer than
	// Checkpoint when it was uploaded.
	AutoArchive *Checkpoint `json:"autoArchive,omitempty"`
}

var sessionIDPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

// ValidSessionID reports whether id has the shape the control plane issues.
// The manifest key is built from the id, so anything else must never reach
// the object store.
func ValidSessionID(id string) bool {
	return sessionIDPattern.MatchString(id)
}

// ManifestFor captures sess with the archive it is being frozen into.
func ManifestFor(sess *Session, cp *Checkpoint) Manifest {
	m := Manifest{
		Version:         ManifestVersion,
		ID:              sess.ID,
		Name:            sess.Name,
		WorkloadType:    sess.WorkloadType,
		Model:           sess.Model,
		Plugins:         append([]string(nil), sess.Plugins...),
		ReasoningEffort: sess.ReasoningEffort,
		Role:            sess.Role,
		Tenant:          sess.Tenant,
		CreatedAt:       sess.CreatedAt,
	}
	m.MemoryMultiplier = sess.MemoryMultiplier
	if cp != nil {
		m.Checkpoint = *cp
		m.Checkpoint.AbortToken = ""
	}
	return m
}

// DecodeManifest parses a stored manifest and refuses one this control plane
// cannot faithfully turn back into a session.
func DecodeManifest(wire []byte) (*Manifest, error) {
	var m Manifest
	if err := json.Unmarshal(wire, &m); err != nil {
		return nil, fmt.Errorf("decode session manifest: %w", err)
	}
	var legacy LegacyDoubleMemory
	if err := json.Unmarshal(wire, &legacy); err != nil {
		return nil, fmt.Errorf("decode session manifest: %w", err)
	}
	legacy.Fold(&m.MemoryMultiplier)
	if m.Version != ManifestVersion {
		return nil, fmt.Errorf("session manifest version %d is not supported", m.Version)
	}
	if !ValidSessionID(m.ID) || (m.Checkpoint.Ref == "" && (m.AutoArchive == nil || m.AutoArchive.Ref == "")) {
		return nil, fmt.Errorf("session manifest for %q is incomplete", m.ID)
	}
	return &m, nil
}

// SnapshotSession is the frozen session record a recovery puts back.
func (m *Manifest) SnapshotSession(now time.Time) *Session {
	cp := m.Checkpoint
	return &Session{
		ID:               m.ID,
		WorkloadType:     m.WorkloadType,
		Model:            m.Model,
		Plugins:          append([]string(nil), m.Plugins...),
		ReasoningEffort:  m.ReasoningEffort,
		MemoryMultiplier: m.MemoryMultiplier,
		Role:             m.Role,
		Tenant:           m.Tenant,
		Name:             m.Name,
		State:            StateSnapshot,
		CreatedAt:        m.CreatedAt,
		LastAccess:       now,
		Checkpoint:       &cp,
	}
}

// ArchiveKey is the session's one archive object, relative to the store's
// prefix. A snapshot and the pod's automatic archive both overwrite it (AC-B5).
func ArchiveKey(id string) string {
	return "sessions/" + id + "/checkpoint.tar"
}

// LeftoverArchiveKey is where a leftover pod's own archive goes — one key per
// pod, under the session it carries the id of.
//
// It cannot be ArchiveKey. That key is one per session and every writer
// overwrites it, while a pod no record names is precisely one whose state may
// have diverged from what is stored there: it kept running after the snapshot
// was taken, or beside the pod a restore brought up. Archiving it to the
// session's key would replace the session's current archive with a stale pod's
// contents — losing the thing the archive exists to keep, in the act of
// preserving the thing it was never meant to hold. A key of its own keeps both.
func LeftoverArchiveKey(id, pod string) string {
	return "sessions/" + id + "/leftover/" + pod + ".tar"
}

// SnapshotWriter names a snapshot's archive by its generation.
func SnapshotWriter(generation string) string { return "generation:" + generation }

// PodWriter names a pod's automatic archive by the pod.
func PodWriter(pod string) string { return "pod:" + pod }
