package pipeline

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode"

	"video-translator-pro/config"
)

// --- Cấu trúc giao tiếp với OpenAI-compatible API ---

type OpenAIMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type OpenAIRequest struct {
	Model       string          `json:"model"`
	Messages    []OpenAIMessage `json:"messages"`
	Temperature float32         `json:"temperature"`
}

type OpenAIResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

// TranslationItem là đơn vị dịch thuật trả về từ LLM dạng JSON
type TranslationItem struct {
	Index int     `json:"index"`
	Text  string  `json:"text"`
	Dur   float64 `json:"dur,omitempty"` // Chỉ gửi đi: số giây của dòng, để LLM dịch vừa thời lượng đọc
}

// contextLines là số dòng ngay trước cụm được gửi kèm làm ngữ cảnh chỉ-đọc
const contextLines = 6

// buildChunkContext gom tên video + vài dòng ngay trước cụm (gốc => đã dịch) làm ngữ cảnh chỉ-đọc,
// để câu bị Whisper cắt ngang ở ranh giới hai cụm vẫn được dịch đúng nghĩa.
// translated phải cùng chỉ số với entries (dòng chưa dịch thì để trống/giữ gốc cũng được).
func buildChunkContext(videoTitle string, entries, translated []SubtitleEntry, start int) string {
	var b strings.Builder
	if videoTitle != "" {
		fmt.Fprintf(&b, "Tên video (gợi ý thể loại/nhân vật): %s\n", videoTitle)
	}
	from := start - contextLines
	if from < 0 {
		from = 0
	}
	if from < start {
		b.WriteString("Các dòng NGAY TRƯỚC cụm này (gốc => đã dịch), chỉ để hiểu mạch câu, KHÔNG đưa vào output:\n")
		for k := from; k < start && k < len(entries); k++ {
			tr := ""
			if k < len(translated) {
				tr = translated[k].Text
			}
			fmt.Fprintf(&b, "%s => %s\n", strings.ReplaceAll(entries[k].Text, "\n", " "), strings.ReplaceAll(tr, "\n", " "))
		}
	}
	return b.String()
}

// entryDurationSec trả về thời lượng một dòng phụ đề (giây), 0 nếu không đọc được
func entryDurationSec(e SubtitleEntry) float64 {
	s, err1 := ConvertSRTTimeToDuration(e.Start)
	en, err2 := ConvertSRTTimeToDuration(e.End)
	if err1 != nil || err2 != nil || en <= s {
		return 0
	}
	return math.Round((en-s).Seconds()*10) / 10
}

// TranslateSubtitles chia phụ đề thành từng cụm và dịch bằng LLM.
// Sử dụng JSON output để đảm bảo không bao giờ lặp/mất dòng.
// styleID chọn phong cách dịch (xem styles.go). videoTitle (tên file video, có thể rỗng) giúp LLM
// đoán thể loại/tên nhân vật. progressFn (có thể nil) nhận % tiến độ 0-100.
func TranslateSubtitles(entries []SubtitleEntry, srcLang, tgtLang string, cfg *config.AppConfig, translatedSrtPath string, styleID string, videoTitle string, logFn func(string, string), progressFn func(int)) ([]SubtitleEntry, error) {
	if progressFn == nil {
		progressFn = func(int) {}
	}
	if cfg.LLMBaseURL == "" {
		return nil, fmt.Errorf("LLM Base URL is not configured")
	}

	style := FindStyle(cfg, styleID)
	logFn("info", fmt.Sprintf("Phong cách dịch: %s", style.Name))

	// Kiểm tra bản dịch đã cache
	if FileExists(translatedSrtPath) {
		existingEntries, err := ParseSRT(translatedSrtPath)
		if err == nil && len(existingEntries) >= len(entries) {
			// Rà soát: tìm tất cả dòng chưa được dịch
			// (1) text giống hệt bản gốc = chưa dịch
			// (2) text vẫn chứa ký tự CJK = dịch nửa vời
			var untranslatedIndices []int
			for i := 0; i < len(entries) && i < len(existingEntries); i++ {
				if strings.TrimSpace(existingEntries[i].Text) == strings.TrimSpace(entries[i].Text) {
					untranslatedIndices = append(untranslatedIndices, i)
				} else if containsCJK(existingEntries[i].Text) {
					// Dòng dịch nửa vời (vd: "Này 大熊") → cần dịch lại
					untranslatedIndices = append(untranslatedIndices, i)
				}
			}

			if len(untranslatedIndices) == 0 {
				logFn("success", fmt.Sprintf("Phát hiện file dịch hoàn chỉnh (%d dòng), bỏ qua bước dịch thuật.", len(entries)))
				return existingEntries, nil
			}

			logFn("info", fmt.Sprintf("Phát hiện file dịch có %d/%d dòng chưa dịch. Đang dịch bổ sung", len(untranslatedIndices), len(entries)))

			// Gom các dòng chưa dịch thành từng cụm nhỏ để gửi LLM
			chunkSize := 40
			var memory string
			for i := 0; i < len(untranslatedIndices); i += chunkSize {
				end := i + chunkSize
				if end > len(untranslatedIndices) {
					end = len(untranslatedIndices)
				}
				batchIndices := untranslatedIndices[i:end]

				// Lấy các SubtitleEntry gốc tương ứng
				var chunk []SubtitleEntry
				for _, idx := range batchIndices {
					chunk = append(chunk, entries[idx])
				}

				ctx := buildChunkContext(videoTitle, entries, existingEntries, batchIndices[0])
				translatedChunk, newMemory, err := translateChunkWithRetry(cfg, chunk, srcLang, tgtLang, style, memory, ctx, logFn, fmt.Sprintf("cụm bổ sung %d-%d", i+1, end))
				if err != nil {
					logFn("error", fmt.Sprintf("Lỗi dịch bổ sung sau 3 lần thử: %v", err))
					// Lưu lại những gì đã dịch được, không mất dữ liệu
					WriteSRT(translatedSrtPath, existingEntries)
					return nil, err
				}
				memory = newMemory

				// Đắp kết quả dịch vào đúng vị trí trong mảng existing
				for j, idx := range batchIndices {
					if j < len(translatedChunk) {
						existingEntries[idx].Text = translatedChunk[j].Text
					}
				}

				// Lưu tiến trình trung gian
				WriteSRT(translatedSrtPath, existingEntries)
				progressFn(end * 100 / len(untranslatedIndices))
				logFn("info", fmt.Sprintf("Đã dịch bổ sung %d/%d dòng thiếu", end, len(untranslatedIndices)))
			}

			logFn("success", fmt.Sprintf("Đã dịch bổ sung xong tất cả %d dòng thiếu.", len(untranslatedIndices)))
			return existingEntries, nil

		} else if err == nil && len(existingEntries) > 0 && len(existingEntries) < len(entries) {
			// File dịch có ít dòng hơn bản gốc → dịch tiếp phần còn lại
			logFn("info", fmt.Sprintf("Phát hiện file dịch dở dang (%d/%d dòng). Tiếp tục dịch", len(existingEntries), len(entries)))
			return translateFromIndex(entries, existingEntries, len(existingEntries), srcLang, tgtLang, cfg, translatedSrtPath, style, videoTitle, logFn, progressFn)
		}
	}

	// Dịch mới hoàn toàn
	logFn("translate", fmt.Sprintf("Đang dịch %d dòng phụ đề sử dụng model %s", len(entries), cfg.LLMModel))
	return translateFromIndex(entries, nil, 0, srcLang, tgtLang, cfg, translatedSrtPath, style, videoTitle, logFn, progressFn)
}

// translateFromIndex dịch từ vị trí startIndex trở đi
func translateFromIndex(entries []SubtitleEntry, existingTranslated []SubtitleEntry, startIndex int, srcLang, tgtLang string, cfg *config.AppConfig, translatedSrtPath string, style TranslationStyle, videoTitle string, logFn func(string, string), progressFn func(int)) ([]SubtitleEntry, error) {
	if progressFn == nil {
		progressFn = func(int) {}
	}
	translatedEntries := make([]SubtitleEntry, 0, len(entries))
	if len(existingTranslated) > 0 {
		translatedEntries = append(translatedEntries, existingTranslated...)
	}

	chunkSize := 40
	var memory string // Ghi chú tên riêng/xưng hô của cụm trước, giữ nhất quán xuyên các cụm

	for i := startIndex; i < len(entries); i += chunkSize {
		end := i + chunkSize
		if end > len(entries) {
			end = len(entries)
		}
		chunk := entries[i:end]

		ctx := buildChunkContext(videoTitle, entries, translatedEntries, i)
		translatedChunk, newMemory, err := translateChunkWithRetry(cfg, chunk, srcLang, tgtLang, style, memory, ctx, logFn, fmt.Sprintf("cụm %d-%d", i+1, end))
		if err != nil {
			logFn("error", fmt.Sprintf("Lỗi dịch thuật cụm %d-%d sau 3 lần thử: %v", i+1, end, err))
			return nil, err
		}
		memory = newMemory

		translatedEntries = append(translatedEntries, translatedChunk...)

		// Lưu tiến trình trung gian
		WriteSRT(translatedSrtPath, translatedEntries)
		progressFn(end * 100 / len(entries))

		if end < len(entries) {
			logFn("info", fmt.Sprintf("Đã dịch xong %d/%d dòng phụ đề", end, len(entries)))
		} else {
			logFn("info", fmt.Sprintf("Đã dịch xong %d/%d dòng phụ đề.", end, len(entries)))
		}
	}

	return translatedEntries, nil
}

// translateChunkWithRetry dịch một cụm phụ đề với 2 lớp tự phục hồi:
//  1. Lỗi mạng/parse toàn cụm → thử lại nguyên cụm tối đa 3 lần.
//  2. Sau khi có kết quả, dò các dòng còn thiếu bản dịch hoặc còn sót ký tự CJK
//     và CHỈ dịch lại đúng các dòng đó (tối đa 2 lần), không đụng tới các dòng đã dịch tốt.
//
// memory (có thể rỗng) là ghi chú tên riêng/xưng hô từ cụm dịch trước, giúp cụm này
// không đổi cách xưng hô/tên riêng giữa chừng. Trả về entries đã dịch + memory mới
// (dùng cho cụm kế tiếp). context (có thể rỗng) là ngữ cảnh chỉ-đọc từ buildChunkContext.
func translateChunkWithRetry(cfg *config.AppConfig, chunk []SubtitleEntry, srcLang, tgtLang string, style TranslationStyle, memory string, context string, logFn func(string, string), label string) ([]SubtitleEntry, string, error) {
	var result []SubtitleEntry
	var newMemory string
	var badIndices []int
	var lastErr error

	for attempt := 1; attempt <= 3; attempt++ {
		result, newMemory, badIndices, lastErr = translateChunkJSON(cfg, chunk, srcLang, tgtLang, style, memory, context)
		if lastErr == nil {
			break
		}
		if attempt < 3 {
			// Chờ tăng dần (5s, 20s) để server LLM hết quá tải/giới hạn (lỗi 429, 5xx)
			wait := time.Duration(5*attempt*attempt) * time.Second
			logFn("warning", fmt.Sprintf("Lỗi dịch %s (lần %d/3): %v. Thử lại sau %v", label, attempt, lastErr, wait))
			time.Sleep(wait)
		}
	}
	if lastErr != nil {
		return nil, memory, lastErr
	}
	if newMemory != "" {
		memory = newMemory
	}

	resultPos := make(map[int]int, len(result)) // Index gốc -> vị trí trong result
	for i, e := range result {
		resultPos[e.Index] = i
	}

	for round := 1; round <= 2 && len(badIndices) > 0; round++ {
		var subChunk []SubtitleEntry
		for _, idx := range badIndices {
			for _, orig := range chunk {
				if orig.Index == idx {
					subChunk = append(subChunk, orig)
					break
				}
			}
		}
		if len(subChunk) == 0 {
			break
		}
		logFn("warning", fmt.Sprintf("Phát hiện %d dòng dịch thiếu/còn sót ký tự gốc trong %s, đang dịch lại (lần %d/2)", len(subChunk), label, round))

		subResult, subMemory, subBad, err := translateChunkJSON(cfg, subChunk, srcLang, tgtLang, style, memory, context)
		if err != nil {
			logFn("warning", fmt.Sprintf("Dịch lại dòng lỗi trong %s thất bại: %v", label, err))
			break
		}
		if subMemory != "" {
			memory = subMemory
		}
		for _, e := range subResult {
			if pos, ok := resultPos[e.Index]; ok {
				result[pos].Text = e.Text
			}
		}
		badIndices = subBad
	}

	if len(badIndices) > 0 {
		logFn("warning", fmt.Sprintf("Còn %d dòng trong %s có thể chưa dịch trọn vẹn sau khi đã thử lại, tạm giữ bản gần nhất.", len(badIndices), label))
	}

	return result, memory, nil
}

// translateChunkJSON dịch một cụm phụ đề và trả về kết quả dạng JSON.
// Timestamp (Start, End) được giữ nguyên 100% từ bản gốc.
// memory (có thể rỗng) được chèn vào prompt để LLM giữ nhất quán tên riêng/xưng hô với cụm trước.
// Trả về thêm memory mới do LLM ghi lại, và danh sách Index các dòng còn thiếu bản dịch/còn sót CJK.
func translateChunkJSON(cfg *config.AppConfig, chunk []SubtitleEntry, srcLang, tgtLang string, style TranslationStyle, memory string, context string) (result []SubtitleEntry, newMemory string, badIndices []int, err error) {
	// System Prompt = quy tắc JSON + phong cách dịch + quy tắc bắt buộc
	systemPrompt := BuildSystemPrompt(style)

	// Xây dựng User Prompt: chỉ gửi index + text (bỏ timestamp để tiết kiệm token)
	var inputItems []TranslationItem
	for _, entry := range chunk {
		inputItems = append(inputItems, TranslationItem{
			Index: entry.Index,
			Text:  entry.Text,
			Dur:   entryDurationSec(entry),
		})
	}

	inputJSON, err := json.Marshal(inputItems)
	if err != nil {
		return nil, "", nil, fmt.Errorf("failed to marshal input: %v", err)
	}

	var up strings.Builder
	if context != "" {
		up.WriteString(context)
		up.WriteString("\n")
	}
	if memory != "" {
		fmt.Fprintf(&up, "Ghi chú tên riêng/xưng hô từ cụm dịch trước (chỉ để tham khảo giữ nhất quán, KHÔNG dịch/lặp lại dòng này):\n%s\n\n", memory)
	}
	fmt.Fprintf(&up, "Source language: %s\nTarget language: %s\n\nTranslate the following subtitles:\n%s", srcLang, tgtLang, string(inputJSON))
	userPrompt := up.String()

	// Gọi API
	rawResponse, err := callOpenAI(cfg, systemPrompt, userPrompt)
	if err != nil {
		return nil, "", nil, err
	}

	// Tách phần JSON dịch thuật khỏi dòng ghi nhớ (MemoryDelimiter) mà LLM trả về sau đó
	jsonPart, memoryPart := splitMemoryLine(rawResponse)

	// Parse JSON response từ LLM
	translatedItems, err := parseTranslationJSON(jsonPart)
	if err != nil {
		return nil, "", nil, fmt.Errorf("failed to parse LLM JSON response: %v\nRaw response: %.500s", err, rawResponse)
	}

	// Xây dựng map index -> text đã dịch
	translatedMap := make(map[int]string)
	for _, item := range translatedItems {
		translatedMap[item.Index] = item.Text
	}

	// Ghép bản dịch vào SubtitleEntry gốc (giữ nguyên timestamp).
	// Đồng thời dò các dòng còn thiếu bản dịch hoặc còn sót ký tự CJK để requeue.
	result = make([]SubtitleEntry, 0, len(chunk))
	for _, original := range chunk {
		translated := SubtitleEntry{
			Index: original.Index,
			Start: original.Start,
			End:   original.End,
			Text:  original.Text, // Fallback: giữ nguyên bản gốc nếu không tìm thấy bản dịch
		}
		text, ok := translatedMap[original.Index]
		if ok {
			translated.Text = text
		}
		if !ok || strings.TrimSpace(text) == "" || containsCJK(text) {
			badIndices = append(badIndices, original.Index)
		}
		result = append(result, translated)
	}

	return result, memoryPart, badIndices, nil
}

// splitMemoryLine tách phần JSON dịch thuật khỏi dòng ghi nhớ tên riêng/xưng hô
// mà LLM ghi sau MemoryDelimiter (xem BuildSystemPrompt trong styles.go).
func splitMemoryLine(raw string) (jsonPart, memory string) {
	idx := strings.Index(raw, MemoryDelimiter)
	if idx == -1 {
		return raw, ""
	}
	jsonPart = raw[:idx]
	memory = strings.TrimSpace(raw[idx+len(MemoryDelimiter):])
	if nl := strings.IndexAny(memory, "\r\n"); nl != -1 {
		memory = memory[:nl]
	}
	memory = strings.TrimSpace(memory)
	if len(memory) > 500 {
		memory = memory[:500]
	}
	return jsonPart, memory
}

// parseTranslationJSON trích xuất mảng JSON từ response của LLM.
// Xử lý cả trường hợp LLM bọc JSON trong markdown code block.
func parseTranslationJSON(raw string) ([]TranslationItem, error) {
	raw = strings.TrimSpace(raw)

	// Loại bỏ markdown code block nếu có (```json ... ```)
	if strings.HasPrefix(raw, "```") {
		lines := strings.Split(raw, "\n")
		// Bỏ dòng đầu (```json) và dòng cuối (```)
		if len(lines) > 2 {
			lines = lines[1 : len(lines)-1]
			raw = strings.Join(lines, "\n")
			raw = strings.TrimSpace(raw)
		}
	}

	// Tìm ký tự '[' đầu tiên và ']' cuối cùng để trích xuất mảng JSON
	startIdx := strings.Index(raw, "[")
	endIdx := strings.LastIndex(raw, "]")
	if startIdx == -1 || endIdx == -1 || endIdx <= startIdx {
		return nil, fmt.Errorf("no valid JSON array found in response")
	}
	raw = raw[startIdx : endIdx+1]

	var items []TranslationItem
	err := json.Unmarshal([]byte(raw), &items)
	if err != nil {
		return nil, fmt.Errorf("JSON unmarshal error: %v", err)
	}

	if len(items) == 0 {
		return nil, fmt.Errorf("empty translation array returned")
	}

	return items, nil
}

// containsCJK kiểm tra xem chuỗi có chứa ký tự CJK (Trung/Nhật/Hàn) không
func containsCJK(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) || unicode.Is(unicode.Katakana, r) || unicode.Is(unicode.Hiragana, r) {
			return true
		}
	}
	return false
}

// stripCJK loại bỏ toàn bộ ký tự CJK khỏi chuỗi (dùng cho TTS fallback)
func StripCJK(s string) string {
	re := regexp.MustCompile(`[\x{4e00}-\x{9fff}\x{3040}-\x{309f}\x{30a0}-\x{30ff}\x{ac00}-\x{d7af}]+`)
	result := re.ReplaceAllString(s, "")
	// Dọn dẹp khoảng trắng thừa
	result = strings.Join(strings.Fields(result), " ")
	return strings.TrimSpace(result)
}

// callOpenAI gọi API OpenAI-compatible với system prompt và user prompt riêng biệt
func callOpenAI(cfg *config.AppConfig, systemPrompt, userPrompt string) (string, error) {
	endpoint := strings.TrimRight(cfg.LLMBaseURL, "/") + "/chat/completions"

	reqBody := OpenAIRequest{
		Model:       cfg.LLMModel,
		Temperature: 0.3, // Nhiệt độ thấp cho dịch thuật ổn định
		Messages: []OpenAIMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: userPrompt},
		},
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
	if cfg.LLMAPIKey != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.LLMAPIKey)
	}

	// Timeout 5 phút cho mỗi cụm dịch (LLM local có thể chậm)
	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("API returned %d: %s", resp.StatusCode, string(body))
	}

	var res OpenAIResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return "", err
	}

	if len(res.Choices) == 0 {
		return "", fmt.Errorf("no choices in response")
	}

	return res.Choices[0].Message.Content, nil
}

// CondenseText yêu cầu LLM rút ngắn một dòng phụ đề đã dịch để vừa khung giờ TTS,
// dùng khi tăng tốc tối đa (TTSMaxSpeed) vẫn không đủ. targetRatio là độ dài mong muốn
// so với bản gốc (vd 0.8 = rút còn khoảng 80% số từ/âm tiết).
func CondenseText(cfg *config.AppConfig, text, tgtLang string, targetRatio float64) (string, error) {
	systemPrompt := fmt.Sprintf(`You are a subtitle condensing assistant. You receive ONE line of already-translated subtitle text and output ONLY the condensed version of that line. ABSOLUTELY NO other text, explanation, quotes, or markdown.

RULES:
1. Output length MUST be approximately %.0f%% of the input length, measured in words/syllables. Do not exceed this by much.
2. Preserve the core meaning, ALL proper names, numbers, negation words, and pronouns/forms of address exactly. Never invert meaning.
3. Do NOT produce a telegram-style stub or drop essential information — reword naturally to be shorter, don't just delete words carelessly.
4. Output language: %s.
5. Output ONLY the condensed line, nothing before or after it.`, targetRatio*100, tgtLang)

	result, err := callOpenAI(cfg, systemPrompt, text)
	if err != nil {
		return "", err
	}
	result = strings.TrimSpace(result)
	result = strings.Trim(result, "\"")
	if result == "" {
		return "", fmt.Errorf("empty condense result")
	}
	return result, nil
}
