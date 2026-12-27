package pdfpages

import (
	"bytes"
	"compress/zlib"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

// build writes the objects as 1..n with a correct cross-reference table; object 1 is the catalog.
func build(trailer string, objects ...string) []byte {
	var out bytes.Buffer
	out.WriteString("%PDF-1.7\n")
	offsets := make([]int, len(objects))
	for i, o := range objects {
		offsets[i] = out.Len()
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", i+1, o)
	}
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, at := range offsets {
		fmt.Fprintf(&out, "%010d 00000 n \n", at)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R %s >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, trailer, xref)
	return out.Bytes()
}

func stream(dict, content string) string {
	return fmt.Sprintf("<< %s /Length %d >>\nstream\n%s\nendstream", dict, len(content), content)
}

// plain is a file of n pages, page i drawing only the word PAGE-i.
func plain(n int) []byte {
	objects := []string{"<< /Type /Catalog /Pages 2 0 R >>", ""}
	var kids []string
	for i := 1; i <= n; i++ {
		page := len(objects) + 1
		kids = append(kids, fmt.Sprintf("%d 0 R", page))
		objects = append(objects,
			fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Contents %d 0 R >>", page+1),
			stream("", fmt.Sprintf("%% PAGE-%d\n0 0 m 1 1 l S", i)))
	}
	objects[1] = fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), n)
	return build("", objects...)
}

var streams = regexp.MustCompile(`(?s)stream\r?\n(.*?)endstream`)

// text is the file with every compressed stream inflated after it, so that a search sees all of it.
func text(data []byte) string {
	out := string(data)
	for _, m := range streams.FindAllSubmatch(data, -1) {
		if r, err := zlib.NewReader(bytes.NewReader(m[1])); err == nil {
			inflated, _ := io.ReadAll(r)
			out += string(inflated)
		}
	}
	return out
}

func cut(t *testing.T, data []byte, first, last, pages int) string {
	t.Helper()
	c := New()
	out, err := c.Cut(context.Background(), data, first, last)
	if err != nil {
		t.Fatalf("cut %d-%d: %v", first, last, err)
	}
	if n, err := c.Count(context.Background(), out); err != nil || n != pages {
		t.Fatalf("the new file has %d pages (%v), want %d", n, err, pages)
	}
	return text(out)
}

func want(t *testing.T, out string, kept, dropped []string) {
	t.Helper()
	for _, s := range kept {
		if !strings.Contains(out, s) {
			t.Errorf("%s is missing", s)
		}
	}
	for _, s := range dropped {
		if strings.Contains(out, s) {
			t.Errorf("%s came along", s)
		}
	}
}

func TestCountAndCut(t *testing.T) {
	data := plain(3)
	if n, err := New().Count(context.Background(), data); err != nil || n != 3 {
		t.Fatalf("Count = %d, %v", n, err)
	}
	want(t, cut(t, data, 1, 1, 1), []string{"PAGE-1"}, []string{"PAGE-2", "PAGE-3"})
	want(t, cut(t, data, 2, 3, 2), []string{"PAGE-2", "PAGE-3"}, []string{"PAGE-1"})
	for _, r := range [][2]int{{0, 1}, {2, 1}, {3, 4}} {
		if _, err := New().Cut(context.Background(), data, r[0], r[1]); !errors.Is(err, ports.ErrUnreadablePDF) {
			t.Errorf("cut %v = %v", r, err)
		}
	}
}

// AC-79: one resource dictionary for all pages, links, threads, forms and annotations must not carry the other page.
func TestCutLeavesNothingOfTheOtherPage(t *testing.T) {
	const box = "/Type /XObject /Subtype /Form /BBox [0 0 10 10]"
	data := build("/Info 17 0 R",
		/* 1 */ "<< /Type /Catalog /Pages 2 0 R /Outlines 14 0 R /Names << /Dests << /Names [(OTHER-NAMED) [4 0 R /Fit]] >> >> /AcroForm << /Fields [] /XFA 12 0 R >> >>",
		/* 2 */ "<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 /MediaBox [0 0 200 200] /Resources 7 0 R >>",
		/* 3 */ "<< /Type /Page /Parent 2 0 R /Resources 7 0 R /Contents 5 0 R /Annots [11 0 R 13 0 R] /B [16 0 R] /Metadata 18 0 R >>",
		/* 4 */ "<< /Type /Page /Parent 2 0 R /Resources 7 0 R /Contents 6 0 R >>",
		/* 5 */ stream("", "% OWN-PAGE\n/Own Do"),
		/* 6 */ stream("", "% OTHER-PAGE\n/Other Do /Secret Do"),
		/* 7 */ "<< /XObject << /Own 8 0 R /Other 9 0 R /Secret 10 0 R /Inherits 19 0 R >> >>",
		/* 8 */ stream(box+" /Resources 7 0 R", "% OWN-FORM\n/Inherits Do"),
		/* 9 */ stream(box, "% OTHER-FORM"),
		/* 10 */ stream("/Type /XObject /Subtype /Image /Width 1 /Height 1 /ColorSpace /DeviceGray /BitsPerComponent 8", "OTHER-IMAGE"),
		/* 11 */ "<< /Type /Annot /Subtype /Link /Rect [0 0 10 10] /Dest [4 0 R /Fit] >>",
		/* 12 */ stream("", "OTHER-XFA"),
		/* 13 */ "<< /Type /Annot /Subtype /Stamp /Rect [0 0 10 10] /Contents (OWN-STAMP) /P 3 0 R /Dest [4 0 R /Fit] /A << /S /GoTo /D [4 0 R /Fit] >> /AP << /N 20 0 R >> >>",
		/* 14 */ "<< /Type /Outlines /First 15 0 R /Last 15 0 R /Count 1 >>",
		/* 15 */ "<< /Title (OTHER-TITLE) /Parent 14 0 R /Dest [4 0 R /Fit] >>",
		/* 16 */ "<< /T 21 0 R /P 3 0 R /R [0 0 10 10] /N 16 0 R /V 16 0 R >>",
		/* 17 */ "<< /Title (OTHER-INFO) >>",
		/* 18 */ stream("/Type /Metadata /Subtype /XML", "OTHER-METADATA"),
		/* 19 */ stream(box, "% OWN-NESTED"),
		/* 20 */ stream(box+" /Resources 7 0 R", "% OWN-APPEARANCE"),
		/* 21 */ "<< /F 16 0 R /I << /Title (OTHER-THREAD) >> >>",
	)
	out := cut(t, data, 1, 1, 1)
	want(t, out, []string{"OWN-PAGE", "OWN-FORM", "OWN-NESTED", "OWN-STAMP", "OWN-APPEARANCE"},
		[]string{"OTHER-PAGE", "OTHER-FORM", "OTHER-IMAGE", "OTHER-XFA", "OTHER-NAMED", "OTHER-TITLE", "OTHER-METADATA", "OTHER-THREAD", "OTHER-INFO"})
	other := cut(t, data, 2, 2, 1)
	want(t, other, []string{"OTHER-PAGE", "OTHER-FORM", "OTHER-IMAGE"}, []string{"OWN-PAGE", "OWN-FORM", "OWN-STAMP", "OWN-APPEARANCE"})
}

func encrypted(t *testing.T, userPW string) []byte {
	t.Helper()
	conf := configuration()
	conf.UserPW, conf.OwnerPW = userPW, "owner"
	var out bytes.Buffer
	if err := api.Encrypt(context.Background(), bytes.NewReader(plain(2)), &out, conf); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func bomb() []byte {
	var packed bytes.Buffer
	z := zlib.NewWriter(&packed)
	for range 300 {
		_, _ = z.Write(make([]byte, 1<<20))
	}
	_ = z.Close()
	return build("", "<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 1 1] /Contents 4 0 R >>", stream("/Filter /FlateDecode", packed.String()))
}

// §6.1: a hostile file is refused, or at worst worked through, in bounded time.
func TestHostileFiles(t *testing.T) {
	loop := build("", "<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Pages /Parent 2 0 R /Kids [2 0 R] /Count 1 >>")
	xrefLoop := plain(1)
	at := bytes.LastIndex(xrefLoop, []byte("\nxref\n")) + 1
	xrefLoop = bytes.Replace(xrefLoop, []byte("/Root 1 0 R"), fmt.Appendf(nil, "/Root 1 0 R /Prev %d", at), 1)
	deep := build("", "<< /Type /Catalog /Pages 2 0 R /X "+strings.Repeat("[", 100_000)+strings.Repeat("]", 100_000)+" >>",
		"<< /Type /Pages /Kids [] /Count 0 >>")
	for name, tc := range map[string]struct {
		data    []byte
		refused bool // otherwise it only has to end
	}{
		"empty":                {nil, true},
		"not a PDF":            {[]byte("SECRET-BYTES"), true},
		"cut short":            {plain(3)[:60], true},
		"password":             {encrypted(t, "secret"), true},
		"owner password only":  {encrypted(t, ""), true},
		"page tree loop":       {loop, true},
		"deeply nested arrays": {deep, true},
		"xref loop":            {xrefLoop, false},
		"decompression bomb":   {bomb(), false},
	} {
		t.Run(name, func(t *testing.T) {
			began := time.Now()
			_, errCount := New().Count(context.Background(), tc.data)
			_, errCut := New().Cut(context.Background(), tc.data, 1, 1)
			if spent := time.Since(began); spent > 2*timeout+time.Second {
				t.Errorf("took %s", spent)
			}
			for _, err := range []error{errCount, errCut} {
				if err != nil && err != ports.ErrUnreadablePDF { //nolint:errorlint // nothing may be wrapped into it
					t.Errorf("error = %v", err)
				}
			}
			t.Logf("count: %v; cut: %v; %s", errCount, errCut, time.Since(began).Round(time.Millisecond))
			if tc.refused && (errCount == nil || errCut == nil) {
				t.Errorf("accepted: count %v, cut %v", errCount, errCut)
			}
		})
	}
}

// The test binary is the child of the cutter under test. Besides the real subcommand it misbehaves on request.
func TestMain(m *testing.M) {
	if len(os.Args) > 2 && os.Args[1] == Command {
		switch os.Args[2] {
		case "hang":
			time.Sleep(time.Hour)
		case "crash":
			panic("SECRET")
		case "flood":
			for chunk := make([]byte, 1<<20); ; {
				if _, err := os.Stdout.Write(chunk); err != nil {
					os.Exit(1)
				}
			}
		case "surroundings":
			fmt.Printf("%d environment variables", len(os.Environ()))
			os.Exit(0)
		}
		os.Exit(RunChild(os.Args[2:]))
	}
	os.Exit(m.Run())
}

// A child that hangs, dies or talks without end is an unreadable file, and the next one is served. It gets no
// environment, where the keys are.
func TestRunBoundsTheChild(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "test-key")
	c := New()
	if out, err := c.run(context.Background(), nil, "surroundings"); err != nil || string(out) != "0 environment variables" {
		t.Errorf("the child saw %q (%v)", out, err)
	}
	for _, how := range []string{"hang", "crash", "flood"} {
		began := time.Now()
		bounded := Cutter{timeout: time.Second}
		if _, err := bounded.run(context.Background(), nil, how); err != ports.ErrUnreadablePDF { //nolint:errorlint // nothing wrapped
			t.Errorf("%s = %v", how, err)
		}
		if spent := time.Since(began); spent > 3*time.Second {
			t.Errorf("%s took %s", how, spent)
		}
		if n, err := c.Count(context.Background(), plain(2)); err != nil || n != 2 {
			t.Errorf("after %s: Count = %d, %v", how, n, err)
		}
	}
	// Waiting for the turn ends with the context's error: the file was not looked at.
	slot <- struct{}{}
	defer func() { <-slot }()
	if _, err := (Cutter{timeout: 100 * time.Millisecond}).Count(context.Background(), plain(1)); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("while another file is parsed = %v", err)
	}
}

func deflated(content []byte) string {
	var packed bytes.Buffer
	z := zlib.NewWriter(&packed)
	_, _ = z.Write(content)
	_ = z.Close()
	return packed.String()
}

// onePage is a page drawing content.
func onePage(content string) []byte {
	return build("", "<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 1 1] /Contents 4 0 R >>", stream("/Filter /FlateDecode", content))
}

// manyNames inflates to tens of millions of name tokens.
func manyNames() []byte { return onePage(deflated(bytes.Repeat([]byte("/a"), 30<<20))) }

// objectStreams is a file of n pages, each in an object stream of its own with size bytes of padding: small as a file,
// and the library holds them all inflated at once.
func objectStreams(n, size int) []byte {
	var out bytes.Buffer
	out.WriteString("%PDF-1.7\n")
	var offsets []int
	object := func(body string) {
		offsets = append(offsets, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", len(offsets), body)
	}
	// The objects: the catalog, the page tree, the n streams 3.., the table 3+n, the n pages inside the streams.
	var kids strings.Builder
	for i := range n {
		fmt.Fprintf(&kids, "%d 0 R ", 4+n+i)
	}
	object("<< /Type /Catalog /Pages 2 0 R >>")
	object(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d /MediaBox [0 0 9 9] >>", kids.String(), n))
	padding := strings.Repeat("a", size)
	for i := range n {
		head := fmt.Sprintf("%d 0 ", 4+n+i)
		packed := deflated([]byte(head + "<< /Type /Page /Parent 2 0 R /X (" + padding + ") >>"))
		object(stream(fmt.Sprintf("/Type /ObjStm /N 1 /First %d /Filter /FlateDecode", len(head)), packed))
	}
	xref := out.Len()
	total := 4 + 2*n
	var table bytes.Buffer
	entry := func(kind byte, second, third int) {
		table.Write([]byte{kind, byte(second >> 24), byte(second >> 16), byte(second >> 8), byte(second), byte(third >> 8), byte(third)})
	}
	entry(0, 0, 65535)
	for _, at := range offsets {
		entry(1, at, 0)
	}
	entry(1, xref, 0) // the table itself, object 3+n
	for i := range n {
		entry(2, 3+i, 0)
	}
	packed := deflated(table.Bytes())
	fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\nstartxref\n%d\n%%%%EOF\n", 3+n,
		stream(fmt.Sprintf("/Type /XRef /Size %d /Root 1 0 R /W [1 4 2] /Filter /FlateDecode", total), packed), xref)
	return out.Bytes()
}

// The same shape, small, is a good file: the large one fails for its size and nothing else.
func TestObjectStreamsFixtureIsAPDF(t *testing.T) {
	if n, err := New().Count(context.Background(), objectStreams(3, 10)); err != nil || n != 3 {
		t.Fatalf("Count = %d, %v", n, err)
	}
}

// peakMemory is the most this process has held, in bytes.
func peakMemory(t *testing.T) int64 {
	t.Helper()
	var usage syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage); err != nil {
		t.Fatal(err)
	}
	return int64(usage.Maxrss) << 10 // Linux counts in KiB
}

// A file that would run the parser out of memory takes only the child with it, and reading the names of a huge content
// stream one at a time keeps it within the child's memory.
func TestMemoryBombs(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("RLIMIT_DATA bounds a Go heap only on Linux")
	}
	if raceDetector {
		t.Skip("the race detector's own memory and slowness make the measurement meaningless")
	}
	for name, tc := range map[string]struct {
		data []byte
		want error // of the cut; a count may also succeed
	}{
		"many name tokens":    {manyNames(), nil},
		"many object streams": {objectStreams(160, 7<<20), ports.ErrUnreadablePDF},
	} {
		t.Run(name, func(t *testing.T) {
			before, began := peakMemory(t), time.Now()
			_, errCount := New().Count(context.Background(), tc.data)
			_, errCut := New().Cut(context.Background(), tc.data, 1, 1)
			t.Logf("%d bytes: count: %v; cut: %v; %s", len(tc.data), errCount, errCut, time.Since(began).Round(time.Millisecond))
			if errCut != tc.want { //nolint:errorlint // nothing wrapped
				t.Errorf("cut = %v, want %v", errCut, tc.want)
			}
			if errCount != nil && errCount != ports.ErrUnreadablePDF { //nolint:errorlint // nothing wrapped
				t.Errorf("count = %v", errCount)
			}
			if spent := time.Since(began); spent > 2*timeout+time.Second {
				t.Errorf("took %s", spent)
			}
			if grew := peakMemory(t) - before; grew > 100<<20 {
				t.Errorf("the parent grew by %d MB", grew>>20)
			}
			var children syscall.Rusage
			if err := syscall.Getrusage(syscall.RUSAGE_CHILDREN, &children); err != nil {
				t.Fatal(err)
			}
			if peak := children.Maxrss >> 10; peak > 1024 { // of the largest child so far
				t.Errorf("a child held %d MB", peak)
			}
			if n, err := New().Count(context.Background(), plain(2)); err != nil || n != 2 {
				t.Errorf("the next file: Count = %d, %v", n, err)
			}
		})
	}
}

// A chain of forms, each drawn by the one before, is followed once.
func TestLongChainOfForms(t *testing.T) {
	const n = 4000
	const box = "/Type /XObject /Subtype /Form /BBox [0 0 1 1]"
	var entries strings.Builder
	forms := make([]string, n)
	for i := range n {
		fmt.Fprintf(&entries, "/F%d %d 0 R ", i, 6+i)
		forms[i] = stream(box, fmt.Sprintf("%% LINK-%d\n/F%d Do", i, i+1))
	}
	data := build("", append([]string{"<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 1 1] /Resources 5 0 R /Contents 4 0 R >>",
		stream("", "/F0 Do"), "<< /XObject << " + entries.String() + ">> >>"}, forms...)...)
	began := time.Now()
	out := cut(t, data, 1, 1, 1)
	if spent := time.Since(began); spent > 5*time.Second {
		t.Errorf("took %s", spent)
	}
	want(t, out, []string{"LINK-0", fmt.Sprintf("LINK-%d", n-1)}, nil)
}

// What a glyph of a Type 3 font without resources draws is taken from the page's.
func TestCutKeepsWhatAGlyphDraws(t *testing.T) {
	const box = "/Type /XObject /Subtype /Form /BBox [0 0 1 1]"
	data := build("", "<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Resources 5 0 R /Contents 4 0 R >>",
		/* 4 */ stream("", "BT /T3 12 Tf (a) Tj ET"),
		/* 5 */ "<< /Font << /T3 6 0 R >> /XObject << /Glyph 8 0 R /Unused 9 0 R >> >>",
		/* 6 */ "<< /Type /Font /Subtype /Type3 /FontBBox [0 0 1 1] /FontMatrix [1 0 0 1 0 0] /CharProcs << /a 7 0 R >> /Encoding << /Differences [97 /a] >> /FirstChar 97 /LastChar 97 /Widths [1] >>",
		/* 7 */ stream("", "1 0 d0 /Glyph Do"),
		/* 8 */ stream(box, "% GLYPH-FORM"),
		/* 9 */ stream(box, "% UNUSED-FORM"),
	)
	want(t, cut(t, data, 1, 1, 1), []string{"GLYPH-FORM"}, []string{"UNUSED-FORM"})
}

// Files attached to what draws the page stay behind.
func TestCutLeavesAttachedFiles(t *testing.T) {
	const box = "/Type /XObject /Subtype /Form /BBox [0 0 1 1]"
	const file = "<< /Type /Filespec /F (a.txt) /EF << /F %d 0 R >> >>"
	data := build("", "<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Resources << /XObject << /Own 5 0 R >> >> /Contents 4 0 R >>",
		/* 4 */ stream("/AF [6 0 R]", "/Own Do"),
		/* 5 */ stream(box+" /AF [8 0 R] /Ref << /F 10 0 R /Page 0 >>", "% OWN-FORM"),
		fmt.Sprintf(file, 7), stream("/Type /EmbeddedFile", "CONTENTS-ATTACHMENT"),
		fmt.Sprintf(file, 9), stream("/Type /EmbeddedFile", "FORM-ATTACHMENT"),
		fmt.Sprintf(file, 11), stream("/Type /EmbeddedFile", "REF-ATTACHMENT"),
	)
	want(t, cut(t, data, 1, 1, 1), []string{"OWN-FORM"}, []string{"CONTENTS-ATTACHMENT", "FORM-ATTACHMENT", "REF-ATTACHMENT"})
}

// A layer that is off stays off: otherwise an old sum would show over a new one.
func TestCutKeepsHiddenLayersHidden(t *testing.T) {
	data := build("", "<< /Type /Catalog /Pages 2 0 R /OCProperties << /OCGs [5 0 R 6 0 R] /D << /OFF [6 0 R] /Order [5 0 R 6 0 R] >> >> >>",
		"<< /Type /Pages /Kids [3 0 R 7 0 R] /Count 2 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Resources << /Properties << /old 6 0 R >> >> /Contents 4 0 R /Annots [9 0 R] >>",
		stream("", "/OC /old BDC 0 0 m 1 1 l S EMC"),
		"<< /Type /OCG /Name (OTHER-LAYER) >>",
		"<< /Type /OCG /Name (old sum) >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] /Contents 8 0 R >>",
		stream("", "% OTHER-PAGE"),
		"<< /Type /Annot /Subtype /Stamp /Rect [0 0 1 1] /OC 6 0 R >>",
	)
	out, err := New().Cut(context.Background(), data, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := api.ReadAndValidate(context.Background(), bytes.NewReader(out), configuration())
	if err != nil {
		t.Fatalf("read the new file: %v", err)
	}
	catalog, err := doc.Catalog()
	if err != nil {
		t.Fatal(err)
	}
	layers, err := doc.DereferenceDict(catalog["OCProperties"])
	if err != nil || layers == nil {
		t.Fatalf("OCProperties = %v, %v", layers, err)
	}
	shown, err := doc.DereferenceDict(layers["D"])
	if err != nil {
		t.Fatal(err)
	}
	off, err := doc.DereferenceArray(shown["OFF"])
	if err != nil || len(off) != 1 {
		t.Fatalf("OFF = %v, %v", off, err)
	}
	page, _, _, err := doc.PageDict(context.Background(), 1, false)
	if err != nil {
		t.Fatal(err)
	}
	resources, err := doc.DereferenceDict(page["Resources"])
	if err != nil {
		t.Fatal(err)
	}
	properties, err := doc.DereferenceDict(resources["Properties"])
	if err != nil || properties["old"] != off[0] {
		t.Errorf("the content's layer %v is not the one that is off, %v (%v)", properties["old"], off[0], err)
	}
	annotations, err := doc.DereferenceArray(page["Annots"])
	if err != nil || len(annotations) != 1 {
		t.Fatalf("annotations = %v, %v", annotations, err)
	}
	if a, err := doc.DereferenceDict(annotations[0]); err != nil || a["OC"] != off[0] {
		t.Errorf("the stamp's layer = %v, %v", a["OC"], err)
	}
	if _, ok := page[carried]; ok {
		t.Error("the carrying entry stayed in the page")
	}
	want(t, text(out), nil, []string{"OTHER-LAYER", "old sum", "OTHER-PAGE"})
}

// pdfcpu keeps a configuration folder unless told not to.
func TestNothingIsWrittenBesideTheFile(t *testing.T) {
	home, temp := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("TMPDIR", temp)
	cut(t, plain(2), 1, 1, 1)
	for _, dir := range []string{home, temp} {
		if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
			t.Errorf("%s: %v, %v", dir, entries, err)
		}
	}
}
