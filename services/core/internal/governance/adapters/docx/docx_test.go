package docx

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
)

func pack(t *testing.T, parts map[string]string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for name, body := range parts {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func document(body string) string {
	return `<?xml version="1.0" encoding="UTF-8"?><w:document xmlns:w="` + wordNS + `" xmlns:mc="` + compatibilityNS +
		`" xmlns:r="urn:r" xmlns:wps="urn:wps"><w:body>` + body + `</w:body></w:document>`
}

func docxOf(t *testing.T, body string) []byte {
	return pack(t, map[string]string{part: document(body)})
}

func p(runs ...string) string {
	out := "<w:p>"
	for _, s := range runs {
		out += "<w:r><w:t xml:space=\"preserve\">" + s + "</w:t></w:r>"
	}
	return out + "</w:p>"
}

func cell(span int, inner string) string {
	pr := ""
	if span > 1 {
		pr = fmt.Sprintf(`<w:tcPr><w:gridSpan w:val="%d"/></w:tcPr>`, span)
	}
	return "<w:tc>" + pr + inner + "</w:tc>"
}

func row(cells ...string) string { return "<w:tr>" + strings.Join(cells, "") + "</w:tr>" }

func TestText(t *testing.T) {
	box := "<w:txbxContent>" + p("У рамці") + "</w:txbxContent>"
	body := `<w:p><w:pPr><w:numPr/><w:tabs><w:tab w:pos="1"/></w:tabs></w:pPr><w:r><w:t>Порядок </w:t></w:r><w:r><w:t>денний:</w:t></w:r></w:p>` +
		`<w:p><w:r><w:t>а</w:t><w:tab/><w:t>б</w:t><w:br/><w:t>в</w:t><w:cr/><w:t>г</w:t></w:r></w:p>` +
		`<w:p><w:hyperlink r:id="rId9"><w:r><w:t>посилання</w:t></w:r></w:hyperlink>` +
		`<w:r><w:fldChar w:fldCharType="begin"/></w:r><w:r><w:instrText> HYPERLINK "http://example.test/macro" </w:instrText></w:r>` +
		`<w:del><w:r><w:delText>стерте</w:delText><w:t>стерте</w:t></w:r></w:del><w:ins><w:r><w:t> додане</w:t></w:r></w:ins>` +
		`<w:r><w:object><w:t>вкладене</w:t></w:object></w:r></w:p>` +
		`<w:p><w:r><mc:AlternateContent><mc:Choice Requires="wps"><w:drawing><wps:txbx>` + box + `</wps:txbx></w:drawing></mc:Choice>` +
		`<mc:Fallback><w:pict>` + box + `</w:pict></mc:Fallback></mc:AlternateContent></w:r></w:p>` +
		"<w:tbl>" +
		row(cell(1, p("ПІБ")), cell(2, p("Голос"))) +
		row(cell(1, p("а|б")+p("в")), cell(1, "<w:tbl>"+row(cell(1, p("г")), cell(1, p("д")))+"</w:tbl>"+p("")), cell(1, p())) +
		"</w:tbl>" +
		"<w:tbl>" + row(cell(1, p("одна колонка"))) + "</w:tbl>"
	data := pack(t, map[string]string{
		part:                           document(body),
		"word/_rels/document.xml.rels": `<Relationships><Relationship Id="rId9" Target="http://example.test/x" TargetMode="External"/></Relationships>`,
		"word/vbaProject.bin":          "macro",
		"word/embeddings/o.bin":        "embedded",
		"word/header1.xml":             "<broken",
	})
	got, err := Reader{}.Text(data)
	if err != nil {
		t.Fatal(err)
	}
	want := "Порядок денний:\nа\tб\nв\nг\nпосилання додане\nУ рамці\n\n| ПІБ | Голос |  |\n| а¦б в | г д; |  |\nодна колонка"
	if got != want {
		t.Errorf("%q\nwant\n%q", got, want)
	}
	blocks := domain.SplitTables([]domain.PrintedPiece{{Text: got}})
	if len(blocks) != 3 || len(blocks[1].Rows) != 2 {
		t.Errorf("not a table: %+v", blocks)
	}
}

func refusedFor(t *testing.T, data []byte, reason string) {
	t.Helper()
	_, err := Reader{}.Text(data)
	var coded *domain.CodedFieldsError
	if !errors.As(err, &coded) || coded.Code != domain.CodeExampleInvalid || coded.Fields[0].Detail != reason {
		t.Errorf("%v, want %s", err, reason)
	}
}

func TestTextRefuses(t *testing.T) {
	refusedFor(t, []byte("Секрет Тестенка"), ReasonNotDocx)
	refusedFor(t, []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1}, ReasonOldDoc)
	refusedFor(t, make([]byte, maxFile+1), ReasonTooLarge)
	refusedFor(t, pack(t, map[string]string{"word/other.xml": "<a/>"}), ReasonNotDocx)
	refusedFor(t, docxOf(t, "<w:p>"), ReasonBroken)
	refusedFor(t, pack(t, map[string]string{part: ""}), ReasonBroken)
	refusedFor(t, docxOf(t, p()), ReasonNoText)
	refusedFor(t, docxOf(t, strings.Repeat("<w:x>", maxDepth)+strings.Repeat("</w:x>", maxDepth)), ReasonBroken)
	refusedFor(t, docxOf(t, p(strings.Repeat("а", maxChars+1))), ReasonLongText)
	refusedFor(t, pack(t, map[string]string{part: `<!DOCTYPE d [<!ENTITY a "aaaaaaaaaa"><!ENTITY b "&a;&a;&a;">]><d>&b;</d>`}), ReasonBroken)
	refusedFor(t, docxOf(t, p("&undeclared;")), ReasonBroken)

	many := map[string]string{part: document(p("а"))}
	for i := range maxEntries {
		many[fmt.Sprintf("f%d", i)] = ""
	}
	refusedFor(t, pack(t, many), ReasonUnpacked)
}

// A small file that unpacks to far more than the limit, also when its header claims otherwise.
func TestTextBomb(t *testing.T) {
	bomb := docxOf(t, p(strings.Repeat("а", 64<<20)))
	if len(bomb) > 1<<20 {
		t.Fatalf("no bomb: %d", len(bomb))
	}
	lying := bytes.Clone(bomb)
	// The unpacked size in the central directory: 24 bytes into its header.
	at := bytes.LastIndex(lying, []byte("PK\x01\x02"))
	binary.LittleEndian.PutUint32(lying[at+24:], 100)
	for _, c := range []struct {
		data   []byte
		reason string
	}{{bomb, ReasonUnpacked}, {lying, ReasonBroken}} {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		refusedFor(t, c.data, c.reason)
		runtime.ReadMemStats(&after)
		if got := after.TotalAlloc - before.TotalAlloc; got > 8*maxPart {
			t.Errorf("%d bytes allocated", got)
		}
	}
}
