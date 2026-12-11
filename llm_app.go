package main

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"video-translator-pro/config"
	"video-translator-pro/resources"
)

// localLLM là llama-server đang chạy để dịch trên máy
type localLLM struct {
	cmd   *exec.Cmd
	url   string // http://127.0.0.1:<port>
	model string // ID model đang nạp
	done  chan struct{}
}

func (s *localLLM) stop() {
	s.cmd.Process.Kill()
	select {
	case <-s.done:
	case <-time.After(10 * time.Second):
	}
}

// Có card NVIDIA thì mặc định dùng model 9B (~5.4 GB), không thì 4B cho nhẹ
var defaultLLM = sync.OnceValue(func() string {
	if hasNVIDIA() {
		return "qwen3.5-9b"
	}
	return "qwen3.5-4b"
})

// llmModelItem là model dịch trên máy đang chọn (trống/sai thì app tự chọn theo máy)
func (a *App) llmModelItem() resources.Item {
	if it, ok := resources.Get(a.GetConfig().LocalLLMModel); ok && it.Group == resources.GroupLLMModel {
		return it
	}
	it, _ := resources.Get(defaultLLM())
	return it
}

// translateConfig trả về cấu hình cho bước dịch và bước rút gọn câu (bước 3).
// Dịch trên máy: tải llama.cpp + model nếu thiếu, bật llama-server rồi trỏ LLM vào đó.
func (a *App) translateConfig() (*config.AppConfig, error) {
	cfg := a.GetConfig()
	if cfg.TranslateEngine != "local" {
		return cfg, nil
	}
	base := dataDir()
	rt, _ := resources.Get("llama")
	m := a.llmModelItem()
	var missing []resources.Item
	for _, it := range []resources.Item{rt, m} {
		if !resources.Installed(base, it) {
			missing = append(missing, it)
		}
	}
	if len(missing) > 0 {
		a.emitLog("info", "Lần đầu dịch trên máy nên cần tải bộ chạy và model dịch, các lần sau không phải tải lại.")
	}
	for _, it := range missing {
		if err := a.download(it); err != nil {
			return nil, err
		}
	}
	url, err := a.startLLM(resources.Path(base, rt), resources.Path(base, m), m)
	if err != nil {
		return nil, err
	}
	c := *cfg
	c.LLMBaseURL, c.LLMModel, c.LLMAPIKey = url, m.ID, ""
	return &c, nil
}

// startLLM bật llama-server với model m (dùng lại nếu đang chạy đúng model) và trả về Base URL.
func (a *App) startLLM(exe, modelPath string, m resources.Item) (string, error) {
	a.llmMu.Lock()
	defer a.llmMu.Unlock()
	if s := a.llm; s != nil {
		select {
		case <-s.done: // đã thoát
		default:
			if s.model == m.ID {
				return s.url + "/v1", nil
			}
			s.stop()
		}
		a.llm = nil
	}

	port, err := freePort()
	if err != nil {
		return "", err
	}
	logPath := filepath.Join(filepath.Dir(modelPath), "llama-server.log")
	logf, err := os.Create(logPath)
	if err != nil {
		return "", err
	}
	// -c 16384: đủ cho 1 cụm 40 dòng kèm ngữ cảnh; -np 1: cả context dành cho 1 yêu cầu;
	// --reasoning off: tắt chế độ "suy nghĩ" của Qwen3.5 cho nhanh. GPU/CPU do llama.cpp tự chia (--fit mặc định bật).
	cmd := newCmd(exe, "-m", modelPath, "-a", m.ID, "--host", "127.0.0.1", "--port", strconv.Itoa(port),
		"-c", "16384", "-np", "1", "--reasoning", "off", "--no-webui")
	cmd.Stdout, cmd.Stderr = logf, logf
	if err := cmd.Start(); err != nil {
		logf.Close()
		return "", fmt.Errorf("không chạy được llama-server: %v", err)
	}
	bindToApp(cmd.Process)
	s := &localLLM{cmd: cmd, url: "http://127.0.0.1:" + strconv.Itoa(port), model: m.ID, done: make(chan struct{})}
	go func() {
		cmd.Wait()
		logf.Close()
		close(s.done)
	}()

	a.emitLog("info", "Đang nạp model dịch "+m.Name+" vào bộ nhớ...")
	start := time.Now()
	if err := s.waitReady(5 * time.Minute); err != nil {
		s.stop()
		return "", fmt.Errorf("không bật được model dịch: %v. %s (log: %s)", err, lastLines(logPath, 3), logPath)
	}
	a.emitLog("success", fmt.Sprintf("Đã nạp model dịch %s (%.0fs)", m.Name, time.Since(start).Seconds()))
	a.llm = s
	return s.url + "/v1", nil
}

// waitReady đợi llama-server nạp xong model (/health trả 200)
func (s *localLLM) waitReady(timeout time.Duration) error {
	client := &http.Client{Timeout: 2 * time.Second}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		select {
		case <-s.done:
			return fmt.Errorf("llama-server đã thoát")
		case <-time.After(500 * time.Millisecond):
		}
		resp, err := client.Get(s.url + "/health")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
	}
	return fmt.Errorf("quá %v vẫn chưa nạp xong", timeout)
}

// stopLLM tắt llama-server (giải phóng VRAM cho Whisper, hoặc khi đổi cấu hình / thoát app)
func (a *App) stopLLM() {
	a.llmMu.Lock()
	defer a.llmMu.Unlock()
	if a.llm != nil {
		a.llm.stop()
		a.llm = nil
	}
}

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// lastLines lấy n dòng cuối (không rỗng) của file log để báo lỗi
func lastLines(path string, n int) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var out []string
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	for i := len(lines) - 1; i >= 0 && len(out) < n; i-- {
		if l := strings.TrimSpace(lines[i]); l != "" {
			out = append([]string{l}, out...)
		}
	}
	return strings.Join(out, " | ")
}
