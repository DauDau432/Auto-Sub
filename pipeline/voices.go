package pipeline

import (
	"encoding/json"
	"os/exec"
	"sort"
	"strings"
)

// Voice là một giọng đọc trong kho giọng
type Voice struct {
	ID       string `json:"id"`       // ShortName, vd "vi-VN-HoaiMyNeural"
	Name     string `json:"name"`     // Tên hiển thị, vd "Hoài My"
	Locale   string `json:"locale"`   // vd "vi-VN"
	Language string `json:"language"` // vd "vi"
	Gender   string `json:"gender"`   // "Female" | "Male"
	Desc     string `json:"desc"`     // Mô tả phong cách (nếu có)
}

// edgeVoiceRaw khớp với JSON của lệnh `edge-tts --list-voices --json`
type edgeVoiceRaw struct {
	ShortName string `json:"ShortName"`
	Gender    string `json:"Gender"`
	Locale    string `json:"Locale"`
	VoiceTag  struct {
		VoicePersonalities []string `json:"VoicePersonalities"`
	} `json:"VoiceTag"`
}

// fallbackVoices dùng khi không gọi được edge-tts (chưa cài Python/edge-tts hoặc mất mạng)
var fallbackVoices = []Voice{
	{ID: "vi-VN-HoaiMyNeural", Name: "Hoài My", Locale: "vi-VN", Language: "vi", Gender: "Female", Desc: "Nữ - Truyền cảm"},
	{ID: "vi-VN-NamMinhNeural", Name: "Nam Minh", Locale: "vi-VN", Language: "vi", Gender: "Male", Desc: "Nam - Trầm ấm"},
	{ID: "en-US-JennyNeural", Name: "Jenny", Locale: "en-US", Language: "en", Gender: "Female", Desc: "Nữ - Tiêu chuẩn"},
	{ID: "en-US-GuyNeural", Name: "Guy", Locale: "en-US", Language: "en", Gender: "Male", Desc: "Nam - Tin tức"},
	{ID: "en-US-AnaNeural", Name: "Ana", Locale: "en-US", Language: "en", Gender: "Female", Desc: "Nữ - Hoạt hình"},
	{ID: "en-US-AndrewNeural", Name: "Andrew", Locale: "en-US", Language: "en", Gender: "Male", Desc: "Nam - Ấm áp"},
	{ID: "zh-CN-XiaoxiaoNeural", Name: "Xiaoxiao", Locale: "zh-CN", Language: "zh", Gender: "Female", Desc: "Nữ - Truyền cảm"},
	{ID: "zh-CN-YunxiNeural", Name: "Yunxi", Locale: "zh-CN", Language: "zh", Gender: "Male", Desc: "Nam - Trẻ trung"},
	{ID: "zh-CN-YunjianNeural", Name: "Yunjian", Locale: "zh-CN", Language: "zh", Gender: "Male", Desc: "Nam - Sôi nổi"},
	{ID: "zh-CN-XiaoyiNeural", Name: "Xiaoyi", Locale: "zh-CN", Language: "zh", Gender: "Female", Desc: "Nữ - Hoạt hình"},
	{ID: "ja-JP-NanamiNeural", Name: "Nanami", Locale: "ja-JP", Language: "ja", Gender: "Female", Desc: "Nữ"},
	{ID: "ja-JP-KeitaNeural", Name: "Keita", Locale: "ja-JP", Language: "ja", Gender: "Male", Desc: "Nam"},
	{ID: "ko-KR-SunHiNeural", Name: "SunHi", Locale: "ko-KR", Language: "ko", Gender: "Female", Desc: "Nữ"},
	{ID: "ko-KR-InJoonNeural", Name: "InJoon", Locale: "ko-KR", Language: "ko", Gender: "Male", Desc: "Nam"},
}

var voiceCache []Voice

// ListVoices trả về toàn bộ kho giọng edge-tts (có cache trong phiên chạy).
// refresh=true để gọi lại edge-tts.
func ListVoices(refresh bool) []Voice {
	if !refresh && len(voiceCache) > 0 {
		return voiceCache
	}

	voices := fetchEdgeVoices()
	if len(voices) == 0 {
		voices = append([]Voice(nil), fallbackVoices...)
	}
	voiceCache = voices
	return voices
}

// fetchEdgeVoices gọi `python -m edge_tts --list-voices` và parse kết quả JSON
func fetchEdgeVoices() []Voice {
	out, err := exec.Command("python", "-m", "edge_tts", "--list-voices").Output()
	if err != nil {
		return nil
	}

	raw := strings.TrimSpace(string(out))
	start := strings.Index(raw, "[")
	end := strings.LastIndex(raw, "]")
	if start == -1 || end == -1 || end <= start {
		return nil
	}

	var list []edgeVoiceRaw
	if err := json.Unmarshal([]byte(raw[start:end+1]), &list); err != nil {
		return nil
	}

	voices := make([]Voice, 0, len(list))
	for _, v := range list {
		if v.ShortName == "" {
			continue
		}
		lang := v.Locale
		if i := strings.Index(lang, "-"); i > 0 {
			lang = lang[:i]
		}
		voices = append(voices, Voice{
			ID:       v.ShortName,
			Name:     friendlyVoiceName(v.ShortName),
			Locale:   v.Locale,
			Language: lang,
			Gender:   v.Gender,
			Desc:     strings.Join(v.VoiceTag.VoicePersonalities, ", "),
		})
	}

	sort.Slice(voices, func(i, j int) bool {
		if voices[i].Locale != voices[j].Locale {
			return voices[i].Locale < voices[j].Locale
		}
		return voices[i].Name < voices[j].Name
	})
	return voices
}

// friendlyVoiceName rút tên người ra khỏi ShortName: "vi-VN-HoaiMyNeural" -> "HoaiMy"
func friendlyVoiceName(shortName string) string {
	parts := strings.Split(shortName, "-")
	if len(parts) < 3 {
		return shortName
	}
	name := parts[len(parts)-1]
	name = strings.TrimSuffix(name, "Neural")
	name = strings.TrimSuffix(name, "Multilingual")
	if name == "" {
		return shortName
	}
	return name
}

// VoicesForLanguage lọc kho giọng theo mã ngôn ngữ ("vi", "en", "zh"...)
func VoicesForLanguage(lang string) []Voice {
	all := ListVoices(false)
	if lang == "" {
		return all
	}
	var out []Voice
	for _, v := range all {
		if v.Language == lang {
			out = append(out, v)
		}
	}
	if len(out) == 0 {
		return all
	}
	return out
}

// DefaultVoiceForLanguage trả về giọng mặc định cho một ngôn ngữ đích
func DefaultVoiceForLanguage(lang string) string {
	switch lang {
	case "vi":
		return "vi-VN-HoaiMyNeural"
	case "en":
		return "en-US-JennyNeural"
	case "zh":
		return "zh-CN-XiaoxiaoNeural"
	case "ja":
		return "ja-JP-NanamiNeural"
	case "ko":
		return "ko-KR-SunHiNeural"
	}
	return "vi-VN-HoaiMyNeural"
}

// VoiceMatchesLanguage kiểm tra một giọng có thuộc ngôn ngữ đích không
func VoiceMatchesLanguage(voice, lang string) bool {
	if voice == "" || lang == "" {
		return false
	}
	return strings.HasPrefix(voice, lang+"-")
}
