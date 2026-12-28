// Package pdf lays a protocol out as a PDF (ADR-0024).
package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"time"

	"codeberg.org/go-pdf/fpdf"
	"golang.org/x/image/font/sfnt"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

// previewMark stands on every page of a PDF without a number: the one the board votes on.
const previewMark = "ПРОЄКТ ДЛЯ ГОЛОСУВАННЯ, НЕ ДЛЯ ПІДПИСУ"

// Millimetres of an A4 page.
const (
	left, top    = 25.0, 20.0
	width        = 210 - left - 15
	bottom       = 297 - 20.0
	indent       = 10.0
	lineHeight   = 5.5
	bodySize     = 12.0 // points
	smallSize    = 10.0
	cellPadding  = 2.0
	cellPaddingY = 1.2
	family       = "serif"
	regular      = ""
	bold         = "B"
)

var columns = [4]float64{10, 77, 48, 35}

// Printer is the ports.ProtocolPrinter on fpdf.
type Printer struct{}

var _ ports.ProtocolPrinter = Printer{}

type document struct {
	pdf   *fpdf.Fpdf
	fonts []*sfnt.Font
	units []unit
}

// Print implements ports.ProtocolPrinter.
func (Printer) Print(p domain.Printed) ([]byte, error) {
	date, err := time.Parse(time.DateOnly, p.MeetingDate)
	if err != nil {
		return nil, errors.New("lay out protocol pdf: meeting date is not YYYY-MM-DD")
	}
	fonts, err := parsedFonts()
	if err != nil {
		return nil, fmt.Errorf("parse embedded fonts: %w", err)
	}

	f := fpdf.New("P", "mm", "A4", "")
	f.AddUTF8FontFromBytes(family, regular, regularTTF)
	f.AddUTF8FontFromBytes(family, bold, boldTTF)
	f.SetAutoPageBreak(false, 0)
	preview, title := p.Number == 0, fmt.Sprintf("Протокол № %d", p.Number)
	if preview {
		title = "Проєкт протоколу"
	}
	f.SetTitle(title, true)
	f.SetFont(family, regular, bodySize)

	d := &document{pdf: f, fonts: fonts}
	d.head(p, date.Format("02.01.2006"))
	d.items(p)
	d.signatures(p)

	pages := paginate(d.units, top, bottom)
	for n, page := range pages {
		f.AddPage()
		if preview {
			d.font(bold, bodySize)
			f.Text(left+(width-f.GetStringWidth(previewMark))/2, 12, previewMark)
		}
		f.SetLineWidth(0.2)
		for _, u := range page {
			u.draw(u.top)
		}
		footer := fmt.Sprintf("%s · сторінка %d з %d", title, n+1, len(pages))
		d.font(regular, 9)
		f.Text(left+(width-f.GetStringWidth(footer))/2, 297-10, footer)
	}

	var out bytes.Buffer
	if err := f.Output(&out); err != nil {
		return nil, fmt.Errorf("lay out protocol pdf: %w", err)
	}
	return out.Bytes(), nil
}

func (d *document) font(style string, size float64) { d.pdf.SetFont(family, style, size) }

func (d *document) measure(style string, size float64) func(string) float64 {
	return func(s string) float64 {
		d.font(style, size)
		return d.pdf.GetStringWidth(s)
	}
}

func (d *document) text(x, y float64, style string, size float64, s string) {
	d.font(style, size)
	d.pdf.Text(x, y, s)
}

func (d *document) lines(style string, size, max float64, s string) [][]string {
	return wrap(words(clean(d.fonts, s)), max, max, d.measure(style, size))
}

// baseline of a line of body text that starts at top.
func baseline(top float64) float64 { return top + lineHeight*0.75 }

// block is one piece of text set in lines.
type block struct {
	label   string  // bold, before the text on its first line
	marker  string  // a list number; the lines of the text hang after it
	text    string  // one paragraph
	style   string  // of text
	size    float64 // bodySize when zero
	indent  float64 // of the first line, or of the marker
	center  bool
	justify bool
	gap     float64
	keep    bool          // the whole block stays with what follows
	marks   []domain.Mark // of the visible characters of text, see visible
	blank   domain.Mark   // of the place left for words there are none of
	note    string        // in the margin beside the first line
}

func (d *document) add(b block) {
	size := b.size
	if size == 0 {
		size = bodySize
	}
	height := lineHeight * size / bodySize
	measure := d.measure(b.style, size)

	label := clean(d.fonts, b.label)
	labelWidth := 0.0
	if label != "" {
		labelWidth = d.measure(bold, size)(label + " ")
	}
	start, hang := b.indent+labelWidth, 0.0
	if b.marker != "" {
		hang = b.indent + measure(b.marker+" ")
		start = hang
	}
	lines := wrap(words(clean(d.fonts, b.text)), width-start, width-hang, measure)
	if len(lines) == 0 {
		lines = [][]string{nil}
	}

	at := 0 // the visible characters of the lines before
	for i, line := range lines {
		x, room := left+hang, width-hang
		if i == 0 {
			x, room = left+start, width-start
		}
		u := unit{height: height, keep: b.keep || i == 0 && len(lines) > 1}
		if i == 0 {
			u.gap = b.gap
		}
		first := at
		at += visible(strings.Join(line, ""))
		u.draw = func(top float64) {
			y := top + height*0.75
			joined := strings.Join(line, " ")
			justify := b.justify && i < len(lines)-1 && len(line) > 1
			extra, start := 0.0, x
			switch {
			case b.center:
				start = left + (width-measure(joined))/2
			case justify:
				extra = (room - measure(joined)) / float64(len(line)-1)
			}
			marked := d.highlight(b.marks, first, line, start, top, height, extra, measure)
			if b.blank != 0 && i == len(lines)-1 {
				from := start
				if joined != "" {
					from += measure(joined + " ")
				}
				d.fill(b.blank, from, top, min(blankWidth, left+width-from), height)
				marked = max(marked, b.blank)
			}
			d.margin(marked, top, height)
			if i == 0 && b.note != "" {
				d.text(noteX, y, regular, noteSize, b.note)
			}
			if i == 0 && label != "" {
				d.text(left+b.indent, y, bold, size, label)
			}
			if i == 0 && b.marker != "" {
				d.text(left+b.indent, y, b.style, size, b.marker)
			}
			switch {
			case b.center:
				d.text(start, y, b.style, size, joined)
			case justify:
				for j, w := range line {
					if j < len(line)-1 {
						w += " "
					}
					d.text(x, y, b.style, size, w)
					x += measure(w) + extra
				}
			case joined != "":
				d.text(x, y, b.style, size, joined)
			}
		}
		d.units = append(d.units, u)
	}
}

// paragraphs sets the text of an item, one paragraph for each line a person broke.
func (d *document) paragraphs(pieces []domain.PrintedPiece, style string) {
	gap, marks, at := 1.0, d.marks(pieces), 0
	for _, line := range strings.Split(clean(d.fonts, joinPieces(pieces)), "\n") {
		n := visible(line)
		if len(words(line)) > 0 {
			b := block{text: line, style: style, indent: indent, justify: true, gap: gap}
			if marks != nil {
				b.marks = marks[min(at, len(marks)):]
			}
			d.add(b)
			gap = 0
		}
		at += n
	}
	if gap > 0 && blankMark(pieces) != 0 { // nothing was set: the mark stands where the text would
		d.add(block{style: style, indent: indent, gap: gap, blank: blankMark(pieces)})
	}
}

// subject is the name of an item as pieces, one when nothing is marked in it.
func subject(item domain.PrintedItem) []domain.PrintedPiece {
	if item.SubjectPieces != nil {
		return item.SubjectPieces
	}
	return []domain.PrintedPiece{{Text: item.Subject}}
}

func (d *document) head(p domain.Printed, date string) {
	a := p.Association
	d.add(block{text: glueTails(clean(d.fonts, a.Name)), style: bold, center: true})
	gap := 1.0
	small := func(parts ...string) {
		var filled []string
		for _, s := range parts {
			if strings.TrimSpace(s) != "" {
				filled = append(filled, s)
			}
		}
		if len(filled) > 0 {
			d.add(block{text: strings.Join(filled, " · "), size: smallSize, center: true, gap: gap})
			gap = 0
		}
	}
	labelled := func(label, value string) string {
		if strings.TrimSpace(value) == "" {
			return ""
		}
		return label + value
	}
	small(labelled("Код ЄДРПОУ ", a.Code), a.Address)
	account := labelled("IBAN ", a.IBAN)
	if account != "" && strings.TrimSpace(a.Bank) != "" {
		account += ", " + a.Bank
	} else if account == "" {
		account = a.Bank
	}
	small(labelled("тел. ", a.Phone), a.Email, account)

	heading := "ПРОТОКОЛ"
	if p.Number > 0 {
		heading = fmt.Sprintf("ПРОТОКОЛ № %d", p.Number)
	}
	d.add(block{text: heading, style: bold, size: 14, center: true, gap: 5, keep: true})
	d.add(block{text: "засідання правління", style: bold, center: true})
	form := strings.TrimSpace(p.MeetingForm)
	// The setting is often a whole sentence, «Засідання правління в очній формі»: it needs no label.
	if !strings.HasPrefix(strings.ToLower(form), "засідання") {
		form = "Форма засідання: " + form
	}
	d.dateAndForm("Дата засідання: "+date, form)

	d.add(block{label: "Присутні члени правління", text: "(зайвих викреслити):", gap: 3.5, keep: true})
	for i, m := range p.Board {
		d.add(block{marker: fmt.Sprintf("%d.", i+1), text: m.FullName, indent: indent, gap: 0.3})
	}
	d.add(block{label: "Головуючий:", text: p.Chair.FullName, gap: 3,
		marks: d.marks([]domain.PrintedPiece{{Text: p.Chair.FullName, Mark: p.Chair.Mark}})})
	d.add(block{label: "Секретар:", text: "______________________________", gap: 0.7})

	d.add(block{label: "Порядок денний:", gap: 3.5, keep: true})
	for i, item := range p.Items {
		name := strings.TrimSpace(item.Subject)
		if name != "" && !strings.ContainsAny(name[len(name)-1:], ".?!") {
			name += "."
		}
		d.add(block{marker: fmt.Sprintf("%d.", i+1), text: name, indent: indent, gap: 0.5,
			marks: d.marks(subject(item)), blank: blankMark(subject(item))})
	}
}

// dateAndForm puts the form at the right of the date, or under it when the two do not fit one line.
func (d *document) dateAndForm(date, form string) {
	measure := d.measure(regular, bodySize)
	form = strings.Join(words(clean(d.fonts, form)), " ")
	if measure(date)+measure(form)+indent > width {
		d.add(block{text: date, gap: 4})
		d.add(block{text: form})
		return
	}
	d.units = append(d.units, unit{gap: 4, height: lineHeight, draw: func(y float64) {
		d.text(left, baseline(y), regular, bodySize, date)
		d.text(left+width-measure(form), baseline(y), regular, bodySize, form)
	}})
}

func (d *document) items(p domain.Printed) {
	for i, item := range p.Items {
		prefix := fmt.Sprintf("Питання № %d. ", i+1)
		heading := block{text: prefix + item.Subject, style: bold, gap: 6, keep: true, blank: blankMark(subject(item))}
		if marks := d.marks(subject(item)); marks != nil {
			heading.marks = append(make([]domain.Mark, visible(prefix)), marks...)
		}
		if item.Proposed {
			heading.note = proposedNote
		}
		d.add(heading)
		for _, part := range []struct {
			heading string
			pieces  []domain.PrintedPiece
		}{{"Розгляд:", item.Report}, {"Запропонував:", item.Motion}} {
			if strings.TrimSpace(clean(d.fonts, joinPieces(part.pieces))) != "" {
				d.add(block{label: part.heading, gap: 4, keep: true})
				d.paragraphs(part.pieces, regular)
			}
		}
		d.add(block{label: "Результати голосування:", gap: 4, keep: true})
		d.table(p.Board)
		d.add(block{text: "Голосували: за ______, проти ______, утрималися ______. Рішення ____________________ (прийнято / не прийнято).", gap: 1})
		d.add(block{label: "Вирішили:", gap: 4, keep: true})
		d.paragraphs(item.Decision, bold)
	}
}

func joinPieces(pieces []domain.PrintedPiece) string {
	var b strings.Builder
	for _, p := range pieces {
		b.WriteString(p.Text)
	}
	return b.String()
}

func (d *document) row(style string, cells [4]string) unit {
	var lines [4][][]string
	n := 1
	for i, c := range cells {
		lines[i] = d.lines(style, bodySize, columns[i]-2*cellPadding, c)
		n = max(n, len(lines[i]))
	}
	height := float64(n)*lineHeight + 2*cellPaddingY
	return unit{height: height, draw: func(y float64) {
		x := left
		for i, cell := range lines {
			d.pdf.Rect(x, y, columns[i], height, "D")
			for j, line := range cell {
				d.text(x+cellPadding, baseline(y+cellPaddingY+float64(j)*lineHeight), style, bodySize, strings.Join(line, " "))
			}
			x += columns[i]
		}
	}}
}

func (d *document) table(board []domain.PrintedMember) {
	head := d.row(bold, [4]string{"№", "Член правління", "«за» / «проти» / «утримався»", "Підпис"})
	head.keep = true
	first := head
	first.gap = 0.5
	d.units = append(d.units, first)
	for i, m := range board {
		row := d.row(regular, [4]string{fmt.Sprint(i + 1), m.FullName})
		row.head = &head
		// The head goes with the first two rows, and the last row with the count under the table.
		row.keep = i == 0 && len(board) > 1 || i == len(board)-1
		d.units = append(d.units, row)
	}
}

func (d *document) signatures(p domain.Printed) {
	d.add(block{text: "Підписи членів правління " + glueTails(clean(d.fonts, p.Association.Name)) + ":", style: bold, gap: 9, keep: true})
	gap := 3.0
	const nameAt, noteHeight = 61.0, 4.0
	for _, m := range p.Board {
		name := d.lines(regular, bodySize, width-nameAt, m.FullName)
		height := max(float64(len(name))*lineHeight, lineHeight+noteHeight)
		d.units = append(d.units, unit{gap: gap, height: height, draw: func(y float64) {
			d.text(left, baseline(y), regular, bodySize, "______________________")
			for i, line := range name {
				d.text(left+nameAt, baseline(y+float64(i)*lineHeight), regular, bodySize, strings.Join(line, " "))
			}
			d.text(left+12, y+lineHeight+noteHeight*0.7, regular, 9, "(підпис)")
		}})
		gap = 4
	}
}
