package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestLegacyModelID(t *testing.T) {
	dir := t.TempDir()
	cases := map[string]string{
		`{"whisper_model_path":"C:\\Users\\Admin\\Desktop\\Auto-Sub\\whisper\\ggml-large-v3.bin"}`: "large-v3",
		`{"whisper_model_path":"ggml-base.bin"}`:                                                   "base",
		`{"whisper_model_path":""}`:                                                                "",
		`{"whisper_model_path":"D:\\models\\custom.gguf"}`:                                         "",
	}
	for body, want := range cases {
		p := filepath.Join(dir, "c.json")
		os.WriteFile(p, []byte(body), 0644)
		if got := legacyModelID(p); got != want {
			t.Errorf("%s: got %q, want %q", body, got, want)
		}
	}
}

func TestToolPathsAreNotSaved(t *testing.T) {
	cfg := defaults()
	cfg.FFmpegPath = `C:\x\ffmpeg.exe`
	p := filepath.Join(t.TempDir(), "c.json")
	data, _ := json.Marshal(cfg)
	os.WriteFile(p, data, 0644)
	got, err := readFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if got.FFmpegPath != "" {
		t.Fatal("đường dẫn công cụ không được lưu vào config.json")
	}
}

// Config cũ chưa có translate_engine: đã điền LLM Proxy thì giữ "api", chưa thì dịch trên máy
func TestTranslateEngineDefault(t *testing.T) {
	cases := map[string]string{
		`{"llm_base_url":"http://127.0.0.1:20128/v1"}`:              "api",
		`{"llm_base_url":""}`:                                       "local",
		`{"llm_base_url":"http://x/v1","translate_engine":"local"}`: "local",
		`{"translate_engine":"api"}`:                                "api",
	}
	dir := t.TempDir()
	for body, want := range cases {
		p := filepath.Join(dir, "c.json")
		os.WriteFile(p, []byte(body), 0644)
		got, err := readFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if got.TranslateEngine != want {
			t.Errorf("%s: got %q, want %q", body, got.TranslateEngine, want)
		}
	}
	if defaults().TranslateEngine != "local" {
		t.Error("cài mới phải mặc định dịch trên máy")
	}
}
