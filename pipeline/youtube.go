package pipeline

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var ytPercentRe = regexp.MustCompile(`\[download\]\s+([\d.]+)%`)

// JSRuntime tìm trình chạy JavaScript mà yt-dlp cần để giải mã link YouTube (deno, node hoặc bun)
func JSRuntime() (name, path string) {
	for _, n := range []string{"deno", "node", "bun"} {
		if p, err := exec.LookPath(n); err == nil {
			return n, p
		}
	}
	return "", ""
}

// YTSetupHint là cách khắc phục khi yt-dlp thiếu bộ giải mã JS của YouTube
const YTSetupHint = "Cài Node.js (nodejs.org) hoặc Deno, rồi mở CMD chạy: pip install -U \"yt-dlp[default]\""

// DownloadYouTube tải video từ link (YouTube hoặc trang yt-dlp hỗ trợ) về outDir dưới dạng .mp4
// bằng yt-dlp (python -m yt_dlp), rồi trả về đường dẫn file đã tải.
func DownloadYouTube(url, outDir, ffmpegPath string, logFn func(string, string), progressFn func(int)) (string, error) {
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return "", fmt.Errorf("không tạo được thư mục tải về: %v", err)
	}
	args := []string{"-m", "yt_dlp",
		"--no-playlist",
		// Ưu tiên mp4 (H.264) + m4a để ghép không phải encode lại
		"-f", "bv*[ext=mp4]+ba[ext=m4a]/b[ext=mp4]/bv*+ba/b",
		"--merge-output-format", "mp4",
		"-o", filepath.Join(outDir, "%(title).120B [%(id)s].%(ext)s"),
		"--print", "after_move:filepath",
		"--progress", "--newline",
	}
	// ffmpeg đi kèm app (không nằm trong PATH) -> chỉ cho yt-dlp để ghép hình + tiếng
	if strings.ContainsAny(ffmpegPath, `/\`) {
		if abs, err := filepath.Abs(ffmpegPath); err == nil {
			args = append(args, "--ffmpeg-location", abs)
		}
	}
	// YouTube bắt giải mã JS; yt-dlp chỉ tự dùng deno nên chỉ rõ runtime tìm được
	if name, p := JSRuntime(); name != "" {
		args = append(args, "--js-runtimes", name+":"+p)
	}
	args = append(args, url)

	cmd := NewCmd("python", args...)
	// Tên video tiếng Việt/Trung: buộc Python in UTF-8 thay vì codepage của Windows
	cmd.Env = append(os.Environ(), "PYTHONUTF8=1", "PYTHONIOENCODING=utf-8")
	pr, pw, err := os.Pipe()
	if err != nil {
		return "", err
	}
	cmd.Stdout = pw
	cmd.Stderr = pw
	if err := cmd.Start(); err != nil {
		pw.Close()
		pr.Close()
		return "", fmt.Errorf("không chạy được yt-dlp (cần Python + `pip install yt-dlp`): %v", err)
	}
	pw.Close()

	var outPath string
	var errLines []string
	lastPct := -1
	sc := bufio.NewScanner(pr)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if m := ytPercentRe.FindStringSubmatch(line); m != nil {
			if f, err := strconv.ParseFloat(m[1], 64); err == nil && int(f) != lastPct {
				lastPct = int(f)
				progressFn(lastPct)
			}
			continue
		}
		if line == "" {
			continue
		}
		// Chỉ kiểm tra dòng trông như đường dẫn file kết quả (FileExists panic với chuỗi không phải path)
		if filepath.IsAbs(line) && strings.EqualFold(filepath.Ext(line), ".mp4") && FileExists(line) {
			outPath = line
			continue
		}
		errLines = append(errLines, line) // ERROR/WARNING/traceback của yt-dlp hoặc Python
	}
	pr.Close()
	waitErr := cmd.Wait()

	if waitErr != nil || outPath == "" {
		if len(errLines) > 6 {
			errLines = errLines[len(errLines)-6:]
		}
		msg := strings.Join(errLines, "\n")
		if strings.Contains(msg, "No module named") {
			msg += "\n(Chưa cài yt-dlp: chạy `pip install -U \"yt-dlp[default]\"`)"
		} else if strings.Contains(msg, "JavaScript runtime") || strings.Contains(msg, "challenge") || strings.Contains(msg, "403") {
			msg += "\n(Thiếu bộ giải mã YouTube: " + YTSetupHint + ")"
		}
		return "", fmt.Errorf("tải video thất bại: %v\n%s", waitErr, msg)
	}
	for _, w := range errLines {
		if strings.HasPrefix(w, "WARNING") {
			logFn("warning", w)
		}
	}
	return outPath, nil
}
