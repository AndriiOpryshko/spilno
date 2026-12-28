// Package pdf lays a protocol out as a PDF (ADR-0024).
package pdf

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strconv"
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

// boldBit marks a bold character in a string to be set: it moves it to a plane no cleaned text holds, so that one
// line may mix the two faces and still be wrapped, measured and marked as one string.
const boldBit = 0x100000

type document struct {
	pdf   *fpdf.Fpdf
	fonts []*sfnt.Font
	units []unit
	// tables is off for content frozen before layouts: its lines with bars stay lines, as they were voted on.
	tables bool
}

// Print implements ports.ProtocolPrinter. It reads the layout of p, so the standard one is printed as any other.
func (Printer) Print(p domain.Printed) ([]byte, error) {
	date, err := time.Parse(time.DateOnly, p.MeetingDate)
	if err != nil {
		return nil, errors.New("lay out protocol pdf: meeting date is not YYYY-MM-DD")
	}
	fonts, err := parsedFonts()
	if err != nil {
		return nil, fmt.Errorf("parse embedded fonts: %w", err)
	}

	layout, err := domain.ParseLayout(p.LayoutOrDefault())
	if err != nil {
		return nil, fmt.Errorf("lay out protocol pdf: %w", err)
	}
	if p.MarkLayout {
		layout.MarkFacts()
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

	d := &document{pdf: f, fonts: fonts, tables: p.Layout != ""}
	d.layout(p, layout, date.Format("02.01.2006"))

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

// inFace is s as it is set in the face: see boldBit.
func inFace(s, style string) string {
	if style != bold {
		return s
	}
	return strings.Map(func(r rune) rune {
		if separator(r) {
			return r
		}
		return r | boldBit
	}, s)
}

// run is a part of a line set in one face.
type run struct{ style, text string }

// runs cuts s where the face changes; a space stays with the word before it.
func runs(s string) (out []run) {
	var b strings.Builder
	style := regular
	for _, r := range s {
		next := style
		switch {
		case r&boldBit != 0:
			next, r = bold, r&^boldBit
		case !separator(r):
			next = regular
		}
		if next != style && b.Len() > 0 {
			out = append(out, run{style, b.String()})
			b.Reset()
		}
		style = next
		b.WriteRune(r)
	}
	if b.Len() > 0 {
		out = append(out, run{style, b.String()})
	}
	return out
}

func (d *document) measure(size float64) func(string) float64 {
	return func(s string) (w float64) {
		for _, r := range runs(s) {
			d.font(r.style, size)
			w += d.pdf.GetStringWidth(r.text)
		}
		return w
	}
}

func (d *document) text(x, y, size float64, s string) {
	rs := runs(s)
	for i, r := range rs {
		d.font(r.style, size)
		drawn := r.text
		if i < len(rs)-1 { // the space between two faces is not drawn
			drawn = strings.TrimRight(drawn, " ")
		}
		d.pdf.Text(x, y, drawn)
		x += d.pdf.GetStringWidth(r.text)
	}
}

// baseline of a line of body text that starts at top.
func baseline(top float64) float64 { return top + lineHeight*0.75 }

// block is one piece of text set in lines. Its strings are cleaned and in their faces, see clean and inFace.
type block struct {
	marker  string // a list number; the lines of the text hang after it
	text    string // one paragraph
	size    float64
	indent  float64 // of the first line, or of the marker
	center  bool
	justify bool
	gap     float64
	keep    bool          // the whole block stays with what follows
	marks   []domain.Mark // of the visible characters of text, see visible
	blank   domain.Mark   // of the place left for words there are none of
}

func (d *document) add(b block) {
	size := b.size
	if size == 0 {
		size = bodySize
	}
	height := lineHeight * size / bodySize
	measure := d.measure(size)

	start, hang := b.indent, 0.0
	if b.marker != "" {
		hang = b.indent + measure(b.marker+" ")
		start = hang
	}
	lines := wrap(words(b.text), width-start, width-hang, measure)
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
			if i == 0 && b.marker != "" {
				d.text(left+b.indent, y, size, b.marker)
			}
			switch {
			case justify:
				for j, w := range line {
					if j < len(line)-1 {
						w += " "
					}
					d.text(x, y, size, w)
					x += measure(w) + extra
				}
			case joined != "":
				d.text(start, y, size, joined)
			}
		}
		d.units = append(d.units, u)
	}
}

// paragraphs sets the text of an item: its plain lines as paragraphs and its tables, the first after gap.
func (d *document) paragraphs(pieces []domain.PrintedPiece, style string, center bool, gap float64) {
	var blocks []domain.TextBlock
	if d.tables {
		blocks = domain.SplitTables(pieces)
	}
	if !slices.ContainsFunc(blocks, func(b domain.TextBlock) bool { return b.Rows != nil }) {
		d.plainLines(pieces, style, center, gap)
		return
	}
	for _, b := range blocks {
		if b.Rows == nil {
			d.plainLines(b.Pieces, style, center, gap)
			gap = 1
			continue
		}
		rows := make([][]cell, len(b.Rows))
		for i, row := range b.Rows {
			face := style
			if i == 0 {
				face = bold
			}
			for _, c := range row {
				rows[i] = append(rows[i], cell{text: inFace(clean(d.fonts, joinPieces(c)), face), marks: d.marks(c)})
			}
		}
		d.textTable(rows, gap)
		gap = 3 // so that two tables do not read as one
	}
}

// plainLines sets one paragraph for each line a person broke, the first after gap.
func (d *document) plainLines(pieces []domain.PrintedPiece, style string, center bool, gap float64) {
	marks, at, set := d.marks(pieces), 0, false
	for _, line := range strings.Split(clean(d.fonts, joinPieces(pieces)), "\n") {
		n := visible(line)
		if len(words(line)) > 0 {
			b := block{text: inFace(line, style), indent: indent, center: center, justify: !center, gap: gap}
			if marks != nil {
				b.marks = marks[min(at, len(marks)):]
			}
			d.add(b)
			gap, set = 0, true
		}
		at += n
	}
	if !set && blankMark(pieces) != 0 { // nothing was set: the mark stands where the text would
		d.add(block{indent: indent, center: center, gap: gap, blank: blankMark(pieces)})
	}
}

// subject is the name of an item as pieces, one when nothing is marked in it.
func subject(item domain.PrintedItem) []domain.PrintedPiece {
	if item.SubjectPieces != nil {
		return item.SubjectPieces
	}
	return []domain.PrintedPiece{{Text: item.Subject}}
}

func joinPieces(pieces []domain.PrintedPiece) string {
	var b strings.Builder
	for _, p := range pieces {
		b.WriteString(p.Text)
	}
	return b.String()
}

// placedLine is a line of the layout where it goes on paper: n is the number of its item, 0 outside the item block.
type placedLine struct {
	domain.LayoutLine
	n int
}

// sheet is what the lines of a layout are filled from.
type sheet struct {
	p    domain.Printed
	date string
}

// layout walks the lines of the layout, those of the item block once for every item.
func (d *document) layout(p domain.Printed, layout domain.Layout, date string) {
	s := sheet{p, date}
	var lines []placedLine
	for _, l := range layout.Head {
		lines = append(lines, placedLine{l, 0})
	}
	for i, item := range p.Items {
		lines = append(lines, d.itemLines(layout.Item, item, i+1)...)
	}
	for _, l := range layout.Tail {
		lines = append(lines, placedLine{l, 0})
	}

	noted, plainUntil := 0, 0
	for i := 0; i < len(lines); i++ {
		l := lines[i]
		var prev, next *domain.LayoutLine
		if i > 0 {
			prev = &lines[i-1].LayoutLine
		}
		if i+1 < len(lines) {
			next = &lines[i+1].LayoutLine
		}
		var rows [][][]domain.LayoutSpan
		if d.tables && i >= plainUntil {
			rows = rowsAt(lines[i:])
			if slices.ContainsFunc(rows, func(r [][]domain.LayoutSpan) bool { return len(r) > domain.MaxTableColumns }) {
				rows, plainUntil = nil, i+len(rows)
			}
		}
		from := len(d.units)
		gap := gapBefore(l.LayoutLine, prev, next)
		switch v := l.Block(); {
		case rows != nil:
			if gap == 0 && prev != nil {
				gap = 1
			}
			d.layoutTable(s, l.n, rows, gap)
			i += len(rows) - 1
		case v != "":
			d.blockLine(s, l, v)
		default:
			if gap == 0 && prev != nil && d.tables && isRow(*prev) {
				gap = 1
			}
			// A line above a table is its heading, as one above a list.
			d.textLine(s, l, gap, keeps(l.LayoutLine, next) || d.tables && next != nil && isRow(*next))
		}
		// «пропозиція» stands beside the first line of a proposed item.
		if l.n > noted && len(d.units) > from {
			noted = l.n
			if p.Items[l.n-1].Proposed {
				draw := d.units[from].draw
				d.units[from].draw = func(top float64) {
					d.text(noteX, baseline(top), noteSize, proposedNote)
					draw(top)
				}
			}
		}
	}
}

func isRow(l domain.LayoutLine) bool {
	_, ok := l.Cells()
	return ok
}

// rowsAt are the neighbouring rows of one table that lines start with, of one item.
func rowsAt(lines []placedLine) (rows [][][]domain.LayoutSpan) {
	for i, l := range lines {
		cells, ok := l.Cells()
		if !ok || i > 0 && (l.Spaced || l.n != lines[0].n) {
			break
		}
		rows = append(rows, cells)
	}
	return rows
}

// layoutTable sets the rows of a table of the layout, the values put into its cells.
func (d *document) layoutTable(s sheet, n int, rows [][][]domain.LayoutSpan, gap float64) {
	columns := 0
	for _, r := range rows {
		columns = max(columns, len(r))
	}
	out := make([][]cell, len(rows))
	for i, r := range rows {
		out[i] = make([]cell, columns)
		for j, spans := range r {
			spans = slices.Clone(spans)
			for k := range spans {
				spans[k].Bold = spans[k].Bold || i == 0
			}
			text, marks := d.compose(s, spans, n)
			out[i][j] = cell{text: text, marks: marks}
			if slices.ContainsFunc(spans, func(sp domain.LayoutSpan) bool { return sp.Var == domain.VarItemName }) {
				out[i][j].blank = blankMark(subject(s.p.Items[n-1]))
			}
		}
	}
	d.textTable(out, gap)
}

// itemLines are the lines of the block for one item. An empty «Розгляд» or «Запропонував» is left out with the lines
// that head it: those of its paragraph, back to the list, table or block before.
func (d *document) itemLines(block []domain.LayoutLine, item domain.PrintedItem, n int) (out []placedLine) {
	empty := func(pieces []domain.PrintedPiece) bool {
		return strings.TrimSpace(clean(d.fonts, joinPieces(pieces))) == ""
	}
	from, spaced := 0, false
	for _, l := range block {
		if l.Spaced {
			from = len(out)
		}
		v := l.Block()
		if v == domain.VarReport && empty(item.Report) || v == domain.VarMotion && empty(item.Motion) {
			if from < len(out) {
				l.Spaced = out[from].Spaced
			}
			out, spaced = out[:from], spaced || l.Spaced
			continue
		}
		l.Spaced, spaced = l.Spaced || spaced, false
		out = append(out, placedLine{l, n})
		if v != "" {
			from = len(out)
		}
	}
	return out
}

func heads(l *domain.LayoutLine) bool {
	return l != nil && (l.Has(domain.VarItemNumber) || l.Has(domain.VarItemName))
}

// gapBefore is the space above a line of text: it follows from what the line and its neighbours hold, and from the
// empty line before it.
func gapBefore(l domain.LayoutLine, prev, next *domain.LayoutLine) float64 {
	if heads(&l) && !heads(prev) {
		return 6
	}
	following := ""
	if next != nil {
		following = next.Block()
	}
	if l.Spaced {
		switch {
		case l.Has(domain.VarProtocolNumber):
			return 5
		case following == domain.VarSignatures:
			return 9
		case following == domain.VarAttendance || following == domain.VarAgenda:
			return 3.5
		case l.Has(domain.VarChair):
			return 3
		}
		return 4
	}
	switch {
	case l.Has(domain.VarRequisites):
		return 1
	case prev == nil:
		return 0
	case prev.Has(domain.VarChair):
		return 0.7
	case prev.Block() != "":
		return 1
	}
	return 0
}

// keeps reports a heading, which stays on the page of what follows it.
func keeps(l domain.LayoutLine, next *domain.LayoutLine) bool {
	allBold, colon := true, false
	for _, s := range l.Spans {
		if s.Var != "" || strings.TrimSpace(s.Text) != "" {
			allBold = allBold && s.Bold
			colon = s.Var == "" && strings.HasSuffix(strings.TrimSpace(s.Text), ":")
		}
	}
	return allBold || colon || heads(&l) || l.Has(domain.VarProtocolNumber) || next != nil && next.Block() != ""
}

// value is what spilno puts in the place of a variable inside a line.
func (s sheet) value(name string, n int) []domain.PrintedPiece {
	text := ""
	switch name {
	case domain.VarAssociationName:
		text = s.p.Association.Name
	case domain.VarRequisites:
		text = requisites(s.p.Association)
	case domain.VarProtocolNumber:
		if s.p.Number > 0 {
			text = fmt.Sprintf("№ %d", s.p.Number)
		}
	case domain.VarMeetingDate:
		text = s.date
	case domain.VarMeetingForm:
		text = strings.TrimSpace(s.p.MeetingForm)
	case domain.VarChair:
		return []domain.PrintedPiece{{Text: s.p.Chair.FullName, Mark: s.p.Chair.Mark}}
	case domain.VarItemNumber:
		text = strconv.Itoa(n)
	case domain.VarItemName:
		return subject(s.p.Items[n-1])
	}
	return []domain.PrintedPiece{{Text: text}}
}

// requisites are the two small paragraphs under the name; what is empty is left out.
func requisites(a domain.PrintedAssociation) string {
	labelled := func(label, value string) string {
		if strings.TrimSpace(value) == "" {
			return ""
		}
		return label + value
	}
	line := func(parts ...string) string {
		parts = slices.DeleteFunc(parts, func(s string) bool { return strings.TrimSpace(s) == "" })
		return strings.ReplaceAll(strings.Join(parts, " · "), "\n", " ")
	}
	account := labelled("IBAN ", a.IBAN)
	if account != "" && strings.TrimSpace(a.Bank) != "" {
		account += ", " + a.Bank
	} else if account == "" {
		account = a.Bank
	}
	return line(labelled("Код ЄДРПОУ ", a.Code), a.Address) + "\n" + line(labelled("тел. ", a.Phone), a.Email, account)
}

// labelledForm names a form of the sitting that does not name it itself: the setting is often a whole sentence,
// «Засідання правління в очній формі».
func labelledForm(form string) string {
	if strings.HasPrefix(strings.ToLower(form), "засідання") {
		return form
	}
	return "Форма засідання: " + form
}

// compose is the text of the spans with the values in, and the marks of its visible characters. Only the requisites
// break it into paragraphs.
func (d *document) compose(s sheet, spans []domain.LayoutSpan, n int) (string, []domain.Mark) {
	var (
		text   strings.Builder
		pieces []domain.PrintedPiece // as typed, for the marks
	)
	for _, span := range spans {
		style := regular
		if span.Bold {
			style = bold
		}
		values := []domain.PrintedPiece{{Text: span.Text, Mark: span.Mark}}
		if span.Var != "" {
			values = s.value(span.Var, n)
			if span.Var == domain.VarMeetingForm && strings.TrimSpace(text.String()) == "" {
				values[0].Text = labelledForm(values[0].Text)
			}
		}
		for _, p := range values {
			c := clean(d.fonts, p.Text)
			switch span.Var {
			case domain.VarRequisites:
			case domain.VarAssociationName:
				c = glueTails(c)
			default:
				c = strings.ReplaceAll(c, "\n", " ")
			}
			p.Text = c
			pieces = append(pieces, p)
			text.WriteString(inFace(c, style))
		}
	}
	return text.String(), d.marks(pieces)
}

func (d *document) textLine(s sheet, l placedLine, gap float64, keep bool) {
	if l.Has(domain.VarMeetingDate) {
		if last := len(l.Spans) - 1; l.Spans[last].Var == domain.VarMeetingForm {
			d.dateAndForm(s, l, gap, keep)
			return
		}
	}
	size := bodySize
	switch {
	case l.Has(domain.VarProtocolNumber):
		size = 14
	case l.Has(domain.VarRequisites):
		size = smallSize
	}
	var blank domain.Mark
	if l.Has(domain.VarItemName) {
		blank = blankMark(subject(s.p.Items[l.n-1]))
	}
	text, marks := d.compose(s, l.Spans, l.n)
	at := 0
	for _, paragraph := range strings.Split(text, "\n") {
		n := visible(paragraph)
		if len(words(paragraph)) > 0 || blank != 0 {
			b := block{text: paragraph, size: size, center: l.Center, gap: gap, keep: keep, blank: blank}
			if marks != nil {
				b.marks = marks[min(at, len(marks)):]
			}
			d.add(b)
			gap = 0
		}
		at += n
	}
}

// dateAndForm puts the form of a line that ends with it at the right of the date, or under it when the two do not fit
// one line.
func (d *document) dateAndForm(s sheet, l placedLine, gap float64, keep bool) {
	last := len(l.Spans) - 1
	date, dateMarks := d.compose(s, l.Spans[:last], l.n)
	form, _ := d.compose(s, l.Spans[last:], l.n)
	date, form = strings.Join(words(date), " "), strings.Join(words(form), " ")
	measure := d.measure(bodySize)
	if measure(date)+measure(form)+indent > width {
		d.add(block{text: date, gap: gap, marks: dateMarks})
		d.add(block{text: form, keep: keep})
		return
	}
	d.units = append(d.units, unit{gap: gap, height: lineHeight, keep: keep, draw: func(y float64) {
		d.margin(d.highlight(dateMarks, 0, words(date), left, y, lineHeight, 0, measure), y, lineHeight)
		d.text(left, baseline(y), bodySize, date)
		d.text(left+width-measure(form), baseline(y), bodySize, form)
	}})
}

// blockLine sets a list, table or block. An empty line before it parts it from the line above.
func (d *document) blockLine(s sheet, l placedLine, name string) {
	style := regular
	if slices.ContainsFunc(l.Spans, func(sp domain.LayoutSpan) bool { return sp.Var == name && sp.Bold }) {
		style = bold
	}
	gap := func(own float64) float64 {
		if l.Spaced {
			return 4
		}
		return own
	}
	switch name {
	case domain.VarAttendance:
		g := gap(0.3)
		for i, m := range s.p.Board {
			d.add(block{marker: inFace(fmt.Sprintf("%d.", i+1), style), text: inFace(clean(d.fonts, m.FullName), style), indent: indent, gap: g})
			g = 0.3
		}
	case domain.VarAgenda:
		g := gap(0.5)
		for i, item := range s.p.Items {
			name := strings.TrimSpace(item.Subject)
			if name != "" && !strings.ContainsAny(name[len(name)-1:], ".?!") {
				name += "."
			}
			d.add(block{marker: inFace(fmt.Sprintf("%d.", i+1), style), text: inFace(clean(d.fonts, name), style), indent: indent, gap: g,
				marks: d.marks(subject(item)), blank: blankMark(subject(item))})
			g = 0.5
		}
	case domain.VarReport:
		d.paragraphs(s.p.Items[l.n-1].Report, style, l.Center, gap(1))
	case domain.VarMotion:
		d.paragraphs(s.p.Items[l.n-1].Motion, style, l.Center, gap(1))
	case domain.VarDecision:
		d.paragraphs(s.p.Items[l.n-1].Decision, style, l.Center, gap(1))
	case domain.VarVoteTable:
		d.table(s.p.Board, gap(0.5))
	case domain.VarSignatures:
		d.signatures(s.p.Board, gap(3))
	}
}

// cell is a cell of a table: its text cleaned and in its faces, and the marks of its visible characters.
type cell struct {
	text  string
	marks []domain.Mark
	blank domain.Mark // of the place left for words there are none of
}

// linesIn is how many lines of a row fit into height.
func linesIn(height float64) int { return max(1, int((height-2*cellPaddingY)/lineHeight)) }

// row sets the cells of one row between their borders. A row of more than most lines is cut into several units, so
// that a page break loses none of it.
func (d *document) row(widths []float64, cells []cell, most int) (out []unit) {
	measure := d.measure(bodySize)
	lines, first := make([][][]string, len(cells)), make([][]int, len(cells))
	n := 1
	for i, c := range cells {
		room := widths[i] - 2*cellPadding
		lines[i] = wrap(words(c.text), room, room, measure)
		at := 0 // the visible characters of the lines before
		for _, line := range lines[i] {
			first[i] = append(first[i], at)
			at += visible(strings.Join(line, ""))
		}
		n = max(n, len(lines[i]))
	}
	for from := 0; from < n; from += most {
		to := min(n, from+most)
		height := float64(to-from)*lineHeight + 2*cellPaddingY
		out = append(out, unit{height: height, draw: func(y float64) {
			marked := make([]domain.Mark, to-from) // the greatest of each line, for the margin
			x := left
			for i, c := range cells {
				d.pdf.Rect(x, y, widths[i], height, "D")
				for j := from; j < to; j++ {
					at := y + cellPaddingY + float64(j-from)*lineHeight
					if j < len(lines[i]) {
						marked[j-from] = max(marked[j-from], d.highlight(c.marks, first[i][j], lines[i][j], x+cellPadding, at, lineHeight, 0, measure))
						d.text(x+cellPadding, baseline(at), bodySize, strings.Join(lines[i][j], " "))
					}
					if j == 0 && c.blank != 0 && len(lines[i]) == 0 {
						d.fill(c.blank, x+cellPadding, at, min(blankWidth, widths[i]-2*cellPadding), lineHeight)
						marked[0] = max(marked[0], c.blank)
					}
				}
				x += widths[i]
			}
			for j, m := range marked {
				d.margin(m, y+cellPaddingY+float64(j)*lineHeight, lineHeight)
			}
		}})
	}
	return out
}

// textTable sets a table of a text or of the layout: equal columns, the first row its heading, repeated on every page
// the table runs over.
func (d *document) textTable(rows [][]cell, gap float64) {
	widths := make([]float64, len(rows[0]))
	for i := range widths {
		widths[i] = width / float64(len(widths))
	}
	const page = bottom - top
	head := d.row(widths, rows[0], linesIn(page))
	// A heading of half a page or more is not repeated.
	repeated := len(head) == 1 && head[0].height <= page/2
	room := page
	if repeated {
		room -= head[0].height
	}
	for i := range head {
		head[i].keep = len(rows) > 1
	}
	first := len(d.units)
	d.units = append(d.units, head...)
	d.units[first].gap = gap
	for _, cells := range rows[1:] {
		for _, u := range d.row(widths, cells, linesIn(room)) {
			if repeated {
				u.head = &head[0]
			}
			d.units = append(d.units, u)
		}
	}
}

func (d *document) table(board []domain.PrintedMember, gap float64) {
	// A name is far shorter than a page, so a row is one unit.
	line := func(style string, texts ...string) unit {
		cells := make([]cell, len(columns))
		for i, t := range texts {
			cells[i].text = inFace(clean(d.fonts, t), style)
		}
		return d.row(columns[:], cells, linesIn(bottom-top))[0]
	}
	head := line(bold, "№", "Член правління", "«за» / «проти» / «утримався»", "Підпис")
	head.keep = true
	first := head
	first.gap = gap
	d.units = append(d.units, first)
	for i, m := range board {
		row := line(regular, fmt.Sprint(i+1), m.FullName)
		row.head = &head
		// The head goes with the first two rows, and the last row with the count under the table.
		row.keep = i == 0 && len(board) > 1 || i == len(board)-1
		d.units = append(d.units, row)
	}
}

func (d *document) signatures(board []domain.PrintedMember, gap float64) {
	const nameAt, noteHeight = 61.0, 4.0
	measure := d.measure(bodySize)
	for _, m := range board {
		name := wrap(words(clean(d.fonts, m.FullName)), width-nameAt, width-nameAt, measure)
		height := max(float64(len(name))*lineHeight, lineHeight+noteHeight)
		d.units = append(d.units, unit{gap: gap, height: height, draw: func(y float64) {
			d.text(left, baseline(y), bodySize, "______________________")
			for i, line := range name {
				d.text(left+nameAt, baseline(y+float64(i)*lineHeight), bodySize, strings.Join(line, " "))
			}
			d.text(left+12, y+lineHeight+noteHeight*0.7, 9, "(підпис)")
		}})
		gap = 4
	}
}
