package pdfpages

// What a viewer draws from the original must be in the new file, or the file is refused: the original goes to the trash.

import (
	"bytes"
	"context"
	"maps"
	"regexp"
	"testing"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

// pageWith is one page: its resources, its content streams and annotations, and what they refer to, from object 4 on.
func pageWith(catalog, resources, contents, annots string, objects ...string) []byte {
	return build("", append([]string{
		"<< /Type /Catalog /Pages 2 0 R " + catalog + " >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] /Resources " + resources + " /Contents " + contents + " /Annots [" + annots + "] >>",
	}, objects...)...)
}

const (
	formBox = "/Type /XObject /Subtype /Form /BBox [0 0 100 100]"
	font    = "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>"
)

// The library glues the streams of a page together, which would read /F1 and 40 as one name.
func splitContents() []byte {
	return pageWith("", "<< /Font << /F1 6 0 R >> >>", "[4 0 R 5 0 R]", "",
		stream("", "BT /F1"), stream("", "40 Tf 10 30 Td (A) Tj ET"), font)
}

// defaultColors is never named by the content, and changes what its colours look like.
func defaultColors() []byte {
	const space = "[/CalRGB << /WhitePoint [0.9505 1 1.089] /Matrix [0.02 0.02 0.9 0.4 0.7 0.1 0.2 0.1 0.1] >>]"
	return pageWith("", "<< /ColorSpace << /DefaultRGB "+space+" /DefaultGray [/CalGray << /WhitePoint [0.9505 1 1.089] >>] /DefaultCMYK /DeviceCMYK /Unused /DeviceRGB >> >>",
		"4 0 R", "", stream("", "1 0 0 rg 10 10 80 80 re f"))
}

// softMask's mask form has no resources of its own: it draws the page's /Dot.
func softMask() []byte {
	return pageWith("", "<< /ExtGState << /GS << /SMask << /S /Luminosity /G 5 0 R >> >> /Off << /SMask /None >> >> /XObject << /Dot 6 0 R >> >>",
		"4 0 R", "",
		stream("", "/Off gs /GS gs 1 0 0 rg 0 0 100 100 re f"),
		stream(formBox+" /Group << /S /Transparency /CS /DeviceGray >>", "/Dot Do"),
		stream(formBox+" /Resources << >>", "% DOT\n1 g 20 20 60 60 re f"))
}

// appearance is an annotation whose appearance has no resources: it draws the page's /Dot.
func appearance(annotation string) []byte {
	return pageWith("", "<< /XObject << /Dot 7 0 R >> >>", "4 0 R", "5 0 R",
		stream("", "0 0 m 1 1 l S"),
		"<< /Type /Annot /Rect [0 0 100 100] "+annotation+" >>",
		stream(formBox, "/Dot Do"),
		stream(formBox+" /Resources << >>", "% DOT\n0 g 20 20 60 60 re f"))
}

func TestCutKeepsWhatContentStreamsName(t *testing.T) {
	want(t, cut(t, splitContents(), 1, 1, 1), []string{"/Helvetica"}, nil)
}

func TestCutTakesAPageWithoutContent(t *testing.T) {
	cut(t, build("", "<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 100 100] >>"), 1, 1, 1)
}

func TestCutKeepsDefaultColorSpaces(t *testing.T) {
	want(t, cut(t, defaultColors(), 1, 1, 1), []string{"DefaultRGB", "DefaultGray", "DefaultCMYK"}, []string{"Unused"})
}

func TestCutKeepsWhatASoftMaskDraws(t *testing.T) {
	want(t, cut(t, softMask(), 1, 1, 1), []string{"DOT"}, nil)
}

func TestCutKeepsWhatAnAppearanceDraws(t *testing.T) {
	for name, annotation := range map[string]string{
		"one stream": "/Subtype /Stamp /AP << /N 6 0 R >>",
		"a state":    "/Subtype /Widget /FT /Btn /V /Yes /AS /Yes /AP << /N << /Yes 6 0 R >> >>",
	} {
		t.Run(name, func(t *testing.T) { want(t, cut(t, appearance(annotation), 1, 1, 1), []string{"DOT"}, nil) })
	}
}

// widget is a page with one form field; 5 is the field above it, 6 an appearance.
func widget(form, field, parent string) []byte {
	root := "4 0 R"
	if parent != "" {
		root = "5 0 R"
	}
	return pageWith("/AcroForm << /Fields ["+root+"] /DR << /Font << /Helv 7 0 R >> >> "+form+" >>", "<< >>", "8 0 R", "4 0 R",
		"<< /Type /Annot /Subtype /Widget /Rect [10 10 90 40] /DA (/Helv 12 Tf 0 g) "+field+" >>",
		"<< "+parent+" >>",
		stream(formBox+" /Resources << >>", "% SHOWN\n0 g 20 20 60 10 re f"),
		font,
		stream("", "0 0 m 1 1 l S"))
}

// A value the viewer would draw itself is lost with the form's definition: such a file is refused.
func TestCutRefusesAFieldOnlyTheFormDraws(t *testing.T) {
	const shown = " /AP << /N 6 0 R >>"
	for name, tc := range map[string]struct {
		form, field, parent string
		refused             bool
	}{
		"text":                  {field: "/FT /Tx /V (42)", refused: true},
		"choice":                {field: "/FT /Ch /V [(a)]", refused: true},
		"checked box":           {field: "/FT /Btn /V /Yes", refused: true},
		"checked, other state":  {field: "/FT /Btn /V /Yes /AS /Yes /AP << /N << /Off 6 0 R >> >>", refused: true},
		"inherited":             {field: "/Parent 5 0 R", parent: "/FT /Tx /T (f) /V (42) /Kids [4 0 R]", refused: true},
		"appearance left stale": {form: "/NeedAppearances true", field: "/FT /Tx /V (42)" + shown, refused: true},
		"with an appearance":    {field: "/FT /Tx /V (42)" + shown},
		"no value":              {field: "/FT /Tx"},
		"empty value":           {field: "/FT /Tx /V ()"},
		"unchecked box":         {field: "/FT /Btn /V /Off"},
		"signature":             {field: "/FT /Sig /V << /Type /Sig >>"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := New().Cut(context.Background(), widget(tc.form, tc.field, tc.parent), 1, 1)
			if tc.refused && err != ports.ErrUnreadablePDF || !tc.refused && err != nil { //nolint:errorlint // nothing wrapped
				t.Errorf("cut = %v, want refused %v", err, tc.refused)
			}
		})
	}
}

// names scans by hand; the rules are those of this expression: a slash, then all up to white space or a delimiter.
func TestNamesFollowTheTokenRules(t *testing.T) {
	rule := regexp.MustCompile(`/[^\x00\t\n\f\r ()<>\[\]{}/%]+`)
	inputs := []string{"", "/", "//", "// /", "no names", "/a", "x /last", "/a/a/b", "//a", "/a /a#20b /a#20b /#41 /A /bad#z /cut# /nul#00",
		"/é /\xff\xfe /a\vb /a\x01b", "(/in-a-string) % /in-a-comment"}
	for _, end := range []string{"\x00", "\t", "\n", "\f", "\r", " ", "(", ")", "<", ">", "[", "]", "{", "}", "/", "%"} {
		inputs = append(inputs, "/a"+end+"b /c", "/"+end, end+"/d"+end)
	}
	for c := range 256 {
		inputs = append(inputs, "/x"+string([]byte{byte(c)})+"y")
	}
	for _, in := range inputs {
		want := map[string]bool{}
		for _, token := range rule.FindAll([]byte(in), -1) {
			want[decoded(string(token[1:]))] = true
		}
		if got := names([]byte(in)); !maps.Equal(got, want) {
			t.Errorf("names(%q) = %v, want %v", in, got, want)
		}
	}
	// A name already seen costs nothing.
	repeated := bytes.Repeat([]byte("/a /b#20c "), 1000)
	if n := testing.AllocsPerRun(10, func() { names(repeated) }); n > 20 {
		t.Errorf("%v allocations for two names", n)
	}
}
