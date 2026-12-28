// Package gemini is the ports.DocumentReader and ports.DecisionWriter on the Gemini API (ADR-0021, ADR-0023). It is the only importer of the SDK.
//
// No error of the SDK leaves this package, wrapped or logged: its constructor errors print the configuration with
// the key, and its request errors quote the request or the answer.
package gemini

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"slices"
	"strings"
	"time"

	"google.golang.org/genai"

	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/domain"
	"github.com/AndriiOpryshko/spilno/services/core/internal/governance/ports"
)

const (
	defaultBaseURL = "https://generativelanguage.googleapis.com/"
	apiVersion     = "v1beta"
	// maxOutputTokens guards the cost; an answer cut by it is malformed.
	maxOutputTokens = 16384
	// maxResponseBytes is far over an answer of maxOutputTokens: the SDK reads a body whole, however long.
	maxResponseBytes = 4 << 20
	defaultPause     = 2 * time.Second
	// minAttempt is the least time worth a second request.
	minAttempt = 10 * time.Second
)

// Config is everything the reader needs; nothing is taken from the environment.
type Config struct {
	APIKey, Model string
	BaseURL       string       // the Gemini API when empty
	HTTPClient    *http.Client // a client of its own when nil
	RetryPause    time.Duration
}

// Reader is safe for concurrent use.
type Reader struct {
	models *genai.Models
	model  string
	pause  time.Duration
}

var _ ports.DocumentReader = (*Reader)(nil)

// New builds a reader on the Gemini API.
func New(cfg Config) (*Reader, error) {
	// The SDK would take an empty key from the environment.
	if cfg.APIKey == "" {
		return nil, errors.New("gemini: no API key")
	}
	if cfg.Model == "" {
		return nil, errors.New("gemini: no model")
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultBaseURL
	}
	if cfg.HTTPClient == nil {
		// A redirect would carry the key header to another address.
		cfg.HTTPClient = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	bounded := *cfg.HTTPClient
	bounded.Transport = boundedTransport{cmp.Or(bounded.Transport, http.DefaultTransport)}
	cfg.HTTPClient = &bounded
	if cfg.RetryPause == 0 {
		cfg.RetryPause = defaultPause
	}
	client, err := genai.NewClient(context.Background(), &genai.ClientConfig{
		Backend:     genai.BackendGeminiAPI,
		APIKey:      cfg.APIKey,
		HTTPClient:  cfg.HTTPClient,
		HTTPOptions: genai.HTTPOptions{BaseURL: cfg.BaseURL, APIVersion: apiVersion},
	})
	if err != nil {
		return nil, errors.New("gemini: the client cannot be built")
	}
	return &Reader{models: client.Models, model: cfg.Model, pause: cfg.RetryPause}, nil
}

var errResponseTooLarge = errors.New("gemini: the response is too large")

// boundedTransport makes a response body fail past maxResponseBytes.
type boundedTransport struct{ next http.RoundTripper }

func (t boundedTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	response, err := t.next.RoundTrip(r)
	if err == nil {
		response.Body = &boundedBody{ReadCloser: response.Body, left: maxResponseBytes}
	}
	return response, err
}

type boundedBody struct {
	io.ReadCloser
	left int
}

func (b *boundedBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	if b.left -= n; b.left < 0 {
		return 0, errResponseTooLarge
	}
	return n, err
}

// Model is the name stored with a reading.
func (r *Reader) Model() string { return r.model }

// Read sends the file inline and returns what the model says is printed in it. Every failure is a *ports.ReadError.
func (r *Reader) Read(ctx context.Context, mediaType string, data []byte) (ports.Reading, error) {
	said, err := r.ask(ctx, []*genai.Part{genai.NewPartFromBytes(data, mediaType)}, instruction, schema(), maxOutputTokens, nil)
	if err != nil {
		return ports.Reading{}, err
	}
	return reading(said)
}

// said is the text of an answer and what it cost.
type said struct {
	text    string
	in, out int
}

func (s said) failed(class ports.ReadErrorClass) *ports.ReadError {
	return &ports.ReadError{Class: class, InputTokens: s.in, OutputTokens: s.out}
}

// ask sends the parts, once more after a passing failure, and returns the text of the answer.
func (r *Reader) ask(ctx context.Context, parts []*genai.Part, system string, answerSchema map[string]any, maxTokens int32, thinking *genai.ThinkingConfig) (said, error) {
	response, err := r.generate(ctx, parts, system, answerSchema, maxTokens, thinking)
	if retryable(err) && r.wait(ctx) {
		response, err = r.generate(ctx, parts, system, answerSchema, maxTokens, thinking)
	}
	if err != nil {
		return said{}, &ports.ReadError{Class: classify(ctx, err)}
	}
	return textOf(response)
}

// generate is one request: no RetryOptions and no continuation, so the SDK sends it once.
func (r *Reader) generate(ctx context.Context, parts []*genai.Part, system string, answerSchema map[string]any, maxTokens int32, thinking *genai.ThinkingConfig) (response *genai.GenerateContentResponse, err error) {
	// The SDK panics on a JSON answer of an unexpected shape.
	defer func() {
		if recover() != nil {
			response, err = nil, errors.New("gemini: an answer of an unexpected shape")
		}
	}()
	return r.models.GenerateContent(ctx, r.model,
		[]*genai.Content{genai.NewContentFromParts(parts, genai.RoleUser)},
		&genai.GenerateContentConfig{
			SystemInstruction:     &genai.Content{Parts: []*genai.Part{{Text: system}}},
			ResponseMIMEType:      "application/json",
			ResponseJsonSchema:    answerSchema,
			MaxOutputTokens:       maxTokens,
			AutomaticContinuation: new(false),
			ThinkingConfig:        thinking,
		})
}

func retryable(err error) bool {
	api, ok := errors.AsType[genai.APIError](err)
	return ok && classifyStatus(api) != ports.ReadTimeout &&
		slices.Contains([]int{http.StatusTooManyRequests, http.StatusInternalServerError, http.StatusServiceUnavailable}, api.Code)
}

// wait pauses before the second request; false when the time left is too short for one.
func (r *Reader) wait(ctx context.Context) bool {
	if deadline, ok := ctx.Deadline(); ok && time.Until(deadline) < r.pause+minAttempt {
		return false
	}
	select {
	case <-ctx.Done():
		return false
	case <-time.After(r.pause):
		return true
	}
}

func classify(ctx context.Context, err error) ports.ReadErrorClass {
	if ctx.Err() != nil {
		return ports.ReadTimeout
	}
	if api, ok := errors.AsType[genai.APIError](err); ok {
		return classifyStatus(api)
	}
	if timeout, ok := errors.AsType[net.Error](err); ok && timeout.Timeout() {
		return ports.ReadTimeout
	}
	// A *url.Error, the request that never got an answer, is a net.Error too. A JSON error is not one.
	if _, ok := errors.AsType[net.Error](err); ok || errors.Is(err, io.ErrUnexpectedEOF) {
		return ports.ReadNetwork
	}
	return ports.ReadMalformed
}

// shortcut: Google's wording is not a contract; a message not listed is a refused request, never a bad file.
var fileMessages = []string{"the document has no pages", "unable to process input image"}

func classifyStatus(api genai.APIError) ports.ReadErrorClass {
	// The SDK sends our deadline as x-server-timeout, so Google ends a slow request a moment before our context does.
	if api.Code == http.StatusGatewayTimeout || api.Status == "DEADLINE_EXCEEDED" {
		return ports.ReadTimeout
	}
	switch api.Code {
	case http.StatusBadRequest:
		badKey := slices.ContainsFunc(api.Details, func(d map[string]any) bool { return d["reason"] == "API_KEY_INVALID" })
		if badKey || api.Status == "FAILED_PRECONDITION" {
			return ports.ReadRefused
		}
		// The message is compared here only: it may quote the request, so it is never logged or returned.
		message := strings.ToLower(api.Message)
		if slices.ContainsFunc(fileMessages, func(m string) bool { return strings.Contains(message, m) }) {
			return ports.ReadUnreadable
		}
		return ports.ReadRequest
	case http.StatusRequestEntityTooLarge:
		return ports.ReadUnreadable
	case http.StatusUnauthorized, http.StatusPaymentRequired, http.StatusForbidden, http.StatusNotFound:
		return ports.ReadRefused
	case http.StatusTooManyRequests:
		return ports.ReadLimit
	}
	return ports.ReadProvider
}

// textOf reads the response by hand: the SDK's Text() writes to the standard logger.
func textOf(response *genai.GenerateContentResponse) (said, error) {
	var out said
	if usage := response.UsageMetadata; usage != nil {
		out.in = int(usage.PromptTokenCount)
		out.out = int(usage.CandidatesTokenCount) + int(usage.ThoughtsTokenCount)
	}
	failed := func(class ports.ReadErrorClass) (said, error) { return said{}, out.failed(class) }
	if feedback := response.PromptFeedback; feedback != nil && feedback.BlockReason != "" {
		return failed(ports.ReadBlocked)
	}
	if len(response.Candidates) == 0 || response.Candidates[0] == nil {
		return failed(ports.ReadMalformed)
	}
	candidate := response.Candidates[0]
	switch candidate.FinishReason {
	case genai.FinishReasonStop:
	case genai.FinishReasonSafety, genai.FinishReasonRecitation, genai.FinishReasonBlocklist,
		genai.FinishReasonProhibitedContent, genai.FinishReasonSPII, genai.FinishReasonImageSafety,
		genai.FinishReasonImageProhibitedContent, genai.FinishReasonImageRecitation, genai.FinishReasonModelArmor:
		return failed(ports.ReadBlocked)
	default:
		return failed(ports.ReadMalformed)
	}
	var text strings.Builder
	if candidate.Content != nil {
		for _, part := range candidate.Content.Parts {
			if part != nil && !part.Thought {
				text.WriteString(part.Text)
			}
		}
	}
	out.text = text.String()
	return out, nil
}

// reading is what a reading's answer says.
func reading(answer said) (ports.Reading, error) {
	out := ports.Reading{InputTokens: answer.in, OutputTokens: answer.out}
	// null leaves a string empty and a page 0, which mean absent.
	type printed struct {
		Kind             string `json:"kind"`
		Number           string `json:"number"`
		DocumentDate     string `json:"document_date"`
		Counterparty     string `json:"counterparty"`
		CounterpartyCode string `json:"counterparty_code"`
		Subject          string `json:"subject"`
		DueText          string `json:"due_text"`
		Net              string `json:"net"`
		VAT              string `json:"vat"`
		Total            string `json:"total"`
		Currency         string `json:"currency"`
		AmountsIssue     string `json:"amounts_issue"`
	}
	var answered struct {
		Documents []struct {
			printed
			FirstPage int `json:"first_page"`
			LastPage  int `json:"last_page"`
		} `json:"documents"`
	}
	if err := json.Unmarshal([]byte(answer.text), &answered); err != nil {
		return ports.Reading{}, answer.failed(ports.ReadMalformed)
	}
	for _, d := range answered.Documents {
		out.Documents = append(out.Documents, domain.FoundDocument{
			FirstPage: d.FirstPage, LastPage: d.LastPage, Printed: domain.PrintedDocument(d.printed),
		})
	}
	return out, nil
}
