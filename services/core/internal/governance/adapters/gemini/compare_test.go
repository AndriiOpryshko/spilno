package gemini

// The comparison of T47: the same adapter and the same checks over documents kept outside the repository. Its output
// holds counts, tokens and times, never a value or a file name; those go to a file beside the documents.
// A file with several documents has one row per document, in page order; the optional column pages is «1-2».

import (
	"bytes"
	"cmp"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

const (
	expectedFile = "expected.csv"
	fieldCount   = 10 // the columns after file and group
	firstAmount  = 6  // net, vat, total among them
)

var (
	header = []string{"file", "group", "kind", "number", "document_date", "counterparty", "subject", "due_text", "net", "vat", "total", "amounts_issue"}
	groups = []string{"text", "scan", "photo"}
)

type expected struct {
	line             int
	file, group      string
	mediaType        string
	data             []byte
	fields           [fieldCount]string // in the form of values()
	printedForDetail [fieldCount]string
	pages            string // «1-2», "" when not expected
}

// values is a proposal in the comparable form: "" is not proposed, sums are in kopiyky.
func values(p domain.ReadingProposal) [fieldCount]string {
	text := func(v *string) string {
		if v == nil {
			return ""
		}
		return *v
	}
	amount := func(v *int64) string {
		if v == nil {
			return ""
		}
		return strconv.FormatInt(*v, 10)
	}
	date := ""
	if p.DocumentDate != nil {
		date = p.DocumentDate.Format(time.DateOnly)
	}
	return [fieldCount]string{text(p.Kind), text(p.Number), date, text(p.Counterparty), text(p.Subject), text(p.DueText),
		amount(p.NetKopiyky), amount(p.VATKopiyky), amount(p.TotalKopiyky), text(p.AmountsIssue)}
}

var quotes = strings.NewReplacer("«", `"`, "»", `"`, "“", `"`, "”", `"`, "„", `"`, "’", "'", "‘", "'", "ʼ", "'", "′", "'", "`", "'", "´", "'")

func normal(s string) string {
	return quotes.Replace(strings.ToLower(strings.Join(strings.Fields(s), " ")))
}

// loadExpected reads the whole table before anything is sent; a broken row is named by its line only.
func loadExpected(dir string) ([]expected, error) {
	raw, err := os.ReadFile(filepath.Join(dir, expectedFile))
	if err != nil {
		return nil, errors.New("expected.csv cannot be read")
	}
	raw = bytes.TrimPrefix(raw, []byte("\ufeff"))
	table := csv.NewReader(bytes.NewReader(raw))
	table.FieldsPerRecord = -1
	if first, _, _ := bytes.Cut(raw, []byte("\n")); bytes.Count(first, []byte(";")) > bytes.Count(first, []byte(",")) {
		table.Comma = ';'
	}
	head, err := table.Read()
	if err != nil || !slices.Equal(head, header) && !slices.Equal(head, append(slices.Clone(header), "pages")) {
		return nil, fmt.Errorf("line 1: the header must be %s", strings.Join(header, ","))
	}
	var rows []expected
	var broken []string
	for {
		record, err := table.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if parse, ok := errors.AsType[*csv.ParseError](err); ok {
			return nil, fmt.Errorf("line %d is broken", parse.StartLine)
		}
		if err != nil {
			return nil, errors.New("expected.csv cannot be read")
		}
		line, _ := table.FieldPos(0)
		row, ok := parseRow(dir, record)
		if !ok || len(record) != len(head) {
			broken = append(broken, strconv.Itoa(line))
			continue
		}
		row.line = line
		rows = append(rows, row)
	}
	if len(broken) > 0 {
		return nil, fmt.Errorf("broken rows at lines %s", strings.Join(broken, ", "))
	}
	if len(rows) == 0 {
		return nil, errors.New("expected.csv has no rows")
	}
	return rows, nil
}

func parseRow(dir string, record []string) (expected, bool) {
	var row expected
	if len(record) != len(header) && len(record) != len(header)+1 {
		return row, false
	}
	for i := range record {
		record[i] = strings.TrimSpace(record[i])
	}
	row.file, row.group = record[0], strings.ToLower(record[1])
	copy(row.printedForDetail[:], record[2:])
	if len(record) > len(header) {
		row.pages = record[len(header)]
		if row.pages != "" && !pageRange.MatchString(row.pages) {
			return row, false
		}
	}
	row.fields = row.printedForDetail
	if !slices.Contains(groups, row.group) || !filepath.IsLocal(row.file) {
		return row, false
	}
	if kind := row.fields[0]; kind != "" && !slices.Contains([]string{"estimate", "invoice", "contract", "act", "other"}, kind) {
		return row, false
	}
	if date := row.fields[2]; date != "" {
		if _, err := time.Parse(time.DateOnly, date); err != nil {
			return row, false
		}
	}
	issue := row.fields[fieldCount-1]
	if issue != "" && !slices.Contains([]string{domain.IssueSeveralTotals, domain.IssueOtherCurrency, domain.IssueUnreadable}, issue) {
		return row, false
	}
	for i := firstAmount; i < firstAmount+3; i++ {
		if row.fields[i] == "" {
			continue
		}
		kopiyky, ok := domain.ParsePrintedAmount(row.fields[i])
		if !ok || issue != "" {
			return row, false
		}
		row.fields[i] = strconv.FormatInt(kopiyky, 10)
	}
	data, err := os.ReadFile(filepath.Join(dir, row.file))
	if err != nil {
		return row, false
	}
	row.data, row.mediaType = data, http.DetectContentType(data)
	return row, slices.Contains([]string{"application/pdf", "image/png", "image/jpeg"}, row.mediaType)
}

var pageRange = regexp.MustCompile(`^[1-9]\d*-[1-9]\d*$`)

// byFile groups the rows of one file, in the order the files first appear.
func byFile(rows []expected) [][]expected {
	at := map[string]int{}
	var files [][]expected
	for _, row := range rows {
		i, ok := at[row.file]
		if !ok {
			i, files = len(files), append(files, nil)
			at[row.file] = i
		}
		files[i] = append(files[i], row)
	}
	return files
}

type counts struct{ right, empty, wrong, extra int }

type score struct {
	documents                       int
	files, wrongNumber              int
	pagesRight, pagesWrong          int
	fields                          [fieldCount]counts
	sumsRight, sumsEmpty, sumsWrong int
	sumsFailed                      int
	failures                        map[ports.ReadErrorClass]int
	inputTokens, outputTokens       int
	spent, slowest                  time.Duration
}

// add counts one document; it returns the verdict of each field, "" when there was nothing to compare. A failed
// reading says nothing about the sums, so it is counted apart from them.
func (s *score) add(want, got [fieldCount]string, failed bool) (verdicts [fieldCount]string) {
	s.documents++
	wrongSum, emptySum := false, false
	for i := range want {
		c := &s.fields[i]
		switch {
		case want[i] == "" && got[i] == "":
			continue
		case want[i] == "":
			c.extra, verdicts[i] = c.extra+1, "extra"
		case got[i] == "":
			c.empty, verdicts[i] = c.empty+1, "empty"
		case normal(want[i]) == normal(got[i]):
			c.right, verdicts[i] = c.right+1, "right"
		default:
			c.wrong, verdicts[i] = c.wrong+1, "wrong"
		}
		if i >= firstAmount && i < firstAmount+3 {
			wrongSum = wrongSum || verdicts[i] == "wrong" || verdicts[i] == "extra"
			emptySum = emptySum || verdicts[i] == "empty"
		}
	}
	// Each document once: a proposed sum that is not the expected one outweighs a missing one.
	switch {
	case failed:
		s.sumsFailed++
	case wrongSum:
		s.sumsWrong++
	case emptySum:
		s.sumsEmpty++
	default:
		s.sumsRight++
	}
	return verdicts
}

func (s *score) report(out *strings.Builder, name string) {
	fmt.Fprintf(out, "\n== %s: %d documents\n%-15s %6s %6s %6s %6s\n", name, s.documents, "field", "right", "empty", "wrong", "extra")
	for i, c := range s.fields {
		fmt.Fprintf(out, "%-15s %6d %6d %6d %6d\n", header[i+2], c.right, c.empty, c.wrong, c.extra)
	}
	fmt.Fprintf(out, "files with the wrong number of documents: %d\npages: right %d, wrong %d\n", s.wrongNumber, s.pagesRight, s.pagesWrong)
	fmt.Fprintf(out, "sums per document: right %d, left empty %d, CONFIDENTLY WRONG %d, failed %d\n", s.sumsRight, s.sumsEmpty, s.sumsWrong, s.sumsFailed)
	classes := make([]ports.ReadErrorClass, 0, len(s.failures))
	for class := range s.failures {
		classes = append(classes, class)
	}
	slices.Sort(classes)
	out.WriteString("failures:")
	if len(classes) == 0 {
		out.WriteString(" none")
	}
	for _, class := range classes {
		fmt.Fprintf(out, " %s=%d", class, s.failures[class])
	}
	var average time.Duration
	if s.files > 0 {
		average = s.spent / time.Duration(s.files)
	}
	fmt.Fprintf(out, "\ntokens: input %d, output %d\ntime: average %s, slowest %s\n",
		s.inputTokens, s.outputTokens, average.Round(time.Millisecond), s.slowest.Round(time.Millisecond))
}

// compare reads the documents of dir one after another. The report holds no value and no file name; the details,
// which hold both, are written into dir.
func compare(ctx context.Context, reader ports.DocumentReader, dir string) (string, error) {
	// Any checkout or worktree of spilno: documents must not end up in git.
	resolved, err := filepath.Abs(dir)
	if err == nil {
		resolved, err = filepath.EvalSymlinks(resolved)
	}
	if err != nil {
		return "", errors.New("the folder cannot be opened")
	}
	for at := resolved; ; at = filepath.Dir(at) {
		if _, err := os.Stat(filepath.Join(at, "services", "core", "go.mod")); err == nil {
			return "", errors.New("the folder is inside the repository; keep the documents outside it")
		}
		if at == filepath.Dir(at) {
			break
		}
	}
	rows, err := loadExpected(resolved)
	if err != nil {
		return "", err
	}

	total := &score{failures: map[ports.ReadErrorClass]int{}}
	byGroup := map[string]*score{}
	details := [][]string{{"line", "file", "group", "failure", "field", "verdict", "expected", "got"}}
	for _, documents := range byFile(rows) {
		row := documents[0]
		readCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
		began := time.Now()
		reading, err := reader.Read(readCtx, row.mediaType, row.data)
		spent := time.Since(began)
		cancel()

		var class ports.ReadErrorClass
		var parts []domain.ReadingPart
		if err != nil {
			class = ports.ReadProvider
			if failed, ok := errors.AsType[*ports.ReadError](err); ok {
				class = failed.Class
				reading.InputTokens, reading.OutputTokens = failed.InputTokens, failed.OutputTokens
			}
		} else if parts = domain.PartsOf(reading.Documents); len(parts) == 0 {
			class = ports.ReadUnreadable // as the app records it
		} else if len(parts) > domain.MaxDocumentsInFile {
			class, parts = ports.ReadMalformed, nil
		}
		domain.PlaceParts(parts, 0) // page order

		group := cmp.Or(byGroup[row.group], &score{failures: map[ports.ReadErrorClass]int{}})
		byGroup[row.group] = group
		wrongNumber := class == "" && len(parts) != len(documents)
		for _, s := range []*score{group, total} {
			s.files++
			if class != "" {
				s.failures[class]++
			}
			if wrongNumber {
				s.wrongNumber++
			}
			s.inputTokens += reading.InputTokens
			s.outputTokens += reading.OutputTokens
			s.spent += spent
			s.slowest = max(s.slowest, spent)
		}
		if wrongNumber {
			details = append(details, []string{strconv.Itoa(row.line), row.file, row.group, "", "documents", "wrong",
				strconv.Itoa(len(documents)), strconv.Itoa(len(parts))})
			continue
		}
		for n, want := range documents {
			var part domain.ReadingPart
			if n < len(parts) {
				part = parts[n]
			}
			got := values(part.ReadingProposal)
			var verdicts [fieldCount]string
			for _, s := range []*score{group, total} {
				verdicts = s.add(want.fields, got, class != "")
			}
			if want.pages != "" && class == "" {
				pages, verdict := fmt.Sprintf("%d-%d", part.FirstPage, part.LastPage), "right"
				for _, s := range []*score{group, total} {
					if pages == want.pages {
						s.pagesRight++
					} else {
						s.pagesWrong++
						verdict = "wrong"
					}
				}
				details = append(details, []string{strconv.Itoa(want.line), want.file, want.group, "", "pages", verdict, want.pages, pages})
			}
			for i, verdict := range verdicts {
				if verdict != "" || class != "" && i == 0 {
					details = append(details, []string{strconv.Itoa(want.line), want.file, want.group, string(class), header[i+2], verdict, want.printedForDetail[i], got[i]})
				}
			}
		}
	}

	var out strings.Builder
	fmt.Fprintf(&out, "model %s (sums in the details file are in kopiyky under «got»)", reader.Model())
	for _, name := range groups {
		if s := byGroup[name]; s != nil {
			s.report(&out, name)
		}
	}
	total.report(&out, "total")

	name := fmt.Sprintf("result-%s-%s.csv", regexp.MustCompile(`[^A-Za-z0-9._-]`).ReplaceAllString(reader.Model(), "_"), time.Now().UTC().Format("20060102T150405.000Z"))
	file, err := os.OpenFile(filepath.Join(resolved, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return out.String(), errors.New("the details file cannot be created")
	}
	err = csv.NewWriter(file).WriteAll(details)
	if err := errors.Join(err, file.Close()); err != nil {
		return out.String(), errors.New("the details file cannot be written")
	}
	return out.String(), nil
}

// TestCompareWithExpected costs money: it runs only when asked for with SPILNO_EVAL_DIR.
func TestCompareWithExpected(t *testing.T) {
	dir := os.Getenv("SPILNO_EVAL_DIR")
	if dir == "" {
		t.Skip("SPILNO_EVAL_DIR is not set")
	}
	key := os.Getenv("GEMINI_API_KEY")
	if key == "" {
		t.Fatal("SPILNO_EVAL_DIR is set and GEMINI_API_KEY is not")
	}
	reader, err := New(Config{APIKey: key, Model: cmp.Or(os.Getenv("GEMINI_MODEL"), "gemini-3.8-flash")})
	if err != nil {
		t.Fatal(err)
	}
	report, err := compare(context.Background(), reader, dir)
	if report != "" {
		t.Log(report)
	}
	if err != nil {
		t.Fatal(err)
	}
}

type stubReader map[string]struct {
	reading ports.Reading
	err     error
}

func (s stubReader) Read(_ context.Context, _ string, data []byte) (ports.Reading, error) {
	_, key, _ := strings.Cut(string(data), "\n")
	return s[key].reading, s[key].err
}

func (stubReader) ReadSignedCopy(context.Context, string, []byte) (ports.SignedCopyReading, error) {
	return ports.SignedCopyReading{}, nil
}

func (stubReader) Model() string { return "stub-model" }

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// line returns the first line of the section of report that starts with prefix.
func line(report, section, prefix string) string {
	_, rest, _ := strings.Cut(report, "== "+section+":")
	for _, l := range strings.Split(rest, "\n") {
		if strings.HasPrefix(l, prefix) {
			return strings.Join(strings.Fields(l), " ")
		}
	}
	return ""
}

func TestCompare(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"right", "wrongsum", "extrasum", "blank", "failed", "failednosum"} {
		write(t, dir, "secret-"+name+".pdf", "%PDF-1.7\n"+name)
	}
	// As Excel saves it: a BOM and semicolons.
	write(t, dir, expectedFile, "\ufeff"+strings.Join(header, ";")+"\n"+
		"secret-right.pdf;text;invoice;A-77;2026-12-01;ТОВ «Зразок»;Ремонт   даху;;;;51 300,00;\n"+
		"secret-wrongsum.pdf;text;;;;;;;;;100,00;\n"+
		"secret-extrasum.pdf;scan;;B-1;;;;;;;;several_totals\n"+
		"secret-blank.pdf;scan;;;;;;;;;7 000,00;\n"+
		"secret-failed.pdf;photo;;C-9;;;;;;;5,00;\n"+
		"secret-failednosum.pdf;photo;;;;;;;;;;\n")
	printed := func(d domain.PrintedDocument) ports.Reading {
		return ports.Reading{Documents: []domain.FoundDocument{{Printed: d}}, InputTokens: 10, OutputTokens: 1}
	}
	reader := stubReader{
		"right":    {reading: printed(domain.PrintedDocument{Kind: "invoice", Number: "a-77", DocumentDate: "2026-12-01", Counterparty: `тов "ЗРАЗОК"`, Subject: "Ремонт даху", DueText: "Invented term", Total: "51300.00"})},
		"wrongsum": {reading: printed(domain.PrintedDocument{Total: "999,00"})},
		"extrasum": {reading: printed(domain.PrintedDocument{Number: "B-2", Total: "888,00"})},
		"blank":    {reading: printed(domain.PrintedDocument{Kind: "act"})},
		"failed":   {err: &ports.ReadError{Class: ports.ReadLimit, InputTokens: 3, OutputTokens: 2}},
		// Nothing is expected of its sums, and it still is not "sums right".
		"failednosum": {err: &ports.ReadError{Class: ports.ReadTimeout}},
	}

	report, err := compare(context.Background(), reader, dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ section, prefix, want string }{
		{"total", "sums", "sums per document: right 1, left empty 1, CONFIDENTLY WRONG 2, failed 2"},
		{"total", "number", "number 1 1 1 0"},
		{"total", "due_text", "due_text 0 0 0 1"},
		{"total", "total", "total 1 2 1 1"},
		{"total", "amounts_issue", "amounts_issue 0 1 0 0"},
		{"total", "failures", "failures: limit=1 timeout=1"},
		{"total", "tokens", "tokens: input 43, output 6"},
		{"text", "sums", "sums per document: right 1, left empty 0, CONFIDENTLY WRONG 1, failed 0"},
		{"photo", "sums", "sums per document: right 0, left empty 0, CONFIDENTLY WRONG 0, failed 2"},
	} {
		if got := line(report, tc.section, tc.prefix); got != tc.want {
			t.Errorf("%s %s = %q, want %q", tc.section, tc.prefix, got, tc.want)
		}
	}
	for _, secret := range []string{"secret", "Зразок", "ЗРАЗОК", "A-77", "a-77", "B-2", "даху", "Invented", "51300", "51 300", "999", "888", "5130000", "99900"} {
		if strings.Contains(report, secret) {
			t.Errorf("the output shows %q:\n%s", secret, report)
		}
	}

	results, err := filepath.Glob(filepath.Join(dir, "result-stub-model-*.csv"))
	if err != nil || len(results) != 1 {
		t.Fatalf("results = %v, %v", results, err)
	}
	info, err := os.Stat(results[0])
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("mode %v, %v", info.Mode(), err)
	}
	details, err := os.ReadFile(results[0])
	if err != nil || !strings.Contains(string(details), "secret-wrongsum.pdf") || !strings.Contains(string(details), "99900") {
		t.Errorf("details = %s, %v", details, err)
	}
}

// A file with several documents is compared document by document, or counted apart when their number is wrong.
func TestCompareSeveralDocuments(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"two", "merged"} {
		write(t, dir, "secret-"+name+".pdf", "%PDF-1.7\n"+name)
	}
	write(t, dir, expectedFile, strings.Join(header, ",")+",pages\n"+
		"secret-two.pdf,text,invoice,A-1,,,,,,,,,1-1\n"+
		"secret-two.pdf,text,estimate,B-2,,,,,,,,,2-3\n"+
		"secret-merged.pdf,scan,invoice,C-3,,,,,,,,,1-1\n"+
		"secret-merged.pdf,scan,estimate,D-4,,,,,,,,,2-2\n")
	reader := stubReader{
		// Out of page order, and the estimate's pages are not the expected ones.
		"two": {reading: ports.Reading{Documents: []domain.FoundDocument{
			{FirstPage: 2, LastPage: 2, Printed: domain.PrintedDocument{Kind: "estimate", Number: "B-2"}},
			{FirstPage: 1, LastPage: 1, Printed: domain.PrintedDocument{Kind: "invoice", Number: "A-1"}},
		}}},
		"merged": {reading: ports.Reading{Documents: []domain.FoundDocument{{FirstPage: 1, LastPage: 2, Printed: domain.PrintedDocument{Number: "C-3"}}}}},
	}
	report, err := compare(context.Background(), reader, dir)
	if err != nil {
		t.Fatal(err)
	}
	for prefix, want := range map[string]string{
		"number": "number 2 0 0 0",
		"files":  "files with the wrong number of documents: 1",
		"pages":  "pages: right 1, wrong 1",
	} {
		if got := line(report, "total", prefix); got != want {
			t.Errorf("%s = %q, want %q\n%s", prefix, got, want, report)
		}
	}
}

func TestCompareRefusesBrokenRowsByLineNumber(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "secret-a.pdf", "%PDF-1.7\n")
	write(t, dir, expectedFile, strings.Join(header, ",")+"\n"+
		"secret-a.pdf,text,,,,,,,,,SECRET-sum,\n"+
		"secret-missing.pdf,text,,,,,,,,,,\n"+
		"secret-a.pdf,text,,,,,,,,,\"1,00\",unreadable\n"+
		"secret-a.pdf,text,,,,,,,,,,\n")
	_, err := compare(context.Background(), stubReader{}, dir)
	if err == nil || err.Error() != "broken rows at lines 2, 3, 4" {
		t.Errorf("error = %v", err)
	}
}

func TestCompareRefusesAFolderInTheRepository(t *testing.T) {
	if _, err := compare(context.Background(), stubReader{}, "testdata"); err == nil || !strings.Contains(err.Error(), "inside the repository") {
		t.Errorf("error = %v", err)
	}
}

// The committed template stays readable.
func TestExampleExpectedCSV(t *testing.T) {
	dir := t.TempDir()
	example, err := os.ReadFile("testdata/expected.example.csv")
	if err != nil {
		t.Fatal(err)
	}
	write(t, dir, expectedFile, string(example))
	write(t, dir, "estimate-1.pdf", "%PDF-1.7\n")
	write(t, dir, "invoice-2.png", "\x89PNG\r\n\x1a\n")
	write(t, dir, "contract-3.jpg", "\xff\xd8\xff")
	write(t, dir, "two-documents-4.pdf", "%PDF-1.7\n")
	rows, err := loadExpected(dir)
	if err != nil || len(rows) != 5 || len(byFile(rows)) != 4 {
		t.Errorf("%d rows, %v", len(rows), err)
	}
}
