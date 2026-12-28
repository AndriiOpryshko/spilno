package gemini

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

// AC-142: the request carries the file and the instruction, and nothing of what is expected.
func TestReadSignedCopy(t *testing.T) {
	p := newProvider(t, candidate(t, `{"number":"14","meeting_date":"2026-11-05","association_code":null,"items":["Різне"],"draft_mark":false,"signatures":null}`, "STOP"))
	data := []byte("invented scan")
	got, err := newReader(t, p.URL).ReadSignedCopy(context.Background(), "image/png", data)
	if err != nil {
		t.Fatal(err)
	}
	no := false
	want := ports.SignedCopyReading{InputTokens: 500, OutputTokens: 25, Scanned: domain.ScannedCopy{
		Number: "14", MeetingDate: "2026-11-05", Items: []string{"Різне"}, DraftMark: &no,
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("reading = %+v", got)
	}
	var b body
	if err := json.Unmarshal([]byte(p.calls()[0].body), &b); err != nil {
		t.Fatal(err)
	}
	if len(b.Contents) != 1 || len(b.Contents[0].Parts) != 1 || len(b.Contents[0].Parts[0]) != 1 ||
		!strings.Contains(string(b.Contents[0].Parts[0]["inlineData"]), base64.StdEncoding.EncodeToString(data)) ||
		len(b.SystemInstruction.Parts) != 1 || b.SystemInstruction.Parts[0].Text != signedCopyInstruction {
		t.Errorf("the request is not the file and the instruction alone: %s", p.calls()[0].body)
	}
}

func TestReadSignedCopyFailures(t *testing.T) {
	for name, c := range map[string]struct {
		reply reply
		class ports.ReadErrorClass
	}{
		"not JSON": {candidate(t, "sorry", "STOP"), ports.ReadMalformed},
		"blocked":  {candidate(t, "{}", "SAFETY"), ports.ReadBlocked},
		"cut":      {candidate(t, "{", "MAX_TOKENS"), ports.ReadMalformed},
		"limit":    {reply{http.StatusTooManyRequests, `{"error":{"code":429}}`}, ports.ReadLimit},
		"refused":  {reply{http.StatusForbidden, `{"error":{"code":403}}`}, ports.ReadRefused},
	} {
		p := newProvider(t, c.reply)
		_, err := newReader(t, p.URL).ReadSignedCopy(context.Background(), "application/pdf", []byte("x"))
		if got := failure(t, err); got.Class != c.class {
			t.Errorf("%s: class %s, want %s", name, got.Class, c.class)
		}
	}
}
