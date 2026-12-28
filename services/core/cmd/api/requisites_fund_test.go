package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"maps"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Synthetic: zeros as the account, with the check number computed for them.
const (
	testIBAN       = "UA983000000000000000000000001"
	testIBANSpaced = "ua98 3000 0000 0000 0000 0000 0000 1"
)

// board opens an installation with a голова and a ревізор; the admin is off the board.
func board(t *testing.T) (e *installation, head, admin, auditor *http.Cookie) {
	t.Helper()
	e = newInstallation(t, false)
	admin, _ = e.signIn("")
	e.add(admin, "head@example.test", "head", "")
	e.add(admin, "auditor@example.test", "auditor", "")
	head, _ = e.signIn("head@example.test")
	auditor, _ = e.signIn("auditor@example.test")
	return e, head, admin, auditor
}

// answer is a 200 answer of method as an object.
func (e *installation) answer(method, path string, cookie *http.Cookie, body any) map[string]any {
	e.t.Helper()
	var out map[string]any
	e.call(200, method, path, cookie, body, &out)
	return out
}

func wantValues(t *testing.T, got, want map[string]any) {
	t.Helper()
	g, _ := json.Marshal(got)
	w, _ := json.Marshal(want)
	if !bytes.Equal(g, w) {
		t.Errorf("answer = %s, want %s", g, w)
	}
}

func TestAssociationRequisites(t *testing.T) {
	e, head, admin, auditor := board(t)
	path := "/identity/associations/" + e.id + "/requisites"
	empty := map[string]any{"phone": nil, "email": nil, "iban": nil, "bank_name": nil}
	wantValues(t, e.answer("GET", path, auditor, nil), empty)

	saved := map[string]any{"phone": "+380000000001", "email": "osbb@example.test", "iban": testIBAN, "bank_name": "Test Bank"}
	in := map[string]any{"phone": "0 (00) 000-00-01", "email": " osbb@example.test ", "iban": testIBANSpaced, "bank_name": " Test Bank "}
	wantValues(t, e.answer("PUT", path, head, in), saved)
	wantValues(t, e.answer("GET", path, auditor, nil), saved)

	bad := map[string]any{"phone": "12", "email": "nobody", "iban": "UA00", "bank_name": strings.Repeat("x", 201)}
	e.refusedAs(422, "identity.application_invalid", "PUT", path, head, bad, "/phone", "/email", "/iban", "/bank_name")
	e.refusedAs(403, "identity.board_only", "PUT", path, auditor, in)
	e.refusedAs(401, "identity.session_required", "GET", path, nil, nil)
	wantValues(t, e.answer("GET", path, head, nil), saved)

	// The admin off the board replaces everything: what is left out or blank is cleared.
	wantValues(t, e.answer("PUT", path, admin, map[string]any{"phone": " ", "email": nil}), empty)
	wantValues(t, e.answer("GET", path, admin, nil), empty)
}

// upload adds a file to the library as cookie and returns the document's id.
func (e *installation) upload(cookie *http.Cookie, previous string) string {
	e.t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	if previous != "" {
		_ = w.WriteField("previous_version_id", previous)
	}
	part, err := w.CreatePart(textproto.MIMEHeader{
		"Content-Disposition": {`form-data; name="file"; filename="a.pdf"`}, "Content-Type": {"application/pdf"},
	})
	if err != nil {
		e.t.Fatal(err)
	}
	_, _ = part.Write([]byte("%PDF-1.4\n%%EOF\n"))
	_ = w.Close()
	req, err := http.NewRequest("POST", e.srv.URL+"/governance/associations/"+e.id+"/documents", &body)
	if err != nil {
		e.t.Fatal(err)
	}
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.AddCookie(cookie)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	var out struct{ ID string }
	if err := json.Unmarshal(b, &out); err != nil || resp.StatusCode != http.StatusCreated {
		e.t.Fatalf("upload = %d %s", resp.StatusCode, b)
	}
	return out.ID
}

type contractList struct {
	Items []struct {
		ID           string  `json:"id"`
		Counterparty string  `json:"counterparty"`
		AmountCents  int64   `json:"amount_cents"`
		Currency     string  `json:"currency"`
		SignedAt     string  `json:"signed_at"`
		EndsAt       *string `json:"ends_at"`
		AmountPeriod string  `json:"amount_period"`
	} `json:"items"`
}

func TestAssociationFund(t *testing.T) {
	e, head, admin, auditor := board(t)
	path := "/finance/associations/" + e.id + "/fund"
	contracts := func() (out contractList) {
		t.Helper()
		e.call(200, "GET", "/finance/associations/"+e.id+"/contracts", head, nil, &out)
		return out
	}
	empty := map[string]any{"has_managing_company": false, "company_manages_fund": false}
	for _, k := range []string{"name", "iban", "bank_name", "contribution_kopiyky", "service_fee_kopiyky", "agreement_signed_on",
		"managing_company_name", "managing_company_edrpou", "contract_document_id", "agreement_document_id", "contract_id"} {
		empty[k] = nil
	}
	// A contract of the register itself: the fund's saves leave it alone.
	e.call(201, "POST", "/finance/associations/"+e.id+"/contracts", head,
		map[string]any{"counterparty": "Test Counterparty", "amount_cents": 100, "currency": "UAH", "signed_at": "2026-01-01"}, nil)
	ordinary := contracts().Items[0]
	wantValues(t, e.answer("GET", path, auditor, nil), empty)
	wantValues(t, e.answer("PUT", path, head, fundInput(false, false, nil)), empty)
	e.refusedAs(422, "", "PUT", path, head, map[string]any{"company_manages_fund": false})
	e.refusedAs(422, "", "PUT", path, head, map[string]any{"has_managing_company": false})

	main := e.upload(head, "")
	addendum := e.upload(head, "")
	in := map[string]any{
		"has_managing_company": true, "company_manages_fund": true,
		"name": " Test fund ", "iban": testIBANSpaced, "bank_name": "Test Bank", "contribution_kopiyky": 500,
		"service_fee_kopiyky": 50000, "agreement_signed_on": "2026-01-01", "managing_company_name": "Test company",
		"managing_company_edrpou": "12345678", "contract_document_id": main, "agreement_document_id": addendum,
	}
	// The admin off the board links the documents, which they cannot upload.
	got := e.answer("PUT", path, admin, in)
	contractID, _ := got["contract_id"].(string)
	if contractID == "" || got["name"] != "Test fund" || got["iban"] != testIBAN || got["service_fee_kopiyky"] != float64(50000) ||
		got["agreement_signed_on"] != "2026-01-01" || got["contract_document_id"] != main || got["agreement_document_id"] != addendum {
		t.Fatalf("saved = %v", got)
	}
	wantValues(t, e.answer("GET", path, auditor, nil), got)
	list := contracts()
	// Newest first: the fee's contract, then the ordinary one.
	if len(list.Items) != 2 || list.Items[1] != ordinary || list.Items[0].ID != contractID || list.Items[0].Counterparty != "Test company" ||
		list.Items[0].AmountCents != 50000 || list.Items[0].Currency != "UAH" || list.Items[0].SignedAt != "2026-01-01" ||
		list.Items[0].AmountPeriod != "month" || list.Items[0].EndsAt != nil {
		t.Fatalf("contracts = %+v", list.Items)
	}

	// A linked document stays, by whichever version of its chain it is asked for.
	newer := e.upload(head, main)
	for _, id := range []string{main, newer, addendum} {
		e.refusedAs(409, "governance.document_in_use", "DELETE", "/governance/associations/"+e.id+"/documents/"+id, head, nil)
	}

	in["service_fee_kopiyky"], in["managing_company_name"], in["agreement_signed_on"] = 60000, "Other company", "2026-02-01"
	got = e.answer("PUT", path, head, in)
	if got["contract_id"] != contractID {
		t.Errorf("an edit changed the contract: %v, want %s", got["contract_id"], contractID)
	}
	// What PUT answers without reading back is what is stored.
	wantValues(t, e.answer("GET", path, auditor, nil), got)
	if list = contracts(); len(list.Items) != 2 || list.Items[1] != ordinary || list.Items[0].ID != contractID || list.Items[0].AmountCents != 60000 ||
		list.Items[0].Counterparty != "Other company" || list.Items[0].SignedAt != "2026-02-01" || list.Items[0].EndsAt != nil ||
		list.Items[0].Currency != "UAH" || list.Items[0].AmountPeriod != "month" {
		t.Errorf("contracts after the edit = %+v", list.Items)
	}

	bad := map[string]any{
		"has_managing_company": true, "company_manages_fund": true,
		"name": strings.Repeat("x", 201), "iban": "UA00", "bank_name": strings.Repeat("x", 201), "contribution_kopiyky": 0,
		"service_fee_kopiyky": -1, "managing_company_edrpou": "1", "contract_document_id": uuid.NewString(),
		"agreement_document_id": uuid.NewString(),
	}
	e.refusedAs(422, "", "PUT", path, head, bad, "/name", "/iban", "/bank_name", "/contribution_kopiyky", "/service_fee_kopiyky",
		"/agreement_signed_on", "/managing_company_name", "/managing_company_edrpou", "/contract_document_id", "/agreement_document_id")
	e.refusedAs(403, "identity.board_only", "PUT", path, auditor, in)
	e.refusedAs(401, "identity.session_required", "PUT", path, nil, in)
	wantValues(t, e.answer("GET", path, head, nil), got)

	// What the flags rule out is refused, and nothing changes.
	ruledOut := []string{"/agreement_document_id", "/agreement_signed_on", "/service_fee_kopiyky"}
	hidden := maps.Clone(in)
	hidden["company_manages_fund"] = false
	e.refusedAs(422, "", "PUT", path, head, hidden, ruledOut...)
	hidden["has_managing_company"] = false
	e.refusedAs(422, "", "PUT", path, head, hidden,
		append([]string{"/managing_company_name", "/managing_company_edrpou", "/contract_document_id"}, ruledOut...)...)
	e.refusedAs(422, "", "PUT", path, head, fundInput(false, true, nil), "/company_manages_fund")
	wantValues(t, e.answer("GET", path, head, nil), got)
	if list = contracts(); len(list.Items) != 2 {
		t.Errorf("contracts after the refusals = %+v", list.Items)
	}

	// The company no longer manages the fund: the fee's record goes and only the addendum is let go.
	unmanaged := maps.Clone(in)
	unmanaged["company_manages_fund"] = false
	for _, k := range []string{"agreement_document_id", "agreement_signed_on", "service_fee_kopiyky"} {
		delete(unmanaged, k)
	}
	got = e.answer("PUT", path, head, unmanaged)
	if got["company_manages_fund"] != false || got["contract_document_id"] != main || got["agreement_document_id"] != nil ||
		got["contract_id"] != nil || got["service_fee_kopiyky"] != nil {
		t.Errorf("not managed = %v", got)
	}
	wantValues(t, e.answer("GET", path, auditor, nil), got)
	if list = contracts(); len(list.Items) != 1 || list.Items[0] != ordinary {
		t.Errorf("contracts of a fund the company does not manage = %+v", list.Items)
	}
	e.refusedAs(409, "governance.document_in_use", "DELETE", "/governance/associations/"+e.id+"/documents/"+main, head, nil)
	e.call(204, "DELETE", "/governance/associations/"+e.id+"/documents/"+addendum, head, nil, nil)

	// No company: the fund's own values stay, the main contract is let go.
	alone := fundInput(false, false, map[string]any{"name": "Test fund", "iban": testIBAN, "bank_name": "Test Bank", "contribution_kopiyky": 500})
	got = e.answer("PUT", path, head, alone)
	if got["has_managing_company"] != false || got["name"] != "Test fund" || got["contribution_kopiyky"] != float64(500) ||
		got["managing_company_name"] != nil || got["contract_document_id"] != nil {
		t.Errorf("no company = %v", got)
	}
	wantValues(t, e.answer("GET", path, auditor, nil), got)
	e.call(204, "DELETE", "/governance/associations/"+e.id+"/documents/"+main, head, nil, nil)
}

// fundInput is values with the two flags every save carries.
func fundInput(company, manages bool, values map[string]any) map[string]any {
	in := map[string]any{"has_managing_company": company, "company_manages_fund": manages}
	maps.Copy(in, values)
	return in
}

// A contract registered without a period, as every one before the column, reads one_off.
func TestContractWithoutAPeriodIsOneOff(t *testing.T) {
	e, head, _, _ := board(t)
	path := "/finance/associations/" + e.id + "/contracts"
	body := map[string]any{"counterparty": "Test Counterparty", "amount_cents": 100, "currency": "UAH", "signed_at": "2026-01-01"}
	var got map[string]any
	e.call(201, "POST", path, head, body, &got)
	if got["amount_period"] != "one_off" {
		t.Errorf("created = %v", got)
	}
	body["amount_period"] = "month"
	e.call(201, "POST", path, head, body, &got)
	if got["amount_period"] != "month" {
		t.Errorf("monthly = %v", got)
	}
}

// Two saves at once of a fund that has no contract yet make one. The row is held, so both wait for it in the database.
func TestConcurrentFundSavesMakeOneContract(t *testing.T) {
	e, head, admin, _ := board(t)
	path := "/finance/associations/" + e.id + "/fund"
	fee := fundInput(true, true, map[string]any{"service_fee_kopiyky": 50000, "agreement_signed_on": "2026-01-01", "managing_company_name": "Test company"})
	for _, withRow := range []bool{false, true} {
		if withRow {
			e.answer("PUT", path, head, fundInput(false, false, map[string]any{"name": "Test fund"}))
		}
		holder, err := pgx.Connect(t.Context(), e.pool.Config().ConnString())
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = holder.Close(context.Background()) }()
		tx, err := holder.Begin(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := tx.Exec(t.Context(), "SELECT set_config('app.association_id', $1, true)", e.id); err != nil {
			t.Fatal(err)
		}
		// Without a row the table is locked against the first insert, with one the row itself.
		hold := "LOCK TABLE association_funds IN SHARE MODE"
		if withRow {
			hold = "SELECT 1 FROM association_funds FOR UPDATE"
		}
		if _, err := tx.Exec(t.Context(), hold); err != nil {
			t.Fatal(err)
		}
		entries := len(e.history(head, "fund"))
		done := make(chan int, 2)
		for _, c := range []*http.Cookie{head, admin} {
			go func() {
				status := 0
				defer func() { done <- status }()
				resp, _ := e.do("PUT", path, c, fee)
				status = resp.StatusCode
			}()
		}
		deadline := time.Now().Add(20 * time.Second)
		for waiting := 0; waiting < 2; {
			// Not on the holder's transaction: its view of the activity is frozen at the first read.
			if err := e.pool.QueryRow(t.Context(), `SELECT count(*) FROM pg_stat_activity
				WHERE datname = current_database() AND wait_event_type = 'Lock'`).Scan(&waiting); err != nil {
				t.Fatal(err)
			}
			if time.Now().After(deadline) {
				t.Fatalf("%d saves wait on a lock, want 2", waiting)
			}
			time.Sleep(10 * time.Millisecond)
		}
		if err := tx.Commit(t.Context()); err != nil {
			t.Fatal(err)
		}
		for range 2 {
			if status := <-done; status != http.StatusOK {
				t.Errorf("save = %d, want 200", status)
			}
		}
		var list contractList
		e.call(200, "GET", "/finance/associations/"+e.id+"/contracts", head, nil, &list)
		if len(list.Items) != 1 {
			t.Fatalf("contracts (row first: %v) = %d, want 1", withRow, len(list.Items))
		}
		// The second save changes nothing, so it leaves no entry.
		if got := e.history(head, "fund"); len(got) != entries+1 {
			t.Errorf("fund entries (row first: %v) = %d, want %d: %v", withRow, len(got), entries+1, got)
		}
		e.answer("PUT", path, head, fundInput(false, false, nil))
	}
}
