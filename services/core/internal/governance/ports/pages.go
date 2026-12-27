package ports

import (
	"context"
	"errors"
)

// ErrUnreadablePDF is a file that cannot be counted or cut: damaged, encrypted, too large to work through in time, or
// pages it does not have. It carries no text of the parser, which may quote the file.
var ErrUnreadablePDF = errors.New("the PDF cannot be read")

// PageCutter counts and cuts the pages of an uploaded PDF. A failure is ErrUnreadablePDF, or the error of ctx when it
// ended before the file was looked at.
type PageCutter interface {
	Count(ctx context.Context, data []byte) (int, error)
	// Cut is a new PDF of the pages first..last, from 1, both included, holding nothing of the other pages.
	Cut(ctx context.Context, data []byte, first, last int) ([]byte, error)
}
