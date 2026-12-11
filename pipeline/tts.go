package pipeline

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"video-translator-pro/config"
)

type TTSSegment struct {
	Index        int    // Index dòng phụ đề (0-based)
	Voice        string // Giọng đã dùng
	Path         string
	DelayMs      int64
	DurationMs   int64 // Thời lượng cho phép (End - Start) của dòng phụ đề
	SlackMs      int64 // Khoảng lặng có thể mượn thêm từ dòng kế tiếp
	ActualMs     int64 // Thời lượng thực tế của file audio
	FromCache    bool
}

// TTSOptions gom các tham số điều khiển việc tạo giọng
type TTSOptions struct {
	Voice   string
	Rate    string
	Pitch   string
	Volume  string
	Engine  string
}

// resolveVoice chọn giọng phù hợp với ngôn ngữ đích
func resolveVoice(cfg *config.AppConfig, tgtLang string) string {
	voice := cfg.TTSVoice
	if voice == "" {
		voice = DefaultVoiceForLanguage(tgtLang)
	}
	if cfg.TTSEngine == "google" {
		if tgtLang == "" {
			return "vi"
		}
		return tgtLang
	}
	// Nếu giọng đang chọn không thuộc ngôn ngữ đích thì đổi sang giọng mặc định của ngôn ngữ đó
	if tgtLang != "" && !VoiceMatchesLanguage(voice, tgtLang) {
		voice = DefaultVoiceForLanguage(tgtLang)
	}
	return voice
}

// ttsCacheKey tạo khóa cache từ nội dung + toàn bộ tham số ảnh hưởng tới âm thanh.
// Đổi bất kỳ tham số nào (giọng, tốc độ, cao độ, âm lượng, engine, text) → khóa khác → tạo lại.
func ttsCacheKey(text string, opt TTSOptions) string {
	raw := strings.Join([]string{text, opt.Engine, opt.Voice, opt.Rate, opt.Pitch, opt.Volume}, "\x00")
	sum := sha1.Sum([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// synthesize gọi engine TTS tạo file audio tại outPath
func Synthesize(text string, opt TTSOptions, outPath string) ([]byte, error) {
	if opt.Engine == "edge" {
		args := []string{"-m", "edge_tts", "--text", text, "--voice", opt.Voice, "--write-media", outPath}
		if opt.Rate != "" {
			args = append(args, "--rate="+opt.Rate)
		}
		if opt.Pitch != "" && opt.Pitch != "+0Hz" {
			args = append(args, "--pitch="+opt.Pitch)
		}
		if opt.Volume != "" && opt.Volume != "+0%" {
			args = append(args, "--volume="+opt.Volume)
		}
		return NewCmd("python", args...).CombinedOutput()
	}
	pyScript := "import sys; from gtts import gTTS; gTTS(sys.argv[1], lang=sys.argv[2]).save(sys.argv[3])"
	return NewCmd("python", "-c", pyScript, text, opt.Voice, outPath).CombinedOutput()
}

// synthAttempts: Edge TTS giọng tiếng Việt hay trả "NoAudioReceived" ngẫu nhiên
// (đo được ~10–50% số lần gọi), nên thử lại nhiều lần, chờ tăng dần.
const synthAttempts = 6

func synthesizeWithRetry(text string, opt TTSOptions, outPath string) ([]byte, error) {
	var output []byte
	var err error
	for attempt := 1; attempt <= synthAttempts; attempt++ {
		output, err = Synthesize(text, opt, outPath)
		if err == nil && FileExists(outPath) {
			return output, nil
		}
		if err == nil {
			err = fmt.Errorf("edge-tts không tạo được file audio")
		}
		if attempt < synthAttempts {
			time.Sleep(time.Duration(attempt) * time.Second)
		}
	}
	return output, err
}

// computeSlack tính khoảng lặng giữa dòng i và dòng kế tiếp (ms).
// Cho phép giọng đọc tràn sang khoảng lặng thay vì phải tua nhanh.
func computeSlack(entries []SubtitleEntry, i int) int64 {
	if i+1 >= len(entries) {
		return 3000 // Dòng cuối: cho phép tràn 3 giây
	}
	end, err1 := ConvertSRTTimeToDuration(entries[i].End)
	nextStart, err2 := ConvertSRTTimeToDuration(entries[i+1].Start)
	if err1 != nil || err2 != nil {
		return 0
	}
	gap := nextStart.Milliseconds() - end.Milliseconds()
	if gap < 0 {
		return 0
	}
	return gap
}

// Ngưỡng gom dòng thành một "câu nói" (speech unit) trước khi đọc
const (
	unitMaxGapMs = 400   // hai dòng cách nhau quá khoảng này thì coi là ngắt hơi thật
	unitMaxMs    = 15000 // không gom một câu dài quá 15 giây
	unitMaxRunes = 250   // ... hoặc quá 250 ký tự
)

// soundTagRe khớp chú thích âm thanh kiểu [Nhạc], (tiếng cười), 【...】, （...） và ký hiệu nốt nhạc
var soundTagRe = regexp.MustCompile(`\[[^\]]*\]|\([^)]*\)|（[^）]*）|【[^】]*】|[♪♫]`)

// cleanForSpeech chuẩn bị văn bản cho TTS: bỏ ký tự CJK sót, bỏ chú thích âm thanh
// (không ai đọc to "[Nhạc]"), gộp xuống dòng và khoảng trắng thừa.
func cleanForSpeech(text string) string {
	t := StripCJK(text)
	t = soundTagRe.ReplaceAllString(t, " ")
	t = strings.Join(strings.Fields(t), " ")
	// Chỉ còn dấu câu (vd "..." hay "-") thì coi như rỗng
	if strings.IndexFunc(t, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }) < 0 {
		return ""
	}
	return t
}

// endsSentence cho biết văn bản đã kết thúc trọn câu (dấu chấm/hỏi/than/ba chấm), bỏ qua ngoặc/nháy đóng
func endsSentence(t string) bool {
	t = strings.TrimRight(t, " \"'”’»)]」』")
	if t == "" {
		return false
	}
	r := []rune(t)
	switch r[len(r)-1] {
	case '.', '!', '?', '…', '。', '！', '？':
		return true
	}
	return false
}

// groupSpeechUnits gom các dòng phụ đề liên tiếp thuộc cùng một câu (Whisper hay cắt ngang câu)
// thành một đơn vị đọc liền mạch, để TTS ngắt nghỉ theo câu thay vì theo dòng phụ đề.
// Trả về các đơn vị (Start của dòng đầu, End của dòng cuối, text đã làm sạch) và
// vị trí dòng đầu tiên của mỗi đơn vị trong entries. Dòng rỗng sau khi làm sạch bị bỏ qua.
func groupSpeechUnits(entries []SubtitleEntry) ([]SubtitleEntry, []int) {
	var units []SubtitleEntry
	var firstIdx []int
	var curStartMs, curEndMs int64
	open := false // đơn vị hiện tại còn có thể nối thêm

	for i, e := range entries {
		text := cleanForSpeech(e.Text)
		if text == "" {
			open = false
			continue
		}
		st, err1 := ConvertSRTTimeToDuration(e.Start)
		en, err2 := ConvertSRTTimeToDuration(e.End)
		timed := err1 == nil && err2 == nil

		if open && timed && len(units) > 0 {
			cur := &units[len(units)-1]
			gap := st.Milliseconds() - curEndMs
			if !endsSentence(cur.Text) && gap <= unitMaxGapMs &&
				en.Milliseconds()-curStartMs <= unitMaxMs &&
				len([]rune(cur.Text))+1+len([]rune(text)) <= unitMaxRunes {
				cur.Text += " " + text
				cur.End = e.End
				curEndMs = en.Milliseconds()
				continue
			}
		}

		units = append(units, SubtitleEntry{Index: e.Index, Start: e.Start, End: e.End, Text: text})
		firstIdx = append(firstIdx, i)
		curStartMs, curEndMs = st.Milliseconds(), en.Milliseconds()
		open = timed
	}

	// Câu bị cắt vì chạm giới hạn vẫn cần dấu kết để giọng đọc hạ giọng tự nhiên
	for k := range units {
		r := []rune(units[k].Text)
		if last := r[len(r)-1]; unicode.IsLetter(last) || unicode.IsDigit(last) {
			units[k].Text += "."
		}
	}
	return units, firstIdx
}

// GenerateTTS tạo giọng đọc cho từng câu nói (gom từ các dòng phụ đề liền mạch).
// Kết quả được cache theo nội dung + tham số giọng, nên chạy lại chỉ tạo phần thay đổi.
// st (có thể nil) được cập nhật trạng thái từng dòng để hiển thị/tạo lại sau này.
func GenerateTTS(entries []SubtitleEntry, tgtLang string, videoPath string, cfg *config.AppConfig, st *ProjectState, logFn func(string, string), progressFn func(int)) ([]TTSSegment, error) {
	if progressFn == nil {
		progressFn = func(int) {}
	}

	engineName := cfg.TTSEngine
	switch engineName {
	case "edge":
		engineName = "Microsoft Edge TTS"
	case "google":
		engineName = "Google Translate TTS"
	}

	cacheDir, err := TTSCacheDir(videoPath)
	if err != nil {
		return nil, fmt.Errorf("không tạo được thư mục cache: %v", err)
	}

	voice := resolveVoice(cfg, tgtLang)
	units, firstIdx := groupSpeechUnits(entries)
	logFn("tts", fmt.Sprintf("Đang tạo Thuyết minh cho %d dòng phụ đề (gom thành %d câu nói) bằng %s", len(entries), len(units), engineName))

	opt := TTSOptions{Voice: voice, Rate: cfg.TTSRate, Pitch: cfg.TTSPitch, Volume: cfg.TTSVolume, Engine: cfg.TTSEngine}

	var segments []TTSSegment
	var lineStates []LineState
	var mu sync.Mutex

	sem := make(chan struct{}, 5)
	var wg sync.WaitGroup

	totalEntries := len(units)
	completed := 0
	cacheHits := 0
	cleanTextByIndex := make(map[int]string, len(units))

	for u, entry := range units {
		i := firstIdx[u] // Index của segment = vị trí dòng phụ đề đầu tiên trong câu
		cleanText := entry.Text
		cleanTextByIndex[i] = cleanText

		slack := computeSlack(units, u)

		wg.Add(1)
		sem <- struct{}{}

		go func(index int, ent SubtitleEntry, ttsText string, slackMs int64) {
			defer wg.Done()
			defer func() { <-sem }()

			key := ttsCacheKey(ttsText, opt)
			segmentPath := filepath.Join(cacheDir, key+".mp3")

			fromCache := cfg.CacheEnabled && FileExists(segmentPath)
			var err error
			var output []byte

			if !fromCache {
				output, err = synthesizeWithRetry(ttsText, opt, segmentPath)
			}

			delay, _ := ConvertSRTTimeToDuration(ent.Start)
			endTime, _ := ConvertSRTTimeToDuration(ent.End)
			durationMs := endTime.Milliseconds() - delay.Milliseconds()
			if durationMs <= 0 {
				durationMs = 2000
			}

			mu.Lock()
			defer mu.Unlock()

			if err != nil {
				logFn("error", fmt.Sprintf("Lỗi tạo giọng dòng %d sau %d lần thử: %s", index+1, synthAttempts, ttsErrorSummary(err, output)))
				lineStates = append(lineStates, LineState{
					Index: index, Text: ttsText,
					Voice: opt.Voice, Status: "failed", Error: ttsErrorSummary(err, output),
				})
				return
			}

			actualMs, _ := getAudioDurationMsWithProbe(segmentPath, cfg.FFmpegPath, cfg.FFprobePath)

			segments = append(segments, TTSSegment{
				Index:      index,
				Voice:      opt.Voice,
				Path:       segmentPath,
				DelayMs:    delay.Milliseconds(),
				DurationMs: durationMs,
				SlackMs:    slackMs,
				ActualMs:   actualMs,
				FromCache:  fromCache,
			})
			lineStates = append(lineStates, LineState{
				Index: index, Text: ttsText,
				Voice: opt.Voice, CacheKey: key, DurationMs: actualMs, Status: "ok",
			})

			completed++
			if fromCache {
				cacheHits++
			}
			if completed%10 == 0 {
				logFn("info", fmt.Sprintf("Đã tạo giọng đọc cho %d/%d câu", completed, totalEntries))
			}
			if totalEntries > 0 {
				progressFn(completed * 100 / totalEntries)
			}
		}(i, entry, cleanText, slack)
	}

	wg.Wait()

	if cacheHits > 0 {
		logFn("success", fmt.Sprintf("Đã tạo giọng đọc cho %d/%d câu (%d câu lấy từ cache, không cần tạo lại).", completed, totalEntries, cacheHits))
	} else {
		logFn("info", fmt.Sprintf("Đã tạo giọng đọc cho %d/%d câu.", completed, totalEntries))
	}

	if len(segments) == 0 {
		return nil, fmt.Errorf("không tạo được đoạn giọng đọc nào. Kiểm tra xem edge-tts đã được cài chưa")
	}

	// Dò các dòng vẫn tràn khung giờ dù đã tăng tốc tối đa (TTSMaxSpeed) -> yêu cầu LLM
	// rút ngắn văn bản rồi tạo lại giọng đọc, thay vì chỉ ghim tốc độ và chấp nhận tràn.
	if cfg.LLMBaseURL != "" {
		condensedCount := 0
		for i := range segments {
			seg := &segments[i]
			overBudget, _ := stillOverflowsAtMaxSpeed(*seg, cfg)
			if overBudget <= 0 {
				continue
			}
			originalText := cleanTextByIndex[seg.Index]
			if originalText == "" {
				continue
			}

			logFn("info", fmt.Sprintf("Dòng %d vẫn tràn %dms sau khi tăng tốc tối đa, đang rút ngắn văn bản", seg.Index+1, overBudget))

			text := originalText
			resynthesized := false
			// Vòng 1: rút nhẹ (còn ~80% độ dài). Vòng 2 (nếu vẫn tràn): rút mạnh (~60%).
			for _, ratio := range []float64{0.8, 0.6} {
				shortText, err := CondenseText(cfg, text, tgtLang, ratio)
				if err != nil {
					logFn("warning", fmt.Sprintf("Không rút ngắn được dòng %d: %v", seg.Index+1, err))
					break
				}
				text = shortText

				key := ttsCacheKey(text, opt)
				segmentPath := filepath.Join(cacheDir, key+".mp3")
				fromCache := cfg.CacheEnabled && FileExists(segmentPath)

				if !fromCache {
					var synthErr error
					var output []byte
					output, synthErr = synthesizeWithRetry(text, opt, segmentPath)
					if synthErr != nil {
						logFn("warning", fmt.Sprintf("Rút ngắn dòng %d nhưng tạo giọng lỗi sau %d lần thử (%s), giữ câu chưa rút ngắn", seg.Index+1, synthAttempts, ttsErrorSummary(synthErr, output)))
						break
					}
				}

				actualMs, _ := getAudioDurationMsWithProbe(segmentPath, cfg.FFmpegPath, cfg.FFprobePath)

				seg.Path = segmentPath
				seg.ActualMs = actualMs
				seg.FromCache = fromCache
				for li := range lineStates {
					if lineStates[li].Index == seg.Index {
						lineStates[li].Text = text
						lineStates[li].CacheKey = key
						lineStates[li].DurationMs = actualMs
						break
					}
				}
				resynthesized = true

				stillOver, _ := stillOverflowsAtMaxSpeed(*seg, cfg)
				if stillOver <= 0 {
					break
				}
			}
			if resynthesized {
				condensedCount++
			}
		}
		if condensedCount > 0 {
			logFn("success", fmt.Sprintf("Đã rút ngắn và tạo lại giọng đọc cho %d dòng bị tràn khung giờ.", condensedCount))
		}
	}

	sort.Slice(segments, func(i, j int) bool { return segments[i].DelayMs < segments[j].DelayMs })
	sort.Slice(lineStates, func(i, j int) bool { return lineStates[i].Index < lineStates[j].Index })

	if st != nil {
		st.Lines = lineStates
		st.TTSEngine = cfg.TTSEngine
		st.TTSVoice = voice
		st.TTSRate = cfg.TTSRate
		st.TTSPitch = cfg.TTSPitch
		st.TTSVolume = cfg.TTSVolume
		st.TTSDoneAt = Stamp()
	}

	return segments, nil
}

// ttsErrorSummary rút lỗi edge-tts (cả đoạn traceback Python) về một dòng dễ hiểu
func ttsErrorSummary(err error, output []byte) string {
	out := string(output)
	if strings.Contains(out, "NoAudioReceived") {
		return "máy chủ giọng đọc Microsoft không trả về âm thanh"
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	last := strings.TrimSpace(lines[len(lines)-1])
	if last == "" {
		return err.Error()
	}
	if len(last) > 300 {
		last = last[:300]
	}
	return last
}
