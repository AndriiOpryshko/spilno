// Package pdfpages is the ports.PageCutter on pdfcpu (ADR-0022). It is the only importer of the library.
//
// The input is an untrusted upload. No error of the library leaves this package, wrapped or logged; its loggers stay
// off and it gets no configuration folder.
package pdfpages

import (
	"bytes"
	"context"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

// timeout bounds one call, the wait for its turn included.
const timeout = 10 * time.Second

// slot lets one file be parsed at a time in the process. A parse that ignores its deadline keeps it until it ends, so
// copies of a hostile file cannot pile up.
var slot = make(chan struct{}, 1)

// Cutter is safe for concurrent use.
type Cutter struct{ timeout time.Duration }

var _ ports.PageCutter = Cutter{}

// Each call gets a stateless configuration; this also covers a path of the library that would build its own, which
// would create a configuration folder.
func init() {
	api.DisableConfigDir() //nolint:staticcheck // deprecated for per-call loading, which does not cover that path
}

// New builds a cutter.
func New() Cutter { return Cutter{timeout: timeout} }

func configuration() *model.Configuration {
	conf := model.NewStatelessConfiguration()
	conf.Offline = true
	conf.Cmd = model.TRIM
	conf.Limits.MaxInputBytes = 21 << 20 // an upload is at most 20 MB
	conf.Limits.MaxObjectBytes = 8 << 20
	conf.Limits.MaxStreamBytes = 21 << 20
	conf.Limits.MaxDecodeBytes = 64 << 20
	conf.Limits.MaxObjectCount = 200_000
	conf.Limits.MaxXRefEntries = 200_000
	conf.Limits.MaxObjectStreamCount = 10_000
	return conf
}

// run does parse on its own goroutine, because the library does not look at the context everywhere.
func (c Cutter) run(ctx context.Context, parse func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	select {
	case slot <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	done := make(chan error, 1)
	go func() {
		defer func() { <-slot }()
		defer func() {
			if recover() != nil {
				done <- ports.ErrUnreadablePDF
			}
		}()
		done <- parse(ctx)
	}()
	select {
	case err := <-done:
		if err != nil {
			return ports.ErrUnreadablePDF
		}
		return nil
	case <-ctx.Done():
		return ports.ErrUnreadablePDF
	}
}

// Count is the number of pages.
func (c Cutter) Count(ctx context.Context, data []byte) (int, error) {
	pages := 0
	err := c.run(ctx, func(ctx context.Context) error {
		doc, err := api.ReadAndValidate(ctx, bytes.NewReader(data), configuration())
		if err != nil {
			return err
		}
		if doc.Encrypt != nil || doc.PageCount < 1 {
			return ports.ErrUnreadablePDF
		}
		pages = doc.PageCount
		return nil
	})
	if err != nil {
		return 0, err
	}
	return pages, nil
}

// Cut writes the pages first..last as a new file.
func (c Cutter) Cut(ctx context.Context, data []byte, first, last int) ([]byte, error) {
	var out bytes.Buffer
	err := c.run(ctx, func(ctx context.Context) error {
		doc, err := api.ReadValidateAndOptimize(ctx, bytes.NewReader(data), configuration(), nil)
		if err != nil {
			return err
		}
		if doc.Encrypt != nil || first < 1 || first > last || last > doc.PageCount {
			return ports.ErrUnreadablePDF
		}
		if err := detach(ctx, doc, first, last); err != nil {
			return err
		}
		pages := make([]int, 0, last-first+1)
		for n := first; n <= last; n++ {
			pages = append(pages, n)
		}
		cut, err := pdfcpu.ExtractPages(ctx, doc, pages, false)
		if err != nil {
			return err
		}
		return api.WriteContext(ctx, cut, &out)
	})
	if err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
