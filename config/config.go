package config

import (
	"encoding/json"
	"os"
	"path/filepath"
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

	// Tool Paths (can be empty if in system PATH)
	WhisperPath  string `json:"whisper_path"`
	FFmpegPath   string `json:"ffmpeg_path"`
	FFprobePath  string `json:"ffprobe_path"` // thường cùng thư mục ffmpeg

	// App Preferences
	TTSEngine        string `json:"tts_engine"`         // "edge" or "google"
	TTSVoice         string `json:"tts_voice"`          // e.g. "vi-VN-HoaiMyNeural"
	TTSRate          string `json:"tts_rate"`           // e.g. "+20%", "-10%"
	WhisperModelPath string `json:"whisper_model_path"` // e.g. path to .bin model file

	// --- Phong cách dịch ---
	TranslationStyle string        `json:"translation_style"` // ID phong cách đang chọn
	CustomStyles     []CustomStyle `json:"custom_styles"`     // Phong cách người dùng tự tạo

	// --- Tinh chỉnh giọng đọc ---
	TTSPitch  string `json:"tts_pitch"`  // edge-tts --pitch, vd "+0Hz"
	TTSVolume string `json:"tts_volume"` // edge-tts --volume, vd "+0%"

	// --- Căn thời lượng ---
	TTSMaxSpeed      float64 `json:"tts_max_speed"`     // Tốc độ tua tối đa khi câu đọc dài hơn slot (vd 1.6)
	TTSAllowOverflow bool    `json:"tts_allow_overflow"` // Cho phép đọc tràn sang khoảng lặng phía sau thay vì tua nhanh

	// --- Trộn âm thanh ---
	OriginalVolume float64 `json:"original_volume"` // Âm lượng audio gốc (0.0 - 1.0)
	VoiceVolume    float64 `json:"voice_volume"`    // Âm lượng giọng thuyết minh
	DuckingEnabled bool    `json:"ducking_enabled"` // Tự động hạ nhạc nền khi có giọng đọc (sidechain)

	// --- Cache ---
	CacheEnabled bool `json:"cache_enabled"` // Giữ lại file audio TTS để lần sau không tạo lại
}

func defaults() *AppConfig {
	return &AppConfig{
		LLMBaseURL:       "",
		LLMModel:         "",
		LLMAPIKey:        "", // Some proxies don't need a key
		WhisperPath:      "whisper-cli.exe",
		FFmpegPath:       "ffmpeg",
		TTSEngine:        "edge",
		TTSVoice:         "vi-VN-HoaiMyNeural",
		TTSRate:          "+20%",
		WhisperModelPath: "",

		TranslationStyle: "default",
		CustomStyles:     []CustomStyle{},

		TTSPitch:  "+0Hz",
		TTSVolume: "+0%",

		TTSMaxSpeed:      1.6,
		TTSAllowOverflow: true,

		OriginalVolume: 0.15,
		VoiceVolume:    1.0,
		DuckingEnabled: true,

		CacheEnabled: true,
	}
}

// applyDefaults điền giá trị mặc định cho các trường bị thiếu trong file config cũ
func applyDefaults(cfg *AppConfig) {
	d := defaults()
	if cfg.WhisperPath == "" {
		cfg.WhisperPath = d.WhisperPath
	}
	if cfg.FFmpegPath == "" {
		cfg.FFmpegPath = d.FFmpegPath
	}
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
	// FFprobePath: nếu rỗng thì để rỗng (ffmpeg.go tự suy ra từ thư mục ffmpeg)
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
}

// GetConfigDir returns the directory where config should be saved
func GetConfigDir() (string, error) {
	appData, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(appData, "VideoTranslatorPro")
	err = os.MkdirAll(dir, 0755)
	if err != nil {
		return "", err
	}
	return dir, nil
}

// GetConfigPath returns the full path to config.json
func GetConfigPath() (string, error) {
	dir, err := GetConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

// Load reads the config from disk, or returns default if not found
func Load() *AppConfig {
	defaultCfg := defaults()

	path, err := GetConfigPath()
	if err != nil {
		return defaultCfg
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return defaultCfg // File doesn't exist or can't be read
	}

	var cfg AppConfig
	err = json.Unmarshal(data, &cfg)
	if err != nil {
		return defaultCfg
	}

	applyDefaults(&cfg)
	return &cfg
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
