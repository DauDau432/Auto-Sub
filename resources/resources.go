// Package resources quản lý các công cụ và model mà app tự tải về
// (whisper.cpp, ffmpeg, model Whisper) trong thư mục dữ liệu của app:
//
//	<base>\tools\whisper-cpu\   whisper-cli.exe + DLL (bản CPU)
//	<base>\tools\whisper-cuda\  whisper-cli.exe + DLL (bản GPU NVIDIA)
//	<base>\tools\ffmpeg\        ffmpeg.exe, ffprobe.exe + DLL
//	<base>\models\              ggml-*.bin
//	<base>\tools\llama\          llama-server.exe + DLL (dịch trên máy)
//	<base>\llm\                 model dịch *.gguf
package resources

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	GroupWhisper  = "whisper"
	GroupFFmpeg   = "ffmpeg"
	GroupModel    = "model"
	GroupLLM      = "llm"       // bộ chạy model dịch (llama.cpp)
	GroupLLMModel = "llm-model" // model dịch .gguf
)

// Item là một tài nguyên có thể tải về
type Item struct {
	ID     string   `json:"id"`
	Group  string   `json:"group"`
	Name   string   `json:"name"`
	Desc   string   `json:"desc"`
	SizeMB int      `json:"size_mb"` // dung lượng tải về (xấp xỉ)
	URL    string   `json:"-"`
	Dir    string   `json:"-"` // thư mục chứa, tương đối so với base
	File   string   `json:"-"` // file chính (model .bin hoặc exe chính trong zip)
	Zip    bool     `json:"-"`
	Keep   []string `json:"-"` // các exe cần giữ lại khi giải nén (DLL luôn được giữ)
}

// Phiên bản whisper.cpp được ghim để mọi máy dùng cùng một bản đã thử
const whisperRelease = "https://github.com/ggml-org/whisper.cpp/releases/download/b5907/"

const hfModels = "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/"

// Phiên bản llama.cpp được ghim (bản Vulkan: chạy được trên card NVIDIA/AMD/Intel, không có GPU thì tự dùng CPU)
const llamaRelease = "https://github.com/ggml-org/llama.cpp/releases/download/b13146/"

// Catalog là danh sách mọi tài nguyên app biết cách tải
var Catalog = []Item{
	{ID: "whisper-cuda", Group: GroupWhisper, Name: "Whisper (GPU NVIDIA)",
		Desc: "Nhận diện giọng nói bằng card NVIDIA (CUDA 12), nhanh gấp nhiều lần CPU", SizeMB: 701,
		URL: whisperRelease + "whisper-bin-win-cuda-12.4.0-x64.zip", Dir: "tools/whisper-cuda",
		File: "whisper-cli.exe", Zip: true, Keep: []string{"whisper-cli.exe"}},
	{ID: "whisper-cpu", Group: GroupWhisper, Name: "Whisper (CPU)",
		Desc: "Nhận diện giọng nói bằng CPU, dùng cho máy không có card NVIDIA", SizeMB: 8,
		URL: whisperRelease + "whisper-bin-x64.zip", Dir: "tools/whisper-cpu",
		File: "whisper-cli.exe", Zip: true, Keep: []string{"whisper-cli.exe"}},
	{ID: "ffmpeg", Group: GroupFFmpeg, Name: "FFmpeg",
		Desc: "Tách âm thanh, đo thời lượng và ghép giọng thuyết minh vào video", SizeMB: 88,
		URL: "https://github.com/BtbN/FFmpeg-Builds/releases/download/latest/ffmpeg-master-latest-win64-gpl-shared.zip",
		Dir: "tools/ffmpeg", File: "ffmpeg.exe", Zip: true, Keep: []string{"ffmpeg.exe", "ffprobe.exe"}},
	model("tiny", "Tiny", "Rất nhẹ, kém chính xác", 74),
	model("base", "Base", "Nhẹ, nhanh", 141),
	model("small", "Small", "Cân bằng tốc độ và độ chính xác", 465),
	model("medium", "Medium", "Chính xác, chạy chậm nếu không có GPU", 1463),
	model("large-v3-turbo", "Large v3 Turbo", "Gần bằng Large v3 nhưng nhanh hơn nhiều (nên dùng nếu có GPU)", 1549),
	model("large-v3", "Large v3", "Chính xác nhất, rất nặng", 2952),
	{ID: "llama", Group: GroupLLM, Name: "llama.cpp",
		Desc: "Chạy model dịch ngay trên máy, dùng card đồ họa nếu có (Vulkan), không thì CPU", SizeMB: 37,
		URL: llamaRelease + "llama-b13146-bin-win-vulkan-x64.zip", Dir: "tools/llama",
		File: "llama-server.exe", Zip: true, Keep: []string{"llama-server.exe"}},
	llm("qwen3.5-4b", "Qwen3.5 4B", "Nhẹ, nhanh; hợp máy không có card rời hoặc card dưới 6 GB", 2613,
		"https://huggingface.co/unsloth/Qwen3.5-4B-GGUF/resolve/main/Qwen3.5-4B-Q4_K_M.gguf"),
	llm("qwen3.5-9b", "Qwen3.5 9B", "Dịch chuẩn và tự nhiên hơn, cần card đồ họa ~8 GB (chạy CPU rất chậm)", 5417,
		"https://huggingface.co/unsloth/Qwen3.5-9B-GGUF/resolve/main/Qwen3.5-9B-Q4_K_M.gguf"),
}

// DefaultModel là model dùng khi cấu hình chưa chọn hoặc chọn sai
const DefaultModel = "base"

func model(id, name, desc string, sizeMB int) Item {
	return Item{ID: id, Group: GroupModel, Name: name, Desc: desc, SizeMB: sizeMB,
		URL: hfModels + "ggml-" + id + ".bin", Dir: "models", File: "ggml-" + id + ".bin"}
}

func llm(id, name, desc string, sizeMB int, url string) Item {
	return Item{ID: id, Group: GroupLLMModel, Name: name, Desc: desc, SizeMB: sizeMB,
		URL: url, Dir: "llm", File: url[strings.LastIndex(url, "/")+1:]}
}

// Get tìm tài nguyên theo ID
func Get(id string) (Item, bool) {
	for _, it := range Catalog {
		if it.ID == id {
			return it, true
		}
	}
	return Item{}, false
}

// Path là đường dẫn file chính của tài nguyên
func Path(base string, it Item) string {
	return filepath.Join(base, filepath.FromSlash(it.Dir), it.File)
}

// Installed cho biết tài nguyên đã được tải về chưa
func Installed(base string, it Item) bool {
	info, err := os.Stat(Path(base, it))
	return err == nil && !info.IsDir()
}

// Remove xóa tài nguyên đã tải
func Remove(base string, it Item) error {
	if it.Zip {
		return os.RemoveAll(filepath.Join(base, filepath.FromSlash(it.Dir)))
	}
	err := os.Remove(Path(base, it))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// Download tải tài nguyên về base. progress(done, total) được gọi trong lúc tải;
// total = -1 nếu server không báo dung lượng. Hủy bằng ctx.
func Download(ctx context.Context, base string, it Item, progress func(done, total int64)) error {
	tmpDir := filepath.Join(base, "downloads")
	if err := os.MkdirAll(tmpDir, 0755); err != nil {
		return err
	}
	part := filepath.Join(tmpDir, it.ID+".part")
	defer os.Remove(part)

	if err := fetch(ctx, it.URL, part, progress); err != nil {
		return err
	}

	dest := filepath.Join(base, filepath.FromSlash(it.Dir))
	if !it.Zip {
		if err := os.MkdirAll(dest, 0755); err != nil {
			return err
		}
		return os.Rename(part, Path(base, it))
	}

	// Giải nén vào thư mục tạm rồi mới thay thư mục cũ, để lỗi giữa chừng không làm hỏng bản đang dùng
	staging := dest + ".new"
	os.RemoveAll(staging)
	if err := extract(part, staging, it.Keep); err != nil {
		os.RemoveAll(staging)
		return err
	}
	if _, err := os.Stat(filepath.Join(staging, it.File)); err != nil {
		os.RemoveAll(staging)
		return fmt.Errorf("gói tải về không có %s", it.File)
	}
	if err := os.RemoveAll(dest); err != nil {
		os.RemoveAll(staging)
		return err
	}
	return os.Rename(staging, dest)
}

// stallTimeout: không nhận được byte nào trong khoảng này thì coi như kết nối bị treo và nối lại
var stallTimeout = 30 * time.Second

// fetch tải url vào outPath. Kết nối bị treo hoặc đứt giữa chừng thì tự nối lại và tải tiếp
// từ chỗ đã có (HTTP Range); bỏ cuộc sau 5 lần liên tiếp không tải thêm được gì.
func fetch(ctx context.Context, url, outPath string, progress func(done, total int64)) error {
	f, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer f.Close()
	pw := &progressWriter{total: -1, fn: progress}
	for fails := 0; ; {
		before := pw.done
		err := fetchFrom(ctx, url, f, pw)
		if err == nil {
			break
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if _, ok := err.(httpStatusError); ok {
			return err
		}
		if pw.done > before {
			fails = 0
		}
		if fails++; fails >= 5 {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(fails) * 2 * time.Second):
		}
	}
	if err := f.Close(); err != nil {
		return err
	}
	if progress != nil {
		progress(pw.done, pw.total)
	}
	return nil
}

type httpStatusError struct{ status string }

func (e httpStatusError) Error() string { return "máy chủ trả về " + e.status }

// fetchFrom tải một lượt, nối tiếp vào f từ byte pw.done
func fetchFrom(parent context.Context, url string, f *os.File, pw *progressWriter) error {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	watchdog := time.AfterFunc(stallTimeout, cancel)
	defer watchdog.Stop()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	if pw.done > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", pw.done))
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return stalled(parent, ctx, err)
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusOK:
		// Lượt đầu, hoặc server không hỗ trợ tải tiếp: ghi lại từ đầu
		if pw.done > 0 {
			if err := f.Truncate(0); err != nil {
				return err
			}
			if _, err := f.Seek(0, io.SeekStart); err != nil {
				return err
			}
			pw.done = 0
		}
		pw.total = resp.ContentLength
	case resp.StatusCode == http.StatusPartialContent && pw.done > 0:
	case resp.StatusCode >= 500:
		return fmt.Errorf("máy chủ trả về %s", resp.Status)
	default:
		return httpStatusError{resp.Status}
	}

	body := &watchedReader{r: resp.Body, watchdog: watchdog}
	if _, err := io.Copy(io.MultiWriter(f, pw), body); err != nil {
		return stalled(parent, ctx, err)
	}
	if pw.total > 0 && pw.done != pw.total {
		return fmt.Errorf("tải thiếu dữ liệu (%d/%d byte)", pw.done, pw.total)
	}
	return nil
}

// stalled đổi lỗi do watchdog cắt kết nối thành thông báo dễ hiểu
func stalled(parent, ctx context.Context, err error) error {
	if parent.Err() == nil && ctx.Err() != nil {
		return fmt.Errorf("không nhận được dữ liệu trong %v", stallTimeout)
	}
	return err
}

// watchedReader gia hạn watchdog mỗi khi nhận được dữ liệu
type watchedReader struct {
	r        io.Reader
	watchdog *time.Timer
}

func (w *watchedReader) Read(p []byte) (int, error) {
	n, err := w.r.Read(p)
	if n > 0 {
		w.watchdog.Reset(stallTimeout)
	}
	return n, err
}

type progressWriter struct {
	done, total int64
	last        time.Time
	fn          func(done, total int64)
}

func (p *progressWriter) Write(b []byte) (int, error) {
	p.done += int64(len(b))
	if p.fn != nil && time.Since(p.last) > 250*time.Millisecond {
		p.last = time.Now()
		p.fn(p.done, p.total)
	}
	return len(b), nil
}

// extract giải nén các file .dll và các exe trong keep ra thẳng destDir (bỏ thư mục con trong zip)
func extract(zipPath, destDir string, keep []string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("file tải về bị hỏng: %w", err)
	}
	defer zr.Close()
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return err
	}
	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		name := filepath.Base(filepath.FromSlash(f.Name))
		if !wanted(name, keep) {
			continue
		}
		if err := extractFile(f, filepath.Join(destDir, name)); err != nil {
			return err
		}
	}
	return nil
}

func wanted(name string, keep []string) bool {
	lower := strings.ToLower(name)
	if strings.HasSuffix(lower, ".dll") {
		return true
	}
	for _, k := range keep {
		if strings.EqualFold(name, k) {
			return true
		}
	}
	return false
}

func extractFile(f *zip.File, outPath string) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	out, err := os.Create(outPath)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, rc)
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	return err
}
