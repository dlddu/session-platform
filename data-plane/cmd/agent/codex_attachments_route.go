package main

import (
	"encoding/json"
	"errors"
	"net/http"
)

// The agent side of a chat message's attachments (AC-J5). The control plane
// streams one file's bytes here; this pod validates and stores them
// (codex_attachments.go) and answers with the digest a later write uses to say
// "this photo belongs to that turn".
//
// Two requests rather than one, because the turn does not exist yet when the
// bytes arrive: the upload is content-addressed and idempotent, and the write
// is what binds a digest to a turn. A retried message therefore re-uses the
// same stored file instead of adding a second copy.
const attachmentsPath = "/attachments"

func registerAttachmentRoutes(mux *http.ServeMux, c *claudeWorkload) {
	mux.HandleFunc("POST "+attachmentsPath, func(w http.ResponseWriter, r *http.Request) {
		if !c.isReady() {
			http.Error(w, "workload is awaiting restore", http.StatusServiceUnavailable)
			return
		}
		if !c.takesAttachments() {
			http.Error(w, errAttachmentsUnsupported.Error(), http.StatusNotFound)
			return
		}
		// One byte past the per-file ceiling is enough for Put to tell "exactly
		// at the limit" from "over it"; the reader stops there either way, so a
		// sender cannot stream an unbounded body at this pod.
		r.Body = http.MaxBytesReader(w, r.Body, maxAttachmentBytes+1)
		// The name is only a label for the turn ("[첨부 문서: 계약서.pdf]") and is
		// sanitised before it is used; it never reaches a path.
		stored, err := c.attachmentStore().Put(r.URL.Query().Get("filename"), r.Body)
		if err != nil {
			http.Error(w, c.redactString(err.Error()), attachmentStatus(err))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(stored)
	})
}

// attachmentStatus maps a reason to a status the caller can act on: 415 and
// 413 are the sender's to fix, 404 is a digest this session does not hold, and
// 422 is a message whose attachments do not fit one turn.
func attachmentStatus(err error) int {
	switch {
	case errors.Is(err, errAttachmentUnsupported),
		errors.Is(err, errNoExtractableText),
		errors.Is(err, errNotUTF8Text):
		// All three are "this file cannot become turn input": an unsupported
		// format, a document with no readable text, and a file claiming to be
		// text that is not. 415 is the sender's to act on in every case.
		return http.StatusUnsupportedMediaType
	case errors.Is(err, errAttachmentTooLarge):
		return http.StatusRequestEntityTooLarge
	case errors.Is(err, errAttachmentEmpty), errors.Is(err, errAttachmentDigest):
		return http.StatusBadRequest
	case errors.Is(err, errAttachmentUnknown):
		return http.StatusNotFound
	case errors.Is(err, errAttachmentsTooMany), errors.Is(err, errAttachmentsTooLarge):
		return http.StatusUnprocessableEntity
	case errors.Is(err, errAttachmentsUnsupported), errors.Is(err, errAttachmentsOnSteer):
		return http.StatusUnprocessableEntity
	default:
		return http.StatusInternalServerError
	}
}

// attachmentsChosen reads the digests a write names. Repeating the parameter is
// how one message names several photos; Resolve is what checks them against
// what this session actually stored and against the per-message ceilings.
func attachmentsChosen(c *claudeWorkload, values []string) ([]resolvedAttachment, error) {
	if len(values) == 0 {
		return nil, nil
	}
	if !c.takesAttachments() {
		return nil, errAttachmentsUnsupported
	}
	return c.attachmentStore().Resolve(values)
}
