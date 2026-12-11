package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// CustomStyle là phong cách dịch do người dùng tự tạo trong Cài đặt
type CustomStyle struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Desc   string `json:"desc"`
	Prompt string `json:"prompt"`
}

// AppConfig holds all the settings for the application
type AppConfig struct {
	// LLM Proxy Settings (for 9router/OpenClaw/LM Studio)
	LLMBaseURL string `json:"llm_base_url"`
	LLMModel   string `json:"llm_model"`
	LLMAPIKey  string `json:"llm_api_key"`

	// Cách dịch: "local" (model chạy trên máy bằng llama.cpp, miễn phí) | "api" (LLM Proxy ở trên)
	TranslateEngine string `json:"translate_engine"`
	LocalLLMModel   string `json:"local_llm_model"` // ID model dịch trên máy (package resources), trống = app tự chọn theo máy

	// Đường dẫn công cụ: không lưu vào file, app tự điền lúc chạy
	// từ các công cụ đã tải trong thư mục dữ liệu (xem package resources).
	WhisperPath      string `json:"-"`
	FFmpegPath       string `json:"-"`
	FFprobePath      string `json:"-"`
	WhisperModelPath string `json:"-"`

	// App Preferences
	TTSEngine    string `json:"tts_engine"`    // "edge" or "google"
	TTSVoice     string `json:"tts_voice"`     // e.g. "vi-VN-HoaiMyNeural"
	TTSRate      string `json:"tts_rate"`      // e.g. "+20%", "-10%"
	WhisperModel string `json:"whisper_model"` // ID model Whisper: tiny, base, small, medium, large-v3-turbo, large-v3

	// --- Phong cách dịch ---
	TranslationStyle string        `json:"translation_style"` // ID phong cách đang chọn
	CustomStyles     []CustomStyle `json:"custom_styles"`     // Phong cách người dùng tự tạo

	// --- Tinh chỉnh giọng đọc ---
	TTSPitch  string `json:"tts_pitch"`  // edge-tts --pitch, vd "+0Hz"
	TTSVolume string `json:"tts_volume"` // edge-tts --volume, vd "+0%"

	// --- Căn thời lượng ---
	TTSMaxSpeed      float64 `json:"tts_max_speed"`      // Tốc độ tua tối đa khi câu đọc dài hơn slot (vd 1.3; cao hơn nghe như tua băng)
	TTSAllowOverflow bool    `json:"tts_allow_overflow"` // Cho phép đọc tràn sang khoảng lặng phía sau thay vì tua nhanh

	// --- Trộn âm thanh ---
	OriginalVolume float64 `json:"original_volume"` // Âm lượng audio gốc (0.0 - 1.0)
	VoiceVolume    float64 `json:"voice_volume"`    // Âm lượng giọng thuyết minh
	DuckingEnabled bool    `json:"ducking_enabled"` // Tự động hạ nhạc nền khi có giọng đọc (sidechain)

	// --- Cache ---
	CacheEnabled bool `json:"cache_enabled"` // Giữ lại file audio TTS để lần sau không tạo lại

	// --- Phụ đề trong video xuất ra ---
	SubtitleMode string `json:"subtitle_mode"` // "none" (mặc định, chỉ thuyết minh) | "soft" (gắn kèm, bật/tắt được) | "burn" (đốt cứng vào hình)
}

func defaults() *AppConfig {
	return &AppConfig{
		LLMBaseURL: "",
		LLMModel:   "",
		LLMAPIKey:  "", // Some proxies don't need a key

		TranslateEngine: "local",
		TTSEngine:       "edge",
		TTSVoice:        "vi-VN-HoaiMyNeural",
		TTSRate:         "+10%",

		TranslationStyle: "default",
		CustomStyles:     []CustomStyle{},

		TTSPitch:  "+0Hz",
		TTSVolume: "+0%",

		TTSMaxSpeed:      1.3,
		TTSAllowOverflow: true,

		OriginalVolume: 0.15,
		VoiceVolume:    1.0,
		DuckingEnabled: true,

		CacheEnabled: true,

		SubtitleMode: "none",
	}
}

// applyDefaults điền giá trị mặc định cho các trường bị thiếu trong file config cũ
func applyDefaults(cfg *AppConfig) {
	d := defaults()
	if cfg.TTSEngine == "" {
		cfg.TTSEngine = d.TTSEngine
	}
	if cfg.TTSVoice == "" {
		cfg.TTSVoice = d.TTSVoice
	}
	if cfg.TTSRate == "" {
		cfg.TTSRate = d.TTSRate
	}
	if cfg.TranslationStyle == "" {
		cfg.TranslationStyle = d.TranslationStyle
	}
	if cfg.CustomStyles == nil {
		cfg.CustomStyles = []CustomStyle{}
	}
	if cfg.TTSPitch == "" {
		cfg.TTSPitch = d.TTSPitch
	}
	if cfg.TTSVolume == "" {
		cfg.TTSVolume = d.TTSVolume
	}
	if cfg.TTSMaxSpeed <= 0 {
		cfg.TTSMaxSpeed = d.TTSMaxSpeed
	}
	if cfg.OriginalVolume <= 0 {
		cfg.OriginalVolume = d.OriginalVolume
	}
	if cfg.VoiceVolume <= 0 {
		cfg.VoiceVolume = d.VoiceVolume
	}
	if cfg.TranslateEngine != "local" && cfg.TranslateEngine != "api" {
		// Cấu hình cũ đã điền LLM Proxy thì giữ nguyên cách dịch qua API
		cfg.TranslateEngine = "local"
		if cfg.LLMBaseURL != "" {
			cfg.TranslateEngine = "api"
		}
	}
	if cfg.SubtitleMode != "soft" && cfg.SubtitleMode != "burn" {
		cfg.SubtitleMode = d.SubtitleMode
	}
}

// DataDir là thư mục chứa cấu hình, công cụ và model của app:
// %LOCALAPPDATA%\VideoTranslatorPro
func DataDir() (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "VideoTranslatorPro")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	return dir, nil
}

// GetConfigPath returns the full path to config.json
func GetConfigPath() (string, error) {
	dir, err := DataDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

// legacyConfigPath là nơi các bản cũ lưu config: %APPDATA%\VideoTranslatorPro\config.json
func legacyConfigPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "VideoTranslatorPro", "config.json")
}

// Load reads the config from disk, or returns default if not found.
// Lần đầu chạy bản mới: chép cấu hình từ chỗ cũ sang (file cũ giữ nguyên).
func Load() *AppConfig {
	path, err := GetConfigPath()
	if err != nil {
		return defaults()
	}
	if cfg, err := readFile(path); err == nil {
		return cfg
	}
	legacy := legacyConfigPath()
	if legacy == "" {
		return defaults()
	}
	cfg, err := readFile(legacy)
	if err != nil {
		return defaults()
	}
	cfg.WhisperModel = legacyModelID(legacy)
	Save(cfg)
	return cfg
}

func readFile(path string) (*AppConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg AppConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	applyDefaults(&cfg)
	return &cfg, nil
}

// legacyModelID đổi đường dẫn model cũ (vd ...\ggml-large-v3.bin) thành ID model ("large-v3")
func legacyModelID(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var old struct {
		WhisperModelPath string `json:"whisper_model_path"`
	}
	if json.Unmarshal(data, &old) != nil {
		return ""
	}
	name := filepath.Base(strings.ReplaceAll(old.WhisperModelPath, "\\", "/"))
	if !strings.HasPrefix(name, "ggml-") || !strings.HasSuffix(name, ".bin") {
		return ""
	}
	return strings.TrimSuffix(strings.TrimPrefix(name, "ggml-"), ".bin")
}

// Save writes the config to disk
func Save(cfg *AppConfig) error {
	applyDefaults(cfg)

	path, err := GetConfigPath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}
