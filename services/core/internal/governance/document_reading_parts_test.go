package governance_test

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/db"
)

// A file with several documents (board-protocol T47: AC-78, ADR-0022), against the fake reader.

type partJSON struct {
	First   int     `json:"first_page"`
	Last    int     `json:"last_page"`
	Kind    *string `json:"kind"`
	Number  *string `json:"number"`
	Code    *string `json:"counterparty_code"`
	Date    *string `json:"document_date"`
	Subject *string `json:"subject"`
	DueText *string `json:"due_text"`
	Net     *int64  `json:"net_kopiyky"`
	VAT     *int64  `json:"vat_kopiyky"`
	Total   *int64  `json:"total_kopiyky"`
}

type partedDoc struct {
	Reading struct {
		readingJSON
		PageCount *int       `json:"page_count"`
		Parts     []partJSON `json:"parts"`
	} `json:"reading"`
}

// pdfOf is a readable PDF of n empty pages that the fake reads by the scenario.
func pdfOf(n int, scenario string) []byte {
	var out bytes.Buffer
	out.WriteString("%PDF-1.7\n%spilno-fake:" + scenario + "\n")
	offsets := []int{}
	object := func(body string) {
		offsets = append(offsets, out.Len())
		fmt.Fprintf(&out, "%d 0 obj\n%s\nendobj\n", len(offsets), body)
	}
	kids := ""
	for i := range n {
		kids += fmt.Sprintf("%d 0 R ", i+3)
	}
	object("<< /Type /Catalog /Pages 2 0 R >>")
	object(fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", kids, n))
	for range n {
		object("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 200 200] >>")
	}
	xref := out.Len()
	fmt.Fprintf(&out, "xref\n0 %d\n0000000000 65535 f \n", len(offsets)+1)
	for _, at := range offsets {
		fmt.Fprintf(&out, "%010d 00000 n \n", at)
	}
	fmt.Fprintf(&out, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xref)
	return out.Bytes()
}

func (e *caseEnv) libPDF(t *testing.T, name string, data []byte) string {
	t.Helper()
	return libOK(t, e.libUpload(t, "head", e.a, name, data, ""), http.StatusCreated).ID
}

func readParts(t *testing.T, got caseResp) partedDoc {
	t.Helper()
	readOK(t, got)
	return decodeCase[partedDoc](t, got)
}

// AC-78: two documents are offered apart, the reading proposes nothing to the card, and the pages are counted.
func TestReadingSeveralDocuments(t *testing.T) {
	e := newLibEnv(t)
	id := e.libPDF(t, "two.pdf", pdfOf(2, "two_documents"))
	read := readParts(t, e.read(t, id))
	r := read.Reading
	if r.PageCount == nil || *r.PageCount != 2 || len(r.Parts) != 2 || !r.Unsaved {
		t.Fatalf("reading = %+v, want two parts of two pages", r)
	}
	if r.Kind != nil || r.Number != nil || r.Date != nil || r.Counterparty != nil || r.Net != nil || r.VAT != nil || r.Total != nil || r.Issue != nil {
		t.Errorf("the reading's own values = %+v, want none", r.readingJSON)
	}
	first, second := r.Parts[0], r.Parts[1]
	if first.First != 1 || first.Last != 1 || *first.Kind != "invoice" || *first.Number != "7/26" || *first.Date != "2026-12-01" ||
		*first.Net != 1000000 || *first.VAT != 200000 || *first.Total != 1200000 || first.DueText != nil {
		t.Errorf("first part = %+v", first)
	}
	if second.First != 2 || second.Last != 2 || *second.Kind != "estimate" || *second.Number != "15" || *second.Total != 600000 || *second.DueText != "10 днів" {
		t.Errorf("second part = %+v", second)
	}
	// Kept: the next GET says the same.
	if again := readParts(t, e.json(t, "head", "GET", libBase(e.a)+"/"+id, "")); libMarshal(t, again) != libMarshal(t, read) {
		t.Errorf("GET = %s", libMarshal(t, again))
	}
	wantProblem(t, "a card from a reading of several documents", e.libSave(t, id, 0, map[string]any{"reading_id": r.ID}), 422, "", "/reading_id")
	libOK(t, e.libSave(t, id, 0, map[string]any{"number": "by hand"}), http.StatusOK)

	// Another association sees neither the document nor, under its policy, a single part.
	wantProblem(t, "B's голова", e.json(t, "bhead", "GET", libBase(e.b)+"/"+id, ""), 404, "")
	e.seed(t, uuid.MustParse(e.b), func(ctx context.Context, tx db.DBTX) {
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM document_reading_parts`).Scan(&n); err != nil || n != 0 {
			t.Errorf("B reads %d parts (%v)", n, err)
		}
	})

	// Deleting a document takes its parts.
	wantDeleted(t, e.libDelete(t, id))
	if n := e.count(t, e.a, "document_reading_parts"); n != 0 {
		t.Errorf("%d parts left", n)
	}
	c := e.mustCreate(t, "head", e.a, caseTitle1)
	inCase := decodeCase[caseDoc](t, e.upload(t, "head", e.a, c.ID, "k.pdf", "application/pdf", pdfOf(2, "two_documents"), nil)).ID
	readParts(t, e.read(t, inCase))
	if got := e.json(t, "head", "DELETE", caseBase(e.a)+"/"+c.ID, ""); got.status != http.StatusNoContent {
		t.Fatalf("delete the справа = %d %s", got.status, got.body)
	}
	if n := e.count(t, e.a, "document_reading_parts"); n != 0 {
		t.Errorf("%d parts of the справа left", n)
	}
}

// AC-78, AC-80: what cannot be counted is still offered; one document left is an ordinary reading.
func TestReadingSeveralDocumentsEdges(t *testing.T) {
	e := newLibEnv(t)
	for name, data := range map[string][]byte{
		"photo":     append(bytes.Clone(casePNG), "spilno-fake:two_documents"...),
		"not a PDF": append(bytes.Clone(casePDF), "spilno-fake:two_documents"...),
	} {
		r := readParts(t, e.read(t, e.libPDF(t, "scan", data))).Reading
		if r.PageCount != nil || len(r.Parts) != 2 || r.Parts[1].First != 2 || r.Parts[1].Last != 2 {
			t.Errorf("%s: reading = %+v, want two parts and no page count", name, r)
		}
	}
	for scenario, pages := range map[string][2]int{"two_on_one_page": {1, 1}, "two_documents": {1, 1}} {
		// A file of one page cannot hold a document on page 2: it becomes the whole file.
		r := readParts(t, e.read(t, e.libPDF(t, "one.pdf", pdfOf(1, scenario)))).Reading
		if len(r.Parts) != 2 || r.Parts[1].First != pages[0] || r.Parts[1].Last != pages[1] {
			t.Errorf("%s: parts = %+v", scenario, r.Parts)
		}
	}

	answers := func(n int, second domain.PrintedDocument) {
		e.reader.SetHook(func(_ context.Context, a ports.Reading) (ports.Reading, error) {
			one := a.Documents[0]
			a.Documents = []domain.FoundDocument{one, {FirstPage: 2, LastPage: 2, Printed: second}}
			for range n - 2 {
				a.Documents = append(a.Documents, one)
			}
			return a, nil
		})
	}
	id := e.libPDF(t, "a.pdf", pdfOf(2, ""))
	answers(2, domain.PrintedDocument{Kind: "other"})
	r := readParts(t, e.read(t, id)).Reading
	if len(r.Parts) != 0 || r.Parts == nil || r.PageCount != nil || r.Number == nil || *r.Number != "14" {
		t.Errorf("one document something was read of = %+v, want an ordinary reading", r)
	}
	answers(domain.MaxDocumentsInFile, domain.PrintedDocument{Number: "2"})
	if r := readParts(t, e.read(t, id)).Reading; len(r.Parts) != domain.MaxDocumentsInFile {
		t.Errorf("%d parts, want %d", len(r.Parts), domain.MaxDocumentsInFile)
	}
	answers(domain.MaxDocumentsInFile+1, domain.PrintedDocument{Number: "2"})
	wantProblem(t, "too many documents", e.read(t, id), 503, "governance.reading_unavailable")
	e.reader.SetHook(func(_ context.Context, a ports.Reading) (ports.Reading, error) {
		a.Documents = nil
		return a, nil
	})
	wantProblem(t, "no documents", e.read(t, id), 422, "governance.document_unreadable")
}
