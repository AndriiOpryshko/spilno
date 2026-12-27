package pdfpages

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strconv"
	"syscall"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

// Command is the subcommand of the running binary that parses a file. A hostile one can make the library allocate until
// the Go runtime dies, which neither recover nor a deadline stops, so only a process of its own may do it.
const Command = "pdf-pages"

// RunChild serves one call of a Cutter, the file on stdin and the answer on stdout; the result is the exit code. It
// says nothing about a failure: the library's text may quote the file.
func RunChild(args []string) (code int) {
	out := os.Stdout
	os.Stdout = os.Stderr // nothing but the answer on stdout
	defer func() {
		if recover() != nil {
			code = 1
		}
	}()
	if limitMemory() != nil {
		return 1
	}
	// The parent kills a late child; this covers a parent that died.
	time.AfterFunc(2*timeout, func() { os.Exit(1) })
	data, err := io.ReadAll(io.LimitReader(os.Stdin, maxInput+1))
	if err == nil {
		err = serve(context.Background(), args, data, out)
	}
	if err != nil {
		return 1
	}
	return 0
}

// limitMemory makes the kernel refuse this process more than memoryLimit of private writable memory (RLIMIT_DATA; not
// RLIMIT_AS, which also counts what Go only reserves).
func limitMemory() error {
	var limit syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_DATA, &limit); err != nil {
		return err
	}
	limit.Cur = min(memoryLimit, limit.Max)
	limit.Max = limit.Cur
	debug.SetMemoryLimit(memoryLimit / 4 * 3) // collect harder before the kernel says no
	return syscall.Setrlimit(syscall.RLIMIT_DATA, &limit)
}

func serve(ctx context.Context, args []string, data []byte, out io.Writer) error {
	switch {
	case len(args) == 1 && args[0] == "count":
		pages, err := countPages(ctx, data)
		if err != nil {
			return err
		}
		_, err = fmt.Fprint(out, pages)
		return err
	case len(args) == 3 && args[0] == "cut":
		first, errFirst := strconv.Atoi(args[1])
		last, errLast := strconv.Atoi(args[2])
		if errFirst != nil || errLast != nil {
			return ports.ErrUnreadablePDF
		}
		return cutPages(ctx, data, first, last, out)
	}
	return ports.ErrUnreadablePDF
}

func countPages(ctx context.Context, data []byte) (int, error) {
	doc, err := api.ReadAndValidate(ctx, bytes.NewReader(data), configuration())
	if err != nil {
		return 0, err
	}
	if doc.Encrypt != nil || doc.PageCount < 1 {
		return 0, ports.ErrUnreadablePDF
	}
	return doc.PageCount, nil
}

func cutPages(ctx context.Context, data []byte, first, last int, out io.Writer) error {
	// Not optimized: the library compares every form with every other, and what is unused goes in detach.
	doc, err := api.ReadAndValidate(ctx, bytes.NewReader(data), configuration())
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
	part, err := pdfcpu.ExtractPages(ctx, doc, pages, false)
	if err != nil {
		return err
	}
	if err := restoreLayers(ctx, part); err != nil {
		return err
	}
	return api.WriteContext(ctx, part, out)
}
