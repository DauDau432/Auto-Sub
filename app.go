package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"video-translator-pro/config"
	"video-translator-pro/pipeline"
	"video-translator-pro/resources"
)

// App struct
type App struct {
	ctx       context.Context
	config    *config.AppConfig
	isRunning bool
	mu        sync.Mutex
	dlCancel  context.CancelFunc // hủy lượt tải tài nguyên đang chạy
	llm       *localLLM          // llama-server đang chạy (dịch trên máy), nil nếu chưa bật
	llmMu     sync.Mutex
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// tryAcquire đánh dấu pipeline đang chạy. Trả về false nếu đã có tác vụ khác chạy.
func (a *App) tryAcquire() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.isRunning {
		return false
	}
	a.isRunning = true
	return true
}

// release giải phóng cờ chạy
func (a *App) release() {
	a.mu.Lock()
	a.isRunning = false
	a.mu.Unlock()
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	// Load config on startup
	a.config = config.Load()
	a.applyToolPaths()
	runtime.LogInfo(ctx, "Video Translator Pro Started")
}

// shutdown tắt llama-server khi đóng app
func (a *App) shutdown(ctx context.Context) {
	a.stopLLM()
}

// GetConfig returns the current configuration to the frontend
func (a *App) GetConfig() *config.AppConfig {
	if a.config == nil {
		a.config = config.Load()
	}
	return a.config
}

// SaveConfig saves the configuration from the frontend
func (a *App) SaveConfig(cfg *config.AppConfig) error {
	if old := a.GetConfig(); old.TranslateEngine != cfg.TranslateEngine || old.LocalLLMModel != cfg.LocalLLMModel {
		a.stopLLM()
	}
	a.config = cfg
	a.applyToolPaths()
	return config.Save(cfg)
}

// TestLLMAPI sends a tiny test request to the LLM API to check connectivity
func (a *App) TestLLMAPI(baseURL, model, apiKey string) (string, error) {
	if baseURL == "" {
		return "", fmt.Errorf("Base URL is empty")
	}

	endpoint := strings.TrimRight(baseURL, "/") + "/chat/completions"
	reqBody := map[string]interface{}{
		"model": model,
		"messages": []map[string]string{
			{"role": "user", "content": "Hello, respond with exactly one word: OK"},
		},
		"max_tokens": 5,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest("POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API Error %d: %s", resp.StatusCode, string(body))
	}

	return "Connection Successful! (Status 200 OK)", nil
}


// PreviewVoice generates a test audio clip and returns it as a base64 string
func (a *App) PreviewVoice(engine string, voice string, rate string) (string, error) {
	text := "Xin chào, đây là giọng đọc thử nghiệm."

	if len(voice) > 3 && voice[:3] == "en-" {
		text = "Hello, this is a voice test. How does it sound?"
	} else if len(voice) > 3 && voice[:3] == "zh-" {
		text = "你好，这是一个声音测试。听起来怎么样？"
	}

	tempDir := os.TempDir()
	outPath := filepath.Join(tempDir, "voice_preview.mp3")
	
	var cmd *exec.Cmd
	if engine == "edge" {
		if rate == "" {
			rate = "+0%"
		}
		cmd = newCmd("python", "-m", "edge_tts", "--rate="+rate, "--text", text, "--voice", voice, "--write-media", outPath)
	} else {
		pyScript := "import sys; from gtts import gTTS; gTTS(sys.argv[1], lang=sys.argv[2]).save(sys.argv[3])"
		cmd = newCmd("python", "-c", pyScript, text, voice, outPath)
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("TTS Error: %v\n%s", err, string(output))
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		return "", err
	}
	
	// Clean up
	os.Remove(outPath)

	b64 := base64.StdEncoding.EncodeToString(data)
	return "data:audio/mp3;base64," + b64, nil
}

// OpenFileDialog opens a native file dialog and returns the absolute path
func (a *App) OpenFileDialog() string {
	filepath, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select Video File",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "Video Files (*.mp4; *.mkv)",
				Pattern: "*.mp4;*.mkv",
			},
		},
	})
	if err != nil {
		return ""
	}
	return filepath
}

// DownloadYouTube tải video từ link YouTube về thư mục Videos\VideoTranslatorPro của người dùng
// và trả về đường dẫn file .mp4 để dùng như video chọn từ máy.
func (a *App) DownloadYouTube(url string) (string, error) {
	url = strings.TrimSpace(url)
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		return "", fmt.Errorf("link không hợp lệ (phải bắt đầu bằng http:// hoặc https://)")
	}
	if !a.tryAcquire() {
		return "", fmt.Errorf("đang có tác vụ khác chạy, vui lòng đợi xong")
	}
	defer a.release()

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	outDir := filepath.Join(home, "Videos", "VideoTranslatorPro")
	if err := a.ensureTools(false); err != nil {
		a.emitLog("error", err.Error())
		return "", err
	}
	a.emitLog("step", "Đang tải video từ link: "+url)
	a.emitProgress(0)
	path, err := pipeline.DownloadYouTube(url, outDir, a.GetConfig().FFmpegPath, a.emitLog, a.emitProgress)
	if err != nil {
		a.emitLog("error", err.Error())
		return "", err
	}
	a.emitProgress(100)
	a.emitLog("success", "Đã tải xong: "+path)
	return path, nil
}

// PipelineStatus trả về trạng thái các bước cho frontend
type PipelineStatus struct {
	Step1Done bool `json:"step1_done"`
	Step2Done bool `json:"step2_done"`
	Step3Done bool `json:"step3_done"`
}

// GetPipelineStatus kiểm tra trạng thái pipeline cho 1 video
func (a *App) GetPipelineStatus(filePath string) PipelineStatus {
	return PipelineStatus{
		Step1Done: pipeline.FileExists(filePath + "_original.srt"),
		Step2Done: pipeline.FileExists(filePath + "_translated.srt"),
		Step3Done: pipeline.FileExists(filePath + "_translated.mp4"),
	}
}

// RunStep1_Whisper chạy bước nhận diện giọng nói
func (a *App) RunStep1_Whisper(filePath, srcLang string) {
	if !a.tryAcquire() {
		a.emitLog("warning", "Đang có tác vụ khác chạy, vui lòng đợi.")
		return
	}
	go func() {
		defer a.release()
		defer func() {
			if r := recover(); r != nil {
				a.emitLog("error", fmt.Sprintf("Bước 1 panic: %v", r))
				runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 1, "status": "error"})
			}
		}()
		runtime.EventsEmit(a.ctx, "step:start", 1)
		a.emitProgress(0)
		a.emitLog("highlight", "═══ Bước 1: Nhận diện giọng nói ═══")
		if err := a.ensureTools(true); err != nil {
			a.emitLog("error", err.Error())
			runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 1, "status": "error"})
			return
		}

		originalSrtPath := filePath + "_original.srt"
		if pipeline.FileExists(originalSrtPath) {
			os.Remove(originalSrtPath)
			a.emitLog("info", "Đã xóa file phụ đề gốc cũ để chạy lại.")
		}

		workspace, err := pipeline.GetTempWorkspace(filePath)
		if err != nil {
			a.emitLog("error", "Lỗi tạo workspace: "+err.Error())
			runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 1, "status": "error"})
			return
		}
		defer os.RemoveAll(workspace)

		a.emitLog("step", "Đang tách âm thanh từ video")
		a.emitProgress(15)
		audioPath, err := pipeline.ExtractAudio(filePath, workspace, a.config.FFmpegPath)
		if err != nil {
			a.emitLog("error", "Lỗi tách âm thanh: "+err.Error())
			runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 1, "status": "error"})
			return
		}
		a.emitProgress(30)

		a.emitLog("step", "Đang nhận diện giọng nói bằng Whisper")
		a.stopLLM() // nhường VRAM cho Whisper
		srtPath, err := pipeline.RunWhisper(audioPath, srcLang, workspace, a.config, a.emitLog)
		if err != nil {
			a.emitLog("error", "Lỗi Whisper: "+err.Error())
			runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 1, "status": "error"})
			return
		}

		if pipeline.FileExists(srtPath) {
			pipeline.CopyFile(srtPath, originalSrtPath)
		}

		st := pipeline.LoadProjectState(filePath)
		st.SrcLang = srcLang
		st.WhisperModel = filepath.Base(a.config.WhisperModelPath)
		st.WhisperDoneAt = pipeline.Stamp()
		if entries, err := pipeline.ParseSRT(originalSrtPath); err == nil {
			st.OriginalLines = len(entries)
		}
		pipeline.SaveProjectState(st)

		a.emitProgress(100)
		a.emitLog("success", "Bước 1 hoàn tất! File: "+originalSrtPath)
		runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 1, "status": "success"})
	}()
}

// RunStep2_Translate chạy bước dịch thuật.
// styleID là phong cách dịch được chọn ở trang chính (rỗng = lấy theo cài đặt).
func (a *App) RunStep2_Translate(filePath, srcLang, tgtLang, styleID string) {
	if !a.tryAcquire() {
		a.emitLog("warning", "Đang có tác vụ khác chạy, vui lòng đợi.")
		return
	}
	go func() {
		defer a.release()
		defer func() {
			if r := recover(); r != nil {
				a.emitLog("error", fmt.Sprintf("Bước 2 panic: %v", r))
				runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 2, "status": "error"})
			}
		}()
		runtime.EventsEmit(a.ctx, "step:start", 2)
		a.emitProgress(0)
		a.emitLog("highlight", "═══ Bước 2: Dịch thuật phụ đề ═══")

		originalSrtPath := filePath + "_original.srt"
		translatedSrtPath := filePath + "_translated.srt"

		if !pipeline.FileExists(originalSrtPath) {
			a.emitLog("error", "Chưa có file phụ đề gốc! Vui lòng chạy Bước 1 trước.")
			runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 2, "status": "error"})
			return
		}

		entries, err := pipeline.ParseSRT(originalSrtPath)
		if err != nil {
			a.emitLog("error", "Lỗi đọc file phụ đề: "+err.Error())
			runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 2, "status": "error"})
			return
		}

		style := a.resolveStyleID(styleID)
		st := pipeline.LoadProjectState(filePath)

		// Đổi phong cách dịch -> bản dịch cũ không còn đúng phong cách, phải dịch lại
		if st.TranslationStyle != "" && st.TranslationStyle != style && pipeline.FileExists(translatedSrtPath) {
			os.Remove(translatedSrtPath)
			a.emitLog("info", "Phong cách dịch đã thay đổi, đang dịch lại từ đầu.")
		}

		tcfg, err := a.translateConfig()
		if err != nil {
			a.emitLog("error", err.Error())
			runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 2, "status": "error"})
			return
		}
		a.emitLog("step", "Đang dịch thuật phụ đề")
		_, err = pipeline.TranslateSubtitles(entries, srcLang, tgtLang, tcfg, translatedSrtPath, style, videoTitle(filePath), a.emitLog, a.emitProgress)
		if err != nil {
			a.emitLog("error", "Lỗi dịch thuật: "+err.Error())
			runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 2, "status": "error"})
			return
		}

		st.SrcLang, st.TgtLang = srcLang, tgtLang
		st.TranslationStyle = style
		st.TranslateDoneAt = pipeline.Stamp()
		pipeline.SaveProjectState(st)

		a.emitProgress(100)
		a.emitLog("success", "Bước 2 hoàn tất! File: "+translatedSrtPath)
		runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 2, "status": "success"})
	}()
}

// RunStep3_TTS chạy bước tạo thuyết minh + ghép video
func (a *App) RunStep3_TTS(filePath, tgtLang string) {
	if !a.tryAcquire() {
		a.emitLog("warning", "Đang có tác vụ khác chạy, vui lòng đợi.")
		return
	}
	go func() {
		defer a.release()
		defer func() {
			if r := recover(); r != nil {
				a.emitLog("error", fmt.Sprintf("Bước 3 panic: %v", r))
				runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 3, "status": "error"})
			}
		}()
		runtime.EventsEmit(a.ctx, "step:start", 3)
		a.emitProgress(0)
		a.emitLog("highlight", "═══ Bước 3: Tạo thuyết minh & ghép video ═══")
		if err := a.ensureTools(false); err != nil {
			a.emitLog("error", err.Error())
			runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 3, "status": "error"})
			return
		}

		translatedSrtPath := filePath + "_translated.srt"
		if !pipeline.FileExists(translatedSrtPath) {
			a.emitLog("error", "Chưa có file dịch! Vui lòng chạy Bước 2 trước.")
			runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 3, "status": "error"})
			return
		}

		translatedEntries, err := pipeline.ParseSRT(translatedSrtPath)
		if err != nil {
			a.emitLog("error", "Lỗi đọc file dịch: "+err.Error())
			runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 3, "status": "error"})
			return
		}

		workspace, err := pipeline.GetTempWorkspace(filePath)
		if err != nil {
			a.emitLog("error", "Lỗi tạo workspace: "+err.Error())
			runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 3, "status": "error"})
			return
		}
		defer os.RemoveAll(workspace)

		st := pipeline.LoadProjectState(filePath)

		tcfg, err := a.translateConfig() // để rút gọn câu quá dài
		if err != nil {
			a.emitLog("error", err.Error())
			runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 3, "status": "error"})
			return
		}
		segments, err := pipeline.GenerateTTS(translatedEntries, tgtLang, filePath, tcfg, st, a.emitLog, a.emitProgress)
		if err != nil {
			a.emitLog("error", "Lỗi tạo thuyết minh: "+err.Error())
			runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 3, "status": "error"})
			return
		}
		pipeline.SaveProjectState(st)

		a.emitProgress(85)
		outVideoPath := filePath + "_translated.mp4"
		err = pipeline.MixAudio(filePath, segments, outVideoPath, workspace, translatedSrtPath, a.config, a.emitLog)
		if err != nil {
			a.emitLog("error", "Lỗi ghép video: "+err.Error())
			runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 3, "status": "error"})
			return
		}

		st.MixDoneAt = pipeline.Stamp()
		pipeline.SaveProjectState(st)

		a.emitProgress(100)
		a.emitLog("success", "Bước 3 hoàn tất! Video: "+outVideoPath)
		runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 3, "status": "success"})
	}()
}

// StartPipeline giữ lại cho tương thích ngược
func (a *App) StartPipeline(filePath, srcLang, tgtLang string, voiceover bool, styleID string) {
	if !a.tryAcquire() {
		a.emitLog("warning", "Đang có tác vụ khác chạy, vui lòng đợi.")
		runtime.EventsEmit(a.ctx, "pipeline:done", "Busy")
		return
	}
	go func() {
		defer a.release()
		defer func() {
			if r := recover(); r != nil {
				a.emitLog("error", fmt.Sprintf("Pipeline panic: %v", r))
				runtime.EventsEmit(a.ctx, "pipeline:done", "Error")
			}
		}()

		a.emitProgress(0)
		a.emitLog("highlight", "Bắt đầu xử lý video: "+filePath)
		a.emitLog("info", fmt.Sprintf("Cấu hình: Nguồn=%s, Đích=%s, Thuyết minh=%v", srcLang, tgtLang, voiceover))

		workspace, err := pipeline.GetTempWorkspace(filePath)
		if err != nil {
			a.emitLog("error", "Lỗi tạo workspace: "+err.Error())
			runtime.EventsEmit(a.ctx, "pipeline:done", "Error")
			return
		}
		a.emitLog("info", "Đã tạo thư mục làm việc (Workspace): "+workspace)
		defer func() {
			os.RemoveAll(workspace)
			a.emitLog("info", "Đã dọn dẹp các file rác tạm thời (Workspace cleaned up)")
		}()

		var srtPath string
		originalSrtPath := filePath + "_original.srt"
		translatedSrtPath := filePath + "_translated.srt"

		if err := a.ensureTools(!pipeline.FileExists(originalSrtPath)); err != nil {
			a.emitLog("error", err.Error())
			runtime.EventsEmit(a.ctx, "pipeline:done", "Error")
			return
		}

		runtime.EventsEmit(a.ctx, "step:start", 1)
		if pipeline.FileExists(originalSrtPath) {
			a.emitLog("success", "Phát hiện file phụ đề gốc, bỏ qua bước Whisper.")
			srtPath = originalSrtPath
			a.emitProgress(30)
		} else {
			a.emitLog("step", "Đang tách âm thanh từ video")
			a.emitProgress(5)
			audioPath, err := pipeline.ExtractAudio(filePath, workspace, a.config.FFmpegPath)
			if err != nil {
				a.emitLog("error", "Lỗi tách âm thanh: "+err.Error())
				runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 1, "status": "error"})
				runtime.EventsEmit(a.ctx, "pipeline:done", "Error")
				return
			}
			a.emitProgress(10)
			a.stopLLM() // nhường VRAM cho Whisper
			srtPath, err = pipeline.RunWhisper(audioPath, srcLang, workspace, a.config, a.emitLog)
			if err != nil {
				a.emitLog("error", "Lỗi Whisper: "+err.Error())
				runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 1, "status": "error"})
				runtime.EventsEmit(a.ctx, "pipeline:done", "Error")
				return
			}
			a.emitProgress(30)
			if pipeline.FileExists(srtPath) {
				pipeline.CopyFile(srtPath, originalSrtPath)
				srtPath = originalSrtPath
			}
		}
		runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 1, "status": "success"})

		runtime.EventsEmit(a.ctx, "step:start", 2)
		entries, err := pipeline.ParseSRT(srtPath)
		if err != nil {
			a.emitLog("error", "Lỗi đọc SRT: "+err.Error())
			runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 2, "status": "error"})
			runtime.EventsEmit(a.ctx, "pipeline:done", "Error")
			return
		}

		tcfg, err := a.translateConfig()
		if err != nil {
			a.emitLog("error", err.Error())
			runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 2, "status": "error"})
			runtime.EventsEmit(a.ctx, "pipeline:done", "Error")
			return
		}
		a.emitLog("step", "Đang dịch thuật phụ đề")
		translatedEntries, err := pipeline.TranslateSubtitles(entries, srcLang, tgtLang, tcfg, translatedSrtPath, a.resolveStyleID(styleID), videoTitle(filePath), a.emitLog, func(p int) {
			// Map tiến độ dịch (0-100) vào khoảng 30-60 của pipeline tổng
			a.emitProgress(30 + p*30/100)
		})
		if err != nil {
			a.emitLog("error", "Lỗi dịch thuật: "+err.Error())
			runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 2, "status": "error"})
			runtime.EventsEmit(a.ctx, "pipeline:done", "Error")
			return
		}
		a.emitProgress(60)
		a.emitLog("highlight", "Đã lưu phụ đề dịch tại: "+translatedSrtPath)
		runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 2, "status": "success"})

		if voiceover {
			runtime.EventsEmit(a.ctx, "step:start", 3)
			segmentPaths, err := pipeline.GenerateTTS(translatedEntries, tgtLang, filePath, tcfg, nil, a.emitLog, func(p int) {
				// Map tiến độ TTS (0-100) vào khoảng 60-85
				a.emitProgress(60 + p*25/100)
			})
			if err != nil {
				a.emitLog("error", "Lỗi TTS: "+err.Error())
				runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 3, "status": "error"})
				runtime.EventsEmit(a.ctx, "pipeline:done", "Error")
				return
			}
			a.emitProgress(85)
			outVideoPath := filePath + "_translated.mp4"
			err = pipeline.MixAudio(filePath, segmentPaths, outVideoPath, workspace, translatedSrtPath, a.config, a.emitLog)
			if err != nil {
				a.emitLog("error", "Lỗi ghép video: "+err.Error())
				runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 3, "status": "error"})
				runtime.EventsEmit(a.ctx, "pipeline:done", "Error")
				return
			}
			a.emitLog("success", "Đã lưu video: "+outVideoPath)
			runtime.EventsEmit(a.ctx, "step:done", map[string]interface{}{"step": 3, "status": "success"})
		}

		a.emitProgress(100)
		a.emitLog("success", "Đã hoàn tất toàn bộ quy trình dịch!")
		runtime.EventsEmit(a.ctx, "pipeline:done", "Success")
	}()
}

// CheckResult là kết quả kiểm tra 1 thành phần hệ thống
type CheckResult struct {
	Name   string `json:"name"`   // Tên thành phần
	OK     bool   `json:"ok"`     // Đã sẵn sàng chưa
	Detail string `json:"detail"` // Thông tin thêm (version, đường dẫn...)
	Hint   string `json:"hint"`   // Cách khắc phục nếu thiếu
	// Tài nguyên tải được để khắc phục (trống nếu không có)
	ResourceID string `json:"resource_id,omitempty"`
	SizeMB     int    `json:"size_mb,omitempty"`
}

// CheckSystem kiểm tra các thành phần cần thiết để app chạy được
func (a *App) CheckSystem() []CheckResult {
	cfg := a.GetConfig()
	results := make([]CheckResult, 9)
	var wg sync.WaitGroup

	run := func(idx int, fn func() CheckResult) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results[idx] = fn()
		}()
	}

	// 1. Python
	run(0, func() CheckResult {
		r := CheckResult{Name: "Python", Hint: "Cài Python tại python.org, nhớ tích ô \"Add Python to PATH\" khi cài."}
		out, err := newCmd("python", "--version").CombinedOutput()
		if err != nil {
			r.Detail = "Không tìm thấy lệnh python trong PATH"
			return r
		}
		r.OK = true
		r.Detail = strings.TrimSpace(string(out))
		return r
	})

	// 2. edge-tts (gói Python tạo giọng đọc)
	run(1, func() CheckResult {
		r := CheckResult{Name: "Edge-TTS (giọng đọc)", Hint: "Mở CMD chạy: pip install edge-tts"}
		err := newCmd("python", "-c", "import edge_tts").Run()
		if err != nil {
			r.Detail = "Gói edge-tts chưa được cài"
			return r
		}
		r.OK = true
		r.Detail = "Gói edge-tts đã cài"
		return r
	})

	base := dataDir()
	const dlHint = "Bấm Tải để tải ngay, hoặc cứ chạy, app sẽ tự tải phần còn thiếu."
	// notDownloaded ghi chi tiết và gắn tài nguyên cần tải cho mục còn thiếu
	notDownloaded := func(r *CheckResult, id string) {
		it, _ := resources.Get(id)
		r.Detail = fmt.Sprintf("Chưa tải %s (~%d MB), app sẽ tự tải khi chạy", it.Name, it.SizeMB)
		r.ResourceID, r.SizeMB, r.Hint = it.ID, it.SizeMB, dlHint
	}
	runTool := func(name, path, missingID string) CheckResult {
		r := CheckResult{Name: name}
		if path == "" {
			notDownloaded(&r, missingID)
			return r
		}
		out, err := newCmd(path, "-version").CombinedOutput()
		if err != nil {
			r.Detail = "Không chạy được: " + path
			return r
		}
		r.OK = true
		r.Detail = firstLine(string(out))
		return r
	}

	// 3. FFmpeg
	run(2, func() CheckResult { return runTool("FFmpeg", cfg.FFmpegPath, "ffmpeg") })

	// 4. FFprobe (đo audio ở Bước 3, đi kèm gói FFmpeg)
	run(3, func() CheckResult { return runTool("FFprobe (đo audio)", cfg.FFprobePath, "ffmpeg") })

	// 5. Whisper CLI
	run(4, func() CheckResult {
		r := CheckResult{Name: "Whisper CLI (nhận diện giọng nói)"}
		w, ok := activeWhisper(base)
		if !ok {
			// Ở đây chỉ gợi ý bản tối thiểu (CPU, ~8 MB); bản GPU nặng tải ở Cài đặt
			notDownloaded(&r, "whisper-cpu")
			r.Detail = "Chưa tải bộ nhận diện giọng nói. Bản tối thiểu: Whisper (CPU) ~8 MB"
			return r
		}
		r.OK = true
		r.Detail = w.Name
		return r
	})

	// 6. Whisper model (.bin)
	run(5, func() CheckResult {
		r := CheckResult{Name: "Model Whisper"}
		m := a.modelItem()
		if !resources.Installed(base, m) {
			notDownloaded(&r, m.ID)
			return r
		}
		r.OK = true
		r.Detail = fmt.Sprintf("%s (~%d MB)", m.Name, m.SizeMB)
		return r
	})

	// 7. GPU (tăng tốc Whisper — tùy chọn, luôn xanh)
	run(6, func() CheckResult {
		r := CheckResult{Name: "GPU (tăng tốc nhận diện)", OK: true}
		w, ok := activeWhisper(base)
		switch {
		case ok && w.ID == "whisper-cuda":
			r.Detail = "Bước 1 sẽ chạy trên GPU NVIDIA"
		case hasNVIDIA():
			r.Detail = "Có card NVIDIA nhưng chưa tải Whisper (GPU NVIDIA), Bước 1 đang dùng CPU"
			r.Hint = "Muốn nhận diện nhanh hơn: vào Cài đặt > Tài nguyên tải Whisper (GPU NVIDIA)."
		default:
			r.Detail = "Không thấy card NVIDIA, Bước 1 dùng CPU (bình thường)"
		}
		return r
	})

	// 8. Dịch thuật: model trên máy (llama.cpp) hoặc LLM API
	run(7, func() CheckResult {
		if cfg.TranslateEngine == "local" {
			r := CheckResult{Name: "Dịch trên máy (llama.cpp)"}
			rt, _ := resources.Get("llama")
			m := a.llmModelItem()
			for _, it := range []resources.Item{rt, m} {
				if !resources.Installed(base, it) {
					// Model dịch nặng nên không đưa vào nút tải tối thiểu, chỉ gợi ý
					r.Detail = fmt.Sprintf("Chưa tải %s (~%d MB), app sẽ tự tải khi dịch", it.Name, it.SizeMB)
					r.Hint = "Muốn tải trước: vào Cài đặt > Tài nguyên, mục Bộ dịch trên máy."
					return r
				}
			}
			r.OK = true
			r.Detail = m.Name + ", miễn phí, không cần mạng khi dịch"
			return r
		}
		r := CheckResult{Name: "LLM API (dịch thuật)", Hint: "Vào Cài đặt điền Base URL + Model của server dịch, bấm Test để kiểm tra. Hoặc chọn Dịch trên máy để không cần API."}
		if cfg.LLMBaseURL == "" || cfg.LLMModel == "" {
			r.Detail = "Chưa cấu hình Base URL / Model"
			return r
		}
		_, err := a.TestLLMAPI(cfg.LLMBaseURL, cfg.LLMModel, cfg.LLMAPIKey)
		if err != nil {
			r.Detail = "Không kết nối được: " + firstLine(err.Error())
			return r
		}
		r.OK = true
		r.Detail = cfg.LLMModel + " @ " + cfg.LLMBaseURL
		return r
	})

	// 9. Tải video YouTube: yt-dlp + bộ giải mã JS (yt-dlp-ejs) + trình chạy JavaScript
	run(8, func() CheckResult {
		r := CheckResult{Name: "Tải video YouTube (yt-dlp)", Hint: pipeline.YTSetupHint}
		if err := newCmd("python", "-c", "import yt_dlp, yt_dlp_ejs").Run(); err != nil {
			r.Detail = "Chưa cài yt-dlp kèm bộ giải mã YouTube (yt-dlp-ejs)"
			return r
		}
		name, _ := pipeline.JSRuntime()
		if name == "" {
			r.Detail = "Không tìm thấy Node.js / Deno / Bun để giải mã link YouTube"
			return r
		}
		r.OK = true
		r.Detail = "yt-dlp + yt-dlp-ejs, giải mã bằng " + name
		return r
	})

	wg.Wait()
	return results
}

// videoTitle lấy tên file video (bỏ thư mục + đuôi) làm gợi ý ngữ cảnh cho LLM khi dịch
func videoTitle(filePath string) string {
	base := filepath.Base(filePath)
	return strings.TrimSuffix(base, filepath.Ext(base))
}

// firstLine lấy dòng đầu tiên của chuỗi (rút gọn output nhiều dòng)
func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexAny(s, "\r\n"); i >= 0 {
		return s[:i]
	}
	return s
}

// ============ Phong cách dịch ============

// resolveStyleID trả về ID phong cách sẽ dùng: ưu tiên lựa chọn từ UI, sau đó tới cài đặt.
func (a *App) resolveStyleID(styleID string) string {
	if styleID != "" {
		return styleID
	}
	if a.config != nil && a.config.TranslationStyle != "" {
		return a.config.TranslationStyle
	}
	return "default"
}

// ListStyles trả về toàn bộ phong cách dịch (mặc định + do người dùng tạo)
func (a *App) ListStyles() []pipeline.TranslationStyle {
	return pipeline.AllStyles(a.GetConfig())
}

// GetBuiltinStylePrompt trả về prompt gốc của builtin style (trước khi người dùng sửa).
// Dùng để nút "Về mặc định" trong modal sửa phong cách.
func (a *App) GetBuiltinStylePrompt(id string) string {
	builtins := pipeline.BuiltinStyles()
	for _, s := range builtins {
		if s.ID == id {
			return s.Prompt
		}
	}
	return ""
}

// SaveCustomStyle thêm mới hoặc cập nhật một phong cách do người dùng tạo
func (a *App) SaveCustomStyle(style config.CustomStyle) error {
	if strings.TrimSpace(style.Name) == "" {
		return fmt.Errorf("tên phong cách không được để trống")
	}
	if strings.TrimSpace(style.Prompt) == "" {
		return fmt.Errorf("nội dung prompt không được để trống")
	}

	cfg := a.GetConfig()
	if style.ID == "" {
		style.ID = fmt.Sprintf("custom_%d", time.Now().UnixNano())
	}

	for i, s := range cfg.CustomStyles {
		if s.ID == style.ID {
			cfg.CustomStyles[i] = style
			return config.Save(cfg)
		}
	}
	cfg.CustomStyles = append(cfg.CustomStyles, style)
	return config.Save(cfg)
}

// DeleteCustomStyle xóa một phong cách do người dùng tạo
func (a *App) DeleteCustomStyle(id string) error {
	cfg := a.GetConfig()
	out := cfg.CustomStyles[:0]
	for _, s := range cfg.CustomStyles {
		if s.ID != id {
			out = append(out, s)
		}
	}
	cfg.CustomStyles = out
	if cfg.TranslationStyle == id {
		cfg.TranslationStyle = "default"
	}
	return config.Save(cfg)
}

// ============ Kho giọng đọc ============

// ListVoices trả về kho giọng edge-tts. refresh=true để tải lại từ edge-tts.
func (a *App) ListVoices(refresh bool) []pipeline.Voice {
	return pipeline.ListVoices(refresh)
}

// ListVoicesForLanguage lọc kho giọng theo mã ngôn ngữ ("vi", "en"...)
func (a *App) ListVoicesForLanguage(lang string) []pipeline.Voice {
	return pipeline.VoicesForLanguage(lang)
}

// PreviewVoiceFull nghe thử giọng với đầy đủ tốc độ / cao độ / âm lượng
func (a *App) PreviewVoiceFull(engine, voice, rate, pitch, volume string) (string, error) {
	text := "Xin chào, đây là giọng đọc thử nghiệm."
	switch {
	case strings.HasPrefix(voice, "en-"):
		text = "Hello, this is a voice test. How does it sound?"
	case strings.HasPrefix(voice, "zh-"):
		text = "你好，这是一个声音测试。听起来怎么样？"
	case strings.HasPrefix(voice, "ja-"):
		text = "こんにちは、これは音声テストです。"
	case strings.HasPrefix(voice, "ko-"):
		text = "안녕하세요, 이것은 음성 테스트입니다."
	}

	outPath := filepath.Join(os.TempDir(), "voice_preview.mp3")
	os.Remove(outPath)

	opt := pipeline.TTSOptions{Engine: engine, Voice: voice, Rate: rate, Pitch: pitch, Volume: volume}
	output, err := pipeline.Synthesize(text, opt, outPath)
	if err != nil {
		return "", fmt.Errorf("TTS Error: %v\n%s", err, string(output))
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		return "", err
	}
	os.Remove(outPath)
	return "data:audio/mp3;base64," + base64.StdEncoding.EncodeToString(data), nil
}

// ============ Trạng thái & cache dự án ============

// GetProjectState trả về hồ sơ dự án của một video
func (a *App) GetProjectState(filePath string) *pipeline.ProjectState {
	return pipeline.LoadProjectState(filePath)
}

// Helper methods
func (a *App) emitLog(level, message string) {
	runtime.EventsEmit(a.ctx, "pipeline:log", map[string]string{
		"level":   level,
		"message": message,
	})
}

func (a *App) emitProgress(percent int) {
	runtime.EventsEmit(a.ctx, "pipeline:progress", percent)
}
