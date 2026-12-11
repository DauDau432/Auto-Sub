package pipeline

import (
	"errors"
	"reflect"
	"testing"
)

func TestCleanForSpeech(t *testing.T) {
	cases := map[string]string{
		"[Nhạc] Xin chào":       "Xin chào",
		"(tiếng cười)":          "",
		"♪ la la ♪":             "la la",
		"Nobita\nđâu rồi?":      "Nobita đâu rồi?",
		"...":                   "",
		"【旁白】Ngày xửa ngày xưa": "Ngày xửa ngày xưa",
	}
	for in, want := range cases {
		if got := cleanForSpeech(in); got != want {
			t.Errorf("cleanForSpeech(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestGroupSpeechUnits(t *testing.T) {
	entries := []SubtitleEntry{
		{Index: 1, Start: "00:00:01,000", End: "00:00:02,000", Text: "Hôm nay tớ sẽ"},
		{Index: 2, Start: "00:00:02,100", End: "00:00:03,000", Text: "đi chơi với Shizuka."},
		{Index: 3, Start: "00:00:03,100", End: "00:00:04,000", Text: "Thật à?"},
		{Index: 4, Start: "00:00:04,050", End: "00:00:05,000", Text: "[Nhạc]"},
		{Index: 5, Start: "00:00:05,100", End: "00:00:06,000", Text: "Cậu đi"},
		{Index: 6, Start: "00:00:08,000", End: "00:00:09,000", Text: "một mình à"}, // cách 2s: ngắt hơi thật
	}
	units, first := groupSpeechUnits(entries)
	var texts []string
	for _, u := range units {
		texts = append(texts, u.Text)
	}
	wantTexts := []string{"Hôm nay tớ sẽ đi chơi với Shizuka.", "Thật à?", "Cậu đi.", "một mình à."}
	if !reflect.DeepEqual(texts, wantTexts) {
		t.Fatalf("texts = %q, want %q", texts, wantTexts)
	}
	if !reflect.DeepEqual(first, []int{0, 2, 4, 5}) {
		t.Errorf("firstIdx = %v", first)
	}
	if units[0].Start != "00:00:01,000" || units[0].End != "00:00:03,000" {
		t.Errorf("unit 0 timing = %s-%s", units[0].Start, units[0].End)
	}
}

func TestDropRepeatedLines(t *testing.T) {
	mk := func(ts ...string) []SubtitleEntry {
		var e []SubtitleEntry
		for _, s := range ts {
			e = append(e, SubtitleEntry{Text: s})
		}
		return e
	}
	got := dropRepeatedLines(mk("A", "B", "B", "B", "B", "C", "D", "D", "E"))
	var texts []string
	for _, e := range got {
		texts = append(texts, e.Text)
	}
	want := []string{"A", "B", "C", "D", "D", "E"}
	if !reflect.DeepEqual(texts, want) {
		t.Errorf("got %v, want %v", texts, want)
	}
}

func TestCollapseRepeats(t *testing.T) {
	cases := map[string]string{
		"都在偶像偶像偶像偶像偶像偶像": "都在偶像偶像",
		"嗚呼呼呼 玩得好開心喔":    "嗚呼呼呼 玩得好開心喔",
		"嗚呼呼呼呼呼呼呼呼呼":     "嗚呼呼",
		"哈哈哈":            "哈哈哈",
		"Xin chào":       "Xin chào",
	}
	for in, want := range cases {
		if got := collapseRepeats(in); got != want {
			t.Errorf("collapseRepeats(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTTSErrorSummary(t *testing.T) {
	tb := []byte("Traceback (most recent call last):\r\n  File \"x.py\", line 1\r\nedge_tts.exceptions.NoAudioReceived: No audio was received.\r\n")
	if got := ttsErrorSummary(errors.New("exit status 1"), tb); got != "máy chủ giọng đọc Microsoft không trả về âm thanh" {
		t.Errorf("NoAudioReceived: %q", got)
	}
	other := []byte("Traceback (most recent call last):\n  File \"x.py\"\naiohttp.ClientConnectorError: Cannot connect\n")
	if got := ttsErrorSummary(errors.New("exit status 1"), other); got != "aiohttp.ClientConnectorError: Cannot connect" {
		t.Errorf("lỗi khác phải lấy dòng cuối: %q", got)
	}
	if got := ttsErrorSummary(errors.New("exec: python not found"), nil); got != "exec: python not found" {
		t.Errorf("không có output: %q", got)
	}
}
