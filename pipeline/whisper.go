package pipeline

import (
	"fmt"
	"path/filepath"
	"strings"

	"video-translator-pro/config"
)

// hasCUDABackend kiểm tra file ggml-cuda.dll có cạnh whisper-cli.exe không.
// whisper-cli tự load backend CUDA khi tìm thấy DLL này → không cần flag thêm.
// Nếu không có, truyền -ng để tránh cảnh báo "no GPU backend" trong log.
func hasCUDABackend(whisperPath string) bool {
	dir := filepath.Dir(whisperPath)
	return FileExists(filepath.Join(dir, "ggml-cuda.dll"))
}

// ExtractAudio extracts a 16kHz mono WAV file from the video using FFmpeg
func ExtractAudio(videoPath string, workspace string, ffmpegPath string) (string, error) {
	if !FileExists(videoPath) {
		return "", fmt.Errorf("video file not found: %s", videoPath)
	}

	audioPath := filepath.Join(workspace, "audio.wav")
	if ffmpegPath == "" {
		ffmpegPath = "ffmpeg"
	}

	// Command: ffmpeg -i input.mp4 -vn -ar 16000 -ac 1 -c:a pcm_s16le audio.wav -y
	cmd := NewCmd(ffmpegPath, "-i", videoPath, "-vn", "-ar", "16000", "-ac", "1", "-c:a", "pcm_s16le", audioPath, "-y")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("ffmpeg extract error: %v\nOutput: %s", err, string(output))
	}

	return audioPath, nil
}

// RunWhisper runs whisper.cpp CLI on the extracted audio and returns the path to the generated SRT
func RunWhisper(audioPath string, srcLang string, workspace string, cfg *config.AppConfig, logFn func(string, string)) (string, error) {
	if cfg.WhisperPath == "" {
		return "", fmt.Errorf("whisper path is not configured")
	}

	if cfg.WhisperModelPath == "" {
		return "", fmt.Errorf("whisper model path is not configured")
	}
	modelFile := cfg.WhisperModelPath

	// Ưu tiên GPU nếu có ggml-cuda.dll cạnh whisper-cli; fallback CPU nếu không có.
	useGPU := hasCUDABackend(cfg.WhisperPath)
	if useGPU {
		logFn("step", fmt.Sprintf("Đang nhận diện giọng nói bằng Whisper (Model: %s) [GPU]", filepath.Base(modelFile)))
	} else {
		logFn("step", fmt.Sprintf("Đang nhận diện giọng nói bằng Whisper (Model: %s) [CPU]", filepath.Base(modelFile)))
	}

	// -sow: không cắt giữa từ; -mc 0: không lấy câu trước làm gợi ý → tránh Whisper kẹt vòng lặp lặp câu.
	args := []string{"-m", modelFile, "-f", audioPath, "-osrt", "-l", srcLang, "-nf", "-ml", "100", "-sow", "-mc", "0"}
	if !useGPU {
		args = append(args, "-ng") // không có GPU backend → tắt tường minh để tránh lỗi/cảnh báo
	}
	cmd := NewCmd(cfg.WhisperPath, args...)
	
	// Whisper usually saves output as audio.wav.srt in the same dir as the input file
	expectedSRTPath := audioPath + ".srt"

	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("whisper CLI error: %v\nOutput: %s", err, string(output))
	}

	if !FileExists(expectedSRTPath) {
		return "", fmt.Errorf("whisper completed but SRT file not found at: %s\nLog: %s", expectedSRTPath, string(output))
	}

	// Whisper hay "bịa" lặp đi lặp lại một câu khi gặp nhạc nền → bỏ các câu lặp.
	if entries, err := ParseSRT(expectedSRTPath); err == nil {
		changed := false
		for i := range entries {
			if c := collapseRepeats(entries[i].Text); c != entries[i].Text {
				entries[i].Text = c
				changed = true
			}
		}
		cleaned := dropRepeatedLines(entries)
		if len(cleaned) < len(entries) {
			logFn("info", fmt.Sprintf("Bỏ %d dòng Whisper lặp lại (thường do nhạc nền)", len(entries)-len(cleaned)))
			changed = true
		}
		if changed {
			if err := WriteSRT(expectedSRTPath, cleaned); err != nil {
				return "", err
			}
		}
	}

	return expectedSRTPath, nil
}

// dropRepeatedLines gộp các chuỗi từ 3 dòng liên tiếp trùng nội dung trở lên
// (dấu hiệu Whisper bịa lời khi gặp nhạc) thành 1 dòng duy nhất. Lặp 2 lần vẫn giữ.
func dropRepeatedLines(entries []SubtitleEntry) []SubtitleEntry {
	out := make([]SubtitleEntry, 0, len(entries))
	for i := 0; i < len(entries); {
		j := i + 1
		key := strings.TrimSpace(entries[i].Text)
		for j < len(entries) && strings.TrimSpace(entries[j].Text) == key {
			j++
		}
		if j-i >= 3 {
			out = append(out, entries[i])
		} else {
			out = append(out, entries[i:j]...)
		}
		i = j
	}
	return out
}

// collapseRepeats rút gọn cụm 1–4 ký tự lặp liên tiếp từ 4 lần trở lên trong một dòng
// (vd "偶像偶像偶像偶像…" → "偶像偶像"). Dòng như vậy là Whisper bịa và làm LLM dịch bị kẹt.
func collapseRepeats(s string) string {
	r := []rune(s)
	for n := 1; n <= 4; n++ {
		out := make([]rune, 0, len(r))
		for i := 0; i < len(r); {
			k := 1
			for i+(k+1)*n <= len(r) && string(r[i+k*n:i+(k+1)*n]) == string(r[i:i+n]) {
				k++
			}
			if k >= 4 {
				out = append(out, r[i:i+2*n]...)
				i += k * n
			} else {
				out = append(out, r[i])
				i++
			}
		}
		r = out
	}
	return string(r)
}
