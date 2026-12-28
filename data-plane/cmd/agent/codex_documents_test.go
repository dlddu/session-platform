package main

import (
	"bytes"
	"compress/zlib"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// The test sentence every synthetic PDF here carries. It is the thing a turn
// has to end up holding: a document attachment that does not put its own words
// into the turn is the empty success this whole path exists to prevent.
const pdfTestSentence = "PDF ATTACHMENT TEST SENTENCE 7Q4"

// syntheticPDF builds a small but valid PDF whose single content stream shows
// one line of text, optionally Flate-compressed as a real producer would.
//
// Hand-built rather than fixture-loaded so the bytes in the test are the bytes
// under test: there is no binary blob to wonder about, and the marker is
// visible in the source.
func syntheticPDF(sentence string, compress bool) []byte {
	content := []byte("BT /F1 24 Tf 72 700 Td (" + sentence + ") Tj ET\n")
	streamDict := fmt.Sprintf("<< /Length %d >>", len(content))
	body := content
	if compress {
		var buf bytes.Buffer
		w := zlib.NewWriter(&buf)
		_, _ = w.Write(content)
		_ = w.Close()
		body = buf.Bytes()
		streamDict = fmt.Sprintf("<< /Length %d /Filter /FlateDecode >>", len(body))
	}
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] " +
			"/Resources << /Font << /F1 5 0 R >> >> /Contents 4 0 R >>",
		streamDict + "\nstream\n" + string(body) + "\nendstream",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
	}
	var out bytes.Buffer
	out.WriteString("%PDF-1.4\n")
	offsets := make([]int, 0, len(objects))
	for i, obj := range objects {
		offsets = append(offsets, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", i+1, obj)
	}
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, off := range offsets {
		fmt.Fprintf(&out, "%010d 00000 n \n", off)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	return out.Bytes()
}

// A supported document is decided by its bytes, as a photo is. A name and a
// declared type are both things the sender can be wrong about.
func TestSniffDocumentKindReadsTheBytes(t *testing.T) {
	for name, tc := range map[string]struct {
		body []byte
		kind string
		ok   bool
	}{
		"pdf":             {syntheticPDF(pdfTestSentence, false), "pdf", true},
		"compressed pdf":  {syntheticPDF(pdfTestSentence, true), "pdf", true},
		"plain text":      {[]byte("just some words in a file\n"), "text", true},
		"markdown":        {[]byte("# Title\n\nA paragraph.\n"), "text", true},
		"csv":             {[]byte("a,b,c\n1,2,3\n"), "text", true},
		"json":            {[]byte(`{"a":1,"b":[2,3]}`), "text", true},
		"utf-8 korean":    {[]byte("한국어 본문입니다.\n"), "text", true},
		"random binary":   {append([]byte{0x00, 0x01, 0x02}, bytes.Repeat([]byte{0xFF}, 64)...), "", false},
		"binary with NUL": {[]byte("text then\x00a NUL"), "", false},
		"invalid utf-8":   {[]byte{0xC3, 0x28, 0xA0, 0xA1}, "", false},
		"control chars":   {[]byte("\x01\x02\x03\x04\x05\x06\x07\x08"), "", false},
		"empty":           {nil, "", false},
		"zip (binary)":    {append([]byte("PK\x03\x04"), bytes.Repeat([]byte{0x00}, 32)...), "", false},
		// A real GIF carries binary after its header; the header alone is just
		// letters, and letters are text. The fixture has to be the real shape.
		"gif": {append([]byte("GIF89a"), 0x10, 0x00, 0x10, 0x00, 0x80, 0x00), "", false},
	} {
		t.Run(name, func(t *testing.T) {
			head := tc.body
			if len(head) > len(pngMagic) {
				head = head[:len(pngMagic)]
			}
			kind, ok := sniffDocumentKind(head, tc.body)
			if ok != tc.ok || kind.name != tc.kind {
				t.Fatalf("sniffDocumentKind = (%q, %v), want (%q, %v)", kind.name, ok, tc.kind, tc.ok)
			}
		})
	}
}

// The turn has to end up with the document's own sentence — spaces included,
// which is why the literals are read rather than glyph positions.
func TestExtractPDFTextKeepsTheSentence(t *testing.T) {
	for _, compressed := range []bool{false, true} {
		name := "uncompressed"
		if compressed {
			name = "flate"
		}
		t.Run(name, func(t *testing.T) {
			got, err := extractDocumentText(documentPDF, syntheticPDF(pdfTestSentence, compressed))
			if err != nil {
				t.Fatalf("extractDocumentText: %v", err)
			}
			if !strings.Contains(got, pdfTestSentence) {
				t.Fatalf("extracted text does not contain the test sentence: %q", got)
			}
		})
	}
}

// A PDF escape and a hex string are both ways a producer writes text; both have
// to come back as the characters they stand for.
func TestExtractPDFTextHandlesEscapesAndHexStrings(t *testing.T) {
	escaped := syntheticPDF(`A \(quoted\) word and a backslash \\ here too`, false)
	got, err := extractDocumentText(documentPDF, escaped)
	if err != nil {
		t.Fatalf("escaped: %v", err)
	}
	for _, want := range []string{"(quoted)", `\`, "A ", " word"} {
		if !strings.Contains(got, want) {
			t.Fatalf("escaped text lost %q: %q", want, got)
		}
	}

	// <48454C4C4F20574F524C44> is "HELLO WORLD".
	hexPDF := bytes.Replace(syntheticPDF("placeholder", false),
		[]byte("(placeholder)"), []byte("<48454C4C4F20574F524C4420414E4420534F204F4E>"), 1)
	got, err = extractDocumentText(documentPDF, hexPDF)
	if err != nil {
		t.Fatalf("hex: %v", err)
	}
	if !strings.Contains(got, "HELLO WORLD") {
		t.Fatalf("hex string did not decode: %q", got)
	}
}

// A text file is its own content, so nothing is extracted from it — but it still
// has to arrive whole.
func TestExtractTextFileIsTheFile(t *testing.T) {
	body := "첫 줄입니다\nsecond line\n\n\n\nfourth after blanks\n"
	got, err := extractDocumentText(documentText, []byte(body))
	if err != nil {
		t.Fatalf("extractDocumentText: %v", err)
	}
	for _, want := range []string{"첫 줄입니다", "second line", "fourth after blanks"} {
		if !strings.Contains(got, want) {
			t.Fatalf("text file lost %q: %q", want, got)
		}
	}
	// Runs of blank lines are collapsed so the turn carries words, not padding.
	if strings.Contains(got, "\n\n\n") {
		t.Fatalf("blank-line runs were not collapsed: %q", got)
	}
}

// A document whose text cannot be found is refused, not delivered empty. This
// is the property that keeps "the attachment went through" from meaning "the
// turn saw nothing".
func TestExtractRefusesWhatItCannotRead(t *testing.T) {
	for name, body := range map[string][]byte{
		// A PDF with no text operators at all: a scan, in effect.
		"pdf with no text": []byte("%PDF-1.4\n1 0 obj\n<< /Type /Catalog >>\nendobj\ntrailer\n<< >>\n%%EOF\n"),
		// A PDF whose only text is too short to be a document.
		"pdf with a stray glyph": syntheticPDF("x", false),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := extractDocumentText(documentPDF, body); !errors.Is(err, errNoExtractableText) {
				t.Fatalf("err = %v, want errNoExtractableText", err)
			}
		})
	}
	if _, err := extractDocumentText(documentText, []byte("bytes\x00here")); !errors.Is(err, errNotUTF8Text) {
		t.Fatal("a file with a NUL must not pass as text")
	}
	if _, err := extractDocumentText(documentText, []byte("short")); !errors.Is(err, errNoExtractableText) {
		t.Fatal("a file too short to be a document must be refused")
	}
}

// A document longer than the per-turn text ceiling is cut and says it was cut,
// so the model does not read a truncated contract as a whole one.
func TestExtractTruncatesLongDocumentsAudibly(t *testing.T) {
	long := strings.Repeat("문단 하나입니다. ", 40_000) // comfortably past the ceiling
	got, err := extractDocumentText(documentText, []byte(long))
	if err != nil {
		t.Fatalf("extractDocumentText: %v", err)
	}
	if len(got) <= maxExtractedTextBytes {
		t.Fatalf("expected the text to be cut near %d bytes, got %d", maxExtractedTextBytes, len(got))
	}
	if !strings.Contains(got, "잘렸습니다") {
		t.Fatal("a truncated document must say it was truncated")
	}
	if !utf8Valid(got) {
		t.Fatal("the cut landed inside a rune")
	}
}

func utf8Valid(s string) bool {
	for _, r := range s {
		if r == '�' {
			return false
		}
	}
	return true
}

// A compression bomb inside a PDF must not turn 10 MiB of upload into
// gigabytes of memory.
func TestExtractBoundsInflatedStreams(t *testing.T) {
	var buf bytes.Buffer
	w := zlib.NewWriter(&buf)
	_, _ = w.Write(bytes.Repeat([]byte("A"), 64<<20)) // 64 MiB of one byte
	_ = w.Close()
	bomb := []byte("%PDF-1.4\n1 0 obj\n<< /Filter /FlateDecode >>\nstream\n" + buf.String() + "\nendstream\nendobj\n")
	// It must come back bounded rather than hanging or exhausting memory; what
	// it yields is not text, so it is refused.
	if _, err := extractDocumentText(documentPDF, bomb); err == nil {
		t.Fatal("a stream of one repeated letter is not a document and must be refused")
	}
}

// What the model is shown names the file and fences the document's own words,
// so the document cannot be read as instructions to the agent.
func TestDocumentTurnInputNamesAndFencesTheFile(t *testing.T) {
	got := documentTurnInput("contract.pdf", pdfTestSentence)
	if !strings.Contains(got, "contract.pdf") {
		t.Fatalf("the turn input does not name the file: %q", got)
	}
	if !strings.Contains(got, pdfTestSentence) {
		t.Fatalf("the turn input does not carry the document's text: %q", got)
	}
	if !strings.Contains(got, "<<<ATTACHMENT-TEXT") || !strings.Contains(got, ">>>ATTACHMENT-TEXT") {
		t.Fatalf("the document's words are not fenced: %q", got)
	}
}
