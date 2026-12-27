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
	"strings"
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

// A parser that ignores its deadline or panics must neither hang the caller nor let copies of itself pile up.
func TestRunBoundsTheParser(t *testing.T) {
	c := Cutter{timeout: 100 * time.Millisecond}
	release, started := make(chan struct{}), make(chan struct{})
	err := c.run(context.Background(), func(context.Context) error {
		close(started)
		<-release
		return nil
	})
	<-started
	if !errors.Is(err, ports.ErrUnreadablePDF) {
		t.Errorf("a parser that hangs = %v", err)
	}
	ran := false
	if err := c.run(context.Background(), func(context.Context) error { ran = true; return nil }); !errors.Is(err, context.DeadlineExceeded) || ran {
		t.Errorf("while the parser hangs = %v, ran %t", err, ran)
	}
	close(release)
	c.timeout = time.Second
	if err := c.run(context.Background(), func(context.Context) error { panic("SECRET") }); !errors.Is(err, ports.ErrUnreadablePDF) {
		t.Errorf("a panic = %v", err)
	}
	if err := c.run(context.Background(), func(context.Context) error { return errors.New("SECRET") }); err != ports.ErrUnreadablePDF { //nolint:errorlint // nothing wrapped
		t.Errorf("an error = %v", err)
	}
	if err := c.run(context.Background(), func(context.Context) error { return nil }); err != nil {
		t.Errorf("after them = %v", err)
	}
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
