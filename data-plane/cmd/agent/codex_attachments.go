// Attachments for a codex-manager turn (AC-J5's conversation input).
//
// A chat message can carry photos and documents, and both are shown to the model
// as input items of that one turn — a photo as `{"type":"localImage","path":…}`
// in `turn/start` (AC-J2), a document as the text extracted from it beside the
// prompt (codex_documents.go explains why a document cannot be a path).
// What this file owns is everything between the bytes arriving and the runner
// being handed a path: the format and size rules, where the bytes land, and
// which turn may name them.
//
// Three properties are deliberate, and each is what stops a different failure:
//
//   - **The model never chooses a path.** It gets no tool that opens a file:
//     `view_image` stays off, the sandbox stays read-only, and the paths below
//     are minted here and passed to the runner as argv. So widening what the
//     model can read is not possible through this route — it can only be shown
//     what a write already named. That is why this is an input path and not a
//     restored `view_image` (2026-12-17 decision).
//   - **Storage is content-addressed.** A file's name is the SHA-256 of its own
//     bytes, so storing the same photo twice is the same file in the same
//     place: a write that is retried after a failed dispatch cannot put the
//     same attachment into a turn twice. Nothing a caller sends picks a path
//     segment — the same rule session_mcp_files.go keeps for spilled bodies.
//   - **Validation happens before a path exists.** A file whose bytes are not a
//     supported photo or document, or that is over the per-file ceiling, is
//     refused with a reason and never written — and a document whose text
//     cannot be read is refused too, so "the attachment was accepted" can never
//     mean "something the turn cannot see is in it".
//
// The bytes never pass through a log, an error string or a tool result here —
// only counts, digests and kinds do.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	// maxAttachmentBytes is one file's ceiling. Exactly this many bytes is
	// accepted; one more is refused (2026-12-17 confirmed design).
	maxAttachmentBytes = 10 * 1024 * 1024 // 10,485,760
	// maxMessageAttachmentBytes is the ceiling on one message's attachments
	// together. Checked where a write names them, because the files arrive in
	// separate requests and only the write says which belong to one turn.
	maxMessageAttachmentBytes = 20 * 1024 * 1024 // 20,971,520
	// maxAttachmentsPerMessage bounds how many one turn may name, so a message
	// cannot grow the turn's argv without bound even with tiny files.
	maxAttachmentsPerMessage = 20
	// attachmentsSubdir holds every stored attachment. It sits in the session's
	// state tree, so a snapshot carries attachments the same way it carries the
	// conversation (AC-J4) and a restored session can still answer about a
	// photo that is already in its history.
	attachmentsSubdir = "attachments"
	// attachmentDirPerm/attachmentFilePerm keep the files to the agent's own
	// user, as the rest of the session's state tree is.
	attachmentDirPerm  = fs.FileMode(0o700)
	attachmentFilePerm = fs.FileMode(0o600)
)

var (
	// errAttachmentUnsupported is a file whose bytes are not a supported image.
	errAttachmentUnsupported = errors.New("attachment is not a supported photo (JPEG, PNG) or document (PDF, UTF-8 text)")
	// errAttachmentTooLarge is a file over the per-file ceiling.
	errAttachmentTooLarge = errors.New("attachment is too large")
	// errAttachmentEmpty is a request with no bytes at all.
	errAttachmentEmpty = errors.New("attachment is empty")
	// errAttachmentUnknown is a digest this session has no attachment for —
	// including one that belongs to a different session, since a store only
	// ever holds its own pod's files.
	errAttachmentUnknown = errors.New("attachment is not stored for this session")
	// errAttachmentDigest is a malformed digest in a write.
	errAttachmentDigest = errors.New("attachment digest is malformed")
	// errAttachmentsTooMany is a write naming more attachments than one message
	// may carry.
	errAttachmentsTooMany = errors.New("message names too many attachments")
	// errAttachmentsTooLarge is a write whose attachments exceed the per-message
	// total.
	errAttachmentsTooLarge = errors.New("message attachments are too large together")
	// errAttachmentsUnsupported is a workload whose turns take no attachments.
	errAttachmentsUnsupported = errors.New("this workload type does not take attachments")
	// errAttachmentsOnSteer is an attachment offered to a running turn. Mid-turn
	// delivery carries text only, so rather than deliver a message with its
	// photos stripped the platform refuses, and the caller's existing fallback
	// holds the whole message for the next turn (AC-J9).
	errAttachmentsOnSteer = errors.New("a message with attachments cannot be delivered mid-turn")
)

// imageKind is a supported attachment format, named by what its bytes are
// rather than by a declared type or a file name — neither of which a sender can
// be trusted on.
type imageKind struct {
	name string
	ext  string
}

var (
	imageJPEG = imageKind{name: "jpeg", ext: ".jpg"}
	imagePNG  = imageKind{name: "png", ext: ".png"}
)

// jpegMagic is SOI followed by the first marker's prefix. png magic is the
// full 8-byte signature, which already includes the CRLF/EOF traps.
var (
	jpegMagic = []byte{0xFF, 0xD8, 0xFF}
	pngMagic  = []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}
)

// sniffImageKind reads the format out of the bytes themselves. A PDF, a
// renamed text file, or a JPEG header glued onto something else all answer the
// same way: only a real JPEG or PNG signature passes.
func sniffImageKind(head []byte) (imageKind, bool) {
	switch {
	case bytes.HasPrefix(head, jpegMagic):
		return imageJPEG, true
	case bytes.HasPrefix(head, pngMagic):
		return imagePNG, true
	default:
		return imageKind{}, false
	}
}

// attachmentKinds is every format a stored attachment can be, with the
// extension it is stored under. One table so lookup and List cannot disagree
// about what this session holds.
var attachmentKinds = []struct {
	name  string
	ext   string
	image bool
}{
	{imageJPEG.name, imageJPEG.ext, true},
	{imagePNG.name, imagePNG.ext, true},
	{documentPDF.name, documentPDF.ext, false},
	{documentText.name, documentText.ext, false},
}

// storedAttachment is what a caller gets back: enough to name the file in a
// later write and to check it arrived whole, and nothing of its content.
type storedAttachment struct {
	Digest string `json:"digest"`
	Bytes  int64  `json:"bytes"`
	Kind   string `json:"kind"`
	// Stored is false when this digest was already present, so a retry reads as
	// the same attachment rather than a second one.
	Stored bool `json:"stored"`
}

// attachmentStore keeps one session's attachments under its state tree.
type attachmentStore struct {
	root string
}

func newAttachmentStore(stateDir string) attachmentStore {
	return attachmentStore{root: filepath.Join(stateDir, attachmentsSubdir)}
}

// Put validates and stores one attachment, streaming it to disk rather than
// holding it in memory: a 10 MiB ceiling per file and twenty per message would
// otherwise be 200 MiB of resident bytes in the worst case.
//
// The file is written to a temporary name and renamed once complete and
// verified, so a half-written file is never nameable by a write, and a failed
// upload leaves no path behind.
func (s attachmentStore) Put(filename string, r io.Reader) (storedAttachment, error) {
	if s.root == "" {
		return storedAttachment{}, errors.New("no state directory is configured for attachments")
	}
	if err := os.MkdirAll(s.root, attachmentDirPerm); err != nil {
		return storedAttachment{}, fmt.Errorf("prepare the attachment directory: %w", err)
	}

	// One byte past the ceiling, so "exactly at the limit" is told apart from
	// "longer than we will store" — the same trick session_mcp_files.go uses.
	limited := io.LimitReader(r, maxAttachmentBytes+1)

	// The head is read first so an unsupported format is refused before any
	// file exists. len(pngMagic) is the longer of the two signatures.
	head := make([]byte, len(pngMagic))
	read, err := io.ReadFull(limited, head)
	head = head[:read]
	switch {
	case read == 0:
		return storedAttachment{}, errAttachmentEmpty
	case err != nil && !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, io.EOF):
		return storedAttachment{}, fmt.Errorf("read the attachment: %w", err)
	}
	// A photo is decided by its signature alone, so it is classified here and
	// its path below is byte-for-byte the one it had before documents existed.
	// A document cannot be: a PDF needs its whole body to extract text from,
	// and a text file is only recognisable by all of its bytes being text. So
	// anything that is not a photo is streamed to disk first and classified
	// from the finished file (classifyDocument, below).
	imgKind, isImage := sniffImageKind(head)

	tmp, err := os.CreateTemp(s.root, ".incoming-*")
	if err != nil {
		return storedAttachment{}, fmt.Errorf("create the attachment file: %w", err)
	}
	tmpName := tmp.Name()
	committed := false
	defer func() {
		if committed {
			return
		}
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}()
	if err := tmp.Chmod(attachmentFilePerm); err != nil {
		return storedAttachment{}, fmt.Errorf("set the attachment mode: %w", err)
	}

	digest := sha256.New()
	size, err := io.Copy(io.MultiWriter(tmp, digest), io.MultiReader(bytes.NewReader(head), limited))
	if err != nil {
		return storedAttachment{}, fmt.Errorf("write the attachment: %w", err)
	}
	if size > maxAttachmentBytes {
		return storedAttachment{}, errAttachmentTooLarge
	}
	if err := tmp.Close(); err != nil {
		return storedAttachment{}, fmt.Errorf("write the attachment: %w", err)
	}

	sum := hex.EncodeToString(digest.Sum(nil))

	ext, kindName := imgKind.ext, imgKind.name
	var documentText string
	if !isImage {
		// Not a photo: read the finished file back to classify it and, for a
		// PDF, to pull its text out. Reading one completed file is bounded by
		// the per-file ceiling, where buffering every upload in memory would
		// have been twenty times that.
		body, readErr := os.ReadFile(tmpName)
		if readErr != nil {
			return storedAttachment{}, fmt.Errorf("read the attachment: %w", readErr)
		}
		docKind, ok := sniffDocumentKind(head, body)
		if !ok {
			return storedAttachment{}, errAttachmentUnsupported
		}
		text, extractErr := extractDocumentText(docKind, body)
		if extractErr != nil {
			// A document whose text cannot be read is refused with that
			// reason: the turn seeing nothing is exactly the empty success
			// this path must not produce.
			return storedAttachment{}, extractErr
		}
		// Rendered here, once, so what the model is shown is decided in one
		// place: the runner reads this file verbatim.
		documentText = documentTurnInput(attachmentLabel(filename, sum, docKind), text)
		ext, kindName = docKind.ext, docKind.name
	}

	final := filepath.Join(s.root, sum+ext)
	// Content-addressed: the same bytes already stored are the same file. A
	// retry answers with Stored false and does not write a second copy.
	if _, statErr := os.Lstat(final); statErr == nil {
		return storedAttachment{Digest: sum, Bytes: size, Kind: kindName, Stored: false}, nil
	}
	if err := os.Rename(tmpName, final); err != nil {
		return storedAttachment{}, fmt.Errorf("store the attachment: %w", err)
	}
	committed = true
	if documentText != "" {
		// The text a turn will be given, rendered once here beside the file.
		// The runner reads this verbatim, so what the model is shown is decided
		// in one place rather than assembled twice.
		if err := os.WriteFile(s.textPathFor(sum), []byte(documentText), attachmentFilePerm); err != nil {
			return storedAttachment{}, fmt.Errorf("store the attachment text: %w", err)
		}
	}
	return storedAttachment{Digest: sum, Bytes: size, Kind: kindName, Stored: true}, nil
}

// attachmentLabel is the name the model is told a document's text came from.
//
// It is sanitised to one path-free segment and falls back to the digest when a
// caller sent nothing usable: a turn that says "[첨부 문서: 계약서.pdf]" is worth
// far more than one that says "[첨부 문서: 3f2a…]", but neither may let a
// caller's text reach anywhere a name is used as a path.
func attachmentLabel(filename, digest string, kind documentKind) string {
	cleaned := strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f || r == '/' || r == '\\' {
			return -1
		}
		return r
	}, filepath.Base(strings.TrimSpace(filename)))
	cleaned = strings.TrimLeft(cleaned, ".")
	if runes := []rune(cleaned); len(runes) > 80 {
		cleaned = string(runes[:80])
	}
	if cleaned == "" {
		return digest[:12] + kind.ext
	}
	return cleaned
}

// textPathFor is where a document's extracted text sits: beside the file, under
// the same server-minted digest, so nothing a caller sent reaches a path.
func (s attachmentStore) textPathFor(digest string) string {
	return filepath.Join(s.root, digest+".extracted.txt")
}

// pathFor is the one place a digest becomes a path. The digest is 64 hex
// characters this process computed, so no caller-chosen text reaches a path
// segment; validAttachmentDigest is what keeps that true for lookups.
func (s attachmentStore) pathFor(digest string, kind imageKind) string {
	return filepath.Join(s.root, digest+kind.ext)
}

// validAttachmentDigest accepts only a lowercase 64-character hex string, so a
// digest out of a write can never contain a separator, a dot, or `..`.
func validAttachmentDigest(digest string) bool {
	if len(digest) != sha256.Size*2 {
		return false
	}
	for i := 0; i < len(digest); i++ {
		c := digest[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// resolvedAttachment is one attachment a turn names, as the runner needs it.
type resolvedAttachment struct {
	Digest string
	Path   string
	Bytes  int64
	// Kind is what the bytes are ("jpeg", "png", "pdf", "text"). The runner
	// needs it because a photo and a document reach the model differently: the
	// photo as a `localImage` item, the document as the text extracted from it.
	Kind string
	// TextPath is the extracted text for a document, empty for a photo. It is
	// the whole of what the model is shown for that file (codex_documents.go).
	TextPath string
}

// IsDocument reports whether this attachment reaches the model as text rather
// than as an image.
func (a resolvedAttachment) IsDocument() bool { return a.TextPath != "" }

// Resolve turns the digests a write names into the paths the runner will hand
// codex, enforcing the per-message rules on the way.
//
// Only digests this session already stored resolve: a digest from another
// session's conversation is simply not in this pod's directory and comes back
// as errAttachmentUnknown. Duplicates inside one write collapse to one
// attachment rather than being shown to the model twice.
func (s attachmentStore) Resolve(digests []string) ([]resolvedAttachment, error) {
	if len(digests) == 0 {
		return nil, nil
	}
	if len(digests) > maxAttachmentsPerMessage {
		return nil, errAttachmentsTooMany
	}
	out := make([]resolvedAttachment, 0, len(digests))
	seen := make(map[string]struct{}, len(digests))
	var total int64
	for _, digest := range digests {
		digest = strings.TrimSpace(digest)
		if !validAttachmentDigest(digest) {
			return nil, fmt.Errorf("%w: %q", errAttachmentDigest, digest)
		}
		if _, dup := seen[digest]; dup {
			continue
		}
		seen[digest] = struct{}{}
		found, err := s.lookup(digest)
		if err != nil {
			return nil, err
		}
		total += found.Bytes
		if total > maxMessageAttachmentBytes {
			return nil, errAttachmentsTooLarge
		}
		out = append(out, found)
	}
	return out, nil
}

// lookup finds a stored attachment by digest, whichever supported extension it
// was stored under.
func (s attachmentStore) lookup(digest string) (resolvedAttachment, error) {
	if s.root == "" {
		return resolvedAttachment{}, errAttachmentUnknown
	}
	for _, kind := range attachmentKinds {
		path := filepath.Join(s.root, digest+kind.ext)
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		found := resolvedAttachment{Digest: digest, Path: path, Bytes: info.Size(), Kind: kind.name}
		if !kind.image {
			// A document is only usable if its extracted text is there too: the
			// text is what the turn is given, and a file without it would be an
			// attachment the model cannot see.
			textPath := s.textPathFor(digest)
			if info, err := os.Lstat(textPath); err != nil || !info.Mode().IsRegular() {
				return resolvedAttachment{}, fmt.Errorf("%w: %s", errAttachmentUnknown, digest)
			}
			found.TextPath = textPath
		}
		return found, nil
	}
	return resolvedAttachment{}, fmt.Errorf("%w: %s", errAttachmentUnknown, digest)
}

// turnDigest is what a turn key remembers a write by (turn_key.go). A message
// is its prompt *and* its attachments, so resending the same key with the same
// words but different photos is a reuse rather than a replay — otherwise the
// first turn's receipt would come back for a message that is not the same one.
// With no attachments it is exactly promptDigest, so keys written before
// attachments existed still replay.
func turnDigest(prompt string, attachments []resolvedAttachment) string {
	if len(attachments) == 0 {
		return promptDigest(prompt)
	}
	var b strings.Builder
	b.WriteString(prompt)
	for _, a := range attachments {
		b.WriteByte(0)
		b.WriteString(a.Digest)
	}
	return promptDigest(b.String())
}

// List is the stored digests, for tests and for a restore to report what came
// back with the state tree. It never reads a file's content.
func (s attachmentStore) List() ([]string, error) {
	if s.root == "" {
		return nil, nil
	}
	entries, err := os.ReadDir(s.root)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read the attachment directory: %w", err)
	}
	var out []string
	for _, entry := range entries {
		if entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		name := entry.Name()
		ext := filepath.Ext(name)
		if strings.HasSuffix(name, ".extracted.txt") {
			continue // a document's text, listed under the file it came from
		}
		known := false
		for _, kind := range attachmentKinds {
			known = known || ext == kind.ext
		}
		if !known {
			continue
		}
		digest := strings.TrimSuffix(name, ext)
		if validAttachmentDigest(digest) {
			out = append(out, digest)
		}
	}
	sort.Strings(out)
	return out, nil
}
