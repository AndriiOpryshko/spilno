package main

import (
	"strings"
	"testing"

	"github.com/AndriiOpryshko/spilno/services/core/internal/platform/config"
)

func TestDocumentReader(t *testing.T) {
	const key = "test-key-SECRET"
	for name, tc := range map[string]struct {
		cfg    config.Config
		model  string // of the reader; "" means none
		failed bool
	}{
		"nothing":            {cfg: config.Config{GeminiModel: "gemini-x"}},
		"a key":              {cfg: config.Config{GeminiAPIKey: key, GeminiModel: "gemini-x"}, model: "gemini-x"},
		"development":        {cfg: config.Config{DevReader: true}, model: "spilno-fake"},
		"both":               {cfg: config.Config{DevReader: true, GeminiAPIKey: key, GeminiModel: "gemini-x"}, failed: true},
		"a model too long":   {cfg: config.Config{GeminiAPIKey: key, GeminiModel: strings.Repeat("m", 101)}, failed: true},
		"the longest stored": {cfg: config.Config{GeminiAPIKey: key, GeminiModel: strings.Repeat("m", 100)}, model: strings.Repeat("m", 100)},
	} {
		t.Run(name, func(t *testing.T) {
			reader, err := documentReader(tc.cfg)
			if (err != nil) != tc.failed {
				t.Fatalf("error = %v, want failed %v", err, tc.failed)
			}
			if err != nil && strings.Contains(err.Error(), key) {
				t.Error("the error shows the key")
			}
			model := ""
			if reader != nil {
				model = reader.Model()
			}
			if model != tc.model {
				t.Errorf("model = %q, want %q", model, tc.model)
			}
		})
	}
}
