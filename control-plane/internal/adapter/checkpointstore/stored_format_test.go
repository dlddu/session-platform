package checkpointstore

import (
	"testing"

	"github.com/dlddu/session-platform/control-plane/internal/session"
)

// Constraint C2 (docs/constraints.md): the S3 keys an earlier image wrote are
// the keys this one reads. A checkpoint ref stored in a session record or a
// manifest names the object by its full key, and a recovery looks a manifest
// up by session id alone, so neither layout may move.
func TestStoredObjectKeysAreStable(t *testing.T) {
	const id = "0123456789abcdef0123456789abcdef"
	s := newWithAPI(nil, "session-archives", "")
	if got, want := s.key(manifestKey(id)), "checkpoints/manifests/"+id+".json"; got != want {
		t.Errorf("manifest key = %q, want %q", got, want)
	}
	if got, want := s.key(session.ArchiveKey(id)), "checkpoints/sessions/"+id+"/checkpoint.tar"; got != want {
		t.Errorf("archive key = %q, want %q", got, want)
	}
	// A ref as a session record written on 2026-12-13 carries it.
	bucket, key, err := parseRef("s3://session-archives/checkpoints/sessions/" + id + "/checkpoint.tar")
	if err != nil {
		t.Fatal(err)
	}
	if bucket != "session-archives" || key != "checkpoints/sessions/"+id+"/checkpoint.tar" {
		t.Errorf("parseRef = %q, %q", bucket, key)
	}
}
