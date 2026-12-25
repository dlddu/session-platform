// Document attachments for a codex-manager turn: the half of AC-J5's
// conversation input that is not a photo.
//
// A photo reaches the model as a `localImage` input item, because the model can
// be shown an image directly. A PDF cannot: this type's agent has no shell, no
// file-reading tool and no web, and reopening any of those to read a document
// would be the AC-J5 surface change this path exists to avoid. So the document's
// **text** is what reaches the turn, as one more `text` input item beside the
// prompt — which adds no tool at all. The model is told which file the text came
// from; the bytes themselves stay in the pod.
//
// That choice is what keeps the isolation story intact:
//
//   - no new model tool, so `surface-check --mode chat` renders the same surface
//     it did before and the image build gate is untouched;
//   - `view_image`, `image_generation`, `web_search` and the shell stay off;
//   - codex-runner's kill switch is unchanged — extracting text makes no
//     `command_execution`, `file_change` or `web_search` item.
//
// What it costs, and this is deliberate: a document is read *for* the model
// rather than *by* it. A PDF whose text this extractor cannot find is refused
// with that reason rather than delivered as an empty success — "the attachment
// went through but the turn saw nothing" is the one outcome this must not have.
package main

import (
	"bytes"
	"compress/zlib"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"unicode/utf8"
)

const (
	// maxExtractedTextBytes bounds what one document contributes to a turn's
	// input. A turn's prompt is capped at 1 MiB by the platform (AC-E2), and a
	// document that filled it would leave no room for the person's own words;
	// a quarter of it is a long document's worth of text and still leaves the
	// message room to be a message.
	maxExtractedTextBytes = 256 << 10
	// maxInflatedStreamBytes bounds one decompressed content stream, so a
	// compression bomb inside a PDF cannot turn 10 MiB of upload into
	// gigabytes of memory.
	maxInflatedStreamBytes = 8 << 20
	// minExtractedRunes is the least text a document must yield to count as
	// readable. Below it the file is treated as one whose text could not be
	// found — a scanned page is images, and saying "no text" is the honest
	// answer rather than handing the turn a stray ligature.
	minExtractedRunes = 16
)

var (
	// errNoExtractableText is a document whose text this agent cannot read —
	// a scan, an encrypted file, or a layout this extractor does not handle.
	// It is refused rather than delivered empty.
	errNoExtractableText = errors.New("no readable text could be extracted from this document")
	// errNotUTF8Text is a file that claims to be text and is not.
	errNotUTF8Text = errors.New("file is not valid UTF-8 text")
)

// documentKind is a supported non-image attachment, named by what its bytes
// are. `text` covers everything whose bytes already are the content — plain
// text, Markdown, CSV, JSON, logs, source — because for those there is nothing
// to extract: the file is its own text.
type documentKind struct {
	name string
	ext  string
}

var (
	documentPDF  = documentKind{name: "pdf", ext: ".pdf"}
	documentText = documentKind{name: "text", ext: ".txt"}
)

var pdfMagic = []byte("%PDF-")

// sniffDocumentKind reads the format from the bytes, as sniffImageKind does for
// photos. A declared content type and a file name are both things the sender
// can be wrong about, so neither is consulted.
//
// The text case is decided by the bytes being valid UTF-8 with no NUL rather
// than by a signature, because text has none. That is also what keeps an
// arbitrary binary out: a .bin full of random bytes is neither a PDF nor valid
// UTF-8, and is refused.
func sniffDocumentKind(head []byte, full []byte) (documentKind, bool) {
	if bytes.HasPrefix(head, pdfMagic) {
		return documentPDF, true
	}
	if looksLikeText(full) {
		return documentText, true
	}
	return documentKind{}, false
}

// looksLikeText reports whether these bytes are text a person wrote. A NUL byte
// is the giveaway for a binary: no text format contains one, and every common
// binary does.
func looksLikeText(b []byte) bool {
	if len(b) == 0 || bytes.IndexByte(b, 0) >= 0 {
		return false
	}
	if !utf8.Valid(b) {
		return false
	}
	// A file of control characters is valid UTF-8 and is not text. Tab, newline
	// and carriage return are the three a text file legitimately carries.
	for _, r := range string(b) {
		if r < 0x20 && r != '\t' && r != '\n' && r != '\r' {
			return false
		}
	}
	return true
}

// extractDocumentText is the text a turn is given for one document.
func extractDocumentText(kind documentKind, raw []byte) (string, error) {
	var text string
	switch kind {
	case documentPDF:
		text = extractPDFText(raw)
	case documentText:
		if !looksLikeText(raw) {
			return "", errNotUTF8Text
		}
		text = string(raw)
	default:
		return "", errNoExtractableText
	}
	text = tidyExtractedText(text)
	if utf8.RuneCountInString(text) < minExtractedRunes {
		return "", errNoExtractableText
	}
	if len(text) > maxExtractedTextBytes {
		// Cut on a rune boundary and say so, so the model knows the document
		// continues rather than assuming it ended here.
		cut := maxExtractedTextBytes
		for cut > 0 && !utf8.RuneStart(text[cut]) {
			cut--
		}
		text = text[:cut] + "\n…(이 문서의 나머지는 길이 제한으로 잘렸습니다)"
	}
	return text, nil
}

// tidyExtractedText collapses the runs of blank lines and trailing spaces that
// a content stream leaves behind, so the turn's input is the document's words
// and not its whitespace.
func tidyExtractedText(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	out := make([]string, 0, len(lines))
	blank := 0
	for _, line := range lines {
		line = strings.TrimRight(line, " \t\r")
		if strings.TrimSpace(line) == "" {
			blank++
			if blank > 1 {
				continue
			}
			out = append(out, "")
			continue
		}
		blank = 0
		out = append(out, line)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

var pdfStreamRe = regexp.MustCompile(`(?s)stream\r?\n(.*?)endstream`)

// extractPDFText reads the strings a PDF's content streams show.
//
// It takes the *string literals* the text operators carry rather than glyph
// positions, because a literal keeps the author's own characters — the spaces
// between words included. Position-based reconstruction cannot do that: a font
// without a `/Widths` array reports every glyph at the same coordinate with
// zero advance, and the sentence comes back as one long word.
//
// What this deliberately does not try to be is a PDF renderer. Encrypted files,
// CID fonts with custom encodings and cross-reference streams are out of its
// reach, and for those it finds little or nothing — which extractDocumentText
// turns into a refusal with a reason.
func extractPDFText(raw []byte) string {
	var b strings.Builder
	for _, m := range pdfStreamRe.FindAllSubmatchIndex(raw, -1) {
		body := raw[m[2]:m[3]]
		b.WriteString(pdfStreamText(inflateIfCompressed(body)))
		b.WriteByte('\n')
	}
	return b.String()
}

// inflateIfCompressed inflates a Flate-compressed stream, or returns it as it
// stands. An uncompressed content stream is legal and common in small files, so
// a failure to inflate is not an error — it is the other case.
func inflateIfCompressed(body []byte) []byte {
	r, err := zlib.NewReader(bytes.NewReader(body))
	if err != nil {
		return body
	}
	defer func() { _ = r.Close() }()
	inflated, err := io.ReadAll(io.LimitReader(r, maxInflatedStreamBytes))
	if err != nil && len(inflated) == 0 {
		return body
	}
	return inflated
}

// pdfStreamText walks one content stream and collects what the text operators
// show, inserting a line break where the stream moves to a new line.
func pdfStreamText(stream []byte) string {
	var b strings.Builder
	for i := 0; i < len(stream); {
		switch stream[i] {
		case '(':
			literal, next := readPDFLiteral(stream, i)
			b.Write(literal)
			i = next
		case '<':
			// `<<` opens a dictionary; a single `<` opens a hex string.
			if i+1 < len(stream) && stream[i+1] != '<' {
				literal, next := readPDFHexString(stream, i)
				b.Write(literal)
				i = next
				continue
			}
			i++
		case 'T':
			// Td, TD and T* all move to a new line.
			if i+1 < len(stream) && (stream[i+1] == 'd' || stream[i+1] == 'D' || stream[i+1] == '*') {
				b.WriteByte('\n')
				i += 2
				continue
			}
			i++
		default:
			i++
		}
	}
	return b.String()
}

// readPDFLiteral reads one `(...)` string, honouring the escapes and the nested
// parentheses the format allows. It returns the bytes and where to carry on.
func readPDFLiteral(s []byte, start int) ([]byte, int) {
	var out []byte
	depth := 0
	for i := start; i < len(s); i++ {
		switch s[i] {
		case '\\':
			if i+1 >= len(s) {
				return out, len(s)
			}
			i++
			switch s[i] {
			case 'n':
				out = append(out, '\n')
			case 'r':
				out = append(out, '\r')
			case 't':
				out = append(out, '\t')
			case 'b', 'f':
				out = append(out, ' ')
			default:
				// `\(`, `\)`, `\\` and an unknown escape all stand for the
				// character itself.
				out = append(out, s[i])
			}
		case '(':
			depth++
			if depth > 1 {
				out = append(out, '(')
			}
		case ')':
			depth--
			if depth == 0 {
				return out, i + 1
			}
			out = append(out, ')')
		default:
			out = append(out, s[i])
		}
	}
	return out, len(s)
}

// readPDFHexString reads one `<...>` string.
func readPDFHexString(s []byte, start int) ([]byte, int) {
	end := bytes.IndexByte(s[start:], '>')
	if end < 0 {
		return nil, len(s)
	}
	var out []byte
	var hi byte
	var have bool
	for _, c := range s[start+1 : start+end] {
		var v byte
		switch {
		case c >= '0' && c <= '9':
			v = c - '0'
		case c >= 'a' && c <= 'f':
			v = c - 'a' + 10
		case c >= 'A' && c <= 'F':
			v = c - 'A' + 10
		default:
			continue // whitespace inside a hex string is allowed and ignored
		}
		if !have {
			hi, have = v, true
			continue
		}
		out = append(out, hi<<4|v)
		have = false
	}
	if have {
		// An odd number of digits means the last one is the high nibble.
		out = append(out, hi<<4)
	}
	return out, start + end + 1
}

// documentTurnInput is how one document's text is put to the model: the file it
// came from, then its text, fenced so the document's own words cannot be read
// as instructions to the agent.
//
// The name is included because a turn may carry several documents and the
// person's question ("이 두 계약서 차이가 뭐야?") only makes sense if the model
// can tell them apart.
func documentTurnInput(filename, text string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "[첨부 문서: %s]\n", filename)
	b.WriteString("<<<ATTACHMENT-TEXT\n")
	b.WriteString(text)
	b.WriteString("\n>>>ATTACHMENT-TEXT")
	return b.String()
}
