package config

import "testing"

func TestGeminiConfig(t *testing.T) {
	t.Setenv("GEMINI_API_KEY", "")
	t.Setenv("GEMINI_MODEL", "") // compose passes an unset model as an empty one
	t.Setenv("SPILNO_DEV_READER", "")
	if c := Load(); c.GeminiAPIKey != "" || c.GeminiModel != "gemini-3.5-flash-lite" || c.DevReader {
		t.Errorf("defaults: model %q, dev reader %v", c.GeminiModel, c.DevReader)
	}
	t.Setenv("GEMINI_API_KEY", "k")
	t.Setenv("GEMINI_MODEL", "gemini-x")
	t.Setenv("SPILNO_DEV_READER", "true")
	if c := Load(); c.GeminiAPIKey != "k" || c.GeminiModel != "gemini-x" || !c.DevReader {
		t.Errorf("set: model %q, dev reader %v", c.GeminiModel, c.DevReader)
	}
}
