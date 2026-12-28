// Package drivemove is what identity, which runs a change of the Drive account, and governance, which owns the
// files, say to each other about it (repo ADR 0011).
package drivemove

import (
	"errors"

	"github.com/google/uuid"
)

// File is a file a move could not copy; Reason is «missing», «changed» or «refused».
type File struct {
	FileID     uuid.UUID
	DocumentID *uuid.UUID // of the library document; nil when the file has none
	Name       string
	Reason     string
	Account    string // the account it was left in; "" while the move goes on
}

// Progress is how far a move got.
type Progress struct {
	CopiedFiles int
	CopiedBytes int64
	Unreadable  []File // the files a person decides about
}

// ErrFilesNotMoved refuses a switch while a file has neither a copy nor an accepted problem.
var ErrFilesNotMoved = errors.New("a file is neither copied nor accepted as unreadable")
