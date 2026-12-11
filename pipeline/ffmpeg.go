package pipeline

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"video-translator-pro/config"
)

// getAudioDurationMs dùng ffprobe để đọc thời lượng thực tế của file audio (ms)
func getAudioDurationMs(filePath string, ffmpegPath string) (int64, error) {
	return getAudioDurationMsWithProbe(filePath, ffmpegPath, "")
}

// getAudioDurationMsWithProbe giống getAudioDurationMs nhưng nhận thêm ffprobePath tường minh.
// Nếu ffprobePath rỗng → tự suy ra từ thư mục ffmpeg như trước.
func getAudioDurationMsWithProbe(filePath string, ffmpegPath string, ffprobePath string) (int64, error) {
	if ffprobePath == "" {
		// Suy ra đường dẫn ffprobe từ ffmpeg
		ffprobePath = "ffprobe"
		if ffmpegPath != "" && ffmpegPath != "ffmpeg" {
			dir := filepath.Dir(ffmpegPath)
			candidate := filepath.Join(dir, "ffprobe")
			if strings.HasSuffix(strings.ToLower(ffmpegPath), ".exe") {
				candidate = filepath.Join(dir, "ffprobe.exe")
			}
			if FileExists(candidate) {
				ffprobePath = candidate
			}
		}
	}

	cmd := NewCmd(ffprobePath,
		"-v", "error",
		"-show_entries", "format=duration",
		"-of", "default=noprint_wrappers=1:nokey=1",
		filePath,
	)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return 0, fmt.Errorf("ffprobe error: %v - %s", err, string(output))
	}

	durationStr := strings.TrimSpace(string(output))
	durationSec, err := strconv.ParseFloat(durationStr, 64)
	if err != nil {
		return 0, fmt.Errorf("failed to parse duration '%s': %v", durationStr, err)
	}

	return int64(durationSec * 1000), nil
}

// buildAtempoFilter tạo chuỗi filter atempo.
// Một atempo chỉ xử lý tốt trong khoảng [0.5, 2.0], nên tốc độ lớn hơn được
// tách thành nhiều atempo nối tiếp để giọng không bị méo.
func buildAtempoFilter(speed float64) string {
	if speed < 0.5 {
		speed = 0.5
	}
	if speed > 8.0 {
		speed = 8.0
	}

	var parts []string
	for speed > 2.0 {
		parts = append(parts, "atempo=2.0")
		speed /= 2.0
	}
	for speed < 0.5 {
		parts = append(parts, "atempo=0.5")
		speed /= 0.5
	}
	parts = append(parts, fmt.Sprintf("atempo=%.4f", speed))
	return strings.Join(parts, ",")
}

// speedBudget trả về thời lượng cho phép (ms) và tốc độ tua tối đa đã cấu hình cho một đoạn giọng đọc.
// Thời lượng cho phép = độ dài dòng phụ đề, cộng thêm khoảng lặng phía sau nếu người dùng cho phép
// giọng đọc tràn sang.
func speedBudget(seg TTSSegment, cfg *config.AppConfig) (budget int64, maxSpeed float64) {
	budget = seg.DurationMs
	if cfg.TTSAllowOverflow {
		budget += seg.SlackMs
	}
	maxSpeed = cfg.TTSMaxSpeed
	if maxSpeed < 1.0 {
		maxSpeed = 1.6
	}
	return budget, maxSpeed
}

// fitSpeed tính hệ số tua cho một đoạn giọng đọc.
// Trả về 1.0 nếu không cần chỉnh.
func fitSpeed(seg TTSSegment, cfg *config.AppConfig) float64 {
	if seg.ActualMs <= 0 {
		return 1.0
	}

	budget, maxSpeed := speedBudget(seg, cfg)
	if budget <= 0 {
		return 1.0
	}

	// Giọng đọc vừa hoặc ngắn hơn slot -> giữ nguyên, không kéo dãn.
	if seg.ActualMs <= budget {
		return 1.0
	}

	speed := float64(seg.ActualMs) / float64(budget)
	if math.Abs(speed-1.0) <= 0.05 {
		return 1.0
	}

	if speed > maxSpeed {
		speed = maxSpeed
	}
	return speed
}

// stillOverflowsAtMaxSpeed kiểm tra một đoạn giọng đọc có còn tràn khung giờ hay không
// SAU KHI đã tăng tốc tối đa (fitSpeed ghim ở TTSMaxSpeed). Nếu còn tràn, trả về số ms
// dư ra (overBudgetMs > 0) và khung giờ cho phép (budgetMs) — dùng để quyết định có cần
// rút ngắn văn bản và tạo lại giọng đọc hay không.
func stillOverflowsAtMaxSpeed(seg TTSSegment, cfg *config.AppConfig) (overBudgetMs int64, budgetMs int64) {
	budgetMs = seg.DurationMs
	if cfg.TTSAllowOverflow {
		budgetMs += seg.SlackMs
	}
	if budgetMs <= 0 || seg.ActualMs <= 0 {
		return 0, budgetMs
	}

	speed := fitSpeed(seg, cfg)
	effectiveMs := int64(float64(seg.ActualMs) / speed)
	if effectiveMs > budgetMs {
		return effectiveMs - budgetMs, budgetMs
	}
	return 0, budgetMs
}

// burnSubStyle là kiểu chữ khi đốt cứng phụ đề (Arial có đủ dấu tiếng Việt)
const burnSubStyle = "Fontname=Arial,FontSize=20,BorderStyle=1,Outline=1.5,Shadow=0,MarginV=18"

// MixAudio lấy video gốc + các đoạn TTS và ghép lại thành video hoàn chỉnh.
// subtitlePath là file .srt bản dịch, chỉ dùng khi cfg.SubtitleMode là "soft" (gắn kèm, bật/tắt được
// trong trình phát) hoặc "burn" (đốt cứng vào hình, phải encode lại video). Mặc định "none": không gắn.
func MixAudio(videoPath string, segments []TTSSegment, outputPath string, workspace string, subtitlePath string, cfg *config.AppConfig, logFn func(string, string)) error {
	logFn("step", "Đang ghép âm thanh thuyết minh vào video gốc")

	ffmpegPath := cfg.FFmpegPath
	if ffmpegPath == "" {
		ffmpegPath = "ffmpeg"
	}

	if len(segments) == 0 {
		cmd := NewCmd(ffmpegPath, "-y", "-i", videoPath, "-c", "copy", outputPath)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("copy error: %v", err)
		}
		return nil
	}

	// Chia thành từng batch nhỏ (40 segment/batch) để tránh command line quá dài
	batchSize := 40
	var batchOutputs []string

	for i := 0; i < len(segments); i += batchSize {
		end := i + batchSize
		if end > len(segments) {
			end = len(segments)
		}
		batch := segments[i:end]

		batchOut := filepath.Join(workspace, fmt.Sprintf("batch_%d.wav", i/batchSize))

		args := []string{"-y"}
		for _, seg := range batch {
			args = append(args, "-i", seg.Path)
		}

		var filterBuilder strings.Builder
		var mixInputs []string

		for j, seg := range batch {
			// Thời lượng thực tế đã được đo sẵn lúc tạo giọng (tts.go).
			// Chỉ gọi ffprobe khi thiếu (vd: segment lấy từ state cũ).
			if seg.ActualMs <= 0 {
				if ms, err := getAudioDurationMsWithProbe(seg.Path, ffmpegPath, cfg.FFprobePath); err == nil {
					seg.ActualMs = ms
				}
			}

			speed := fitSpeed(seg, cfg)
			if speed != 1.0 {
				atempoFilter := buildAtempoFilter(speed)
				filterBuilder.WriteString(fmt.Sprintf("[%d:a]%s,adelay=%d|%d[a%d];\n", j, atempoFilter, seg.DelayMs, seg.DelayMs, j))
			} else {
				// Chỉ delay, không cần chỉnh tốc độ
				filterBuilder.WriteString(fmt.Sprintf("[%d:a]adelay=%d|%d[a%d];\n", j, seg.DelayMs, seg.DelayMs, j))
			}
			mixInputs = append(mixInputs, fmt.Sprintf("[a%d]", j))
		}

		filterBuilder.WriteString(fmt.Sprintf("%samix=inputs=%d:dropout_transition=0:normalize=0[out_a]", strings.Join(mixInputs, ""), len(batch)))

		args = append(args,
			"-filter_complex", filterBuilder.String(),
			"-map", "[out_a]",
			"-c:a", "pcm_s16le",
			batchOut,
		)

		cmd := NewCmd(ffmpegPath, args...)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("batch mixing error at chunk %d: %v\n%s", i/batchSize, err, string(out))
		}
		batchOutputs = append(batchOutputs, batchOut)
	}

	// Ghép tất cả batch outputs với video gốc
	args := []string{"-y", "-i", videoPath}
	for _, bout := range batchOutputs {
		args = append(args, "-i", bout)
	}

	origVol := cfg.OriginalVolume
	if origVol <= 0 {
		origVol = 0.15
	}
	voiceVol := cfg.VoiceVolume
	if voiceVol <= 0 {
		voiceVol = 1.0
	}

	var finalFilter strings.Builder

	// Gộp toàn bộ batch giọng đọc thành một luồng [voice] duy nhất
	var voiceInputs []string
	for i := range batchOutputs {
		voiceInputs = append(voiceInputs, fmt.Sprintf("[%d:a]", i+1))
	}
	if len(batchOutputs) == 1 {
		finalFilter.WriteString(fmt.Sprintf("%svolume=%.3f[voice];\n", voiceInputs[0], voiceVol))
	} else {
		finalFilter.WriteString(fmt.Sprintf("%samix=inputs=%d:dropout_transition=0:normalize=0,volume=%.3f[voice];\n",
			strings.Join(voiceInputs, ""), len(batchOutputs), voiceVol))
	}

	if cfg.DuckingEnabled {
		// Ducking: âm thanh gốc tự động nhỏ lại đúng lúc có giọng thuyết minh,
		// và trở lại bình thường ở đoạn không có lời -> nhạc nền vẫn nghe rõ.
		finalFilter.WriteString("[voice]asplit=2[voice_out][voice_key];\n")
		finalFilter.WriteString("[0:a]aformat=sample_fmts=fltp:sample_rates=44100:channel_layouts=stereo[orig];\n")
		finalFilter.WriteString("[voice_key]aformat=sample_fmts=fltp:sample_rates=44100:channel_layouts=stereo[key];\n")
		finalFilter.WriteString("[orig][key]sidechaincompress=threshold=0.02:ratio=12:attack=20:release=400:makeup=1[ducked];\n")
		finalFilter.WriteString(fmt.Sprintf("[ducked]volume=%.3f[a0];\n", origVol))
		finalFilter.WriteString("[a0][voice_out]amix=inputs=2:duration=first:dropout_transition=0:normalize=0[out_a]")
	} else {
		finalFilter.WriteString(fmt.Sprintf("[0:a]volume=%.3f[a0];\n", origVol))
		finalFilter.WriteString("[a0][voice]amix=inputs=2:duration=first:dropout_transition=0:normalize=0[out_a]")
	}

	videoMap := "0:v"
	videoCodec := []string{"-c:v", "copy"}
	var subArgs []string
	cmdDir := ""
	subMode := cfg.SubtitleMode
	if subtitlePath == "" || !FileExists(subtitlePath) {
		subMode = "none"
	}
	switch subMode {
	case "soft":
		logFn("info", "Gắn phụ đề bản dịch vào video (phụ đề mềm, có thể bật/tắt trong trình phát)")
		args = append(args, "-i", subtitlePath)
		subArgs = []string{"-map", fmt.Sprintf("%d:s", len(batchOutputs)+1), "-c:s", "mov_text"}
	case "burn":
		logFn("info", "Đốt cứng phụ đề vào hình (phải encode lại video nên sẽ lâu hơn)")
		// Bộ lọc subtitles khó escape đường dẫn Windows (ổ đĩa "C:", dấu \) -> chép file vào workspace
		// rồi chạy ffmpeg ngay trong thư mục đó để chỉ cần tên file trần.
		data, err := os.ReadFile(subtitlePath)
		if err != nil {
			return fmt.Errorf("không đọc được file phụ đề: %v", err)
		}
		if err := os.WriteFile(filepath.Join(workspace, "subs.srt"), data, 0644); err != nil {
			return fmt.Errorf("không chép được file phụ đề: %v", err)
		}
		finalFilter.WriteString(";\n[0:v]subtitles=subs.srt:force_style='" + burnSubStyle + "'[vout]")
		videoMap = "[vout]"
		videoCodec = []string{"-c:v", "libx264", "-preset", "veryfast", "-crf", "20", "-pix_fmt", "yuv420p"}
		cmdDir = workspace
		// Đường dẫn ffmpeg tương đối sẽ hỏng khi đổi thư mục chạy -> chuyển thành tuyệt đối
		if strings.ContainsAny(ffmpegPath, `/\`) {
			if abs, err := filepath.Abs(ffmpegPath); err == nil {
				ffmpegPath = abs
			}
		}
	}

	args = append(args,
		"-filter_complex", finalFilter.String(),
		"-map", videoMap,
		"-map", "[out_a]",
	)
	args = append(args, videoCodec...)
	args = append(args, "-c:a", "aac")
	args = append(args, subArgs...)
	args = append(args, "-y", outputPath)

	cmd := NewCmd(ffmpegPath, args...)
	cmd.Dir = cmdDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("FFmpeg mixing error: %v\n%s", err, string(output))
	}

	return nil
}
