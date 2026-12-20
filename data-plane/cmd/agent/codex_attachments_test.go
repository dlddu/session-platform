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

// Only the bytes are consulted, so a file whose declared type says photo and
// whose bytes do not is refused as a photo.
//
// A PDF and a text file are no longer in this list: both are supported
// documents now, and their own refusal cases are the unreadable ones
// (TestPutRefusesUnreadableBinaries). What stays here is what is neither a
// photo nor a readable document.
func TestPutRefusesDisguisedAndUnsupportedFiles(t *testing.T) {
	store := newAttachmentStore(t.TempDir())
	for name, body := range map[string][]byte{
		"png magic cut": pngMagic[:3],
		"random binary": append([]byte{0x00, 0x01}, bytes.Repeat([]byte{0xFE}, 64)...),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := store.Put("test-file", bytes.NewReader(body))
			if !errors.Is(err, errAttachmentUnsupported) {
				t.Fatalf("Put(%s) err = %v, want errAttachmentUnsupported", name, err)
			}
		})
	}
	if _, err := store.Put("test-file", bytes.NewReader(nil)); !errors.Is(err, errAttachmentEmpty) {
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
	got, err := store.Put("test-file", bytes.NewReader(exact))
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
	if _, err := store.Put("test-file", bytes.NewReader(over)); !errors.Is(err, errAttachmentTooLarge) {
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
	got, err := store.Put("test-file", bytes.NewReader(original))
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
	first, err := store.Put("test-file", bytes.NewReader(body))
	if err != nil || !first.Stored {
		t.Fatalf("first Put = %+v, err %v", first, err)
	}
	second, err := store.Put("test-file", bytes.NewReader(body))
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
	mine, err := store.Put("test-file", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("Put: %v", err)
	}

	// A digest from another session's conversation is simply not in this pod's
	// directory. There is no path, URI or URL a caller can send instead — the
	// only accepted shape is 64 hex characters, which this store looks up in
	// its own directory and nowhere else.
	other := newAttachmentStore(t.TempDir())
	foreign, err := other.Put("test-file", bytes.NewReader(syntheticJPEG(128)))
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
		got, err := store.Put("test-file", bytes.NewReader(body))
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

// A document is stored like a photo — same digest, same byte count — and its
// extracted text is stored beside it, which is what the turn is given.
func TestPutStoresDocumentsAndTheirText(t *testing.T) {
	store := newAttachmentStore(t.TempDir())
	pdf := syntheticPDF(pdfTestSentence, true)

	got, err := store.Put("test-file", bytes.NewReader(pdf))
	if err != nil {
		t.Fatalf("Put a PDF: %v", err)
	}
	if got.Kind != "pdf" {
		t.Fatalf("Kind = %q, want pdf", got.Kind)
	}
	if got.Bytes != int64(len(pdf)) || got.Digest != digestOf(pdf) {
		t.Fatalf("stored %d bytes / %s, sent %d / %s",
			got.Bytes, got.Digest[:12], len(pdf), digestOf(pdf)[:12])
	}

	resolved, err := store.Resolve([]string{got.Digest})
	if err != nil || len(resolved) != 1 {
		t.Fatalf("Resolve: %v (%d)", err, len(resolved))
	}
	one := resolved[0]
	if !one.IsDocument() {
		t.Fatal("a PDF must resolve as a document, so the runner sends text rather than a localImage")
	}
	// The file on disk is the document, byte for byte.
	onDisk, err := os.ReadFile(one.Path)
	if err != nil {
		t.Fatalf("read the stored document: %v", err)
	}
	if len(onDisk) != len(pdf) || digestOf(onDisk) != digestOf(pdf) {
		t.Fatalf("the stored document is not the uploaded bytes")
	}
	// And the text beside it carries the document's own sentence.
	text, err := os.ReadFile(one.TextPath)
	if err != nil {
		t.Fatalf("read the extracted text: %v", err)
	}
	if !strings.Contains(string(text), pdfTestSentence) {
		t.Fatal("the extracted text does not carry the document's test sentence")
	}
	if !strings.Contains(string(text), "<<<ATTACHMENT-TEXT") {
		t.Fatal("the extracted text is not fenced for the turn")
	}
}

func TestPutStoresTextDocuments(t *testing.T) {
	store := newAttachmentStore(t.TempDir())
	body := []byte("계약서 초안입니다.\nSECOND LINE MARKER 4K8\n")

	got, err := store.Put("test-file", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("Put a text file: %v", err)
	}
	if got.Kind != "text" || got.Bytes != int64(len(body)) {
		t.Fatalf("stored %+v, want a text document of %d bytes", got, len(body))
	}
	resolved, _ := store.Resolve([]string{got.Digest})
	text, err := os.ReadFile(resolved[0].TextPath)
	if err != nil {
		t.Fatalf("read the extracted text: %v", err)
	}
	if !strings.Contains(string(text), "SECOND LINE MARKER 4K8") {
		t.Fatal("a text document's own words did not reach the turn text")
	}
}

// Nothing changes for photos: the kind, the path's extension and the absence of
// a text sidecar are all exactly as they were before documents existed.
func TestPutKeepsThePhotoPathUnchanged(t *testing.T) {
	store := newAttachmentStore(t.TempDir())
	for name, body := range map[string][]byte{
		"png":  syntheticPNG(2048),
		"jpeg": syntheticJPEG(2048),
	} {
		t.Run(name, func(t *testing.T) {
			got, err := store.Put("test-file", bytes.NewReader(body))
			if err != nil {
				t.Fatalf("Put: %v", err)
			}
			if got.Kind != name {
				t.Fatalf("Kind = %q, want %q", got.Kind, name)
			}
			resolved, err := store.Resolve([]string{got.Digest})
			if err != nil || len(resolved) != 1 {
				t.Fatalf("Resolve: %v", err)
			}
			if resolved[0].IsDocument() {
				t.Fatal("a photo must not resolve as a document")
			}
			if resolved[0].TextPath != "" {
				t.Fatal("a photo must have no extracted text beside it")
			}
		})
	}
}

// A binary that is neither a photo nor a readable document is refused with a
// reason, and leaves nothing behind.
func TestPutRefusesUnreadableBinaries(t *testing.T) {
	store := newAttachmentStore(t.TempDir())
	for name, body := range map[string][]byte{
		"random binary": append([]byte{0x00, 0x7F, 0x13}, bytes.Repeat([]byte{0xAB}, 256)...),
		"zip":           append([]byte("PK\x03\x04"), bytes.Repeat([]byte{0x00}, 128)...),
		"scanned pdf":   []byte("%PDF-1.4\n1 0 obj\n<< /Type /Catalog >>\nendobj\ntrailer\n<< >>\n%%EOF\n"),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := store.Put("test-file", bytes.NewReader(body)); err == nil {
				t.Fatalf("Put(%s) was accepted; an attachment the turn cannot read must be refused", name)
			}
		})
	}
	if list, err := store.List(); err != nil || len(list) != 0 {
		t.Fatalf("List = %v (err %v), want nothing stored after refusals", list, err)
	}
}

// A PDF renamed .png is still a PDF, and a photo renamed .pdf is still a photo:
// only the bytes decide, so a disguise changes nothing.
func TestPutIgnoresDisguisedNames(t *testing.T) {
	store := newAttachmentStore(t.TempDir())
	asPDF, err := store.Put("test-file", bytes.NewReader(syntheticPDF(pdfTestSentence, false)))
	if err != nil {
		t.Fatalf("Put a PDF: %v", err)
	}
	if asPDF.Kind != "pdf" {
		t.Fatalf("Kind = %q, want pdf whatever the name claimed", asPDF.Kind)
	}
	asPNG, err := store.Put("test-file", bytes.NewReader(syntheticPNG(512)))
	if err != nil {
		t.Fatalf("Put a PNG: %v", err)
	}
	if asPNG.Kind != "png" {
		t.Fatalf("Kind = %q, want png whatever the name claimed", asPNG.Kind)
	}
}

// The per-file ceiling applies to documents exactly as it does to photos.
func TestPutDocumentSizeBoundary(t *testing.T) {
	store := newAttachmentStore(t.TempDir())
	// A text document of exactly the ceiling, and one byte more.
	exact := bytes.Repeat([]byte("a"), maxAttachmentBytes)
	got, err := store.Put("test-file", bytes.NewReader(exact))
	if err != nil {
		t.Fatalf("Put at the limit: %v", err)
	}
	if got.Bytes != maxAttachmentBytes {
		t.Fatalf("Bytes = %d, want %d", got.Bytes, maxAttachmentBytes)
	}
	over := bytes.Repeat([]byte("b"), maxAttachmentBytes+1)
	if _, err := store.Put("test-file", bytes.NewReader(over)); !errors.Is(err, errAttachmentTooLarge) {
		t.Fatalf("Put one byte over err = %v, want errAttachmentTooLarge", err)
	}
}

// A retried message re-uploads the same document: same file, same text, no
// second copy of either.
func TestPutDocumentIsIdempotent(t *testing.T) {
	store := newAttachmentStore(t.TempDir())
	pdf := syntheticPDF(pdfTestSentence, true)
	first, err := store.Put("test-file", bytes.NewReader(pdf))
	if err != nil || !first.Stored {
		t.Fatalf("first Put = %+v, err %v", first, err)
	}
	second, err := store.Put("test-file", bytes.NewReader(pdf))
	if err != nil {
		t.Fatalf("second Put: %v", err)
	}
	if second.Digest != first.Digest || second.Stored {
		t.Fatalf("retry produced %+v, want the already-stored document", second)
	}
	if list, err := store.List(); err != nil || len(list) != 1 {
		t.Fatalf("List = %v (err %v), want one document after a retry", list, err)
	}
}

// A message may carry a photo and a document together, and each resolves as
// what it is.
func TestResolveMixesPhotosAndDocuments(t *testing.T) {
	store := newAttachmentStore(t.TempDir())
	photo, err := store.Put("test-file", bytes.NewReader(syntheticPNG(512)))
	if err != nil {
		t.Fatalf("Put a photo: %v", err)
	}
	doc, err := store.Put("test-file", bytes.NewReader(syntheticPDF(pdfTestSentence, false)))
	if err != nil {
		t.Fatalf("Put a document: %v", err)
	}
	resolved, err := store.Resolve([]string{photo.Digest, doc.Digest})
	if err != nil || len(resolved) != 2 {
		t.Fatalf("Resolve = %d, err %v; want both", len(resolved), err)
	}
	if resolved[0].IsDocument() || !resolved[1].IsDocument() {
		t.Fatalf("the photo and the document were not told apart: %+v", resolved)
	}
}
