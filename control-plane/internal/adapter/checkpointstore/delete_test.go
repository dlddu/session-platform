package checkpointstore

import (
	"context"
	"errors"
	"slices"
	"testing"
)

const otherID = "0123456789abcdef0123456789abcdee"

func TestS3_DeleteSessionObjectsRemovesOnlyThatSession(t *testing.T) {
	mine := []string{
		"p/auto/" + manifestID + "/sess-" + manifestID + "/checkpoint.tar",
		"p/manifests/" + manifestID + ".json",
		"p/sess-" + manifestID + "-r1/g/checkpoint.tar",
		"p/sess-" + manifestID + "/g/checkpoint.tar",
		"p/sessions/" + manifestID + "/checkpoint.tar",
		"p/sessions/" + manifestID + "/leftover/sess-a.tar",
		"p/sessions/" + manifestID + "/leftover/sess-b.tar",
	}
	others := []string{
		"p/auto/" + otherID + "/sess-" + otherID + "/checkpoint.tar",
		"p/manifests/" + otherID + ".json",
		"p/sess-" + otherID + "/g/checkpoint.tar",
		"p/sessions/" + otherID + "/checkpoint.tar",
		"p2/sessions/" + manifestID + "/checkpoint.tar",
	}
	fake := &fakeS3{keys: slices.Sorted(slices.Values(append(slices.Clone(mine), others...)))}
	if err := newWithAPI(fake, "b", "p").DeleteSessionObjects(context.Background(), manifestID); err != nil {
		t.Fatal(err)
	}
	if fake.deleted[0] != "p/manifests/"+manifestID+".json" {
		t.Fatalf("deleted %q first, want the manifest", fake.deleted[0])
	}
	if got := slices.Sorted(slices.Values(fake.deleted)); !slices.Equal(got, mine) {
		t.Fatalf("deleted %v, want %v", got, mine)
	}
}

func TestS3_DeleteSessionObjectsRefusesAMalformedID(t *testing.T) {
	for _, id := range []string{"", "0", "../x", manifestID[:31]} {
		fake := &fakeS3{keys: []string{"p/sessions/" + manifestID + "/checkpoint.tar"}}
		if err := newWithAPI(fake, "b", "p").DeleteSessionObjects(context.Background(), id); err == nil || len(fake.deleted) != 0 {
			t.Fatalf("id %q: err=%v deleted=%v, want a refusal", id, err, fake.deleted)
		}
	}
}

func TestS3_DeleteSessionObjectsKeepsArchivesWhileTheManifestStands(t *testing.T) {
	denied := errors.New("access denied")
	fake := &fakeS3{
		keys:      []string{"p/sessions/" + manifestID + "/checkpoint.tar"},
		deleteErr: map[string]error{"p/manifests/" + manifestID + ".json": denied},
	}
	if err := newWithAPI(fake, "b", "p").DeleteSessionObjects(context.Background(), manifestID); !errors.Is(err, denied) {
		t.Fatalf("err = %v, want %v", err, denied)
	}
	if len(fake.deleted) != 0 {
		t.Fatalf("deleted %v under a manifest that still names them", fake.deleted)
	}
}
