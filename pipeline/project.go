package pipeline

import (
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

const projectStateVersion = 1

// LineState lưu trạng thái TTS của từng dòng phụ đề
type LineState struct {
	Index      int    `json:"index"`
	Text       string `json:"text"`
	Voice      string `json:"voice,omitempty"`
	CacheKey   string `json:"cache_key,omitempty"`
	DurationMs int64  `json:"duration_ms,omitempty"` // Thời lượng thực tế của file audio đã tạo
	Status     string `json:"status,omitempty"`      // "ok" | "failed" | "skipped"
	Error      string `json:"error,omitempty"`
}

// ProjectState là "hồ sơ" của một video, lưu cạnh file video dạng <video>.autosub.json.
// Nhờ nó, mở lại project không phải chạy lại Whisper/dịch/TTS từ đầu.
type ProjectState struct {
	Version   int    `json:"version"`
	VideoPath string `json:"video_path"`

	SrcLang string `json:"src_lang"`
	TgtLang string `json:"tgt_lang"`

	// Bước 1 - Whisper
	WhisperModel  string `json:"whisper_model"`
	WhisperDoneAt string `json:"whisper_done_at"`
	OriginalLines int    `json:"original_lines"`

	// Bước 2 - Dịch
	TranslationStyle string `json:"translation_style"`
	TranslateDoneAt  string `json:"translate_done_at"`

	// Bước 3 - TTS & ghép
	TTSEngine string `json:"tts_engine"`
	TTSVoice  string `json:"tts_voice"`
	TTSRate   string `json:"tts_rate"`
	TTSPitch  string `json:"tts_pitch"`
	TTSVolume string `json:"tts_volume"`
	TTSDoneAt string `json:"tts_done_at"`
	MixDoneAt string `json:"mix_done_at"`

	Lines []LineState `json:"lines,omitempty"`
}

// ProjectStatePath trả về đường dẫn file trạng thái của một video
func ProjectStatePath(videoPath string) string {
	return videoPath + ".autosub.json"
}

// LoadProjectState đọc trạng thái project; trả về state rỗng nếu chưa có
func LoadProjectState(videoPath string) *ProjectState {
	empty := &ProjectState{
		Version:   projectStateVersion,
		VideoPath: videoPath,
	}

	data, err := os.ReadFile(ProjectStatePath(videoPath))
	if err != nil {
		return empty
	}

	var st ProjectState
	if err := json.Unmarshal(data, &st); err != nil {
		return empty
	}
	st.Version = projectStateVersion
	st.VideoPath = videoPath
	return &st
}

// SaveProjectState ghi trạng thái project xuống đĩa
func SaveProjectState(st *ProjectState) error {
	if st == nil || st.VideoPath == "" {
		return nil
	}
	st.Version = projectStateVersion
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(ProjectStatePath(st.VideoPath), data, 0644)
}

// Stamp trả về mốc thời gian dạng chuỗi để ghi vào state
func Stamp() string {
	return time.Now().Format(time.RFC3339)
}

// CacheDir trả về thư mục cache lâu dài của một video (không bị xóa sau mỗi lần chạy).
// Nằm trong %LOCALAPPDATA%\VideoTranslatorPro\cache\<hash>\
func CacheDir(videoPath string) (string, error) {
	base, err := os.UserCacheDir()
	if err != nil {
		base = os.TempDir()
	}
	sum := sha1.Sum([]byte(videoPath))
	dir := filepath.Join(base, "VideoTranslatorPro", "cache", hex.EncodeToString(sum[:8]))
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	return dir, nil
}

// TTSCacheDir là nơi chứa các file giọng đọc đã tạo của một video
func TTSCacheDir(videoPath string) (string, error) {
	dir, err := CacheDir(videoPath)
	if err != nil {
		return "", err
	}
	ttsDir := filepath.Join(dir, "tts")
	if err := os.MkdirAll(ttsDir, 0755); err != nil {
		return "", err
	}
	return ttsDir, nil
}
