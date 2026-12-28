package session

import "errors"

// Attachment is one image a chat message carries, as the platform reports it
// after storing it in the session's own pod (AC-J5).
//
// It is metadata only. The bytes go to the pod and stay there: the answer
// carries the digest a later write uses to name the file, its size and what
// format its bytes actually are — never the content, which would otherwise
// travel back through an API response and a client's logs for no purpose.
type Attachment struct {
	// Digest is the SHA-256 of the stored bytes, in lowercase hex. It is also
	// the file's name in the session, so nothing a caller sends picks a path.
	Digest string `json:"digest"`
	Bytes  int64  `json:"bytes"`
	// Kind is the format read out of the bytes themselves — "jpeg" or "png" —
	// rather than a declared content type, which a sender can be wrong about.
	Kind string `json:"kind"`
	// Stored is false when the session already held these exact bytes, so a
	// retried message reads as the same attachment rather than a second one.
	Stored bool `json:"stored"`
}

// AttachmentResult is an upload and where it was dispatched, shaped like the
// other per-session results so the branch that served it is never hidden.
type AttachmentResult struct {
	Session    *Session   `json:"session"`
	Path       string     `json:"path"`
	Attachment Attachment `json:"attachment"`
}

// ErrAttachmentsUnsupported is a session whose turns take no attachments — a
// workload type with no conversation input for them.
var ErrAttachmentsUnsupported = errors.New("this session's turns do not take attachments")

// TakesAttachments reports whether a session of this type shows the model the
// images a message carries (AC-J5).
//
// codex-manager is the chat workload, and its turns are the ones a person
// attaches photos to. Every other type refuses at the upload rather than
// storing bytes its turns would never show — an accepted attachment that the
// model will not see is exactly the "empty success" this path must not have.
func (w WorkloadType) TakesAttachments() bool {
	return w == WorkloadTypeCodexManager
}
