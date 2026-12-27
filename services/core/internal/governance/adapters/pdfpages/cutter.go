// Package pdfpages is the ports.PageCutter on pdfcpu (ADR-0022). It is the only importer of the library.
//
// The input is an untrusted upload. No error of the library leaves this package, wrapped or logged; its loggers stay
// off and it gets no configuration folder.
package pdfpages

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"strconv"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

// timeout bounds one call, the wait for its turn included.
const timeout = 10 * time.Second

const (
	maxInput  = 21 << 20 // an upload is at most 20 MB
	maxOutput = 32 << 20 // of a child's answer
)

// slot lets one child run at a time, so copies of a hostile file cannot add up their memory.
var slot = make(chan struct{}, 1)

// Cutter is safe for concurrent use. Its process must serve Command with RunChild.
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
	// detach prunes the resources: the library would also drop what only a form or a glyph without its own draws.
	conf.OptimizeResourceDicts = false
	conf.Limits.MaxInputBytes = maxInput
	conf.Limits.MaxObjectBytes = 8 << 20
	conf.Limits.MaxStreamBytes = 21 << 20
	conf.Limits.MaxDecodeBytes = 64 << 20
	conf.Limits.MaxObjectCount = 200_000
	conf.Limits.MaxXRefEntries = 200_000
	conf.Limits.MaxObjectStreamCount = 10_000
	return conf
}

// capped refuses to grow past maxOutput.
type capped struct{ bytes.Buffer }

func (c *capped) Write(p []byte) (int, error) {
	if c.Len()+len(p) > maxOutput {
		return 0, ports.ErrUnreadablePDF
	}
	return c.Buffer.Write(p)
}

// ReadFrom would otherwise be promoted from the buffer and pass Write by.
func (c *capped) ReadFrom(r io.Reader) (int64, error) {
	return io.Copy(struct{ io.Writer }{c}, r)
}

// run is what a child process answers to args about data. The child gets no environment (so no keys) and its stderr
// goes nowhere (it may quote the file). Any way it ends but well is an unreadable file.
func (c Cutter) run(ctx context.Context, data []byte, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	select {
	case slot <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-slot }()
	// A child never starts another: a binary that forgot to serve Command would otherwise run itself without end.
	if len(os.Args) > 1 && os.Args[1] == Command {
		return nil, ports.ErrUnreadablePDF
	}
	self, err := os.Executable()
	if err != nil {
		slog.ErrorContext(ctx, "find the own binary for the PDF process failed")
		return nil, ports.ErrUnreadablePDF
	}
	child := exec.CommandContext(ctx, self, append([]string{Command}, args...)...)
	child.Env = []string{}
	child.Stdin = bytes.NewReader(data)
	var out capped
	child.Stdout = &out
	child.WaitDelay = time.Second
	if err := child.Start(); err != nil {
		if ctx.Err() == nil {
			slog.ErrorContext(ctx, "start the PDF process failed")
		}
		return nil, ports.ErrUnreadablePDF
	}
	if child.Wait() != nil {
		return nil, ports.ErrUnreadablePDF
	}
	return out.Bytes(), nil
}

// Count is the number of pages.
func (c Cutter) Count(ctx context.Context, data []byte) (int, error) {
	out, err := c.run(ctx, data, "count")
	if err != nil {
		return 0, err
	}
	pages, err := strconv.Atoi(string(out))
	if err != nil || pages < 1 {
		return 0, ports.ErrUnreadablePDF
	}
	return pages, nil
}

// Cut writes the pages first..last as a new file.
func (c Cutter) Cut(ctx context.Context, data []byte, first, last int) ([]byte, error) {
	out, err := c.run(ctx, data, "cut", strconv.Itoa(first), strconv.Itoa(last))
	if err != nil {
		return nil, err
	}
	return out, nil
}
