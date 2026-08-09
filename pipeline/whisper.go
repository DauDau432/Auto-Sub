package pipeline

import (
	"fmt"
	"path/filepath"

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

	args := []string{"-m", modelFile, "-f", audioPath, "-osrt", "-l", srcLang, "-nf", "-ml", "100"}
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

	return expectedSRTPath, nil
}
