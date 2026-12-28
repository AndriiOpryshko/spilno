package ports

import (
	"context"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
)

// DocumentReader asks a model what a document says. It is given the bytes and media type only, never a file name.
type DocumentReader interface {
	Read(ctx context.Context, mediaType string, data []byte) (Reading, error)
	// ReadSignedCopy says what is printed on a scan of a protocol (AC-142).
	ReadSignedCopy(ctx context.Context, mediaType string, data []byte) (SignedCopyReading, error)
	Model() string
}

// Reading is one answer of a model and what it cost.
type Reading struct {
	// Documents are the separate documents the model found in the file, usually one; none when it found nothing.
	Documents                 []domain.FoundDocument
	InputTokens, OutputTokens int
}

// SignedCopyReading is one answer about a scan and what it cost.
type SignedCopyReading struct {
	Scanned                   domain.ScannedCopy
	InputTokens, OutputTokens int
}

// ReadErrorClass is a fixed word for why a reading failed, safe to log and to store.
type ReadErrorClass string

const (
	ReadUnreadable ReadErrorClass = "unreadable" // nothing can be read from the file
	ReadRefused    ReadErrorClass = "refused"    // the key, its permission or billing: trying again does not help
	ReadRequest    ReadErrorClass = "request"    // Google refused the request itself (schema, model, parameters), not the file
	ReadLimit      ReadErrorClass = "limit"
	ReadProvider   ReadErrorClass = "provider"
	ReadTimeout    ReadErrorClass = "timeout"
	ReadNetwork    ReadErrorClass = "network"
	ReadMalformed  ReadErrorClass = "malformed"
	ReadBlocked    ReadErrorClass = "blocked"
)

// ReadError is a failed reading. It carries no text of the provider and deliberately does not wrap the cause.
type ReadError struct {
	Class                     ReadErrorClass
	InputTokens, OutputTokens int
}

func (e *ReadError) Error() string { return string(e.Class) }
