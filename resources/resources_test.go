package resources

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func makeZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		w.Write([]byte(body))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func serve(t *testing.T, body []byte) string {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(body)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestDownloadZipKeepsOnlyDLLsAndListedExes(t *testing.T) {
	base := t.TempDir()
	url := serve(t, makeZip(t, map[string]string{
		"Release/whisper-cli.exe": "cli",
		"Release/ggml.dll":        "dll",
		"Release/bench.exe":       "bench",
		"Release/readme.txt":      "x",
	}))
	it := Item{ID: "w", URL: url, Dir: "tools/w", File: "whisper-cli.exe", Zip: true, Keep: []string{"whisper-cli.exe"}}

	var lastDone int64
	if err := Download(context.Background(), base, it, func(done, total int64) { lastDone = done }); err != nil {
		t.Fatal(err)
	}
	if !Installed(base, it) {
		t.Fatal("whisper-cli.exe chưa được giải nén")
	}
	entries, _ := os.ReadDir(filepath.Join(base, "tools", "w"))
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if len(names) != 2 {
		t.Fatalf("muốn đúng 2 file (exe + dll), có %v", names)
	}
	if lastDone == 0 {
		t.Error("không nhận được tiến độ tải")
	}
	if _, err := os.Stat(filepath.Join(base, "downloads", "w.part")); !os.IsNotExist(err) {
		t.Error("file .part chưa được dọn")
	}

	if err := Remove(base, it); err != nil || Installed(base, it) {
		t.Fatalf("xóa không được: %v", err)
	}
}

func TestDownloadZipMissingMainFileKeepsOldVersion(t *testing.T) {
	base := t.TempDir()
	good := Item{ID: "w", URL: serve(t, makeZip(t, map[string]string{"a/whisper-cli.exe": "v1"})),
		Dir: "tools/w", File: "whisper-cli.exe", Zip: true, Keep: []string{"whisper-cli.exe"}}
	if err := Download(context.Background(), base, good, nil); err != nil {
		t.Fatal(err)
	}
	bad := good
	bad.URL = serve(t, makeZip(t, map[string]string{"a/other.dll": "x"}))
	if err := Download(context.Background(), base, bad, nil); err == nil {
		t.Fatal("muốn lỗi khi gói không có whisper-cli.exe")
	}
	if b, _ := os.ReadFile(Path(base, good)); string(b) != "v1" {
		t.Fatal("bản cũ bị hỏng sau lượt tải lỗi")
	}
}

func TestDownloadPlainFileAndHTTPError(t *testing.T) {
	base := t.TempDir()
	it := Item{ID: "m", URL: serve(t, []byte("weights")), Dir: "models", File: "ggml-x.bin"}
	if err := Download(context.Background(), base, it, nil); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(Path(base, it)); string(b) != "weights" {
		t.Fatalf("nội dung model sai: %q", b)
	}

	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	missing := Item{ID: "n", URL: srv.URL, Dir: "models", File: "ggml-n.bin"}
	if err := Download(context.Background(), base, missing, nil); err == nil || Installed(base, missing) {
		t.Fatal("muốn lỗi khi server trả 404")
	}
}

func TestDownloadCancelled(t *testing.T) {
	base := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	it := Item{ID: "m", URL: serve(t, []byte("weights")), Dir: "models", File: "ggml-x.bin"}
	if err := Download(ctx, base, it, nil); err == nil || Installed(base, it) {
		t.Fatal("muốn lỗi khi đã hủy")
	}
}

func TestCatalogModelsResolve(t *testing.T) {
	it, ok := Get(DefaultModel)
	if !ok || it.Group != GroupModel || it.File != "ggml-base.bin" {
		t.Fatalf("model mặc định sai: %+v", it)
	}
	seen := map[string]bool{}
	for _, it := range Catalog {
		if seen[it.ID] {
			t.Errorf("trùng ID %s", it.ID)
		}
		seen[it.ID] = true
		if it.URL == "" || it.File == "" || it.Dir == "" {
			t.Errorf("thiếu thông tin: %+v", it)
		}
	}
}

// Lượt đầu server gửi một nửa rồi treo; app phải tự nối lại và tải tiếp phần còn lại bằng Range
func TestDownloadResumesStalledTransfer(t *testing.T) {
	old := stallTimeout
	stallTimeout = 200 * time.Millisecond
	t.Cleanup(func() { stallTimeout = old })

	body := []byte(strings.Repeat("0123456789", 1000))
	var ranges []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rg := r.Header.Get("Range")
		ranges = append(ranges, rg)
		if rg == "" {
			w.Header().Set("Content-Length", strconv.Itoa(len(body)))
			w.Write(body[:4000])
			w.(http.Flusher).Flush()
			<-r.Context().Done() // treo cho tới khi client cắt
			return
		}
		var from int
		fmt.Sscanf(rg, "bytes=%d-", &from)
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", from, len(body)-1, len(body)))
		w.WriteHeader(http.StatusPartialContent)
		w.Write(body[from:])
	}))
	t.Cleanup(srv.Close)

	base := t.TempDir()
	it := Item{ID: "m", URL: srv.URL, Dir: "models", File: "big.bin"}
	if err := Download(context.Background(), base, it, nil); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(Path(base, it)); !bytes.Equal(b, body) {
		t.Fatalf("nội dung sai sau khi nối lại (%d byte)", len(b))
	}
	if len(ranges) != 2 || ranges[1] != "bytes=4000-" {
		t.Fatalf("muốn nối lại từ byte 4000, các request: %q", ranges)
	}
}

// Server không hỗ trợ Range (trả 200 cả file): phải ghi lại từ đầu, không nối chồng
func TestDownloadRestartsWhenRangeUnsupported(t *testing.T) {
	body := []byte(strings.Repeat("abcdefghij", 500))
	first := true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		if first {
			first = false
			w.Write(body[:1000]) // đứt kết nối khi mới gửi được 1000 byte
			return
		}
		w.Write(body)
	}))
	t.Cleanup(srv.Close)

	base := t.TempDir()
	it := Item{ID: "m", URL: srv.URL, Dir: "models", File: "big.bin"}
	if err := Download(context.Background(), base, it, nil); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(Path(base, it)); !bytes.Equal(b, body) {
		t.Fatalf("nội dung sai (%d byte)", len(b))
	}
}
