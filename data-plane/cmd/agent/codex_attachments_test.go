package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Synthetic images only: a real JPEG/PNG signature followed by filler. No user
// file and no attachment content reaches a log or an assertion message — the
// tests compare counts and digests.
func syntheticPNG(size int) []byte {
	out := append([]byte{}, pngMagic...)
	return append(out, bytes.Repeat([]byte{'p'}, size-len(pngMagic))...)
}

func syntheticJPEG(size int) []byte {
	out := append([]byte{}, jpegMagic...)
	return append(out, bytes.Repeat([]byte{'j'}, size-len(jpegMagic))...)
}

func digestOf(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func TestSniffImageKindReadsTheBytesNotTheName(t *testing.T) {
	for name, tc := range map[string]struct {
		in   []byte
		kind string
		ok   bool
	}{
		"png":            {syntheticPNG(64), "png", true},
		"jpeg":           {syntheticJPEG(64), "jpeg", true},
		"pdf":            {[]byte("%PDF-1.7\n..."), "", false},
		"text":           {[]byte("this is not an image at all"), "", false},
		"gif":            {[]byte("GIF89a....."), "", false},
		"empty":          {nil, "", false},
		"short png":      {pngMagic[:4], "", false},
		"png body only":  {[]byte("IHDR...."), "", false},
		"jpeg truncated": {jpegMagic[:2], "", false},
	} {
		t.Run(name, func(t *testing.T) {
			kind, ok := sniffImageKind(tc.in)
			if ok != tc.ok || kind.name != tc.kind {
				t.Fatalf("sniffImageKind = (%q, %v), want (%q, %v)", kind.name, ok, tc.kind, tc.ok)
			}
		})
	}
}

// A PDF with a JPEG signature glued on front is still refused as a PDF by
// anything that reads further, but the point here is the inverse: a file whose
// *declared* type says image and whose bytes do not is refused, because only
// the bytes are consulted.
func TestPutRefusesDisguisedAndUnsupportedFiles(t *testing.T) {
	store := newAttachmentStore(t.TempDir())
	for name, body := range map[string][]byte{
		"pdf":           []byte("%PDF-1.7\n1 0 obj\n"),
		"text":          []byte("plain text pretending to be a photo"),
		"png magic cut": pngMagic[:3],
	} {
		t.Run(name, func(t *testing.T) {
			_, err := store.Put(bytes.NewReader(body))
			if !errors.Is(err, errAttachmentUnsupported) {
				t.Fatalf("Put(%s) err = %v, want errAttachmentUnsupported", name, err)
			}
		})
	}
	if _, err := store.Put(bytes.NewReader(nil)); !errors.Is(err, errAttachmentEmpty) {
		t.Fatalf("empty Put err = %v, want errAttachmentEmpty", err)
	}
	// Nothing was written for any refusal: an accepted attachment is the only
	// thing that ever gets a path.
	stored, err := store.List()
	if err != nil || len(stored) != 0 {
		t.Fatalf("List after refusals = %v (err %v), want empty", stored, err)
	}
}

func TestPutSizeBoundaryExactlyAtTheLimitIsAccepted(t *testing.T) {
	store := newAttachmentStore(t.TempDir())
	exact := syntheticPNG(maxAttachmentBytes)
	got, err := store.Put(bytes.NewReader(exact))
	if err != nil {
		t.Fatalf("Put at the limit: %v", err)
	}
	if got.Bytes != maxAttachmentBytes {
		t.Fatalf("Bytes = %d, want %d", got.Bytes, maxAttachmentBytes)
	}
	if got.Digest != digestOf(exact) {
		t.Fatal("digest does not match the bytes that were sent")
	}

	over := syntheticPNG(maxAttachmentBytes + 1)
	if _, err := store.Put(bytes.NewReader(over)); !errors.Is(err, errAttachmentTooLarge) {
		t.Fatalf("Put one byte over err = %v, want errAttachmentTooLarge", err)
	}
	// The rejected file left nothing behind, so only the accepted one is there.
	stored, err := store.List()
	if err != nil || len(stored) != 1 || stored[0] != got.Digest {
		t.Fatalf("List = %v (err %v), want just the accepted digest", stored, err)
	}
}

// What landed on disk must be the same bytes, byte count and SHA-256 as what
// was sent — this is the property a chat attachment is useless without.
func TestPutStoresTheExactBytes(t *testing.T) {
	dir := t.TempDir()
	store := newAttachmentStore(dir)
	original := syntheticJPEG(5000)
	got, err := store.Put(bytes.NewReader(original))
	if err != nil {
		t.Fatalf("Put: %v", err)
	}
	resolved, err := store.Resolve([]string{got.Digest})
	if err != nil || len(resolved) != 1 {
		t.Fatalf("Resolve: %v (%d)", err, len(resolved))
	}
	onDisk, err := os.ReadFile(resolved[0].Path)
	if err != nil {
		t.Fatalf("read stored attachment: %v", err)
	}
	if len(onDisk) != len(original) {
		t.Fatalf("stored %d bytes, sent %d", len(onDisk), len(original))
	}
	if digestOf(onDisk) != digestOf(original) {
		t.Fatal("stored bytes do not hash to the sent bytes")
	}
	if got.Kind != "jpeg" {
		t.Fatalf("Kind = %q, want jpeg", got.Kind)
	}
	if filepath.Ext(resolved[0].Path) != imageJPEG.ext {
		t.Fatalf("stored under %q, want a %s name", resolved[0].Path, imageJPEG.ext)
	}
}

// A retried message sends the same bytes again. Content addressing makes that
// the same file in the same place, so the turn cannot end up with two copies.
func TestPutIsIdempotentForTheSameBytes(t *testing.T) {
	store := newAttachmentStore(t.TempDir())
	body := syntheticPNG(2048)
	first, err := store.Put(bytes.NewReader(body))
	if err != nil || !first.Stored {
		t.Fatalf("first Put = %+v, err %v", first, err)
	}
	second, err := store.Put(bytes.NewReader(body))
	if err != nil {
		t.Fatalf("second Put: %v", err)
	}
	if second.Digest != first.Digest || second.Bytes != first.Bytes {
		t.Fatalf("retry produced a different attachment: %+v vs %+v", second, first)
	}
	if second.Stored {
		t.Fatal("retry reported a new file; it should report the one already stored")
	}
	stored, err := store.List()
	if err != nil || len(stored) != 1 {
		t.Fatalf("List = %v (err %v), want exactly one file after a retry", stored, err)
	}
}

func TestResolveRejectsMalformedAndForeignDigests(t *testing.T) {
	store := newAttachmentStore(t.TempDir())
	body := syntheticPNG(128)
	mine, err := store.Put(bytes.NewReader(body))
	if err != nil {
		t.Fatalf("Put: %v", err)
	}

	// A digest from another session's conversation is simply not in this pod's
	// directory. There is no path, URI or URL a caller can send instead — the
	// only accepted shape is 64 hex characters, which this store looks up in
	// its own directory and nowhere else.
	other := newAttachmentStore(t.TempDir())
	foreign, err := other.Put(bytes.NewReader(syntheticJPEG(128)))
	if err != nil {
		t.Fatalf("other Put: %v", err)
	}
	if _, err := store.Resolve([]string{foreign.Digest}); !errors.Is(err, errAttachmentUnknown) {
		t.Fatalf("Resolve(other session's digest) err = %v, want errAttachmentUnknown", err)
	}

	for name, digest := range map[string]string{
		"traversal":   "../../etc/passwd",
		"absolute":    "/etc/passwd",
		"file url":    "file:///etc/passwd",
		"http url":    "https://example.com/a.png",
		"with suffix": mine.Digest + ".png",
		"uppercase":   strings.ToUpper(mine.Digest),
		"short":       mine.Digest[:32],
		"empty":       "",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := store.Resolve([]string{digest}); !errors.Is(err, errAttachmentDigest) {
				t.Fatalf("Resolve(%q) err = %v, want errAttachmentDigest", name, err)
			}
		})
	}

	// The real one still resolves, so the refusals above are about the input
	// and not about the store being broken.
	if got, err := store.Resolve([]string{mine.Digest}); err != nil || len(got) != 1 {
		t.Fatalf("Resolve(own digest) = %v, err %v", got, err)
	}
}

func TestResolveEnforcesPerMessageRules(t *testing.T) {
	store := newAttachmentStore(t.TempDir())
	put := func(size int, seed byte) string {
		body := syntheticPNG(size)
		body[len(body)-1] = seed // a distinct digest per file
		got, err := store.Put(bytes.NewReader(body))
		if err != nil {
			t.Fatalf("Put: %v", err)
		}
		return got.Digest
	}

	t.Run("duplicates inside one message collapse", func(t *testing.T) {
		d := put(256, 1)
		got, err := store.Resolve([]string{d, d, d})
		if err != nil {
			t.Fatalf("Resolve: %v", err)
		}
		if len(got) != 1 {
			t.Fatalf("got %d attachments, want 1: naming one photo twice must not show it twice", len(got))
		}
	})

	t.Run("exactly the per-message total is accepted", func(t *testing.T) {
		// Two files of half the total each: 20 MiB on the nose.
		half := maxMessageAttachmentBytes / 2
		a, b := put(half, 2), put(half, 3)
		got, err := store.Resolve([]string{a, b})
		if err != nil {
			t.Fatalf("Resolve at the message limit: %v", err)
		}
		var total int64
		for _, r := range got {
			total += r.Bytes
		}
		if total != maxMessageAttachmentBytes {
			t.Fatalf("total = %d, want %d", total, maxMessageAttachmentBytes)
		}
	})

	t.Run("one byte over the per-message total is refused", func(t *testing.T) {
		half := maxMessageAttachmentBytes / 2
		a, b := put(half, 4), put(half, 5)
		extra := put(len(pngMagic)+1, 6)
		if _, err := store.Resolve([]string{a, b, extra}); !errors.Is(err, errAttachmentsTooLarge) {
			t.Fatalf("Resolve over the message limit err = %v, want errAttachmentsTooLarge", err)
		}
	})

	t.Run("too many attachments", func(t *testing.T) {
		digests := make([]string, 0, maxAttachmentsPerMessage+1)
		for i := 0; i <= maxAttachmentsPerMessage; i++ {
			digests = append(digests, put(64, byte(100+i)))
		}
		if _, err := store.Resolve(digests); !errors.Is(err, errAttachmentsTooMany) {
			t.Fatalf("Resolve err = %v, want errAttachmentsTooMany", err)
		}
	})

	t.Run("no attachments is not an error", func(t *testing.T) {
		got, err := store.Resolve(nil)
		if err != nil || got != nil {
			t.Fatalf("Resolve(nil) = %v, err %v", got, err)
		}
	})
}

// turnDigest is what a turn key replays on. Same words and same photos replay;
// same words with different photos must not.
func TestTurnDigestCoversAttachments(t *testing.T) {
	a := resolvedAttachment{Digest: strings.Repeat("a", 64)}
	b := resolvedAttachment{Digest: strings.Repeat("b", 64)}
	if turnDigest("hi", nil) != promptDigest("hi") {
		t.Fatal("with no attachments the digest must stay exactly promptDigest, or old turn keys stop replaying")
	}
	if turnDigest("hi", []resolvedAttachment{a}) == turnDigest("hi", nil) {
		t.Fatal("adding a photo must change the digest")
	}
	if turnDigest("hi", []resolvedAttachment{a}) == turnDigest("hi", []resolvedAttachment{b}) {
		t.Fatal("a different photo must change the digest")
	}
	if turnDigest("hi", []resolvedAttachment{a}) != turnDigest("hi", []resolvedAttachment{a}) {
		t.Fatal("the same message must digest the same, or a retry would not replay")
	}
}
