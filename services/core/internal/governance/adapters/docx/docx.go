// Package docx takes the text out of a .docx (ADR-0025). Only word/document.xml is opened: relations, macros,
// pictures and embedded files are never read.
package docx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

const (
	maxFile    = 10 << 20
	maxPart    = 5 << 20
	maxEntries = 1000
	maxChars   = 100_000
	maxDepth   = 200
	part       = "word/document.xml"
)

// The reasons of a refusal: fixed words, nothing of the file.
const (
	ReasonTooLarge  = "too_large"        // the file is over 10 MB
	ReasonNotDocx   = "not_docx"         // no zip, or no word/document.xml in it
	ReasonOldDoc    = "old_doc"          // a .doc or an encrypted file: save it as .docx or PDF
	ReasonUnpacked  = "unpacks_too_much" // entries or the unpacked part over the limit
	ReasonBroken    = "broken"
	ReasonNoText    = "no_text"
	ReasonLongText  = "text_too_long"
	wordNS          = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"
	strictNS        = "http://purl.oclc.org/ooxml/wordprocessingml/main"
	compatibilityNS = "http://schemas.openxmlformats.org/markup-compatibility/2006"
)

// Reader is the ports.ExampleText of .docx files.
type Reader struct{}

var _ ports.ExampleText = Reader{}

func refused(reason string) error {
	return &domain.CodedFieldsError{Code: domain.CodeExampleInvalid, Fields: []domain.FieldIssue{{Pointer: "/file", Detail: reason}}}
}

// Text is the text of the document: a paragraph is a line, a table is «|» lines. List numbers, which Word draws by
// itself, are not in the text.
func (Reader) Text(data []byte) (string, error) {
	if len(data) > maxFile {
		return "", refused(ReasonTooLarge)
	}
	if bytes.HasPrefix(data, []byte{0xD0, 0xCF, 0x11, 0xE0}) {
		return "", refused(ReasonOldDoc)
	}
	z, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", refused(ReasonNotDocx)
	}
	if len(z.File) > maxEntries {
		return "", refused(ReasonUnpacked)
	}
	for _, f := range z.File {
		if f.Name != part {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return "", refused(ReasonBroken)
		}
		defer func() { _ = r.Close() }()
		// Counted here: the size in the header is not trusted.
		body, err := io.ReadAll(io.LimitReader(r, maxPart+1))
		switch {
		case len(body) > maxPart:
			return "", refused(ReasonUnpacked)
		case err != nil:
			return "", refused(ReasonBroken)
		}
		return text(body)
	}
	return "", refused(ReasonNotDocx)
}

type table struct {
	rows [][]string
	cell []string // the paragraphs of the open cell
	span int
}

func text(body []byte) (string, error) {
	var (
		d          = xml.NewDecoder(bytes.NewReader(body))
		out        []string
		paragraphs []*strings.Builder // a text box puts a paragraph inside a paragraph
		tables     []*table
		depth      int
		chars      int
		inText     bool
		closed     bool
	)
	emit := func(line string) {
		if n := len(tables); n > 0 {
			tables[n-1].cell = append(tables[n-1].cell, line)
			return
		}
		out = append(out, line)
	}
	write := func(s string) {
		if n := len(paragraphs); n > 0 {
			chars += utf8.RuneCountInString(s)
			paragraphs[n-1].WriteString(s)
		}
	}
	for {
		token, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", refused(ReasonBroken)
		}
		switch t := token.(type) {
		case xml.Directive: // a DTD, where entities are declared
			return "", refused(ReasonBroken)
		case xml.StartElement:
			word := t.Name.Space == wordNS || t.Name.Space == strictNS
			skip := t.Name.Space == compatibilityNS && t.Name.Local == "Fallback" // the same text box once more
			if word {
				switch t.Name.Local {
				case "del", "moveFrom", "instrText", "delText", "pPr", "rPr", "tblPr", "trPr", "sectPr", "object":
					skip = true
				case "tcPr":
					var pr struct {
						Span struct {
							Val int `xml:"val,attr"`
						} `xml:"gridSpan"`
					}
					if err := d.DecodeElement(&pr, &t); err != nil {
						return "", refused(ReasonBroken)
					}
					if n := len(tables); n > 0 {
						tables[n-1].span = min(max(pr.Span.Val, 1), 64)
					}
					continue
				}
			}
			if skip {
				if err := d.Skip(); err != nil {
					return "", refused(ReasonBroken)
				}
				continue
			}
			if depth++; depth > maxDepth {
				return "", refused(ReasonBroken)
			}
			if !word {
				continue
			}
			switch t.Name.Local {
			case "p":
				paragraphs = append(paragraphs, &strings.Builder{})
			case "t":
				inText = true
			case "tab":
				write("\t")
			case "br", "cr":
				write("\n")
			case "noBreakHyphen":
				write("-")
			case "tbl":
				tables = append(tables, &table{})
			case "tr":
				if n := len(tables); n > 0 {
					tables[n-1].rows = append(tables[n-1].rows, nil)
				}
			case "tc":
				if n := len(tables); n > 0 {
					tables[n-1].cell, tables[n-1].span = nil, 1
				}
			}
		case xml.EndElement:
			depth--
			closed = depth == 0
			if t.Name.Space != wordNS && t.Name.Space != strictNS {
				continue
			}
			switch t.Name.Local {
			case "t":
				inText = false
			case "p":
				if n := len(paragraphs); n > 0 {
					p := paragraphs[n-1].String()
					paragraphs = paragraphs[:n-1]
					emit(p)
				}
			case "tc":
				if n := len(tables); n > 0 && len(tables[n-1].rows) > 0 {
					tb := tables[n-1]
					cell := strings.Join(strings.Fields(strings.ReplaceAll(strings.Join(tb.cell, " "), "|", "¦")), " ")
					row := &tb.rows[len(tb.rows)-1]
					*row = append(*row, cell)
					for range tb.span - 1 {
						*row = append(*row, "")
					}
					tb.cell = nil
				}
			case "tbl":
				n := len(tables)
				if n == 0 {
					continue
				}
				tb := tables[n-1]
				tables = tables[:n-1]
				for _, row := range tb.rows {
					switch {
					case len(tables) > 0: // a table in a cell is text of that cell
						emit(strings.Join(row, " ") + ";")
					case len(row) < 2:
						emit(strings.Join(row, ""))
					default:
						line := "| " + strings.Join(row, " | ") + " |"
						chars += 3 * len(row)
						emit(line)
					}
				}
			}
		case xml.CharData:
			if inText {
				write(string(t))
			}
		}
		if chars > maxChars {
			return "", refused(ReasonLongText)
		}
	}
	if !closed || depth != 0 {
		return "", refused(ReasonBroken)
	}
	s := strings.Trim(strings.Join(out, "\n"), "\n")
	switch {
	case utf8.RuneCountInString(s) > maxChars:
		return "", refused(ReasonLongText)
	case strings.Trim(s, " \t\n|") == "":
		return "", refused(ReasonNoText)
	}
	return s, nil
}
